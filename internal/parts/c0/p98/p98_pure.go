//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p97"
	"unsafe"
)

func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G14
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, N, a1, r, O, A, P, B, Q, C, a2, a3, D, R, E int32
	var S, s, a4, a5, a6, F, a7, a8, T, G, H, U, a9, V, W, I int32
	var l, n, ba, bb, bc, bd, X, be, c, e, bf, bg, bh, Y, Z, bi int32
	var aa, bj, ab, bk, bl, f, J, ac, bm, bn, ad, K, bo, ae, af, bp int32
	var bq, br, bs, bt, bu, bv, bw, ag, ah, bx, d, ai, aj, ak, al, by int32
	var bz, bA, bB, h, am, an, ao, ap, bC, aq, ar, as, at, au, av, bD int32
	var bE, aw, ax, ay, az, aA, aB, aC, aD, aE, bF, bG, o, aF, aG, t int32
	var aH, aI, u, v, aJ, aK, aL, aM, g, aN, L, aO, i, j, aP, aQ int32
	var k, w, aR, aS, p, x, bH, bI, bJ, y, aT, aU, z, aV, aW, aX int32
	var q int32
	var bK, bL, bM, aY, aZ int64
	var bN float64
	_, _ = a6, bJ
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	bK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 42770
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30434
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, s+123345, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aX = m.G1
	Fn388(m, aX+42751, 1864, aX+2422)
	a = m.M
	q = 0
f:
	m.G0 = b + 80
	return q
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 42770
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, x+123345, b+32)
	a = m.M
	goto d
D:
	p = l + 2
	goto b
E:
	p = l + 3
	goto b
g:
	be = m.G31
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be == e {
		goto m
	}
	bf = m.G30
	if e == bf {
		goto m
	}
	bg = m.G5
	if e != bg {
		goto F
	}
m:
	bh = m.G31
	Z = base.B2i32(e == bh)
G:
	if Z == 0 {
		goto n
	}
	bi = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ab == 0 {
		goto H
	}
	bk = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	f = bk
I:
	J = 1866
	if f == 0 {
		g = J
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = m.G36
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	if ac != bm {
		goto J
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K&1 == 0 {
		goto K
	}
	bo = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	d = bo
c:
	if d == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if ak == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al == 0 {
		goto p
	}
	by = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	h = by
q:
	if h == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bC = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[5])))
	if h != aq {
		goto L
	}
	as = 1
M:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if as != 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if aw != 0 {
		i = aw
		j = c
		goto h
	}
	g = 1867
a:
	aN = m.G1
	Fn388(m, aN+42751, g, aN+2422)
	a = m.M
	L = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == L {
		k = L
		goto j
	}
	i = L
	j = aO
h:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		k = i
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		k = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = k
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		q = k
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		q = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = k
	goto f
v:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto O
	}
	G = l2
	H = b + 72 + l2<<2
	U = T
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9 == 0 {
		p = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto P
	}
	I = V
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = I
	n = b + 72 + I<<2
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if ba == 0 {
		p = l
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bb != 0 {
		goto R
	}
	p = l + 1
	goto b
A:
	F = 0
	a7 = m.G1
	a8 = Fn524(m, l3, O, b+56, F, b+72, l2, r, a7+42770, F)
	a = m.M
	if a8 < F {
		goto d
	}
	goto v
k:
	if l2 != 2 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto g
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = 0
	a2 = m.G1
	a3 = Fn524(m, l3, O, b+56, C, b+72, l2, r, a2+42770, C)
	a = m.M
	if a3 < C {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
R:
	bc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bd == 0 {
		goto E
	}
	X = l + 4
	if X != 2 {
		l = X
		n = n + 16
		goto Q
	}
	goto g
F:
	Y = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto G
	}
	g = 1866
	goto a
w:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	g = aM
	goto a
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		g = v
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		g = v
		goto a
	}
	aL = u
	aM = v
	goto w
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if o != 0 {
		goto X
	}
	g = 1869
	goto a
H:
	bl = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	f = bl
	goto I
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != 0 {
		goto Z
	}
	ah = ag
aa:
	bx = m.Env.PyLong_FromLong(m, ah+-1)
	a = m.M
	d = bx
	goto c
J:
	bu = m.G35
	if ac != bu {
		goto ab
	}
	bN = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bv = m.Env.PyFloat_FromDouble(m, base.F64_add(bN, float64(-1)))
	a = m.M
	d = bv
	goto c
K:
	ae = K & 2
	af = int32(uint32(K) >> 3)
	if af == 1 {
		goto Y
	}
	if af != 2 {
		goto ac
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	aY = bL<<30 | bM
	if ae != 0 {
		goto ad
	}
	aZ = aY
ae:
	bp = m.Env.PyLong_FromLongLong(m, aZ+-1)
	a = m.M
	d = bp
	goto c
ac:
	bq = m.G36
	br = *(*int32)(unsafe.Add(a, uint32(bq)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	d = bt
	goto c
ad:
	aZ = 0 - aY
	goto ae
ab:
	bw = m.Env.PyNumber_Subtract(m, e, ad)
	a = m.M
	d = bw
	goto c
Z:
	ah = 0 - ag
	goto aa
af:
	u = h
	v = 1866
	goto x
o:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if d == 0 {
		g = J
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		g = J
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	aD = 1866
	if aC == 0 {
		aL = d
		aM = aD
		goto w
	}
	g = aD
	goto a
p:
	if aj == 0 {
		goto ag
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if bz != 0 {
		bA = Fn534(m, f, d)
		a = m.M
		h = bA
		goto q
	}
ag:
	bB = Fn535(m, f, d)
	a = m.M
	h = bB
	goto q
L:
	ar = m.Env.PyUnicode_Contains(m, aq, h)
	a = m.M
	if ar < 0 {
		goto af
	}
	as = base.B2i32(ar != 0)
	goto M
X:
	t = m.Env.PyNumber_Negative(m, o)
	a = m.M
	if t == 0 {
		u = o
		v = 1869
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		i = t
		j = c
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		i = t
		j = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = t
	j = c
	goto h
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, W, a9, v, X, G, Y, H, Z, I, ba, bb, J, aa, K int32
	var ab, w, bc, bd, be, L, bf, bg, ac, N, O, ad, bh, ae, af, P int32
	var j, k, bi, bj, bk, bl, ag, c, ah, ai, bm, Q, bn, n, aj, ak int32
	var bo, bp, bq, al, d, br, bs, x, f, am, an, ao, ap, bt, bu, aq int32
	var bv, R, bw, ar, g, o, p, as, at, au, y, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, bx, S, by, q, aE, aF, bz, bA, bB, aG, e, bC int32
	var bD, T, U, aH, aI, aJ, aK, l, aL, r, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, z, V, aU, aV, h, i, aW, s, A, aX, aY, B, aZ, a0 int32
	var C, a1, a2, t, D, bE, bF, bG, E, a3, a4, F, a5, a6, a7, u int32
	var bH int64
	_, _ = be, bG
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bH = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto l
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 57227
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+123345, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a7 = m.G1
	Fn388(m, a7+57208, 4391, a7+2422)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 57227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, D+123345, b+32)
	a = m.M
	goto c
D:
	t = j + 2
	goto b
E:
	t = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
F:
	ai = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	Q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bm, Q, bn)
	a = m.M
	if n == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		d = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	d = n
n:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G43
	if br != bs {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
I:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an + 1
J:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bt = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[11])))
	if aq == 0 {
		goto K
	}
	g = aq
	o = x
	p = f
	as = b + 64
	at = 2
L:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
M:
	y = m.Env.PyObject_Vectorcall(m, o, as, at, g)
	a = m.M
	if p == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if y != 0 {
		goto N
	}
	h = 4401
	i = c
a:
	aW = m.G1
	Fn388(m, aW+57208, h, aW+2422)
	a = m.M
	s = 0
	A = i
O:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		u = s
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		u = s
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		u = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = s
	goto e
s:
	ac = (2 - l2) & 3
	if ac == 0 {
		P = l2
		goto P
	}
	N = l2
	O = b + 56 + l2<<2
	ad = ac
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if bh == 0 {
		t = N
		goto b
	}
	ae = N + 1
	af = ad + -1
	if af != 0 {
		N = ae
		O = O + 4
		ad = af
		goto Q
	}
	P = ae
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = P
	k = b + 56 + P<<2
R:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if bi == 0 {
		t = j
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bj != 0 {
		goto S
	}
	t = j + 1
	goto b
A:
	L = 0
	bf = m.G1
	bg = Fn524(m, l3, X, b+64, L, b+56, l2, v, bf+57227, L)
	a = m.M
	if bg < L {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto f
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = 0
	ba = m.G1
	bb = Fn524(m, l3, X, b+64, I, b+56, l2, v, ba+57227, I)
	a = m.M
	if bb < I {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto m
S:
	bk = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bk == 0 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bl == 0 {
		goto E
	}
	ag = j + 4
	if ag != 2 {
		j = ag
		k = k + 16
		goto R
	}
	goto f
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto t
	}
	bo = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ak, bp)
	a = m.M
	if bq != 0 {
		goto X
	}
	h = 4401
	i = c
	goto a
t:
	al = Fn410(m, Q)
	a = m.M
	if al != 0 {
		d = al
		goto n
	}
	h = 4401
	i = c
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
j:
	h = 4402
	i = y
	goto a
u:
	V = 4401
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		h = V
		i = c
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		h = V
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = V
	i = c
	goto a
K:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	z = x
	goto u
H:
	bv = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[11])))
	if ar == R {
		z = d
		goto u
	}
	g = ar
	o = d
	p = R
	as = b + 68
	at = -2147483647
	goto L
N:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aD = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[12])))
	by = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bx, S, by)
	a = m.M
	if q == 0 {
		goto Y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		e = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
	e = q
x:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G43
	if bC == bD {
		goto Z
	}
	l = 0
	aL = b + 68
	r = e
	aM = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aN = Fn399(m, r, aL, aM)
	a = m.M
	if l == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if aN == 0 {
		goto j
	}
	s = aN
	A = y
	goto O
Y:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ab
	}
	bz = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aF, bA)
	a = m.M
	if bB == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aG = Fn410(m, S)
	a = m.M
	if aG == 0 {
		goto j
	}
	e = aG
	goto x
Z:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	l = U
	aL = b + 64
	r = T
	aM = 2
	goto aa
}
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, Z, be, z, aa, L, ab, N, ac, O, bf, bg, P, ad, Q int32
	var ae, A, bh, bi, bj, R, bk, bl, af, S, T, ag, bm, ah, ai, U int32
	var n, o, bn, bo, bp, bq, aj, br, ak, al, bs, am, c, d, an, B int32
	var ao, bt, bu, ap, V, bv, aq, ar, bw, bx, by, bz, bA, bB, bC, bD int32
	var as, at, bE, f, v, e, au, av, aw, bF, bG, ax, W, ay, az, aA int32
	var aB, bH, bI, bJ, bK, bL, bM, bN, bO, w, aC, aD, bP, C, X, aE int32
	var g, bQ, bR, aF, aG, aH, aI, bS, bT, bU, bV, Y, h, p, aJ, aK int32
	var aL, aM, q, aN, aO, aP, aQ, aR, aS, aT, aU, aV, r, i, s, j int32
	var t, u, aW, D, E, F, aX, aY, k, l, aZ, a0, G, a1, a2, H int32
	var a3, a4, x, I, bW, bX, bY, J, a5, a6, K, a7, a8, a9, y int32
	var bZ, b0, b1, ba, bb int64
	var b2, bc float64
	_, _ = bj, bY
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bZ = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto n
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 7207
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30434
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+123345, b)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	a9 = m.G1
	Fn388(m, a9+7196, 5791, a9+2422)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 7207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30434
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, I+123345, b+32)
	a = m.M
	goto d
C:
	x = n + 2
	goto a
D:
	x = n + 3
	goto a
g:
	br = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = 0
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = m.Env.PyNumber_Lshift(m, bs, am)
	a = m.M
	if c != 0 {
		goto E
	}
	an = 0
F:
	B = 0
	r = B
	i = B
	s = an
	j = B
	t = B
	u = 5796
b:
	Fn368(m, s)
	a = m.M
	Fn368(m, r)
	a = m.M
	Fn368(m, t)
	a = m.M
	aW = m.G1
	Fn388(m, aW+7196, u, aW+2422)
	a = m.M
	if i == 0 {
		k = j
		l = al
		goto k
	}
	D = i
	E = j
	F = al
G:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		k = E
		l = F
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		k = E
		l = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = E
	l = F
k:
	if k == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		y = l
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		y = l
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		y = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	y = l
	goto f
p:
	af = (2 - l2) & 3
	if af == 0 {
		U = l2
		goto H
	}
	S = l2
	T = b + 72 + l2<<2
	ag = af
I:
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if bm == 0 {
		x = S
		goto a
	}
	ah = S + 1
	ai = ag + -1
	if ai != 0 {
		S = ah
		T = T + 4
		ag = ai
		goto I
	}
	U = ah
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = U
	o = b + 72 + U<<2
J:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn == 0 {
		x = n
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bo != 0 {
		goto K
	}
	x = n + 1
	goto a
z:
	R = 0
	bk = m.G1
	bl = Fn524(m, l3, aa, b+56, R, b+72, l2, z, bk+7207, R)
	a = m.M
	if bl < R {
		goto d
	}
	goto p
n:
	if l2 != 2 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto g
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bf = m.G1
	bg = Fn524(m, l3, aa, b+56, O, b+72, l2, z, bf+7207, O)
	a = m.M
	if bg < O {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto o
K:
	bp = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bp == 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bq == 0 {
		goto D
	}
	aj = n + 4
	if aj != 2 {
		n = aj
		o = o + 16
		goto J
	}
	goto g
P:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G36
	bu = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	if ao != bt {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto R
	}
	bv = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	f = bv
c:
	v = 5797
	if f != 0 {
		goto S
	}
	aC = 0
T:
	aD = 0
	r = aD
	i = c
	s = aC
	j = d
	t = aD
	u = v
	goto b
E:
	d = m.Env.PyNumber_Rshift(m, ak, am)
	a = m.M
	if d != 0 {
		goto P
	}
	an = c
	goto F
U:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq != 0 {
		goto V
	}
	at = as
W:
	bE = m.Env.PyLong_FromLong(m, at+-1)
	a = m.M
	f = bE
	goto c
Q:
	bB = m.G35
	if ao != bB {
		goto X
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = m.Env.PyFloat_FromDouble(m, base.F64_add(b2, float64(-1)))
	a = m.M
	f = bC
	goto c
R:
	aq = V & 2
	ar = int32(uint32(V) >> 3)
	if ar == 1 {
		goto U
	}
	if ar != 2 {
		goto Y
	}
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ba = b0<<30 | b1
	if aq != 0 {
		goto Z
	}
	bb = ba
aa:
	bw = m.Env.PyLong_FromLongLong(m, bb+-1)
	a = m.M
	f = bw
	goto c
Y:
	bx = m.G36
	by = *(*int32)(unsafe.Add(a, uint32(bx)+48))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bA = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	f = bA
	goto c
Z:
	bb = 0 - ba
	goto aa
X:
	bD = m.Env.PyNumber_Subtract(m, c, ap)
	a = m.M
	f = bD
	goto c
V:
	at = 0 - as
	goto W
q:
	aV = 0
	r = aU
	i = c
	s = aV
	j = d
	t = aV
	u = v
	goto b
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G36
	if bQ != bR {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF&1 == 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		h = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	h = d
r:
	p = Fn590(m, g, h, 0)
	a = m.M
	if p != 0 {
		goto ad
	}
	r = g
	i = c
	s = h
	j = d
	t = 0
	u = v
	goto b
s:
	if 1073741823 < X {
		g = C
		goto h
	}
	aE = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		g = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = C
	goto h
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	C = w
	X = bP
	goto s
S:
	e = Fn702(m, ak, f)
	a = m.M
	if e == 0 {
		aU = f
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = m.G36
	bG = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[15])))
	if aw != bF {
		goto af
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W&1 == 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay <= 1073741823 {
		goto ah
	}
	g = e
	goto h
i:
	if w != 0 {
		goto ae
	}
	aC = e
	goto T
af:
	bM = m.G35
	if aw != bM {
		goto ai
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bN = m.Env.PyFloat_FromDouble(m, base.F64_add(bc, bc))
	a = m.M
	w = bN
	goto i
ag:
	if W&-8 != 8 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if W&2 != 0 {
		goto ak
	}
	aB = aA
al:
	bH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(aB)<<1)
	a = m.M
	w = bH
	goto i
ah:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	C = e
	X = az
	goto s
aj:
	bI = m.G36
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+48))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ax, e)
	a = m.M
	w = bL
	goto i
ak:
	aB = 0 - aA
	goto al
ai:
	bO = m.Env.PyNumber_Multiply(m, ax, e)
	a = m.M
	w = bO
	goto i
u:
	if Y == 0 {
		aU = g
		goto q
	}
	h = Y
	goto r
ab:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[4])))
	bV = m.Env.PyNumber_And(m, d, bU)
	a = m.M
	Y = bV
	goto u
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF&2 == 0 {
		aI = aH
		goto am
	}
	aI = 1073741824 - aH
am:
	bS = m.Env.PyLong_FromLong(m, aI&1)
	a = m.M
	Y = bS
	goto u
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	q = Fn885(m, p, c)
	a = m.M
	if q == 0 {
		aN = 0
		r = aN
		i = c
		s = aN
		j = d
		t = p
		u = v
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aQ = 0
	aR = Fn590(m, d, q, aQ)
	a = m.M
	if aR == 0 {
		r = aQ
		i = c
		s = q
		j = d
		t = 0
		u = v
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	D = c
	E = d
	F = aR
	goto G
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a9, b, ba, J, K, X, L, bb, bc, n, A, bd, be, bf, B int32
	var Y, e, Z, g, C, bg, bh, bi, aa, ab, bj, ac, bk, bl, bm, ad int32
	var bn, bo, ae, bp, af, ag, ah, ai, o, aj, ak, bq, br, N, O, al int32
	var am, bs, D, E, q, P, Q, h, an, ao, ap, c, d, F, bt, r int32
	var aq, ar, as, f, at, au, av, bu, bv, aw, ax, bw, R, bx, s, ay int32
	var az, by, bz, bA, aA, i, bB, bC, S, T, aB, aC, aD, aE, p, t int32
	var aF, aG, bD, aH, aI, aJ, aK, U, u, bE, V, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, v, w, x, aT, aU, aV, aW, j, k, aX, aY, aZ, a0 int32
	var y, G, a1, a2, H, a3, a4, a5, l, I, a6, a7, a8, z int32
	var bF int64
	_, _, _ = bf, bi, bm
	W = 0
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ba = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == W {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 62930
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 123923
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, C+123345, b+16)
	a = m.M
a:
	a8 = m.G1
	Fn1370(m, a8+62916, 1150, a8+2819)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		z = l
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		z = l
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		z = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = l
	goto e
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	a5 = m.G1
	Fn1370(m, a5+62916, y, a5+2819)
	a = m.M
	l = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bj = m.G5
	if e != bj {
		goto E
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 25335
	bk = m.G4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, ac+123566, b)
	a = m.M
F:
	j = 0
	k = 1157
d:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if j == 0 {
		y = k
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		y = k
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		y = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = k
	goto c
G:
	if n == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
j:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto D
	}
	y = 1155
	goto c
q:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	e = B
	goto j
r:
	L = 0
	bb = m.G1
	bc = Fn1495(m, l3, l1+l2<<2, b+72, L, b+68, l2, J, bb+62930, L)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bc < L {
		goto G
	}
	if l2 != 0 {
		e = n
		goto j
	}
	if n != 0 {
		e = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 62930
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 123923
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, A+123345, b+48)
	a = m.M
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto r
t:
	ap = 0
	c = ap
	d = ap
	F = b + 88
k:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	bt = Fn1509(m, h, an, b+92, b+88, b+84, ao)
	a = m.M
	switch bt + 1 {
	case 0:
		v = c
		w = d
		x = 1157
		goto u
	case 1:
		goto J
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == as {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+87)))
	if bv&16 == av {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	u = f
M:
	bE = m.Env.PyDict_SetItem(m, g, r, u)
	a = m.M
	if bE != 0 {
		goto f
	}
	V = b + 84
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		c = r
		d = f
		F = V
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		c = r
		d = f
		F = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = r
	d = f
	F = V
	goto k
v:
	h = o
	an = 0
	ao = ai
	goto t
E:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G9
	bo = m.G1
	if ad == bn {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	bp = m.G28
	if ad != bp {
		goto O
	}
N:
	af = m.Env.PyDict_Size(m, e)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		q = e
		P = af
		Q = 1
		goto w
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + ah
	q = e
	P = af
	Q = ah
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	if q != 0 {
		h = q
		an = P
		ao = Q
		goto t
	}
	goto F
O:
	if ae == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ai = 0
	o = m.Env.PyObject_VectorcallMethod(m, ae, b+72, int32(-2147483647), ai)
	a = m.M
	if o != 0 {
		goto Q
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	j = aj
	k = 1157
	goto d
g:
	q = D
	P = E
	Q = 0
	goto w
P:
	bs = m.Env.PyObject_GetIter(m, e)
	a = m.M
	D = bs
	E = 0
	goto g
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bq = m.G21
	if ak == bq {
		goto v
	}
	br = m.G20
	if ak == br {
		goto v
	}
	N = m.Env.PyObject_GetIter(m, o)
	a = m.M
	O = 0
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		D = N
		E = O
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		D = N
		E = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	D = N
	E = O
	goto g
u:
	if v == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if w == 0 {
		j = h
		k = x
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		j = h
		k = x
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		j = h
		k = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = h
	k = x
	goto d
f:
	v = r
	w = f
	x = 1156
	goto u
J:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if c == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		l = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		l = g
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		l = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = g
	goto b
K:
	ax = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[18])))
	R = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if s == 0 {
		goto R
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		i = s
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	i = s
y:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G43
	if bB == bC {
		goto S
	}
	p = 0
	t = i
	aF = -2147483647
	aG = b + 76
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	bD = Fn1362(m, t, aG, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	if p == 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	u = U
	goto M
R:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto U
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, az, bz)
	a = m.M
	if bA == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aA = Fn1373(m, R)
	a = m.M
	if aA == 0 {
		goto f
	}
	i = aA
	goto y
S:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
V:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
W:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	p = T
	t = S
	aF = 2
	aG = b + 72
	goto T
}
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, bo, b, y, bp, bq, ab, br, bs, bt, ac, bu, Q, bv, z, ad int32
	var ae, bw, bx, by, af, ag, i, bz, ah, bA, ai, bB, bC, c, A, R int32
	var S, aj, ak, al, bD, am, bE, e, an, ao, bF, bG, bH, bI, bJ, bK int32
	var ap, T, bL, aq, bM, bN, f, ar, bO, as, U, bP, at, bQ, bR, g int32
	var bS, bT, V, W, au, av, aw, ax, j, h, ay, az, bU, bV, bW, r int32
	var aA, B, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, bX, H, aR, aS, I, bY, bZ, b0, aT, b1, k, aU, b2, J int32
	var b3, aV, b4, aW, b5, b6, s, b7, b8, t, aX, b9, ca, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, l, n, o, p, q, bb int32
	var bc, C, D, E, F, G, X, Y, Z, bd, K, L, N, O, P, be int32
	var bf, u, v, w, x, bg, bh, bi, bj, bk, bl, d, cb, bm, cc, bn int32
	_, _ = bE, bJ
	aa = 0
	bo = m.G0
	b = bo - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bp {
	case 0:
		goto A
	case 1:
		goto B
	default:
		bn = aa
	}
C:
	m.G0 = b + 48
	return bn
m:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bn = cc
	goto C
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto m
a:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cb == 0 {
		goto e
	}
	Fn2880(m, 0)
	a = m.M
	bm = m.G1
	Fn2373(m, bm+95476, d, bm+2299)
	a = m.M
	goto e
c:
	if x == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if v == 0 {
		d = u
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		d = u
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = u
	goto a
n:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		u = L
		v = N
		w = O
		x = P
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		u = L
		v = N
		w = O
		x = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = L
	v = N
	w = O
	x = P
	goto c
h:
	bd = 0
	K = X
	L = Y
	N = bd
	O = bd
	P = Z
	goto n
d:
	if C == 0 {
		u = D
		v = E
		w = F
		x = G
		goto c
	}
	K = C
	L = D
	N = E
	O = F
	P = G
	goto n
b:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		C = l
		D = o
		E = R
		F = p
		G = q
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		C = l
		D = o
		E = R
		F = p
		G = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	C = l
	D = o
	E = R
	F = p
	G = q
	goto d
D:
	if h == 0 {
		l = j
		n = e
		o = A
		p = g
		q = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		l = j
		n = e
		o = A
		p = g
		q = f
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		l = j
		n = e
		o = A
		p = g
		q = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = j
	n = e
	o = A
	p = g
	q = f
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = I
	bY = m.G5
	if I != bY {
		goto E
	}
	bZ = m.G63
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aT = 0
	b1 = m.G5
	Fn2408(m, b0, aT, aT, b1)
	a = m.M
	d = 277
	goto a
j:
	bz = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[22])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ai == 0 {
		goto F
	}
	bB = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	c = bB
G:
	A = 273
	R = 0
	if c != 0 {
		goto H
	}
	S = 0
	l = S
	n = i
	o = A
	p = S
	q = S
	goto b
B:
	if l2 != 0 {
		goto I
	}
	d = 273
	goto a
A:
	bq = m.G5
	if l2 == bq {
		goto J
	}
	ab = 272
	if l2 == 0 {
		d = ab
		goto a
	}
	br = m.G1
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+78268)
	a = m.M
	d = ab
	goto a
J:
	ac = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	Q = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bu, Q, bv)
	a = m.M
	if z == 0 {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		i = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
	i = z
	goto j
K:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ae, bx)
	a = m.M
	if by != 0 {
		goto L
	}
	d = 273
	goto a
o:
	af = Fn2376(m, Q)
	a = m.M
	if af != 0 {
		i = af
		goto j
	}
	d = 273
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ag {
		I = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag + 1
	I = l2
	goto i
F:
	bC = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	c = bC
	goto G
H:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	al = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[23])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	bE = m.Env.PyObject_GetOptionalAttr(m, bD, am, b+16)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto M
	}
	an = 0
	ao = 274
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF != 0 {
		X = c
		Y = ao
		Z = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	bG = m.G1
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+89092, b)
	a = m.M
	X = c
	Y = ao
	Z = an
	goto h
M:
	bK = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[25])))
	T = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aq == 0 {
		goto N
	}
	bM = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, T, ap)
	a = m.M
	f = bM
O:
	if f != 0 {
		goto P
	}
	ar = 0
	l = c
	n = e
	o = 274
	p = ar
	q = ar
	goto b
N:
	bN = m.Env.PyObject_GetAttr(m, T, ap)
	a = m.M
	f = bN
	goto O
P:
	bO = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[26])))
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if at == 0 {
		goto Q
	}
	bQ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, U, as)
	a = m.M
	g = bQ
R:
	if g != 0 {
		goto S
	}
	l = c
	n = e
	o = 274
	p = 0
	q = f
	goto b
Q:
	bR = m.Env.PyObject_GetAttr(m, U, as)
	a = m.M
	g = bR
	goto R
S:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G43
	if bS == bT {
		goto T
	}
	j = c
	h = 0
	ay = b + 16 | 4
	az = -2147483645
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	bU = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	bW = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[27])))
	if r == 0 {
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
V:
	B = m.Env.PyObject_Vectorcall(m, j, ay, az, r)
	a = m.M
	if h == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aN = 273
	if B == 0 {
		d = aN
		goto a
	}
	aO = Fn2879(m, l0, B, b+44)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if aO == 1 {
		goto W
	}
	if aO != 0 {
		d = aN
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	I = bX
	goto i
T:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
X:
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	j = V
	h = W
	ay = b + 16
	az = 4
	goto U
W:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
E:
	k = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		J = k
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	J = b2
Z:
	b3 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[26])))
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aW == 0 {
		goto aa
	}
	b5 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, J, aV)
	a = m.M
	s = b5
ab:
	if s != 0 {
		goto ac
	}
	X = k
	Y = 279
	Z = 0
	goto h
aa:
	b6 = m.Env.PyObject_GetAttr(m, J, aV)
	a = m.M
	s = b6
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	b8 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
	if t == 0 {
		a6 = k
		a7 = s
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aX + 1
ae:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[29])))
	aY = m.Env.PyObject_VectorcallMethod(m, ca, b+16, int32(-2147483646), t)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if aY != 0 {
		goto af
	}
	a5 = 0
	a6 = a5
	a7 = a5
ad:
	a8 = 0
	C = a6
	D = 279
	E = a7
	F = a8
	G = a8
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	goto e
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a5, b, Q, D, E, R, F, S, a6, a7, T, a8, U, a9, V int32
	var s, ba, G, bb, H, W, I, X, bc, Y, bd, Z, t, be, bf, bg int32
	var n, c, aa, bh, ab, bi, J, bj, o, ac, ad, bk, bl, bm, ae, e int32
	var bn, af, bo, ag, bp, bq, d, ah, ai, aj, br, bs, K, f, ak, L int32
	var al, am, an, bt, bu, u, i, ao, ap, aq, ar, bv, as, N, bw, at int32
	var au, j, p, q, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, k, g, h, aJ, aK, aL, aM, aN, aO, aP, O, aQ, v, w int32
	var aR, aS, l, x, aT, aU, y, aV, aW, aX, z, bx, by, bz, A, aY int32
	var aZ, B, a0, a1, C, a2, a3, a4, r int32
	var bA, bB int64
	_, _ = bg, bz
	P = 0
	a5 = m.G0
	b = a5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == P {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 60647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, t+123345, b)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a4 = m.G1
	Fn2373(m, a4+60622, 481, a4+2299)
	a = m.M
	r = 0
b:
	m.G0 = b + 96
	return r
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 60647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30434
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, z+123345, b+32)
	a = m.M
	goto f
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
C:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[20])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[32])))
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bi, J, bj)
	a = m.M
	if o == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		e = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	e = o
r:
	bn = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33])))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ag == 0 {
		goto E
	}
	bp = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	d = bp
F:
	if d != 0 {
		goto G
	}
	k = c
	g = e
	h = 0
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if h == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	aP = m.G1
	Fn2373(m, aP+60622, 483, aP+2299)
	a = m.M
	O = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ == O {
		l = O
		goto j
	}
	v = aQ
	w = O
H:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		l = w
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		l = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = w
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		r = l
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		r = l
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		r = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = l
	goto b
n:
	if l2 != 2 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	bc = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Y {
		goto K
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	n = Z
	goto c
o:
	a6 = m.G1
	a7 = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, D, a6+60647)
	a = m.M
	if a7 < 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		s = T
		goto L
	}
	a8 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < U {
		goto M
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = U + 1
M:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	s = V
L:
	if 1 < uint32(l2) {
		n = s
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ba == 0 {
		aX = l2
		goto q
	}
	G = l2 + 1
	if G == 2 {
		n = s
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+80+G<<2)))
	if bb == 0 {
		aX = G
		goto q
	}
	n = s
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto o
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto p
t:
	aI = 0
	k = c
	g = aI
	h = aI
	goto d
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto P
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ad, bl)
	a = m.M
	if bm == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ae = Fn2376(m, J)
	a = m.M
	if ae == 0 {
		goto t
	}
	e = ae
	goto r
E:
	bq = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	d = bq
	goto F
G:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	K = 0
	f = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), K)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto l
	}
	L = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		am = L
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al
R:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if f == 0 {
		k = c
		g = K
		h = 0
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G43
	if bt != bu {
		goto S
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
T:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
U:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bv = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[28])))
	if as == 0 {
		goto V
	}
	au = b + 64
	j = as
	p = u
	q = i
	av = 2
W:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
X:
	ax = m.Env.PyObject_Vectorcall(m, p, au, av, j)
	a = m.M
	if q == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if ax == 0 {
		goto e
	}
	v = c
	w = ax
	goto H
Y:
	k = c
	g = 0
	h = f
	goto d
V:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	k = u
	g = K
	h = f
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bw = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[28])))
	if at == N {
		goto Y
	}
	au = b + 68
	j = at
	p = c
	q = N
	av = -2147483647
	goto W
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aX, b, K, z, A, L, B, N, aY, aZ, O, a0, P, a1, Q int32
	var o, a2, C, a3, D, R, E, S, a4, T, a5, U, p, a6, a7, a8 int32
	var q, a9, V, ba, f, bb, W, bc, bd, c, X, be, g, Y, bf, bg int32
	var j, Z, aa, ab, ac, ad, ae, af, bh, F, bi, k, ag, ah, bj, bk int32
	var bl, ai, d, bm, aj, bn, ak, bo, bp, h, bq, br, G, H, al, am int32
	var an, ao, l, i, ap, aq, bs, ar, as, at, au, av, aw, ax, ay, I int32
	var az, aA, aB, aC, aD, aE, aF, r, aG, aH, aI, e, s, aJ, aK, t int32
	var aL, aM, u, aN, aO, aP, v, bt, bu, bv, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, n int32
	var bw, bx int64
	_, _ = a8, bv
	J = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	if l3 == J {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto g
	}
	if z == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 92659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30434
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, p+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aW = m.G1
	Fn2373(m, aW+92634, 612, aW+2299)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+123345, b+32)
	a = m.M
	goto g
e:
	a9 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if W == 0 {
		goto z
	}
	bc = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = bc
A:
	if c == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	be = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[38])))
	if g == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
E:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[39])))
	j = m.Env.PyObject_VectorcallMethod(m, bg, b+80, int32(-2147483646), g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if j == 0 {
		goto b
	}
	af = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[40])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bh, F, bi)
	a = m.M
	if k == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		d = k
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	d = k
t:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto G
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, f, aj)
	a = m.M
	h = bo
H:
	if h == 0 {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G43
	if bq == br {
		goto J
	}
	l = d
	i = 0
	ap = b + 80 | 4
	aq = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	ar = Fn2369(m, l, ap, aq)
	a = m.M
	if i == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ar == 0 {
		goto a
	}
	r = ar
L:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		e = r
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		e = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = r
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		n = e
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		n = e
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = e
	goto d
m:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	a4 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < T {
		goto O
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	q = U
	goto e
n:
	aY = m.G1
	aZ = Fn2868(m, l3, l1+l2<<2, b+80, b+64, l2, z, aY+92659)
	a = m.M
	if aZ < 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		o = O
		goto P
	}
	a0 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < P {
		goto Q
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = P + 1
Q:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	o = Q
P:
	if 1 < uint32(l2) {
		q = o
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if a2 == 0 {
		aP = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		q = o
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if a3 == 0 {
		aP = C
		goto p
	}
	q = o
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto n
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto o
z:
	bd = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = bd
	goto A
B:
	aI = m.G1
	Fn2373(m, aI+92634, 618, aI+2299)
	a = m.M
	e = 0
	goto f
a:
	aF = m.G1
	Fn2373(m, aF+92634, 619, aF+2299)
	a = m.M
	r = 0
	goto L
I:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	aC = m.G1
	Fn2373(m, aC+92634, 618, aC+2299)
	a = m.M
	e = 0
	goto f
D:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto b
	}
	I = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		aA = I
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto b
	}
	aA = az
T:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
F:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto U
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ah, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ai = Fn2376(m, F)
	a = m.M
	if ai == 0 {
		goto a
	}
	d = ai
	goto t
G:
	bp = m.Env.PyObject_GetAttr(m, f, aj)
	a = m.M
	h = bp
	goto H
J:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
W:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	l = G
	i = H
	ap = b + 80
	aq = 4
	goto K
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aX, b, K, z, A, L, B, N, aY, aZ, O, a0, P, a1, Q int32
	var o, a2, C, a3, D, R, E, S, a4, T, a5, U, p, a6, a7, a8 int32
	var q, a9, V, ba, f, bb, W, bc, bd, c, X, be, g, Y, bf, bg int32
	var j, Z, aa, ab, ac, ad, ae, af, bh, F, bi, k, ag, ah, bj, bk int32
	var bl, ai, d, bm, aj, bn, ak, bo, bp, h, bq, br, G, H, al, am int32
	var an, ao, l, i, ap, aq, bs, ar, as, at, au, av, aw, ax, ay, I int32
	var az, aA, aB, aC, aD, aE, aF, r, aG, aH, aI, e, s, aJ, aK, t int32
	var aL, aM, u, aN, aO, aP, v, bt, bu, bv, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, n int32
	var bw, bx int64
	_, _ = a8, bv
	J = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	if l3 == J {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto g
	}
	if z == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 92628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30434
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, p+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aW = m.G1
	Fn2373(m, aW+92603, 909, aW+2299)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30434
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+123345, b+32)
	a = m.M
	goto g
e:
	a9 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if W == 0 {
		goto z
	}
	bc = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = bc
A:
	if c == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	be = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[38])))
	if g == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
E:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[42])))
	j = m.Env.PyObject_VectorcallMethod(m, bg, b+80, int32(-2147483646), g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if j == 0 {
		goto b
	}
	af = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[40])))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bh, F, bi)
	a = m.M
	if k == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		d = k
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	d = k
t:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto G
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, f, aj)
	a = m.M
	h = bo
H:
	if h == 0 {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G43
	if bq == br {
		goto J
	}
	l = d
	i = 0
	ap = b + 80 | 4
	aq = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	ar = Fn2369(m, l, ap, aq)
	a = m.M
	if i == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ar == 0 {
		goto a
	}
	r = ar
L:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		e = r
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		e = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = r
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		n = e
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		n = e
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = e
	goto d
m:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	a4 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < T {
		goto O
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	q = U
	goto e
n:
	aY = m.G1
	aZ = Fn2868(m, l3, l1+l2<<2, b+80, b+64, l2, z, aY+92628)
	a = m.M
	if aZ < 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		o = O
		goto P
	}
	a0 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < P {
		goto Q
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = P + 1
Q:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	o = Q
P:
	if 1 < uint32(l2) {
		q = o
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if a2 == 0 {
		aP = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		q = o
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+64+C<<2)))
	if a3 == 0 {
		aP = C
		goto p
	}
	q = o
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto n
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto o
z:
	bd = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = bd
	goto A
B:
	aI = m.G1
	Fn2373(m, aI+92603, 912, aI+2299)
	a = m.M
	e = 0
	goto f
a:
	aF = m.G1
	Fn2373(m, aF+92603, 913, aF+2299)
	a = m.M
	r = 0
	goto L
I:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	aC = m.G1
	Fn2373(m, aC+92603, 912, aC+2299)
	a = m.M
	e = 0
	goto f
D:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto b
	}
	I = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		aA = I
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto b
	}
	aA = az
T:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
F:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto U
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ah, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ai = Fn2376(m, F)
	a = m.M
	if ai == 0 {
		goto a
	}
	d = ai
	goto t
G:
	bp = m.Env.PyObject_GetAttr(m, f, aj)
	a = m.M
	h = bp
	goto H
J:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
W:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	l = G
	i = H
	ap = b + 80
	aq = 4
	goto K
}
func Fn8302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a3, b, a4, C, D, O, a5, a6, i, u, a7, a8, a9, v, P int32
	var h, Q, ba, E, bb, p, R, w, bc, bd, be, S, T, U, bf, bg int32
	var bh, V, W, f, bi, X, bj, Y, bk, bl, d, Z, aa, bm, ab, bn int32
	var ac, bo, bp, j, bq, br, F, G, ad, ae, af, ag, q, k, ah, ai int32
	var x, aj, ak, al, am, an, ao, ap, aq, ar, bs, H, bt, r, as, at int32
	var bu, bv, bw, au, av, aw, ax, g, bx, ay, by, az, bz, bA, e, aA int32
	var aB, bB, aC, bC, aD, bD, bE, l, bF, bG, I, J, aE, aF, aG, aH int32
	var n, s, aI, aJ, y, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, z, A, aY, aZ, K, L, c, a0, o, B, a1, a2, t int32
	var bH int64
	_, _ = a9, be
	N = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a4 = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	if l3 == N {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 3075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 123923
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+123345, b)
	a = m.M
b:
	W = m.G1
	Fn8197(m, W+3046, 110, W+2113)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = o
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		t = o
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = o
	goto c
a:
	a0 = m.G1
	Fn8197(m, a0+3046, c, a0+2113)
	a = m.M
	o = 0
	goto d
e:
	bi = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[46])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Y == 0 {
		goto A
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	d = bk
B:
	if d != 0 {
		goto C
	}
	z = 111
	A = f
D:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		c = z
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		c = z
		goto a
	}
	K = z
	L = A
l:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = K
	goto a
E:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto m
	}
	bf = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, U, bg)
	a = m.M
	if bh != 0 {
		goto F
	}
	c = 111
	goto a
G:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	Q = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, E, bb)
	a = m.M
	if p == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	f = p
	goto e
j:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	h = v
	goto f
k:
	a5 = m.G1
	a6 = Fn8286(m, l3, l1+l2<<2, b+56, b+52, l2, C, a5+3075)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		h = i
		goto f
	}
	if i != 0 {
		h = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 3075
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+123345, b+32)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto k
m:
	V = Fn8199(m, E)
	a = m.M
	if V != 0 {
		f = V
		goto e
	}
	c = 111
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
A:
	bl = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	d = bl
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bm = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[47])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ac == 0 {
		goto J
	}
	bo = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, h, ab)
	a = m.M
	j = bo
K:
	if j == 0 {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G43
	if bq == br {
		goto M
	}
	q = d
	k = 0
	ah = b + 60
	ai = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	x = Fn8195(m, q, ah, ai)
	a = m.M
	if k == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if x != 0 {
		goto O
	}
	c = 111
	goto a
J:
	bp = m.Env.PyObject_GetAttr(m, h, ab)
	a = m.M
	j = bp
	goto K
h:
	bx = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[46])))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if az == 0 {
		goto P
	}
	bz = m.T0[az].(func(*base.Module, int32, int32) int32)(m, g, ay)
	a = m.M
	e = bz
Q:
	if e != 0 {
		goto R
	}
	z = 112
	A = g
	goto D
L:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= 1073741823 {
		goto S
	}
	c = 111
	goto a
M:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
U:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	q = F
	k = G
	ah = b + 56
	ai = 2
	goto N
O:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	ar = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[48])))
	bt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bs, H, bt)
	a = m.M
	if r == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		g = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	g = r
	goto h
V:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto s
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, at, bv)
	a = m.M
	if bw != 0 {
		goto W
	}
	c = 112
	goto a
s:
	au = Fn8199(m, H)
	a = m.M
	if au != 0 {
		g = au
		goto h
	}
	c = 112
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	ax = 111
	if aw != 0 {
		c = ax
		goto a
	}
	K = ax
	L = d
	goto l
P:
	bA = m.Env.PyObject_GetAttr(m, g, ay)
	a = m.M
	e = bA
	goto Q
R:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[49])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aD == 0 {
		goto X
	}
	bD = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	l = bD
Y:
	if l == 0 {
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G43
	if bF == bG {
		goto aa
	}
	n = 0
	s = e
	aI = b + 60
	aJ = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	y = Fn8195(m, s, aI, aJ)
	a = m.M
	if n == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if y != 0 {
		goto ac
	}
	c = 112
	goto a
X:
	bE = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	l = bE
	goto Y
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV <= 1073741823 {
		goto ad
	}
	c = 112
	goto a
aa:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aE + 1
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aF + 1
af:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	n = J
	s = I
	aI = b + 56
	aJ = 2
	goto ab
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		o = aS
		goto d
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	o = aU
	goto d
ad:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	aX = 112
	if aW == 0 {
		K = aX
		L = e
		goto l
	}
	c = aX
	goto a
}
func Fn8790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, U, a2, z, V, H, W, I, X, J, a3, a4, K, Y, L int32
	var Z, A, a5, a6, a7, N, a8, a9, aa, O, P, ab, ba, ac, ad, Q int32
	var p, q, bb, bc, bd, be, ae, bf, i, af, v, j, ag, r, R, d int32
	var c, ah, ai, bg, bh, aj, bi, bj, bk, bl, ak, al, bm, am, bn, an int32
	var bo, bp, l, B, k, ao, ap, aq, bq, ar, br, as, bs, bt, n, at int32
	var au, av, bu, bv, aw, bw, bx, ax, w, ay, az, by, bz, aA, S, bA int32
	var aB, bB, bC, bD, aC, bE, T, bF, bG, bH, bI, aD, aE, bJ, o, aF int32
	var aG, aH, aI, f, g, h, e, aJ, aK, aL, aM, aN, s, t, u, aO int32
	var aP, aQ, aR, C, aS, aT, D, aU, aV, x, E, bK, bL, bM, F, aW int32
	var aX, G, aY, aZ, a0, y int32
	var bN int64
	_, _, _, _ = a7, bl, bD, bM
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	U = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	bN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 50813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30434
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, A+123345, b+32)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	a0 = m.G1
	Fn8628(m, a0+50809, 229, a0+775)
	a = m.M
	y = 0
f:
	m.G0 = b + 112
	return y
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E + 50813
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E + 30434
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, E+123345, b+64)
	a = m.M
	goto d
B:
	x = p + 2
	goto b
C:
	x = p + 3
	goto b
g:
	bf = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[52])))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
D:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = 0
	r = ag
	R = 16
	d = ag
E:
	c = *(*int32)(unsafe.Add(a, uint32(i+R)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
F:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G17
	if ai == bg {
		goto q
	}
	bh = m.G5
	if c == bh {
		goto q
	}
	aj = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 30500
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, aj+30205, b+16)
	a = m.M
	f = r
	g = d
	h = 234
	e = c
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if e == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aN = m.G1
	Fn8628(m, aN+50809, h, aN+775)
	a = m.M
	s = f
	t = 0
	u = g
s:
	if s == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		y = t
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		y = t
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		y = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = t
	goto f
t:
	aa = (2 - l2) & 3
	if aa == 0 {
		Q = l2
		goto G
	}
	O = l2
	P = b + 104 + l2<<2
	ab = aa
H:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba == 0 {
		x = O
		goto b
	}
	ac = O + 1
	ad = ab + -1
	if ad != 0 {
		O = ac
		P = P + 4
		ab = ad
		goto H
	}
	Q = ac
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = Q
	q = b + 104 + Q<<2
I:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if bb == 0 {
		x = p
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bc != 0 {
		goto J
	}
	x = p + 1
	goto b
y:
	N = 0
	a8 = m.G1
	a9 = Fn8746(m, l3, V, b+88, N, b+104, l2, z, a8+50813, N)
	a = m.M
	if a9 < N {
		goto d
	}
	goto t
o:
	if l2 != 2 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto g
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = 0
	a3 = m.G1
	a4 = Fn8746(m, l3, V, b+88, J, b+104, l2, z, a3+50813, J)
	a = m.M
	if a4 < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto p
J:
	bd = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bd == 0 {
		goto B
	}
	be = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if be == 0 {
		goto C
	}
	ae = p + 4
	if ae != 2 {
		p = ae
		q = q + 16
		goto I
	}
	goto g
O:
	f = c
	g = w
	h = 242
	e = k
	goto a
P:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		s = c
		t = j
		u = o
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
	s = c
	t = j
	u = o
	goto s
q:
	if r == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[53])))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if an == 0 {
		goto Q
	}
	bo = m.T0[an].(func(*base.Module, int32, int32) int32)(m, v, am)
	a = m.M
	l = bo
R:
	B = 235
	k = 0
	if l == k {
		f = c
		g = d
		h = B
		e = k
		goto a
	}
	ao = m.Env.PySequence_Contains(m, l, c)
	a = m.M
	if 0 <= ao {
		goto S
	}
	f = c
	g = d
	h = B
	e = l
	goto a
Q:
	bp = m.Env.PyObject_GetAttr(m, v, am)
	a = m.M
	l = bp
	goto R
S:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ao != 1 {
		o = d
		goto c
	}
	bq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[53])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if as == 0 {
		goto T
	}
	bs = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	n = bs
U:
	if n == 0 {
		f = c
		g = d
		h = B
		e = k
		goto a
	}
	at = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if 0 <= at {
		goto V
	}
	f = c
	g = d
	h = B
	e = n
	goto a
c:
	aF = R + 4
	if aF != 32 {
		r = c
		R = aF
		d = o
		goto E
	}
	goto P
T:
	bt = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	n = bt
	goto U
V:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if at != 1 {
		o = d
		goto c
	}
	bu = m.Env.PyObject_GetOptionalAttr(m, v, c, b+88)
	a = m.M
	if bu != 0 {
		goto W
	}
	bv = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aw {
		goto X
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aw + 1
X:
	bx = m.G5
	w = bx
Y:
	if d == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	by = m.G5
	if w != by {
		goto x
	}
	bz = m.Env.PyObject_HasAttrWithError(m, v, c)
	a = m.M
	aA = m.G5
	S = 240
	switch bz + 1 {
	case 0:
		f = c
		g = aA
		h = S
		e = k
		goto a
	case 1:
		o = aA
		goto c
	default:
	}
	bA = m.G5
	if c != bA {
		goto Z
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 60656
	bB = m.G4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, aB+123566, b)
	a = m.M
	aC = m.G5
	f = aC
	g = aC
	h = S
	e = k
	goto a
W:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax != 0 {
		w = ax
		goto Y
	}
	f = c
	g = d
	h = 236
	e = k
	goto a
x:
	bJ = m.Env.PyObject_SetAttr(m, j, c, w)
	a = m.M
	if bJ == -1 {
		goto O
	}
	o = w
	goto c
Z:
	bE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[54])))
	bF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if bG&4 == 0 {
		goto aa
	}
	bH = Fn8791(m, c, T)
	a = m.M
	aD = bH
ab:
	aE = m.G5
	switch aD + 1 {
	case 0:
		f = c
		g = aE
		h = S
		e = k
		goto a
	case 1:
		o = aE
		goto c
	default:
		goto x
	}
aa:
	bI = m.Env.PyUnicode_Tailmatch(m, c, T, int32(0), int32(2147483647), int32(-1))
	a = m.M
	aD = bI
	goto ab
}
func Fn9280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, bc, b, bd, D, E, T, F, be, bf, n, v, bg, bh, bi, w int32
	var U, c, V, G, bj, bk, d, W, X, Y, bl, bm, bn, bo, x, bp int32
	var bq, br, Z, aa, ab, ac, ad, ae, af, ag, H, bs, bt, r, ah, ai int32
	var bu, o, y, p, I, aj, ak, al, J, bv, am, bw, bx, z, an, by int32
	var bz, ao, K, bA, ap, L, aq, bB, g, ar, bC, N, bD, s, as, at int32
	var bE, bF, bG, au, av, aw, O, ax, h, bH, ay, bI, az, bJ, bK, j int32
	var A, aA, bL, bM, P, Q, aB, aC, aD, aE, q, t, aF, aG, aH, i int32
	var aI, aJ, aK, aL, aM, aN, aO, bN, bO, B, aP, R, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, e, f, a3, a4, a5, a6, k int32
	var l, a7, a8, C, a9, ba, bb, u int32
	var bP int64
	_, _ = bi, br
	S = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	bd = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == S {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 93021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 123923
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+123345, b)
	a = m.M
c:
	bb = m.G1
	Fn8947(m, bb+93001, 183, bb+967)
	a = m.M
	u = 0
e:
	m.G0 = b + 64
	return u
d:
	if k == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		u = l
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		u = l
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		u = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = l
	goto e
b:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 <= 1073741823 {
		goto C
	}
	k = r
	l = a4
	goto d
a:
	a3 = m.G1
	Fn8947(m, a3+93001, f, a3+967)
	a = m.M
	k = e
	l = 0
	goto d
n:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	e = a0
	f = a2
	goto a
h:
	bH = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if az == 0 {
		goto D
	}
	bJ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, h, ay)
	a = m.M
	j = bJ
E:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto F
	}
	if 1073741823 < A {
		goto o
	}
	aA = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bM = m.G43
	if bL == bM {
		goto G
	}
	q = 0
	t = j
	aF = b + 60
	aG = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aH = 0
	i = Fn8957(m, t, aF, aG, aH)
	a = m.M
	if q == aH {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aM = 190
	if i == 0 {
		e = g
		f = aM
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aN + 1
I:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	B = m.Env.PyObject_VectorcallMethod(m, bO, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto j
	}
	R = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		aR = R
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ
J:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if B == 0 {
		e = g
		f = aM
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		k = g
		l = aV
		goto d
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	k = g
	l = aX
	goto d
K:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		e = ab
		f = Y
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	O = 0
	ax = 184
	if aw == O {
		a0 = O
		a1 = d
		a2 = ax
		goto n
	}
	e = O
	f = ax
	goto a
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if ad != 0 {
		g = 0
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
L:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	r = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), H)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if r != 0 {
		goto M
	}
	e = H
	f = 185
	goto a
N:
	ab = 0
	ac = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ac < ab {
		goto K
	}
	ad = ac
	goto r
O:
	if n == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
P:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483647), G)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto v
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	Y = 184
	if d == 0 {
		e = G
		f = Y
		goto a
	}
	bl = m.G31
	if d == bl {
		goto w
	}
	bm = m.G30
	if d == bm {
		goto w
	}
	bn = m.G5
	if d != bn {
		goto N
	}
w:
	bo = m.G31
	ad = base.B2i32(d == bo)
	goto r
l:
	if l2 != 1 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto k
m:
	F = 0
	be = m.G1
	bf = Fn9245(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, be+93021, F)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < F {
		goto O
	}
	if l2 != 0 {
		c = n
		goto k
	}
	if n != 0 {
		c = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 93021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+123345, b+32)
	a = m.M
	goto c
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto m
t:
	ar = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[60])))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bC, N, bD)
	a = m.M
	if s == 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		h = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	h = s
	goto h
M:
	bu = m.G74
	o = *(*int32)(unsafe.Add(a, uint32(r)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bu)))
	if o == y {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if p != 0 {
		goto T
	}
	I = o
U:
	if I == 0 {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if aj != y {
		I = aj
		goto U
	}
	goto b
f:
	g = r
	goto t
W:
	L = o
X:
	if L == 0 {
		goto Y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aq == z {
		goto b
	}
	L = aq
	goto X
Z:
	ao = an
	K = p + 16
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if bA == z {
		goto b
	}
	ap = ao + -1
	if ap == 0 {
		goto f
	}
	ao = ap
	K = K + 4
	goto aa
ab:
	by = m.G75
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if o == bz {
		goto b
	}
	goto f
x:
	bx = m.G75
	z = *(*int32)(unsafe.Add(a, uint32(bx)))
	if o == z {
		goto b
	}
	if p == 0 {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if an < 1 {
		goto f
	}
	goto Z
V:
	bw = m.G14
	if y == bw {
		goto b
	}
	goto x
T:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ak < 1 {
		goto ab
	}
	al = ak
	J = p + 16
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if bv == y {
		goto b
	}
	am = al + -1
	if am == 0 {
		goto x
	}
	al = am
	J = J + 4
	goto ac
Y:
	bB = m.G14
	if z == bB {
		goto b
	}
	goto f
S:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto y
	}
	bE = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, at, bF)
	a = m.M
	if bG != 0 {
		goto ad
	}
	e = g
	f = 190
	goto a
y:
	au = Fn8967(m, N)
	a = m.M
	if au != 0 {
		h = au
		goto h
	}
	e = g
	f = 190
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
D:
	bK = m.Env.PyObject_GetAttr(m, h, ay)
	a = m.M
	j = bK
	goto E
F:
	if A <= 1073741823 {
		goto ae
	}
	e = g
	f = 190
	goto a
G:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
af:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	q = Q
	t = P
	aF = b + 56
	aG = 2
	goto H
ae:
	aY = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	aZ = 190
	if aY != 0 {
		e = g
		f = aZ
		goto a
	}
	a0 = g
	a1 = h
	a2 = aZ
	goto n
C:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	k = r
	l = a6
	goto d
}
func Fn9336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, au, b, c, l, n, G, o, H, p, I, q, J, r, K, s int32
	var av, aw, ax, ay, L, az, aA, aB, aC, N, aD, aE, aF, aG, O, aH int32
	var aI, aJ, aK, P, aL, aM, aN, aO, Q, aP, aQ, aR, aS, R, aT, aU int32
	var aV, aW, S, aX, aY, aZ, a0, T, a1, a2, a3, a4, U, a5, a6, a7 int32
	var t, a8, u, a9, v, ba, w, V, W, x, X, y, Y, z, Z, A int32
	var aa, bb, ab, bc, bd, be, ac, bf, bg, bh, d, bi, ad, ae, bj, af int32
	var bk, bl, ag, B, bm, bn, ah, f, bo, ai, aj, bp, bq, br, bs, bt int32
	var C, bu, bv, bw, bx, ak, by, bz, bA, al, bB, bC, g, bD, bE, am int32
	var D, h, an, ao, ap, i, j, bF, bG, bH, E, k, aq, ar, as, at int32
	var e, bI, bJ, bK, bL, bM, bN, bO int64
	_, _, _ = bo, br, bH
	F = 0
	au = m.G0
	b = au - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	c = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == F {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8353
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 30434
	bo = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto q
	}
	ai = f + 6331
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 4 {
		goto s
	}
	aj = 5
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, f+123345, b)
	a = m.M
c:
	E = 0
u:
	k = *(*int32)(unsafe.Add(a, uint32(b+128+E)))
	if k == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	as = E + 4
	if as != 52 {
		E = as
		goto u
	}
	at = m.G1
	Fn8947(m, at+8319, 508, at+967)
	a = m.M
v:
	m.G0 = b + 192
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 8353
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 30434
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, j+123345, b+32)
	a = m.M
	goto c
a:
	g = 0
	bD = m.G57
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	Fn8996(m, bE, g, g, g)
	a = m.M
	am = m.G1
	Fn8947(m, am+8319, 517, am+967)
	a = m.M
	D = g
w:
	h = *(*int32)(unsafe.Add(a, uint32(b+128+D)))
	if h == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ap = D + 4
	if ap != 52 {
		D = ap
		goto w
	}
	goto v
l:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	if 1073741823 < C {
		goto x
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = C + 1
x:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = m.G31
	ak = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ak {
		goto y
	}
	by = m.G31
	*(*int32)(unsafe.Add(a, uint32(by))) = ak + 1
y:
	bz = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	bA = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < al {
		goto z
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = al + 1
z:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bC
	goto a
m:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	C = bt
	goto l
f:
	switch l2 + -4 {
	case 0:
		W = 1
		goto n
	case 1:
		goto A
	default:
		goto p
	}
g:
	s = 0
	av = m.G1
	aw = Fn9245(m, l3, l1+l2<<2, b+64, s, b+128, l2, l, av+8353, s)
	a = m.M
	if aw < s {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax != 0 {
		goto B
	}
	ay = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < L {
		goto C
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = L + 1
C:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
B:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB != 0 {
		goto D
	}
	aC = m.G30
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto E
	}
	aD = m.G30
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
E:
	aE = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aF != 0 {
		goto F
	}
	aG = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < O {
		goto G
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = O + 1
G:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ != 0 {
		goto H
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto I
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
I:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aN != 0 {
		goto J
	}
	aO = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Q {
		goto K
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q + 1
K:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR != 0 {
		goto L
	}
	aS = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < R {
		goto M
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = R + 1
M:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
L:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aV != 0 {
		goto N
	}
	aW = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < S {
		goto O
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = S + 1
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ != 0 {
		goto P
	}
	a0 = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < T {
		goto Q
	}
	a1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a1))) = T + 1
Q:
	a2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a3 != 0 {
		goto R
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto S
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
S:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
R:
	if 3 < uint32(l2) {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if a7 != 0 {
		goto T
	}
	i = l2
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	goto h
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	goto i
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	goto j
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	goto k
T:
	t = l2 + 1
	if t == 4 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+128+t<<2)))
	if a8 == 0 {
		i = t
		goto b
	}
	u = l2 + 2
	if u == 4 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+128+u<<2)))
	if a9 == 0 {
		i = u
		goto b
	}
	v = l2 + 3
	if v == 4 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+128+v<<2)))
	if ba == 0 {
		i = v
		goto b
	}
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	if W == 0 {
		goto ad
	}
	bb = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ab {
		goto ae
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab + 1
ae:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
ad:
	be = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto af
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
af:
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	bh = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	if d < 1073741824 {
		goto ag
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
ah:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = bj
ai:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	if 1073741823 < B {
		goto m
	}
	bn = m.G5
	ah = B + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ah
	C = ah
	goto l
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	W = 0
	goto n
ak:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if d < 1073741822 {
		goto al
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	goto m
ag:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	if d != 1073741823 {
		goto ak
	}
	goto ah
al:
	bl = m.G5
	ag = d + 3
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	B = ag
	goto ai
q:
	ai = f + 7301
	goto r
s:
	aj = 4
	goto t
}
func Fn9346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, G, aY, p, H, w, I, x, J, y, aZ, a0, z, K, A int32
	var L, q, a1, a2, a3, B, a4, a5, N, C, D, O, a6, P, Q, E int32
	var i, j, a7, a8, a9, ba, R, bb, S, e, c, bc, T, bd, be, f int32
	var U, V, bf, bg, r, W, F, X, Y, Z, aa, ab, ac, ad, bh, bi int32
	var d, ae, af, ag, bj, bk, bl, bm, ah, ai, aj, ak, al, bn, am, bo int32
	var an, bp, bq, g, ao, ap, br, bs, l, aq, ar, bt, bu, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, h, aN, k, aO, aP, aQ, aR, n, t, bv, bw, bx, u int32
	var aS, aT, v, aU, aV, aW, o int32
	var by int64
	_, _ = a3, bx
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	by = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 58188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30434
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, q+123345, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aW = m.G1
	Fn8947(m, aW+58154, 561, aW+967)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 58188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, t+123345, b+32)
	a = m.M
	goto c
B:
	n = i + 2
	goto b
C:
	n = i + 3
	goto b
f:
	bb = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[71])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if T == 0 {
		goto D
	}
	bd = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	f = bd
E:
	U = 562
	if f == 0 {
		h = U
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	F = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		Y = F
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto j
	}
	Y = X
G:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if r == 0 {
		h = U
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ag = 563
	if d == 0 {
		h = ag
		goto a
	}
	bj = m.G31
	if d == bj {
		goto o
	}
	bk = m.G30
	if d == bk {
		goto o
	}
	bl = m.G5
	if d != bl {
		goto I
	}
o:
	bm = m.G31
	ai = base.B2i32(d == bm)
J:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if ai != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
K:
	bn = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[74])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if an == 0 {
		goto L
	}
	bp = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = bp
M:
	if g == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
N:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	l = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if l == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483645), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if s != 0 {
		goto P
	}
	h = 564
a:
	aN = m.G1
	Fn8947(m, aN+58154, h, aN+967)
	a = m.M
	k = 0
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if e == 0 {
		o = k
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		o = k
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = k
	goto e
w:
	N = (2 - l2) & 3
	if N == 0 {
		E = l2
		goto Q
	}
	C = l2
	D = b + 56 + l2<<2
	O = N
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6 == 0 {
		n = C
		goto b
	}
	P = C + 1
	Q = O + -1
	if Q != 0 {
		C = P
		D = D + 4
		O = Q
		goto R
	}
	E = P
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 56 + E<<2
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		n = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto T
	}
	n = i + 1
	goto b
y:
	B = 0
	a4 = m.G1
	a5 = Fn9245(m, l3, H, b+64, B, b+56, l2, p, a4+58188, B)
	a = m.M
	if a5 < B {
		goto c
	}
	goto w
k:
	if l2 != 2 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aZ = m.G1
	a0 = Fn9245(m, l3, H, b+64, y, b+56, l2, p, aZ+58188, y)
	a = m.M
	if a0 < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
z:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto C
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
		goto S
	}
	goto f
D:
	be = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	f = be
	goto E
x:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	h = aM
	goto a
h:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto Y
	}
	h = 564
	goto a
O:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		h = ag
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = 563
	if aE == 0 {
		aL = d
		aM = aF
		goto x
	}
	h = aF
	goto a
I:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto Z
	}
	ai = ah
	goto J
g:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		k = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	k = aC
	goto u
L:
	bq = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = bq
	goto M
P:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto g
Y:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aK = 564
	if aJ != 0 {
		h = aK
		goto a
	}
	aL = c
	aM = aK
	goto x
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aS, b, e, aT, aU, I, aV, aW, aX, aY, J, v, aZ, K, a0 int32
	var a1, l, L, N, a2, p, a3, q, a4, O, a5, a6, w, a7, P, a8 int32
	var a9, f, Q, R, S, ba, bb, T, U, x, V, W, X, bc, Y, y int32
	var bd, Z, be, bf, g, aa, ab, bg, bh, bi, r, ac, z, ad, ae, af int32
	var ag, ah, bj, ai, bk, s, aj, ak, al, A, am, bl, an, B, bm, ao int32
	var bn, bo, n, k, ap, bp, aq, C, bq, ar, br, bs, o, as, at, bt int32
	var bu, au, D, bv, av, bw, bx, h, aw, ax, by, bz, bA, t, ay, E int32
	var az, aA, aB, aC, aD, bB, bC, bD, bE, bF, bG, aE, aF, bH, bI, aG int32
	var F, bJ, aH, bK, bL, i, aI, aJ, bM, bN, bO, u, aK, G, aL, aM int32
	var aN, aO, aP, H, bP, bQ, bR, bS, bT, bU, c, d, bV, aQ, bW, aR int32
	j = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aT {
	case 0:
		goto r
	case 1:
		goto s
	default:
		aR = j
	}
t:
	m.G0 = b + 48
	return aR
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = bW
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9587(m, l0)
	a = m.M
	goto l
a:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bV == 0 {
		goto b
	}
	aQ = m.G1
	Fn9739(m)
	a = m.M
	Fn9575(m, aQ+14042, d, aQ+1085)
	a = m.M
	goto b
c:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9692(m, k, bP, bQ, bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9553(m, bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9553(m, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9553(m, bU)
	a = m.M
	c = k
	d = H
	goto a
u:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bH = m.G5
	if n == bH {
		goto d
	}
	bI = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[80])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aH == 0 {
		goto v
	}
	bK = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, F, aG)
	a = m.M
	i = bK
w:
	aI = 276
	if i == 0 {
		c = l1
		d = aI
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
x:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	u = m.Env.PyObject_VectorcallMethod(m, bO, b+12, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto e
	}
	G = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		aM = G
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL
y:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if u == 0 {
		c = l1
		d = aI
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	goto b
n:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9741(m, k, b+28, b+24, b+20)
	a = m.M
	Fn9691(m, k, b+40, b+36, b+32)
	a = m.M
	bp = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[80])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ar == ap {
		goto z
	}
	br = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, C, aq)
	a = m.M
	o = br
A:
	if o != 0 {
		goto B
	}
	H = 275
	goto c
f:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[80])))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ao == am {
		goto C
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, B, an)
	a = m.M
	n = bn
D:
	if n != 0 {
		goto u
	}
	c = l1
	d = 275
	goto a
s:
	if l2 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < al {
		A = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	A = l2
	goto f
r:
	aU = m.G5
	if l2 == aU {
		goto E
	}
	I = 263
	if l2 == 0 {
		c = l1
		d = I
		goto a
	}
	aV = m.G1
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+78268)
	a = m.M
	c = l1
	d = I
	goto a
E:
	aY = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[77])))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if K == 0 {
		goto F
	}
	a0 = m.T0[K].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	l = a0
G:
	if l != 0 {
		goto H
	}
	c = l1
	d = 267
	goto a
F:
	a1 = m.Env.PyObject_GetAttr(m, v, J)
	a = m.M
	l = a1
	goto G
H:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	a2 = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if l == a2 {
		goto I
	}
	a4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[77])))
	if q == 0 {
		goto J
	}
	a5 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, O)
	a = m.M
	w = a5
K:
	if w != 0 {
		goto L
	}
	c = l1
	d = 268
	goto a
I:
	a7 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[78])))
	if q == 0 {
		goto M
	}
	a8 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, P)
	a = m.M
	f = a8
N:
	Q = 270
	if f == 0 {
		c = l1
		d = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
O:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	T = m.Env.PyObject_VectorcallMethod(m, bb, b+12, int32(-2147483647), S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto g
	}
	x = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		W = x
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V
P:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if T == 0 {
		c = l1
		d = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	bc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[80])))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Z == 0 {
		goto Q
	}
	be = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, y, Y)
	a = m.M
	g = be
R:
	aa = 271
	if g == 0 {
		c = l1
		d = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
S:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = m.Env.PyObject_VectorcallMethod(m, bi, b+12, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	z = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		ae = z
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
T:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if r == 0 {
		c = l1
		d = aa
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = Fn9738(m, l0, bj, b+44)
	a = m.M
	if ai == 1 {
		goto U
	}
	if ai != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = bk
	goto f
J:
	a6 = m.Env.PyObject_GetAttr(m, p, O)
	a = m.M
	w = a6
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	goto b
M:
	a9 = m.Env.PyObject_GetAttr(m, p, P)
	a = m.M
	f = a9
	goto N
Q:
	bf = m.Env.PyObject_GetAttr(m, y, Y)
	a = m.M
	g = bf
	goto R
U:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
C:
	bo = m.Env.PyObject_GetAttr(m, B, an)
	a = m.M
	n = bo
	goto D
z:
	bs = m.Env.PyObject_GetAttr(m, C, aq)
	a = m.M
	o = bs
	goto A
B:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bt = m.G5
	if o == bt {
		goto j
	}
	bu = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if av == 0 {
		goto V
	}
	bw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, D, au)
	a = m.M
	h = bw
W:
	aw = 276
	if h == 0 {
		H = aw
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
X:
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	t = m.Env.PyObject_VectorcallMethod(m, bA, b+12, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto k
	}
	E = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		aA = E
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto k
	}
	aA = az
Y:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if t == 0 {
		H = aw
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9692(m, k, bB, bC, bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9603(m, k, bE, bF, bG)
	a = m.M
	c = k
	d = 273
	goto a
V:
	bx = m.Env.PyObject_GetAttr(m, D, au)
	a = m.M
	h = bx
	goto W
v:
	bL = m.Env.PyObject_GetAttr(m, F, aG)
	a = m.M
	i = bL
	goto w
}
func Fn10217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aY, b, aZ, C, D, L, a0, a1, i, t, a2, a3, a4, u, N int32
	var g, a5, O, a6, P, a7, v, a8, a9, ba, Q, R, bb, d, bc, bd int32
	var be, bf, S, T, U, V, W, X, Y, Z, p, bg, E, j, bh, aa int32
	var F, ab, G, ac, bi, k, l, n, bj, ad, bk, ae, bl, bm, o, H int32
	var h, af, ag, ah, ai, c, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var bn, bo, f, at, au, bp, bq, br, bs, bt, w, x, bu, bv, bw, y int32
	var av, aw, ax, bx, ay, by, bz, bA, bB, bC, bD, az, aA, aB, aC, aD int32
	var aE, aF, bE, bF, bG, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var A, I, aQ, aR, aS, J, q, r, aT, aU, e, B, aV, aW, aX, s int32
	var bH int64
	_, _, _ = a4, ba, bt
	K = 0
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aZ = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	if l3 == K {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 6316
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 123923
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+123345, b+16)
	a = m.M
b:
	aX = m.G1
	Fn10022(m, aX+6297, 144, aX+1738)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	if d != 0 {
		goto C
	}
	aA = 146
D:
	aB = m.G1
	Fn10022(m, aB+6297, aA, aB+1738)
	a = m.M
	e = 0
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		s = e
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		s = e
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		s = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = e
	goto c
E:
	bb = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	d = bb
	goto n
F:
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	a5 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[84])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if P == 0 {
		goto E
	}
	a7 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	d = a7
	goto n
l:
	if l2 != 1 {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	g = u
	goto f
m:
	a0 = m.G1
	a1 = Fn10194(m, l3, l1+l2<<2, b+72, b+68, l2, C, a0+6316)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 < 0 {
		goto F
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 6316
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 123923
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+123345, b+48)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto m
d:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		e = q
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	aS = m.G1
	Fn10022(m, aS+6297, aP, aS+1738)
	a = m.M
	J = 0
	if I == J {
		e = J
		goto a
	}
	q = J
	r = I
	goto d
q:
	aO = m.G1
	Fn10022(m, aO+6297, aN, aO+1738)
	a = m.M
	q = 0
	r = c
	goto d
r:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if aC != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
I:
	bE = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bG, b+72, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if z != 0 {
		goto J
	}
	aN = 155
	goto q
C:
	bc = m.G31
	if d == bc {
		goto u
	}
	bd = m.G30
	if d == bd {
		goto u
	}
	be = m.G5
	if d != be {
		goto K
	}
u:
	bf = m.G31
	U = base.B2i32(d == bf)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto v
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if U != 0 {
		goto M
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto a
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto a
K:
	S = 0
	T = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if S <= T {
		U = T
		goto L
	}
	aP = 146
	A = d
	I = S
	goto o
M:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(p)+92))
	E = bg
N:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto O
	}
	bh = m.G5
	if j != bh {
		goto P
	}
O:
	aa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aa != 0 {
		E = aa
		goto N
	}
	F = 0
	k = F
	l = F
	n = F
Q:
	bj = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[84])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ae == 0 {
		goto R
	}
	bl = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, g, ad)
	a = m.M
	o = bl
S:
	H = 0
	if o != 0 {
		goto T
	}
	w = 0
	x = H
g:
	Fn9988(m, x)
	a = m.M
	Fn9988(m, w)
	a = m.M
	bu = m.G22
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = Fn10219(m, p, bv)
	a = m.M
	if bw == 0 {
		goto U
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+88))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = av
	if y == av {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bx = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ay {
		goto V
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ay + 1
V:
	Fn10215(m, p, l, k, n)
	a = m.M
	bz = m.G5
	e = bz
	goto a
P:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
W:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
X:
	bi = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	k = j
	l = G
	n = bi
	goto Q
R:
	bm = m.Env.PyObject_GetAttr(m, g, ad)
	a = m.M
	o = bm
	goto S
U:
	Fn10215(m, p, l, k, n)
	a = m.M
	aA = 149
	goto D
Y:
	bA = m.G31
	if f == bA {
		goto w
	}
	bB = m.G30
	if f == bB {
		goto w
	}
	bC = m.G5
	if f != bC {
		goto Z
	}
w:
	bD = m.G31
	aC = base.B2i32(f == bD)
	goto r
T:
	h = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if h == 0 {
		w = 0
		x = o
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto x
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if ai == 0 {
		goto aa
	}
	c = m.T0[ai].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if c != 0 {
		goto ab
	}
	Fn10218(m)
	a = m.M
	w = h
	x = H
	goto g
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = m.G1
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+34194, b)
	a = m.M
	w = h
	x = H
	goto g
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if l == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
ac:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bo, b+72, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if f != 0 {
		goto Y
	}
	aN = 154
	goto q
Z:
	az = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= az {
		aC = az
		goto r
	}
	aP = 154
	A = f
	I = c
	goto o
e:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		q = aK
		r = c
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	q = aM
	r = c
	goto d
J:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
}
func Fn11222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, u, L, B, N, C, O, aZ, a0, D, P, E, Q int32
	var v, a1, a2, a3, a4, a5, R, F, G, S, a6, T, U, H, k, l int32
	var a7, a8, a9, ba, V, bb, W, e, c, bc, X, bd, be, Y, I, bf int32
	var bg, bh, Z, bi, J, bj, n, aa, ab, bk, bl, bm, ac, f, bn, ad int32
	var bo, ae, bp, bq, i, w, af, ag, ah, ai, br, aj, bs, ak, bt, bu int32
	var g, bv, al, bw, am, bx, by, an, ao, ap, bz, aq, bA, ar, bB, bC int32
	var h, bD, as, bE, at, bF, bG, au, av, aw, bH, ax, bI, ay, bJ, bK int32
	var bL, bM, az, bN, aA, bO, aB, bP, bQ, bR, bS, aC, aD, aE, aF, aG int32
	var aH, o, p, aI, aJ, aK, aL, d, aM, aN, q, r, aO, aP, j, x int32
	var aQ, aR, s, y, bT, bU, bV, z, aS, aT, A, aU, aV, aW, t int32
	var bW int64
	_, _ = a3, bV
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bW = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto i
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto j
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 53959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30434
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+123345, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aW = m.G1
	Fn11106(m, aW+53930, 353, aW+2272)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 53959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30434
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+123345, b+32)
	a = m.M
	goto c
y:
	s = k + 2
	goto b
z:
	s = k + 3
	goto b
f:
	bb = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[89])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if X == 0 {
		goto A
	}
	bd = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	Y = bd
B:
	I = 0
	if I <= Y {
		goto C
	}
	d = 354
a:
	aM = m.G1
	Fn11106(m, aM+53930, d, aM+2272)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		j = I
		goto h
	}
	q = aN
	r = I
k:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		j = r
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		j = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		t = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		t = j
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		t = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = j
	goto e
l:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto D
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a6 == 0 {
		s = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto E
	}
	H = T
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = H
	l = b + 72 + H<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a7 == 0 {
		s = k
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a8 != 0 {
		goto G
	}
	s = k + 1
	goto b
v:
	a4 = m.G1
	a5 = Fn11177(m, l3, L, b+56, b+72, l2, u, a4+53959)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aZ = m.G1
	a0 = Fn11177(m, l3, L, b+56, b+72, l2, u, aZ+53959)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto j
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a9 == 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ba == 0 {
		goto z
	}
	V = k + 4
	if V != 2 {
		k = V
		l = l + 16
		goto F
	}
	goto f
A:
	be = m.Env.PyObject_SetAttr(m, c, W, e)
	a = m.M
	Y = be
	goto B
C:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[90])))
	bh = m.Env.PyObject_HasAttrWithError(m, e, bg)
	a = m.M
	switch bh + 1 {
	case 0:
		d = 356
		goto a
	case 1:
		goto m
	default:
	}
	Z = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bi, J, bj)
	a = m.M
	if n == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		f = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	f = n
n:
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[93])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ae == 0 {
		goto M
	}
	bp = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	i = bp
N:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto O
	}
	if 1073741823 < w {
		goto o
	}
	af = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ag = m.Env.PyObject_IsInstance(m, e, i)
	a = m.M
	if ag != -1 {
		goto P
	}
	o = i
	p = 357
p:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		d = p
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		d = p
		goto a
	}
	aK = o
	aL = p
Q:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	d = aL
	goto a
O:
	if w <= 1073741823 {
		goto R
	}
	d = 357
	goto a
q:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = c
		r = aD
		goto k
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = c
	r = aF
	goto k
m:
	bN = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[94])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aB == 0 {
		goto S
	}
	bP = m.G30
	bQ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, bP)
	a = m.M
	aC = bQ
T:
	if 0 <= aC {
		goto q
	}
	d = 362
	goto a
L:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ab, bl)
	a = m.M
	if bm != 0 {
		goto U
	}
	d = 357
	goto a
r:
	ac = Fn11122(m, J)
	a = m.M
	if ac != 0 {
		f = ac
		goto n
	}
	d = 357
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bq = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	i = bq
	goto N
P:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if ag == 0 {
		goto m
	}
	br = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[90])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ak == 0 {
		goto V
	}
	bt = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	g = bt
W:
	if g != 0 {
		goto X
	}
	d = 358
	goto a
V:
	bu = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	g = bu
	goto W
X:
	bv = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[95])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if am == 0 {
		goto Y
	}
	bx = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = bx
Z:
	if 0 <= an {
		goto aa
	}
	o = g
	p = 358
	goto p
Y:
	by = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = by
	goto Z
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bz = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[96])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ar == 0 {
		goto ab
	}
	bB = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bB
ac:
	if h != 0 {
		goto ad
	}
	d = 359
	goto a
ab:
	bC = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bC
	goto ac
ad:
	bD = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[97])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if at == 0 {
		goto ae
	}
	bF = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, h)
	a = m.M
	au = bF
af:
	if 0 <= au {
		goto ag
	}
	o = h
	p = 359
	goto p
ae:
	bG = m.Env.PyObject_SetAttr(m, c, as, h)
	a = m.M
	au = bG
	goto af
ag:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bH = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[94])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if ay == 0 {
		goto ah
	}
	bJ = m.G31
	bK = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, bJ)
	a = m.M
	az = bK
ai:
	if 0 <= az {
		goto q
	}
	d = 360
	goto a
ah:
	bL = m.G31
	bM = m.Env.PyObject_SetAttr(m, c, ax, bL)
	a = m.M
	az = bM
	goto ai
S:
	bR = m.G30
	bS = m.Env.PyObject_SetAttr(m, c, aA, bR)
	a = m.M
	aC = bS
	goto T
R:
	aG = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	aH = 357
	if aG != 0 {
		d = aH
		goto a
	}
	aK = f
	aL = aH
	goto Q
}
func Fn11223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, G, aX, x, y, H, z, I, aY, aZ, J, a0, K, a1, L int32
	var A, a2, o, a3, a4, a5, p, N, O, q, P, B, C, Q, a6, R int32
	var a7, S, i, a8, T, c, a9, U, ba, k, bb, V, W, X, bc, bd int32
	var be, r, Y, Z, aa, bf, l, ab, ac, bg, ad, ae, af, bh, ag, bi int32
	var ah, bj, bk, e, n, ai, aj, bl, bm, d, ak, D, al, am, an, bn int32
	var bo, bp, bq, ao, ap, aq, ar, br, bs, s, bt, t, bu, bv, f, as int32
	var at, bw, bx, u, au, E, av, aw, ax, ay, az, by, bz, g, aA, aB int32
	var bA, bB, bC, v, aC, F, aD, aE, aF, aG, aH, aI, bD, aJ, bE, aK int32
	var bF, bG, bH, bI, aL, aM, aN, aO, aP, aQ, h, aR, j, aS, aT, aU int32
	var aV, w int32
	var bJ int64
	_, _, _ = a5, bb, be
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto f
	}
	if x == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 37433
	bb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	V = k + 6331
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 1 {
		goto z
	}
	W = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if l2 < 1 {
		goto B
	}
	X = k + 30434
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, k+123345, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aa = m.G1
	Fn11106(m, aa+37404, 364, aa+2272)
	a = m.M
	w = 0
h:
	m.G0 = b + 80
	return w
o:
	if l != 0 {
		goto D
	}
	h = 365
a:
	aR = m.G1
	Fn11106(m, aR+37404, h, aR+2272)
	a = m.M
	j = 0
d:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		w = j
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		w = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = j
	goto h
E:
	bf = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	l = bf
	goto o
e:
	a8 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[100])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if U == 0 {
		goto E
	}
	ba = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	l = ba
	goto o
l:
	switch l2 + -1 {
	case 0:
		B = 0
		goto q
	case 1:
		goto F
	default:
		goto w
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
m:
	aY = m.G1
	aZ = Fn11177(m, l3, l1+l2<<2, b+56, b+72, l2, x, aY+37433)
	a = m.M
	if aZ < 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		A = J
		goto G
	}
	a0 = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < K {
		goto H
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = K + 1
H:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	A = L
G:
	if l2 != 0 {
		i = A
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2 != 0 {
		i = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 37433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, o+123345, b+32)
	a = m.M
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto m
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto n
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if B != 0 {
		i = B
		goto e
	}
	a6 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < R {
		goto L
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = R + 1
L:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	i = S
	goto e
F:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	B = q
	goto q
x:
	V = k + 7301
	goto y
z:
	W = 1
	goto A
B:
	X = k + 123923
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bg = m.G5
	if l != bg {
		goto N
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto d
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
	goto d
N:
	bh = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[100])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ah == 0 {
		goto O
	}
	bj = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	e = bj
P:
	n = 367
	if e == 0 {
		h = n
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
Q:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bm, b+56, int32(-2147483647), aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto i
	}
	D = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		am = D
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto i
	}
	am = al
R:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		h = n
		goto a
	}
	bn = m.G31
	if d == bn {
		goto s
	}
	bo = m.G30
	if d == bo {
		goto s
	}
	bp = m.G5
	if d != bp {
		goto S
	}
s:
	bq = m.G31
	ap = base.B2i32(d == bq)
T:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if ap != 0 {
		goto b
	}
	br = m.G5
	bs = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[100])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if i == br {
		goto U
	}
	if t == 0 {
		goto V
	}
	bu = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	f = bu
W:
	as = 369
	if f == 0 {
		h = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	u = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto j
	}
	E = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		aw = E
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto j
	}
	aw = av
Y:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if u == 0 {
		h = as
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az == 0 {
		aI = u
		goto u
	}
b:
	bD = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[100])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if aK == 0 {
		goto Z
	}
	bF = m.G5
	bG = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, bF)
	a = m.M
	aL = bG
aa:
	if 0 <= aL {
		goto ab
	}
	h = 372
	goto a
O:
	bk = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	e = bk
	goto P
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		h = n
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = n
	goto a
S:
	ao = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ao < 0 {
		goto ac
	}
	ap = ao
	goto T
u:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto b
U:
	if t == 0 {
		goto ad
	}
	by = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	g = by
ae:
	aA = 371
	if g == 0 {
		h = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
af:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	v = m.Env.PyObject_VectorcallMethod(m, bC, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto k
	}
	F = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		aE = F
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD
ag:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if v == 0 {
		h = aA
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto b
	}
	aI = v
	goto u
V:
	bv = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	f = bv
	goto W
ad:
	bz = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	g = bz
	goto ae
Z:
	bH = m.G5
	bI = m.Env.PyObject_SetAttr(m, c, aJ, bH)
	a = m.M
	aL = bI
	goto aa
ab:
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		j = aM
		goto d
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	j = aO
	goto d
}
func Fn11949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aT, b, P, q, Q, z, R, A, S, B, aU, aV, C, aW, aX int32
	var aY, aZ, r, a0, a1, a2, D, a3, a4, T, E, F, U, a5, V, W int32
	var G, h, i, a6, a7, a8, a9, X, j, Y, ba, bb, bc, bd, be, bf int32
	var k, d, bg, bh, bi, bj, H, f, bk, bl, bm, Z, aa, ab, s, I int32
	var bn, bo, bp, ac, ad, bq, br, c, ae, af, l, J, ag, K, bs, g int32
	var ah, bt, bu, t, ai, aj, ak, al, am, an, ao, ap, bv, aq, bw, ar int32
	var bx, by, as, at, bz, au, bA, av, bB, bC, bD, bE, aw, ax, ay, az int32
	var L, aA, aB, aC, e, aD, N, aE, aF, n, aG, aH, o, aI, aJ, aK int32
	var aL, p, u, bF, bG, bH, v, aM, aN, w, aO, aP, x, aQ, aR, aS int32
	var y int32
	var bI, bJ int64
	_, _, _, _ = aZ, a2, be, bH
	O = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	P = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	if l3 == O {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 30434
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+123345, b+16)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aS = m.G1
	Fn11698(m, aS+102283, 770, aS+1714)
	a = m.M
	y = 0
g:
	m.G0 = b + 128
	return y
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 30434
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, u+123345, b+64)
	a = m.M
	goto b
z:
	p = h + 2
	goto c
A:
	p = h + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j != 0 {
		goto B
	}
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, Y+114032, b+48)
	a = m.M
	goto b
n:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 112 + l2<<2
	U = T
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a5 == 0 {
		p = E
		goto c
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto D
	}
	G = V
C:
	if uint32(l2+1) < 3 {
		goto h
	}
	h = G
	i = b + 112 + G<<2
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 == 0 {
		p = h
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a7 != 0 {
		goto F
	}
	p = h + 1
	goto c
w:
	D = 0
	a3 = m.G1
	a4 = Fn11866(m, l3, Q, b+96, D, b+112, l2, q, a3+103078, D)
	a = m.M
	if a4 < D {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto y
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 103078
	aW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, C+114032, b)
	a = m.M
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	B = 0
	aU = m.G1
	aV = Fn11866(m, l3, Q, b+96, B, b+112, l2, q, aU+103078, B)
	a = m.M
	if aV < B {
		goto b
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	goto m
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a9 == 0 {
		goto A
	}
	X = h + 4
	if X != 2 {
		h = X
		i = i + 16
		goto E
	}
	goto h
B:
	bf = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[107])))
	if bg == 0 {
		goto o
	}
	bh = m.G5
	if j != bh {
		goto o
	}
	bi = m.G23
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	H = 0
	Fn11732(m, bj, H, H, H)
	a = m.M
	e = 771
a:
	aD = m.G1
	Fn11698(m, aD+102283, e, aD+1714)
	a = m.M
	N = 0
	if d == N {
		o = N
		goto i
	}
	n = N
j:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		o = n
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		o = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = n
i:
	if k == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		y = o
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		y = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = o
	goto g
p:
	aF = m.G1
	Fn11698(m, aF+102283, aE, aF+1714)
	a = m.M
	n = at
	goto j
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		bk = m.G1
		bl = m.G6
		bm = *(*int32)(unsafe.Add(a, uint32(bl)))
		m.Env.PyErr_SetString(m, bm, bk+54851)
		a = m.M
		e = 772
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aa = b + 100
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[108])))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109])))
	if I != bn {
		goto J
	}
	ac = 24
K:
	ad = *(*int32)(unsafe.Add(a, uint32(s+ac)))
	if ad == 0 {
		goto q
	}
	bq = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, aa, -2147483646, 0)
	a = m.M
	c = bq
L:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	l = 772
	if c == 0 {
		e = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		K = J
		goto M
	}
	ag = J + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	K = ag
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bs = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[110])))
	if g == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
O:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[111])))
	t = m.Env.PyObject_VectorcallMethod(m, bu, b+96, int32(-2147483647), g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if t == 0 {
		e = l
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bv = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[112])))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ar == 0 {
		goto P
	}
	bx = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, d, aq, k)
	a = m.M
	as = bx
Q:
	at = 0
	if at <= as {
		goto R
	}
	aE = 773
	goto p
q:
	br = m.Env.PyObject_VectorcallDict(m, s, aa, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto L
J:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bo&8 == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ac = bp
	goto K
N:
	if 1073741823 < K {
		e = l
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		aB = L
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		e = l
		goto a
	}
	aB = aA
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
	goto a
P:
	by = m.Env.PyObject_SetAttr(m, d, aq, k)
	a = m.M
	as = by
	goto Q
R:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[113])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if av == 0 {
		goto T
	}
	bB = m.G30
	bC = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, d, au, bB)
	a = m.M
	aw = bC
U:
	if 0 <= aw {
		goto V
	}
	aE = 774
	goto p
T:
	bD = m.G30
	bE = m.Env.PyObject_SetAttr(m, d, au, bD)
	a = m.M
	aw = bE
	goto U
V:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		n = ax
		goto j
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	n = az
	goto j
}
func Fn11971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, T, a2, s, U, E, V, F, W, G, a3, a4, H, X, I int32
	var Y, t, a5, a6, a7, J, a8, a9, Z, K, L, aa, ba, ab, ac, N int32
	var k, l, bb, bc, bd, be, ad, ae, af, O, bf, P, bg, o, ag, ah int32
	var bh, bi, bj, ai, c, bk, aj, bl, ak, bm, bn, e, u, al, bo, bp int32
	var Q, R, am, an, ao, ap, p, n, aq, ar, as, f, at, au, av, aw int32
	var bq, ax, br, v, bs, d, ay, az, bt, bu, bv, aA, aB, aC, bw, bx int32
	var by, aD, aE, aF, aG, h, bz, aH, aI, i, bA, w, x, aJ, aK, j int32
	var aL, bB, aM, aN, aO, aP, aQ, S, y, aR, g, z, aS, aT, A, aU int32
	var aV, q, B, bC, bD, bE, C, aW, aX, D, aY, aZ, a0, r int32
	var bF int64
	_, _ = a7, bE
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bF = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 57708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+123345, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a0 = m.G1
	Fn11698(m, a0+57694, 1109, a0+1714)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 57708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30434
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, B+123345, b+32)
	a = m.M
	goto d
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
g:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[116])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	bg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bf, P, bg)
	a = m.M
	if o == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		c = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	c = o
p:
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[118])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ak == 0 {
		goto G
	}
	bm = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bm
H:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto I
	}
	if 1073741823 < u {
		goto q
	}
	al = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = m.G43
	if bo == bp {
		goto J
	}
	p = e
	n = 0
	aq = b + 60
	ar = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	as = 0
	f = Fn11686(m, p, aq, ar, as)
	a = m.M
	if n == as {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if f == 0 {
		goto k
	}
	bq = m.G5
	ax = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[116])))
	v = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[117])))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, br, v, bs)
	a = m.M
	if af != bq {
		goto L
	}
	if d == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		i = d
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
	i = d
s:
	bA = m.Env.PyObject_DelItem(m, i, O)
	a = m.M
	if 0 <= bA {
		goto N
	}
	w = 1112
	x = i
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		j = w
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		j = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = w
a:
	aL = m.G1
	Fn11698(m, aL+57694, j, aL+1714)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	S = bB
	y = 0
P:
	if 1073741823 < S {
		g = y
		goto h
	}
	aR = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		g = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		r = g
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		r = g
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		r = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = g
	goto f
t:
	Z = (2 - l2) & 3
	if Z == 0 {
		N = l2
		goto Q
	}
	K = l2
	L = b + 72 + l2<<2
	aa = Z
R:
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if ba == 0 {
		q = K
		goto b
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		K = ab
		L = L + 4
		aa = ac
		goto R
	}
	N = ab
Q:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = N
	l = b + 72 + N<<2
S:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if bb == 0 {
		q = k
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bc != 0 {
		goto T
	}
	q = k + 1
	goto b
A:
	J = 0
	a8 = m.G1
	a9 = Fn11866(m, l3, U, b+56, J, b+72, l2, s, a8+57708, J)
	a = m.M
	if a9 < J {
		goto d
	}
	goto t
n:
	if l2 != 2 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	a3 = m.G1
	a4 = Fn11866(m, l3, U, b+56, G, b+72, l2, s, a3+57708, G)
	a = m.M
	if a4 < G {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto o
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bd == 0 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if be == 0 {
		goto E
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto S
	}
	goto g
c:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto Y
	}
	g = f
	goto h
u:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto c
N:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto c
	}
	aO = i
	goto u
m:
	bz = m.Env.PyObject_SetItem(m, h, O, af)
	a = m.M
	if 0 <= bz {
		goto Z
	}
	w = 1114
	x = h
	goto O
v:
	g = 0
	goto h
k:
	aG = m.G1
	Fn11698(m, aG+57694, 1110, aG+1714)
	a = m.M
	goto v
F:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto aa
	}
	bh = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ah, bi)
	a = m.M
	if bj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ai = Fn11701(m, P)
	a = m.M
	if ai == 0 {
		goto k
	}
	c = ai
	goto p
G:
	bn = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bn
	goto H
I:
	if 1073741823 < u {
		goto w
	}
	aE = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = m.G1
	Fn11698(m, aF+57694, 1110, aF+1714)
	a = m.M
	goto v
J:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ab:
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	p = Q
	n = R
	aq = b + 56
	ar = 2
	goto K
L:
	if d == 0 {
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		h = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
	h = d
	goto m
M:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto y
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, az, bu)
	a = m.M
	if bv != 0 {
		goto ae
	}
	j = 1112
	goto a
y:
	aA = Fn11701(m, v)
	a = m.M
	if aA != 0 {
		i = aA
		goto s
	}
	j = 1112
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ad:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	bw = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aC, bx)
	a = m.M
	if by != 0 {
		goto af
	}
	j = 1114
	goto a
z:
	aD = Fn11701(m, v)
	a = m.M
	if aD != 0 {
		h = aD
		goto m
	}
	j = 1114
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto c
	}
	aO = h
	goto u
Y:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	S = aQ
	y = f
	goto P
}
func Fn12307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aZ, b, L, z, A, N, B, O, C, P, a0, a1, Q, a2, R int32
	var a3, S, D, T, a4, U, a5, V, E, a6, l, a7, a8, a9, n, W int32
	var X, o, Y, Z, p, aa, F, G, H, ab, ba, ac, bb, ad, I, bc int32
	var ae, bd, af, q, g, e, be, bf, bg, h, bh, ag, ah, ai, bi, bj int32
	var bk, r, aj, ak, s, al, am, an, c, ao, ap, aq, t, J, bl, bm int32
	var bn, ar, as, bo, bp, d, at, au, av, aw, bq, br, u, ax, K, ay int32
	var az, aA, aB, aC, bs, bt, bu, bv, bw, bx, aD, by, aE, bz, bA, aF int32
	var bB, aG, bC, aH, bD, bE, bF, bG, aI, aJ, aK, bH, bI, v, aL, aM int32
	var aN, aO, aP, aQ, aR, f, aS, i, w, aT, aU, x, aV, aW, y, aX int32
	var aY, j int32
	var bJ, bK int64
	_, _, _ = a9, bh, bk
	k = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == k {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 103078
	bh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	ag = h + 6331
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto B
	}
	ah = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto D
	}
	ai = h + 30434
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+123345, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	an = m.G1
	Fn12236(m, an+101597, 272, an+874)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		j = i
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		j = i
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	j = i
	goto c
a:
	aS = m.G1
	Fn12236(m, aS+101597, f, aS+874)
	a = m.M
	i = 0
	goto h
F:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[121])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[122])))
	if J != bl {
		goto H
	}
	ar = 24
I:
	as = *(*int32)(unsafe.Add(a, uint32(t+ar)))
	if as == 0 {
		goto p
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ap, -2147483646, 0)
	a = m.M
	d = bo
J:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	av = 273
	if d == 0 {
		f = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto k
	}
	K = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		az = K
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto k
	}
	az = ay
L:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if u == 0 {
		f = av
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[124])))
	if bt == 0 {
		goto s
	}
	bu = m.G5
	if g != bu {
		goto s
	}
	bv = m.G23
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn12284(m, bw)
	a = m.M
	f = 274
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto F
	}
	be = m.G1
	bf = m.G6
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+54851)
	a = m.M
	f = 273
	goto a
l:
	switch l2 + -1 {
	case 0:
		F = 0
		G = k
		goto t
	case 1:
		Z = k
		goto u
	case 2:
		goto M
	default:
		goto y
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	a0 = m.G1
	a1 = Fn12277(m, l3, l1+l2<<2, b+64, b+80, l2, z, a0+103078)
	a = m.M
	if a1 < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		D = Q
		goto N
	}
	a2 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < R {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	D = S
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		E = T
		goto P
	}
	a4 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < U {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = U + 1
Q:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	E = V
P:
	if l2 != 0 {
		q = D
		g = E
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 != 0 {
		q = D
		g = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, l+123345, b+32)
	a = m.M
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		I = F
		goto V
	}
	ba = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ac {
		goto W
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ac + 1
W:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	I = ad
V:
	if G != 0 {
		q = I
		g = G
		goto d
	}
	bc = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ae {
		goto X
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ae + 1
X:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	q = I
	g = af
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	F = p
	G = Z
	goto t
M:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	Z = o
	goto u
z:
	ag = h + 7301
	goto A
B:
	ah = 1
	goto C
D:
	ai = h + 123923
	goto E
p:
	bp = m.Env.PyObject_VectorcallDict(m, t, ap, int32(-2147483646), int32(0))
	a = m.M
	d = bp
	goto J
H:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bm&8 == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bn
	goto I
s:
	bx = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[125])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aE == 0 {
		goto aa
	}
	bz = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, g)
	a = m.M
	aF = bz
ab:
	if 0 <= aF {
		goto ac
	}
	f = 275
	goto a
aa:
	bA = m.Env.PyObject_SetAttr(m, c, aD, g)
	a = m.M
	aF = bA
	goto ab
ac:
	bB = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[126])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aH == 0 {
		goto ad
	}
	bD = m.G30
	bE = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, bD)
	a = m.M
	aI = bE
ae:
	if 0 <= aI {
		goto af
	}
	f = 276
	goto a
ad:
	bF = m.G30
	bG = m.Env.PyObject_SetAttr(m, c, aG, bF)
	a = m.M
	aI = bG
	goto ae
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
ag:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483647), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if v == 0 {
		f = 277
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		i = aP
		goto h
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	i = aR
	goto h
}
func Fn12593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, a7, b, C, D, E, X, F, Y, G, Z, H, aa, I, ab, J int32
	var a8, a9, ac, ba, ad, bb, ae, g, af, bc, ag, bd, ah, h, be, K int32
	var bf, L, bg, p, ai, aj, q, ak, N, O, P, al, Q, am, R, an int32
	var bh, ao, bi, ap, S, bj, aq, bk, ar, i, bl, as, at, bm, bn, bo int32
	var d, e, au, bp, bq, br, bs, T, bt, j, av, aw, bu, bv, bw, ax int32
	var c, bx, by, U, V, ay, az, aA, aB, k, aC, f, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, l, r, aL, aM, s, aN, aO, t, aP, aQ, u, aR int32
	var aS, v, aT, aU, W, w, bz, bA, bB, x, aV, aW, y, aX, aY, z int32
	var aZ, a0, A, a1, a2, B, a3, a4, a5, n int32
	var a6, bC, bD, bE int64
	_, _, _ = bl, bo, bB
	o = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	C = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	if l3 == o {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8799
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	bl = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	as = i + 6331
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 3 {
		goto E
	}
	at = 5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, i+123345, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a5 = m.G1
	Fn12445(m, a5+8696, 190, a5+903)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+123345, b+32)
	a = m.M
	goto d
a:
	au = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[131])))
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[132])))
	bt = *(*int32)(unsafe.Add(a, uint32(T)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bs, T, bt)
	a = m.M
	if j == 0 {
		goto G
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		c = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	c = j
u:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G43
	if bx == by {
		goto H
	}
	k = c
	aC = b + 96 | 4
	f = 0
	aD = -2147483643
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aE = 0
	aF = Fn12434(m, k, aC, aD, aE)
	a = m.M
	if f == aE {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aF != 0 {
		l = aF
		goto J
	}
w:
	aK = m.G1
	Fn12445(m, aK+8696, 192, aK+903)
	a = m.M
	l = 0
J:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		n = l
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		n = l
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
o:
	switch l2 + -3 {
	case 0:
		N = o
		O = 0
		goto x
	case 1:
		aj = o
		goto y
	case 2:
		goto K
	default:
		goto B
	}
p:
	J = 0
	a8 = m.G1
	a9 = Fn12564(m, l3, l1+l2<<2, b+96, J, b+64, l2, D, a8+8799, J)
	a = m.M
	if a9 < J {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		g = ac
		goto L
	}
	ba = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ad {
		goto M
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ad + 1
M:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	g = ae
L:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		h = af
		goto N
	}
	bc = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ag {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	h = ah
N:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if be != 0 {
		goto P
	}
	W = l2
	goto i
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto s
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto t
P:
	K = l2 + 1
	if K == 3 {
		d = h
		e = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bf == 0 {
		W = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		d = h
		e = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+L<<2)))
	if bg == 0 {
		W = L
		goto i
	}
	d = h
	e = g
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if O != 0 {
		S = O
		goto Y
	}
	bh = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ao {
		goto Z
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao + 1
Z:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	S = ap
Y:
	if N != 0 {
		d = N
		e = S
		goto a
	}
	bj = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aq {
		goto aa
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq + 1
aa:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	d = ar
	e = S
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	N = aj
	O = q
	goto x
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aj = p
	goto y
C:
	as = i + 7301
	goto D
E:
	at = 3
	goto F
G:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ad
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aw, bv)
	a = m.M
	if bw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ax = Fn12448(m, T)
	a = m.M
	if ax == 0 {
		goto w
	}
	c = ax
	goto u
H:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
af:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	k = U
	aC = b + 96
	f = V
	aD = 6
	goto I
}
func Fn12594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, a7, b, C, D, E, X, F, Y, G, Z, H, aa, I, ab, J int32
	var a8, a9, ac, ba, ad, bb, ae, g, af, bc, ag, bd, ah, h, be, K int32
	var bf, L, bg, p, ai, aj, q, ak, N, O, P, al, Q, am, R, an int32
	var bh, ao, bi, ap, S, bj, aq, bk, ar, i, bl, as, at, bm, bn, bo int32
	var d, e, au, bp, bq, br, bs, T, bt, j, av, aw, bu, bv, bw, ax int32
	var c, bx, by, U, V, ay, az, aA, aB, k, aC, f, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, l, r, aL, aM, s, aN, aO, t, aP, aQ, u, aR int32
	var aS, v, aT, aU, W, w, bz, bA, bB, x, aV, aW, y, aX, aY, z int32
	var aZ, a0, A, a1, a2, B, a3, a4, a5, n int32
	var a6, bC, bD, bE int64
	_, _, _ = bl, bo, bB
	o = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	C = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	if l3 == o {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8669
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	bl = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	as = i + 6331
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 3 {
		goto E
	}
	at = 5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, i+123345, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a5 = m.G1
	Fn12445(m, a5+8565, 194, a5+903)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, w+123345, b+32)
	a = m.M
	goto d
a:
	au = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[131])))
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[133])))
	bt = *(*int32)(unsafe.Add(a, uint32(T)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bs, T, bt)
	a = m.M
	if j == 0 {
		goto G
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		c = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	c = j
u:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G43
	if bx == by {
		goto H
	}
	k = c
	aC = b + 96 | 4
	f = 0
	aD = -2147483643
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aE = 0
	aF = Fn12434(m, k, aC, aD, aE)
	a = m.M
	if f == aE {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aF != 0 {
		l = aF
		goto J
	}
w:
	aK = m.G1
	Fn12445(m, aK+8565, 196, aK+903)
	a = m.M
	l = 0
J:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		n = l
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		n = l
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
o:
	switch l2 + -3 {
	case 0:
		N = o
		O = 0
		goto x
	case 1:
		aj = o
		goto y
	case 2:
		goto K
	default:
		goto B
	}
p:
	J = 0
	a8 = m.G1
	a9 = Fn12564(m, l3, l1+l2<<2, b+96, J, b+64, l2, D, a8+8669, J)
	a = m.M
	if a9 < J {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		g = ac
		goto L
	}
	ba = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ad {
		goto M
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ad + 1
M:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	g = ae
L:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		h = af
		goto N
	}
	bc = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ag {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	h = ah
N:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if be != 0 {
		goto P
	}
	W = l2
	goto i
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto s
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto t
P:
	K = l2 + 1
	if K == 3 {
		d = h
		e = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bf == 0 {
		W = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		d = h
		e = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+64+L<<2)))
	if bg == 0 {
		W = L
		goto i
	}
	d = h
	e = g
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if O != 0 {
		S = O
		goto Y
	}
	bh = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ao {
		goto Z
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao + 1
Z:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	S = ap
Y:
	if N != 0 {
		d = N
		e = S
		goto a
	}
	bj = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aq {
		goto aa
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq + 1
aa:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	d = ar
	e = S
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	N = aj
	O = q
	goto x
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aj = p
	goto y
C:
	as = i + 7301
	goto D
E:
	at = 3
	goto F
G:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ad
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, aw, bv)
	a = m.M
	if bw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	ax = Fn12448(m, T)
	a = m.M
	if ax == 0 {
		goto w
	}
	c = ax
	goto u
H:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
af:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	k = U
	aC = b + 96
	f = V
	aD = 6
	goto I
}
func Fn12634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a4, b, T, q, U, B, V, C, W, D, X, E, a5, a6, F int32
	var Y, G, Z, H, aa, r, a7, a8, a9, I, ba, bb, ab, ac, J, K int32
	var bc, L, N, f, g, bd, be, bf, bg, ad, ae, bh, bi, bj, O, bk int32
	var k, af, ag, bl, bm, bn, ah, d, bo, ai, bp, aj, bq, br, c, ak int32
	var al, am, bs, P, bt, l, an, ao, bu, bv, bw, ap, e, bx, aq, by int32
	var ar, bz, bA, h, as, at, bB, bC, Q, R, au, av, aw, ax, i, n int32
	var ay, az, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, t int32
	var aM, aN, aO, aP, aQ, j, u, aR, aS, v, aT, aU, w, aV, aW, o int32
	var x, bD, bE, bF, y, aX, aY, z, aZ, a0, A, a1, a2, a3, p int32
	var bG, bH int64
	_, _ = a9, bF
	S = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == S {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 24091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30434
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, r+123345, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a3 = m.G1
	Fn12445(m, a3+24048, 451, a3+903)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 24091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, x+123345, b+32)
	a = m.M
	goto c
E:
	o = g + 2
	goto b
F:
	o = g + 3
	goto b
G:
	o = l2 + K
	goto b
f:
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[131])))
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[136])))
	bk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bj, O, bk)
	a = m.M
	if k == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		d = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	d = k
p:
	bo = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[137])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aj == 0 {
		goto I
	}
	bq = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	c = bq
J:
	if c == 0 {
		t = d
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	am = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[131])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[136])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if l == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
	e = l
s:
	bx = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[138])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ar == 0 {
		goto L
	}
	bz = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bz
M:
	if h == 0 {
		t = e
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G43
	if bB == bC {
		goto N
	}
	i = 0
	n = c
	ay = b + 80 | 4
	az = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aA = 0
	s = Fn12434(m, n, ay, az, aA)
	a = m.M
	if i == aA {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if s == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		j = aJ
		goto x
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	j = aL
x:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		p = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		p = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = j
	goto e
y:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto P
	}
	J = b + 64 + l2<<2
	K = 0
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if bc == 0 {
		goto G
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto Q
	}
	N = l2 + L
P:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 64 + N<<2
	g = N
R:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		o = g
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto S
	}
	o = g + 1
	goto b
B:
	I = 0
	ba = m.G1
	bb = Fn12564(m, l3, U, b+80, I, b+64, l2, q, ba+24091, I)
	a = m.M
	if bb < I {
		goto c
	}
	goto y
m:
	if l2 != 3 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = 0
	a5 = m.G1
	a6 = Fn12564(m, l3, U, b+80, E, b+64, l2, q, a5+24091, E)
	a = m.M
	if a6 < E {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto y
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto n
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto o
S:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto F
	}
	ad = g + 4
	if ad != 3 {
		f = f + 16
		g = ad
		goto R
	}
	goto f
a:
	aQ = m.G1
	Fn12445(m, aQ+24048, 453, aQ+903)
	a = m.M
	j = 0
	goto x
H:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto Z
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, ag, bm)
	a = m.M
	if bn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ah = Fn12448(m, O)
	a = m.M
	if ah == 0 {
		goto a
	}
	d = ah
	goto p
I:
	br = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	c = br
	goto J
l:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
q:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	goto l
K:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto aa
	}
	bu = m.G11
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ao, bv)
	a = m.M
	if bw == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ap = Fn12448(m, P)
	a = m.M
	if ap == 0 {
		goto l
	}
	e = ap
	goto s
L:
	bA = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bA
	goto M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ab:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	i = R
	n = Q
	ay = b + 80
	az = 4
	goto O
}
func Fn12788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a4, b, S, E, F, T, a5, a6, U, a7, V, a8, W, G, X int32
	var a9, s, Y, H, ba, t, bb, bc, bd, u, Z, aa, I, ab, be, ac int32
	var bf, bg, bh, v, ad, bi, J, K, ae, bj, bk, L, bl, o, af, w int32
	var bm, bn, bo, x, ag, ah, y, ai, aj, ak, al, bp, bq, br, am, f int32
	var bs, an, bt, ao, bu, bv, c, ap, aq, ar, bw, N, bx, p, as, at int32
	var by, bz, bA, au, g, bB, av, bC, aw, bD, bE, d, ax, ay, bF, bG int32
	var O, P, az, aA, aB, aC, h, e, aD, aE, bH, n, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, z, aP, aQ, A, Q, aR, aS, i, k, j int32
	var aT, aU, aV, aW, l, aX, q, B, aY, aZ, C, a0, a1, D, a2, a3 int32
	var r int32
	var bI, bJ int64
	_, _ = bd, bo
	R = 0
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	if l3 == R {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 82745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 123923
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+123345, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	ak = m.G1
	Fn12714(m, ak+82738, 251, ak+3029)
	a = m.M
	r = 0
d:
	m.G0 = b + 112
	return r
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = q
	goto d
a:
	aX = m.G1
	Fn12714(m, aX+82738, l, aX+3029)
	a = m.M
	q = 0
	goto o
j:
	bs = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[144])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ao == 0 {
		goto C
	}
	bu = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	c = bu
D:
	if c != 0 {
		goto E
	}
	A = f
	Q = 252
F:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if c == 0 {
		l = Q
		goto a
	}
	i = 0
	k = c
	j = Q
b:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if i == 0 {
		l = j
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		l = j
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		l = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto a
G:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto r
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, al, bq)
	a = m.M
	if br != 0 {
		goto H
	}
	l = 252
	goto a
k:
	ae = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[142])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[143])))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bk, L, bl)
	a = m.M
	if o == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
	f = o
	goto j
m:
	if l2 != 1 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	be = m.G31
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto J
	}
	bf = m.G31
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
J:
	bg = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[141])))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	bi = m.G31
	J = v
	K = bi
	goto k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
n:
	a5 = m.G1
	a6 = Fn12760(m, l3, l1+l2<<2, b+80, b+64, l2, E, a5+82745)
	a = m.M
	if a6 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U != 0 {
		G = U
		goto L
	}
	a7 = m.G31
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < V {
		goto M
	}
	a8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a8))) = V + 1
M:
	W = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	G = W
L:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		H = X
		goto N
	}
	a9 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[141])))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	H = s
N:
	if l2 != 0 {
		J = H
		K = G
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba != 0 {
		J = H
		K = G
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 82745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 123923
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+123345, b+32)
	a = m.M
	goto e
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	goto n
r:
	am = Fn12720(m, L)
	a = m.M
	if am != 0 {
		f = am
		goto j
	}
	l = 252
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
C:
	bv = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	c = bv
	goto D
E:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ar = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[142])))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[143])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bw, N, bx)
	a = m.M
	if p == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		g = p
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
	g = p
t:
	bB = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[145])))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aw == 0 {
		goto R
	}
	bD = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	d = bD
S:
	if d != 0 {
		goto T
	}
	A = g
	Q = 253
	goto F
u:
	i = 0
	k = c
	j = 253
	goto b
Q:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto U
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, at, bz)
	a = m.M
	if bA == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	au = Fn12720(m, N)
	a = m.M
	if au == 0 {
		goto u
	}
	g = au
	goto t
R:
	bE = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	d = bE
	goto S
T:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G43
	if bF == bG {
		goto V
	}
	h = c
	e = 0
	aD = b + 80 | 4
	aE = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bH = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[146])))
	if n == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
Y:
	aG = m.Env.PyObject_Vectorcall(m, h, aD, aE, n)
	a = m.M
	if e == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aG != 0 {
		q = aG
		goto o
	}
	l = 252
	goto a
V:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	h = O
	e = P
	aD = b + 80
	aE = 2
	goto W
X:
	z = 252
	if e == 0 {
		i = d
		k = h
		j = z
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		i = d
		k = h
		j = z
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		i = d
		k = h
		j = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	j = z
	goto b
}
func Fn12794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a9, b, G, H, I, X, ba, bb, Y, bc, Z, bd, aa, J, ab int32
	var be, n, ac, K, ad, bf, ae, bg, af, L, ag, bh, ah, bi, ai, N int32
	var bj, o, bk, bl, bm, p, aj, ak, O, al, bn, am, bo, bp, bq, q int32
	var an, br, r, bs, ao, bt, s, P, Q, R, S, ap, bu, bv, T, bw int32
	var h, aq, t, bx, by, bz, u, ar, as, v, at, au, w, av, aw, x int32
	var ax, ay, az, aA, bA, bB, bC, aB, d, bD, aC, bE, aD, bF, bG, f int32
	var y, aE, bH, bI, i, j, aF, aG, U, V, aH, aI, c, e, z, A int32
	var bJ, g, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, k, B, aY, aZ, C, a0, a1, D, a2, a3, E, a4, a5, F, a6 int32
	var a7, l int32
	var a8, bK, bL, bM int64
	_, _ = bm, bz
	W = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	G = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == W {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 82816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, t+123345, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	az = m.G1
	Fn12714(m, az+82809, 313, az+3029)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		l = k
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		l = k
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = k
	goto c
a:
	aX = m.G1
	Fn12714(m, aX+82809, 333, aX+3029)
	a = m.M
	k = 0
	goto t
m:
	bD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[150])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aD == 0 {
		goto B
	}
	bF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	f = bF
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto D
	}
	if 1073741823 < y {
		goto u
	}
	aE = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G43
	if bH == bI {
		goto E
	}
	c = 0
	e = f
	z = b + 96 | 4
	A = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bJ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[151])))
	if g == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
G:
	aK = m.Env.PyObject_Vectorcall(m, e, z, A, g)
	a = m.M
	if c == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aK == 0 {
		goto a
	}
	k = aK
	goto t
H:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto I
	}
	bA = m.G11
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aA, bB)
	a = m.M
	if bC == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aB = Fn12720(m, T)
	a = m.M
	if aB == 0 {
		goto a
	}
	d = aB
	goto m
p:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[142])))
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[143])))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bv, T, bw)
	a = m.M
	if h == 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		d = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	d = h
	goto m
r:
	if l2 != 1 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bn = m.G30
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < am {
		goto K
	}
	bo = m.G30
	*(*int32)(unsafe.Add(a, uint32(bo))) = am + 1
K:
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[141])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	br = m.G30
	r = *(*int32)(unsafe.Add(a, uint32(br)))
	if r < 1073741824 {
		goto M
	}
	bs = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
x:
	s = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	P = s
	Q = q
	R = s
	S = s
	goto p
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	ba = m.G1
	bb = Fn12760(m, l3, l1+l2<<2, b+96, b+64, l2, H, ba+82816)
	a = m.M
	if bb < 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		J = Y
		goto N
	}
	bc = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Z {
		goto O
	}
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z + 1
O:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	J = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		K = ab
		goto P
	}
	be = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[141])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	K = n
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad != 0 {
		L = ad
		goto R
	}
	bf = m.G30
	ae = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ae {
		goto S
	}
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(bg))) = ae + 1
S:
	af = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	L = af
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag != 0 {
		N = ag
		goto T
	}
	bh = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto U
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
U:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	N = ai
T:
	if l2 != 0 {
		P = N
		Q = K
		R = J
		S = L
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj != 0 {
		P = N
		Q = K
		R = J
		S = L
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+123345, b+32)
	a = m.M
	goto d
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto s
M:
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(ao))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if r == 1073741823 {
		goto x
	}
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(bt))) = r + 2
	goto x
B:
	bG = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	f = bG
	goto C
y:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto a
D:
	if 1073741823 < y {
		goto a
	}
	aV = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto a
	}
	aW = d
	goto y
E:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
W:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
X:
	U = 2
	V = b + 96
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		c = j
		e = i
		z = V
		A = U
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		c = j
		e = i
		z = V
		A = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	e = i
	z = V
	A = U
	goto n
F:
	if c == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU == 0 {
		aW = e
		goto y
	}
	goto a
	goto a
}
func Fn12795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a9, b, G, H, I, X, ba, bb, Y, bc, Z, bd, aa, J, ab int32
	var be, ac, bf, ad, K, ae, bg, n, af, L, ag, bh, ah, bi, ai, N int32
	var bj, o, bk, bl, bm, p, aj, ak, O, al, bn, q, bo, am, bp, bq int32
	var br, r, an, bs, ao, bt, s, P, Q, R, S, ap, bu, bv, T, bw int32
	var h, aq, t, bx, by, bz, u, ar, as, v, at, au, w, av, aw, x int32
	var ax, ay, az, aA, bA, bB, bC, aB, d, bD, aC, bE, aD, bF, bG, f int32
	var y, aE, bH, bI, i, j, aF, aG, U, V, aH, aI, c, e, z, A int32
	var bJ, g, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, k, B, aY, aZ, C, a0, a1, D, a2, a3, E, a4, a5, F, a6 int32
	var a7, l int32
	var a8, bK, bL, bM int64
	_, _ = bm, bz
	W = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	G = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == W {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 83003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, t+123345, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	az = m.G1
	Fn12714(m, az+82996, 336, az+3029)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		l = k
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		l = k
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = k
	goto c
a:
	aX = m.G1
	Fn12714(m, aX+82996, 357, aX+3029)
	a = m.M
	k = 0
	goto t
m:
	bD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[156])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aD == 0 {
		goto B
	}
	bF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	f = bF
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto D
	}
	if 1073741823 < y {
		goto u
	}
	aE = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G43
	if bH == bI {
		goto E
	}
	c = 0
	e = f
	z = b + 96 | 4
	A = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bJ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[157])))
	if g == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
G:
	aK = m.Env.PyObject_Vectorcall(m, e, z, A, g)
	a = m.M
	if c == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aK == 0 {
		goto a
	}
	k = aK
	goto t
H:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto I
	}
	bA = m.G11
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aA, bB)
	a = m.M
	if bC == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aB = Fn12720(m, T)
	a = m.M
	if aB == 0 {
		goto a
	}
	d = aB
	goto m
p:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[142])))
	T = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[143])))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bv, T, bw)
	a = m.M
	if h == 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		d = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	d = h
	goto m
r:
	if l2 != 1 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bn = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(bn)))
	if q < 1073741824 {
		goto K
	}
	bo = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
x:
	bq = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[155])))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bs = m.G30
	ao = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ao {
		goto M
	}
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(bt))) = ao + 1
M:
	s = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	P = s
	Q = r
	R = s
	S = s
	goto p
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	ba = m.G1
	bb = Fn12760(m, l3, l1+l2<<2, b+96, b+64, l2, H, ba+83003)
	a = m.M
	if bb < 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		J = Y
		goto N
	}
	bc = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Z {
		goto O
	}
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z + 1
O:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	J = aa
N:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		K = ab
		goto P
	}
	be = m.G30
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto Q
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
Q:
	ad = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	K = ad
P:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae != 0 {
		L = ae
		goto R
	}
	bg = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[155])))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	L = n
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag != 0 {
		N = ag
		goto T
	}
	bh = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ah {
		goto U
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = ah + 1
U:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	N = ai
T:
	if l2 != 0 {
		P = N
		Q = L
		R = J
		S = K
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj != 0 {
		P = N
		Q = L
		R = J
		S = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 83003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, o+123345, b+32)
	a = m.M
	goto d
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto s
K:
	am = m.G30
	*(*int32)(unsafe.Add(a, uint32(am))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	if q == 1073741823 {
		goto x
	}
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(bp))) = q + 2
	goto x
B:
	bG = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	f = bG
	goto C
y:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto a
D:
	if 1073741823 < y {
		goto a
	}
	aV = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto a
	}
	aW = d
	goto y
E:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
W:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
X:
	U = 2
	V = b + 96
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		c = j
		e = i
		z = V
		A = U
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		c = j
		e = i
		z = V
		A = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = j
	e = i
	z = V
	A = U
	goto n
F:
	if c == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU == 0 {
		aW = e
		goto y
	}
	goto a
	goto a
}
func Fn14293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, S, a6, u, T, C, U, D, V, E, a7, a8, F, W, G int32
	var X, v, a9, ba, bb, H, bc, bd, Y, I, J, Z, be, aa, ab, K int32
	var h, i, bf, bg, bh, bi, ac, g, L, ad, bj, c, bk, bl, ae, af int32
	var bm, bn, d, w, ag, bo, N, bp, n, ah, ai, bq, br, bs, aj, e int32
	var bt, ak, bu, al, bv, bw, j, bx, by, O, P, am, an, ao, ap, o int32
	var k, aq, ar, as, p, at, au, av, aw, ax, ay, f, az, aA, aB, aC int32
	var aD, aE, bz, bA, Q, R, aF, aG, aH, aI, q, aJ, l, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, r, x, aW, aX, y, aY, aZ int32
	var s, z, bB, bC, bD, A, a0, a1, B, a2, a3, a4, t int32
	var bE int64
	_, _ = bb, bD
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bE = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 84717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+123345, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a4 = m.G1
	Fn14214(m, a4+84712, 220, a4+760)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 84717
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30434
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+123345, b+32)
	a = m.M
	goto b
B:
	s = h + 2
	goto a
C:
	s = h + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		c = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bj
D:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[160])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if af == 0 {
		goto E
	}
	bm = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	d = bm
F:
	w = 0
	if d == w {
		f = w
		goto f
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[161])))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[162])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if n == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		e = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	e = n
o:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[163])))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto H
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	j = bv
I:
	if j != 0 {
		goto J
	}
	f = e
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aV = m.G1
	Fn14214(m, aV+84712, 221, aV+760)
	a = m.M
	r = 0
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = r
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		t = r
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = r
	goto d
q:
	Y = (2 - l2) & 3
	if Y == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	Z = Y
M:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be == 0 {
		s = I
		goto a
	}
	aa = I + 1
	ab = Z + -1
	if ab != 0 {
		I = aa
		J = J + 4
		Z = ab
		goto M
	}
	K = aa
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = K
	i = b + 56 + K<<2
N:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf == 0 {
		s = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bg != 0 {
		goto O
	}
	s = h + 1
	goto a
y:
	H = 0
	bc = m.G1
	bd = Fn14262(m, l3, T, b+64, H, b+56, l2, u, bc+84717, H)
	a = m.M
	if bd < H {
		goto b
	}
	goto q
m:
	if l2 != 2 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	a7 = m.G1
	a8 = Fn14262(m, l3, T, b+64, E, b+56, l2, u, a7+84717, E)
	a = m.M
	if a8 < E {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
O:
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bh == 0 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bi == 0 {
		goto C
	}
	ac = h + 4
	if ac != 2 {
		h = ac
		i = i + 16
		goto N
	}
	goto e
E:
	bn = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	d = bn
	goto F
T:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G43
	if bz == bA {
		goto U
	}
	q = c
	aJ = b + 68
	l = 0
	aK = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aL = 0
	aM = Fn14216(m, q, aJ, aK, aL)
	a = m.M
	if l == aL {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aM != 0 {
		r = aM
		goto K
	}
	goto g
G:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto W
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs == 0 {
		f = w
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aj = Fn14217(m, N)
	a = m.M
	if aj == 0 {
		f = w
		goto f
	}
	e = aj
	goto o
H:
	bw = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	j = bw
	goto I
J:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G43
	if bx == by {
		goto X
	}
	o = e
	k = 0
	aq = b + 68
	ar = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	as = 0
	p = Fn14216(m, o, aq, ar, as)
	a = m.M
	if k == as {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p != 0 {
		goto T
	}
	f = 0
	goto f
X:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	o = O
	k = P
	aq = b + 64
	ar = 3
	goto Y
U:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	q = Q
	aJ = b + 64
	l = R
	aK = 3
	goto V
}
func Fn14360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aW, b, Q, q, R, B, S, C, T, D, U, aX, aY, E, V int32
	var F, W, G, X, r, aZ, a0, a1, a2, a3, Y, Z, H, I, a4, J int32
	var K, j, k, a5, a6, a7, a8, aa, a9, ab, c, i, ac, ba, bb, ad int32
	var ae, af, ag, ah, bc, bd, g, ai, aj, be, ak, bf, al, bg, bh, e int32
	var n, am, an, L, bi, ao, bj, bk, d, ap, aq, ar, as, at, au, bl int32
	var bm, s, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, l, aF, bn int32
	var t, N, O, aG, aH, aI, h, u, aJ, aK, v, aL, aM, w, aN, aO int32
	var o, x, bo, bp, bq, y, aP, aQ, z, aR, aS, A, aT, aU, aV, p int32
	var br, bs int64
	_, _ = a1, bq
	P = 0
	aW = m.G0
	b = aW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == P {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 33976
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30434
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+123345, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	aV = m.G1
	Fn14309(m, aV+33968, 46, aV+2550)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 33976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30434
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, x+123345, b+32)
	a = m.M
	goto d
B:
	o = k + 2
	goto b
C:
	o = k + 3
	goto b
D:
	o = l2 + I
	goto b
g:
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[166])))
	if c != i {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ad = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if ad != 0 {
		f = ad
		goto c
	}
	aH = 48
G:
	aI = m.G1
	Fn14309(m, aI+33968, aH, aI+2550)
	a = m.M
	h = 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		p = h
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		p = h
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		p = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto f
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		K = l2
		goto H
	}
	H = b + 80 + l2<<2
	I = 0
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == 0 {
		goto D
	}
	J = I + 1
	if Z^J != 3 {
		H = H + 4
		I = J
		goto I
	}
	K = l2 + J
H:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + K<<2
	k = K
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a5 == 0 {
		o = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a6 != 0 {
		goto K
	}
	o = k + 1
	goto b
y:
	a2 = m.G1
	a3 = Fn14349(m, l3, R, b+64, b+80, l2, q, a2+33976)
	a = m.M
	if a3 < 0 {
		goto d
	}
	goto q
m:
	if l2 != 3 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto g
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aX = m.G1
	aY = Fn14349(m, l3, R, b+64, b+80, l2, q, aX+33976)
	a = m.M
	if aY < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto q
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto n
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto o
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a7 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a8 == 0 {
		goto C
	}
	aa = k + 4
	if aa != 3 {
		j = j + 16
		k = aa
		goto J
	}
	goto g
r:
	if 1073741823 < N {
		h = t
		goto h
	}
	aG = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aG
	if aG != 0 {
		h = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = t
	goto h
a:
	aF = m.G1
	Fn14309(m, aF+33968, l, aF+2550)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 0
	N = bn
	O = g
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if d == 0 {
		l = n
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		l = n
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		l = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = n
	goto a
c:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az <= 1073741823 {
		goto R
	}
	h = f
	goto h
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g == 0 {
		aH = 50
		goto G
	}
	be = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[168])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if al == 0 {
		goto T
	}
	bg = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	e = bg
U:
	n = 51
	if e == 0 {
		l = n
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[168])))
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[166])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ao == 0 {
		goto V
	}
	bj = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, L, an)
	a = m.M
	d = bj
W:
	if d == 0 {
		goto s
	}
	ap = Fn14361(m, e, d)
	a = m.M
	if ap < 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if ap == 0 {
		f = g
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483645), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if s != 0 {
		goto Y
	}
	l = 52
	goto a
T:
	bh = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	e = bh
	goto U
V:
	bk = m.Env.PyObject_GetAttr(m, L, an)
	a = m.M
	d = bk
	goto W
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		f = g
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		f = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = g
	goto c
R:
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	t = f
	N = aA
	O = f
	goto r
}
