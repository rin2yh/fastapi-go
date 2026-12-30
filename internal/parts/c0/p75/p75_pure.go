//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p74"
	"unsafe"
)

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
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	bK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 42416
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30144
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, s+122397, b)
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
	Fn388(m, aX+42397, 1864, aX+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 42416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, x+122397, b+32)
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
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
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
	Fn388(m, aN+42397, g, aN+2351)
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
	a8 = Fn524(m, l3, O, b+56, F, b+72, l2, r, a7+42416, F)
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
	a3 = Fn524(m, l3, O, b+56, C, b+72, l2, r, a2+42416, C)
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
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
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, cC, b, av, W, X, aw, Y, ax, Z, ay, aa, cD, cE, az, cF int32
	var aA, cG, aB, ab, aC, cH, aD, cI, aE, ac, cJ, I, cK, cL, cM, J int32
	var aF, aG, K, aH, aI, L, aJ, ad, ae, af, aK, cN, aL, cO, aM, ag int32
	var cP, aN, cQ, aO, o, s, c, aP, aQ, cR, aR, cS, ah, cT, A, aS int32
	var v, cU, aT, aU, aV, cV, cW, cX, N, aW, aX, O, aY, aZ, a0, a1 int32
	var cY, cZ, c0, c1, c2, a2, i, c3, c4, ai, aj, a3, a4, a5, a6, B int32
	var w, a7, a8, a9, ba, bb, bc, bd, be, c5, c6, bf, c7, bg, c8, d int32
	var c9, da, bh, db, bi, dc, dd, ak, de, df, bj, dg, bk, dh, e, di int32
	var bl, dj, bm, dk, dl, g, dm, dn, do, dp, bn, bo, bp, bq, al, br int32
	var am, dq, t, bs, dr, ds, f, bt, bu, bv, bw, dt, du, dv, dw, bx int32
	var dx, by, dy, bz, dz, dA, u, dB, dC, bA, bB, bC, bD, dD, an, dE int32
	var C, bE, bF, dF, dG, dH, bG, bH, bI, dI, dJ, bJ, bK, bL, bM, bN int32
	var j, dK, dL, ao, ap, bO, bP, bQ, bR, D, bS, x, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, dM, aq, dN, E, b3, b4, dO, dP, dQ, b5 int32
	var k, dR, dS, ar, as, b6, b7, b8, b9, ca, F, y, cb, cc, cd, ce int32
	var cf, cg, P, ch, ci, dT, at, Q, cj, R, S, ck, cl, cm, cn, z int32
	var co, au, p, q, r, cp, cq, cr, l, n, h, cs, ct, cu, cv, T int32
	var cw, cx, U, cy, cz, V, cA, cB, G int32
	var dU, dV int64
	_, _, _ = cM, cU, cX
	H = 0
	cC = m.G0
	b = cC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	av = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	if l3 == H {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto h
	}
	if W == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 69133
	cU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aT = v + 6181
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 1 {
		goto ae
	}
	aU = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if l2 < 1 {
		goto ag
	}
	aV = v + 30144
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, v+122397, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	a0 = m.G1
	Fn388(m, a0+69114, 2762, a0+2351)
	a = m.M
	G = 0
e:
	m.G0 = b + 96
	return G
b:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto x
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		G = h
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		G = h
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		G = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	G = h
	goto e
y:
	l = cq
	n = cr
	h = 0
	goto b
a:
	cp = m.G1
	Fn388(m, cp+69114, p, cp+2351)
	a = m.M
	cq = q
	cr = r
	goto y
m:
	p = 2765
	q = o
	r = au
	goto a
z:
	c9 = m.G5
	if o != c9 {
		e = o
		goto A
	}
	da = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[14])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bi == 0 {
		goto ai
	}
	dc = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	ak = dc
aj:
	de = m.G5
	if ak != 0 {
		goto ak
	}
	p = 2767
	q = de
	r = d
	goto a
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = m.G43
	if c3 == c4 {
		goto al
	}
	B = i
	w = 0
	a7 = b + 68
	a8 = -2147483648
am:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ba = Fn399(m, B, a7, a8)
	a = m.M
	if w == a9 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	c5 = m.G5
	if ba == 0 {
		au = c5
		goto m
	}
	c6 = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bf {
		goto C
	}
	c7 = m.G5
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = bg
	if bg != 0 {
		goto C
	}
	c8 = m.G5
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
C:
	d = ba
	goto z
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ao
	}
	cY = m.G11
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.G5
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a1, cZ)
	a = m.M
	if c1 == 0 {
		au = c0
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	c2 = m.G5
	a2 = Fn410(m, ah)
	a = m.M
	if a2 == 0 {
		au = c2
		goto m
	}
	i = a2
	goto n
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
aq:
	cR = m.G5
	if s != cR {
		d = s
		goto z
	}
	aR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[12])))
	ah = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[15])))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cS, ah, cT)
	a = m.M
	if A == 0 {
		goto an
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		i = A
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS + 1
	i = A
	goto n
s:
	switch l2 + -1 {
	case 0:
		ad = 0
		ae = H
		goto D
	case 1:
		aI = H
		goto E
	case 2:
		goto ar
	default:
		goto ab
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
t:
	aa = 0
	cD = m.G1
	cE = Fn524(m, l3, l1+l2<<2, b+64, aa, b+80, l2, W, cD+69133, aa)
	a = m.M
	if cE < aa {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az != 0 {
		ab = az
		goto as
	}
	cF = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aA {
		goto at
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aA + 1
at:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	ab = aB
as:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		ac = aC
		goto au
	}
	cH = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aD {
		goto av
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aD + 1
av:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	ac = aE
au:
	if l2 != 0 {
		o = ab
		s = ac
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ != 0 {
		o = ab
		s = ac
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 69133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 122975
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, I+122397, b+32)
	a = m.M
	goto h
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	goto t
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto u
aa:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto v
D:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	if ad != 0 {
		ag = ad
		goto aA
	}
	cN = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aL {
		goto aB
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aL + 1
aB:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	ag = aM
aA:
	if ae != 0 {
		o = ag
		s = ae
		goto f
	}
	cP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aN {
		goto aC
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN + 1
aC:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	o = ag
	s = aO
	goto f
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	ad = L
	ae = aI
	goto D
ar:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aH + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	aI = K
	goto E
ac:
	aT = v + 7131
	goto ad
ae:
	aU = 1
	goto af
ag:
	aV = v + 122975
	goto ah
al:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	B = ai
	w = aj
	a7 = b + 64
	a8 = 1
	goto am
A:
	di = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[8])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bm == 0 {
		goto aH
	}
	dk = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	g = dk
aI:
	if g != 0 {
		goto aJ
	}
	p = 2768
	q = e
	r = d
	goto a
ai:
	dd = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	ak = dd
	goto aj
ak:
	df = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bj {
		goto G
	}
	dg = m.G5
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = bk
	if bk != 0 {
		goto G
	}
	dh = m.G5
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
G:
	e = ak
	goto A
aH:
	dl = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	g = dl
	goto aI
aJ:
	dm = m.G31
	if g == dm {
		goto H
	}
	dn = m.G30
	if g == dn {
		goto H
	}
	do = m.G5
	if g != do {
		goto aK
	}
H:
	dp = m.G31
	bo = base.B2i32(g == dp)
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if bo == 0 {
		goto aM
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		am = al
		goto aN
	}
	br = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	am = br
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dq = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[16])))
	if t == 0 {
		goto aO
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
aP:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[17])))
	f = m.Env.PyObject_VectorcallMethod(m, ds, b+64, int32(-2147483647), t)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if f != 0 {
		goto aQ
	}
	z = 2769
c:
	co = m.G1
	Fn388(m, co+69114, z, co+2351)
	a = m.M
	cq = e
	cr = d
	goto y
L:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	z = cn
	goto c
M:
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		z = S
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		z = S
		goto c
	}
	cm = R
	cn = S
	goto L
aK:
	bn = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bn {
		bo = bn
		goto aL
	}
	R = g
	S = 2768
	goto M
N:
	if 1073741823 < at {
		l = e
		n = d
		h = Q
		goto b
	}
	cj = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		l = e
		n = d
		h = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	n = d
	h = Q
	goto b
O:
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	at = dT
	Q = ci
	goto N
g:
	ch = m.G1
	Fn388(m, ch+69114, P, ch+2351)
	a = m.M
	ci = 0
	goto O
P:
	if bZ == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b0 <= 1073741823 {
		goto aS
	}
	l = e
	n = d
	h = f
	goto b
p:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dL = m.G43
	if dK == dL {
		goto aT
	}
	D = j
	bS = b + 68
	x = 0
	bT = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	bU = Fn399(m, D, bS, bT)
	a = m.M
	if x == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if bU != 0 {
		l = e
		n = d
		h = bU
		goto b
	}
	p = 2774
	q = e
	r = d
	goto a
aO:
	if am <= 1073741823 {
		goto aV
	}
	z = 2769
	goto c
aM:
	dx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[9])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bz == 0 {
		goto aW
	}
	dz = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	u = dz
aX:
	if u != 0 {
		goto aY
	}
	p = 2773
	q = e
	r = d
	goto a
aQ:
	dt = m.G31
	if f == dt {
		goto R
	}
	du = m.G30
	if f == du {
		goto R
	}
	dv = m.G5
	if f != dv {
		goto aZ
	}
R:
	dw = m.G31
	bZ = base.B2i32(f == dw)
	goto P
aZ:
	bx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bx {
		bZ = bx
		goto P
	}
	P = 2770
	goto g
aW:
	dA = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	u = dA
	goto aX
aY:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[10])))
	bA = Fn595(m, u, dC)
	a = m.M
	if !(0 <= bA) {
		R = u
		S = 2773
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if bA == 0 {
		goto a0
	}
	bD = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[12])))
	an = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[13])))
	dE = *(*int32)(unsafe.Add(a, uint32(an)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dD, an, dE)
	a = m.M
	if C == 0 {
		goto a1
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		j = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE + 1
	j = C
	goto p
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bI = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bJ = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if bJ != 0 {
		l = e
		n = d
		h = bJ
		goto b
	}
	p = 2776
	q = e
	r = d
	goto a
a1:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto U
	}
	dF = m.G11
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bF, dG)
	a = m.M
	if dH != 0 {
		goto a3
	}
	p = 2774
	q = e
	r = d
	goto a
U:
	bG = Fn410(m, an)
	a = m.M
	if bG != 0 {
		j = bG
		goto p
	}
	p = 2774
	q = e
	r = d
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aV:
	bM = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	bN = 2769
	if bM != 0 {
		z = bN
		goto c
	}
	cm = c
	cn = bN
	goto L
aT:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bO + 1
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bP {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bP + 1
a5:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	D = ao
	bS = b + 64
	x = ap
	bT = 2
	goto aU
aR:
	b2 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[12])))
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[13])))
	dN = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aq, dN)
	a = m.M
	if E == 0 {
		goto a6
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		k = E
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b3 + 1
	k = E
W:
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dS = m.G43
	if dR == dS {
		goto a7
	}
	ca = b + 68
	F = k
	y = 0
	cb = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cc = Fn399(m, F, ca, cb)
	a = m.M
	if y == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if cc != 0 {
		ci = cc
		goto O
	}
	P = 2772
	goto g
aS:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	at = b1
	Q = f
	goto N
a6:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto Y
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b4, dP)
	a = m.M
	if dQ != 0 {
		goto a9
	}
	P = 2772
	goto g
Y:
	b5 = Fn410(m, aq)
	a = m.M
	if b5 != 0 {
		k = b5
		goto W
	}
	P = 2772
	goto g
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a7:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	ca = b + 64
	F = ar
	y = as
	cb = 2
	goto a8
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, c6, b, c, c7, c8, a6, c9, da, db, j, a7, a8, a9, dc, dd int32
	var de, ay, H, df, dg, dh, di, az, I, dj, ba, aA, dk, bb, dl, dm int32
	var g, bc, bd, dn, do, dp, dq, dr, be, bf, aB, bg, bh, bi, bj, bk int32
	var ds, aC, dt, J, bl, bm, du, dv, dw, bn, k, dx, bo, dy, bp, dz int32
	var dA, h, bq, br, dB, bs, aD, dC, bt, dD, dE, n, dF, dG, aE, aF int32
	var bu, bv, bw, bx, x, by, o, bz, dH, dI, p, bA, K, bB, bC, bD int32
	var bE, bF, bG, bH, bI, aG, bJ, bK, bL, bM, bN, bO, aa, bP, bQ, dJ int32
	var L, ab, bR, bS, dK, e, dL, bT, bU, dM, bV, dN, dO, bW, bX, ac int32
	var bY, dP, aH, ad, bZ, dQ, b0, ae, b1, b2, N, dR, dS, dT, dU, b3 int32
	var b4, b5, dV, dW, dX, af, b6, ag, b7, ah, b8, f, dY, dZ, ai, y int32
	var b9, d0, z, d1, O, ca, d2, d3, cb, cc, q, r, s, aj, cd, ce int32
	var ak, cf, cg, al, ch, ci, cj, aI, ck, cl, d4, aJ, i, d5, cm, cn int32
	var d6, d7, t, aK, d8, d9, aL, aM, co, cp, cq, cr, u, cs, A, ct int32
	var ea, eb, v, cu, aN, cv, cw, cx, cy, cz, cA, cB, cC, aO, cD, cE int32
	var cF, aP, aQ, aR, aS, aT, aU, l, aV, cG, ec, cH, aW, cI, ed, cJ int32
	var am, cK, cL, ee, cM, cN, cO, cP, ef, eg, cQ, aX, cR, cS, an, aY int32
	var aZ, a0, cT, cU, eh, ei, ej, ek, el, a1, a2, a3, a4, P, Q, R int32
	var S, T, U, cV, cW, B, C, D, E, F, ao, ap, aq, ar, as, cX int32
	var cY, V, W, w, X, cZ, c0, at, au, av, c1, c2, Y, Z, aw, ax int32
	var c3, c4, d, em, c5, en, G int32
	_, _, _ = dU, dX, el
	a5 = 0
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c7 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
		G = a5
	}
c:
	m.G0 = b + 80
	return G
v:
	en = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = en
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto v
a:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if em == 0 {
		goto e
	}
	Fn2880(m, 1)
	a = m.M
	c5 = m.G1
	Fn2373(m, c5+58222, d, c5+2228)
	a = m.M
	goto e
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c3 {
		d = aw
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c4
	if c4 != 0 {
		d = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	d = aw
	goto a
f:
	if Z == 0 {
		d = Y
		goto a
	}
	aw = Y
	ax = Z
	goto w
x:
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		Y = au
		Z = av
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		Y = au
		Z = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Y = au
	Z = av
	goto f
g:
	if w == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	if V == 0 {
		Y = W
		Z = X
		goto f
	}
	at = V
	au = W
	av = X
	goto x
y:
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		V = ao
		W = ap
		w = ar
		X = as
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		V = ao
		W = ap
		w = ar
		X = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = ao
	W = ap
	w = ar
	X = as
	goto g
d:
	if D == 0 {
		V = B
		W = C
		w = E
		X = F
		goto g
	}
	ao = B
	ap = C
	aq = D
	ar = E
	as = F
	goto y
i:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		B = Q
		C = R
		D = S
		E = T
		F = U
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		B = Q
		C = R
		D = S
		E = T
		F = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = Q
	C = R
	D = S
	E = T
	F = U
	goto d
j:
	a4 = 0
	P = a1
	Q = a4
	R = a2
	S = a3
	T = a4
	U = a4
	goto i
k:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	eh = Fn3073(m)
	a = m.M
	if eh != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	ei = m.G1
	ej = m.G25
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+59132, b+32)
	a = m.M
T:
	B = aY
	C = 996
	D = y
	E = 0
	F = 0
	goto d
U:
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l != 0 {
		goto V
	}
	aw = 997
	ax = aN
	goto w
A:
	aU = 0
	if aP == aU {
		B = aQ
		C = aR
		D = aS
		E = aT
		F = aU
		goto d
	}
	P = aP
	Q = aQ
	R = aR
	S = aS
	T = aT
	U = aU
	goto i
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	if ab == 0 {
		e = L
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bR {
		e = L
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e = dK
B:
	dL = m.G5
	if e != dL {
		goto X
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		goto e
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bU + 1
	goto e
C:
	bk = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[22])))
	aC = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[24])))
	dt = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aC, dt)
	a = m.M
	if J == 0 {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		k = J
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bl + 1
	k = J
D:
	dx = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[25])))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bp == 0 {
		goto Z
	}
	dz = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, k, bo)
	a = m.M
	h = dz
aa:
	if h != 0 {
		goto ab
	}
	a1 = k
	a2 = 992
	a3 = 0
	goto j
S:
	if l2 != 0 {
		goto C
	}
	d = 997
	goto a
R:
	if l2 != 0 {
		goto ac
	}
	d = 992
	goto a
Q:
	c8 = m.G5
	if l2 == c8 {
		goto ad
	}
	a6 = 978
	if l2 == 0 {
		d = a6
		goto a
	}
	c9 = m.G1
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+34095)
	a = m.M
	d = a6
	goto a
ad:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		d = 984
		goto a
	}
	a7 = 0
	a8 = 984
	a9 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[18])))
	dd = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[19])))
	de = m.Env.PyDict_SetItem(m, j, dc, dd)
	a = m.M
	if de < a7 {
		a1 = j
		a2 = a8
		a3 = a7
		goto j
	}
	ay = 0
	H = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	dg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	az = Fn2368(m, H+688116, ay, df, c, dg, dh, di)
	a = m.M
	if az == ay {
		a1 = j
		a2 = a8
		a3 = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = j
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	if I == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	dj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[26])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bb == 0 {
		goto ae
	}
	dl = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, aA, ba)
	a = m.M
	g = dl
af:
	bc = 990
	if g == 0 {
		d = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	be = m.Env.PyObject_VectorcallMethod(m, dr, b+48, int32(-2147483644), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto n
	}
	aB = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		bh = aB
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg
ah:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if be == 0 {
		d = bc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = be
	goto C
ae:
	dm = m.Env.PyObject_GetAttr(m, aA, ba)
	a = m.M
	g = dm
	goto af
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		L = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj + 1
	L = l2
	goto l
Y:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto E
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bm, dv)
	a = m.M
	if dw != 0 {
		goto ai
	}
	d = 992
	goto a
E:
	bn = Fn2376(m, aC)
	a = m.M
	if bn != 0 {
		k = bn
		goto D
	}
	d = 992
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
Z:
	dA = m.Env.PyObject_GetAttr(m, k, bo)
	a = m.M
	h = dA
	goto aa
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	dB = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[28])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bt == 0 {
		goto aj
	}
	dD = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, aD, bs)
	a = m.M
	n = dD
ak:
	if n != 0 {
		goto al
	}
	at = h
	au = 992
	av = 0
	goto x
aj:
	dE = m.Env.PyObject_GetAttr(m, aD, bs)
	a = m.M
	n = dE
	goto ak
al:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G43
	if dF == dG {
		goto am
	}
	x = h
	by = -2147483647
	o = 0
	bz = b + 52
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	dI = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[29])))
	if p == 0 {
		bJ = n
		bK = x
		bL = o
		goto ao
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
ap:
	K = m.Env.PyObject_Vectorcall(m, x, bz, by, p)
	a = m.M
	if o == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if K != 0 {
		goto aq
	}
	aG = 0
	bJ = aG
	bK = aG
	bL = aG
ao:
	aP = bJ
	aQ = bK
	aR = 992
	aS = 0
	aT = bL
	goto A
am:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bu + 1
ar:
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + 1
as:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	x = aE
	by = 2
	o = aF
	bz = b + 48
	goto an
aq:
	bM = Fn2879(m, l0, K, b+76)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	if bM == 1 {
		goto at
	}
	if bM != 0 {
		d = 992
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	L = dJ
	goto l
at:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
X:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G21
	if bV == dN {
		goto au
	}
	dO = m.G20
	if bV != dO {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bW != 3 {
		N = bW
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		aH = bX
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY + 1
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = dP
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		b0 = aH
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bZ + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = dQ
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		q = ad
		r = ac
		s = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1 + 1
	q = ad
	r = ac
	s = ae
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	if aj == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if ak == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	if al == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ck {
		aJ = cj
		i = aI
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ck + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aJ = cl
	i = d4
ay:
	d5 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[28])))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if cn == 0 {
		goto az
	}
	d6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aJ, cm)
	a = m.M
	t = d6
aA:
	if t != 0 {
		goto aB
	}
	aK = 0
	ao = aK
	ap = 997
	aq = i
	ar = aK
	as = aK
	goto y
av:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aC
	}
	d = 996
	goto a
aD:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b6 + 1
aE:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7 + 1
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		q = ag
		r = af
		s = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b8 + 1
	q = ag
	r = af
	s = ah
	goto b
L:
	if N < 4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dR = m.G1
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, dR+122481, b)
	a = m.M
	d = 996
	goto a
au:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b2 == 3 {
		goto aD
	}
	N = b2
	goto L
aG:
	b3 = 996
	if N < 0 {
		d = b3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	b4 = m.G1
	if N == 1 {
		goto aH
	}
	b5 = 30144
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + b5
	dV = m.G25
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, b4+59132, b+16)
	a = m.M
	d = b3
	goto a
aH:
	b5 = 122975
	goto aI
aC:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(dZ)+112))
	y = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if y == 0 {
		b9 = 0
		aY = b9
		aZ = dY + 30144
		a0 = b9
		goto k
	}
	d0 = m.G1
	z = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if z == 0 {
		aY = 0
		aZ = d0 + 122975
		a0 = 1
		goto k
	}
	d1 = m.G1
	O = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if O == 0 {
		aY = z
		aZ = d1 + 30144
		a0 = 2
		goto k
	}
	ca = 0
	d2 = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn3072(m, d2)
	a = m.M
	if !(ca <= d3) {
		P = f
		Q = z
		R = 996
		S = y
		T = ca
		U = O
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		q = z
		r = y
		s = O
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		q = z
		r = y
		s = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = z
	r = y
	s = O
	goto b
az:
	d7 = m.Env.PyObject_GetAttr(m, aJ, cm)
	a = m.M
	t = d7
	goto aA
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d9 = m.G43
	if d8 == d9 {
		goto aJ
	}
	u = 0
	cs = -2147483647
	A = i
	ct = b + 52
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ea = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	eb = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[29])))
	if v == 0 {
		cD = t
		cE = u
		cF = A
		goto aL
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
aM:
	aN = m.Env.PyObject_Vectorcall(m, A, ct, cs, v)
	a = m.M
	if u == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if aN != 0 {
		goto U
	}
	aO = 0
	cD = aO
	cE = aO
	cF = aO
aL:
	aP = cD
	aQ = cE
	aR = 997
	aS = cF
	aT = 0
	goto A
aJ:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < co {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = co + 1
aN:
	cp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cp + 1
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	u = aM
	cs = 2
	A = aL
	ct = b + 48
	goto aK
V:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aN
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cG {
		cH = aV
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cG + 1
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = ec
aP:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cH
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cI {
		cJ = aW
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cI + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cJ = ed
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cJ
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ee = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[30])))
	if cM == 0 {
		goto aR
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[30]))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(cN+905908+cO<<2)+uint32(_consts[31])))
	m.Env.X_Py_NewReference(m, cP)
	a = m.M
	an = cP
aS:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = l
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	G = an
	goto c
aR:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[32])))
	cQ = m.Env.X_PyObject_GC_New(m, eg)
	a = m.M
	if cQ != 0 {
		an = cQ
		goto aS
	}
	aX = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		G = aX
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		G = aX
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	G = aX
	goto c
}
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cE, b, cF, Y, Z, aD, cG, cH, z, U, cI, cJ, cK, V, aE int32
	var c, cL, aF, cM, aG, cN, W, cO, cP, cQ, aH, aI, cR, h, aJ, aK int32
	var cS, aa, cT, G, aL, aM, cU, cV, cW, aN, k, cX, aO, cY, aP, cZ int32
	var c0, l, ab, aQ, aR, aS, c1, aT, c2, aU, c3, c4, A, aV, aW, ac int32
	var aX, aY, aZ, ad, c5, c6, t, c7, c8, ae, af, a0, a1, a2, a3, a4 int32
	var ag, H, a5, c9, da, I, a6, a7, J, a8, a9, ba, bb, bc, db, ah int32
	var dc, K, bd, be, dd, de, df, bf, n, dg, bg, dh, bh, di, dj, o int32
	var ai, bi, bj, dk, bk, dl, bl, dm, dn, B, bm, bn, aj, bo, bp, bq int32
	var do, br, dp, bs, dq, dr, L, bt, bu, bv, ds, ak, dt, N, bw, bx int32
	var du, dv, dw, by, p, dx, bz, dy, bA, dz, dA, q, al, bB, bC, dB int32
	var bD, dC, bE, dD, dE, C, bF, bG, am, bH, bI, bJ, an, dF, dG, u int32
	var dH, dI, ao, ap, bK, bL, bM, bN, bO, aq, O, bP, dJ, dK, P, bQ int32
	var bR, Q, bS, bT, bU, ar, bV, dL, as, dM, R, bW, bX, dN, dO, dP int32
	var bY, r, dQ, bZ, dR, b0, dS, dT, s, at, b1, b2, dU, b3, dV, b4 int32
	var dW, dX, D, b5, b6, b7, b8, b9, ca, cb, cc, cd, au, dY, dZ, v int32
	var d0, d1, av, aw, ce, cf, cg, ch, ax, S, ci, cj, d2, d3, E, ck int32
	var cl, ay, d4, cm, d5, cn, d6, d7, F, X, co, cp, cq, cr, cs, az int32
	var ct, cu, cv, cw, cx, aA, aB, w, i, j, cy, d, e, f, g, cz int32
	var cA, x, y, cB, cC, cD, T int32
	var d8 int64
	_, _ = cK, cQ
	aC = 0
	cE = m.G0
	b = cE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	cF = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d8
	if l3 == aC {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 69064
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 122975
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, W+122397, b)
	a = m.M
d:
	cD = m.G1
	Fn3107(m, cD+69036, 127, cD+1859)
	a = m.M
	T = 0
f:
	m.G0 = b + 64
	return T
k:
	aJ = 0
	if h != 0 {
		goto Q
	}
	w = 137
c:
	i = 0
	j = w
b:
	cy = 0
	d = i
	e = cy
	f = cy
	g = j
a:
	Fn3088(m, h)
	a = m.M
	Fn3088(m, f)
	a = m.M
	Fn3088(m, e)
	a = m.M
	Fn3088(m, d)
	a = m.M
	cz = m.G1
	Fn3107(m, cz+69036, g, cz+1859)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cA == 0 {
		T = aJ
		goto f
	}
	x = cA
	y = aJ
e:
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		T = y
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		T = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	T = y
	goto f
R:
	cR = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	h = cR
	goto k
S:
	if z == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
g:
	cL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[34])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aG == 0 {
		goto R
	}
	cN = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	h = cN
	goto k
i:
	if l2 != 1 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	c = V
	goto g
j:
	cG = m.G1
	cH = Fn3208(m, l3, l1+l2<<2, b+56, b+52, l2, Y, cG+69064)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cH < 0 {
		goto S
	}
	if l2 != 0 {
		c = z
		goto g
	}
	if z != 0 {
		c = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 69064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 122975
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, U+122397, b+32)
	a = m.M
	goto d
O:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto j
Q:
	aK = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[36])))
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cS, aa, cT)
	a = m.M
	if G == 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		k = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
	k = G
l:
	cX = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[37])))
	cY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aP == 0 {
		goto W
	}
	cZ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, k, aO)
	a = m.M
	l = cZ
X:
	ab = 138
	if l != 0 {
		goto Y
	}
	aQ = 0
	d = aQ
	e = aQ
	f = k
	g = ab
	goto a
m:
	w = 138
	goto c
V:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto Z
	}
	cU = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, aM, cV)
	a = m.M
	if cW == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aN = Fn3110(m, aa)
	a = m.M
	if aN == 0 {
		goto m
	}
	k = aN
	goto l
W:
	c0 = m.Env.PyObject_GetAttr(m, k, aO)
	a = m.M
	l = c0
	goto X
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	c1 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[38])))
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aU == 0 {
		goto aa
	}
	c3 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	A = c3
ab:
	if A == 0 {
		b5 = l
		b6 = ab
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ac = 0
	aX = Fn3214(m, h, A)
	a = m.M
	if ac <= aX {
		goto ac
	}
	d = 0
	e = ac
	f = A
	g = ab
	goto a
aa:
	c4 = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	A = c4
	goto ab
h:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = aB
	goto c
q:
	i = 0
	j = 140
	goto b
r:
	i = 0
	j = 142
	goto b
s:
	i = 0
	j = 144
	goto b
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	ca = 0
	cb = Fn3214(m, h, D)
	a = m.M
	if ca <= cb {
		goto ae
	}
	d = ca
	e = 0
	f = D
	g = at
	goto a
o:
	b7 = 0
	d = b7
	e = b5
	f = b7
	g = b6
	goto a
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if aX == 0 {
		goto af
	}
	ad = 139
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[39])))
	t = Fn3099(m, c6)
	a = m.M
	if t == 0 {
		w = ad
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c8 = m.G43
	if c7 == c8 {
		goto ag
	}
	a4 = b + 60
	ag = 0
	H = t
	a5 = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = da
	I = Fn3100(m, H, a4, a5)
	a = m.M
	Fn3088(m, ag)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	if I == 0 {
		w = ad
		goto c
	}
	J = 0
	Fn3141(m, I, J, J, J)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		i = J
		j = ad
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	ba = 139
	bb = 0
	if a9 != 0 {
		d = J
		e = bb
		f = bb
		g = ba
		goto a
	}
	aA = I
	aB = ba
	goto h
af:
	bc = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35])))
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[36])))
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, db, ah, dc)
	a = m.M
	if K == 0 {
		goto ai
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		n = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
	n = K
w:
	dg = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[37])))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bh == 0 {
		goto aj
	}
	di = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, n, bg)
	a = m.M
	o = di
ak:
	ai = 140
	if o != 0 {
		goto al
	}
	d = 0
	e = ac
	f = n
	g = ai
	goto a
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a0 + 1
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1 + 1
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	a4 = b + 56
	ag = af
	H = ae
	a5 = 2
	goto ah
ai:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto ao
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, be, de)
	a = m.M
	if df == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	bf = Fn3110(m, ah)
	a = m.M
	if bf == 0 {
		goto q
	}
	n = bf
	goto w
aj:
	dj = m.Env.PyObject_GetAttr(m, n, bg)
	a = m.M
	o = dj
	goto ak
al:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	dk = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[41])))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bl == 0 {
		goto ap
	}
	dm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, bk)
	a = m.M
	B = dm
aq:
	if B == 0 {
		i = o
		j = ai
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto z
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	aj = 0
	bo = Fn3214(m, h, B)
	a = m.M
	if aj <= bo {
		goto ar
	}
	d = 0
	e = aj
	f = B
	g = ai
	goto a
ap:
	dn = m.Env.PyObject_GetAttr(m, o, bk)
	a = m.M
	B = dn
	goto aq
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if bo == 0 {
		goto as
	}
	do = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[42])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bs == 0 {
		goto at
	}
	dq = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	L = dq
au:
	if L != 0 {
		goto av
	}
	i = 0
	j = 141
	goto b
as:
	bv = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[35])))
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[36])))
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ak, dt)
	a = m.M
	if N == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		p = N
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bw + 1
	p = N
B:
	dx = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[37])))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bA == 0 {
		goto ax
	}
	dz = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, p, bz)
	a = m.M
	q = dz
ay:
	al = 142
	if q != 0 {
		goto az
	}
	d = 0
	e = aj
	f = p
	g = al
	goto a
at:
	dr = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	L = dr
	goto au
av:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bt <= 1073741823) {
		x = c
		y = L
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		x = c
		y = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = c
	y = L
	goto e
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aA
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bx, dv)
	a = m.M
	if dw == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	by = Fn3110(m, ak)
	a = m.M
	if by == 0 {
		goto r
	}
	p = by
	goto B
ax:
	dA = m.Env.PyObject_GetAttr(m, p, bz)
	a = m.M
	q = dA
	goto ay
az:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto C
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	dB = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[43])))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bE == 0 {
		goto aB
	}
	dD = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, q, bD)
	a = m.M
	C = dD
aC:
	if C == 0 {
		i = q
		j = al
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	am = 0
	bH = Fn3214(m, h, C)
	a = m.M
	if am <= bH {
		goto aD
	}
	d = am
	e = 0
	f = C
	g = al
	goto a
aB:
	dE = m.Env.PyObject_GetAttr(m, q, bD)
	a = m.M
	C = dE
	goto aC
aD:
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if bH == 0 {
		goto aE
	}
	an = 143
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[44])))
	u = Fn3099(m, dG)
	a = m.M
	if u == 0 {
		w = an
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dI = m.G43
	if dH == dI {
		goto aF
	}
	bO = b + 60
	aq = 0
	O = u
	bP = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dK
	P = Fn3100(m, O, bO, bP)
	a = m.M
	Fn3088(m, aq)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto F
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if P == 0 {
		w = an
		goto c
	}
	Q = 0
	Fn3141(m, P, Q, Q, Q)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		i = Q
		j = an
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	bU = 143
	ar = 0
	if bT == ar {
		aA = P
		aB = bU
		goto h
	}
	d = Q
	e = ar
	f = ar
	g = bU
	goto a
aE:
	bV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[35])))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[36])))
	dM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dL, as, dM)
	a = m.M
	if R == 0 {
		goto aH
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		r = R
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bW + 1
	r = R
G:
	dQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[37])))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if b0 == 0 {
		goto aI
	}
	dS = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, r, bZ)
	a = m.M
	s = dS
aJ:
	at = 144
	if s != 0 {
		goto aK
	}
	d = am
	e = 0
	f = r
	g = at
	goto a
aF:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
aL:
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bL {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL + 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto H
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bO = b + 56
	aq = ap
	O = ao
	bP = 2
	goto aG
aH:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aN
	}
	dN = m.G11
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bX, dO)
	a = m.M
	if dP == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bY = Fn3110(m, as)
	a = m.M
	if bY == 0 {
		goto s
	}
	r = bY
	goto G
aI:
	dT = m.Env.PyObject_GetAttr(m, r, bZ)
	a = m.M
	s = dT
	goto aJ
aK:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dU = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[46])))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if b4 == 0 {
		goto aO
	}
	dW = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	D = dW
aP:
	if D != 0 {
		goto ad
	}
	b5 = s
	b6 = at
	goto o
aO:
	dX = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	D = dX
	goto aP
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto J
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if cb == 0 {
		goto aQ
	}
	au = 145
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[47])))
	v = Fn3099(m, dZ)
	a = m.M
	if v == 0 {
		w = au
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aR
	}
	ax = 0
	S = v
	ci = b + 60
	cj = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d3
	E = Fn3100(m, S, ci, cj)
	a = m.M
	Fn3088(m, ax)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto K
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	ay = 0
	if E == ay {
		i = ay
		j = au
		goto b
	}
	d4 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[49])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if cn == 0 {
		goto aT
	}
	d6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	F = d6
aU:
	if F != 0 {
		goto aV
	}
	d = ay
	e = 0
	f = E
	g = 147
	goto a
aQ:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto L
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < cw {
		x = c
		y = cv
		goto e
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw + 1
	x = c
	y = cx
	goto e
aR:
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cf {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cf + 1
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto M
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	ax = aw
	S = av
	ci = b + 56
	cj = 2
	goto aS
aT:
	d7 = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	F = d7
	goto aU
aV:
	X = 0
	Fn3141(m, E, X, X, F)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		i = X
		j = au
		goto b
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	cs = 145
	az = 0
	if cr == az {
		aA = F
		aB = cs
		goto h
	}
	d = X
	e = az
	f = az
	g = cs
	goto a
}
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c1, b, c, c2, c3, aR, c4, c5, c6, c7, an, v, c8, aS, ao int32
	var aT, ap, aU, c9, f, g, h, aV, da, aq, db, J, aW, aX, dc, dd int32
	var de, ar, e, df, aY, as, dg, aZ, dh, di, w, dj, dk, W, at, a0 int32
	var a1, a2, a3, K, a4, A, a5, B, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, dl, X, bg, bh, au, av, aw, bi, bj, ax, ay, C, D, bk int32
	var Y, bl, bm, bn, bo, bp, bq, br, Z, bs, bt, bu, bv, az, aA, aB int32
	var L, n, o, bw, aa, bx, by, bz, bA, dm, ab, x, p, dn, bB, do int32
	var dp, dq, dr, ds, aC, bC, bD, aD, dt, bE, aE, bF, du, dv, aF, bG int32
	var aG, bH, bI, dw, aH, dx, N, bJ, bK, dy, dz, dA, bL, d, dB, bM int32
	var aI, dC, bN, dD, dE, y, bO, dF, ac, dG, dH, dI, bP, i, bQ, bR int32
	var z, aJ, dJ, bS, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var O, q, bT, dW, dX, bU, dY, dZ, bV, bW, bX, bY, bZ, P, b0, b1 int32
	var b2, b3, d0, d1, aK, aL, b4, b5, b6, b7, b8, Q, E, b9, R, ca int32
	var cb, cc, cd, ce, cf, S, d2, cg, ch, ad, ci, r, s, t, F, ae int32
	var cj, ck, cl, cm, cn, co, cp, j, aM, d3, cq, cr, aN, cs, T, ct int32
	var aO, cu, U, cv, V, aP, cw, cx, cy, cz, af, cA, cB, cC, cD, cE int32
	var cF, G, ag, ah, d4, d5, ai, cG, cH, cI, cJ, cK, cL, aQ, k, u int32
	var cM, aj, cN, cO, cP, cQ, cR, cS, H, I, ak, cT, cU, al, cV, cW int32
	var am, cX, cY, d6, cZ, d7, c0 int32
	_ = d5
	l = 0
	c1 = m.G0
	b = c1 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		c0 = l
	}
ac:
	m.G0 = b + 64
	return c0
I:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c0 = d7
	goto ac
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	goto I
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU
	if cU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if d6 == 0 {
		goto a
	}
	cZ = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, cZ+19043, I, cZ+976)
	a = m.M
	goto a
c:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == bw {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dm = m.G67
	ab = 970
	if bA == bz {
		k = l1
		u = ab
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dm)))
	if x == p {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if bB&67108864 == 0 {
		goto ad
	}
	do = Fn3633(m, x, p)
	a = m.M
	aF = do
J:
	if aF == 0 {
		k = l1
		u = ab
		goto e
	}
m:
	bG = m.G1
	Fn3437(m, bG+18921, 970, bG+976)
	a = m.M
	Fn3634(m, l1, b+56, b+52, b+48)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	bI = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[50])))
	aH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[51])))
	dx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aH, dx)
	a = m.M
	if N == 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		d = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	d = N
K:
	dB = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[52])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bN == 0 {
		goto ag
	}
	dD = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, aI, bM)
	a = m.M
	y = dD
ah:
	bO = 0
	if y != 0 {
		goto ai
	}
	r = d
	s = 0
	t = bO
f:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if r == ae {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	cp = *(*int32)(unsafe.Add(a, uint32(F)+92))
	j = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = aM
	if j == aM {
		goto aj
	}
	d3 = m.G5
	if j != d3 {
		goto ak
	}
aj:
	if j == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	cu = 0
	U = cu
	cv = aM
	V = cu
al:
	Fn3634(m, F, b+28, b+24, b+20)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cw {
		goto L
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(F)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cv
	if af == cy {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cA {
		goto r
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cB
	if cB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto s
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah == 0 {
		goto M
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if d4 == G {
		goto M
	}
	d5 = m.Env.PyException_SetTraceback(m, ah, G)
	a = m.M
M:
	ai = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ah
	if ai == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	if ag == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	k = F
	u = 972
e:
	cM = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = L
	if aj == 0 {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto x
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	if n == 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if o == 0 {
		H = k
		I = u
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		H = k
		I = u
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		H = k
		I = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	H = k
	I = u
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	L = az
	n = aA
	o = aB
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		L = f
		n = g
		o = h
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		L = f
		n = g
		o = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = f
	n = g
	o = h
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	L = f
	n = g
	o = h
	goto c
an:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
A:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ay
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if Y == bl {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if C == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if D == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto a
ab:
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi
	if l2 == bi {
		az = au
		aA = av
		aB = aw
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		ax = l2
		ay = au
		C = av
		D = aw
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj + 1
	ax = l2
	ay = au
	C = av
	D = aw
	goto A
aa:
	c3 = m.G5
	if l2 == c3 {
		goto ao
	}
	aR = 967
	if l2 == 0 {
		H = l1
		I = aR
		goto b
	}
	c4 = m.G1
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+77816)
	a = m.M
	H = l1
	I = aR
	goto b
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = c7
ap:
	v = *(*int32)(unsafe.Add(a, uint32(an)))
	if v == 0 {
		goto aq
	}
	c8 = m.G5
	if v != c8 {
		goto ar
	}
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if aS != 0 {
		an = aS
		goto ap
	}
	ao = 0
	f = ao
	g = ao
	h = ao
as:
	aV = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[50])))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[53])))
	db = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, da, aq, db)
	a = m.M
	if J == 0 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aW + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	e = J
av:
	df = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[52])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if aZ == 0 {
		goto aw
	}
	dh = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, as, aY)
	a = m.M
	w = dh
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	if w == 0 {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = m.G43
	if dj == dk {
		goto ay
	}
	K = e
	a4 = b + 36
	A = 0
	a5 = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = Fn3427(m, K, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if A == 0 {
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto N
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto O
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	if B == bc {
		goto an
	}
	bd = Fn3655(m, l0, B, b+60)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto P
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if bd == 1 {
		goto aA
	}
	if bd != 0 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = dl
	ay = f
	C = g
	D = h
	goto A
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aT + 1
aB:
	ap = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
aC:
	c9 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	f = v
	g = ap
	h = c9
	goto as
at:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto Q
	}
	dc = m.G11
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, aX, dd)
	a = m.M
	if de != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	az = f
	aA = g
	aB = h
	goto z
Q:
	ar = Fn3440(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	if ar == 0 {
		az = f
		aA = g
		aB = h
		goto z
	}
	e = ar
	goto av
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aw:
	di = m.Env.PyObject_GetAttr(m, as, aY)
	a = m.M
	w = di
	goto ax
ay:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a1 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto R
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	K = W
	a4 = b + 32
	A = at
	a5 = 2
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto I
ad:
	dp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+84))
	if -1 < dq {
		goto g
	}
	if -1 < bB {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dr&1073741824 == 0 {
		goto g
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if ds&64 == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aC == 0 {
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if bC < 1 {
		k = l1
		u = ab
		goto e
	}
	bD = bC
	aD = aC + 16
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dt == p {
		goto m
	}
	bE = bD + -1
	if bE == 0 {
		k = l1
		u = ab
		goto e
	}
	bD = bE
	aD = aD + 4
	goto aH
g:
	dv = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aF = dv
	goto J
aG:
	aE = x
aI:
	if aE == 0 {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bF != p {
		aE = bF
		goto aI
	}
	goto m
aJ:
	du = m.G14
	aF = base.B2i32(p == du)
	goto J
h:
	ci = 0
	r = ci
	s = ad
	t = ci
	goto f
F:
	ad = 0
	goto h
af:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aK
	}
	dy = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bK, dz)
	a = m.M
	if dA == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bL = Fn3440(m, aH)
	a = m.M
	if bL == 0 {
		goto F
	}
	d = bL
	goto K
ag:
	dE = m.Env.PyObject_GetAttr(m, aI, bM)
	a = m.M
	y = dE
	goto ah
ai:
	dF = m.G1
	ac = m.Env.PyObject_Repr(m, y)
	a = m.M
	if ac == 0 {
		goto S
	}
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[54])))
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dI = m.G17
	if dH == dI {
		i = ac
		goto aL
	}
	bP = Fn3713(m, ac, dG)
	a = m.M
	if bP == 0 {
		goto S
	}
	i = bP
aL:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dJ = m.G17
	if aJ != dJ {
		goto aM
	}
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		q = z
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bS + 1
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = dK
G:
	if O == 0 {
		r = d
		s = i
		t = bO
		goto f
	}
	q = O
aN:
	bT = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	bU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	dY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = 25
	bX = 31
	bY = 2
	bZ = 7
	P = Fn3679(m, b+32, 4, dY+dZ+22, bV<<(uint(bW)%32)>>(uint(bX)%32)+int32(uint32(bV)>>(uint(bY)%32))&bZ|(bU<<(uint(bW)%32)>>(uint(bX)%32)+int32(uint32(bU)>>(uint(bY)%32))&bZ))
	a = m.M
	if P != 0 {
		goto aO
	}
	r = d
	s = i
	t = q
	goto f
S:
	r = d
	s = 0
	t = y
	goto f
aM:
	dL = m.G36
	if aJ == dL {
		dM = m.G36
		dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
		dO = m.T0[dN].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		O = dO
		goto G
	}
	dP = m.G35
	if aJ == dP {
		dQ = m.G35
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
		dS = m.T0[dR].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		O = dS
		goto G
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[54])))
	dV = m.Env.PyObject_Format(m, z, dU)
	a = m.M
	O = dV
	goto G
aO:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aP
	}
	b8 = b + 16
	Q = d
	E = 0
	b9 = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	R = Fn3427(m, Q, b8, b9)
	a = m.M
	if E == 0 {
		goto H
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	if R == 0 {
		goto F
	}
	S = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn3472(m, R, S, S, d2)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		ad = S
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		ad = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ad = S
	goto h
aP:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b4 + 1
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b5 + 1
aS:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	b8 = b + 12
	Q = aK
	E = aL
	b9 = 2
	goto aQ
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs + 1
aT:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if T != 0 {
		goto aU
	}
	aO = 0
Z:
	U = aO
	cv = j
	V = aN
	goto al
aU:
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		aO = T
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ct + 1
	aO = T
	goto Z
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c9, b, aQ, da, al, am, aR, db, dc, aS, dd, aT, de, aU, an, df int32
	var N, dg, dh, di, O, aV, aW, ao, aX, dj, aY, dk, aZ, P, a0, a1 int32
	var i, dl, ap, r, dm, a2, aq, Q, dn, do, dp, R, a3, a4, a5, a6 int32
	var ar, a7, dq, S, e, f, a8, dr, as, ds, D, a9, ba, dt, du, dv int32
	var bb, at, bc, l, dw, dx, x, E, bd, be, au, av, bf, bg, n, s int32
	var T, U, bh, g, bi, bj, bk, bl, aw, bm, dy, o, bn, dz, dA, y int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, V, bx, by, bz, bA, bB, bC int32
	var p, W, bD, bE, bF, bG, bH, X, bI, bJ, Y, bK, bL, q, ax, bM int32
	var z, bN, A, bO, j, c, bP, dB, ay, dC, F, bQ, bR, dD, dE, dF int32
	var bS, d, dG, dH, dI, dJ, bT, dK, bU, az, bV, aA, aB, bW, bX, aC int32
	var bY, dL, G, bZ, aD, aE, b0, dM, b1, aF, B, dN, dO, dP, Z, aG int32
	var b2, aH, b3, dQ, b4, aI, b5, dR, b6, H, aJ, dS, aa, b7, b8, dT int32
	var dU, ab, b9, ca, cb, cc, cd, ce, I, ac, dV, aK, dW, J, cf, cg int32
	var dX, dY, dZ, ch, k, d0, d1, aL, aM, ci, cj, ck, cl, t, C, cm int32
	var cn, d2, u, co, K, cp, cq, cr, cs, ct, cu, cv, cw, cx, aN, cy int32
	var cz, aO, cA, cB, aP, cC, cD, cE, ad, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, v, w, ae, cN, af, cO, cP, cQ, cR, cS, cT, ag, cU, cV, ah int32
	var cW, cX, cY, cZ, ai, c0, c1, c2, c3, c4, h, aj, c5, c6, ak, c7 int32
	var c8, L int32
	var d3 int64
	_, _, _ = di, dp, dU
	c9 = m.G0
	b = c9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aQ = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	d3 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d3
	if l3 == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto h
	}
	if al == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 122975
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, Q+122397, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	a5 = m.G1
	Fn3995(m, a5+93925, 164, a5+2258)
	a = m.M
	L = 0
f:
	m.G0 = b + 96
	return L
N:
	a8 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[59])))
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[60])))
	ds = *(*int32)(unsafe.Add(a, uint32(as)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dr, as, ds)
	a = m.M
	if D == 0 {
		goto ak
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a9 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	l = D
am:
	dw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dx = m.G43
	if dw == dx {
		goto an
	}
	n = 0
	s = l
	T = a1
	U = -2147483648
j:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	g = Fn3987(m, s, T, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if n == bh {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	if g == aw {
		p = aw
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	dy = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o != 0 {
		goto ap
	}
	p = g
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if W == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	if p == bF {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(i)+88))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	if q != 0 {
		goto aq
	}
	bM = 0
	j = bM
	c = bM
p:
	bP = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[59])))
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[62])))
	dC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ay, dC)
	a = m.M
	if F == 0 {
		goto ar
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		d = F
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ + 1
	d = F
P:
	if c == d {
		aa = 1
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	if -1 < dH {
		goto r
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dI&64 == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dJ)+84))
	if -1 < bT {
		goto Q
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dK&64 == 0 {
		goto Q
	}
	bU = 1
	if c == d {
		G = bU
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if az == 0 {
		goto as
	}
	bV = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= bV {
		goto at
	}
	bZ = 0
au:
	aa = bZ
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if q == 0 {
		goto S
	}
	dT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dT == j {
		goto S
	}
	dU = m.Env.PyException_SetTraceback(m, q, j)
	a = m.M
S:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = q
	if ab == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	if aa != 0 {
		goto av
	}
	v = 0
	w = I
	ae = 166
v:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = S
	if af == 0 {
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto w
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto x
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c2 {
		goto D
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	c4 = m.G1
	Fn3995(m, c4+93925, ae, c4+2258)
	a = m.M
	h = 0
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto E
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c5 {
		goto E
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c6
	if c6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		L = h
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		L = h
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		L = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	L = h
	goto f
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a6 + 1
ax:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7 + 1
ay:
	dq = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	S = r
	e = ar
	f = dq
	goto N
F:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = b + 60
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ap = dl
az:
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	if r == 0 {
		goto aA
	}
	dm = m.G5
	if r != dm {
		goto aw
	}
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a2 != 0 {
		ap = a2
		goto az
	}
	aq = 0
	S = aq
	e = aq
	f = aq
	goto N
L:
	if l2 != 1 {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	dj = m.G30
	aY = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aY {
		goto aC
	}
	dk = m.G30
	*(*int32)(unsafe.Add(a, uint32(dk))) = aY + 1
aC:
	aZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	P = aZ
	goto F
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
M:
	db = m.G1
	dc = Fn4207(m, l3, l1+l2<<2, b+56, b+72, l2, al, db+94073)
	a = m.M
	if dc < 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS != 0 {
		an = aS
		goto aD
	}
	dd = m.G30
	aT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aT {
		goto aE
	}
	de = m.G30
	*(*int32)(unsafe.Add(a, uint32(de))) = aT + 1
aE:
	aU = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	an = aU
aD:
	if l2 != 0 {
		P = an
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if df != 0 {
		P = an
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122975
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, N+122397, b+32)
	a = m.M
	goto h
ai:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	goto M
T:
	cM = 0
	v = cM
	w = cM
	ae = 167
	goto v
U:
	v = 0
	w = I
	ae = 168
	goto v
V:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = cL
	goto a
ak:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto W
	}
	dt = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, ba, du)
	a = m.M
	if dv != 0 {
		goto aG
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	p = bb
	goto g
W:
	at = Fn3998(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	bc = 0
	if at == bc {
		p = bc
		goto g
	}
	l = at
	goto am
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
an:
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bd + 1
aH:
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = be + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	au = 1
	av = b + 56
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		n = E
		s = x
		T = av
		U = au
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		n = E
		s = x
		T = av
		U = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = E
	s = x
	T = av
	U = au
	goto j
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bn + 1
aJ:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[63])))
	y = m.Env.PyObject_VectorcallMethod(m, dA, b+56, int32(-2147483647), o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto X
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto Y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto Z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	if y == bv {
		p = bs
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = S
	if V == 0 {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if f == 0 {
		h = y
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		h = y
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC == 0 {
		cL = y
		goto V
	}
	h = y
	goto a
aq:
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aK:
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	if A == 0 {
		j = 0
		c = z
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		j = A
		c = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
	j = A
	c = z
	goto p
ar:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aL
	}
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bR, dE)
	a = m.M
	if dF == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bS = Fn3998(m, ay)
	a = m.M
	if bS == 0 {
		goto T
	}
	d = bS
	goto P
r:
	dS = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	aa = dS
	goto q
Q:
	if bT&67108864 == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aD {
		goto aM
	}
	aJ = 0
aa:
	aa = aJ
	goto q
b:
	bZ = G
	goto au
as:
	aC = c
aN:
	if aC == 0 {
		goto aO
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bY != d {
		aC = bY
		goto aN
	}
	G = bU
	goto b
at:
	aA = az + 16
	aB = bV + -1
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	bX = base.B2i32(bW == d)
	if bW == d {
		G = bX
		goto b
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto aP
	}
	G = bX
	goto b
aO:
	dL = m.G14
	G = base.B2i32(d == dL)
	goto b
aM:
	aE = d + 16
	b0 = aD
aQ:
	dM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if c == dM {
		goto aR
	}
	b1 = b0 + -1
	if b1 != 0 {
		aE = aE + 4
		b0 = b1
		goto aQ
	}
	aF = 0
aS:
	B = *(*int32)(unsafe.Add(a, uint32(d+16+aF<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+84))
	if -1 < dO {
		goto c
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if dP&64 == 0 {
		goto c
	}
	Z = 1
	if c == B {
		H = Z
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aG == 0 {
		goto aT
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if b2 < 1 {
		goto c
	}
	aH = aG + 16
	b3 = b2
aU:
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dQ == B {
		H = Z
		goto d
	}
	b4 = b3 + -1
	if b4 == 0 {
		goto c
	}
	aH = aH + 4
	b3 = b4
	goto aU
aR:
	aJ = 1
	goto aa
d:
	aJ = H
	goto aa
aV:
	H = 0
	goto d
c:
	b6 = aF + 1
	if b6 != aD {
		aF = b6
		goto aS
	}
	goto aV
aT:
	aI = c
aW:
	if aI == 0 {
		goto aX
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if b5 != B {
		aI = b5
		goto aW
	}
	H = Z
	goto d
aX:
	dR = m.G14
	if B == dR {
		H = Z
		goto d
	}
	goto c
av:
	ac = m.G1
	Fn3995(m, ac+93925, 166, ac+2258)
	a = m.M
	Fn4208(m, i, b+84, b+88, b+92)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[59])))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[64])))
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aK, dW)
	a = m.M
	if J == 0 {
		goto aY
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		k = J
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cf + 1
	k = J
ab:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d1 = m.G43
	if d0 == d1 {
		goto aZ
	}
	t = 0
	C = k
	cm = -2147483648
	cn = a1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	d2 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[61])))
	if u != 0 {
		goto a1
	}
	cw = t
	cx = C
a2:
	v = cw
	w = cx
	ae = 168
	goto v
aY:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a3
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, cg, dY)
	a = m.M
	if dZ == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ch = Fn3998(m, aK)
	a = m.M
	if ch == 0 {
		goto U
	}
	k = ch
	goto ab
aZ:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci + 1
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	t = aM
	C = aL
	cm = 1
	cn = b + 56
	goto a0
a6:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
af:
	cE = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = S
	if ad == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	if e == 0 {
		goto J
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto J
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if f == 0 {
		h = K
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		h = K
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		h = K
		goto a
	}
	cL = K
	goto V
a1:
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = co + 1
a7:
	K = m.Env.PyObject_Vectorcall(m, C, cn, cm, u)
	a = m.M
	if t == 0 {
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto ah
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	if K != 0 {
		goto a6
	}
	cv = 0
	cw = cv
	cx = cv
	goto a2
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, cd, b, ai, aj, l, ak, U, V, al, W, am, an, ao, ce, ap int32
	var cf, aq, cg, ar, ch, as, B, at, X, Y, au, ci, av, aw, Z, s int32
	var t, cj, ck, cl, cm, ax, aa, ay, ab, az, cn, aA, co, aB, C, d int32
	var aC, aD, aE, cp, cq, D, aF, aG, E, cr, cs, ct, aH, aI, cu, aJ int32
	var cv, aK, cw, cx, f, cy, cz, cA, cB, aL, aM, aN, aO, aP, aQ, aR int32
	var cC, cD, F, aS, aT, aU, aV, aW, cE, ac, cF, x, aX, aY, cG, cH int32
	var cI, aZ, i, cJ, a0, cK, a1, cL, cM, j, G, a2, cN, cO, ad, ae int32
	var a3, a4, a5, a6, u, a7, y, a8, a9, c, ba, bb, bc, bd, cP, be int32
	var cQ, bf, cR, cS, e, cT, cU, bg, H, bh, cV, cW, cX, cY, I, bi int32
	var bj, bk, bl, cZ, bm, c0, bn, c1, c2, g, c3, c4, c5, c6, bo, bp int32
	var bq, br, bs, bt, c7, bu, c8, bv, c9, da, o, db, bw, bx, dc, by int32
	var dd, bz, de, df, h, dg, dh, di, dj, bA, bB, bC, bD, dk, bE, dl int32
	var bF, dm, dn, p, do, bG, bH, bI, bJ, dp, dq, J, bK, bL, bM, bN int32
	var bO, bP, v, bQ, k, n, q, bR, bS, bT, af, dr, ag, ah, K, bU int32
	var w, bV, r, L, bW, bX, N, bY, bZ, O, b0, b1, b2, b3, z, P int32
	var ds, dt, du, Q, b4, b5, R, b6, b7, S, b8, b9, ca, cb, cc, A int32
	var dv, dw int64
	_, _ = ct, du
	T = 0
	cd = m.G0
	b = cd - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = 2
	if ai < l2 {
		goto T
	}
	aj = ai
U:
	l = m.Env.PyTuple_FromArray(m, l1+8, aj+-2)
	a = m.M
	if l == 0 {
		A = T
		goto e
	}
	ak = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dw
	if l3 == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto u
	}
	if U == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
W:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
V:
	an = 2
	if l2 < an {
		goto Z
	}
	ao = an
aa:
	ce = m.G1
	ap = 0
	cf = Fn9245(m, l3, l1+l2<<2, b+80, 0, b+64, ao, U, ce+81748, ap)
	a = m.M
	if cf < ap {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		B = aq
		goto ab
	}
	cg = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ar {
		goto ac
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = ar + 1
ac:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	B = as
ab:
	if 1 < l2 {
		C = B
		goto f
	}
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto ad
	}
	X = b + 64 + l2<<2
	Y = l2
	au = at
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	if ci == 0 {
		z = Y
		goto g
	}
	av = Y + 1
	aw = au + -1
	if aw != 0 {
		X = X + 4
		Y = av
		au = aw
		goto ae
	}
	Z = av
ad:
	if uint32(l2+1) < 3 {
		C = B
		goto f
	}
	s = b + 64 + Z<<2
	t = Z
af:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if cj == 0 {
		z = t
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ck != 0 {
		goto ag
	}
	z = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 81748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 30144
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, P+122397, b+32)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto h
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cc = m.G1
	Fn8947(m, cc+81714, 875, cc+918)
	a = m.M
	A = T
e:
	m.G0 = b + 112
	return A
T:
	aj = l2
	goto U
ah:
	z = t + 2
	goto g
ai:
	z = t + 3
	goto g
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= b2 {
		A = r
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		A = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = r
	goto e
r:
	r = 0
	goto d
b:
	bV = m.G1
	Fn8947(m, bV+81714, w, bV+918)
	a = m.M
	goto r
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	cu = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[67])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aK == 0 {
		goto ak
	}
	cw = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	f = cw
al:
	if f != 0 {
		goto am
	}
	w = 878
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 81748
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 30144
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+122397, b)
	a = m.M
	goto h
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cq, b+80, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if D != 0 {
		goto aj
	}
	w = 877
	goto b
t:
	if l2 < 2 {
		goto an
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	cn = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aA {
		goto ar
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aA + 1
ar:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	C = aB
	goto f
Z:
	ao = l2
	goto aa
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cl == 0 {
		goto ah
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cm == 0 {
		goto ai
	}
	ax = t + 4
	if ax != 2 {
		s = s + 16
		t = ax
		goto af
	}
	C = B
	goto f
ak:
	cx = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	f = cx
	goto al
am:
	cy = m.G31
	if f == cy {
		goto y
	}
	cz = m.G30
	if f == cz {
		goto y
	}
	cA = m.G5
	if f != cA {
		goto as
	}
y:
	cB = m.G31
	aN = base.B2i32(f == cB)
at:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aN == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	F = m.Env.PyObject_VectorcallMethod(m, cD, b+80, int32(-2147483645), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if F != 0 {
		goto av
	}
	w = 879
	goto b
B:
	if 1073741823 < ag {
		r = K
		goto d
	}
	bU = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bU
	if bU != 0 {
		r = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	r = K
	goto d
C:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = dr
	ah = af
	K = 0
	goto B
a:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bT = m.G1
	Fn8947(m, bT+81714, q, bT+918)
	a = m.M
	if n == 0 {
		goto r
	}
	af = n
	goto C
as:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aL <= aM {
		aN = aM
		goto at
	}
	k = f
	n = aL
	q = 878
	goto a
i:
	aW = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[71])))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cE, ac, cF)
	a = m.M
	if x == 0 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		i = x
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aX + 1
	i = x
E:
	cJ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[73])))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a1 == 0 {
		goto ax
	}
	cL = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, i, a0)
	a = m.M
	j = cL
ay:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto az
	}
	if 1073741823 < G {
		goto F
	}
	a2 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	cN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cO = m.G43
	if cN == cO {
		goto aA
	}
	u = 0
	a7 = b + 80 | 4
	y = j
	a8 = -2147483644
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	a9 = 0
	c = Fn8957(m, y, a7, a8, a9)
	a = m.M
	if u == a9 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if c != 0 {
		goto aC
	}
	w = 880
	goto b
av:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto i
aw:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto H
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aY, cH)
	a = m.M
	if cI != 0 {
		goto aD
	}
	w = 880
	goto b
H:
	aZ = Fn8967(m, ac)
	a = m.M
	if aZ != 0 {
		i = aZ
		goto E
	}
	w = 880
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ax:
	cM = m.Env.PyObject_GetAttr(m, i, a0)
	a = m.M
	j = cM
	goto ay
c:
	bQ = m.G1
	Fn8947(m, bQ+81714, v, bQ+918)
	a = m.M
	af = c
	goto C
I:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if br == 0 {
		goto j
	}
	c7 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[74])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bv == 0 {
		goto aE
	}
	c9 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	o = c9
aF:
	if o != 0 {
		goto aG
	}
	v = 883
	goto c
az:
	if 1073741823 < G {
		goto K
	}
	bp = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bq = m.G1
	Fn8947(m, bq+81714, 880, bq+918)
	a = m.M
	goto r
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4 + 1
aI:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto L
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	u = ae
	a7 = b + 80
	y = ad
	a8 = 5
	goto aB
aC:
	cP = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[75])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bf == 0 {
		goto aJ
	}
	cR = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	e = cR
aK:
	if e != 0 {
		goto aL
	}
	v = 881
	goto c
aJ:
	cS = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	e = cS
	goto aK
aL:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G20
	if cT != cU {
		goto aM
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bg <= H {
		goto M
	}
	if H <= bg>>1 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H + 1
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cV+H<<2))) = c
k:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	cZ = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[74])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bn == 0 {
		goto aO
	}
	c1 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	g = c1
aP:
	if g != 0 {
		goto aQ
	}
	v = 882
	goto c
aM:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	I = m.Env.PyObject_VectorcallMethod(m, cY, b+80, int32(-2147483646), int32(0))
	a = m.M
	if I != 0 {
		goto aR
	}
	k = e
	n = c
	q = 881
	goto a
M:
	cW = m.Env.PyList_Append(m, e, c)
	a = m.M
	if 0 <= cW {
		goto k
	}
	k = e
	n = c
	q = 881
	goto a
aR:
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto k
aO:
	c2 = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	g = c2
	goto aP
aQ:
	c3 = m.G31
	if g == c3 {
		goto O
	}
	c4 = m.G30
	if g == c4 {
		goto O
	}
	c5 = m.G5
	if g != c5 {
		goto aS
	}
O:
	c6 = m.G31
	br = base.B2i32(g == c6)
	goto I
aS:
	bo = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bo {
		br = bo
		goto I
	}
	k = g
	n = c
	q = 882
	goto a
j:
	dc = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[74])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bz == 0 {
		goto aT
	}
	de = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	h = de
aU:
	if h != 0 {
		goto aV
	}
	v = 884
	goto c
aE:
	da = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	o = da
	goto aF
aG:
	db = Fn9325(m, o)
	a = m.M
	if !(0 <= db) {
		k = o
		n = c
		q = 883
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto j
aT:
	df = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	h = df
	goto aU
aV:
	dg = m.G31
	if h == dg {
		goto P
	}
	dh = m.G30
	if h == dh {
		goto P
	}
	di = m.G5
	if h != di {
		goto aW
	}
P:
	dj = m.G31
	bB = base.B2i32(h == dj)
aX:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if bB == 0 {
		goto l
	}
	dk = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bF == 0 {
		goto aY
	}
	dm = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	p = dm
aZ:
	if p != 0 {
		goto a0
	}
	v = 885
	goto c
aW:
	bA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto aX
	}
	k = h
	n = c
	q = 884
	goto a
l:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
a1:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	J = m.Env.PyObject_VectorcallMethod(m, dq, b+80, int32(-2147483647), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if J != 0 {
		goto a2
	}
	v = 886
	goto c
aY:
	dn = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	p = dn
	goto aZ
a0:
	do = Fn9325(m, p)
	a = m.M
	if !(0 <= do) {
		k = p
		n = c
		q = 885
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto l
a2:
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bO <= 1073741823) {
		r = c
		goto d
	}
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	ag = bP
	ah = c
	K = c
	goto B
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, cR, b, c, cS, cT, aQ, an, cU, cV, cW, cX, aR, ao, cY, aS int32
	var cZ, c0, h, c1, c2, c3, c4, aT, aU, ap, aq, ar, aV, aW, aX, aY int32
	var aZ, a0, a1, u, a2, as, c5, c6, k, a3, a4, a5, a6, c7, a7, a8 int32
	var c8, c9, da, a9, db, ba, V, bb, bc, at, W, dc, dd, de, df, y int32
	var X, bd, be, bf, bg, dg, au, dh, I, bh, bi, di, dj, dk, bj, av int32
	var o, dl, dm, Y, Z, bk, bl, bm, bn, J, z, bo, bp, dn, bq, K int32
	var br, bs, bt, bu, bv, bw, bx, v, by, do, dp, dq, dr, bz, L, bA int32
	var bB, bC, bD, ds, aw, w, dt, bE, ax, bF, ay, bG, du, N, O, P int32
	var x, bH, dv, dw, dx, dy, A, bI, bJ, bK, bL, bM, bN, dz, aa, bO int32
	var bP, az, aA, B, C, bQ, ab, bR, bS, bT, bU, bV, bW, bX, p, q int32
	var r, ac, bY, bZ, s, aB, b0, D, b1, E, b2, l, d, b3, dA, aC int32
	var dB, Q, b4, b5, dC, dD, dE, b6, n, dF, b7, dG, b8, dH, dI, g int32
	var b9, ca, dJ, dK, dL, dM, cb, dN, cc, aD, cd, aE, aF, ce, cf, aG int32
	var cg, dO, R, ch, aH, aI, ci, dP, cj, aJ, F, dQ, dR, dS, ad, aK int32
	var ck, aL, cl, dT, cm, aM, cn, dU, co, S, aN, dV, ae, cp, cq, dW int32
	var dX, af, cr, cs, ct, cu, cv, cw, ag, cx, T, dY, dZ, d0, d1, cy int32
	var cz, cA, d2, d3, d4, d5, ah, d6, ai, d7, d8, aj, cB, d9, ea, eb int32
	var ec, aO, G, cC, cD, cE, cF, cG, ed, aP, e, f, ak, cH, cI, i int32
	var j, al, cJ, cK, U, t, am, cL, cM, cN, cO, ee, cP, ef, cQ int32
	var eg float64
	var eh, ei, ej int64
	_ = dX
	H = 0
	cR = m.G0
	b = cR - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cS {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		cQ = H
	}
aa:
	m.G0 = b + 48
	return cQ
h:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cQ = ef
	goto aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto h
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if am == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ee == 0 {
		goto c
	}
	cP = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, cP+79605, U, cP+918)
	a = m.M
	goto c
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if al == 0 {
		U = i
		t = j
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		U = i
		t = j
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		U = i
		t = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = i
	t = j
	goto d
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak == 0 {
		i = e
		j = f
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		i = e
		j = f
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		i = e
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	i = e
	j = f
	goto b
z:
	Fn8949(m, l1, q, p, r)
	a = m.M
	e = 957
	f = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	goto c
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ac == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if s != 0 {
		goto ab
	}
	b0 = 0
	l = b0
	d = b0
n:
	b3 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[71])))
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[78])))
	dB = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aC, dB)
	a = m.M
	if Q == 0 {
		goto ac
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		n = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
	n = Q
A:
	dF = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[79])))
	dG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if b8 == 0 {
		goto ad
	}
	dH = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, n, b7)
	a = m.M
	g = dH
ae:
	if g != 0 {
		goto af
	}
	Fn8949(m, l1, q, p, r)
	a = m.M
	e = 957
	f = n
	goto a
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aA
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if ab == bR {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	if B == 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	if C == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	if aY == a1 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2 + 1
ag:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	k = m.Env.PyObject_VectorcallMethod(m, c6, b, int32(-2147483647), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	a6 = 950
	if k == a5 {
		e = a6
		f = as
		goto a
	}
	c7 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[81])))
	if k != a7 {
		goto ah
	}
	V = 0
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if V == at {
		goto D
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dd
	de = m.G25
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	y = Fn8957(m, df, b+4, -2147483647, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	Fn8899(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	if y != 0 {
		goto ai
	}
	U = 951
	t = at
	goto d
Z:
	if l2 != 0 {
		goto aj
	}
	e = 960
	f = 0
	goto a
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aV
	if l2 == aV {
		p = ap
		q = aq
		r = ar
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aW {
		az = l2
		aA = ap
		B = aq
		C = ar
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW + 1
	az = l2
	aA = ap
	B = aq
	C = ar
	goto o
X:
	cT = m.G5
	if l2 == cT {
		goto ak
	}
	aQ = 948
	an = 0
	if l2 == an {
		e = aQ
		f = an
		goto a
	}
	cU = m.G1
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+77816)
	a = m.M
	e = aQ
	f = an
	goto a
ak:
	cX = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[67])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aS == 0 {
		goto al
	}
	cZ = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, ao, aR)
	a = m.M
	h = cZ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if h != 0 {
		goto an
	}
	i = 950
	j = 0
	goto b
al:
	c0 = m.Env.PyObject_GetAttr(m, ao, aR)
	a = m.M
	h = c0
	goto am
an:
	c1 = m.G31
	if h == c1 {
		goto G
	}
	c2 = m.G30
	if h == c2 {
		goto G
	}
	c3 = m.G5
	if h != c3 {
		goto ao
	}
G:
	c4 = m.G31
	aY = base.B2i32(h == c4)
	goto B
ao:
	aT = 0
	aU = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aT <= aU {
		aY = aU
		goto B
	}
	e = 950
	f = aT
	goto a
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aX {
		aP = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX + 1
	aP = l2
	goto k
D:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	bg = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[71])))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[83])))
	dh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, au, dh)
	a = m.M
	if I == bf {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bh + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	o = I
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto as
	}
	J = o
	z = 0
	bo = b + 4
	bp = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	bq = 0
	K = Fn8957(m, J, bo, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if z == bq {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if K != 0 {
		goto au
	}
	e = 952
	f = bt
	goto a
ah:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = m.G36
	if a8 == c8 {
		c9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
		V = (c9 ^ -1) & 1
		goto r
	}
	da = m.G35
	if a8 == da {
		eg = *(*float64)(unsafe.Add(a, uint32(k)+8))
		V = base.F64_ne(eg, float64(0))
		goto r
	}
	a9 = 0
	db = m.Env.PyObject_RichCompare(m, k, a7, int32(3))
	a = m.M
	ba = Fn9258(m, db)
	a = m.M
	if ba < a9 {
		e = a6
		f = a9
		goto a
	}
	V = ba
	goto r
ai:
	X = 0
	Fn8996(m, y, X, X, X)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = 951
	j = X
	goto b
ap:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto J
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bi, dj)
	a = m.M
	if dk != 0 {
		goto av
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	e = 952
	f = bj
	goto a
J:
	av = Fn8967(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	if av != 0 {
		o = av
		goto ar
	}
	e = 952
	f = 0
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
as:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bk + 1
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	J = Z
	z = Y
	bo = b
	bp = 2
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
ay:
	eh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eh
	do = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	bz = 0
	L = m.Env.PyObject_VectorcallMethod(m, dr, b, int32(-2147483643), bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if L == 0 {
		e = 953
		f = bz
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = ds
az:
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	if w == 0 {
		goto aA
	}
	dt = m.G5
	if w != dt {
		goto aB
	}
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bE != 0 {
		aw = bE
		goto az
	}
	ax = 0
	N = ax
	O = ax
	P = ax
aC:
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bH + 1
aD:
	ei = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ei
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dw
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	A = m.Env.PyObject_VectorcallMethod(m, dy, b, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	if A == bK {
		p = N
		q = O
		r = P
		goto l
	}
	bL = Fn9287(m, l0, A, b+44)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	if bL == 1 {
		goto aE
	}
	if bL != 0 {
		p = N
		q = O
		r = P
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = dz
	aA = N
	B = O
	C = P
	goto o
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bF + 1
aF:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG + 1
aG:
	du = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	N = w
	O = ay
	P = du
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
ab:
	D = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b1 + 1
aH:
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	if E == 0 {
		l = 0
		d = D
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		l = E
		d = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b2 + 1
	l = E
	d = D
	goto n
ac:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aI
	}
	dC = m.G11
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, b5, dD)
	a = m.M
	if dE == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	b6 = Fn8967(m, aC)
	a = m.M
	if b6 == 0 {
		goto z
	}
	n = b6
	goto A
ad:
	dI = m.Env.PyObject_GetAttr(m, n, b7)
	a = m.M
	g = dI
	goto ae
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if d == g {
		ae = 1
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+84))
	if -1 < dK {
		goto v
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dL&64 == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(dM)+84))
	if -1 < cb {
		goto R
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if dN&64 == 0 {
		goto R
	}
	cc = 1
	if d == g {
		R = cc
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aD == 0 {
		goto aJ
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= cd {
		goto aK
	}
	ch = 0
aL:
	ae = ch
u:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto S
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if s == 0 {
		goto T
	}
	dW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if dW == l {
		goto T
	}
	dX = m.Env.PyException_SetTraceback(m, s, l)
	a = m.M
T:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = s
	if af == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	if ae != 0 {
		goto aM
	}
	Fn8949(m, l1, q, p, r)
	a = m.M
	e = 955
	f = ag
	goto a
v:
	dV = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	ae = dV
	goto u
R:
	if cb&67108864 == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aH {
		goto aN
	}
	aN = 0
U:
	ae = aN
	goto u
e:
	ch = R
	goto aL
aJ:
	aG = d
aO:
	if aG == 0 {
		goto aP
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if cg != g {
		aG = cg
		goto aO
	}
	R = cc
	goto e
aK:
	aE = aD + 16
	aF = cd + -1
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(aE)))
	cf = base.B2i32(ce == g)
	if ce == g {
		R = cf
		goto e
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF + -1
		goto aQ
	}
	R = cf
	goto e
aP:
	dO = m.G14
	R = base.B2i32(g == dO)
	goto e
aN:
	aI = g + 16
	ci = aH
aR:
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d == dP {
		goto aS
	}
	cj = ci + -1
	if cj != 0 {
		aI = aI + 4
		ci = cj
		goto aR
	}
	aJ = 0
aT:
	F = *(*int32)(unsafe.Add(a, uint32(g+16+aJ<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+84))
	if -1 < dR {
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if dS&64 == 0 {
		goto f
	}
	ad = 1
	if d == F {
		S = ad
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aK == 0 {
		goto aU
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if ck < 1 {
		goto f
	}
	aL = aK + 16
	cl = ck
aV:
	dT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dT == F {
		S = ad
		goto g
	}
	cm = cl + -1
	if cm == 0 {
		goto f
	}
	aL = aL + 4
	cl = cm
	goto aV
aS:
	aN = 1
	goto U
g:
	aN = S
	goto U
aW:
	S = 0
	goto g
f:
	co = aJ + 1
	if co != aH {
		aJ = co
		goto aT
	}
	goto aW
aU:
	aM = d
aX:
	if aM == 0 {
		goto aY
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cn != F {
		aM = cn
		goto aX
	}
	S = ad
	goto g
aY:
	dU = m.G14
	if F == dU {
		S = ad
		goto g
	}
	goto f
aM:
	cx = m.G1
	Fn8947(m, cx+79571, 955, cx+918)
	a = m.M
	Fn8948(m, l1, b+36, b+32, b+40)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = m.G31
	if T == dY {
		goto V
	}
	dZ = m.G30
	if T == dZ {
		goto V
	}
	d0 = m.G5
	if T != d0 {
		goto aZ
	}
V:
	d1 = m.G31
	cA = base.B2i32(T == d1)
a0:
	if cA != 0 {
		goto a1
	}
	d2 = m.Env.PyThreadState_Get(m)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8992(m, d2, d3, d4, d5)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn8949(m, l1, q, p, r)
	a = m.M
	e = 959
	f = ah
	goto a
aZ:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if cy <= cz {
		cA = cz
		goto a0
	}
	Fn8949(m, l1, q, p, r)
	a = m.M
	e = 958
	f = cy
	goto a
a1:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8899(m, d6)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8899(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8899(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn8949(m, l1, q, p, r)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cB + 1
a2:
	ej = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[86])))
	aO = 0
	G = m.Env.PyObject_VectorcallMethod(m, ec, b, int32(-2147483643), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	Fn8899(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	cC = 960
	if G == aO {
		i = cC
		j = ai
		goto b
	}
	cD = Fn9287(m, l0, G, b+44)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cG
	if cD == 1 {
		goto a3
	}
	if cD != 0 {
		i = cC
		j = cG
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = ed
	goto k
a3:
	Fn8985(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
}
func Fn10292(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, e, cE, aM, cF, cG, cH, aN, aO, O, ae, aP, aQ, aR, aS, aT int32
	var aU, af, cI, cJ, cK, cL, ag, aV, ah, aW, cM, aX, ai, cN, aY, cO int32
	var aZ, a0, a1, a2, aj, a3, a4, ak, a5, cP, a6, cQ, P, al, a7, cR int32
	var a8, a9, ba, bb, cS, bc, g, h, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, am, dv int32
	var dw, dx, dy, an, dz, dA, bd, dB, dC, be, dD, Q, n, bf, dE, bg int32
	var R, bh, bi, D, bj, bk, S, dF, bl, T, bm, bn, s, E, ao, bo int32
	var ap, bp, dG, aq, ar, y, bq, dH, dI, dJ, as, br, bs, bt, bu, o int32
	var p, dK, dL, j, dM, bv, dN, bw, dO, dP, k, U, bx, dQ, dR, F int32
	var z, by, bz, bA, bB, bC, dS, dT, dU, bD, bE, A, bF, dV, dW, dX int32
	var bG, bH, bI, bJ, bK, G, H, at, bL, bM, bN, c, b, dY, dZ, d0 int32
	var d1, d2, I, J, d3, V, bO, d4, W, au, K, av, aw, ax, d5, d6 int32
	var d7, d8, d9, bP, bQ, ay, bR, ea, X, bS, l, az, t, bT, i, bU int32
	var bV, aA, bW, bX, bY, bZ, b0, b1, eb, ec, b2, b3, b4, B, d, C int32
	var Y, b5, b6, b7, b8, b9, ca, ed, u, Z, cb, cc, ee, q, cd, ef int32
	var aa, aB, L, aC, aD, aE, eg, ce, cf, N, aF, eh, aG, cg, ch, ci int32
	var v, ei, ej, cj, aH, aI, ek, r, ab, aJ, ac, ck, cl, aK, w, cm int32
	var cn, co, cp, cq, el, em, cr, en, cs, ct, f, eo, ep, cu, x, eq int32
	var cv, cw, cx, cy, cz, er, ad, es, cA, cB, et, eu, cC, aL int32
	var ev, ew, ex, ey, ez int64
	_, _, _ = cM, ec, eq
	cD = m.G0
	e = cD - 240
	m.G0 = e
	cE = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[87])))
	if aM == 0 {
		goto D
	}
	if aM != l0 {
		goto E
	}
	aL = 0
n:
	m.G0 = e + 240
	return aL
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
F:
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[87]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[88]))) = O
	ae = 0
	if O != 0 {
		goto G
	}
	c = ae
	b = 1
a:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[87])))
	if dZ == 0 {
		goto H
	}
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[88])))
	if c^1|base.B2i32(d1 == 0) != 0 {
		goto c
	}
	d2 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[89])))
	if J == 0 {
		goto e
	}
	d3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[90])))
	if V < 1 {
		goto o
	}
	bO = V + -1
	d4 = *(*int32)(unsafe.Add(a, uint32(J+bO<<3)+4))
	if d4 < b {
		goto e
	}
	if V == 1 {
		goto o
	}
	W = 0
	au = bO
I:
	K = int32(uint32(au-W)>>1) + W
	av = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+4))
	if b < av {
		aw = W
		ax = K
		goto J
	}
	if b <= av {
		ay = K
		goto K
	}
	aw = K + 1
	ax = au
J:
	if aw < ax {
		W = aw
		au = ax
		goto I
	}
	bP = K
	bQ = av
L:
	ay = bP + base.B2i32(bQ < b)
K:
	if V <= ay {
		goto e
	}
	bR = J + ay<<3
	ea = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if ea != b {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		f = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bS + 1
	f = X
b:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[88])))
	cu = 0
	x = m.Env.PyFrame_New(m, I, f, ep, cu)
	a = m.M
	if x == cu {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = b
	eq = m.Env.PyTraceBack_Here(m, x)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if x == 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto c
	}
	cz = x
N:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
c:
	er = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[87])))
	if ad == 0 {
		goto d
	}
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[87]))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
d:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[87])))
	if eu != 0 {
		goto O
	}
	cC = -1
P:
	aL = cC
	goto n
E:
	cF = m.G1
	cG = m.G6
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+121115)
	a = m.M
	aL = -1
	goto n
G:
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
Q:
	aQ = m.G1
	aR = m.Env.PyImport_AddModuleRef(m, aQ+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[91]))) = aR
	if aR == 0 {
		c = ae
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[92]))) = aT
	if aT == 0 {
		c = ae
		b = 1
		goto a
	}
	aU = 0
	af = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87])))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[91])))
	cK = m.Env.PyObject_SetAttrString(m, cI, af+104043, cJ)
	a = m.M
	if !(aU <= cK) {
		c = aU
		b = 1
		goto a
	}
	cL = m.G7
	ag = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ag&-65536 == 51314688 {
		goto R
	}
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(e+aV))) = int32(uint32(ag) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ag)>>(uint(aV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah + 61038
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah + 60639
	aW = e + 32
	cM = m.Env.PyOS_snprintf(m, aW, int32(200), ah+90976, e)
	a = m.M
	aX = 1
	ai = 0
	cN = m.Env.PyErr_WarnEx(m, ai, aW, aX)
	a = m.M
	if cN < ai {
		c = ai
		b = aX
		goto a
	}
R:
	aY = 0
	cO = m.G1
	aZ = m.Env.PyTuple_New(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[93]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+122975, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[94]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	aj = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+122975, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[95]))) = a4
	if a4 == aj {
		c = aj
		b = 1
		goto a
	}
	ak = 0
	a5 = 1
	cP = m.G1
	a6 = m.Env.PyUnicode_DecodeUTF8(m, cP+487760, a5, ak)
	a = m.M
	if a6 == ak {
		goto g
	}
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[96]))) = a6
	P = 28
	al = a5
S:
	a7 = m.G1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+487712+P+-24))))
	a8 = cR & 31
	a9 = 0
	ba = m.Env.PyUnicode_DecodeUTF8(m, a7+487760+al, a8, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ba
	if ba == a9 {
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bb == 0 {
		goto g
	}
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(cS+963524+P))) = bb
	bc = P + 4
	if bc != 72 {
		P = bc
		al = al + a8
		goto S
	}
	g = 1
	h = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[96])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = h
		b = g
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[97])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = h
		b = g
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[98])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = h
		b = g
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[99])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = h
		b = g
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[100])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = h
		b = g
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[101])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = h
		b = g
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[102])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = h
		b = g
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[103])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = h
		b = g
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[104])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = h
		b = g
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[105])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = h
		b = g
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[106])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = h
		b = g
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[107])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = h
		b = g
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[108])))
	if du == 0 {
		goto T
	}
	am = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[87])))
	dw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	dy = m.Env.PyObject_SetAttr(m, dv, dw, dx)
	a = m.M
	if dy < 0 {
		goto f
	}
T:
	an = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if an == 0 {
		goto f
	}
	dz = m.G1
	dA = m.Env.PyDict_GetItemString(m, an, dz+61038)
	a = m.M
	if dA != 0 {
		goto U
	}
	bd = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[87])))
	dC = m.Env.PyDict_SetItemString(m, an, bd+61038, dB)
	a = m.M
	if dC < 0 {
		goto f
	}
U:
	be = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[88])))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[106])))
	n = m.Env.PyImport_GetModule(m, Q)
	a = m.M
	if n != 0 {
		goto V
	}
	bf = 0
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE != 0 {
		goto W
	}
	bg = bf
X:
	s = bf
	E = bg
h:
	ao = 1
	bo = 3
	if E == ao {
		ar = s
		goto Y
	}
	if E == -1 {
		c = ao
		b = bo
		goto a
	}
	ap = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if s != 0 {
		aq = s
		goto q
	}
	if ap == 0 {
		aq = s
		goto q
	}
	bp = 0
	dG = m.Env.PyImport_ImportModuleLevelObject(m, Q, dD, ap, bp, bp)
	a = m.M
	aq = dG
q:
	Fn10291(m, ap)
	a = m.M
	ar = aq
Y:
	if ar == 0 {
		c = ao
		b = bo
		goto a
	}
	y = ar
Z:
	bq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[88])))
	dI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[106])))
	dJ = m.Env.PyDict_SetItem(m, dH, dI, y)
	a = m.M
	if 0 <= dJ {
		goto aa
	}
	G = 3
	H = y
r:
	at = 1
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		c = at
		b = G
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		c = at
		b = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = at
	b = G
	goto a
f:
	bN = 1
	c = bN
	b = bN
	goto a
g:
	c = ak
	b = 1
	goto a
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	o = 7
	p = 1
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[106])))
	j = Fn10293(m, dL)
	a = m.M
	if j == 0 {
		c = p
		b = o
		goto a
	}
	dM = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[104])))
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bw == 0 {
		goto ab
	}
	dO = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, j, bv)
	a = m.M
	k = dO
ac:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto ad
	}
	if 1073741823 < U {
		goto t
	}
	bx = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[100])))
	F = Fn10293(m, dR)
	a = m.M
	if F == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	z = Fn10294(m, k, e+36)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if z == 0 {
		c = p
		b = o
		goto a
	}
	bC = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[88])))
	dT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[105])))
	dU = m.Env.PyDict_SetItem(m, dS, dT, z)
	a = m.M
	if 0 <= dU {
		goto af
	}
	G = 7
	H = z
	goto r
w:
	as = 3
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		c = R
		b = as
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		c = R
		b = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = R
	b = as
	goto a
V:
	R = 1
	bh = m.Env.PyUnicode_FindChar(m, Q, int32(46), int32(0), int32(2147483647), R)
	a = m.M
	switch bh + 2 {
	case 0:
		goto w
	case 1:
		y = n
		goto Z
	default:
	}
	bi = 0
	D = m.Env.PyUnicode_Substring(m, Q, bi, bh)
	a = m.M
	if D == bi {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	S = m.Env.PyImport_GetModule(m, D)
	a = m.M
	if S != 0 {
		T = 1
		goto ag
	}
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF != 0 {
		goto ah
	}
	bl = 0
ai:
	T = bl
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		s = S
		E = T
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		s = S
		E = T
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = S
	E = T
	goto h
W:
	bg = -1
	goto X
ah:
	bl = -1
	goto ai
ab:
	dP = m.Env.PyObject_GetAttr(m, j, bv)
	a = m.M
	k = dP
	goto ac
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		c = p
		b = o
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		c = p
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = p
	b = o
	goto a
ad:
	if 1073741823 < U {
		c = p
		b = o
		goto a
	}
	bI = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		c = p
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = p
	b = o
	goto a
af:
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		goto f
	}
	bF = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[88])))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[102])))
	dX = m.Env.PyDict_SetItem(m, dV, dW, A)
	a = m.M
	if !(0 <= dX) {
		G = 1
		H = A
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(I)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = az
	if l == az {
		goto aj
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bT + 1
ak:
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if i == 0 {
		goto z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
z:
	bV = m.G1
	aA = m.Env.PyCode_NewEmpty(m, bV+2397, bV+61033, b)
	a = m.M
	if aA != 0 {
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if i == 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 == 0 {
		cz = i
		goto N
	}
	goto c
o:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = 0
	bQ = d9
	goto L
H:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 != 0 {
		goto d
	}
	d6 = m.G1
	d7 = m.G3
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+61033)
	a = m.M
	goto d
i:
	Y = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = l
	if Y == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	ed = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[89])))
	if u != 0 {
		goto am
	}
	Z = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if Z == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(Z))) = d
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[89]))) = Z
	*(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[90]))) = 274877906945
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	f = d
	goto b
aj:
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyCode_NewEmpty(m, b3+2397, b3+61033, b)
	a = m.M
	if b4 == b2 {
		goto c
	}
	B = b2
	d = b4
	C = az
	goto i
al:
	eb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if eb == i {
		B = i
		d = aA
		C = t
		goto i
	}
	ec = m.Env.PyException_SetTraceback(m, l, i)
	a = m.M
	B = i
	d = aA
	C = t
	goto i
am:
	ee = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[90])))
	if q < 1 {
		goto C
	}
	cd = q + -1
	ef = *(*int32)(unsafe.Add(a, uint32(u+cd<<3)+4))
	if ef < b {
		v = q
		goto m
	}
	if q == 1 {
		goto C
	}
	aa = 0
	aB = cd
an:
	L = int32(uint32(aB-aa)>>1) + aa
	aC = *(*int32)(unsafe.Add(a, uint32(u+L<<3)+4))
	if b < aC {
		aD = aa
		aE = L
		goto ao
	}
	if b <= aC {
		N = L
		goto ap
	}
	aD = L + 1
	aE = aB
ao:
	if aD < aE {
		aa = aD
		aB = aE
		goto an
	}
	ce = L
	cf = aC
aq:
	N = ce + base.B2i32(cf < b)
ap:
	if q <= N {
		v = N
		goto m
	}
	aF = u + N<<3
	eh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if eh != b {
		v = N
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ch {
		f = d
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ci
	if ci != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	f = d
	goto b
m:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[109])))
	if q != ej {
		r = q
		ab = u
		goto as
	}
	cj = q + 64
	aH = m.Env.PyMem_Realloc(m, u, cj<<3)
	a = m.M
	if aH == 0 {
		f = d
		goto b
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[109]))) = cj
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[89]))) = aH
	ek = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[90])))
	r = ek
	ab = aH
as:
	if r <= v {
		cr = r
		goto at
	}
	aJ = (r - v) & 3
	if aJ == 0 {
		aK = r
		goto au
	}
	ac = r<<3 + ab + -8
	ck = aJ
av:
	ev = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac+8))) = ev
	cl = ck + -1
	if cl != 0 {
		ac = ac + -8
		ck = cl
		goto av
	}
	aK = r - aJ
au:
	if 4294967292 < uint32(v-r) {
		goto aw
	}
	w = aK<<3 + ab + -32
	cm = aK
ax:
	cn = w + 24
	ew = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(w+32))) = ew
	co = w + 16
	ex = *(*int64)(unsafe.Add(a, uint32(co)))
	cp = w + 8
	ey = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(co))) = ey
	*(*int64)(unsafe.Add(a, uint32(cn))) = ex
	ez = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = ez
	cq = cm + -4
	if v < cq {
		w = w + -32
		cm = cq
		goto ax
	}
aw:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[90])))
	cr = em
at:
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[90]))) = cr + 1
	cs = ab + v<<3
	*(*int32)(unsafe.Add(a, uint32(cs))) = d
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = b
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ct + 1
	f = d
	goto b
C:
	eg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ce = 0
	cf = eg
	goto aq
O:
	cC = 0
	goto P
}
func Fn10956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, j, cC, U, V, am, an, aN, ao, aO, ap, aP, aq, aQ, ar int32
	var aR, cD, cE, aS, cF, aT, cG, aU, r, aV, cH, aW, cI, aX, s, aY int32
	var cJ, aZ, cK, a0, t, a1, cL, a2, cM, a3, u, a4, cN, a5, cO, a6 int32
	var v, a7, W, a8, w, a9, X, ba, x, bb, cP, bc, cQ, bd, y, cR int32
	var as, cS, at, cT, au, cU, Y, be, av, aw, bf, ax, bg, ay, bh, az int32
	var bi, cV, bj, cW, bk, bl, cX, bm, cY, cZ, c0, z, c1, bn, c2, bo int32
	var c3, c4, Z, bp, aa, bq, c5, br, c6, K, c7, L, c8, bs, bt, c9 int32
	var da, db, A, B, C, D, E, F, G, H, bu, h, bv, dc, dd, de int32
	var df, ab, bw, bx, by, bz, bA, dg, aA, dh, N, bB, bC, di, dj, dk int32
	var bD, d, dl, bE, dm, bF, dn, do, e, bG, bH, bI, dp, dq, aB, aC int32
	var bJ, bK, bL, bM, f, c, bN, bO, dr, k, bP, i, bQ, bR, bS, bT int32
	var bU, bV, bW, ds, aD, dt, O, bX, bY, du, dv, dw, bZ, ac, P, b0 int32
	var b1, g, dx, dy, aE, aF, b2, b3, b4, b5, l, I, b6, b7, dz, n int32
	var b8, ad, b9, ca, cb, cc, cd, ce, cf, cg, dA, ch, dB, ci, dC, dD int32
	var aG, aH, aI, aJ, ae, cj, ck, o, p, q, cl, cm, af, Q, cn, aK int32
	var co, cp, R, S, cq, cr, ag, cs, T, aL, ah, ct, cu, cv, ai, aj int32
	var dE, dF, dG, ak, aM, al, cw, cx, cy, cz, cA int32
	var J, dH, dI, dJ, dK, dL, dM int64
	_, _, _ = c8, db, dG
	cB = m.G0
	b = cB - 176
	m.G0 = b
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	j = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	dH = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	V = 0
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < V {
		ak = V
		goto e
	}
	if am == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 8183
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 30144
	c8 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto M
	}
	bs = L + 6181
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	if l2 < 4 {
		goto O
	}
	bt = 5
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, L+122397, b)
	a = m.M
	ak = 0
e:
	aM = ak
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b+128+aM)))
	if al == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
f:
	cy = aM + 4
	if cy != 48 {
		aM = cy
		goto Q
	}
	cz = m.G1
	Fn10781(m, cz+8083, 75, cz+884)
	a = m.M
	cA = 0
R:
	m.G0 = b + 176
	return cA
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 8183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 30144
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, aj+122397, b+32)
	a = m.M
	ak = V
	goto e
a:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
S:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ab = m.Env.PyObject_VectorcallMethod(m, df, b+64, int32(-2147483646), int32(0))
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ab != 0 {
		goto T
	}
	ag = 83
g:
	cs = m.G1
	Fn10781(m, cs+8083, ag, cs+884)
	a = m.M
	T = 0
c:
	aL = 0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b+128+aL)))
	if ah == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cv = aL + 4
	if cv != 48 {
		aL = cv
		goto U
	}
	cA = T
	goto R
n:
	switch l2 + -4 {
	case 0:
		av = 0
		goto u
	case 1:
		goto V
	default:
		goto L
	}
o:
	cD = m.G1
	cE = Fn10947(m, l3, l1+l2<<2, b+64, b+128, l2, am, cD+8183)
	a = m.M
	if cE < 0 {
		ak = V
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS != 0 {
		r = aS
		goto W
	}
	cF = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aT {
		goto X
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aT + 1
X:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	r = aU
W:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aV != 0 {
		s = aV
		goto Y
	}
	cH = m.G30
	aW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aW {
		goto Z
	}
	cI = m.G30
	*(*int32)(unsafe.Add(a, uint32(cI))) = aW + 1
Z:
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	s = aX
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY != 0 {
		t = aY
		goto aa
	}
	cJ = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aZ {
		goto ab
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aZ + 1
ab:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a0
	t = a0
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a1 != 0 {
		u = a1
		goto ac
	}
	cL = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < a2 {
		goto ad
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = a2 + 1
ad:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	u = a3
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a4 != 0 {
		v = a4
		goto ae
	}
	cN = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < a5 {
		goto af
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = a5 + 1
af:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	v = a6
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a7 != 0 {
		w = a7
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a8 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	w = W
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a9 != 0 {
		x = a9
		goto ai
	}
	X = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	x = X
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bb != 0 {
		y = bb
		goto ak
	}
	cP = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < bc {
		goto al
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bc + 1
al:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bd
	y = bd
ak:
	if 3 < uint32(l2) {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cR != 0 {
		goto am
	}
	ai = l2
	goto b
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	goto o
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	goto q
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	goto r
K:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = an
	goto s
am:
	as = l2 + 1
	if as == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+128+as<<2)))
	if cS == 0 {
		ai = as
		goto b
	}
	at = l2 + 2
	if at == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+128+at<<2)))
	if cT == 0 {
		ai = at
		goto b
	}
	au = l2 + 3
	if au == 4 {
		A = y
		B = r
		C = w
		D = x
		E = s
		F = t
		G = u
		H = v
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+128+au<<2)))
	if cU == 0 {
		ai = au
		goto b
	}
	A = y
	B = r
	C = w
	D = x
	E = s
	F = t
	G = u
	H = v
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bf {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bf + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bg {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bg + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bi + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	if av != 0 {
		bl = av
		goto aw
	}
	cV = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bj {
		goto ax
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bj + 1
ax:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = bk
aw:
	cX = m.G30
	bm = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bm {
		goto ay
	}
	cY = m.G30
	*(*int32)(unsafe.Add(a, uint32(cY))) = bm + 1
ay:
	cZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	c0 = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(c0)))
	if z < 1073741824 {
		goto az
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
aA:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
v:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c4
	Z = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	c5 = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < br {
		goto aD
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = br + 1
aD:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	c7 = m.G30
	A = K
	B = bl
	C = Z
	D = aa
	E = c7
	F = K
	G = K
	H = K
	goto a
V:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = be + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	av = Y
	goto u
aF:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = z + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	if 1073741821 < z {
		goto v
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = z + 3
	goto v
az:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bn
	if z != 1073741823 {
		goto aF
	}
	goto aA
M:
	bs = L + 7131
	goto N
O:
	bt = 4
	goto P
T:
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	bA = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[118])))
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[119])))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aA, dh)
	a = m.M
	if N == 0 {
		goto aG
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		d = N
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
	d = N
x:
	dl = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[120])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bF == 0 {
		goto aH
	}
	dn = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, d, bE)
	a = m.M
	e = dn
aI:
	if e != 0 {
		goto aJ
	}
	bG = 0
	aH = bG
	aI = 84
	aJ = bG
	ae = d
aK:
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	if aH == 0 {
		af = aI
		Q = aJ
		goto i
	}
	o = aH
	p = aI
	q = aJ
d:
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		af = p
		Q = q
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		af = p
		Q = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	af = p
	Q = q
i:
	cn = m.G1
	Fn10781(m, cn+8083, af, cn+884)
	a = m.M
	aK = 0
	if Q == aK {
		T = aK
		goto c
	}
	R = aK
	S = Q
z:
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		T = R
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		T = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = R
	goto c
aG:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto A
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bC, dj)
	a = m.M
	if dk != 0 {
		goto aL
	}
	ag = 84
	goto g
A:
	bD = Fn10802(m, aA)
	a = m.M
	if bD != 0 {
		d = bD
		goto x
	}
	ag = 84
	goto g
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aH:
	do = m.Env.PyObject_GetAttr(m, d, bE)
	a = m.M
	e = do
	goto aI
B:
	cp = m.G1
	Fn10781(m, cp+8083, co, cp+884)
	a = m.M
	R = 0
	S = i
	goto z
j:
	co = 90
	goto B
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G43
	if dp == dq {
		goto aM
	}
	f = e
	c = 0
	bN = b + 64 | 4
	bO = -2147483642
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dr = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[121])))
	if k == 0 {
		goto aO
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bP + 1
aP:
	i = m.Env.PyObject_Vectorcall(m, f, bN, bO, k)
	a = m.M
	if c == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if i != 0 {
		goto aQ
	}
	ag = 84
	goto g
aM:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bJ + 1
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bK + 1
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto F
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	f = aB
	c = aC
	bN = b + 64
	bO = 7
	goto aN
l:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G43
	if dx == dy {
		goto aT
	}
	l = 0
	I = g
	b6 = b + 64 | 4
	b7 = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	dz = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[122])))
	if n == 0 {
		goto aV
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b8 + 1
aW:
	ad = m.Env.PyObject_Vectorcall(m, I, b6, b7, n)
	a = m.M
	if l == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto G
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cd {
		goto H
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	if ce != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if ad == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	dA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[123])))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if ci == 0 {
		goto aX
	}
	dC = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, i, ch)
	a = m.M
	aG = dC
aY:
	if aG != 0 {
		R = aG
		S = i
		goto z
	}
	co = 92
	goto B
aO:
	ac = 84
	P = 0
	if c == P {
		o = f
		p = ac
		q = P
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		o = f
		p = ac
		q = P
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		o = f
		p = ac
		q = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = ac
	q = P
	goto d
aQ:
	bW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[118])))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[124])))
	dt = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aD, dt)
	a = m.M
	if O == 0 {
		goto aZ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		g = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
	g = O
	goto l
aZ:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto a0
	}
	du = m.G11
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bY, dv)
	a = m.M
	if dw == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bZ = Fn10802(m, aD)
	a = m.M
	if bZ != 0 {
		g = bZ
		goto l
	}
	goto j
aT:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b2 + 1
a1:
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto J
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	l = aF
	I = aE
	b6 = b + 64
	b7 = 4
	goto aU
aV:
	aH = l
	aI = 90
	aJ = i
	ae = I
	goto aK
aX:
	dD = m.Env.PyObject_GetAttr(m, i, ch)
	a = m.M
	aG = dD
	goto aY
}
func Fn10960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cE, b, cF, ab, ac, as, cG, cH, w, P, cI, cJ, cK, Q, at int32
	var c, au, cL, ad, cM, E, av, R, cN, cO, cP, aw, ax, ay, cQ, cR int32
	var cS, az, aA, p, cT, aB, cU, aC, cV, cW, q, aD, aE, cX, cY, ae int32
	var af, aF, aG, aH, aI, aJ, x, F, aK, aL, d, aM, aN, aO, aP, aQ int32
	var cZ, c0, aR, aS, S, aT, c1, aU, ag, aV, aW, G, c2, c3, c4, c5 int32
	var ah, aX, aY, aZ, c6, c7, c8, T, a0, ai, a1, a2, a3, aj, H, I int32
	var a4, a5, g, a6, a7, c9, ak, u, J, da, db, a8, a9, ba, bb, bc int32
	var o, j, dc, bd, dd, be, de, df, bf, bg, bh, bi, bj, dg, bk, dh int32
	var bl, di, dj, bm, bn, bo, bp, dk, bq, dl, br, dm, dn, k, bs, bt int32
	var do, dp, dq, U, bu, al, bv, bw, bx, by, bz, dr, bA, ds, bB, dt int32
	var du, l, bC, bD, dv, dw, dx, V, bE, am, bF, bG, bH, bI, bJ, dy int32
	var bK, dz, bL, dA, dB, e, bM, dC, dD, y, an, bN, bO, bP, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, bQ, bR, dM, z, v, bS, bT, dN, bU, dO int32
	var bV, dP, dQ, bW, bX, bY, bZ, b0, dR, b1, dS, b2, dT, dU, n, ao int32
	var b3, ap, dV, dW, A, b4, aq, b5, b6, b7, dX, b8, dY, b9, dZ, d0 int32
	var B, d1, d2, W, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, K int32
	var L, C, N, cl, cm, X, Y, Z, cn, co, cp, cq, cr, cs, d3, ct int32
	var cu, d4, d5, d6, r, s, t, cv, cw, h, i, cx, cy, f, cz, D int32
	var aa, cA, cB, O int32
	var d7, d8, d9, cC, cD int64
	var ea float64
	_, _, _, _, _ = cK, cP, c5, c8, d6
	ar = 0
	cE = m.G0
	b = cE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	cF = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d7
	if l3 == ar {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 76711
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 122975
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, R+122397, b+48)
	a = m.M
d:
	aA = m.G1
	Fn10781(m, aA+76665, 119, aA+884)
	a = m.M
	O = 0
f:
	m.G0 = b + 128
	return O
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		O = D
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		O = D
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		O = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = D
	goto f
a:
	cz = m.G1
	Fn10781(m, cz+76665, f, cz+884)
	a = m.M
	D = 0
	goto h
i:
	cT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[127])))
	cU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aC == 0 {
		goto R
	}
	cV = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, aB)
	a = m.M
	q = cV
S:
	if q != 0 {
		goto T
	}
	X = p
	Y = 0
	Z = 121
U:
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		h = Y
		i = Z
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		h = Y
		i = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = Y
	i = Z
b:
	if h == 0 {
		f = i
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		f = i
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
	goto a
V:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto r
	}
	cQ = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, ay, cR)
	a = m.M
	if cS != 0 {
		goto W
	}
	f = 121
	goto a
X:
	if w == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
j:
	au = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[118])))
	ad = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[126])))
	cM = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ad, cM)
	a = m.M
	if E == 0 {
		goto V
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		p = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
	p = E
	goto i
p:
	if l2 != 1 {
		goto Q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	c = Q
	goto j
q:
	cG = m.G1
	cH = Fn10947(m, l3, l1+l2<<2, b+112, b+108, l2, ab, cG+76711)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cH < 0 {
		goto X
	}
	if l2 != 0 {
		c = w
		goto j
	}
	if w != 0 {
		c = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 76711
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 122975
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, P+122397, b+80)
	a = m.M
	goto d
P:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto q
r:
	az = Fn10802(m, ad)
	a = m.M
	if az != 0 {
		p = az
		goto i
	}
	f = 121
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
R:
	cW = m.Env.PyObject_GetAttr(m, p, aB)
	a = m.M
	q = cW
	goto S
c:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		h = s
		i = t
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		h = s
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	i = t
	goto b
s:
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		goto t
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cr
	if cr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cs = 121
	d3 = Fn10962(m)
	a = m.M
	if d3 != 0 {
		h = u
		i = cs
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	ct = m.G1
	if u != 0 {
		goto aa
	}
	cu = 30144
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	d4 = m.G25
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ct+59132, b+32)
	a = m.M
	h = u
	i = cs
	goto b
T:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	cX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cY = m.G43
	if cX == cY {
		goto ac
	}
	aJ = b + 116
	x = 0
	F = q
	aK = -2147483648
ad:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	d = Fn10786(m, F, aJ, aK)
	a = m.M
	if x == aL {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if d != 0 {
		goto ae
	}
	f = 121
	goto a
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
af:
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	aJ = b + 112
	x = af
	F = ae
	aK = 1
	goto ad
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = m.G21
	if aQ == cZ {
		goto ah
	}
	c0 = m.G20
	if aQ != c0 {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 2 {
		G = aR
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		aU = aS
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = c1
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aV <= 1073741823 {
		a2 = aV
		a3 = S
		aj = ag
		goto y
	}
	H = S
	I = ag
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		o = H
		j = I
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 == 0 {
		ba = d
		bb = H
		bc = I
		goto A
	}
	o = H
	j = I
g:
	dc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[128])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dd)+76))
	if be == 0 {
		goto ak
	}
	de = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, o)
	a = m.M
	bf = de
al:
	bg = 0
	bh = 121
	if bf < bg {
		K = bg
		L = o
		C = j
		N = bh
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	dg = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[129])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if bl == 0 {
		goto am
	}
	di = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, j)
	a = m.M
	bm = di
an:
	bn = 0
	if bn <= bm {
		goto ao
	}
	K = bn
	L = 0
	C = j
	N = bh
l:
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if K == 0 {
		h = L
		i = N
		goto b
	}
	X = K
	Y = L
	Z = N
	goto U
A:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = bb
	j = bc
	goto g
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c9)+112))
	u = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if u != 0 {
		goto aq
	}
	cp = 0
	goto s
E:
	r = d
	s = 0
	t = 121
	goto c
ai:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto ap
	}
	goto E
y:
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 + 1
	H = a3
	I = aj
	goto z
ar:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + 1
as:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= a1 {
		H = T
		I = ai
		goto z
	}
	a2 = a1
	a3 = T
	aj = ai
	goto y
x:
	if G < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c2 = m.G1
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+122481, b)
	a = m.M
	goto E
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW == 2 {
		goto ar
	}
	G = aW
	goto x
at:
	ah = 0
	aX = 121
	if G < ah {
		r = d
		s = ah
		t = aX
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aY = m.G1
	if G == 1 {
		goto au
	}
	aZ = 30144
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + aZ
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aY+59132, b+16)
	a = m.M
	r = d
	s = ah
	t = aX
	goto c
au:
	aZ = 122975
	goto av
aq:
	J = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if J == 0 {
		cp = 1
		goto s
	}
	da = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	db = Fn10961(m, da, 2)
	a = m.M
	if !(0 <= db) {
		K = g
		L = u
		C = J
		N = 121
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		o = u
		j = J
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		o = u
		j = J
		goto g
	}
	ba = g
	bb = u
	bc = J
	goto A
ak:
	df = m.Env.PyObject_SetAttr(m, c, bd, o)
	a = m.M
	bf = df
	goto al
am:
	dj = m.Env.PyObject_SetAttr(m, c, bk, j)
	a = m.M
	bm = dj
	goto an
ao:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dk = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[128])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if br == 0 {
		goto aw
	}
	dm = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	k = dm
ax:
	bs = 122
	if k == 0 {
		f = bs
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bt + 1
ay:
	do = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = do
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	U = m.Env.PyObject_VectorcallMethod(m, dq, b+112, int32(-2147483646), int32(0))
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto m
	}
	al = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		bw = al
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv
az:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if U == 0 {
		f = bs
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	dr = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[129])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bB == 0 {
		goto aA
	}
	dt = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	l = dt
aB:
	bC = 123
	if l == 0 {
		f = bC
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
aC:
	dv = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	V = m.Env.PyObject_VectorcallMethod(m, dx, b+112, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto n
	}
	am = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		bG = am
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF
aD:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if V == 0 {
		f = bC
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	dy = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[131])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bL == 0 {
		goto aE
	}
	dA = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	e = dA
aF:
	if e != 0 {
		goto aG
	}
	f = 124
	goto a
aw:
	dn = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	k = dn
	goto ax
aA:
	du = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	l = du
	goto aB
aE:
	dB = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	e = dB
	goto aF
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dC = m.G36
	dD = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[132])))
	if bM != dC {
		goto aH
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an&1 == 0 {
		goto aI
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		v = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bN + 1
	v = y
I:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	dN = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[131])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dO)+76))
	if bV == 0 {
		goto aJ
	}
	dP = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, c, bU, v)
	a = m.M
	bW = dP
aK:
	bX = 0
	if bX <= bW {
		goto aL
	}
	K = bX
	L = 0
	C = v
	N = 124
	goto l
e:
	if z != 0 {
		v = z
		goto I
	}
	r = e
	s = 0
	t = 124
	goto c
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bO != 0 {
		goto aN
	}
	bR = bQ
aO:
	dM = m.Env.PyLong_FromLong(m, bR+1)
	a = m.M
	z = dM
	goto e
aH:
	dJ = m.G35
	if bM != dJ {
		goto aP
	}
	ea = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dK = m.Env.PyFloat_FromDouble(m, base.F64_add(ea, float64(1)))
	a = m.M
	z = dK
	goto e
aI:
	bO = an & 2
	bP = int32(uint32(an) >> 3)
	if bP == 1 {
		goto aM
	}
	if bP != 2 {
		goto aQ
	}
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cC = d8<<30 | d9
	if bO != 0 {
		goto aR
	}
	cD = cC
aS:
	dE = m.Env.PyLong_FromLongLong(m, cD+1)
	a = m.M
	z = dE
	goto e
aQ:
	dF = m.G36
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	z = dI
	goto e
aR:
	cD = 0 - cC
	goto aS
aP:
	dL = m.Env.PyNumber_InPlaceAdd(m, e, y)
	a = m.M
	z = dL
	goto e
aN:
	bR = 0 - bQ
	goto aO
aJ:
	dQ = m.Env.PyObject_SetAttr(m, c, bU, v)
	a = m.M
	bW = dQ
	goto aK
aL:
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bY {
		goto K
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bZ
	if bZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
aT:
	dR = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[128])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if b2 == 0 {
		goto aU
	}
	dT = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	n = dT
aV:
	ao = 125
	if n != 0 {
		goto aW
	}
	r = c
	s = 0
	t = ao
	goto c
aU:
	dU = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	n = dU
	goto aV
aW:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 1
aX:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	A = m.Env.PyObject_VectorcallMethod(m, dW, b+112, int32(-2147483647), ap)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto o
	}
	aq = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		b6 = aq
		goto aY
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5
aY:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if A == 0 {
		r = c
		s = ap
		t = ao
		goto c
	}
	dX = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[134])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b9 == 0 {
		goto aZ
	}
	dZ = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	B = dZ
a0:
	if B != 0 {
		goto a1
	}
	r = c
	s = A
	t = ao
	goto c
aZ:
	d0 = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	B = d0
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	W = m.Env.PyObject_VectorcallMethod(m, d2, b+112, int32(-2147483645), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto L
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if W == 0 {
		f = 125
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		D = ci
		goto h
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	D = ck
	goto h
aa:
	cu = 122975
	goto ab
}
func Fn11045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, aa, cd, A, ab, P, ac, Q, ad, ce, cf, R, ae, S, af int32
	var B, cg, ch, ci, cj, ck, ag, T, U, ah, cl, ai, aj, V, q, r int32
	var cm, cn, co, cp, ak, cq, al, cr, c, cs, am, ct, cu, h, cv, cw int32
	var cx, cy, an, ao, ap, aq, ar, as, at, cz, au, cA, av, cB, cC, i int32
	var cD, cE, cF, cG, aw, ax, ay, az, cH, aA, cI, aB, cJ, cK, j, aC int32
	var aD, aE, cL, cM, C, aF, W, aG, aH, aI, aJ, aK, aL, aM, aN, cN int32
	var aO, cO, cP, aP, cQ, aQ, cR, aR, cS, cT, f, aS, cU, aT, cV, aU int32
	var cW, cX, s, cY, cZ, D, aV, aW, aX, aY, aZ, a0, a1, a2, c0, a3 int32
	var c1, a4, c2, c3, k, c4, c5, c6, c7, a5, a6, a7, a8, c8, a9, c9 int32
	var ba, da, db, dc, dd, bb, de, bc, df, bd, dg, dh, g, be, di, bf int32
	var dj, bg, dk, dl, t, dm, dn, E, bh, bi, bj, bk, bl, bm, bn, bo int32
	var do, bp, dp, bq, dq, dr, e, br, ds, dt, u, X, bs, bt, bu, du int32
	var dv, dw, dx, dy, dz, dA, dB, bv, bw, dC, v, l, bx, by, dD, bz int32
	var dE, bA, dF, dG, bB, bC, bD, bE, dH, bF, dI, bG, dJ, dK, w, dL int32
	var dM, F, bH, bI, bJ, bK, bL, bM, bN, bO, bP, x, Y, Z, G, bQ int32
	var bR, bS, bT, H, I, bU, bV, o, p, bW, bX, bY, bZ, d, b0, n int32
	var J, b1, b2, K, b3, b4, y, L, dN, dO, dP, N, b5, b6, O, b7 int32
	var b8, b9, z int32
	var dQ, dR, dS, ca, cb int64
	var dT float64
	_, _ = ci, dP
	cc = m.G0
	b = cc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	dQ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto p
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 72778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30144
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, B+122397, b)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	b9 = m.G1
	Fn10781(m, b9+72683, 898, b9+884)
	a = m.M
	z = 0
g:
	m.G0 = b + 80
	return z
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 72778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30144
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, L+122397, b+32)
	a = m.M
	goto e
S:
	y = q + 2
	goto b
T:
	y = q + 3
	goto b
h:
	cq = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[138])))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if am == 0 {
		goto U
	}
	ct = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	h = ct
V:
	if h != 0 {
		goto W
	}
	d = 899
a:
	b0 = m.G1
	Fn10781(m, b0+72683, d, b0+884)
	a = m.M
	n = 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		z = n
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		z = n
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	if b4 != 0 {
		z = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = n
	goto g
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		V = l2
		goto X
	}
	T = l2
	U = b + 56 + l2<<2
	ah = ag
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if cl == 0 {
		y = T
		goto b
	}
	ai = T + 1
	aj = ah + -1
	if aj != 0 {
		T = ai
		U = U + 4
		ah = aj
		goto Y
	}
	V = ai
X:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = V
	r = b + 56 + V<<2
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm == 0 {
		y = q
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cn != 0 {
		goto aa
	}
	y = q + 1
	goto b
P:
	cj = m.G1
	ck = Fn10947(m, l3, ab, b+64, b+56, l2, A, cj+72778)
	a = m.M
	if ck < 0 {
		goto e
	}
	goto r
p:
	if l2 != 2 {
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto h
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	ce = m.G1
	cf = Fn10947(m, l3, ab, b+64, b+56, l2, A, ce+72778)
	a = m.M
	if cf < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
Q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto q
aa:
	co = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if co == 0 {
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cp == 0 {
		goto T
	}
	ak = q + 4
	if ak != 2 {
		q = ak
		r = r + 16
		goto Z
	}
	goto h
U:
	cu = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	h = cu
	goto V
W:
	cv = m.G31
	if h == cv {
		goto s
	}
	cw = m.G30
	if h == cw {
		goto s
	}
	cx = m.G5
	if h != cx {
		goto af
	}
s:
	cy = m.G31
	ao = base.B2i32(h == cy)
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ao == 0 {
		goto ah
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		n = ar
		goto i
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	n = at
	goto i
u:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	d = bY
	goto a
c:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		d = o
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		d = o
		goto a
	}
	bY = o
	bZ = p
	goto u
af:
	an = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= an {
		ao = an
		goto ag
	}
	o = 899
	p = h
	goto c
ah:
	cz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[139])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if av == 0 {
		goto ai
	}
	cB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	i = cB
aj:
	if i != 0 {
		goto ak
	}
	d = 901
	goto a
ai:
	cC = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	i = cC
	goto aj
ak:
	cD = m.G31
	if i == cD {
		goto v
	}
	cE = m.G30
	if i == cE {
		goto v
	}
	cF = m.G5
	if i != cF {
		goto al
	}
v:
	cG = m.G31
	ax = base.B2i32(i == cG)
am:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if ax == 0 {
		goto j
	}
	cH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[139])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aB == 0 {
		goto an
	}
	cJ = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	j = cJ
ao:
	aC = 902
	if j == 0 {
		d = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
ap:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	C = m.Env.PyObject_VectorcallMethod(m, cM, b+64, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto n
	}
	W = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		aH = W
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG
aq:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if C == 0 {
		d = aC
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[141])))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[142])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if aO == 0 {
		goto ar
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, aM)
	a = m.M
	aP = cO
as:
	if 0 <= aP {
		goto at
	}
	d = 903
	goto a
al:
	aw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto am
	}
	o = 901
	p = i
	goto c
y:
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		d = H
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV == 0 {
		bY = H
		bZ = I
		goto u
	}
	d = H
	goto a
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto A
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if x == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if Z == 0 {
		d = Y
		goto a
	}
	H = Y
	I = Z
	goto y
j:
	c0 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[143])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a4 == 0 {
		goto au
	}
	c2 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	k = c2
av:
	if k != 0 {
		goto aw
	}
	d = 905
	goto a
an:
	cK = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	j = cK
	goto ao
ar:
	cP = m.Env.PyObject_SetAttr(m, c, aN, aM)
	a = m.M
	aP = cP
	goto as
at:
	cQ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[144])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aR == 0 {
		goto ax
	}
	cS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	f = cS
ay:
	if f != 0 {
		goto az
	}
	d = 904
	goto a
ax:
	cT = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	f = cT
	goto ay
az:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
aA:
	cU = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[145])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aU == 0 {
		goto aB
	}
	cW = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	s = cW
aC:
	if s != 0 {
		goto aD
	}
	x = f
	Y = 904
	Z = 0
	G = f
	goto z
aB:
	cX = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	s = cX
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	D = m.Env.PyObject_VectorcallMethod(m, cZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if D == 0 {
		d = 904
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto j
au:
	c3 = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	k = c3
	goto av
aw:
	c4 = m.G31
	if k == c4 {
		goto E
	}
	c5 = m.G30
	if k == c5 {
		goto E
	}
	c6 = m.G5
	if k != c6 {
		goto aE
	}
E:
	c7 = m.G31
	a6 = base.B2i32(k == c7)
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if a6 != 0 {
		goto k
	}
	c8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[143])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if ba == 0 {
		goto aG
	}
	da = m.G31
	db = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, a9, da)
	a = m.M
	bb = db
aH:
	if 0 <= bb {
		goto aI
	}
	d = 906
	goto a
aE:
	a5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto aF
	}
	o = 905
	p = k
	goto c
k:
	do = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[138])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bq == 0 {
		goto aJ
	}
	dq = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	e = dq
aK:
	if e != 0 {
		goto aL
	}
	d = 908
	goto a
aG:
	dc = m.G31
	dd = m.Env.PyObject_SetAttr(m, c, a9, dc)
	a = m.M
	bb = dd
	goto aH
aI:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[144])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aM
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	g = dg
aN:
	if g != 0 {
		goto aO
	}
	d = 907
	goto a
aM:
	dh = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	g = dh
	goto aN
aO:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be + 1
aP:
	di = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[145])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bg == 0 {
		goto aQ
	}
	dk = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	t = dk
aR:
	if t != 0 {
		goto aS
	}
	x = 0
	Y = 907
	Z = g
	G = g
	goto z
aQ:
	dl = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	t = dl
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	E = m.Env.PyObject_VectorcallMethod(m, dn, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if E == 0 {
		d = 907
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto k
aJ:
	dr = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	e = dr
	goto aK
aL:
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = m.G36
	dt = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[132])))
	if br != ds {
		goto aT
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X&1 == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		l = u
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bs + 1
	l = u
J:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[138])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bA == 0 {
		goto aV
	}
	dF = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, l)
	a = m.M
	bB = dF
aW:
	if 0 <= bB {
		goto aX
	}
	H = 908
	I = l
	goto y
d:
	if v != 0 {
		l = v
		goto J
	}
	o = 908
	p = e
	goto c
aY:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bt != 0 {
		goto aZ
	}
	bw = bv
a0:
	dC = m.Env.PyLong_FromLong(m, bw+1)
	a = m.M
	v = dC
	goto d
aT:
	dz = m.G35
	if br != dz {
		goto a1
	}
	dT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dA = m.Env.PyFloat_FromDouble(m, base.F64_add(dT, float64(1)))
	a = m.M
	v = dA
	goto d
aU:
	bt = X & 2
	bu = int32(uint32(X) >> 3)
	if bu == 1 {
		goto aY
	}
	if bu != 2 {
		goto a2
	}
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ca = dR<<30 | dS
	if bt != 0 {
		goto a3
	}
	cb = ca
a4:
	du = m.Env.PyLong_FromLongLong(m, cb+1)
	a = m.M
	v = du
	goto d
a2:
	dv = m.G36
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, e, u)
	a = m.M
	v = dy
	goto d
a3:
	cb = 0 - ca
	goto a4
a1:
	dB = m.Env.PyNumber_InPlaceAdd(m, e, u)
	a = m.M
	v = dB
	goto d
aZ:
	bw = 0 - bv
	goto a0
aV:
	dG = m.Env.PyObject_SetAttr(m, c, bz, l)
	a = m.M
	bB = dG
	goto aW
aX:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
a5:
	dH = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[148])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bG == 0 {
		goto a6
	}
	dJ = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	w = dJ
a7:
	if w != 0 {
		goto a8
	}
	o = 909
	p = c
	goto c
a6:
	dK = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	w = dK
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483645), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if F == 0 {
		d = 909
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		n = bN
		goto i
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	n = bP
	goto i
}
func Fn12654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, cQ, b, aK, an, ao, aL, ap, aM, aq, aN, ar, cR, cS, aO, cT int32
	var Q, aP, R, cU, as, cV, S, aQ, at, au, aR, av, aS, cW, T, aT int32
	var D, cX, aU, aV, cY, cZ, c0, A, d, E, c1, U, V, aw, ax, aW int32
	var aX, aY, ay, c2, aZ, c3, c4, a0, a1, c5, c6, h, a2, c7, az, c8 int32
	var F, a3, a4, c9, da, db, a5, i, dc, a6, dd, a7, de, df, r, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, dg, bh, dh, bi, di, dj, f, bj int32
	var bk, bl, dk, dl, g, bm, aA, bn, bo, bp, dm, dn, do, dp, bq, br int32
	var dq, bs, dr, bt, ds, dt, c, bu, bv, aB, e, bw, bx, du, dv, dw int32
	var by, dx, dy, dz, aC, dA, dB, dC, dD, bz, dE, bA, dF, dG, s, bB int32
	var dH, dI, dJ, bC, bD, dK, dL, W, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var aD, bM, bN, bO, bP, dM, aE, dN, G, bQ, bR, dO, dP, dQ, bS, j int32
	var dR, bT, dS, bU, dT, dU, k, bV, bW, dV, dW, aF, aG, bX, bY, bZ int32
	var b0, t, b1, B, b2, dX, b3, dY, u, b4, X, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, dZ, d0, Y, cj, ck, cl, cm int32
	var cn, co, cp, aH, aI, aJ, cq, H, I, J, K, L, Z, aa, ab, ac int32
	var ad, ae, cr, cs, v, w, x, y, z, ct, cu, o, p, q, N, cv int32
	var cw, cx, cy, cz, cA, l, cB, C, n, af, cC, cD, ag, cE, cF, ah int32
	var cG, cH, cI, ai, d1, d2, d3, aj, cJ, cK, ak, cL, cM, al, cN, cO int32
	var cP, O, P int32
	var d4, d5 int64
	_, _, _ = cX, c0, d3
	am = 0
	cQ = m.G0
	b = cQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d5
	if l3 == am {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto j
	}
	if an == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 34434
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30144
	cX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aU = D + 6181
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto ad
	}
	aV = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, D+122397, b)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cM
	if cM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cP = m.G1
	Fn12445(m, cP+34349, 600, cP+854)
	a = m.M
	O = 0
	P = b
g:
	m.G0 = P + 112
	return O
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cK
	if cK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 34434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 30144
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+122397, b+32)
	a = m.M
	goto j
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c1 = m.G67
	U = *(*int32)(unsafe.Add(a, uint32(E)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c1)))
	if U == V {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(U)+172))
	if aw != 0 {
		goto af
	}
	ax = U
ag:
	if ax == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if aW != V {
		ax = aW
		goto ag
	}
m:
	c4 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[152])))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if a1 == 0 {
		goto ai
	}
	c5 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, E, a0)
	a = m.M
	h = c5
aj:
	if h != 0 {
		goto ak
	}
	l = 602
a:
	cB = m.G1
	Fn12445(m, cB+34349, l, cB+854)
	a = m.M
	C = 0
	n = b
B:
	af = *(*int32)(unsafe.Add(a, uint32(n)+64))
	if af == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if ag == 0 {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto o
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cF
	if cF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if ah == 0 {
		O = C
		P = n
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		O = C
		P = n
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		O = C
		P = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = C
	P = n
	goto g
w:
	switch l2 + -2 {
	case 0:
		at = am
		goto C
	case 1:
		goto al
	default:
		goto aa
	}
x:
	ar = 0
	cR = m.G1
	cS = Fn12564(m, l3, l1+l2<<2, b+80, ar, b+64, l2, an, cR+34434, ar)
	a = m.M
	if cS < ar {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		R = aO
		goto am
	}
	cT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[153])))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = Q
am:
	if 1 < uint32(l2) {
		A = R
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cU == 0 {
		cI = l2
		goto A
	}
	as = l2 + 1
	if as == 2 {
		A = R
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+64+as<<2)))
	if cV == 0 {
		cI = as
		goto A
	}
	A = R
	goto c
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	goto x
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	goto y
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto z
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aR + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	if at != 0 {
		A = at
		goto c
	}
	cW = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[153])))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	A = T
	goto c
al:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	at = S
	goto C
ab:
	aU = D + 7131
	goto ac
ad:
	aV = 2
	goto ae
d:
	if o == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	l = N
	goto a
h:
	if v == 0 {
		o = w
		p = x
		q = y
		N = z
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		o = w
		p = x
		q = y
		N = z
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		o = w
		p = x
		q = y
		N = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = w
	p = x
	q = y
	N = z
	goto d
D:
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		v = Z
		w = ab
		x = ac
		y = ad
		z = ae
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		v = Z
		w = ab
		x = ac
		y = ad
		z = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	v = Z
	w = ab
	x = ac
	y = ad
	z = ae
	goto h
e:
	Z = H
	aa = I
	ab = J
	ac = 0
	ad = K
	ae = L
	goto D
s:
	cq = 0
	H = aH
	I = aI
	J = cq
	K = cq
	L = aJ
	goto e
E:
	aH = 0
	aI = h
	aJ = 602
	goto s
b:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	Y = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if Y != 0 {
		goto aw
	}
	l = 612
	goto a
G:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto b
H:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if bM == 0 {
		goto b
	}
	bP = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[155])))
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[156])))
	dN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aE, dN)
	a = m.M
	if G == 0 {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		j = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ + 1
	j = G
J:
	dR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[157])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bU == 0 {
		goto ay
	}
	dT = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, bT)
	a = m.M
	k = dT
az:
	if k != 0 {
		goto aA
	}
	aH = 0
	aI = j
	aJ = 604
	goto s
i:
	dq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[158])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bt == 0 {
		goto aB
	}
	ds = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, d, bs)
	a = m.M
	c = ds
aC:
	bu = 606
	if c == 0 {
		l = bu
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aD:
	aB = 607
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aE
	}
	bw = 0
	H = bw
	I = c
	J = bw
	K = c
	L = aB
	goto e
ah:
	c3 = m.G14
	if V != c3 {
		goto i
	}
	goto m
af:
	aX = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if aX < 1 {
		goto i
	}
	aY = aX
	ay = aw + 16
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c2 == V {
		goto m
	}
	aZ = aY + -1
	if aZ == 0 {
		goto i
	}
	aY = aZ
	ay = ay + 4
	goto aF
ai:
	c6 = m.Env.PyObject_GetAttr(m, E, a0)
	a = m.M
	h = c6
	goto aj
ak:
	a2 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[155])))
	az = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[152])))
	c8 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c7, az, c8)
	a = m.M
	if F == 0 {
		goto aG
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		i = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	i = F
K:
	dc = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[159])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if a7 == 0 {
		goto aH
	}
	de = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	r = de
aI:
	a8 = 602
	if r == 0 {
		aH = i
		aI = h
		aJ = a8
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto L
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bb = 0
	bc = Fn12584(m, h, r)
	a = m.M
	if bb <= bc {
		goto aJ
	}
	H = 0
	I = h
	J = r
	K = bb
	L = a8
	goto e
aG:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto aK
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, a4, da)
	a = m.M
	if db == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	a5 = Fn12448(m, az)
	a = m.M
	if a5 == 0 {
		goto E
	}
	i = a5
	goto K
aH:
	df = m.Env.PyObject_GetAttr(m, i, a6)
	a = m.M
	r = df
	goto aI
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if bc == 0 {
		goto i
	}
	dg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[158])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bi == 0 {
		goto aL
	}
	di = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	f = di
aM:
	bj = 603
	if f == 0 {
		l = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + 1
aN:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	g = m.Env.PyObject_VectorcallMethod(m, dl, b+80, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto t
	}
	aA = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		bo = aA
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn
aO:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if g == 0 {
		l = bj
		goto a
	}
	dm = m.G31
	if g == dm {
		goto O
	}
	dn = m.G30
	if g == dn {
		goto O
	}
	do = m.G5
	if g != do {
		goto aP
	}
O:
	dp = m.G31
	bM = base.B2i32(g == dp)
	goto H
aL:
	dj = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	f = dj
	goto aM
aP:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bq <= br {
		bM = br
		goto H
	}
	o = g
	p = 0
	q = bq
	N = 603
	goto d
aB:
	dt = m.Env.PyObject_GetAttr(m, d, bs)
	a = m.M
	c = dt
	goto aC
aE:
	bx = 0
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[161])))
	dw = m.Env.PyDict_SetItem(m, e, dv, A)
	a = m.M
	if dw < bx {
		aD = bx
		goto u
	}
	by = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[162])))
	dz = m.Env.PyDict_SetItem(m, e, dy, E)
	a = m.M
	if dz < by {
		aD = by
		goto u
	}
	aC = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[163])))
	dC = m.Env.PyDict_SetItem(m, e, dB, d)
	a = m.M
	if dC < aC {
		aD = aC
		goto u
	}
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[164])))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bA == 0 {
		goto aQ
	}
	dF = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	s = dF
aR:
	if s != 0 {
		goto aS
	}
	H = e
	I = c
	J = aC
	K = c
	L = 610
	goto e
u:
	H = e
	I = c
	J = aD
	K = c
	L = aB
	goto e
aQ:
	dG = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	s = dG
	goto aR
aS:
	bB = 0
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[165])))
	dJ = m.Env.PyDict_SetItem(m, e, dI, s)
	a = m.M
	if !(bB <= dJ) {
		Z = e
		aa = c
		ab = bB
		ac = s
		ad = c
		ae = aB
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	W = m.Env.PyObject_VectorcallMethod(m, dL, b+80, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if W == 0 {
		l = bu
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto b
	}
	ch = W
	goto G
ax:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto T
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bR, dP)
	a = m.M
	if dQ != 0 {
		goto aT
	}
	l = 604
	goto a
T:
	bS = Fn12448(m, aE)
	a = m.M
	if bS != 0 {
		j = bS
		goto J
	}
	l = 604
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
ay:
	dU = m.Env.PyObject_GetAttr(m, j, bT)
	a = m.M
	k = dU
	goto az
aA:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = m.G43
	if dV == dW {
		goto aU
	}
	t = 0
	b1 = b + 80 | 4
	B = k
	b2 = -2147483645
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	dX = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	b3 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY
	u = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[168])))
	if u == 0 {
		cc = t
		cd = B
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b4 + 1
aX:
	X = m.Env.PyObject_Vectorcall(m, B, b1, b2, u)
	a = m.M
	if t == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto V
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if X != 0 {
		goto aY
	}
	cb = 0
	cc = cb
	cd = cb
aW:
	ce = 0
	v = cc
	w = ce
	x = ce
	y = cd
	z = 604
	goto h
aU:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bX {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bX + 1
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bY {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bY + 1
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	t = aG
	b1 = b + 80
	B = aF
	b2 = 4
	goto aV
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto b
	}
	ch = X
	goto G
aw:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		C = cn
		n = b
		goto B
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	C = cp
	n = b
	goto B
}
func Fn12785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, b, aK, cZ, as, at, aL, c0, c1, aM, c2, aN, c3, aO, au, c4 int32
	var U, c5, c6, c7, V, aP, aQ, av, aR, c8, aS, c9, aT, aw, s, aU int32
	var aV, da, ax, db, C, aW, W, dc, dd, de, X, aX, aY, aZ, a0, df int32
	var dg, dh, a1, n, di, dj, ay, az, a2, a3, a4, a5, x, D, a6, a7 int32
	var c, a8, a9, ba, bb, aA, bc, bd, dk, be, dl, dm, aB, y, bf, bg int32
	var bh, bi, dn, z, bj, bk, bl, bm, do, bn, dp, bo, bp, dq, bq, dr int32
	var br, ds, d, bs, bt, dt, aC, du, E, bu, bv, dv, dw, dx, bw, A int32
	var dy, dz, k, bx, by, bz, bA, aD, bB, bC, bD, dA, aE, dB, F, bE int32
	var bF, dC, dD, dE, bG, o, dF, bH, dG, bI, dH, dI, p, bJ, bK, bL int32
	var dJ, dK, aF, aG, bM, bN, bO, bP, t, q, bQ, bR, dL, dM, u, bS int32
	var l, bT, bU, bV, bW, bX, bY, dN, dO, dP, e, bZ, dQ, dR, b0, dS int32
	var dT, dU, Y, dV, v, dW, b1, Z, dX, dY, dZ, b2, r, b3, b4, b5 int32
	var d0, d1, d2, b6, B, b7, b8, d3, d4, b9, d5, w, ca, d6, d7, aa int32
	var cb, cc, cd, ce, cf, cg, ch, ci, ab, cj, ac, ck, d8, cl, cm, G int32
	var cn, co, cp, cq, aH, aI, ad, ae, af, ag, ah, cr, cs, ai, aj, ak int32
	var al, aJ, ct, H, am, an, I, ao, cu, cv, J, K, L, N, O, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, f, g int32
	var h, i, j, cL, P, ap, Q, R, S, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, aq, cU, cV, ar, cW, cX, T int32
	var d9 int64
	_, _ = c7, de
	cY = m.G0
	b = cY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aK = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	d9 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	if l3 == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto e
	}
	if as == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 82488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 122975
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, W+122397, b)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	aZ = m.G1
	Fn12714(m, aZ+82481, 167, aZ+2921)
	a = m.M
	T = 0
c:
	m.G0 = b + 96
	return T
v:
	if P == 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	if R == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	if Q == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto w
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV
	if cV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		T = S
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cW {
		T = S
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cX
	if cX != 0 {
		T = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	T = S
	goto c
a:
	cL = m.G1
	Fn12714(m, cL+82481, j, cL+2921)
	a = m.M
	P = f
	ap = g
	Q = h
	R = i
	S = 0
	goto v
x:
	cK = 0
	f = cK
	g = s
	h = cJ
	i = cK
	j = 180
	goto a
y:
	cJ = 0
	goto x
k:
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dj = m.G43
	if di == dj {
		goto af
	}
	x = 0
	D = n
	a6 = b + 68
	a7 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	c = Fn12713(m, D, a6, a7)
	a = m.M
	if x == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aA = 0
	if c == aA {
		cJ = aA
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	dk = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < be {
		goto ah
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = be + 1
ah:
	dm = m.G5
	aB = 183
	y = m.Env.PyLong_FromLong(m, int32(43))
	a = m.M
	if y != 0 {
		goto ai
	}
	f = dm
	g = c
	h = aA
	i = 0
	j = aB
	goto a
aj:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ak
	}
	df = m.G11
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, a0, dg)
	a = m.M
	if dh == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a1 = Fn12720(m, ax)
	a = m.M
	if a1 == 0 {
		goto y
	}
	n = a1
	goto k
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
al:
	aV = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[171])))
	ax = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[172])))
	db = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, da, ax, db)
	a = m.M
	if C == 0 {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		n = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
	n = C
	goto k
t:
	if l2 != 1 {
		goto ae
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	c8 = m.G30
	aS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aS {
		goto an
	}
	c9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c9))) = aS + 1
an:
	aT = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aw = aT
	goto m
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto b
u:
	c0 = m.G1
	c1 = Fn12760(m, l3, l1+l2<<2, b+64, b+56, l2, as, c0+82488)
	a = m.M
	if c1 < 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM != 0 {
		au = aM
		goto ao
	}
	c2 = m.G30
	aN = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aN {
		goto ap
	}
	c3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c3))) = aN + 1
ap:
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	au = aO
ao:
	if l2 != 0 {
		aw = au
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c4 != 0 {
		aw = au
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 82488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 122975
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, U+122397, b+32)
	a = m.M
	goto e
ad:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	goto u
af:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a2 + 1
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	x = az
	D = ay
	a6 = b + 64
	a7 = 2
	goto ag
ai:
	bf = 0
	bg = m.Env.PySequence_Contains(m, c, y)
	a = m.M
	if bg < bf {
		ac = y
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if bg != 1 {
		goto at
	}
	bn = 43
au:
	dp = m.G5
	bo = m.Env.PyLong_FromLong(m, bn)
	a = m.M
	if bo != 0 {
		goto av
	}
	bp = 0
	f = dp
	g = c
	h = bp
	i = bp
	j = 184
	goto a
aw:
	f = d
	g = am
	h = 0
	i = an
	j = ao
	goto a
E:
	f = cE
	g = cF
	h = cG
	i = cH
	j = cI
	goto a
F:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	cE = cy
	cF = cA
	cG = cB
	cH = cC
	cI = cD
	goto E
n:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		cE = d
		cF = K
		cG = L
		cH = N
		cI = O
		goto E
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	if cx != 0 {
		f = d
		g = K
		h = L
		i = N
		j = O
		goto a
	}
	cy = d
	cz = J
	cA = K
	cB = L
	cC = N
	cD = O
	goto F
o:
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if H == 0 {
		goto aw
	}
	J = H
	K = am
	L = H
	N = an
	O = ao
	goto n
H:
	ct = 0
	H = ct
	am = c
	an = ct
	I = c
	ao = 186
	goto o
p:
	f = d
	g = k
	h = aJ
	i = 0
	j = 187
	goto a
d:
	J = ai
	K = k
	L = aj
	N = ak
	O = al
	goto n
I:
	ai = e
	aj = e
	ak = l
	al = 190
	goto d
J:
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		ai = ad
		aj = af
		ak = ag
		al = ah
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		ai = ad
		aj = af
		ak = ag
		al = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ai = ad
	aj = af
	ak = ag
	al = ah
	goto d
K:
	P = d
	ap = k
	Q = ab
	R = l
	S = l
	goto v
q:
	H = e
	am = k
	an = l
	I = aH
	ao = aI
	goto o
ax:
	aH = B
	aI = 190
	goto q
ay:
	co = 0
	cp = 187
	if q != 0 {
		ad = t
		ae = q
		af = co
		ag = co
		ah = cp
		goto J
	}
	cq = 0
	J = t
	K = k
	L = cq
	N = cq
	O = cp
	goto n
C:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	d8 = m.G5
	if ck <= 1073741823 {
		goto az
	}
	f = d8
	g = c
	h = bf
	i = 0
	j = aB
	goto a
L:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aA:
	bt = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[171])))
	aC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[173])))
	du = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aC, du)
	a = m.M
	if E == 0 {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		A = E
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bu + 1
	A = E
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	aD = 0
	if k != 0 {
		goto aC
	}
	f = d
	g = c
	h = aD
	i = 0
	j = 186
	goto a
at:
	dn = m.G5
	z = m.Env.PyLong_FromLong(m, int32(47))
	a = m.M
	if z == 0 {
		bj = 0
		f = dn
		g = c
		h = bj
		i = bj
		j = aB
		goto a
	}
	bk = m.Env.PySequence_Contains(m, c, z)
	a = m.M
	if bk < 0 {
		ac = z
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	do = m.G5
	if bk != 1 {
		d = do
		goto L
	}
	bn = 47
	goto au
av:
	dq = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bq {
		goto Q
	}
	dr = m.G5
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = br
	if br != 0 {
		goto Q
	}
	ds = m.G5
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
Q:
	d = bo
	goto L
aB:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aD
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bv, dw)
	a = m.M
	if dx == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bw = Fn12720(m, aC)
	a = m.M
	if bw == 0 {
		goto H
	}
	A = bw
	goto M
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bD = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[171])))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[175])))
	dB = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aE, dB)
	a = m.M
	if F == 0 {
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		o = F
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bE + 1
	o = F
S:
	dF = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[176])))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bI == 0 {
		goto aF
	}
	dH = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, o, bH)
	a = m.M
	p = dH
aG:
	if p != 0 {
		goto aH
	}
	bJ = 0
	H = bJ
	am = k
	an = bJ
	I = o
	ao = 187
	goto o
aE:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aI
	}
	dC = m.G11
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bF, dD)
	a = m.M
	if dE == 0 {
		aJ = aD
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bG = Fn12720(m, aE)
	a = m.M
	if bG == 0 {
		aJ = aD
		goto p
	}
	o = bG
	goto S
aF:
	dI = m.Env.PyObject_GetAttr(m, o, bH)
	a = m.M
	p = dI
	goto aG
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dK = m.G43
	if dJ == dK {
		goto aJ
	}
	t = p
	q = 0
	bQ = b + 64 | 4
	bR = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	dL = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	dM = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[177])))
	if u == 0 {
		goto ay
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bS + 1
aL:
	l = m.Env.PyObject_Vectorcall(m, t, bQ, bR, u)
	a = m.M
	if q == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		goto r
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if l != 0 {
		goto aM
	}
	aJ = 0
	goto p
aJ:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bM + 1
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto W
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	t = aF
	q = aG
	bQ = b + 64
	bR = 2
	goto aK
aM:
	dN = m.G5
	if d != dN {
		goto aP
	}
	ab = 0
s:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cj + 1
	goto K
aP:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[178])))
	e = Fn12704(m, dP)
	a = m.M
	if e == 0 {
		f = d
		g = k
		h = 0
		i = l
		j = 189
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
aQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+87)))
	if dR&1 == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(b0) {
		goto aS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = dS * (1 - b0&3)
X:
	if Y != -1 {
		goto aT
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV != 0 {
		goto I
	}
aT:
	v = m.Env.PyUnicode_FromOrdinal(m, Y)
	a = m.M
	if v == 0 {
		goto I
	}
	dW = m.G1
	b1 = 190
	Z = m.Env.PyObject_ASCII(m, v)
	a = m.M
	if Z == 0 {
		aH = v
		aI = b1
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[179])))
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dZ = m.G17
	if dY == dZ {
		r = Z
		goto aU
	}
	b2 = Fn12775(m, Z, dX)
	a = m.M
	if b2 == 0 {
		aH = v
		aI = b1
		goto q
	}
	r = b2
aU:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	b5 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	B = Fn12780(m, b+84, 3, d2+86, b6<<25>>31+int32(uint32(b6)>>2)&7)
	a = m.M
	if B != 0 {
		goto aV
	}
	ad = e
	ae = r
	af = e
	ag = l
	ah = 190
	goto J
aR:
	dU = Fn12779(m, d)
	a = m.M
	Y = dU
	goto X
aS:
	dT = m.Env.PyLong_AsLong(m, d)
	a = m.M
	Y = dT
	goto X
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto Z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d3 = m.G87
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	b9 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d5
	w = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[183])))
	if w == 0 {
		goto ax
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ca + 1
aW:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[184])))
	aa = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483645), w)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if aa == 0 {
		f = d
		g = k
		h = e
		i = l
		j = 190
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		ab = e
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		ab = e
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = e
	goto s
az:
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	cm = m.G5
	G = 0
	cn = 183
	if cl == G {
		cy = cm
		cz = ac
		cA = c
		cB = G
		cC = G
		cD = cn
		goto F
	}
	f = cm
	g = c
	h = G
	i = G
	j = cn
	goto a
}
func Fn13491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, b, aA, cp, I, aB, ag, aC, ah, aD, ai, cq, cr, aj, aE, ak int32
	var aF, J, cs, ct, cu, al, cv, cw, aG, am, an, aH, cx, aI, aJ, ao int32
	var w, x, cy, cz, cA, cB, aK, cC, aL, K, c, cD, aM, cE, cF, d int32
	var cG, cH, cI, cJ, aN, aO, cK, aP, cL, aQ, cM, cN, k, aR, cO, cP int32
	var cQ, cR, aS, aT, aU, aV, aW, cS, aX, cT, aY, cU, cV, l, cW, cX int32
	var cY, cZ, aZ, a0, a1, a2, a3, c0, a4, c1, a5, c2, c3, p, c4, a6 int32
	var c5, a7, c6, c7, f, L, a8, a9, ap, c8, ba, bb, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, N, dk, aq, O, bc, h, dl, bd, dm int32
	var be, dn, do, g, ar, dp, bf, bg, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, P, dB, as, Q, bh, o, dC, dD, bi, dE, dF, at, bj int32
	var bk, bl, bm, R, bn, bo, bp, bq, br, bs, dG, bt, dH, bu, dI, dJ int32
	var q, dK, bv, dL, bw, dM, dN, e, bx, by, dO, dP, dQ, dR, bz, bA int32
	var bB, u, bC, dS, bD, dT, bE, dU, dV, r, y, au, s, bF, bG, bH int32
	var t, v, dW, dX, dY, bI, bJ, bK, S, av, dZ, d0, d1, bL, bM, d2 int32
	var d3, n, bN, bO, bP, bQ, d4, d5, T, bR, aw, bS, bT, bU, bV, bW int32
	var d6, bX, d7, bY, d8, d9, bZ, b0, b1, b2, b3, U, b4, b5, z, A int32
	var B, V, ax, ay, az, b6, b7, W, X, Y, b8, b9, C, D, Z, aa int32
	var ca, cb, i, j, cc, E, F, cd, ce, ab, cf, cg, ac, ch, ci, G int32
	var ad, ea, eb, ec, ae, cj, ck, af, cl, cm, cn, H int32
	var ed int64
	_, _ = cu, ec
	co = m.G0
	b = co - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
	ed = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	if l3 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto r
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 30144
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, J+122397, b)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	cn = m.G1
	Fn13446(m, cn+102369, 41, cn+2762)
	a = m.M
	H = 0
h:
	m.G0 = b + 96
	return H
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 30144
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ad+122397, b+32)
	a = m.M
	goto f
X:
	G = w + 2
	goto c
Y:
	G = w + 3
	goto c
i:
	cC = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[187])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aM == 0 {
		goto Z
	}
	cE = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	d = cE
aa:
	if d != 0 {
		goto ab
	}
	i = 0
	j = 42
a:
	cc = m.G1
	Fn13446(m, cc+102369, j, cc+2762)
	a = m.M
	E = i
	F = 0
ac:
	if E == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		H = F
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		H = F
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		H = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	H = F
	goto h
t:
	aG = (2 - l2) & 3
	if aG == 0 {
		ao = l2
		goto ad
	}
	am = l2
	an = b + 56 + l2<<2
	aH = aG
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if cx == 0 {
		G = am
		goto c
	}
	aI = am + 1
	aJ = aH + -1
	if aJ != 0 {
		am = aI
		an = an + 4
		aH = aJ
		goto ae
	}
	ao = aI
ad:
	if uint32(l2+1) < 3 {
		goto i
	}
	w = ao
	x = b + 56 + ao<<2
af:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if cy == 0 {
		G = w
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cz != 0 {
		goto ag
	}
	G = w + 1
	goto c
U:
	al = 0
	cv = m.G1
	cw = Fn13492(m, l3, aB, b+80, al, b+56, l2, I, cv+102489, al)
	a = m.M
	if cw < al {
		goto f
	}
	goto t
r:
	if l2 != 2 {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto i
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = 0
	cq = m.G1
	cr = Fn13492(m, l3, aB, b+80, ai, b+56, l2, I, cq+102489, ai)
	a = m.M
	if cr < ai {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto t
V:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto s
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cA == 0 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cB == 0 {
		goto Y
	}
	aK = w + 4
	if aK != 2 {
		w = aK
		x = x + 16
		goto af
	}
	goto i
Z:
	cF = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	d = cF
	goto aa
ab:
	cG = m.G31
	if d == cG {
		goto u
	}
	cH = m.G30
	if d == cH {
		goto u
	}
	cI = m.G5
	if d != cI {
		goto al
	}
u:
	cJ = m.G31
	aO = base.B2i32(d == cJ)
am:
	if aO == 0 {
		goto an
	}
	t = d
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto ao
	}
	dW = m.G1
	dX = m.G6
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetString(m, dY, dW+54429)
	a = m.M
	U = 48
n:
	i = t
	j = U
	goto a
al:
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto am
	}
	i = d
	j = 43
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		i = d
		j = aa
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		i = d
		j = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	i = d
	j = aa
	goto a
j:
	if C == 0 {
		i = d
		j = D
		goto a
	}
	Z = C
	aa = D
	goto v
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		C = W
		D = X
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	if b9 != 0 {
		C = W
		D = X
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = W
	D = X
	goto j
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if az == 0 {
		C = ax
		D = ay
		goto j
	}
	W = ax
	X = ay
	Y = az
	goto w
e:
	V = z
	ax = A
	ay = B
	az = 0
	goto x
z:
	z = b4
	A = b5
	B = 44
	goto e
an:
	cK = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[188])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aQ == 0 {
		goto ap
	}
	cM = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	k = cM
aq:
	aR = 44
	if k == 0 {
		i = d
		j = aR
		goto a
	}
	cO = m.G31
	if k == cO {
		goto A
	}
	cP = m.G30
	if k == cP {
		goto A
	}
	cQ = m.G5
	if k != cQ {
		goto ar
	}
A:
	cR = m.G31
	aU = base.B2i32(k == cR)
as:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aU == 0 {
		goto C
	}
	cS = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[189])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aY == 0 {
		goto at
	}
	cU = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	l = cU
au:
	if l == 0 {
		i = d
		j = aR
		goto a
	}
	cW = m.G31
	if l == cW {
		goto D
	}
	cX = m.G30
	if l == cX {
		goto D
	}
	cY = m.G5
	if l != cY {
		goto av
	}
D:
	cZ = m.G31
	a1 = base.B2i32(l == cZ)
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if a1 == 0 {
		goto C
	}
	c0 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[188])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a5 == 0 {
		goto ax
	}
	c2 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	p = c2
ay:
	if p != 0 {
		goto az
	}
	i = d
	j = 45
	goto a
ap:
	cN = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	k = cN
	goto aq
ar:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aT < aS {
		b4 = k
		b5 = aS
		goto z
	}
	aU = aT
	goto as
F:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = bH
	goto d
C:
	dG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[188])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bu == 0 {
		goto aA
	}
	dI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	q = dI
aB:
	if q != 0 {
		goto aC
	}
	i = d
	j = 47
	goto a
at:
	cV = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	l = cV
	goto au
av:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if a0 < aZ {
		b4 = l
		b5 = aZ
		goto z
	}
	a1 = a0
	goto aw
ax:
	c3 = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	p = c3
	goto ay
az:
	c4 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[190])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a7 == 0 {
		goto aD
	}
	c6 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	f = c6
aE:
	L = 45
	if f != 0 {
		goto aF
	}
	z = p
	A = 0
	B = L
	goto e
aD:
	c7 = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	f = c7
	goto aE
aF:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c8 = m.G17
	if ap != c8 {
		goto aG
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba <= 1073741823 {
		goto aH
	}
	h = f
o:
	dl = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[189])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if be == 0 {
		goto aI
	}
	dn = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	g = dn
aJ:
	if g != 0 {
		goto aK
	}
	z = h
	A = 0
	B = L
	goto e
H:
	if 1073741823 < aq {
		h = O
		goto o
	}
	bc = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		h = O
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = O
	goto o
aG:
	c9 = m.G36
	if ap != c9 {
		goto aL
	}
	da = m.G36
	db = *(*int32)(unsafe.Add(a, uint32(da)+44))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	N = dc
I:
	if N != 0 {
		goto aM
	}
	W = 0
	X = 45
	Y = f
	goto w
aH:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	aq = bb
	O = f
	goto H
aL:
	dd = m.G35
	if ap == dd {
		de = m.G35
		df = *(*int32)(unsafe.Add(a, uint32(de)+44))
		dg = m.T0[df].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		N = dg
		goto I
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[191])))
	dj = m.Env.PyObject_Format(m, f, di)
	a = m.M
	N = dj
	goto I
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = dk
	O = N
	goto H
aI:
	do = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	g = do
	goto aJ
aK:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = m.G17
	if ar != dp {
		goto aN
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf <= 1073741823 {
		goto aO
	}
	o = g
p:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	dE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = 2
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bk = 25
	bl = 31
	bm = 7
	R = Fn13493(m, b+80, 3, dE+dF+at, bj<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bj)>>(uint(at)%32))&bm|(bi<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(bi)>>(uint(at)%32))&bm))
	a = m.M
	if R != 0 {
		goto aP
	}
	z = h
	A = o
	B = L
	goto e
J:
	if 1073741823 < as {
		o = Q
		goto p
	}
	bh = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		o = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = Q
	goto p
aN:
	dq = m.G36
	if ar != dq {
		goto aQ
	}
	dr = m.G36
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+44))
	dt = m.T0[ds].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = dt
K:
	if P != 0 {
		goto aR
	}
	V = h
	ax = 0
	ay = L
	az = g
	goto x
aO:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	as = bg
	Q = g
	goto J
aQ:
	du = m.G35
	if ar == du {
		dv = m.G35
		dw = *(*int32)(unsafe.Add(a, uint32(dv)+44))
		dx = m.T0[dw].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = dx
		goto K
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[191])))
	dA = m.Env.PyObject_Format(m, g, dz)
	a = m.M
	P = dA
	goto K
aR:
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	as = dB
	Q = P
	goto J
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		t = R
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs == 0 {
		bH = R
		goto F
	}
	t = R
	goto d
aA:
	dJ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	q = dJ
	goto aB
aC:
	dK = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[190])))
	dL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bw == 0 {
		goto aS
	}
	dM = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	e = dM
aT:
	if e != 0 {
		goto aU
	}
	Z = q
	aa = 47
	goto v
aS:
	dN = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	e = dN
	goto aT
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	dO = m.G31
	if e == dO {
		goto O
	}
	dP = m.G30
	if e == dP {
		goto O
	}
	dQ = m.G5
	if e != dQ {
		goto aV
	}
O:
	dR = m.G31
	bB = base.B2i32(e == dR)
aW:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB != 0 {
		goto aX
	}
	if 1073741823 < u {
		goto P
	}
	bC = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dS = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[189])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bE == 0 {
		goto aY
	}
	dU = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	r = dU
aZ:
	if r != 0 {
		goto a0
	}
	i = d
	j = 47
	goto a
aV:
	bz = 0
	bA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bz <= bA {
		bB = bA
		goto aW
	}
	z = e
	A = bz
	B = 47
	goto e
b:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		t = s
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		t = s
		goto d
	}
	bH = s
	goto F
Q:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	s = au
	goto b
a0:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		s = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
	if y == 1073741823 {
		s = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	if y != 0 {
		s = r
		goto b
	}
	au = r
	goto Q
aX:
	if 1073741823 < u {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	if u == 1073741823 {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		au = e
		goto Q
	}
	s = e
	goto b
aY:
	dV = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	r = dV
	goto aZ
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bJ = b + 72
	bK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[193])))
	av = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[194])))
	if av != dZ {
		goto a2
	}
	bL = 24
a3:
	bM = *(*int32)(unsafe.Add(a, uint32(S+bL)))
	if bM == 0 {
		goto R
	}
	d2 = m.T0[bM].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, bJ, -2147483646, 0)
	a = m.M
	n = d2
a4:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	bP = 48
	if n == 0 {
		U = bP
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	T = m.Env.PyObject_VectorcallMethod(m, d5, b+68, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto q
	}
	aw = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		bT = aw
		goto a6
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS
a6:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if T == 0 {
		U = bP
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	d6 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[196])))
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d7)+76))
	if bY == 0 {
		goto a7
	}
	d8 = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, K, bX, c)
	a = m.M
	bZ = d8
a8:
	if 0 <= bZ {
		goto a9
	}
	U = 49
	goto n
R:
	d3 = m.Env.PyObject_VectorcallDict(m, S, bJ, int32(-2147483646), int32(0))
	a = m.M
	n = d3
	goto a4
a2:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+85)))
	if d0&8 == 0 {
		goto R
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(av)+28))
	bL = d1
	goto a3
a7:
	d9 = m.Env.PyObject_SetAttr(m, K, bX, c)
	a = m.M
	bZ = d9
	goto a8
a9:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b3 = b0
		goto ba
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	b3 = b2
ba:
	E = t
	F = b3
	goto ac
}
func Fn13716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, dO, c, n, bz, bA, dP, a3, dQ, Y, bB, bC, dR, dS, dT, bD int32
	var q, dU, bE, dV, bF, dW, dX, r, w, bG, bH, dY, dZ, a4, a5, bI int32
	var bJ, bK, bL, bM, Z, bN, U, bO, p, bP, bQ, bR, bS, bT, d0, d1 int32
	var bU, bV, bW, bX, bY, av, aw, d2, bZ, a6, d3, a7, ax, ay, az, b0 int32
	var b, aA, aa, aB, i, j, k, f, u, d4, d5, b1, d6, a8, b2, a9 int32
	var b3, ba, b4, bb, b5, b6, d7, d8, d9, b7, b8, b9, ca, cb, e, bc int32
	var cc, ea, eb, cd, ce, aC, cf, ec, bd, aD, cg, ed, ch, be, ci, cj int32
	var ab, ee, ef, eg, eh, ck, cl, cm, ei, ej, ek, aE, cn, aF, co, bf int32
	var cp, cq, cr, bg, cs, ac, ad, ae, ct, cu, o, cv, cw, el, em, aG int32
	var v, cx, en, V, eo, af, ep, eq, cy, cz, cA, cB, cC, cD, h, l int32
	var g, cE, cF, cG, cH, cI, cJ, cK, er, bh, es, ag, cL, cM, et, eu int32
	var ev, cN, s, ew, ex, bi, bj, cO, cP, cQ, cR, ah, cS, W, cT, d int32
	var cU, cV, cW, cX, ai, cY, cZ, ey, ez, eA, c0, eB, eC, aH, c1, c2 int32
	var c3, c4, eD, eE, eF, c5, eG, c6, eH, eI, x, c7, X, c8, c9, da int32
	var db, dc, dd, de, eJ, eK, df, aI, dg, eL, eM, aJ, bk, bl, dh, di int32
	var eN, eO, eP, eQ, eR, aj, dj, dk, dl, dm, dn, bm, bn, bo, do, bp int32
	var ak, bq, br, bs, bt, bu, bv, bw, dp, dq, t, y, z, A, B, C int32
	var D, dr, ds, E, F, G, H, I, J, K, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, al, am, an, ao, ap, aq, ar, as, dt, du, L, aS, aT, N int32
	var aU, aV, aW, dv, dw, dx, dy, aX, dz, dA, dB, dC, dD, dE, eS, aY int32
	var bx, aZ, a0, a1, a2, dF, O, P, Q, R, S, T, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, at, au int32
	_, _, _ = eh, ek, eR
	by = 0
	dO = m.G0
	c = dO - 48
	m.G0 = c
	n = m.Env.PyList_New(m, by)
	a = m.M
	if n != 0 {
		goto ac
	}
	bz = m.G1
	Fn13657(m, bz+55152, 84, bz+1691)
	a = m.M
	at = c
	au = by
d:
	m.G0 = at + 48
	return au
ac:
	bA = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[197])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[198])))
	dQ = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dP, a3, dQ)
	a = m.M
	if Y == 0 {
		goto ad
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		q = Y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	q = Y
w:
	dU = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[199])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bF == 0 {
		goto ae
	}
	dW = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, q, bE)
	a = m.M
	r = dW
af:
	if r != 0 {
		goto ag
	}
	w = 0
	bp = w
	ak = q
	bq = 85
	br = w
	bs = w
	bt = w
	bu = w
	bv = w
	bw = w
x:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	aK = bp
	aL = bu
	aM = bq
	aN = bv
	aO = bw
	aP = br
	aQ = bt
	aR = bs
z:
	if aN == 0 {
		L = aK
		aS = aL
		aT = aM
		N = aO
		aU = aP
		aV = aQ
		aW = aR
		goto g
	}
	al = aK
	am = aL
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
A:
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		L = al
		aS = am
		aT = an
		N = ap
		aU = aq
		aV = ar
		aW = as
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		L = al
		aS = am
		aT = an
		N = ap
		aU = aq
		aV = ar
		aW = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	L = al
	aS = am
	aT = an
	N = ap
	aU = aq
	aV = ar
	aW = as
g:
	if N == 0 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if L == 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	dz = aT
	dA = aU
	dB = aW
	dC = aV
	dD = aS
ah:
	dE = m.G1
	Fn13657(m, dE+55152, dz, dE+1691)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = 0
	bx = eS
	aZ = dA
	a0 = dB
	a1 = dC
	a2 = dD
ai:
	if 1073741823 < bx {
		O = c
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = a2
		goto j
	}
	dF = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dF
	if dF != 0 {
		O = c
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = a2
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	O = c
	P = aY
	Q = aZ
	R = a0
	S = a1
	T = a2
j:
	if Q == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dG {
		goto k
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dH
	if dH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if R == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dI {
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dJ
	if dJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if S == 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	if T == 0 {
		at = O
		au = P
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dM {
		at = O
		au = P
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dN
	if dN != 0 {
		at = O
		au = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	at = O
	au = P
	goto d
n:
	aX = 0
	dz = 85
	dA = aX
	dB = aX
	dC = aX
	dD = aX
	goto ah
ad:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aj
	}
	dR = m.G11
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bC, dS)
	a = m.M
	if dT == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bD = Fn13659(m, a3)
	a = m.M
	if bD == 0 {
		goto n
	}
	q = bD
	goto w
ae:
	dX = m.Env.PyObject_GetAttr(m, q, bE)
	a = m.M
	r = dX
	goto af
a:
	aK = 0
	aL = E
	aM = F
	aN = G
	aO = H
	aP = I
	aQ = J
	aR = K
	goto z
b:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	E = C
	F = y
	G = D
	H = 0
	I = z
	J = B
	K = A
	goto a
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = m.G43
	if dY == dZ {
		goto ak
	}
	bM = c + 44
	Z = r
	bN = -2147483648
	U = 0
al:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	p = Fn13652(m, Z, bM, bN)
	a = m.M
	if U == bO {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if p == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d0 = m.G20
	if bT == d0 {
		goto am
	}
	d1 = m.G21
	if bT != d1 {
		goto an
	}
am:
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if bU <= 1073741823 {
		goto ao
	}
	b = p
	aA = 0
	aa = 0
p:
	aB = 0
	i = aB
	j = aB
	k = aB
	f = aB
	u = aA
E:
	if aa != 0 {
		goto ap
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d5 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d4 != d5 {
		goto aq
	}
	if b1 <= u {
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d6+u<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if b2 < 1073741824 {
		ba = a8
		b4 = b2
		goto F
	}
	bb = a8
G:
	e = bb
	bc = u + 1
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ea = m.G21
	if cc == ea {
		goto as
	}
	eb = m.G20
	if cc != eb {
		goto at
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cd != 3 {
		ab = cd
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cf {
		bd = ce
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = ec
au:
	aD = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cg {
		ch = bd
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg + 1
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = ed
av:
	be = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(be)))
	if ci <= 1073741823 {
		cq = ci
		cr = aC
		bg = be
		cs = aD
		goto I
	}
	ac = aC
	ad = be
	ae = aD
J:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		h = ac
		l = ad
		g = ae
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		cA = e
		cB = ac
		cC = ad
		cD = ae
		goto K
	}
	h = ac
	l = ad
	g = ae
f:
	if i == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	cK = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[197])))
	bh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[200])))
	es = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, er, bh, es)
	a = m.M
	if ag == 0 {
		goto aw
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		s = ag
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL + 1
	s = ag
L:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = m.G43
	if ew == ex {
		goto ax
	}
	ah = s
	cS = -2147483647
	W = 0
	cT = c + 44
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	d = Fn13652(m, ah, cT, cS)
	a = m.M
	if W == 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cU {
		goto t
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cV
	if cV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	ai = 0
	if d != 0 {
		goto az
	}
	E = f
	F = 86
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bI {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bI + 1
aA:
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bJ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bJ + 1
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	bM = c + 40
	Z = a4
	bN = 1
	U = a5
	goto al
O:
	if 1073741823 < a7 {
		b = ax
		aA = ay
		aa = az
		goto p
	}
	b0 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		b = ax
		aA = ay
		aa = az
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = ax
	aA = ay
	aa = az
	goto p
an:
	bX = 85
	bY = 0
	av = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if av != 0 {
		goto aC
	}
	aw = 0
	t = p
	y = bX
	z = bY
	A = aw
	B = aw
	C = aw
	D = aw
	goto b
ao:
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	bW = 0
	a7 = bV
	ax = p
	ay = bW
	az = bW
	goto O
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	if bZ == 0 {
		a6 = 0
		t = p
		y = bX
		z = bY
		A = a6
		B = a6
		C = a6
		D = av
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	a7 = d3
	ax = av
	ay = -1
	az = bZ
	goto O
P:
	do = 85
	if bn == 0 {
		al = bm
		am = f
		an = do
		ao = b
		ap = bo
		aq = i
		ar = k
		as = j
		goto A
	}
	bp = bm
	ak = bn
	bq = do
	br = i
	bs = j
	bt = k
	bu = f
	bv = b
	bw = bo
	goto x
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bm = dk
	bn = dl
	bo = dj
	goto P
u:
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	eN = Fn13711(m)
	a = m.M
	if eN != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	eO = m.G1
	eP = m.G25
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, eO+59132, c+32)
	a = m.M
aD:
	aj = 0
	if v == aj {
		bm = aj
		bn = aJ
		bo = aj
		goto P
	}
	dj = aj
	dk = aj
	dl = aJ
	goto Q
T:
	E = f
	F = 86
	G = b
	H = 0
	I = h
	J = l
	K = g
	goto a
U:
	E = d
	F = 91
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
V:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if ca <= 1073741823 {
		goto aE
	}
	O = c
	P = n
	Q = i
	R = j
	S = k
	T = f
	goto j
ap:
	b5 = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if b5 != 0 {
		e = b5
		bc = u
		goto ar
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto e
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn13712(m, b6, d8)
	a = m.M
	if d9 != 0 {
		goto aF
	}
	b7 = 0
	al = b7
	am = f
	an = 85
	ao = b
	ap = b7
	aq = i
	ar = k
	as = j
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(ba))) = b4 + 1
	bb = ba
	goto G
aq:
	if b1 <= u {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+16+u<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b3 {
		bb = a9
		goto G
	}
	ba = a9
	b4 = b3
	goto F
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aE:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	aY = n
	bx = cb
	aZ = i
	a0 = j
	a1 = k
	a2 = f
	goto ai
K:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	h = cB
	l = cC
	g = cD
	goto f
at:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto aG
	}
	t = e
	y = 85
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cq + 1
	ac = cr
	ad = bg
	ae = cs
	goto J
aH:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn + 1
aI:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < co {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = co + 1
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= cp {
		ac = aE
		ad = bf
		ae = aF
		goto J
	}
	cq = cp
	cr = aE
	bg = bf
	cs = aF
	goto I
H:
	if ab < 4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	ee = m.G1
	ef = m.G25
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, ee+122481, c)
	a = m.M
	t = e
	y = 85
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
as:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cj == 3 {
		goto aH
	}
	ab = cj
	goto H
aK:
	ck = 85
	if ab < 0 {
		t = e
		y = ck
		z = i
		A = j
		B = k
		C = f
		D = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	cl = m.G1
	if ab == 1 {
		goto aL
	}
	cm = 30144
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl + cm
	ei = m.G25
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cl+59132, c+16)
	a = m.M
	t = e
	y = ck
	z = i
	A = j
	B = k
	C = f
	D = b
	goto b
aL:
	cm = 122975
	goto aM
aG:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(em)+112))
	v = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if v == 0 {
		cx = 0
		aJ = cx
		bk = el + 30144
		bl = cx
		goto u
	}
	en = m.G1
	V = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if V == 0 {
		aJ = 0
		bk = en + 122975
		bl = 1
		goto u
	}
	eo = m.G1
	af = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if af == 0 {
		aJ = V
		bk = eo + 30144
		bl = 2
		goto u
	}
	ep = m.T0[aG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eq = Fn13710(m, ep, 3)
	a = m.M
	if !(0 <= eq) {
		dj = af
		dk = o
		dl = V
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		h = v
		l = af
		g = V
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		h = v
		l = af
		g = V
		goto f
	}
	cA = o
	cB = v
	cC = af
	cD = V
	goto K
aw:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto aN
	}
	et = m.G11
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, cM, eu)
	a = m.M
	if ev == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	cN = Fn13659(m, bh)
	a = m.M
	if cN == 0 {
		goto T
	}
	s = cN
	goto L
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO + 1
aO:
	cP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cP + 1
aP:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	ah = bi
	cS = 2
	W = bj
	cT = c + 40
	goto ay
az:
	if f == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto v
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[201])))
	eA = m.Env.PyObject_HasAttrWithError(m, d, ez)
	a = m.M
	switch eA + 1 {
	case 0:
		aK = 0
		aL = d
		aM = 87
		aN = b
		aO = ai
		aP = h
		aQ = l
		aR = g
		goto z
	case 1:
		goto aQ
	default:
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[202])))
	if eE == 0 {
		goto c
	}
	eF = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[201])))
	eG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if c6 == 0 {
		goto aR
	}
	eH = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	x = eH
aS:
	if x != 0 {
		goto aT
	}
	E = d
	F = 90
	G = b
	H = ai
	I = h
	J = l
	K = g
	goto a
c:
	df = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if df <= aI {
		goto Y
	}
	if aI <= df>>1 {
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aI + 1
	eL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(eL+aI<<2))) = d
	i = h
	j = g
	k = l
	f = d
	u = bc
	goto E
aQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	aH = m.Env.PyObject_VectorcallMethod(m, eC, c+40, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto Z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if aH == 0 {
		E = d
		F = 88
		G = b
		H = ai
		I = h
		J = l
		K = g
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c3 {
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c4
	if c4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto c
aR:
	eI = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	x = eI
	goto aS
aT:
	c7 = 0
	X = Fn13717(m, x, c7, c7)
	a = m.M
	if X == 0 {
		t = x
		y = 90
		z = h
		A = g
		B = l
		C = d
		D = b
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	da = 0
	db = Fn13718(m, X, g)
	a = m.M
	if !(da <= db) {
		bp = da
		ak = X
		bq = 90
		br = h
		bs = g
		bt = l
		bu = d
		bv = b
		bw = 0
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	if db != 0 {
		goto c
	}
	de = 0
	eJ = m.G23
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	Fn13719(m, eK, de)
	a = m.M
	E = d
	F = 90
	G = b
	H = de
	I = h
	J = l
	K = g
	goto a
Y:
	eM = m.Env.PyList_Append(m, n, d)
	a = m.M
	if eM != -1 {
		i = h
		j = g
		k = l
		f = d
		u = bc
		goto E
	}
	goto U
	goto U
}
