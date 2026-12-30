//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p85"
	"unsafe"
)

func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, cN, b, aF, Q, aG, ae, aH, af, aI, ag, aJ, cO, cP, ah, aK int32
	var ai, aL, aj, aM, R, cQ, cR, cS, cT, cU, aN, aO, ak, al, cV, am int32
	var an, u, v, cW, cX, cY, cZ, aP, w, ao, ap, d, aQ, aR, aS, c0 int32
	var aq, c1, A, aT, aU, c2, c3, c4, aV, aW, e, c5, aX, c6, aY, c7 int32
	var c8, g, S, aZ, c9, da, ar, as, a0, a1, a2, a3, a4, B, x, a5 int32
	var y, a6, a7, a8, a9, ba, bb, bc, bd, db, at, dc, C, be, bf, dd int32
	var de, df, bg, bh, bi, h, dg, bj, dh, bk, di, dj, i, bl, bm, dk int32
	var dl, au, av, bn, bo, bp, bq, br, D, z, bs, o, bt, bu, bv, bw int32
	var aw, j, dm, dn, do, dp, dq, ax, bx, by, bz, bA, dr, bB, T, ds int32
	var dt, du, bC, f, dv, bD, U, dw, dx, dy, bE, n, bF, dz, dA, bG int32
	var dB, dC, bH, bI, bJ, bK, bL, E, bM, bN, bO, bP, dD, dE, F, bQ int32
	var bR, bS, bT, bU, bV, bW, dF, ay, dG, G, bX, bY, dH, dI, dJ, bZ int32
	var p, dK, b0, b1, b2, dL, az, dM, H, b3, b4, dN, dO, dP, b5, q int32
	var dQ, b6, b7, b8, dR, aA, dS, I, b9, ca, dT, dU, dV, cb, r, cc int32
	var cd, ce, cf, dW, aB, dX, J, cg, ch, dY, dZ, d0, ci, s, d1, cj int32
	var ck, cl, cm, cn, V, aC, aD, co, cp, K, L, cq, cr, W, cs, k int32
	var l, ct, cu, cv, cw, c, cx, N, cy, cz, t, X, cA, cB, Y, cC int32
	var cD, Z, cE, cF, O, aa, d2, d3, d4, ab, cG, cH, ac, cI, cJ, ad int32
	var cK, cL, cM, P int32
	var d5, d6 int64
	_, _ = cS, d4
	aE = 0
	cN = m.G0
	b = cN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aF = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	if l3 == aE {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto d
	}
	if Q == 0 {
		goto s
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 44546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 26280
	cQ = m.G26
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, R+98397, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	cM = m.G1
	Fn363(m, cM+44538, 196, cM+2861)
	a = m.M
	P = 0
f:
	m.G0 = b + 96
	return P
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH
	if cH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 44546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 26280
	d2 = m.G26
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aa+98397, b+32)
	a = m.M
	goto d
ah:
	O = v + 2
	goto c
ai:
	O = v + 3
	goto c
aj:
	O = l2 + al
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto ak
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao
	aS = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[2])))
	aq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aq, c1)
	a = m.M
	if A == 0 {
		goto an
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		e = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT + 1
	e = A
v:
	c5 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[4])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aY == 0 {
		goto ao
	}
	c7 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, e, aX)
	a = m.M
	g = c7
ap:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto aq
	}
	if 1073741823 < S {
		goto w
	}
	aZ = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = m.G32
	if c9 == da {
		goto ar
	}
	a4 = b + 84
	B = g
	x = 0
	a5 = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = Fn362(m, B, a4, a5)
	a = m.M
	if x == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if y != 0 {
		goto at
	}
	c = 199
a:
	cx = m.G1
	Fn363(m, cx+44538, c, cx+2861)
	a = m.M
y:
	N = 0
z:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		t = N
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		t = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = N
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		P = t
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		P = t
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		P = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	P = t
	goto f
A:
	aN = 3
	aO = l2 & aN
	if aO == aN {
		an = l2
		goto au
	}
	ak = b + 56 + l2<<2
	al = 0
av:
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cV == 0 {
		goto aj
	}
	am = al + 1
	if aO^am != 3 {
		ak = ak + 4
		al = am
		goto av
	}
	an = l2 + am
au:
	if uint32(l2) < 3 {
		goto g
	}
	u = b + 56 + an<<2
	v = an
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if cW == 0 {
		O = v
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cX != 0 {
		goto ax
	}
	O = v + 1
	goto c
ae:
	cT = m.G1
	cU = Fn403(m, l3, aG, b+80, b+56, l2, Q, cT+44546)
	a = m.M
	if cU < 0 {
		goto d
	}
	goto A
s:
	if l2 != 3 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	goto g
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	cO = m.G1
	cP = Fn403(m, l3, aG, b+80, b+56, l2, Q, cO+44546)
	a = m.M
	if cP < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto t
af:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	goto u
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cY == 0 {
		goto ah
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cZ == 0 {
		goto ai
	}
	aP = v + 4
	if aP != 3 {
		u = u + 16
		v = aP
		goto aw
	}
	goto g
ak:
	aW = m.G1
	Fn363(m, aW+44538, 198, aW+2861)
	a = m.M
	t = 0
	goto m
an:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto B
	}
	c2 = m.G8
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aU, c3)
	a = m.M
	if c4 != 0 {
		goto aE
	}
	c = 199
	goto a
B:
	aV = Fn369(m, aq)
	a = m.M
	if aV != 0 {
		e = aV
		goto v
	}
	c = 199
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ao:
	c8 = m.Env.PyObject_GetAttr(m, e, aX)
	a = m.M
	g = c8
	goto ap
C:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	c = cw
	goto a
b:
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		c = l
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		c = l
		goto a
	}
	cv = k
	cw = l
	goto C
h:
	cs = m.G1
	Fn363(m, cs+44538, W, cs+2861)
	a = m.M
	goto y
p:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		W = L
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		W = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	W = L
	goto h
D:
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if aC == 0 {
		W = aD
		goto h
	}
	K = aC
	L = aD
	goto p
aF:
	bW = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[2])))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[3])))
	dG = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dF, ay, dG)
	a = m.M
	if G == 0 {
		goto aG
	}
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bX {
		p = G
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bX + 1
	p = G
F:
	dK = m.Env.PyObject_DelItem(m, p, d)
	a = m.M
	if 0 <= dK {
		goto aH
	}
	k = p
	l = 203
	goto b
G:
	dr = m.G1
	bB = 202
	T = m.Env.PyObject_Str(m, d)
	a = m.M
	if T == 0 {
		c = bB
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[5])))
	dt = *(*int32)(unsafe.Add(a, uint32(T)+4))
	du = m.G15
	if dt == du {
		f = T
		goto aI
	}
	bC = Fn424(m, T, ds)
	a = m.M
	if bC == 0 {
		c = bB
		goto a
	}
	f = bC
aI:
	dv = m.G1
	bD = 202
	U = m.Env.PyObject_Str(m, w)
	a = m.M
	if U == 0 {
		K = f
		L = bD
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[5])))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dy = m.G15
	if dx == dy {
		n = U
		goto aJ
	}
	bE = Fn424(m, U, dw)
	a = m.M
	if bE == 0 {
		K = f
		L = bD
		goto p
	}
	n = bE
aJ:
	bF = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bI = 25
	bJ = 31
	bK = 2
	bL = 7
	E = Fn425(m, b+80, 4, dB+dC+33, bH<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(bH)>>(uint(bK)%32))&bL|(bG<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(bG)>>(uint(bK)%32))&bL))
	a = m.M
	if E != 0 {
		goto aK
	}
	V = n
	aC = f
	aD = 201
	goto D
q:
	dg = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[4])))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bk == 0 {
		goto aL
	}
	di = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, h, bj)
	a = m.M
	i = di
aM:
	if i != 0 {
		goto aN
	}
	V = h
	aC = 0
	aD = 200
	goto D
aq:
	if 1073741823 < S {
		goto H
	}
	bh = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bi = m.G1
	Fn363(m, bi+44538, 199, bi+2861)
	a = m.M
	goto y
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
aO:
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
aP:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	a4 = b + 80
	B = ar
	x = as
	a5 = 2
	goto as
at:
	ba = Fn415(m, y, w)
	a = m.M
	if !(0 <= ba) {
		k = y
		l = 199
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if ba != 0 {
		goto G
	}
	bd = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	dc = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, db, at, dc)
	a = m.M
	if C == 0 {
		goto aQ
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		h = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	h = C
	goto q
aQ:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto K
	}
	dd = m.G8
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bf, de)
	a = m.M
	if df != 0 {
		goto aR
	}
	c = 200
	goto a
K:
	bg = Fn369(m, at)
	a = m.M
	if bg != 0 {
		h = bg
		goto q
	}
	c = 200
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aL:
	dj = m.Env.PyObject_GetAttr(m, h, bj)
	a = m.M
	i = dj
	goto aM
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = m.G32
	if dk == dl {
		goto aS
	}
	br = b + 84
	D = i
	z = 0
	bs = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	o = Fn362(m, D, br, bs)
	a = m.M
	if z == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	aw = 200
	if o == 0 {
		c = aw
		goto a
	}
	j = m.Env.PyObject_RichCompare(m, o, d, int32(3))
	a = m.M
	if j == 0 {
		k = o
		l = aw
		goto b
	}
	dm = m.G33
	if j == dm {
		goto N
	}
	dn = m.G34
	if j == dn {
		goto N
	}
	do = m.G5
	if j != do {
		goto aU
	}
N:
	dp = m.G33
	ax = base.B2i32(j == dp)
aV:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if ax < 0 {
		k = o
		l = aw
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if ax == 0 {
		goto aF
	}
	goto G
aS:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bn + 1
aW:
	bo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bo {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bo + 1
aX:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	br = b + 80
	D = au
	z = av
	bs = 2
	goto aT
aU:
	dq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ax = dq
	goto aV
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	dD = m.G39
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	F = Fn362(m, dE, b+76, -2147483647)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	bS = 201
	if F == 0 {
		c = bS
		goto a
	}
	Fn404(m, F, 0)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		c = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	bV = 201
	if bU != 0 {
		c = bV
		goto a
	}
	cv = F
	cw = bV
	goto C
aG:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto U
	}
	dH = m.G8
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bY, dI)
	a = m.M
	if dJ != 0 {
		goto aY
	}
	c = 203
	goto a
U:
	bZ = Fn369(m, ay)
	a = m.M
	if bZ != 0 {
		p = bZ
		goto F
	}
	c = 203
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	b2 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[2])))
	az = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[8])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if H == 0 {
		goto aZ
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		q = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b3 + 1
	q = H
W:
	dQ = m.Env.PyObject_DelItem(m, q, w)
	a = m.M
	if 0 <= dQ {
		goto a0
	}
	k = q
	l = 204
	goto b
aZ:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto X
	}
	dN = m.G8
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, b4, dO)
	a = m.M
	if dP != 0 {
		goto a1
	}
	c = 204
	goto a
X:
	b5 = Fn369(m, az)
	a = m.M
	if b5 != 0 {
		q = b5
		goto W
	}
	c = 204
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[2])))
	aA = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[9])))
	dS = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aA, dS)
	a = m.M
	if I == 0 {
		goto a2
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		r = I
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b9 + 1
	r = I
Z:
	cc = m.Env.PySequence_Contains(m, r, w)
	a = m.M
	if 0 <= cc {
		goto a3
	}
	k = r
	l = 205
	goto b
a2:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aa
	}
	dT = m.G8
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, ca, dU)
	a = m.M
	if dV != 0 {
		goto a4
	}
	c = 205
	goto a
aa:
	cb = Fn369(m, aA)
	a = m.M
	if cb != 0 {
		r = cb
		goto Z
	}
	c = 205
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a3:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	if cc != 1 {
		goto i
	}
	cf = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[2])))
	aB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[9])))
	dX = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aB, dX)
	a = m.M
	if J == 0 {
		goto a5
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		s = J
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
	s = J
ac:
	d1 = m.Env.PyObject_DelItem(m, s, w)
	a = m.M
	if 0 <= d1 {
		goto a6
	}
	k = s
	l = 206
	goto b
i:
	cl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		N = cl
		goto z
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm + 1
	N = cn
	goto z
a5:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto ad
	}
	dY = m.G8
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ch, dZ)
	a = m.M
	if d0 != 0 {
		goto a7
	}
	c = 206
	goto a
ad:
	ci = Fn369(m, aB)
	a = m.M
	if ci != 0 {
		s = ci
		goto ac
	}
	c = 206
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
a6:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto i
}
func Fn2991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, dl, b, c, aV, W, aW, at, aX, au, aY, av, aZ, dm, dn, aw int32
	var a0, ax, a1, ay, a2, X, do, dp, dq, dr, ds, a3, a4, az, aA, dt int32
	var aB, aC, B, C, du, dv, dw, dx, a5, a6, dy, dz, a7, d, a8, a9 int32
	var ba, aD, dA, bb, bc, h, i, dB, aE, bd, dC, e, aF, be, dD, j int32
	var bf, bg, bh, bi, dE, dF, bj, dG, bk, dH, dI, f, bl, dJ, dK, bm int32
	var dL, bn, dM, dN, dO, bo, dP, dQ, dR, dS, dT, dU, dV, bp, bq, l int32
	var br, bs, bt, Y, bu, dW, dX, dY, bv, dZ, aG, d0, H, bw, bx, d1 int32
	var d2, d3, by, g, d4, bz, d5, bA, d6, d7, n, Z, aa, d8, bB, d9 int32
	var bC, ea, eb, bD, ec, ed, ee, ef, aH, bE, I, bF, bG, eg, eh, aI int32
	var aJ, bH, bI, bJ, bK, bL, D, J, bM, o, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, ab, bV, ei, ej, bW, bX, ek, el, bY, em, aK, en, K, bZ int32
	var b0, eo, ep, eq, b1, p, er, b2, es, b3, et, eu, q, b4, b5, ev int32
	var ew, aL, aM, b6, b7, b8, b9, ca, L, E, cb, F, cc, cd, ce, cf int32
	var cg, ex, ch, ci, cj, ck, cl, ac, cm, cn, co, ad, cp, cq, cr, ey int32
	var cs, ct, ez, eA, eB, cu, cv, cw, cx, aN, aO, aP, aQ, aR, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aS, aT, aU int32
	var N, O, G, P, Q, r, s, R, cN, cO, cP, cQ, cR, cS, ae, af int32
	var ag, ah, ai, cT, cU, aj, ak, t, al, cV, cW, cX, u, v, w, x int32
	var y, cY, cZ, c0, c1, c2, c3, k, z, A, am, c4, c5, an, c6, c7 int32
	var ao, c8, c9, da, db, S, ap, eC, eD, eE, aq, dc, dd, ar, de, df int32
	var as, dg, dh, di, dj, dk, T, U int32
	var eF, eG int64
	_, _ = dq, eE
	V = 0
	dl = m.G0
	b = dl - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == V {
		T = b
		U = V
		goto c
	}
	aV = m.G1
	eF = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	if l3 == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto A
	}
	aW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 40178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 26280
	do = m.G26
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, X+98397, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ar == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
j:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= di {
		goto D
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	dk = m.G1
	Fn2814(m, dk+40156, 559, dk+3024)
	a = m.M
	T = b
	U = V
c:
	m.G0 = T + 112
	return U
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 40178
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 26280
	eC = m.G26
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, ap+98397, b+32)
	a = m.M
	goto d
am:
	S = C + 2
	goto a
an:
	S = C + 3
	goto a
ao:
	S = l2 + aA
	goto a
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = 0
	d = m.Env.PyList_New(m, a7)
	a = m.M
	if d != 0 {
		goto ap
	}
	a8 = m.G1
	Fn2814(m, a8+40156, 579, a8+3024)
	a = m.M
	k = b
	z = a7
	A = c
g:
	am = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if am == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if an == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if ao == 0 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= da {
		T = k
		U = z
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		T = k
		U = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	T = k
	U = z
	goto c
E:
	a3 = 3
	a4 = l2 & a3
	if a4 == a3 {
		aC = l2
		goto aq
	}
	az = b + 88 + l2<<2
	aA = 0
ar:
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if dt == 0 {
		goto ao
	}
	aB = aA + 1
	if a4^aB != 3 {
		az = az + 4
		aA = aB
		goto ar
	}
	aC = l2 + aB
aq:
	if uint32(l2) < 3 {
		goto f
	}
	B = b + 88 + aC<<2
	C = aC
as:
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if du == 0 {
		S = C
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dv != 0 {
		goto at
	}
	S = C + 1
	goto a
aj:
	dr = m.G1
	ds = Fn2916(m, l3, aW, b+64, c, b+88, l2, W, dr+40178, 1)
	a = m.M
	if ds < 0 {
		goto d
	}
	goto E
A:
	if l2 != 3 {
		goto al
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	goto f
B:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	dm = m.G1
	dn = Fn2916(m, l3, aW, b+64, c, b+88, l2, W, dm+40178, 1)
	a = m.M
	if dn < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto E
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	goto B
ak:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	goto C
at:
	dw = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dw == 0 {
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dx == 0 {
		goto an
	}
	a5 = C + 4
	if a5 != 3 {
		B = B + 16
		C = a5
		goto as
	}
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a9 = m.Env.PyDict_Size(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aA:
	aD = 0
	dA = m.Env.PyDict_Size(m, c)
	a = m.M
	if a9 != dA {
		cs = aD
		ct = aD
		goto F
	}
	bb = b + 68
	bc = 0
	h = bc
	i = bc
aB:
	dB = m.Env.PyDict_Next(m, c, b+104, b+64, b+108)
	a = m.M
	if dB == 0 {
		goto aC
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		e = aE
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
	dC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = dC
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		j = aF
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = dD
aE:
	if h == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	dE = m.G5
	if j != dE {
		goto aF
	}
	dF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[12])))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bk == 0 {
		goto aG
	}
	dH = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	f = dH
aH:
	bl = 582
	dJ = m.G5
	if f != 0 {
		goto aI
	}
	cL = dJ
	cM = 0
aJ:
	aS = cL
	aT = 0
	aU = cM
G:
	N = e
	O = aS
	G = c
	P = 0
	Q = 0
	r = aT
	s = aU
	R = bl
p:
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if s == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto r
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if Q == 0 {
		aj = N
		ak = O
		t = P
		al = R
		goto s
	}
	ae = N
	af = O
	ag = P
	ah = Q
	ai = R
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		aj = ae
		ak = af
		t = ag
		al = ai
		goto s
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		aj = ae
		ak = af
		t = ag
		al = ai
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aj = ae
	ak = af
	t = ag
	al = ai
s:
	if t == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	cX = m.G1
	Fn2814(m, cX+40156, al, cX+3024)
	a = m.M
	u = aj
	v = ak
	w = b
	x = 0
	y = c
u:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if u == 0 {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if v == 0 {
		k = w
		z = x
		A = y
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		k = w
		z = x
		A = y
		goto g
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		k = w
		z = x
		A = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = w
	z = x
	A = y
	goto g
J:
	aS = cK
	aT = f
	aU = 0
	goto G
K:
	N = e
	O = cF
	G = c
	P = 0
	Q = cG
	r = cH
	s = cI
	R = cJ
	goto p
L:
	cE = 0
	N = cy
	O = cz
	G = cA
	P = cE
	Q = cE
	r = cB
	s = cC
	R = cD
	goto p
w:
	cy = aN
	cz = aO
	cA = c
	cB = aP
	cC = aQ
	cD = aR
	goto L
M:
	aN = cu
	aO = cv
	aP = 0
	aQ = cw
	aR = cx
	goto w
F:
	ez = m.G1
	eA = m.G6
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+43941)
	a = m.M
	cu = cs
	cv = ct
	cw = aD
	cx = 580
	goto M
aL:
	cs = e
	ct = j
	goto F
b:
	ey = m.Env.PyDict_Size(m, c)
	a = m.M
	if a9 == ey {
		h = e
		i = j
		goto aB
	}
	goto aL
N:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto b
O:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto b
	}
	cr = l
	goto N
P:
	cu = e
	cv = j
	cw = 0
	cx = 584
	goto M
h:
	N = e
	O = j
	G = c
	P = n
	Q = g
	r = ad
	s = 0
	R = Z
	goto p
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto b
	}
	cr = o
	goto N
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	ek = m.G5
	if a6 == ek {
		goto S
	}
	el = m.Env.PyList_Insert(m, d, int32(0), a6)
	a = m.M
	if el != -1 {
		goto S
	}
	ac = 586
x:
	cm = m.G1
	Fn2814(m, cm+40156, ac, cm+3024)
	a = m.M
	u = h
	v = i
	w = b
	x = 0
	y = c
	goto u
aF:
	bv = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[13])))
	aG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aG, d0)
	a = m.M
	if H == 0 {
		goto aM
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		g = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
	g = H
T:
	d4 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[12])))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bA == 0 {
		goto aN
	}
	d6 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, e, bz)
	a = m.M
	n = d6
aO:
	Z = 584
	aa = 0
	if n != 0 {
		goto aP
	}
	cF = j
	cG = g
	cH = aa
	cI = 0
	cJ = Z
	goto K
aG:
	dI = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	f = dI
	goto aH
aI:
	dK = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[15])))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	if bn == 0 {
		goto aQ
	}
	dM = m.G1
	dN = m.G5
	dO = m.Env.Py_EnterRecursiveCall(m, dM+12836)
	a = m.M
	if dO != 0 {
		cK = dN
		goto J
	}
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, f, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bo != 0 {
		l = bo
		goto U
	}
	dP = m.G5
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		cK = dP
		goto J
	}
	dR = m.G1
	dS = m.G28
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+47128)
	a = m.M
	dU = m.G5
	aS = dU
	aT = f
	aU = 0
	goto G
U:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto V
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt <= Y {
		goto W
	}
	if Y <= bt>>1 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bu + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y + 1
	dW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dW+Y<<2))) = l
	goto O
aQ:
	dV = m.G5
	bp = 0
	bq = m.Env.PyObject_Call(m, f, bm, bp)
	a = m.M
	if bq != 0 {
		l = bq
		goto U
	}
	cF = dV
	cG = bp
	cH = f
	cI = 0
	cJ = bl
	goto K
W:
	dX = m.Env.PyList_Append(m, d, l)
	a = m.M
	dY = m.G5
	if dX != -1 {
		goto O
	}
	cL = dY
	cM = l
	goto aJ
aM:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aS
	}
	d1 = m.G8
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bx, d2)
	a = m.M
	if d3 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	by = Fn2817(m, aG)
	a = m.M
	if by == 0 {
		goto P
	}
	g = by
	goto T
aN:
	d7 = m.Env.PyObject_GetAttr(m, e, bz)
	a = m.M
	n = d7
	goto aO
aP:
	d8 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[15])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d9)+64))
	if bC == 0 {
		goto aT
	}
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+12836)
	a = m.M
	if eb != 0 {
		ad = aa
		goto h
	}
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, n, bB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		I = bD
		goto X
	}
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		ad = aa
		goto h
	}
	ed = m.G1
	ee = m.G28
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+47128)
	a = m.M
	ad = aa
	goto h
X:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto Y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eh = m.G32
	if eg == eh {
		goto aU
	}
	bL = -2147483646
	D = 0
	J = g
	bM = bb
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	o = Fn2806(m, J, bM, bL)
	a = m.M
	if D == 0 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bR {
		goto aa
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bS
	if bS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	bT = 0
	if o != 0 {
		goto aW
	}
	aN = e
	aO = j
	aP = bT
	aQ = 0
	aR = Z
	goto w
aT:
	aH = 0
	bE = m.Env.PyObject_Call(m, n, bB, aH)
	a = m.M
	if bE == aH {
		ad = aH
		goto h
	}
	I = bE
	goto X
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH + 1
aX:
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto ab
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	bL = 3
	D = aJ
	J = aI
	bM = b + 64
	goto aV
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU <= ab {
		goto ac
	}
	if ab <= bU>>1 {
		goto ac
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab + 1
	ei = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ei+ab<<2))) = o
	goto Q
ac:
	ej = m.Env.PyList_Append(m, d, o)
	a = m.M
	if ej != -1 {
		goto Q
	}
	aN = e
	aO = j
	aP = bT
	aQ = o
	aR = Z
	goto w
S:
	bY = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[13])))
	aK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[16])))
	en = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, em, aK, en)
	a = m.M
	if K == 0 {
		goto a0
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		p = K
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ + 1
	p = K
ad:
	er = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	es = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b3 == 0 {
		goto a1
	}
	et = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	q = et
a2:
	if q != 0 {
		goto a3
	}
	ae = h
	af = i
	ag = 0
	ah = p
	ai = 587
	goto aK
a0:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto ae
	}
	eo = m.G8
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b0, ep)
	a = m.M
	if eq != 0 {
		goto a4
	}
	ac = 587
	goto x
ae:
	b1 = Fn2817(m, aK)
	a = m.M
	if b1 != 0 {
		p = b1
		goto ad
	}
	ac = 587
	goto x
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
a1:
	eu = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	q = eu
	goto a2
a3:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto af
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	ev = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ew = m.G32
	if ev == ew {
		goto a5
	}
	ca = -2147483647
	L = q
	E = 0
	cb = bb
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = Fn2806(m, L, cb, ca)
	a = m.M
	if E == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	if F != 0 {
		goto a7
	}
	ac = 587
	goto x
a5:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6 + 1
a8:
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b7 + 1
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto ah
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	ca = 2
	L = aL
	E = aM
	cb = b + 64
	goto a6
a7:
	cg = 0
	ex = m.Env.PyObject_SetItem(m, dz, dy, F)
	a = m.M
	if !(cg <= ex) {
		cy = h
		cz = i
		cA = F
		cB = 0
		cC = cg
		cD = 587
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		u = h
		v = i
		w = b
		x = cj
		y = c
		goto u
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	u = h
	v = i
	w = b
	x = cl
	y = c
	goto u
}
func Fn3411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, df, b, aR, au, av, aS, aw, aT, ax, aU, dg, dh, w, di, aV int32
	var dj, aW, Y, aX, dk, aY, dl, aZ, Z, a0, dm, a1, dn, aa, a2, a3 int32
	var ab, a4, ay, az, H, a5, do, a6, dp, a7, a8, a9, dq, ba, dr, bb int32
	var ac, aA, ad, ds, bc, dt, I, du, bd, be, dv, dw, dx, bf, bg, ae int32
	var bh, bi, af, bj, bk, bl, ag, ah, bm, x, d, q, bn, bo, dy, bp int32
	var dz, aB, dA, J, bq, br, dB, dC, dD, dE, dF, bs, g, dG, bt, dH int32
	var bu, dI, dJ, h, dK, aC, bv, bw, dL, dM, aD, aE, bx, by, bz, bA int32
	var K, y, bB, bC, bD, bE, bF, bG, bH, bI, dN, dO, bJ, dP, bK, dQ int32
	var f, bL, dR, aF, dS, L, bM, bN, dT, dU, dV, bO, i, dW, bP, dX int32
	var bQ, dY, dZ, e, bR, bS, bT, bU, d0, aG, d1, N, bV, bW, d2, d3 int32
	var d4, bX, j, d5, bY, d6, bZ, d7, d8, k, b0, b1, d9, b2, ea, b3 int32
	var eb, ec, z, b4, b5, ed, ee, c, b6, b7, b8, b9, ca, cb, ef, eg int32
	var eh, ei, cc, ai, cd, ce, cf, cg, ch, ej, ek, aj, ci, cj, ck, cl int32
	var el, cm, em, cn, en, co, cp, eo, ep, eq, er, cq, cr, cs, es, et int32
	var r, ct, eu, ev, ak, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, n int32
	var o, cE, ew, aH, ex, O, cF, cG, ey, ez, eA, cH, l, eB, eC, aI int32
	var aJ, cI, cJ, cK, cL, cM, P, A, cN, cO, cP, cQ, cR, cS, aK, aL int32
	var aM, aN, aO, al, am, an, cT, cU, B, C, D, E, F, G, cV, cW int32
	var s, Q, R, t, ao, cX, cY, cZ, c0, c1, aP, S, T, U, V, c2 int32
	var c3, aQ, ap, aq, c4, p, u, v, c5, c6, c7, c8, ar, c9, da, as int32
	var db, dc, at, dd, de, W int32
	var eD, eE int64
	_, _ = du, dx
	X = 0
	df = m.G0
	b = df - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aR = m.G1
	eD = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	if l3 == X {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au <= -1 {
		goto b
	}
	if au == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 55901
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 26280
	du = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto al
	}
	bd = I + 7019
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 0 {
		goto an
	}
	be = 3
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	dv = m.G26
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, I+98397, b)
	a = m.M
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	bl = m.G1
	Fn3282(m, bl+55889, 239, bl+1950)
	a = m.M
	W = 0
c:
	m.G0 = b + 64
	return W
j:
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bn + 1
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aq:
	dy = m.G5
	if x != dy {
		f = x
		goto y
	}
	bp = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[20])))
	aB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[22])))
	dA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aB, dA)
	a = m.M
	if J == 0 {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		g = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bq + 1
	g = J
z:
	dG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[22])))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bu == 0 {
		goto as
	}
	dI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	h = dI
at:
	dK = m.G5
	if h != 0 {
		goto au
	}
	aC = 0
	B = aC
	C = g
	D = dK
	E = aC
	F = aC
	G = 258
k:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		s = B
		Q = D
		R = E
		t = F
		ao = G
		goto l
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		s = B
		Q = D
		R = E
		t = F
		ao = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = B
	Q = D
	R = E
	t = F
	ao = G
l:
	if s == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	c1 = m.G1
	Fn3282(m, c1+55889, ao, c1+1950)
	a = m.M
	aP = 0
	if R == aP {
		p = aP
		u = Q
		v = d
		goto d
	}
	S = aP
	T = Q
	U = d
	V = R
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		p = S
		u = T
		v = U
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		p = S
		u = T
		v = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	p = S
	u = T
	v = U
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ar == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		W = p
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		W = p
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		W = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	W = p
	goto c
e:
	bm = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	x = ag
	d = bm
	q = ah
	goto j
av:
	if w == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto aw
	case 1:
		ay = X
		az = 0
		goto D
	case 2:
		a3 = X
		goto E
	case 3:
		goto ax
	default:
		goto ak
	}
v:
	dg = m.G1
	dh = Fn3370(m, l3, l1+l2<<2, b+32, b+48, l2, au, dg+55901)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh < 0 {
		goto av
	}
	if w != 0 {
		Y = w
		goto ay
	}
	di = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aV {
		goto az
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aV + 1
az:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	Y = aW
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX != 0 {
		Z = aX
		goto aA
	}
	dk = m.G34
	aY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aY {
		goto aB
	}
	dl = m.G34
	*(*int32)(unsafe.Add(a, uint32(dl))) = aY + 1
aB:
	aZ = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	Z = aZ
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 0 {
		x = Y
		d = a0
		q = Z
		goto j
	}
	dm = m.G34
	a1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a1 {
		ag = Y
		ah = Z
		goto e
	}
	dn = m.G34
	*(*int32)(unsafe.Add(a, uint32(dn))) = a1 + 1
	ag = Y
	ah = Z
	goto e
w:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	goto v
x:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	goto w
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	goto x
F:
	if aA != 0 {
		x = ac
		d = aA
		q = ad
		goto j
	}
	ds = m.G34
	bc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bc {
		ag = ac
		ah = ad
		goto e
	}
	dt = m.G34
	*(*int32)(unsafe.Add(a, uint32(dt))) = bc + 1
	ag = ac
	ah = ad
	goto e
G:
	dq = m.G34
	ba = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ba {
		goto aF
	}
	dr = m.G34
	*(*int32)(unsafe.Add(a, uint32(dr))) = ba + 1
aF:
	bb = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	ac = a8
	aA = a9
	ad = bb
	goto F
aw:
	do = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a6 {
		goto aG
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a6 + 1
aG:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = a7
	a9 = 0
	goto G
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if az == 0 {
		a8 = H
		a9 = ay
		goto G
	}
	ac = H
	aA = ay
	ad = az
	goto F
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ay = a3
	az = ab
	goto D
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	a3 = aa
	goto E
al:
	bd = I + 7679
	goto am
an:
	be = 0
	goto ao
f:
	c4 = m.G1
	Fn3282(m, c4+55889, ap, c4+1950)
	a = m.M
	p = 0
	u = aq
	v = d
	goto d
q:
	ap = 258
	aq = aQ
	goto f
y:
	bL = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[20])))
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[21])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aF, dS)
	a = m.M
	if L == 0 {
		goto aK
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		i = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bM + 1
	i = L
H:
	dW = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[21])))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bQ == 0 {
		goto aL
	}
	dY = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, i, bP)
	a = m.M
	e = dY
aM:
	if e == 0 {
		ai = i
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bT + 1
aN:
	bU = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[20])))
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[21])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aG, d1)
	a = m.M
	if N == 0 {
		goto aO
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		j = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bV + 1
	j = N
K:
	d5 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[23])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bZ == 0 {
		goto aP
	}
	d7 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, bY)
	a = m.M
	k = d7
aQ:
	if k == 0 {
		ai = j
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	d9 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[24])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if b3 == 0 {
		goto aR
	}
	eb = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, k, b2)
	a = m.M
	z = eb
aS:
	if z != 0 {
		goto aT
	}
	B = e
	C = e
	D = f
	E = 0
	F = k
	G = 259
	goto k
ar:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	dB = m.G8
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.G5
	dE = m.Env.PyErr_GivenExceptionMatches(m, br, dC)
	a = m.M
	if dE == 0 {
		aQ = dD
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	dF = m.G5
	bs = Fn3285(m, aB)
	a = m.M
	if bs == 0 {
		aQ = dF
		goto q
	}
	g = bs
	goto z
as:
	dJ = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	h = dJ
	goto at
au:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dM = m.G32
	if dL == dM {
		goto aV
	}
	K = h
	y = 0
	bB = b + 36
	bC = -2147483648
aW:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	bE = Fn3280(m, K, bB, bC)
	a = m.M
	if y == bD {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	dN = m.G5
	if bE == 0 {
		aQ = dN
		goto q
	}
	dO = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bJ {
		goto O
	}
	dP = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = bK
	if bK != 0 {
		goto O
	}
	dQ = m.G5
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
O:
	f = bE
	goto y
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bx {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bx + 1
aX:
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = by + 1
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	K = aD
	y = aE
	bB = b + 32
	bC = 1
	goto aW
aK:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto Q
	}
	dT = m.G8
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bN, dU)
	a = m.M
	if dV != 0 {
		goto aZ
	}
	ap = 259
	aq = f
	goto f
Q:
	bO = Fn3285(m, aF)
	a = m.M
	if bO != 0 {
		i = bO
		goto H
	}
	ap = 259
	aq = f
	goto f
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aL:
	dZ = m.Env.PyObject_GetAttr(m, i, bP)
	a = m.M
	e = dZ
	goto aM
R:
	cU = 0
	B = e
	C = e
	D = f
	E = cU
	F = cU
	G = 259
	goto k
g:
	cT = m.G1
	Fn3282(m, cT+55889, al, cT+1950)
	a = m.M
	S = 0
	T = f
	U = am
	V = an
	goto A
s:
	al = 266
	am = o
	an = n
	goto g
S:
	aO = 0
	if aL == aO {
		s = aK
		Q = f
		R = aM
		t = aO
		ao = aN
		goto l
	}
	B = aK
	C = aL
	D = f
	E = aM
	F = aO
	G = aN
	goto k
T:
	if cf == 0 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
a1:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ek, b+32, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if aj != 0 {
		goto a2
	}
	al = 262
	am = d
	an = c
	goto g
I:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	aK = e
	aL = e
	aM = 0
	aN = 259
	goto S
aO:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	d2 = m.G8
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bW, d3)
	a = m.M
	if d4 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn3285(m, aG)
	a = m.M
	if bX == 0 {
		goto R
	}
	j = bX
	goto K
aP:
	d8 = m.Env.PyObject_GetAttr(m, j, bY)
	a = m.M
	k = d8
	goto aQ
aR:
	ec = m.Env.PyObject_GetAttr(m, k, b2)
	a = m.M
	z = ec
	goto aS
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ee, b+32, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if c == 0 {
		ap = 259
		aq = f
		goto f
	}
	ef = m.G33
	if q == ef {
		goto aa
	}
	eg = m.G34
	if q == eg {
		goto aa
	}
	eh = m.G5
	if q != eh {
		goto a4
	}
aa:
	ei = m.G33
	cf = base.B2i32(q == ei)
	goto T
a4:
	cc = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cc {
		cf = cc
		goto T
	}
	al = 261
	am = d
	an = c
	goto g
a:
	cE = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[20])))
	aH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[27])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aH, ex)
	a = m.M
	if O == 0 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		l = O
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cF + 1
	l = O
ab:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G32
	if eB == eC {
		goto a6
	}
	cM = b + 36
	P = l
	A = 0
	cN = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	cO = Fn3280(m, P, cM, cN)
	a = m.M
	if A == 0 {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	if cO == 0 {
		goto s
	}
	S = cO
	T = f
	U = o
	V = n
	goto A
ad:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	n = cB
	o = cD
	goto a
a0:
	eo = m.G33
	if d == eo {
		goto ae
	}
	ep = m.G34
	if d == ep {
		goto ae
	}
	eq = m.G5
	if d != eq {
		goto a8
	}
ae:
	er = m.G33
	cr = base.B2i32(d == er)
a9:
	if cr == 0 {
		goto ba
	}
	n = c
	o = d
	goto a
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	el = m.G34
	cm = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cm {
		goto bb
	}
	em = m.G34
	*(*int32)(unsafe.Add(a, uint32(em))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	en = m.G34
	if 1073741823 < cn {
		n = aj
		o = en
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	cp = m.G34
	if co == 0 {
		cB = aj
		cC = d
		cD = cp
		goto ad
	}
	n = aj
	o = cp
	goto a
a8:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto a9
	}
	al = 264
	am = d
	an = c
	goto g
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
bc:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	et = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[28])))
	if r == 0 {
		cy = c
		goto bd
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ct + 1
be:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[29])))
	ak = m.Env.PyObject_VectorcallMethod(m, ev, b+32, int32(-2147483647), r)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto ah
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	if ak != 0 {
		goto bf
	}
	cy = 0
bd:
	aK = 0
	aL = cy
	aM = c
	aN = 265
	goto S
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cz <= 1073741823) {
		n = ak
		o = d
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		n = ak
		o = d
		goto a
	}
	cB = ak
	cC = c
	cD = d
	goto ad
a5:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bg
	}
	ey = m.G8
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cG, ez)
	a = m.M
	if eA == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cH = Fn3285(m, aH)
	a = m.M
	if cH == 0 {
		goto s
	}
	l = cH
	goto ab
a6:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cI + 1
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	cM = b + 32
	P = aI
	A = aJ
	cN = 3
	goto a7
}
func Fn4264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, v, H, w, I, av, aw, x, J, y, K int32
	var n, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, g, h int32
	var aD, aE, aF, aG, Q, R, o, C, D, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, E, aL, ab, aM, p, ac, ad, i int32
	var ae, af, ag, ah, ai, aj, e, q, ak, al, r, am, an, j, s, aN int32
	var aO, aP, t, ao, ap, u, aq, ar, as, k int32
	var aQ, f int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 26280
	ax = m.G26
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+98397, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn4118(m, as+10431, 64, as+924)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 10451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 26280
	aN = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+98397, b+32)
	a = m.M
	goto b
r:
	j = g + 2
	goto a
s:
	j = g + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 56 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[33]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+911108+U<<2)+608))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aI = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aK = m.G2
	E = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
	p = Fn4248(m, aK+2133, aL, d, ab, ab, aM)
	a = m.M
	if p == 0 {
		i = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = p
		aj = d
		goto m
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		j = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto z
	}
	j = g + 1
	goto a
o:
	aA = m.G1
	aB = Fn4246(m, l3, G, b+56, b+72, l2, l, aA+10451)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn4246(m, l3, G, b+56, b+72, l2, l, av+10451)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto s
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn4118(m, ae+10431, 64, ae+924)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn6250(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, i, cL, aP, cM, cN, cO, aQ, aR, P, Q, aS, aT, aU, aV, aW int32
	var aX, ag, cP, cQ, cR, cS, ah, aY, ai, aZ, cT, a0, aj, cU, ak, cV int32
	var a1, al, a2, a3, am, a4, a5, an, R, ao, ap, a6, cW, a7, a8, S int32
	var cX, T, cY, a9, d, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, aq, dZ, d0, d1, d2, ar, d3, d4, ba, d5, d6, as int32
	var d7, U, bb, o, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, d8, at int32
	var I, B, d9, bm, au, bn, bo, C, bp, bq, br, bs, V, t, bt, ea int32
	var eb, D, bu, ec, ed, ee, bv, bw, bx, by, bz, ef, eg, g, E, j int32
	var bA, eh, ei, ej, bB, ek, el, em, en, eo, ep, bC, eq, er, bD, bE int32
	var bF, bG, es, et, u, eu, bH, ev, ew, ex, bI, bJ, bK, bL, F, bM int32
	var bN, ey, ez, eA, bO, bP, v, av, aw, l, p, n, bQ, bR, W, bS int32
	var bT, bU, c, b, eB, eC, eD, eE, eF, J, K, eG, X, bV, eH, Y int32
	var ax, L, ay, az, aA, eI, eJ, eK, eL, eM, bW, bX, aB, bY, eN, Z int32
	var bZ, q, aC, w, b0, k, b1, b2, aD, b3, b4, b5, b6, b7, b8, eO int32
	var eP, b9, ca, cb, G, f, H, aa, cc, cd, ce, cf, cg, ch, eQ, x int32
	var ab, ci, cj, eR, r, ck, eS, ac, aE, N, aF, aG, aH, eT, cl, cm int32
	var O, aI, eU, aJ, cn, co, cp, y, eV, eW, cq, aK, aL, eX, s, ad int32
	var aM, ae, cr, cs, aN, z, ct, cu, cv, cw, cx, eY, eZ, cy, e0, cz int32
	var cA, h, e1, e2, cB, A, e3, cC, cD, cE, cF, cG, e4, af, e5, cH int32
	var cI, e6, e7, cJ, aO int32
	var e8, e9, fa, fb, fc int64
	_, _, _, _ = cT, eu, eP, e3
	cK = m.G0
	i = cK - 240
	m.G0 = i
	cL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[37])))
	if aP == 0 {
		goto G
	}
	if aP != l0 {
		goto H
	}
	aO = 0
r:
	m.G0 = i + 240
	return aO
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ + 1
I:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[37]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[38]))) = P
	Q = 0
	if P == Q {
		v = Q
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
J:
	aT = m.G1
	aU = m.Env.PyImport_AddModuleRef(m, aT+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[39]))) = aU
	if aU == 0 {
		v = Q
		goto e
	}
	aV = m.G1
	aW = m.Env.PyImport_AddModuleRef(m, aV+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[40]))) = aW
	if aW == 0 {
		v = Q
		goto e
	}
	aX = 0
	ag = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	cR = m.Env.PyObject_SetAttrString(m, cP, ag+79331, cQ)
	a = m.M
	if cR < aX {
		v = aX
		goto e
	}
	cS = m.G7
	ah = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ah&-65536 == 51314688 {
		goto K
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(i+aY))) = int32(uint32(ah) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(ah)>>(uint(aY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai + 57883
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai + 50919
	aZ = i + 32
	cT = m.Env.PyOS_snprintf(m, aZ, int32(200), ai+70480, i)
	a = m.M
	a0 = 1
	aj = 0
	cU = m.Env.PyErr_WarnEx(m, aj, aZ, a0)
	a = m.M
	if cU < aj {
		c = aj
		b = a0
		goto a
	}
K:
	ak = 0
	cV = m.G1
	a1 = m.Env.PyTuple_New(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[41]))) = a1
	if a1 == ak {
		v = ak
		goto e
	}
	al = 0
	a2 = m.G1
	a3 = m.Env.PyBytes_FromStringAndSize(m, a2+99017, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[42]))) = a3
	if a3 == al {
		v = al
		goto e
	}
	am = 0
	a4 = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, a4+99017, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[43]))) = a5
	if a5 == am {
		c = am
		b = 1
		goto a
	}
	an = 0
	R = an
	ao = an
	ap = an
L:
	a6 = m.G1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a6+356944+R))))
	a7 = cW & 31
	a8 = 0
	S = m.Env.PyUnicode_DecodeUTF8(m, a6+357024+ao, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = S
	if S == a8 {
		T = S
		goto s
	}
	if uint32(ap) < 2 {
		T = S
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	T = cX
s:
	if T == 0 {
		goto M
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+930868+R+24))) = T
	a9 = ap + 1
	if a9 != 20 {
		R = R + 4
		ao = ao + a7
		ap = a9
		goto L
	}
	d = 0
	e = 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[44])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = d
		b = e
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[45])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = d
		b = e
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[46])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = d
		b = e
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[47])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = d
		b = e
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = d
		b = e
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[49])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = d
		b = e
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[50])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = d
		b = e
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[51])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = d
		b = e
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[52])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = d
		b = e
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[53])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = d
		b = e
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[54])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = d
		b = e
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[55])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = d
		b = e
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[56])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = d
		b = e
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[57])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = d
		b = e
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = d
		b = e
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[59])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = d
		b = e
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[60])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = d
		b = e
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[61])))
	dQ = m.Env.PyObject_Hash(m, dP)
	a = m.M
	if dQ == -1 {
		c = d
		b = e
		goto a
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[62])))
	dT = m.Env.PyObject_Hash(m, dS)
	a = m.M
	if dT == -1 {
		c = d
		b = e
		goto a
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[63])))
	dW = m.Env.PyObject_Hash(m, dV)
	a = m.M
	if dW == -1 {
		c = d
		b = e
		goto a
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[64])))
	if dY == 0 {
		goto N
	}
	aq = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[37])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[50])))
	d2 = m.Env.PyObject_SetAttr(m, dZ, d0, d1)
	a = m.M
	if d2 < 0 {
		goto g
	}
N:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto g
	}
	d3 = m.G1
	d4 = m.Env.PyDict_GetItemString(m, ar, d3+57883)
	a = m.M
	if d4 != 0 {
		goto O
	}
	ba = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
	d6 = m.Env.PyDict_SetItemString(m, ar, ba+57883, d5)
	a = m.M
	if d6 < 0 {
		goto g
	}
O:
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[38])))
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[46])))
	bb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	o = m.Env.PyImport_GetModule(m, bb)
	a = m.M
	if o == 0 {
		goto P
	}
	bc = m.Env.PyObject_HasAttrWithError(m, o, U)
	a = m.M
	if bc != 0 {
		goto Q
	}
	bd = 6
R:
	if bc == -1 {
		goto S
	}
	be = bd
T:
	switch be {
	default:
		t = o
	case 1, 2, 3, 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	}
X:
	bt = 1
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[46])))
	D = Fn6251(m, t, eb)
	a = m.M
	if D == 0 {
		av = bt
		aw = t
		goto j
	}
	bu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[38])))
	ed = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[47])))
	ee = m.Env.PyDict_SetItem(m, ec, ed, D)
	a = m.M
	if ee < 0 {
		l = bt
		p = t
		n = D
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto t
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto u
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bz = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[46])))
	eg = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	g = Fn6252(m, ef, eg)
	a = m.M
	if g != 0 {
		goto Y
	}
	c = 1
	b = 4
a:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[37])))
	if eC == 0 {
		goto Z
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[38])))
	if c^1|base.B2i32(eE == 0) != 0 {
		goto c
	}
	eF = m.G1
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[65])))
	if K == 0 {
		goto h
	}
	eG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[66])))
	if X < 1 {
		goto v
	}
	bV = X + -1
	eH = *(*int32)(unsafe.Add(a, uint32(K+bV<<3)+4))
	if eH < b {
		goto h
	}
	if X == 1 {
		goto v
	}
	Y = 0
	ax = bV
aa:
	L = int32(uint32(ax-Y)>>1) + Y
	ay = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+4))
	if b < ay {
		az = Y
		aA = L
		goto ab
	}
	if b <= ay {
		aB = L
		goto ac
	}
	az = L + 1
	aA = ax
ab:
	if az < aA {
		Y = az
		ax = aA
		goto aa
	}
	bW = L
	bX = ay
ad:
	aB = bW + base.B2i32(bX < b)
ac:
	if X <= aB {
		goto h
	}
	bY = K + aB<<3
	eN = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eN != b {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		h = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ + 1
	h = Z
b:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[38])))
	cB = 0
	A = m.Env.PyFrame_New(m, J, h, e2, cB)
	a = m.M
	if A == cB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = b
	e3 = m.Env.PyTraceBack_Here(m, A)
	a = m.M
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if A == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto c
	}
	cG = A
af:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c:
	e4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[37])))
	if af == 0 {
		goto d
	}
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[37]))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[37])))
	if e7 != 0 {
		goto ag
	}
	cJ = -1
ah:
	aO = cJ
	goto r
H:
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+96643)
	a = m.M
	aO = -1
	goto r
g:
	bU = 1
	c = bU
	b = bU
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	W = 1
	if n == 0 {
		c = W
		b = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		c = W
		b = l
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		c = W
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = W
	b = l
	goto a
j:
	l = av
	p = aw
	n = 0
	goto f
e:
	c = v
	b = 1
	goto a
M:
	v = 0
	goto e
k:
	if V == 0 {
		goto g
	}
	t = V
	goto X
y:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	V = bs
	goto k
i:
	at = 0
	I = m.Env.PyFrozenDict_New(m, at)
	a = m.M
	if I == at {
		goto g
	}
	B = m.Env.PyList_New(m, int32(1))
	a = m.M
	if B == 0 {
		C = at
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(d9))) = U
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bm {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bm + 1
ai:
	au = m.Env.PyImport_ImportModuleLevelObject(m, bb, d7, I, B, int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		C = au
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		C = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = au
l:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		V = C
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		V = C
		goto k
	}
	br = I
	bs = C
	goto y
P:
	bl = 1
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 != 0 {
		c = bl
		b = bl
		goto a
	}
	goto i
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto i
V:
	bf = 1
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		c = bf
		b = bf
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	bi = 1
	if bh != 0 {
		c = bi
		b = bi
		goto a
	}
	br = o
	bs = 0
	goto y
Q:
	bd = 0
	goto R
S:
	be = 5
	goto T
Y:
	E = 4
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		av = E
		aw = g
		goto j
	}
	bA = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[60])))
	ei = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	ej = m.Env.PyDict_SetItem(m, j, eh, ei)
	a = m.M
	if ej < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bB = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[61])))
	el = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[63])))
	em = m.Env.PyDict_SetItem(m, j, ek, el)
	a = m.M
	if em < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G23
	ep = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[48])))
	if en != eo {
		goto aj
	}
	eq = m.Env.PyDict_SetItem(m, g, bC, j)
	a = m.M
	bD = eq
ak:
	if bD < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	et = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[41])))
	u = Fn6253(m, es, et, g)
	a = m.M
	if u == 0 {
		av = E
		aw = g
		goto j
	}
	eu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	bH = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[38])))
	ew = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[46])))
	ex = m.Env.PyDict_SetItem(m, ev, ew, u)
	a = m.M
	if ex < 0 {
		l = E
		p = g
		n = u
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto B
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		goto g
	}
	bM = 0
	bN = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[38])))
	ez = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[56])))
	eA = m.Env.PyDict_SetItem(m, ey, ez, F)
	a = m.M
	if bM <= eA {
		goto al
	}
	l = 1
	p = F
	n = bM
	goto f
aj:
	er = m.Env.PyObject_SetItem(m, g, bC, j)
	a = m.M
	bD = er
	goto ak
al:
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(J)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = aC
	if q == aC {
		goto am
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b0 + 1
an:
	k = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if k == 0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
C:
	b2 = m.G1
	aD = m.Env.PyCode_NewEmpty(m, b2+2929, b2+57878, b)
	a = m.M
	if aD != 0 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto D
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if k == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 == 0 {
		cG = k
		goto af
	}
	goto c
v:
	eM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = 0
	bX = eM
	goto ad
Z:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI != 0 {
		goto d
	}
	eJ = m.G1
	eK = m.G3
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetString(m, eL, eJ+57878)
	a = m.M
	goto d
m:
	aa = *(*int32)(unsafe.Add(a, uint32(J)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = q
	if aa == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	if H == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	eQ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[65])))
	if x != 0 {
		goto ap
	}
	ab = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ab == 0 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ab))) = f
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[65]))) = ab
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[66]))) = 274877906945
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
	h = f
	goto b
am:
	b9 = 0
	ca = m.G1
	cb = m.Env.PyCode_NewEmpty(m, ca+2929, ca+57878, b)
	a = m.M
	if cb == b9 {
		goto c
	}
	G = b9
	f = cb
	H = aC
	goto m
ao:
	eO = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eO == k {
		G = k
		f = aD
		H = w
		goto m
	}
	eP = m.Env.PyException_SetTraceback(m, q, k)
	a = m.M
	G = k
	f = aD
	H = w
	goto m
ap:
	eR = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[66])))
	if r < 1 {
		goto F
	}
	ck = r + -1
	eS = *(*int32)(unsafe.Add(a, uint32(x+ck<<3)+4))
	if eS < b {
		y = r
		goto q
	}
	if r == 1 {
		goto F
	}
	ac = 0
	aE = ck
aq:
	N = int32(uint32(aE-ac)>>1) + ac
	aF = *(*int32)(unsafe.Add(a, uint32(x+N<<3)+4))
	if b < aF {
		aG = ac
		aH = N
		goto ar
	}
	if b <= aF {
		O = N
		goto as
	}
	aG = N + 1
	aH = aE
ar:
	if aG < aH {
		ac = aG
		aE = aH
		goto aq
	}
	cl = N
	cm = aF
at:
	O = cl + base.B2i32(cm < b)
as:
	if r <= O {
		y = O
		goto q
	}
	aI = x + O<<3
	eU = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if eU != b {
		y = O
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = f
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cn + 1
au:
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < co {
		h = f
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cp
	if cp != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	h = f
	goto b
q:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[67])))
	if r != eW {
		s = r
		ad = x
		goto av
	}
	cq = r + 64
	aK = m.Env.PyMem_Realloc(m, x, cq<<3)
	a = m.M
	if aK == 0 {
		h = f
		goto b
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[67]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[65]))) = aK
	eX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66])))
	s = eX
	ad = aK
av:
	if s <= y {
		cy = s
		goto aw
	}
	aM = (s - y) & 3
	if aM == 0 {
		aN = s
		goto ax
	}
	ae = s<<3 + ad + -8
	cr = aM
ay:
	e8 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ae+8))) = e8
	cs = cr + -1
	if cs != 0 {
		ae = ae + -8
		cr = cs
		goto ay
	}
	aN = s - aM
ax:
	if 4294967292 < uint32(y-s) {
		goto az
	}
	z = aN<<3 + ad + -32
	ct = aN
aA:
	cu = z + 24
	e9 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(z+32))) = e9
	cv = z + 16
	fa = *(*int64)(unsafe.Add(a, uint32(cv)))
	cw = z + 8
	fb = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = fb
	*(*int64)(unsafe.Add(a, uint32(cu))) = fa
	fc = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fc
	cx = ct + -4
	if y < cx {
		z = z + -32
		ct = cx
		goto aA
	}
az:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[66])))
	cy = eZ
aw:
	e0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[66]))) = cy + 1
	cz = ad + y<<3
	*(*int32)(unsafe.Add(a, uint32(cz))) = f
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	h = f
	goto b
F:
	eT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = 0
	cm = eT
	goto at
ag:
	cJ = 0
	goto ah
}
func Fn7109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dj, b, dk, aR, aS, a6, dl, dm, p, an, dn, do, dp, ao, a7 int32
	var c, dq, a8, dr, a9, ds, ap, dt, du, dv, ba, bb, dw, g, bc, dx int32
	var dy, bd, dz, dA, dB, f, Q, be, bf, dC, dD, dE, dF, bg, bh, aT int32
	var bi, q, bj, bk, dG, aU, dH, R, bl, bm, dI, dJ, dK, bn, h, dL int32
	var bo, dM, bp, dN, dO, i, aV, bq, br, dP, dQ, aW, aX, bs, bt, bu int32
	var bv, bw, S, A, bx, by, j, bz, bA, bB, bC, T, aY, d, dR, bD int32
	var dS, bE, dT, dU, B, bF, bG, bH, bI, dV, aZ, dW, U, bJ, bK, dX int32
	var dY, dZ, bL, k, bM, d0, a0, d1, V, bN, bO, d2, d3, d4, bP, r int32
	var bQ, d5, s, bR, d6, d7, e, bS, bT, bU, bV, bW, bX, bY, bZ, a1 int32
	var b0, b1, b2, b3, b4, b5, d8, a2, d9, W, b6, b7, ea, eb, ec, b8 int32
	var t, aq, ed, ee, ef, u, b9, eg, eh, v, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ei, ck, ej, cl, ek, el, cm, cn, co, cp, cq, ar int32
	var em, en, eo, w, cr, ep, eq, x, cs, ct, cu, cv, cw, er, cx, es int32
	var cy, et, eu, cz, cA, cB, cC, ev, cD, ew, cE, ex, ey, cF, cG, cH int32
	var cI, cJ, l, ez, eA, eB, cK, eC, cL, eD, eE, C, a3, cM, cN, eF int32
	var eG, cO, eH, cP, eI, eJ, D, cQ, cR, eK, eL, eM, cS, eN, cT, eO int32
	var cU, eP, eQ, X, eR, cV, eS, cW, eT, eU, as, cX, at, E, F, cY int32
	var au, av, aw, G, cZ, c0, c1, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, c2, c3, H, I, J, K, L, N, aK, aL, aM, aN int32
	var aO, aP, c4, c5, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c6, c7 int32
	var ai, O, P, n, c8, c9, da, a4, aj, ak, al, db, dc, y, z, dd int32
	var de, df, o, aQ, dg, dh, di, am int32
	var eV int64
	_, _ = dp, dv
	a5 = 0
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	dk = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	if l3 == a5 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto b
	}
	if aR == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 14621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 99017
	dt = m.G26
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ap+98397, b)
	a = m.M
b:
	di = m.G1
	Fn6945(m, di+14581, 213, di+2772)
	a = m.M
	am = 0
d:
	m.G0 = b + 96
	return am
r:
	if g == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G23
	dy = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[70])))
	if bc == dx {
		goto ab
	}
	dz = m.G18
	if bc != dz {
		goto ac
	}
ab:
	dA = Fn7087(m, g, bd)
	a = m.M
	f = dA
ad:
	if f != 0 {
		goto ae
	}
	Q = 0
	aD = 214
	aE = Q
	aF = g
	aG = Q
	aH = Q
	aI = Q
	aJ = Q
af:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		H = aD
		I = aE
		J = aG
		K = aH
		L = aI
		N = aJ
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c3
	if c3 != 0 {
		H = aD
		I = aE
		J = aG
		K = aH
		L = aI
		N = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	H = aD
	I = aE
	J = aG
	K = aH
	L = aI
	N = aJ
f:
	if L == 0 {
		Y = H
		Z = I
		aa = J
		ab = K
		ac = N
		goto j
	}
	aK = H
	aL = I
	aM = J
	aN = K
	aO = L
	aP = N
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c4 {
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aP
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c5
	if c5 != 0 {
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aP
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	ab = aN
	ac = aP
j:
	if ab == 0 {
		ai = Y
		O = Z
		P = aa
		n = ac
		goto g
	}
	ad = Y
	ae = Z
	af = aa
	ag = ab
	ah = ac
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		ai = ad
		O = ae
		P = af
		n = ah
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		ai = ad
		O = ae
		P = af
		n = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = ad
	O = ae
	P = af
	n = ah
g:
	if n == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	da = m.G1
	Fn6945(m, da+14581, ai, da+2772)
	a = m.M
	a4 = 0
	if O == a4 {
		y = P
		z = a4
		goto l
	}
	aj = O
	ak = P
	al = a4
t:
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < db {
		y = ak
		z = al
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dc
	if dc != 0 {
		y = ak
		z = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	y = ak
	z = al
l:
	if y == 0 {
		o = z
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dd {
		o = z
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = de
	if de != 0 {
		o = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = z
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		am = o
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dg {
		am = o
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dh
	if dh != 0 {
		am = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	am = o
	goto d
ah:
	dw = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	g = dw
	goto r
ai:
	if p == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	dq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[69])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if a9 == 0 {
		goto ah
	}
	ds = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	g = ds
	goto r
p:
	if l2 != 1 {
		goto aa
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	c = ao
	goto m
q:
	dl = m.G1
	dm = Fn7076(m, l3, l1+l2<<2, b+64, b+60, l2, aR, dl+14621)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dm < 0 {
		goto ai
	}
	if l2 != 0 {
		c = p
		goto m
	}
	if p != 0 {
		c = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 14621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 99017
	dn = m.G26
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, an+98397, b+32)
	a = m.M
	goto b
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < a6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = a6 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto q
e:
	df = m.G1
	Fn6945(m, df+14581, 214, df+2772)
	a = m.M
	o = 0
	goto h
ac:
	dB = m.Env.PyObject_GetItem(m, g, bd)
	a = m.M
	f = dB
	goto ad
ae:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	dC = m.G33
	if f == dC {
		goto v
	}
	dD = m.G34
	if f == dD {
		goto v
	}
	dE = m.G5
	if f != dE {
		goto al
	}
v:
	dF = m.G33
	bi = base.B2i32(f == dF)
am:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi != 0 {
		goto an
	}
	if 1073741823 < q {
		goto w
	}
	bj = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bk = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[71])))
	aU = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[72])))
	dH = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aU, dH)
	a = m.M
	if R == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		h = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bl + 1
	h = R
x:
	dL = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[73])))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bp == 0 {
		goto ap
	}
	dN = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, h, bo)
	a = m.M
	i = dN
aq:
	if i != 0 {
		goto ar
	}
	aV = 0
	ad = 214
	ae = aV
	af = aV
	ag = h
	ah = aV
	goto s
al:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bg <= bh {
		bi = bh
		goto am
	}
	aT = 0
	H = 214
	I = aT
	J = aT
	K = bg
	L = f
	N = aT
	goto f
a:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[74])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto as
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	B = dT
at:
	if B != 0 {
		goto au
	}
	E = 215
	F = 0
c:
	cY = m.G1
	Fn6945(m, cY+14581, E, cY+2772)
	a = m.M
	aj = d
	ak = F
	al = 0
	goto t
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aY
	goto a
an:
	if 1073741823 < q {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q == 0 {
		aY = f
		goto y
	}
	d = f
	goto a
ao:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto av
	}
	dI = m.G8
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bm, dJ)
	a = m.M
	if dK == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bn = Fn6948(m, aU)
	a = m.M
	if bn != 0 {
		h = bn
		goto x
	}
	goto e
ap:
	dO = m.Env.PyObject_GetAttr(m, h, bo)
	a = m.M
	i = dO
	goto aq
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dQ = m.G32
	if dP == dQ {
		goto aw
	}
	bw = b + 68
	S = i
	A = 0
	bx = -2147483648
ax:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	j = Fn6944(m, S, bw, bx)
	a = m.M
	if A == by {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if j == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	if T == 1073741823 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		d = j
		goto a
	}
	aY = j
	goto y
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bs + 1
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bt + 1
az:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bw = b + 64
	S = aW
	A = aX
	bx = 1
	goto ax
as:
	dU = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	B = dU
	goto at
o:
	if ay == 0 {
		H = ax
		I = d
		J = az
		K = aA
		L = aB
		N = aC
		goto f
	}
	aD = ax
	aE = d
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	goto af
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	c1 = 0
	ax = au
	ay = av
	az = aw
	aA = c1
	aB = c1
	aC = 0
	goto o
au:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if d != B {
		goto aA
	}
	l = 0
aB:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[75])))
	if eA == 0 {
		goto E
	}
	eB = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[76])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cL == 0 {
		goto aC
	}
	eD = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	C = eD
aD:
	a3 = 229
	if C == 0 {
		E = a3
		F = l
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	eF = m.G5
	if C == eF {
		goto aE
	}
	eG = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[77])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cP == 0 {
		goto aF
	}
	eI = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	D = eI
aG:
	if D == 0 {
		E = a3
		F = l
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	eK = m.G5
	if D != eK {
		goto E
	}
aE:
	eL = m.G42
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	cS = 0
	Fn6980(m, eM, cS, cS)
	a = m.M
	E = a3
	F = l
	goto c
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aH:
	bI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[71])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[78])))
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aZ, dW)
	a = m.M
	if U == 0 {
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		k = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ + 1
	k = U
H:
	bM = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[71])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[79])))
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d0, a0, d1)
	a = m.M
	if V == 0 {
		goto aJ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		r = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bN + 1
	r = V
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[81])))
	if s != 0 {
		goto aK
	}
	b0 = r
	b1 = d
	b2 = k
aL:
	b3 = 0
	ax = 216
	ay = b0
	az = b3
	aA = b3
	aB = b1
	aC = b2
	goto o
J:
	aK = cH
	aL = d
	aM = cI
	aN = 0
	aO = d
	aP = cJ
	goto ag
K:
	cG = 0
	cH = 216
	cI = cG
	cJ = cG
	goto J
aI:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	dX = m.G8
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bK, dY)
	a = m.M
	if dZ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn6948(m, aZ)
	a = m.M
	if bL == 0 {
		goto K
	}
	k = bL
	goto H
L:
	cH = 216
	cI = 0
	cJ = k
	goto J
aJ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aN
	}
	d2 = m.G8
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bO, d3)
	a = m.M
	if d4 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bP = Fn6948(m, a0)
	a = m.M
	if bP == 0 {
		goto L
	}
	r = bP
	goto I
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aP:
	b5 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[71])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[82])))
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d8, a2, d9)
	a = m.M
	if W == 0 {
		goto aQ
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		t = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	t = W
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aq = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	u = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[86])))
	if u != 0 {
		goto aR
	}
	ch = t
	ci = e
aS:
	cj = 0
	ax = 217
	ay = ch
	az = e
	aA = ci
	aB = cj
	aC = cj
	goto o
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bR + 1
aT:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[87])))
	e = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483645), s)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if e != 0 {
		goto aO
	}
	a1 = 0
	b0 = a1
	b1 = a1
	b2 = a1
	goto aL
R:
	ad = 221
	ae = d
	af = e
	ag = e
	ah = 0
	goto s
aQ:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aU
	}
	ea = m.G8
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b7, eb)
	a = m.M
	if ec == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b8 = Fn6948(m, a2)
	a = m.M
	if b8 == 0 {
		goto R
	}
	t = b8
	goto M
aV:
	ei = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[76])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if cl == 0 {
		goto aW
	}
	ek = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, v)
	a = m.M
	cm = ek
aX:
	cn = 0
	if cn <= cm {
		goto aY
	}
	au = 217
	av = cn
	aw = e
	G = v
	goto i
aR:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b9 + 1
aZ:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[88])))
	v = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483646), u)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v != 0 {
		goto aV
	}
	cg = 0
	ch = cg
	ci = cg
	goto aS
aW:
	el = m.Env.PyObject_SetAttr(m, c, ck, v)
	a = m.M
	cm = el
	goto aX
aY:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ar = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	w = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[92])))
	if w == 0 {
		cw = e
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a2:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[93])))
	x = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483646), w)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if x != 0 {
		goto a3
	}
	cw = 0
a1:
	ai = 223
	O = d
	P = e
	n = cw
	goto g
a3:
	er = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[77])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(es)+76))
	if cy == 0 {
		goto a4
	}
	et = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, c, cx, x)
	a = m.M
	cz = et
a5:
	cA = 0
	if cA <= cz {
		goto a6
	}
	au = 223
	av = cA
	aw = e
	G = x
	goto i
a4:
	eu = m.Env.PyObject_SetAttr(m, c, cx, x)
	a = m.M
	cz = eu
	goto a5
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ev = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[74])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ew)+76))
	if cE == 0 {
		goto a7
	}
	ex = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, d)
	a = m.M
	cF = ex
a8:
	if 0 <= cF {
		l = e
		goto aB
	}
	E = 228
	F = e
	goto c
a7:
	ey = m.Env.PyObject_SetAttr(m, c, cD, d)
	a = m.M
	cF = ey
	goto a8
E:
	eN = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[76])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cU == 0 {
		goto a9
	}
	eP = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	X = eP
ba:
	if X != 0 {
		goto bb
	}
	E = 230
	F = l
	goto c
aC:
	eE = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	C = eE
	goto aD
aF:
	eJ = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	D = eJ
	goto aG
a9:
	eQ = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	X = eQ
	goto ba
bb:
	eR = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[77])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cW == 0 {
		goto bc
	}
	eT = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	as = eT
bd:
	cX = 230
	if as != 0 {
		goto be
	}
	au = cX
	av = 0
	aw = l
	G = X
	goto i
bc:
	eU = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	as = eU
	goto bd
be:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		au = cX
		av = as
		aw = l
		G = X
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = X
	aj = d
	ak = l
	al = at
	goto t
}
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, cb, c, d, cc, cd, ap, ce, cf, cg, S, aq, ch, ci, ar, cj int32
	var ck, cl, e, cm, C, cn, co, T, cp, cq, cr, as, s, cs, ct, cu int32
	var cv, cw, U, at, au, cx, D, av, aw, V, ax, cy, cz, ay, cA, cB int32
	var cC, t, cD, N, az, cE, cF, cG, cH, aA, cI, aB, cJ, cK, aC, aD int32
	var aE, cL, aF, W, cM, aG, cN, cO, i, cP, aH, cQ, aI, X, cR, cS int32
	var aJ, cT, cU, cV, cW, aK, aL, aM, aN, aO, O, aP, aQ, cX, P, aR int32
	var cY, cZ, c0, aS, c1, c2, z, c3, c4, Y, Z, aT, aU, aV, aW, A int32
	var E, aX, aY, c5, F, aZ, a0, a1, a2, a3, a4, a5, a6, aa, a7, a8 int32
	var Q, a9, ba, ab, bb, c6, c7, bc, c8, c9, da, f, db, G, dc, dd int32
	var ac, de, df, dg, bd, u, dh, di, dj, dk, dl, ad, be, bf, dm, H int32
	var bg, bh, dn, bi, ae, do, bj, dp, dq, j, dr, bk, ds, bl, af, dt int32
	var du, bm, dv, dw, dx, dy, bn, o, bo, bp, dz, dA, dB, dC, bq, br int32
	var bs, bt, dD, B, bu, dE, dF, dG, dH, dI, dJ, dK, bv, bw, ag, bx int32
	var dL, dM, by, dN, dO, dP, g, dQ, I, dR, dS, ah, dT, dU, dV, bz int32
	var v, dW, dX, dY, dZ, d0, ai, bA, bB, d1, J, bC, bD, d2, bE, aj int32
	var d3, bF, d4, d5, k, d6, bG, d7, bH, ak, d8, d9, bI, ea, eb, ec int32
	var ed, bJ, p, bK, bL, ee, ef, eg, eh, bM, bN, bO, bP, al, bQ, ei int32
	var ej, bR, ek, el, em, h, en, K, eo, ep, am, eq, er, es, bS, w int32
	var et, eu, ev, ew, ex, an, bT, bU, ey, L, bV, bW, ez, bX, bY, eA int32
	var eB, eC, R, bZ, b0, b1, b2, eD, x, y, b3, b4, l, n, b5, b6 int32
	var q, r, b7, b8, b, eE, b9, eF, ca int32
	_, _, _, _ = cG, c0, dG, eC
	ao = 0
	cb = m.G0
	c = cb - 64
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cc {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		ca = ao
	}
aa:
	m.G0 = c + 64
	return ca
t:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ca = eF
	goto aa
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6958(m, l0)
	a = m.M
	goto t
a:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eE == 0 {
		goto f
	}
	b9 = m.G1
	Fn7090(m)
	a = m.M
	Fn6945(m, b9+66555, b, b9+2772)
	a = m.M
	goto f
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		b = r
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b = r
	goto a
u:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c6 = m.G23
	c7 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[94])))
	if bb == c6 {
		goto ab
	}
	c8 = m.G18
	if bb != c8 {
		goto ac
	}
ab:
	c9 = Fn7087(m, ab, bc)
	a = m.M
	f = c9
ad:
	if f != 0 {
		goto ae
	}
	b = 409
	goto a
Z:
	if l2 != 0 {
		goto u
	}
	b = 406
	goto a
Y:
	cd = m.G5
	if l2 == cd {
		goto af
	}
	ap = 401
	if l2 == 0 {
		b = ap
		goto a
	}
	ce = m.G1
	cf = m.G26
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+60006)
	a = m.M
	b = ap
	goto a
af:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = m.G23
	ci = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[94])))
	if aq == ch {
		goto ag
	}
	cj = m.G18
	if aq != cj {
		goto ah
	}
ag:
	ck = Fn7087(m, S, ar)
	a = m.M
	e = ck
ai:
	if e != 0 {
		goto aj
	}
	b = 403
	goto a
ah:
	cl = m.Env.PyObject_GetItem(m, S, ar)
	a = m.M
	e = cl
	goto ai
aj:
	cm = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[95])))
	cn = m.G5
	if C != cn {
		goto ak
	}
	co = m.G5
	if e != co {
		goto g
	}
	D = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if D == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cy = m.G23
	cz = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[96])))
	if ax == cy {
		goto al
	}
	cA = m.G18
	if ax != cA {
		goto am
	}
al:
	cB = Fn7087(m, V, ay)
	a = m.M
	t = cB
an:
	if t != 0 {
		goto ao
	}
	b = 404
	goto a
ap:
	cx = m.Env.PyUnicode_Equal(m, e, C)
	a = m.M
	D = base.B2i32(cx != 0)
	goto h
g:
	as = 403
	s = m.Env.PyObject_RichCompare(m, e, C, int32(2))
	a = m.M
	if s == 0 {
		q = e
		r = as
		goto c
	}
	cs = m.G33
	if s == cs {
		goto w
	}
	ct = m.G34
	if s == ct {
		goto w
	}
	cu = m.G5
	if s != cu {
		goto aq
	}
w:
	cv = m.G33
	U = base.B2i32(s == cv)
ar:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if 0 <= U {
		D = U
		goto h
	}
	q = e
	r = as
	goto c
ak:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = m.G12
	if T == cp {
		goto g
	}
	cq = m.G11
	if T != cq {
		goto as
	}
	if e != C {
		goto g
	}
	D = 1
	goto h
as:
	cr = m.G15
	if T != cr {
		goto g
	}
	if e != C {
		goto ap
	}
	D = 1
	goto h
aq:
	cw = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	U = cw
	goto ar
e:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(cX)+116))
	if P != 0 {
		goto at
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 66751
	cY = m.G9
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, aR+59457, c)
	a = m.M
	b = 406
	goto a
am:
	cC = m.Env.PyObject_GetItem(m, V, ay)
	a = m.M
	t = cC
	goto an
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(cD)+104))
	if N == 0 {
		az = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = az + 375
		cE = m.G9
		cF = *(*int32)(unsafe.Add(a, uint32(cE)))
		cG = m.Env.PyErr_Format(m, cF, az+59457, c+48)
		a = m.M
		q = t
		r = 404
		goto c
	}
	cH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[97])))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aB == 0 {
		goto au
	}
	cJ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, N, aA, t)
	a = m.M
	aC = cJ
av:
	if 0 <= aC {
		goto aw
	}
	q = t
	r = 404
	goto c
au:
	cK = m.Env.PyObject_SetAttr(m, N, aA, t)
	a = m.M
	aC = cK
	goto av
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	cL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[98])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aG == 0 {
		goto ax
	}
	cN = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, W, aF)
	a = m.M
	i = cN
ay:
	if i != 0 {
		goto az
	}
	b = 405
	goto a
ax:
	cO = m.Env.PyObject_GetAttr(m, W, aF)
	a = m.M
	i = cO
	goto ay
az:
	cP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[99])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if aI == 0 {
		goto aA
	}
	X = 405
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12836)
	a = m.M
	if cS != 0 {
		q = i
		r = X
		goto c
	}
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, i, aH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aJ != 0 {
		aL = aJ
		goto z
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		q = i
		r = X
		goto c
	}
	cU = m.G1
	cV = m.G28
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+47128)
	a = m.M
	q = i
	r = X
	goto c
z:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(aO)+148))
	*(*int32)(unsafe.Add(a, uint32(aO)+148)) = aL
	if O == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
aA:
	aK = m.Env.PyObject_Call(m, i, aH, int32(0))
	a = m.M
	if aK != 0 {
		aL = aK
		goto z
	}
	q = i
	r = 405
	goto c
at:
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		z = P
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+116))
	z = c2
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c4 = m.G32
	if c3 == c4 {
		goto aC
	}
	A = 0
	E = z
	aX = c + 60
	aY = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c5
	F = Fn6944(m, E, aX, aY)
	a = m.M
	if A == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	a3 = 406
	if F == 0 {
		b = a3
		goto a
	}
	a4 = Fn7103(m, l0, F, c+52)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if a4 == 1 {
		goto aE
	}
	if a4 != 0 {
		b = a3
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto u
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	A = Z
	E = Y
	aX = c + 56
	aY = 2
	goto aD
aE:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto t
ac:
	da = m.Env.PyObject_GetItem(m, ab, bc)
	a = m.M
	f = da
	goto ad
ae:
	db = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[100])))
	dc = m.G5
	if G != dc {
		goto aH
	}
	dd = m.G5
	if f != dd {
		goto i
	}
	H = 1
j:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if H == 0 {
		goto r
	}
	dn = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[98])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bj == 0 {
		goto aI
	}
	dp = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ae, bi)
	a = m.M
	j = dp
aJ:
	if j != 0 {
		goto aK
	}
	b = 410
	goto a
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		b = n
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = n
	goto a
aL:
	dm = m.Env.PyUnicode_Equal(m, f, G)
	a = m.M
	H = base.B2i32(dm != 0)
	goto j
i:
	bd = 409
	u = m.Env.PyObject_RichCompare(m, f, G, int32(2))
	a = m.M
	if u == 0 {
		l = f
		n = bd
		goto b
	}
	dh = m.G33
	if u == dh {
		goto G
	}
	di = m.G34
	if u == di {
		goto G
	}
	dj = m.G5
	if u != dj {
		goto aM
	}
G:
	dk = m.G33
	ad = base.B2i32(u == dk)
aN:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if 0 <= ad {
		H = ad
		goto j
	}
	l = f
	n = bd
	goto b
aH:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	de = m.G12
	if ac == de {
		goto i
	}
	df = m.G11
	if ac != df {
		goto aO
	}
	if f != G {
		goto i
	}
	H = 1
	goto j
aO:
	dg = m.G15
	if ac != dg {
		goto i
	}
	if f != G {
		goto aL
	}
	H = 1
	goto j
aM:
	dl = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	ad = dl
	goto aN
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		b = y
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = y
	goto a
k:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		goto f
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = b2 + 1
	goto f
s:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ez)+44))
	if bX != 0 {
		goto aP
	}
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bY + 50584
	eA = m.G9
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, bY+59457, c+16)
	a = m.M
	b = 419
	goto a
r:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dL = m.G23
	dM = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[94])))
	if bx == dL {
		goto aQ
	}
	dN = m.G18
	if bx != dN {
		goto aR
	}
aQ:
	dO = Fn7087(m, ag, by)
	a = m.M
	g = dO
aS:
	if g != 0 {
		goto aT
	}
	b = 414
	goto a
aI:
	dq = m.Env.PyObject_GetAttr(m, ae, bi)
	a = m.M
	j = dq
	goto aJ
aK:
	dr = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[101])))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if bl == 0 {
		goto aU
	}
	af = 410
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+12836)
	a = m.M
	if du != 0 {
		l = j
		n = af
		goto b
	}
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, j, bk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bm != 0 {
		o = bm
		goto I
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		l = j
		n = af
		goto b
	}
	dw = m.G1
	dx = m.G28
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+47128)
	a = m.M
	l = j
	n = af
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dz = m.G33
	if o == dz {
		goto K
	}
	dA = m.G34
	if o == dA {
		goto K
	}
	dB = m.G5
	if o != dB {
		goto aV
	}
K:
	dC = m.G33
	br = base.B2i32(o == dC)
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if br != 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(dD)+148))
	if B != 0 {
		goto aX
	}
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bu + 17254
	dE = m.G9
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, bu+59457, c+32)
	a = m.M
	b = 411
	goto a
aU:
	bn = m.Env.PyObject_Call(m, j, bk, int32(0))
	a = m.M
	if bn != 0 {
		o = bn
		goto I
	}
	l = j
	n = 410
	goto b
aV:
	bq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aW
	}
	x = o
	y = 410
	goto d
aX:
	dH = m.G33
	if B == dH {
		goto M
	}
	dI = m.G34
	if B == dI {
		goto M
	}
	dJ = m.G5
	if B != dJ {
		goto aY
	}
M:
	dK = m.G33
	bw = base.B2i32(B == dK)
aZ:
	if bw == 0 {
		goto s
	}
	goto r
aY:
	bv = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= bv {
		bw = bv
		goto aZ
	}
	b = 411
	goto a
aR:
	dP = m.Env.PyObject_GetItem(m, ag, by)
	a = m.M
	g = dP
	goto aS
aT:
	dQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[102])))
	dR = m.G5
	if I != dR {
		goto a0
	}
	dS = m.G5
	if g != dS {
		goto l
	}
	J = 1
m:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if J == 0 {
		goto O
	}
	d2 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[98])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bF == 0 {
		goto a1
	}
	d4 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, aj, bE)
	a = m.M
	k = d4
a2:
	if k != 0 {
		goto a3
	}
	b = 415
	goto a
a4:
	d1 = m.Env.PyUnicode_Equal(m, g, I)
	a = m.M
	J = base.B2i32(d1 != 0)
	goto m
l:
	bz = 414
	v = m.Env.PyObject_RichCompare(m, g, I, int32(2))
	a = m.M
	if v == 0 {
		x = g
		y = bz
		goto d
	}
	dW = m.G33
	if v == dW {
		goto P
	}
	dX = m.G34
	if v == dX {
		goto P
	}
	dY = m.G5
	if v != dY {
		goto a5
	}
P:
	dZ = m.G33
	ai = base.B2i32(v == dZ)
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if 0 <= ai {
		J = ai
		goto m
	}
	x = g
	y = bz
	goto d
a0:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dT = m.G12
	if ah == dT {
		goto l
	}
	dU = m.G11
	if ah != dU {
		goto a7
	}
	if g != I {
		goto l
	}
	J = 1
	goto m
a7:
	dV = m.G15
	if ah != dV {
		goto l
	}
	if g != I {
		goto a4
	}
	J = 1
	goto m
a5:
	d0 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ai = d0
	goto a6
O:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ei = m.G23
	ej = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[94])))
	if bQ == ei {
		goto a8
	}
	ek = m.G18
	if bQ != ek {
		goto a9
	}
a8:
	el = Fn7087(m, al, bR)
	a = m.M
	h = el
ba:
	if h != 0 {
		goto bb
	}
	b = 417
	goto a
a1:
	d5 = m.Env.PyObject_GetAttr(m, aj, bE)
	a = m.M
	k = d5
	goto a2
a3:
	d6 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[103])))
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d7)+64))
	if bH == 0 {
		goto bc
	}
	ak = 415
	d8 = m.G1
	d9 = m.Env.Py_EnterRecursiveCall(m, d8+12836)
	a = m.M
	if d9 != 0 {
		x = k
		y = ak
		goto d
	}
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, k, bG, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bI != 0 {
		p = bI
		goto R
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea != 0 {
		x = k
		y = ak
		goto d
	}
	eb = m.G1
	ec = m.G28
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+47128)
	a = m.M
	x = k
	y = ak
	goto d
R:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	ee = m.G33
	if p == ee {
		goto T
	}
	ef = m.G34
	if p == ef {
		goto T
	}
	eg = m.G5
	if p != eg {
		goto bd
	}
T:
	eh = m.G33
	bN = base.B2i32(p == eh)
be:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	if bN == 0 {
		goto s
	}
	goto O
bc:
	bJ = m.Env.PyObject_Call(m, k, bG, int32(0))
	a = m.M
	if bJ != 0 {
		p = bJ
		goto R
	}
	x = k
	y = 415
	goto d
bd:
	bM = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto be
	}
	l = p
	n = 415
	goto b
a9:
	em = m.Env.PyObject_GetItem(m, al, bR)
	a = m.M
	h = em
	goto ba
bb:
	en = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[104])))
	eo = m.G5
	if K != eo {
		goto bf
	}
	ep = m.G5
	if h != ep {
		goto n
	}
	L = 1
o:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if L == 0 {
		goto k
	}
	goto s
bg:
	ey = m.Env.PyUnicode_Equal(m, h, K)
	a = m.M
	L = base.B2i32(ey != 0)
	goto o
n:
	bS = 417
	w = m.Env.PyObject_RichCompare(m, h, K, int32(2))
	a = m.M
	if w == 0 {
		l = h
		n = bS
		goto b
	}
	et = m.G33
	if w == et {
		goto W
	}
	eu = m.G34
	if w == eu {
		goto W
	}
	ev = m.G5
	if w != ev {
		goto bh
	}
W:
	ew = m.G33
	an = base.B2i32(w == ew)
bi:
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if an < 0 {
		l = h
		n = bS
		goto b
	}
	L = an
	goto o
bf:
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = m.G12
	if am == eq {
		goto n
	}
	er = m.G11
	if am != er {
		goto bj
	}
	if h != K {
		goto n
	}
	L = 1
	goto o
bj:
	es = m.G15
	if am != es {
		goto n
	}
	if h != K {
		goto bg
	}
	L = 1
	goto o
bh:
	ex = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	an = ex
	goto bi
aP:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	R = Fn6944(m, bX, c+56|4, -2147483648)
	a = m.M
	if R == 0 {
		b = 419
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto k
}
func Fn7798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var de, b, bc, df, ak, bd, aJ, be, aK, bf, dg, dh, aL, bg, aM, bh int32
	var al, di, dj, dk, dl, dm, bi, aN, aO, bj, dn, bk, bl, aP, L, N int32
	var do, dp, dq, dr, bm, c, bn, O, bo, ds, dt, p, bp, du, am, dv int32
	var bq, dw, dx, aQ, dy, dz, dA, aR, br, W, dB, dC, an, aS, dD, bs int32
	var bt, ao, aT, aU, aV, d, X, bu, bv, bw, dE, aW, dF, Y, bx, by int32
	var dG, dH, dI, bz, dJ, dK, dL, dM, ap, q, dN, bA, dO, bB, dP, dQ int32
	var D, bC, bD, bE, bF, bG, bH, bI, dR, dS, bJ, bK, dT, dU, bL, dV int32
	var bM, dW, dX, s, dY, bN, bO, aq, dZ, d0, d1, bP, g, bQ, bR, d2 int32
	var ar, as, d3, d4, d5, bS, i, d6, bT, aX, d7, bU, d8, d9, t, ea int32
	var at, eb, ec, ed, bV, u, bW, bX, aY, ee, ef, eg, bY, bZ, eh, ei int32
	var ej, aZ, a0, a1, a2, b0, Z, b1, b2, b3, b4, b5, b6, ek, el, aa int32
	var b7, b8, au, b9, ca, cb, a3, a4, a5, cc, P, E, Q, R, S, T int32
	var cd, ce, ab, ac, ad, ae, af, cf, cg, U, em, en, ag, ah, ch, ci int32
	var a6, a7, cj, ck, v, F, av, aw, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, e, eo, cu, ep, cv, eq, er, f, cw, ax, es, et, j, cx, cy int32
	var V, eu, ev, cz, cA, cB, ew, ay, a8, cC, h, ex, cD, ey, ez, a9 int32
	var cE, eA, eB, eC, eD, ba, cF, az, cG, cH, cI, cJ, w, r, x, y int32
	var z, cK, cL, k, l, cM, aA, aB, aC, aD, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, A, n, B, o, G, cW, cX, cY, cZ, c0, bb, H, I int32
	var J, c1, c2, K, C, c3, c4, aE, c5, c6, aF, c7, c8, ai, aG, eE int32
	var eF, eG, aH, c9, da, aI, db, dc, dd, aj int32
	var eH int64
	_, _, _ = dk, dM, eG
	de = m.G0
	b = de - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bc = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	eH = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	if l3 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto e
	}
	if ak == 0 {
		goto u
	}
	bd = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto v
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 48055
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 26280
	di = m.G26
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, al+98397, b+16)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dc
	if dc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	dd = m.G1
	Fn7660(m, dd+48036, 349, dd+1735)
	a = m.M
	aj = 0
g:
	m.G0 = b + 128
	return aj
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c9 {
		goto f
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = da
	if da != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG + 48055
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG + 26280
	eE = m.G26
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, aG+98397, b+48)
	a = m.M
	goto e
ag:
	ai = L + 2
	goto d
ah:
	ai = L + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ai:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bo = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[108])))
	p = Fn7643(m, dt, b+96, 1)
	a = m.M
	if p != 0 {
		goto aj
	}
	bp = m.G1
	Fn7660(m, bp+48036, 352, bp+1735)
	a = m.M
	K = c
	C = 0
i:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		aj = C
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c7 {
		aj = C
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c8
	if c8 != 0 {
		aj = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aj = C
	goto g
x:
	bi = (2 - l2) & 3
	if bi == 0 {
		aP = l2
		goto ak
	}
	aN = l2
	aO = b + 80 + l2<<2
	bj = bi
al:
	dn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dn == 0 {
		ai = aN
		goto d
	}
	bk = aN + 1
	bl = bj + -1
	if bl != 0 {
		aN = bk
		aO = aO + 4
		bj = bl
		goto al
	}
	aP = bk
ak:
	if uint32(l2+1) < 3 {
		goto h
	}
	L = aP
	N = b + 80 + aP<<2
am:
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if do == 0 {
		ai = L
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dp != 0 {
		goto an
	}
	ai = L + 1
	goto d
ad:
	dl = m.G1
	dm = Fn7760(m, l3, bd, b+96, b+80, l2, ak, dl+48055)
	a = m.M
	if dm < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	goto h
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	dg = m.G1
	dh = Fn7760(m, l3, bd, b+96, b+80, l2, ak, dg+48055)
	a = m.M
	if dh < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto v
an:
	dq = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dq == 0 {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dr == 0 {
		goto ah
	}
	bm = L + 4
	if bm != 2 {
		L = bm
		N = N + 16
		goto am
	}
	goto h
aj:
	du = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[107])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bq == 0 {
		goto as
	}
	dw = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, p, am)
	a = m.M
	aQ = dw
at:
	if aQ != 0 {
		d = aQ
		goto au
	}
	dy = m.G4
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_ExceptionMatches(m, dz)
	a = m.M
	if dA == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aR = 0
	br = m.Env.PyModule_GetName(m, p)
	a = m.M
	if br == aR {
		goto z
	}
	W = m.Env.PyUnicode_FromString(m, br)
	a = m.M
	if W == 0 {
		goto z
	}
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[109])))
	an = m.Env.PyUnicode_Concat(m, W, dC)
	a = m.M
	if an == 0 {
		bs = W
		goto A
	}
	aS = m.Env.PyUnicode_Concat(m, an, am)
	a = m.M
	if aS != 0 {
		goto av
	}
	ao = aR
	aT = W
	aU = an
	aV = 0
B:
	Fn7631(m, aV)
	a = m.M
	Fn7631(m, aU)
	a = m.M
	Fn7631(m, aT)
	a = m.M
	if ao == 0 {
		goto y
	}
	d = ao
au:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	if X == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	bw = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[110])))
	aW = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[111])))
	dF = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aW, dF)
	a = m.M
	if Y == 0 {
		goto aw
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bx {
		q = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bx + 1
	q = Y
D:
	dN = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[112])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bB == 0 {
		goto ax
	}
	dP = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, q, bA)
	a = m.M
	D = dP
ay:
	if D != 0 {
		goto az
	}
	a3 = q
	a4 = 0
	a5 = 353
E:
	cc = 0
	P = cc
	E = a3
	Q = d
	R = a4
	S = cc
	T = a5
j:
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto F
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if R == 0 {
		A = c
		n = P
		B = Q
		o = S
		G = T
		goto c
	}
	ab = P
	ac = Q
	ad = R
	ae = S
	af = T
G:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		A = c
		n = ab
		B = ac
		o = ae
		G = af
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		A = c
		n = ab
		B = ac
		o = ae
		G = af
		goto c
	}
	cQ = c
	cR = ab
	cS = ac
	cT = ad
	cU = ae
	cV = af
aA:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	A = cQ
	n = cR
	B = cS
	o = cU
	G = cV
c:
	if o == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto o
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cX
	if cX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	c0 = m.G1
	Fn7660(m, c0+48036, G, c0+1735)
	a = m.M
	bb = 0
	if B == bb {
		K = A
		C = bb
		goto i
	}
	H = A
	I = bb
	J = B
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		K = H
		C = I
		goto i
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		K = H
		C = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = H
	C = I
	goto i
as:
	dx = m.Env.PyObject_GetAttr(m, p, am)
	a = m.M
	aQ = dx
	goto at
H:
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cN <= 1073741823 {
		goto aB
	}
	A = aA
	n = 0
	B = d
	o = aC
	G = aD
	goto c
a:
	cM = m.G1
	Fn7660(m, cM+48036, l, cM+1735)
	a = m.M
	H = k
	I = 0
	J = d
	goto k
b:
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	if x != 0 {
		aA = w
		aB = x
		aC = y
		aD = z
		goto H
	}
	A = w
	n = 0
	B = d
	o = y
	G = z
	goto c
J:
	eo = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[113])))
	ep = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cv == 0 {
		goto aC
	}
	eq = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, O, cu)
	a = m.M
	f = eq
aD:
	if f != 0 {
		goto aE
	}
	k = e
	l = 359
	goto a
q:
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = m.G32
	if em == en {
		goto aF
	}
	v = 0
	F = d
	av = b + 100
	aw = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	cl = Fn7646(m, F, av, aw)
	a = m.M
	if v == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto K
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	if cl != 0 {
		goto aG
	}
	k = c
	l = 354
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	dJ = m.G1
	dK = m.G3
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, dJ+88282, b)
	a = m.M
	ap = 0
	P = ap
	E = p
	Q = ap
	R = ap
	S = ap
	T = 352
	goto j
A:
	bt = 0
	ao = aR
	aT = bs
	aU = bt
	aV = bt
	goto B
z:
	bs = 0
	goto A
av:
	dD = m.Env.PyImport_GetModule(m, aS)
	a = m.M
	ao = dD
	aT = W
	aU = an
	aV = aS
	goto B
aw:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto M
	}
	dG = m.G8
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, by, dH)
	a = m.M
	if dI != 0 {
		goto aH
	}
	k = c
	l = 353
	goto a
M:
	bz = Fn7656(m, aW)
	a = m.M
	if bz != 0 {
		q = bz
		goto D
	}
	k = c
	l = 353
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ax:
	dQ = m.Env.PyObject_GetAttr(m, q, bA)
	a = m.M
	D = dQ
	goto ay
az:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bE = m.Env.PyObject_IsInstance(m, c, D)
	a = m.M
	if bE == -1 {
		bF = 0
		w = c
		r = D
		x = bF
		y = bF
		z = 353
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if bE == 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
aJ:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G11
	if dR != dS {
		goto aK
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		U = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
	U = c
	goto q
aI:
	dT = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch dT + 1 {
	case 0:
		k = c
		l = 355
		goto a
	case 1:
		goto aL
	default:
		e = c
		goto J
	}
aK:
	bK = m.Env.PyNumber_Long(m, c)
	a = m.M
	if bK != 0 {
		U = bK
		goto q
	}
	aA = c
	aB = d
	aC = 0
	aD = 354
	goto H
aL:
	dU = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[114])))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bM == 0 {
		goto aM
	}
	dW = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, O, bL)
	a = m.M
	s = dW
aN:
	if s != 0 {
		goto aO
	}
	k = c
	l = 358
	goto a
aM:
	dX = m.Env.PyObject_GetAttr(m, O, bL)
	a = m.M
	s = dX
	goto aN
aO:
	dY = m.G1
	bN = 358
	bO = 0
	aq = m.Env.PyObject_Str(m, s)
	a = m.M
	if aq == 0 {
		ab = 0
		ac = d
		ad = s
		ae = bO
		af = bN
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[115])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d1 = m.G15
	if d0 == d1 {
		g = aq
		goto P
	}
	bP = Fn7796(m, aq, dZ)
	a = m.M
	if bP != 0 {
		g = bP
		goto P
	}
	ab = 0
	ac = d
	ad = s
	ae = bO
	af = bN
	goto G
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	d2 = m.G1
	ar = 358
	as = m.Env.PyObject_Repr(m, c)
	a = m.M
	if as == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[115])))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	d5 = m.G15
	if d4 == d5 {
		i = as
		goto aP
	}
	bS = Fn7796(m, as, d3)
	a = m.M
	if bS == 0 {
		goto R
	}
	i = bS
aP:
	d6 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[114])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bU == 0 {
		goto aQ
	}
	d8 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aX, bT)
	a = m.M
	t = d8
aR:
	if t == 0 {
		a3 = g
		a4 = i
		a5 = ar
		goto E
	}
	ea = m.G1
	at = m.Env.PyObject_Str(m, t)
	a = m.M
	if at != 0 {
		goto aS
	}
	P = 0
	E = g
	Q = d
	R = i
	S = t
	T = ar
	goto j
R:
	a3 = g
	a4 = 0
	a5 = ar
	goto E
aQ:
	d9 = m.Env.PyObject_GetAttr(m, aX, bT)
	a = m.M
	t = d9
	goto aR
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[115])))
	ec = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ed = m.G15
	if ec == ed {
		u = at
		goto S
	}
	bV = Fn7796(m, at, eb)
	a = m.M
	if bV != 0 {
		u = bV
		goto S
	}
	P = 0
	E = g
	Q = d
	R = i
	S = t
	T = ar
	goto j
S:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	aY = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	eh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = 25
	a0 = 31
	a1 = 2
	a2 = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Z = Fn7797(m, b+96, 6, eh+ei+ej+44, bZ<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(bZ)>>(uint(a1)%32))&a2|(bY<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(bY)>>(uint(a1)%32))&a2)|(b0<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(b0)>>(uint(a1)%32))&a2))
	a = m.M
	if Z == 0 {
		P = u
		E = g
		Q = d
		R = i
		S = 0
		T = 357
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ek = m.G26
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aa = Fn7646(m, el, b+92, -2147483647)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	au = 356
	if aa == 0 {
		k = c
		l = au
		goto a
	}
	b9 = 0
	Fn7692(m, aa, b9, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		k = c
		l = au
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		k = c
		l = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = c
	l = au
	goto a
aF:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ch {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch + 1
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
aU:
	a6 = 2
	a7 = b + 96
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		v = ah
		F = ag
		av = a7
		aw = a6
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		v = ah
		F = ag
		av = a7
		aw = a6
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = ah
	F = ag
	av = a7
	aw = a6
	goto r
aG:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	e = cl
	goto J
aC:
	er = m.Env.PyObject_GetAttr(m, O, cu)
	a = m.M
	f = er
	goto aD
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + 1
aV:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	j = m.Env.PyObject_VectorcallMethod(m, et, b+96, int32(-2147483647), ax)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	V = 359
	if j == 0 {
		w = e
		r = f
		x = 0
		y = ax
		z = V
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = m.G16
	if eu != ev {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if cz <= 1073741823 {
		goto aX
	}
	h = j
t:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ex)+64))
	if cD == 0 {
		goto aY
	}
	ey = m.G1
	ez = m.Env.Py_EnterRecursiveCall(m, ey+12836)
	a = m.M
	if ez != 0 {
		w = e
		r = f
		x = h
		y = ax
		z = V
		goto b
	}
	a9 = 0
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, f, h, a9)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE != 0 {
		az = cE
		goto aa
	}
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA != 0 {
		w = e
		r = f
		x = h
		y = a9
		z = V
		goto b
	}
	eB = m.G1
	eC = m.G28
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	m.Env.PyErr_SetString(m, eD, eB+47128)
	a = m.M
	w = e
	r = f
	x = h
	y = a9
	z = V
	goto b
ab:
	if 1073741823 < a8 {
		h = ay
		goto t
	}
	cC = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		h = ay
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = ay
	goto t
aW:
	cB = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if cB != 0 {
		goto aZ
	}
	w = e
	r = f
	x = 0
	y = j
	z = V
	goto b
aX:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	ay = j
	a8 = cA
	goto ab
aZ:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = cB
	a8 = ew
	goto ab
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		H = e
		I = az
		J = d
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		H = e
		I = az
		J = d
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = e
	I = az
	J = d
	goto k
aY:
	ba = 0
	cF = m.Env.PyObject_Call(m, f, h, ba)
	a = m.M
	if cF == ba {
		w = e
		r = f
		x = h
		y = ba
		z = V
		goto b
	}
	az = cF
	goto aa
aB:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO
	cP = 0
	if cO != 0 {
		A = aA
		n = cP
		B = d
		o = aC
		G = aD
		goto c
	}
	cQ = aA
	cR = cP
	cS = d
	cT = aB
	cU = aC
	cV = aD
	goto aA
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, aA, cy, I, aB, ag, aC, ah, aD, cz, cA, ai, aE, aj, aF int32
	var J, cB, cC, cD, cE, cF, aG, ak, al, aH, cG, aI, aJ, am, q, r int32
	var cH, cI, cJ, cK, aK, o, e, an, aL, h, cL, ao, cM, y, aM, aN int32
	var cN, cO, cP, aO, n, aP, K, aQ, aR, L, aS, cQ, cR, cS, aT, cT int32
	var i, cU, cV, N, O, aU, aV, aW, aX, aY, aZ, z, s, a0, a1, a2 int32
	var a3, a4, a5, ap, cW, a6, P, a7, cX, cY, cZ, a8, c0, a9, ba, c1 int32
	var aq, c2, A, bb, bc, c3, c4, c5, bd, j, c6, c7, ar, as, be, bf int32
	var bg, bh, bi, bj, B, t, C, bk, bl, bm, bn, p, c8, c9, da, Q int32
	var R, bo, bp, bq, br, bs, bt, u, D, bu, bv, bw, bx, by, bz, bA int32
	var bB, db, dc, dd, bC, S, bD, de, df, dg, bE, dh, f, di, dj, bF int32
	var at, bG, dk, dl, dm, v, bH, dn, do, dp, dq, dr, ds, dt, bI, bJ int32
	var au, av, bK, bL, bM, du, dv, dw, dx, T, bN, U, bO, dy, dz, dA int32
	var bP, dB, k, dC, dD, bQ, aw, dE, dF, bR, dG, dH, dI, V, ax, bS int32
	var bT, bU, bV, bW, E, ay, bX, W, bY, bZ, b0, b1, b2, b3, dJ, dK int32
	var X, az, b4, b5, b6, b7, b8, F, w, b9, Y, ca, cb, cc, cd, ce int32
	var cf, cg, c, d, Z, ch, ci, x, l, aa, cj, ck, cl, cm, cn, g int32
	var ab, co, cp, ac, cq, cr, G, ad, dL, dM, dN, ae, cs, ct, af, cu int32
	var cv, cw, H int32
	var dO int64
	_, _, _, _, _, _, _ = cD, cS, cZ, dg, dp, dA, dN
	cx = m.G0
	b = cx - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aA = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	dO = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	if l3 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto s
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 65926
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 26280
	cB = m.G26
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, J+98397, b+80)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	cw = m.G1
	Fn7660(m, cw+65887, 697, cw+1735)
	a = m.M
	H = 0
g:
	m.G0 = b + 176
	return H
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad + 65926
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad + 26280
	dL = m.G26
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ad+98397, b+112)
	a = m.M
	goto e
T:
	G = q + 2
	goto c
U:
	G = q + 3
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+148))
	e = *(*int32)(unsafe.Add(a, uint32(b)+144))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	aL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[110])))
	ao = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[122])))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ao, cM)
	a = m.M
	if y == an {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		n = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
	n = y
u:
	aP = m.Env.PyObject_IsInstance(m, o, n)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if aP == -1 {
		goto W
	}
	if 1073741823 < K {
		goto v
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aP == 0 {
		goto X
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if L != 0 {
		goto Y
	}
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 35472
	cQ = m.G9
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, aS+59457, b+64)
	a = m.M
	c = 699
	d = aR
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		x = c
		l = d
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		x = c
		l = d
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		x = c
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	x = c
	l = d
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aa == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cn = m.G1
	Fn7660(m, cn+65887, x, cn+1735)
	a = m.M
	g = 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ab == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ac == 0 {
		H = g
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		H = g
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	H = g
	goto g
w:
	aG = (2 - l2) & 3
	if aG == 0 {
		am = l2
		goto Z
	}
	ak = l2
	al = b + 144 + l2<<2
	aH = aG
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if cG == 0 {
		G = ak
		goto c
	}
	aI = ak + 1
	aJ = aH + -1
	if aJ != 0 {
		ak = aI
		al = al + 4
		aH = aJ
		goto aa
	}
	am = aI
Z:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = am
	r = b + 144 + am<<2
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if cH == 0 {
		G = q
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cI != 0 {
		goto ac
	}
	G = q + 1
	goto c
Q:
	cE = m.G1
	cF = Fn7760(m, l3, aB, b+152, b+144, l2, I, cE+65926)
	a = m.M
	if cF < 0 {
		goto e
	}
	goto w
s:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	goto h
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ah
	cz = m.G1
	cA = Fn7760(m, l3, aB, b+152, b+144, l2, I, cz+65926)
	a = m.M
	if cA < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto w
R:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	goto t
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cJ == 0 {
		goto T
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cK == 0 {
		goto U
	}
	aK = q + 4
	if aK != 2 {
		q = aK
		r = r + 16
		goto ab
	}
	goto h
x:
	c = 698
	d = 0
	goto a
V:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ah
	}
	cN = m.G8
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aN, cO)
	a = m.M
	if cP == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aO = Fn7656(m, ao)
	a = m.M
	if aO == 0 {
		goto x
	}
	n = aO
	goto u
m:
	c = 701
	d = 0
	goto a
n:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = m.G32
	if dJ == dK {
		goto ai
	}
	b8 = b + 156
	F = f
	w = 0
	b9 = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	ca = Fn7646(m, F, b8, b9)
	a = m.M
	if w == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if ca != 0 {
		g = ca
		goto b
	}
	c = 703
	d = 0
	goto a
A:
	if bL == 0 {
		goto ak
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	du = m.G14
	if bM == du {
		goto B
	}
	dv = m.G14
	dw = m.Env.PyType_IsSubtype(m, bM, dv)
	a = m.M
	if dw != 0 {
		goto B
	}
ak:
	dx = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[123])))
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		g = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + 1
	g = T
	goto b
W:
	au = 698
	av = 0
	if 1073741823 < K {
		c = au
		d = av
		goto a
	}
	bK = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		c = au
		d = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = au
	d = av
	goto a
X:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if cW&1 == 0 {
		goto al
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if P != 0 {
		goto am
	}
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7 + 35472
	cX = m.G9
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, a7+59457, b+48)
	a = m.M
	c = 701
	d = a6
	goto a
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		i = L
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = cT
an:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G32
	if cU == cV {
		goto ao
	}
	aY = -2147483646
	aZ = b + 156
	z = i
	s = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	a0 = Fn7646(m, z, aZ, aY)
	a = m.M
	if s == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if a0 != 0 {
		g = a0
		goto b
	}
	c = 699
	d = a3
	goto a
ao:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aq:
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aY = 3
	aZ = b + 152
	z = O
	s = N
	goto ap
al:
	db = m.G12
	if ap == db {
		goto as
	}
	dc = m.G12
	dd = m.Env.PyType_IsSubtype(m, ap, dc)
	a = m.M
	if dd == 0 {
		goto at
	}
as:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S != 0 {
		goto au
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + 35454
	de = m.G9
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, bD+59457, b)
	a = m.M
	c = 703
	d = bC
	goto a
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		a9 = P
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a8 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a9 = c0
av:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	ba = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[110])))
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[122])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aq, c2)
	a = m.M
	if A == 0 {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		j = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	j = A
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = m.G32
	if c6 == c7 {
		goto ax
	}
	bi = -2147483647
	bj = b + 156
	B = j
	t = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	C = Fn7646(m, B, bj, bi)
	a = m.M
	if t == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if C == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c9 = m.G32
	if c8 == c9 {
		goto az
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bs = -2147483646
	bt = b + 156
	u = da
	D = p
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	bu = Fn7646(m, D, bt, bs)
	a = m.M
	if u == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bB
	if bu != 0 {
		g = bu
		goto b
	}
	x = 701
	l = bB
	goto d
aw:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aB
	}
	c3 = m.G8
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bc, c4)
	a = m.M
	if c5 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bd = Fn7656(m, aq)
	a = m.M
	if bd == 0 {
		goto m
	}
	j = bd
	goto E
ax:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bf + 1
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bi = 2
	bj = b + 152
	B = ar
	t = as
	goto ay
az:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bp + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bs = 3
	bt = b + 152
	u = Q
	D = R
	goto aA
at:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v != 0 {
		goto aG
	}
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH + 5204
	dn = m.G9
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bH+59457, b+16)
	a = m.M
	c = 704
	d = 0
	goto a
au:
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		f = S
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bE + 1
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = dh
aH:
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dj = m.G12
	if di != dj {
		goto aI
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bF + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	goto n
aI:
	at = Fn7846(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	bG = 703
	if at == 0 {
		c = bG
		d = f
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dl = m.G12
	if dk == dl {
		goto n
	}
	dm = Fn7847(m, b+168)
	a = m.M
	if 0 <= dm {
		goto n
	}
	c = bG
	d = f
	goto a
aG:
	dq = m.G33
	if v == dq {
		goto K
	}
	dr = m.G34
	if v == dr {
		goto K
	}
	ds = m.G5
	if v != ds {
		goto aK
	}
K:
	dt = m.G33
	bL = base.B2i32(v == dt)
	goto A
aK:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if bI <= bJ {
		bL = bJ
		goto A
	}
	c = 704
	d = bI
	goto a
B:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U == 0 {
		bO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO + 35454
		dy = m.G9
		dz = *(*int32)(unsafe.Add(a, uint32(dy)))
		dA = m.Env.PyErr_Format(m, dz, bO+59457, b+32)
		a = m.M
		c = 705
		d = 0
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		k = U
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bP + 1
	dB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = dB
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dD = m.G12
	if dC != dD {
		goto aM
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
L:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G32
	if dH == dI {
		goto aO
	}
	bW = b + 156
	E = k
	ay = 0
	bX = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	bY = Fn7646(m, E, bW, bX)
	a = m.M
	Fn7631(m, ay)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bY != 0 {
		g = bY
		goto b
	}
	c = 705
	d = b1
	goto a
aM:
	aw = Fn7846(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	if aw == 0 {
		x = 705
		l = 0
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dF = m.G12
	if dE == dF {
		goto L
	}
	bR = 0
	dG = Fn7847(m, b+172)
	a = m.M
	if bR <= dG {
		goto L
	}
	c = 705
	d = bR
	goto a
aO:
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bS + 1
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bW = b + 152
	E = V
	ay = ax
	bX = 3
	goto aP
ai:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b5 + 1
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	b8 = b + 152
	F = az
	w = X
	b9 = 3
	goto aj
}
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dM, c, b, dN, dO, bd, dP, dQ, dR, be, dS, aH, dT, W, bf, bg int32
	var dU, dV, dW, bh, e, aj, ak, al, X, dX, dY, dZ, d0, bi, bj, bk int32
	var bl, am, bm, d1, d2, d3, d4, bn, bo, d5, aI, d6, Y, bp, bq, d7 int32
	var d8, d9, br, i, ea, eb, aJ, aK, bs, bt, bu, bv, Z, K, bw, bx int32
	var ec, ed, by, bz, bA, bB, bC, aL, bD, ee, aM, an, bE, bF, bG, ef int32
	var aN, eg, aa, bH, bI, eh, ei, ej, bJ, j, ek, el, aO, aP, bK, bL int32
	var bM, bN, L, w, bO, bP, em, en, eo, ep, eq, x, bQ, f, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, er, es, b1, b2, b3, b4, b5, ao int32
	var et, b6, eu, aQ, ap, aq, ar, b7, y, k, u, z, ab, N, as, v int32
	var at, au, O, ev, ew, b8, ex, aR, b9, aS, ca, cb, aT, aU, cc, cd int32
	var ey, ez, eA, ce, P, Q, R, S, cf, cg, ch, ci, aV, aW, cj, ck int32
	var cl, av, cm, cn, co, eB, aX, eC, ac, cp, cq, eD, eE, eF, cr, l int32
	var eG, eH, aY, aZ, cs, ct, cu, cv, cw, ad, T, cx, cy, cz, cA, cB int32
	var cC, aw, cD, cE, cF, cG, cH, n, eI, eJ, a0, a1, cI, cJ, cK, cL int32
	var cM, ae, U, cN, eK, A, cO, cP, cQ, cR, cS, eL, eM, cT, cU, ax int32
	var eN, cV, a2, af, d, B, C, eO, eP, cW, eQ, a3, cX, a4, cY, cZ int32
	var a5, a6, c0, c1, eR, eS, eT, c2, c3, c4, c5, c6, a7, c7, ay, c8 int32
	var c9, ag, eU, eV, eW, eX, da, db, dc, dd, eY, a8, eZ, ah, de, df int32
	var e0, e1, e2, dg, o, e3, e4, a9, ba, dh, di, dj, dk, dl, dm, ai int32
	var V, e5, g, dn, do, dp, dq, dr, e6, e7, e8, e9, ds, dt, du, dv int32
	var dw, dx, D, E, F, dy, p, q, r, s, t, az, aA, aB, aC, aD int32
	var dz, dA, G, H, I, J, dB, dC, dD, dE, dF, dG, bb, dH, fa, dI int32
	var aE, dJ, dK, h, bc, fb, dL, aF, aG int32
	var fc, fd int64
	dM = m.G0
	c = dM - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dN {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
		aG = 0
	}
j:
	m.G0 = c + 32
	return aG
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8289(m, l0)
	a = m.M
	aG = aF
	goto j
a:
	bc = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fb == bc {
		aF = bc
		goto e
	}
	dL = m.G1
	Fn8445(m)
	a = m.M
	Fn8278(m, dL+36762, h, dL+3209)
	a = m.M
	aF = bc
	goto e
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dH {
		dI = bb
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dH + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dI = fa
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = dI
	goto j
f:
	if G == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if I == 0 {
		h = H
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dF {
		h = H
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dG
	if dG != 0 {
		h = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = H
	goto a
A:
	dz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dz {
		G = az
		H = aA
		I = aB
		J = aD
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dA
	if dA != 0 {
		G = az
		H = aA
		I = aB
		J = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	G = az
	H = aA
	I = aB
	J = aD
	goto f
b:
	if s == 0 {
		G = p
		H = q
		I = r
		J = t
		goto f
	}
	az = p
	aA = q
	aB = r
	aC = s
	aD = t
	goto A
c:
	dy = 0
	p = dy
	q = D
	r = E
	s = F
	t = dy
	goto b
d:
	C = af
an:
	if B != 0 {
		goto ao
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = m.G22
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eO != eP {
		goto ap
	}
	if cW <= C {
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(eQ+C<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cX < 1073741824 {
		cZ = cX
		a5 = a3
		goto B
	}
	a6 = a3
C:
	a7 = C + 1
	c7 = a6
aq:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	if ay == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eU = m.G33
	if ag == eU {
		goto D
	}
	eV = m.G34
	if ag == eV {
		goto D
	}
	eW = m.G5
	if ag != eW {
		goto ar
	}
D:
	eX = m.G33
	dc = base.B2i32(ag == eX)
as:
	if dc != 0 {
		goto z
	}
	dd = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[124])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[125])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a8, eZ)
	a = m.M
	if ah == 0 {
		goto at
	}
	de = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < de {
		o = ah
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = de + 1
	o = ah
E:
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e4 = m.G32
	if e3 == e4 {
		goto au
	}
	dl = -2147483647
	dm = c + 4
	ai = o
	V = 0
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e5
	g = Fn8271(m, ai, dm, dl)
	a = m.M
	if V == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = do
	if do != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	dp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	dr = 206
	if g != 0 {
		goto aw
	}
	D = dr
	E = 0
	F = d
	goto c
p:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eJ = m.G32
	if eI == eJ {
		goto ax
	}
	cM = c | 4
	ae = n
	U = 0
	cN = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	fd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eK
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(fd, int64(32))
	A = Fn8271(m, ae, cM, cN)
	a = m.M
	if U == 0 {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	if A != 0 {
		goto az
	}
	h = 204
	goto a
H:
	D = 208
	E = aj
	F = e
	goto c
I:
	D = 209
	E = aj
	F = e
	goto c
J:
	p = 0
	q = 211
	r = cF
	s = cG
	t = cH
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	if av == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cm {
		goto r
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cn
	if cn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	co = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[124])))
	aX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[126])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if ac == 0 {
		goto aA
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		l = ac
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cp + 1
	l = ac
L:
	eG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = m.G32
	if eG == eH {
		goto aB
	}
	cw = c + 4
	ad = l
	T = 0
	cx = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	fc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fc
	cy = Fn8271(m, ad, cw, cx)
	a = m.M
	if T == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	if cy == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ck
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aG = cy
	goto j
h:
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		af = P
		d = R
		B = S
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		af = P
		d = R
		B = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	af = P
	d = R
	B = S
	goto d
aD:
	cc = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cc != 0 {
		ch = y
		ci = cc
		aV = k
		aW = u
		cj = z
		ck = ab
		cl = N
		goto K
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		P = y
		Q = k
		R = u
		S = z
		goto h
	}
	ey = m.G37
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn8302(m, cd, ez)
	a = m.M
	if eA != 0 {
		goto aE
	}
	ce = 0
	p = ce
	q = 209
	r = k
	s = u
	t = ce
	goto b
N:
	ev = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ew = m.G22
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ev != ew {
		goto aF
	}
	if b8 <= O {
		P = as
		Q = v
		R = at
		S = au
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ex+O<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b9 < 1073741824 {
		cb = b9
		aT = aR
		goto O
	}
	aU = aR
P:
	ch = as
	ci = aU
	aV = v
	aW = at
	cj = au
	ck = O + 1
	cl = 0
	goto K
i:
	if N != 0 {
		goto aD
	}
	as = y
	v = k
	at = u
	au = z
	O = ab
	goto N
Q:
	if bn == 0 {
		goto aG
	}
	bo = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[124])))
	aI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aI, d6)
	a = m.M
	if Y == 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		i = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
	i = Y
R:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eb = m.G32
	if ea == eb {
		goto aI
	}
	Z = i
	K = 0
	bw = c + 4
	bx = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	ec = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ed
	by = Fn8271(m, Z, bw, bx)
	a = m.M
	if K == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto v
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	if by != 0 {
		aM = by
		goto w
	}
	D = 208
	E = 0
	F = e
	goto c
al:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if l2 == am {
		cF = bm
		cG = bl
		cH = am
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = d4
	k = bm
	u = bl
	z = d3
	ab = d2
	N = d1
	goto i
ak:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	if l2 != 0 {
		goto aK
	}
	D = 207
	E = aj
	F = e
	goto c
aj:
	dO = m.G5
	if l2 == dO {
		goto aL
	}
	bd = 203
	if l2 == 0 {
		h = bd
		goto a
	}
	dP = m.G1
	dQ = m.G26
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+35711)
	a = m.M
	h = bd
	goto a
aL:
	be = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[124])))
	aH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[127])))
	dT = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aH, dT)
	a = m.M
	if W == 0 {
		goto aM
	}
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bf {
		n = W
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bf + 1
	n = W
	goto p
aM:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto T
	}
	dU = m.G8
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bg, dV)
	a = m.M
	if dW != 0 {
		goto aN
	}
	h = 204
	goto a
T:
	bh = Fn8285(m, aH)
	a = m.M
	if bh != 0 {
		n = bh
		goto p
	}
	h = 204
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aK:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dX = m.G33
	if X == dX {
		goto U
	}
	dY = m.G34
	if X == dY {
		goto U
	}
	dZ = m.G5
	if X != dZ {
		goto aO
	}
U:
	d0 = m.G33
	bn = base.B2i32(X == d0)
	goto Q
aO:
	bi = 0
	bj = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if bi <= bj {
		bn = bj
		goto Q
	}
	bk = 0
	p = bk
	q = 208
	r = bk
	s = e
	t = bi
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	if an == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	bG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[124])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[128])))
	eg = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aN, eg)
	a = m.M
	if aa == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		j = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH + 1
	j = aa
V:
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	el = m.G32
	if ek == el {
		goto aQ
	}
	L = j
	w = 0
	bO = c | 4
	bP = -2147483645
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	em = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eo
	eq = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[129])))
	if x != 0 {
		goto aS
	}
	bY = L
	bZ = w
aT:
	p = 0
	q = 209
	r = bY
	s = e
	t = bZ
	goto b
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bD {
		aM = aL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bD + 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = ee
	goto w
aH:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aU
	}
	d7 = m.G8
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bq, d8)
	a = m.M
	if d9 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	br = Fn8285(m, aI)
	a = m.M
	if br == 0 {
		goto H
	}
	i = br
	goto R
aI:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aV:
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bt + 1
aW:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto W
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	Z = aJ
	K = aK
	bw = c
	bx = 3
	goto aJ
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aX
	}
	eh = m.G8
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bI, ei)
	a = m.M
	if ej == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bJ = Fn8285(m, aN)
	a = m.M
	if bJ == 0 {
		goto I
	}
	j = bJ
	goto V
aQ:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + 1
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
aZ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto X
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	L = aO
	w = aP
	bO = c
	bP = 4
	goto aR
a0:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	er = m.G22
	if b0 == er {
		goto a1
	}
	es = m.G16
	if b0 != es {
		goto a2
	}
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b1 <= 1073741823 {
		goto a3
	}
	as = al
	v = f
	at = e
	au = ak
	O = 0
	goto N
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
a4:
	f = m.Env.PyObject_Vectorcall(m, L, bO, bP, x)
	a = m.M
	if w == 0 {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto Z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	if f != 0 {
		goto a0
	}
	bX = 0
	bY = bX
	bZ = bX
	goto aT
aa:
	if 1073741823 < aQ {
		y = al
		k = ap
		u = e
		z = ak
		ab = aq
		N = ar
		goto i
	}
	b7 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		y = al
		k = ap
		u = e
		z = ak
		ab = aq
		N = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = al
	k = ap
	u = e
	z = ak
	ab = aq
	N = ar
	goto i
a2:
	b4 = 0
	b5 = 209
	ao = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ao != 0 {
		goto a5
	}
	p = f
	q = b5
	r = 0
	s = e
	t = b4
	goto b
a3:
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	b3 = 0
	aQ = b2
	ap = f
	aq = b3
	ar = b3
	goto aa
a5:
	et = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(et)+112))
	if b6 == 0 {
		p = f
		q = b5
		r = ao
		s = e
		t = b4
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = eu
	ap = ao
	aq = -1
	ar = b6
	goto aa
O:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cb + 1
	aU = aT
	goto P
aF:
	if b8 <= O {
		P = as
		Q = v
		R = at
		S = au
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v+O<<2+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ca {
		aU = aS
		goto P
	}
	cb = ca
	aT = aS
	goto O
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	P = y
	Q = k
	R = u
	S = z
	goto h
t:
	cF = aV
	cG = aW
	cH = 0
	goto J
aA:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a6
	}
	eD = m.G8
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cq, eE)
	a = m.M
	if eF == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cr = Fn8285(m, aX)
	a = m.M
	if cr == 0 {
		goto t
	}
	l = cr
	goto L
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cs + 1
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cw = c
	ad = aY
	T = aZ
	cx = 3
	goto aC
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cI + 1
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cJ + 1
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cM = c
	ae = a0
	U = a1
	cN = 4
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	cS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = m.G22
	if cS == eL {
		goto bb
	}
	eM = m.G16
	if cS != eM {
		goto bc
	}
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cT {
		cU = 0
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cT + 1
	cU = 0
bd:
	af = 0
	d = A
	B = cU
	goto d
bc:
	ax = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if ax == 0 {
		h = 205
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if cV != 0 {
		af = -1
		d = ax
		B = cV
		goto d
	}
	a2 = 0
	az = a2
	aA = 205
	aB = a2
	aC = ax
	aD = a2
	goto A
ad:
	D = 206
	E = dx
	F = d
	goto c
be:
	dx = 0
	goto ad
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		aF = c4
		goto e
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	aF = c6
	goto e
ao:
	c0 = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if c0 != 0 {
		a7 = C
		c7 = c0
		goto aq
	}
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto g
	}
	eR = m.G37
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = Fn8302(m, c1, eS)
	a = m.M
	if eT != 0 {
		goto bf
	}
	D = 205
	E = 0
	F = d
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ + 1
	a6 = a5
	goto C
ap:
	if cW <= C {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16+C<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cY {
		a6 = a4
		goto C
	}
	cZ = cY
	a5 = a4
	goto B
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ar:
	da = 0
	db = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if db < da {
		dx = da
		goto ad
	}
	dc = db
	goto as
af:
	goto be
at:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bg
	}
	e0 = m.G8
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, df, e1)
	a = m.M
	if e2 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dg = Fn8285(m, a8)
	a = m.M
	if dg == 0 {
		goto af
	}
	o = dg
	goto E
au:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dh {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dh + 1
bh:
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < di {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di + 1
bi:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	dl = 2
	dm = c
	ai = a9
	V = ba
	goto av
aw:
	e6 = m.G33
	if g == e6 {
		goto ah
	}
	e7 = m.G34
	if g == e7 {
		goto ah
	}
	e8 = m.G5
	if g != e8 {
		goto bj
	}
ah:
	e9 = m.G33
	du = base.B2i32(g == e9)
bk:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto ai
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if du != 0 {
		C = a7
		goto an
	}
	goto z
bj:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ds <= dt {
		du = dt
		goto bk
	}
	p = g
	q = dr
	r = ds
	s = d
	t = 0
	goto b
}
func Fn8501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, cL, b, aQ, Y, aR, ao, aS, ap, aT, aq, aU, cM, cN, ar, aV int32
	var as, aW, at, aX, Z, cO, cP, cQ, cR, cS, aY, aZ, au, av, cT, aw int32
	var ax, A, B, cU, cV, cW, cX, a0, a1, aa, d, j, ay, a2, cY, a3 int32
	var a4, x, cZ, c0, a5, a6, a7, a8, a9, c, ba, bb, c1, c2, c3, ab int32
	var az, bc, bd, k, c4, I, c5, c6, aA, c7, c8, c9, be, l, da, db int32
	var dc, dd, de, aB, bf, bg, bh, df, J, bi, bj, dg, dh, bk, di, bl int32
	var dj, dk, dl, dm, C, bm, bn, dn, bo, aC, do, bp, dp, dq, n, bq int32
	var dr, aD, ds, K, br, bs, dt, du, dv, bt, s, bu, bv, bw, bx, dw int32
	var dx, dy, ac, by, e, bz, bA, t, bB, dz, aE, dA, L, bC, bD, dB int32
	var dC, dD, bE, y, bF, bG, bH, bI, bJ, dE, bK, aF, dF, bL, dG, dH int32
	var u, dI, dJ, bM, dK, bN, dL, dM, dN, dO, v, bO, z, bP, bQ, bR int32
	var bS, ad, ae, bT, bU, bV, f, dP, N, dQ, dR, aG, dS, dT, dU, dV int32
	var bW, bX, bY, o, dW, dX, dY, dZ, d0, aH, bZ, b0, b1, b2, b3, b4 int32
	var D, b5, d1, d2, b6, b7, b8, aI, b9, ca, E, cb, d3, d4, cc, cd int32
	var ce, O, d5, d6, d7, d8, p, d9, aJ, cf, aK, P, ea, eb, ec, ed int32
	var cg, ch, ci, cj, ee, af, aL, ck, aM, aN, aO, F, Q, R, S, cl int32
	var cm, T, U, V, cn, co, cp, cq, cr, G, H, cs, g, h, i, ct int32
	var q, r, w, cu, cv, cw, cx, ag, cy, cz, ah, cA, cB, ai, cC, cD int32
	var W, aj, ef, eg, eh, ak, cE, cF, al, cG, cH, am, cI, cJ, cK, X int32
	var ei, ej, an int64
	_, _, _, _ = cQ, cZ, dy, eh
	aP = 0
	cL = m.G0
	b = cL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aQ = m.G1
	ei = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	if l3 == aP {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto y
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 35105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 26280
	cO = m.G26
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, Z+98397, b)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto o
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	cK = m.G1
	Fn8278(m, cK+35087, 463, cK+3209)
	a = m.M
	X = 0
g:
	m.G0 = b + 96
	return X
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 35105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 26280
	ef = m.G26
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, aj+98397, b+32)
	a = m.M
	goto e
aj:
	W = B + 2
	goto c
ak:
	W = B + 3
	goto c
al:
	W = l2 + av
	goto c
h:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[132])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[133])))
	if a2 < 1 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if cY != 32 {
		goto B
	}
	a3 = m.G1
	a4 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[133]))) = a4
	x = *(*int32)(unsafe.Add(a, uint32(a3+947236+a4<<2)+1844))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(x))) = an
	cZ = m.Env.PyObject_Init(m, x, aa)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	c = x
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ay
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ba + 1
an:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
ao:
	c1 = m.G5
	c2 = m.G34
	c3 = m.G33
	ab = base.B2i32(d == c3)
	az = ab | (base.B2i32(d == c2) | base.B2i32(d == c1))
p:
	if az != 0 {
		bd = ab
		goto C
	}
	bc = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bc {
		bd = bc
		goto C
	}
	g = 468
	h = j
	i = c
a:
	ct = m.G1
	Fn8278(m, ct+35087, g, ct+3209)
	a = m.M
	q = 0
	r = h
	w = i
d:
	if r == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		X = q
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		X = q
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		X = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	X = q
	goto g
E:
	aY = 3
	aZ = l2 & aY
	if aZ == aY {
		ax = l2
		goto ap
	}
	au = b + 80 + l2<<2
	av = 0
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if cT == 0 {
		goto al
	}
	aw = av + 1
	if aZ^aw != 3 {
		au = au + 4
		av = aw
		goto aq
	}
	ax = l2 + aw
ap:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 80 + ax<<2
	B = ax
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if cU == 0 {
		W = B
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cV != 0 {
		goto as
	}
	W = B + 1
	goto c
ag:
	cR = m.G1
	cS = Fn8428(m, l3, aR, b+64, b+80, l2, Y, cR+35105)
	a = m.M
	if cS < 0 {
		goto e
	}
	goto E
y:
	if l2 != 3 {
		goto ai
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	goto h
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	cM = m.G1
	cN = Fn8428(m, l3, aR, b+64, b+80, l2, Y, cM+35105)
	a = m.M
	if cN < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto E
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	goto z
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto A
as:
	cW = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cW == 0 {
		goto aj
	}
	cX = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cX == 0 {
		goto ak
	}
	a0 = B + 4
	if a0 != 3 {
		A = A + 16
		B = a0
		goto ar
	}
	goto h
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	a5 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, aa, 0)
	a = m.M
	if a5 != 0 {
		c = a5
		goto am
	}
	a6 = 463
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		g = a6
		h = j
		i = a7
		goto a
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	g = a6
	h = j
	i = a9
	goto a
b:
	cs = m.G1
	Fn8278(m, cs+35087, H, cs+3209)
	a = m.M
	q = 0
	r = G
	w = c
	goto d
F:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	G = cq
	H = cr
	goto b
t:
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		G = U
		H = V
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		G = U
		H = V
		goto b
	}
	cp = T
	cq = U
	cr = V
	goto F
i:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Q == 0 {
		G = R
		H = S
		goto b
	}
	T = Q
	U = R
	V = S
	goto t
u:
	F = aM
	Q = 0
	R = aN
	S = aO
	goto i
az:
	dn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[134])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	do = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bp == 0 {
		goto aA
	}
	dp = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aC, bo)
	a = m.M
	n = dp
aB:
	if n != 0 {
		goto aC
	}
	g = 477
	h = j
	i = c
	goto a
C:
	if bd == 0 {
		goto H
	}
	k = Fn8468(m, d, -1, 1)
	a = m.M
	if k != 0 {
		goto aD
	}
	g = 468
	h = j
	i = c
	goto a
H:
	goto az
aD:
	c4 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[135])))
	c5 = m.G5
	if I != c5 {
		goto aE
	}
	c6 = m.G5
	if k != c6 {
		goto j
	}
	J = 1
k:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if J == 0 {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G22
	if dg != dh {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	di = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bk <= di>>1 {
		goto aG
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+bl<<2)))
	C = dk
J:
	if C != 0 {
		goto aH
	}
	g = 469
	h = j
	i = c
	goto a
aI:
	df = m.Env.PyUnicode_Equal(m, k, I)
	a = m.M
	J = base.B2i32(df != 0)
	goto k
j:
	be = 468
	l = m.Env.PyObject_RichCompare(m, k, I, int32(2))
	a = m.M
	if l == 0 {
		aM = k
		aN = j
		aO = be
		goto u
	}
	da = m.G33
	if l == da {
		goto K
	}
	db = m.G34
	if l == db {
		goto K
	}
	dc = m.G5
	if l != dc {
		goto aJ
	}
K:
	dd = m.G33
	aB = base.B2i32(l == dd)
aK:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bh = 0
	if aB < bh {
		F = k
		Q = bh
		R = j
		S = be
		goto i
	}
	J = aB
	goto k
aE:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c7 = m.G12
	if aA == c7 {
		goto j
	}
	c8 = m.G11
	if aA != c8 {
		goto aL
	}
	if k != I {
		goto j
	}
	J = 1
	goto k
aL:
	c9 = m.G15
	if aA != c9 {
		goto j
	}
	if k != I {
		goto aI
	}
	J = 1
	goto k
aJ:
	de = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aB = de
	goto aK
aF:
	dm = Fn8490(m, d)
	a = m.M
	C = dm
	goto J
aG:
	dl = Fn8489(m, d)
	a = m.M
	C = dl
	goto J
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto p
aA:
	dq = m.Env.PyObject_GetAttr(m, aC, bo)
	a = m.M
	n = dq
	goto aB
aC:
	bq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[124])))
	aD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[136])))
	ds = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aD, ds)
	a = m.M
	if K == 0 {
		goto aM
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		s = K
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = br + 1
	s = K
M:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dw = m.G33
	dx = m.G34
	dy = base.B2i32(n == s)
	if n == s {
		goto aN
	}
	ac = dw
aO:
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	if n == s {
		f = j
		goto v
	}
	e = j
w:
	if az != 0 {
		bA = ab
		goto P
	}
	bz = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bz {
		bA = bz
		goto P
	}
	g = 479
	h = e
	i = c
	goto a
Q:
	aM = n
	aN = j
	aO = 477
	goto u
aM:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aQ
	}
	dt = m.G8
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bs, du)
	a = m.M
	if dv == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bt = Fn8285(m, aD)
	a = m.M
	if bt == 0 {
		goto Q
	}
	s = bt
	goto M
aN:
	ac = dx
	goto aO
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	if az != 0 {
		ca = ab
		goto R
	}
	b9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto R
	}
	g = 483
	h = f
	i = c
	goto a
aR:
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b5 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	b6 = m.Env.PyObject_VectorcallMethod(m, d2, b+64, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	if b6 != 0 {
		aI = b6
		goto x
	}
	g = 482
	h = f
	i = c
	goto a
l:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		aI = b2
		goto x
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	aI = b4
	goto x
T:
	if b1 == 0 {
		goto aR
	}
	goto l
m:
	bY = 482
	o = m.Env.PyObject_RichCompare(m, f, N, int32(2))
	a = m.M
	if o == 0 {
		g = bY
		h = f
		i = c
		goto a
	}
	dW = m.G33
	if o == dW {
		goto U
	}
	dX = m.G34
	if o == dX {
		goto U
	}
	dY = m.G5
	if o != dY {
		goto aT
	}
U:
	dZ = m.G33
	aH = base.B2i32(o == dZ)
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	if aH < 0 {
		g = bY
		h = f
		i = c
		goto a
	}
	b1 = aH
	goto T
aV:
	if 1073741823 < ae {
		G = e
		H = 480
		goto b
	}
	bW = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	bX = 480
	if bW != 0 {
		G = e
		H = bX
		goto b
	}
	cp = z
	cq = e
	cr = bX
	goto F
v:
	dP = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[135])))
	dQ = m.G5
	if N != dQ {
		goto aW
	}
	dR = m.G5
	if f != dR {
		goto m
	}
	goto l
P:
	if bA == 0 {
		f = e
		goto v
	}
	t = Fn8468(m, d, -1, 1)
	a = m.M
	if t == 0 {
		g = 479
		h = e
		i = c
		goto a
	}
	bB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[124])))
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[138])))
	dA = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aE, dA)
	a = m.M
	if L == 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		y = L
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	y = L
W:
	bF = m.Env.PySequence_Contains(m, y, t)
	a = m.M
	if 0 <= bF {
		goto aY
	}
	F = y
	Q = t
	R = e
	S = 479
	goto i
aX:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto X
	}
	dB = m.G8
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bD, dC)
	a = m.M
	if dD != 0 {
		goto aZ
	}
	T = t
	U = e
	V = 479
	goto t
X:
	bE = Fn8285(m, aE)
	a = m.M
	if bE != 0 {
		y = bE
		goto W
	}
	T = t
	U = e
	V = 479
	goto t
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto Y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto Z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	if bF != 0 {
		f = e
		goto v
	}
	dE = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[139])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bL == 0 {
		goto a0
	}
	dG = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, aF, bK)
	a = m.M
	u = dG
a1:
	if u != 0 {
		goto a2
	}
	g = 480
	h = e
	i = c
	goto a
a0:
	dH = m.Env.PyObject_GetAttr(m, aF, bK)
	a = m.M
	u = dH
	goto a1
a2:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G22
	if dI != dJ {
		goto a3
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bM <= dK>>1 {
		goto a4
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN
	dL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+bN<<2)))
	v = dM
aa:
	bO = 480
	if v == 0 {
		aM = u
		aN = e
		aO = bO
		goto u
	}
	z = Fn8474(m, u, v, 0)
	a = m.M
	if z != 0 {
		goto a5
	}
	F = u
	Q = v
	R = e
	S = bO
	goto i
a3:
	dO = Fn8490(m, d)
	a = m.M
	v = dO
	goto aa
a4:
	dN = Fn8489(m, d)
	a = m.M
	v = dN
	goto aa
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto ab
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto ac
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	ad = Fn8474(m, e, z, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad == 0 {
		goto aV
	}
	if 1073741823 < ae {
		goto ad
	}
	bT = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		e = ad
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		e = ad
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = ad
	goto w
aW:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G12
	if aG == dS {
		goto m
	}
	dT = m.G11
	if aG != dT {
		goto a6
	}
	if f == N {
		goto l
	}
	goto m
a6:
	dU = m.G15
	if aG != dU {
		goto m
	}
	if f == N {
		goto l
	}
	dV = m.Env.PyUnicode_Equal(m, f, N)
	a = m.M
	b1 = base.B2i32(dV != 0)
	goto T
aT:
	d0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aH = d0
	goto aU
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(ca != 0)
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cb + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	cc = m.Env.PyObject_VectorcallMethod(m, d4, b+64, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if cc == 0 {
		g = 484
		h = f
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cc
	O = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	d6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[142])))
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[143])))
	p = Fn8269(m, O+821136, 0, d5, c, d6, d7, d8)
	a = m.M
	if p == 0 {
		g = 486
		h = f
		i = c
		goto a
	}
	d9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cf + 1
a8:
	aK = 0
	P = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	eb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[142])))
	ec = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	ed = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	cg = Fn8269(m, P+821152, aK, ea, c, eb, ec, ed)
	a = m.M
	if cg == aK {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if ch <= 1073741823 {
		goto ba
	}
	q = p
	r = f
	w = c
	goto d
af:
	if 1073741823 < aL {
		q = af
		r = f
		w = c
		goto d
	}
	ck = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		q = af
		r = f
		w = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = af
	r = f
	w = c
	goto d
a9:
	cj = m.G1
	Fn8278(m, cj+35087, 495, cj+3209)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(p)))
	af = aK
	aL = ee
	goto af
ba:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	af = p
	aL = ci
	goto af
}
func Fn8592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c5, b, c6, at, au, aO, av, aP, X, c7, c8, aQ, c9, Y, aR int32
	var aw, aS, ax, aT, da, Z, aU, aa, db, dc, dd, ab, aV, aW, ac, aX int32
	var aY, ad, aZ, a0, a1, C, a2, e, n, a3, de, a4, df, ay, dg, D int32
	var a5, a6, dh, di, dj, a7, a8, dk, az, aA, a9, ba, bb, bc, bd, z int32
	var E, be, bf, bg, bh, bi, bj, bk, o, dl, dm, aB, aC, bl, bm, bn int32
	var bo, bp, F, A, bq, br, bs, bt, bu, bv, d, ae, dn, do, dp, bw int32
	var bx, by, dq, dr, G, bz, bA, ds, dt, af, bB, bC, bD, bE, bF, bG int32
	var bH, bI, aD, aE, du, dv, dw, aF, dx, dy, dz, bJ, aG, dA, dB, l int32
	var bK, bL, bM, dC, dD, dE, dF, bN, bO, bP, bQ, bR, dG, bS, ag, dH int32
	var dI, dJ, ah, bT, q, bU, dK, dL, dM, bV, H, bW, bX, bY, dN, dO int32
	var I, bZ, b0, b1, ai, b2, b3, s, b4, aH, dP, j, b5, k, r, b6 int32
	var dQ, dR, c, b7, b8, b9, ca, dS, cb, dT, dU, dV, dW, J, dX, cc int32
	var cd, dY, ce, cf, cg, dZ, ch, ci, d0, d1, d2, d3, cj, aI, ck, aJ int32
	var cl, cm, d4, d5, cn, co, cp, cq, d6, K, aK, cr, cs, B, d7, d8 int32
	var aL, aj, aM, ct, cu, L, d9, ea, ak, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, t, cK, al, am, cL, cM, u, cN int32
	var N, O, P, Q, R, an, ao, cO, f, g, h, i, cP, eb, ap, S int32
	var T, U, V, cQ, v, w, x, y, cR, cS, cT, cU, cV, cW, cX, cY int32
	var p, aq, cZ, c0, ar, c1, c2, as, c3, c4, W int32
	var ec int64
	var ed float64
	_ = dd
	aN = 0
	c5 = m.G0
	b = c5 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c6 = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	if l3 == aN {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at <= -1 {
		goto b
	}
	if at == 0 {
		goto v
	}
	if l2 != 2 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aO + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aP + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	X = 0
	c7 = m.G1
	c8 = Fn8579(m, l3, l1+l2<<2, b+48, X, b+32, X, at, c7+7638, X)
	a = m.M
	if c8 < X {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 0 {
		a2 = aQ
		goto aa
	}
	c9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[148])))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aR {
		C = Y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	C = Y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	a2 = C
aa:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if de&16 == 0 {
		goto ab
	}
	a4 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[149])))
	ay = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[150])))
	dg = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, df, ay, dg)
	a = m.M
	if D == 0 {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		o = D
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	o = D
x:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G32
	if dl == dm {
		goto ad
	}
	bp = b + 52
	F = o
	A = 0
	bq = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	br = Fn8525(m, F, bp, bq)
	a = m.M
	if A == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if br == 0 {
		goto k
	}
	d = br
af:
	ae = 0
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[151])))
	dp = m.Env.PyObject_HasAttrWithError(m, e, do)
	a = m.M
	switch dp + 1 {
	case 0:
		f = ae
		g = ae
		h = ae
		i = 234
		goto a
	case 1:
		goto ag
	default:
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bw + 1
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
ai:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	G = m.Env.PyObject_VectorcallMethod(m, dr, b+48, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if G != 0 {
		goto aj
	}
	al = d
	am = 236
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		cN = am
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	u = 0
	if cM == u {
		N = al
		O = u
		P = u
		Q = u
		R = am
		goto c
	}
	f = u
	g = u
	h = u
	i = am
a:
	cP = m.G1
	Fn8527(m, cP+7630, i, cP+3224)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = eb
	S = f
	T = g
	U = h
	V = ae
B:
	if 1073741823 < ap {
		v = S
		w = T
		x = U
		y = V
		goto l
	}
	cQ = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		v = S
		w = T
		x = U
		y = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = S
	w = T
	x = U
	y = V
l:
	if w == 0 {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if v == 0 {
		p = y
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cV {
		p = y
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		p = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = y
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if as == 0 {
		W = p
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		W = p
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		W = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	W = p
e:
	m.G0 = b + 64
	return W
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ad == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	a1 = m.G1
	Fn8527(m, a1+7630, 216, a1+3224)
	a = m.M
	W = 0
	goto e
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ab == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 7638
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 26280
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, aa+98397, b)
	a = m.M
	goto b
v:
	if l2 != 2 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	da = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[148])))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		C = Z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
	C = Z
	goto i
C:
	cY = m.G1
	Fn8527(m, cY+7630, cX, cY+3224)
	a = m.M
	p = 0
	goto d
k:
	cX = 230
	goto C
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 + 1
an:
	dk = m.G32
	if a3 == dk {
		goto ao
	}
	bd = b + 52
	z = 0
	E = n
	be = -2147483648
ap:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	bg = Fn8525(m, E, bd, be)
	a = m.M
	if z == bf {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if bg != 0 {
		d = bg
		goto af
	}
	cX = 232
	goto C
ac:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aq
	}
	dh = m.G8
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a6, di)
	a = m.M
	if dj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a7 = Fn8536(m, ay)
	a = m.M
	if a7 != 0 {
		o = a7
		goto x
	}
	goto k
ao:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
as:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bd = b + 48
	z = aA
	E = az
	be = 1
	goto ap
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
at:
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm + 1
au:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bp = b + 48
	F = aB
	A = aC
	bq = 2
	goto ae
f:
	cO = 0
	f = cO
	g = an
	h = cO
	i = ao
	goto a
c:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = O
	g = P
	h = Q
	i = R
	goto a
A:
	an = 0
	ao = cN
	goto f
ag:
	aE = 0
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[152])))
	dw = m.Env.PyObject_HasAttrWithError(m, e, dv)
	a = m.M
	switch dw + 1 {
	case 0:
		f = aE
		g = aE
		h = aE
		i = 241
		goto a
	case 1:
		goto G
	default:
	}
	aF = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[153])))
	dz = m.Env.PyObject_HasAttrWithError(m, e, dy)
	a = m.M
	switch dz + 1 {
	case 0:
		f = aF
		g = aF
		h = aF
		i = 242
		goto a
	case 1:
		goto G
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ + 1
av:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	l = m.Env.PyObject_VectorcallMethod(m, dB, b+48, int32(-2147483647), aG)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bM = 243
	if l == 0 {
		an = aG
		ao = bM
		goto f
	}
	dC = m.G33
	if l == dC {
		goto I
	}
	dD = m.G34
	if l == dD {
		goto I
	}
	dE = m.G5
	if l != dE {
		goto aw
	}
I:
	dF = m.G33
	bP = base.B2i32(l == dF)
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bP != 0 {
		goto ay
	}
G:
	dG = m.G1
	bS = 246
	ag = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ag == 0 {
		cN = bS
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[154])))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dJ = m.G15
	if dI == dJ {
		q = ag
		goto az
	}
	ah = 0
	bT = Fn8593(m, ag, dH)
	a = m.M
	if bT == ah {
		f = ah
		g = ah
		h = ah
		i = bS
		goto a
	}
	q = bT
az:
	bU = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	dM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	H = Fn8532(m, b+48, 3, dM+52, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if H != 0 {
		goto aA
	}
	al = q
	am = 246
	goto ak
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	af = m.Env.PyObject_VectorcallMethod(m, dt, b+48, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if af == 0 {
		an = 0
		ao = 236
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bH <= 1073741823) {
		p = d
		goto d
	}
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	aD = 0
	ap = bI
	S = aD
	T = aD
	U = aD
	V = d
	goto B
aB:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		f = cH
		g = bN
		h = cH
		i = bM
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	t = 0
	cK = 243
	if cJ == t {
		N = l
		O = t
		P = t
		Q = t
		R = cK
		goto c
	}
	f = t
	g = t
	h = t
	i = cK
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	dP = m.G25
	j = Fn8525(m, dP, b+52, -2147483647)
	a = m.M
	if j != 0 {
		goto aC
	}
	b5 = 0
	f = aH
	g = b5
	h = b5
	i = 251
	goto a
aw:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bO < bN {
		goto aB
	}
	bP = bO
	goto ax
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	dN = m.G39
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	I = Fn8525(m, dO, b+44, -2147483647)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	b1 = 245
	if I == 0 {
		an = bY
		ao = b1
		goto f
	}
	ai = 0
	Fn8580(m, I, ai)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b2 {
		f = ai
		g = ai
		h = ai
		i = b1
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b3
	s = 0
	b4 = 245
	if b3 == s {
		N = I
		O = s
		P = s
		Q = s
		R = b4
		goto c
	}
	f = s
	g = s
	h = s
	i = b4
	goto a
aC:
	k = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	if k == 0 {
		f = aH
		g = j
		h = 0
		i = 252
		goto a
	}
	r = 0
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	c = m.Env.PyObject_VectorcallMethod(m, dR, b+48, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if c != 0 {
		goto aE
	}
	f = r
	g = j
	h = k
	i = 254
	goto a
g:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if cE <= 1073741823 {
		goto aF
	}
	f = c
	g = j
	h = k
	i = 259
	goto a
aG:
	if 1073741823 < aL {
		goto g
	}
	cD = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if cB <= 1073741823 {
		goto aI
	}
	v = c
	w = j
	x = k
	y = d
	goto l
aE:
	if r == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	dS = m.G5
	if c != dS {
		goto aJ
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	dV = m.G76
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	J = Fn8525(m, dW, b+52, -2147483647)
	a = m.M
	dX = m.G5
	cc = 256
	if J == cb {
		f = dX
		g = j
		h = k
		i = cc
		goto a
	}
	Fn8580(m, J, 0)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	dY = m.G5
	if 1073741823 < cd {
		f = dY
		g = j
		h = k
		i = cc
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	cf = m.G5
	cg = 256
	if ce == 0 {
		N = J
		O = cf
		P = j
		Q = k
		R = cg
		goto c
	}
	f = cf
	g = j
	h = k
	i = cg
	goto a
aJ:
	dZ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[159])))
	if c == ch {
		goto Q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = m.G11
	if ci != d0 {
		goto aK
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = d1 & 1
R:
	if aI != 0 {
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aL:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		cm = aJ
		goto aM
	}
	cl = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	cm = cl
aM:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+87)))
	if d5&1 == 0 {
		goto aN
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(uint32(cn) >> 3)
	switch co {
	case 0:
		aj = cm
		aM = co
		goto S
	case 1:
		goto aO
	default:
	}
	d6 = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	B = d6
h:
	if B == -1 {
		goto T
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = d7
	aM = B
S:
	if 1073741823 < aj {
		goto U
	}
	ct = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cu = 0
	L = m.Env.PySequence_GetSlice(m, k, cu, aM)
	a = m.M
	if L == cu {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, ea, b+48, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	if ak != 0 {
		goto aP
	}
	f = c
	g = j
	h = k
	i = 259
	goto a
Q:
	goto aH
aK:
	d2 = m.G12
	if ci == d2 {
		ed = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aI = base.F64_eq(ed, float64(0))
		goto R
	}
	d3 = m.Env.PyObject_RichCompare(m, c, ch, int32(2))
	a = m.M
	cj = Fn8587(m, d3)
	a = m.M
	if 0 <= cj {
		aI = cj
		goto R
	}
	f = c
	g = j
	h = k
	i = 257
	goto a
T:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if d8 != 0 {
		goto aG
	}
	aj = aL
	aM = -1
	goto S
aN:
	K = m.Env.PyNumber_Index(m, c)
	a = m.M
	if K == 0 {
		goto T
	}
	aK = Fn8594(m, K)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		B = aK
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		B = aK
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = aK
	goto h
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cn&2 != 0 {
		goto aQ
	}
	cq = cp
aR:
	B = cq
	goto h
aQ:
	cq = 0 - cp
	goto aR
aP:
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		r = c
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		r = c
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	r = c
	goto t
aI:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	ap = cC
	S = c
	T = j
	U = k
	V = d
	goto B
aF:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	cG = 259
	if cF != 0 {
		f = c
		g = j
		h = k
		i = cG
		goto a
	}
	N = d
	O = c
	P = j
	Q = k
	R = cG
	goto c
}
func Fn10148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ee, b, bE, ef, a6, eg, ae, bF, bG, eh, ei, ej, bH, p, ek, bI int32
	var el, bJ, em, en, q, af, bK, bL, eo, ep, a7, a8, bM, bN, bO, bP int32
	var ag, L, bQ, bR, eq, bS, i, bT, bU, bV, bW, bX, bY, bZ, er, a9 int32
	var es, ah, b0, b1, et, eu, ev, b2, r, ew, ex, ba, bb, b3, b4, b5 int32
	var b6, b7, ai, N, b8, bc, j, b9, ca, cb, cc, cd, ey, ez, ce, cf int32
	var cg, aC, bd, eA, ch, ci, cj, ck, cl, cm, eB, be, aD, aE, aF, cn int32
	var aG, c, aj, co, cp, o, k, s, eC, eD, cq, eE, bf, cr, bg, cs int32
	var ct, bh, bi, cu, cv, eF, eG, eH, bj, cw, cx, cy, eI, cz, aH, f int32
	var cA, cB, cC, eJ, bk, eK, ak, cD, cE, eL, eM, eN, cF, t, eO, eP int32
	var bl, bm, cG, cH, cI, cJ, cK, al, O, cL, cM, e, cN, cO, cP, cQ int32
	var aI, am, eQ, eR, eS, eT, cR, cS, cT, E, cU, cV, eU, bn, eV, an int32
	var cW, cX, eW, eX, eY, cY, u, eZ, e0, bo, bp, cZ, c0, c1, c2, c3 int32
	var ao, P, c4, c5, y, c6, c7, c8, c9, ap, bq, d, da, e1, e2, db int32
	var dc, dd, de, df, aJ, dg, e3, dh, e4, br, aK, aL, aM, di, g, aN int32
	var aq, l, v, e5, e6, dj, e7, bs, dk, bt, dl, dm, bu, bv, dn, do int32
	var e8, e9, fa, dp, dq, dr, w, aO, ds, dt, du, dv, dw, dx, fb, fc int32
	var fd, fe, h, dy, ff, dz, fg, dA, fh, fi, x, dB, dC, fj, fk, dD int32
	var fl, fm, fn, n, dE, dF, fo, fp, dG, aP, dH, fq, dI, fr, fs, ft int32
	var dJ, aQ, dK, dL, dM, dN, dO, dP, dQ, bw, bx, by, bz, bA, bB, bC int32
	var bD, aR, aS, aT, aU, aV, aW, aX, aY, dR, dS, Q, R, S, T, U int32
	var V, W, ar, as, dT, X, Y, Z, aa, ab, ac, ad, dU, dV, at, au int32
	var av, aw, ax, ay, aZ, a0, a1, a2, a3, a4, a5, dW, dX, F, G, H int32
	var I, J, K, dY, dZ, d0, d1, d2, d3, d4, z, A, B, C, D, d5 int32
	var d6, d7, az, aA, aB, d8, d9, ea, eb, ec, ed int32
	ee = m.G0
	b = ee - 16
	m.G0 = b
	bE = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[160])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[161])))
	eg = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, ef, a6, eg)
	a = m.M
	if ae == 0 {
		goto ai
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bF {
		p = ae
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bF + 1
	p = ae
z:
	ek = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[162])))
	el = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bJ == 0 {
		goto aj
	}
	em = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, p, bI)
	a = m.M
	q = em
ak:
	if q != 0 {
		goto al
	}
	af = 0
	aZ = p
	a0 = af
	a1 = 1157
	a2 = af
	a3 = af
	a4 = af
	a5 = af
am:
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		F = a0
		G = a1
		H = a2
		I = a3
		J = a4
		K = a5
		goto h
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dX
	if dX != 0 {
		F = a0
		G = a1
		H = a2
		I = a3
		J = a4
		K = a5
		goto h
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	F = a0
	G = a1
	H = a2
	I = a3
	J = a4
	K = a5
h:
	if J == 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dY {
		goto i
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	if dZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	if K == 0 {
		z = b
		A = F
		B = G
		C = H
		D = I
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		z = b
		A = F
		B = G
		C = H
		D = I
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		z = b
		A = F
		B = G
		C = H
		D = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = b
	A = F
	B = G
	C = H
	D = I
a:
	d5 = m.G1
	Fn9809(m, d5+18410, B, d5+3661)
	a = m.M
	d6 = z
	d7 = 0
	az = A
	aA = C
	aB = D
an:
	if aA == 0 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d9
	if d9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	if az == 0 {
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ea {
		goto k
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eb
	if eb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	if aB == 0 {
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ec {
		goto l
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ed
	if ed != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	m.G0 = d6 + 16
	return d7
A:
	d4 = 0
	z = b
	A = d4
	B = d2
	C = d3
	D = d4
	goto a
B:
	d2 = 1157
	d3 = 0
	goto A
ai:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto ao
	}
	eh = m.G8
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bG, ei)
	a = m.M
	if ej == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	bH = Fn9816(m, a6)
	a = m.M
	if bH == 0 {
		goto B
	}
	p = bH
	goto z
aj:
	en = m.Env.PyObject_GetAttr(m, p, bI)
	a = m.M
	q = en
	goto ak
C:
	z = b
	A = bX
	B = 1158
	C = i
	D = 0
	goto a
al:
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	eo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ep = m.G32
	if eo == ep {
		goto ap
	}
	ag = q
	L = 0
	bQ = b + 12
	bR = -2147483647
aq:
	eq = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	bS = 0
	i = Fn9801(m, ag, bQ, bR, bS)
	a = m.M
	if L == bS {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	bX = 0
	if i != 0 {
		goto ar
	}
	bY = 0
	z = b
	A = bX
	B = 1157
	C = bY
	D = bY
	goto a
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM + 1
as:
	bN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bN + 1
at:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto F
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	ag = a7
	L = a8
	bQ = b + 8
	bR = 2
	goto aq
ar:
	bZ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[160])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[163])))
	es = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, er, a9, es)
	a = m.M
	if ah == 0 {
		goto au
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		r = ah
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b0 + 1
	r = ah
G:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G32
	if ew == ex {
		goto av
	}
	b7 = b + 12
	ai = r
	N = 0
	b8 = -2147483648
aw:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	j = Fn9801(m, ai, b7, b8, bc)
	a = m.M
	if N == bc {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cb {
		goto H
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cc
	if cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	if j != 0 {
		goto ax
	}
	d2 = 1158
	d3 = i
	goto A
au:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto ay
	}
	et = m.G8
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, b1, eu)
	a = m.M
	if ev == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	b2 = Fn9816(m, a9)
	a = m.M
	if b2 == 0 {
		goto C
	}
	r = b2
	goto G
av:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b3 + 1
az:
	b4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b4 + 1
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	b7 = b + 8
	ai = ba
	N = bb
	b8 = 1
	goto aw
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ey = m.G22
	if cd == ey {
		goto aB
	}
	ez = m.G16
	if cd != ez {
		goto aC
	}
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if ce <= 1073741823 {
		goto aD
	}
	aG = 0
	c = j
	aj = 0
o:
	co = b + 12
	cp = 0
	o = cp
	k = cp
	s = aG
p:
	if aj != 0 {
		goto aE
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = m.G22
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC != eD {
		goto aF
	}
	if cq <= s {
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(eE+s<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cr < 1073741824 {
		ct = cr
		bh = bf
		goto J
	}
	bi = bf
K:
	aH = s + 1
	f = bi
aG:
	if o == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	cC = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[160])))
	bk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[164])))
	eK = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, bk, eK)
	a = m.M
	if ak == 0 {
		goto aH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		t = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cD + 1
	t = ak
L:
	eO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eP = m.G32
	if eO == eP {
		goto aI
	}
	cK = -2147483647
	al = t
	O = 0
	cL = co
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	cM = 0
	e = Fn9801(m, al, cL, cK, cM)
	a = m.M
	if O == cM {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto M
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	aI = 0
	am = 1159
	if e == aI {
		ar = am
		as = aI
		goto f
	}
	eQ = m.G33
	if e == eQ {
		goto N
	}
	eR = m.G34
	if e == eR {
		goto N
	}
	eS = m.G5
	if e != eS {
		goto aK
	}
N:
	eT = m.G33
	cT = base.B2i32(e == eT)
aL:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if cT != 0 {
		goto aM
	}
	if 1073741823 < E {
		goto O
	}
	cU = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	cV = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[160])))
	bn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[165])))
	eV = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, eU, bn, eV)
	a = m.M
	if an == 0 {
		goto aN
	}
	cW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cW {
		u = an
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cW + 1
	u = an
P:
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e0 = m.G32
	if eZ == e0 {
		goto aO
	}
	c3 = -2147483647
	ao = u
	P = 0
	c4 = co
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	c5 = 0
	y = Fn9801(m, ao, c4, c3, c5)
	a = m.M
	if P == c5 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto Q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	if y != 0 {
		goto aQ
	}
	ar = am
	as = 0
f:
	dT = 0
	X = dT
	Y = f
	Z = ar
	aa = k
	ab = dT
	ac = as
	ad = c
t:
	dU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dU {
		at = X
		au = Y
		av = Z
		aw = aa
		ax = ab
		ay = ac
		goto u
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dV
	if dV != 0 {
		at = X
		au = Y
		av = Z
		aw = aa
		ax = ab
		ay = ac
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	at = X
	au = Y
	av = Z
	aw = aa
	ax = ab
	ay = ac
u:
	if at == 0 {
		F = au
		G = av
		H = i
		I = aw
		J = ax
		K = ay
		goto h
	}
	aZ = at
	a0 = au
	a1 = av
	a2 = i
	a3 = aw
	a4 = ax
	a5 = ay
	goto am
R:
	ar = 1159
	as = 0
	goto f
c:
	if W == 0 {
		at = Q
		au = R
		av = S
		aw = T
		ax = U
		ay = V
		goto u
	}
	X = Q
	Y = R
	Z = S
	aa = T
	ab = U
	ac = V
	ad = W
	goto t
S:
	dR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dR {
		Q = aS
		R = aT
		S = aU
		T = aV
		U = aW
		V = aX
		W = aY
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dS
	if dS != 0 {
		Q = aS
		R = aT
		S = aU
		T = aV
		U = aW
		V = aX
		W = aY
		goto c
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	Q = aS
	R = aT
	S = aU
	T = aV
	U = aW
	V = aX
	W = aY
	goto c
T:
	if 1073741823 < be {
		aG = aD
		c = aE
		aj = aF
		goto o
	}
	cn = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		aG = aD
		c = aE
		aj = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = aD
	c = aE
	aj = aF
	goto o
aC:
	aC = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aC != 0 {
		goto aR
	}
	bd = 0
	cj = bd
	ck = bd
	cl = bd
aS:
	cm = 0
	aR = j
	aS = cj
	aT = cm
	aU = 1158
	aV = cm
	aW = ck
	aX = 0
	aY = cl
	goto S
aD:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	cg = 0
	be = cf
	aD = cg
	aE = j
	aF = cg
	goto T
aT:
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	be = eB
	aD = -1
	aE = aC
	aF = ch
	goto T
aR:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	if ch != 0 {
		goto aT
	}
	ci = 0
	cj = ci
	ck = ci
	cl = aC
	goto aS
v:
	aR = by
	aS = bz
	aT = f
	aU = bA
	aV = bB
	aW = bC
	aX = bD
	aY = c
	goto S
aU:
	by = h
	bz = bw
	bA = 1160
	bB = w
	bC = g
	bD = bx
	goto v
e:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	eI = m.G23
	cz = Fn9801(m, eI, b+12, -2147483647, cy)
	a = m.M
	if cz != 0 {
		d6 = b
		d7 = cz
		az = o
		aA = i
		aB = k
		goto an
	}
	z = b
	A = o
	B = 1161
	C = i
	D = k
	goto a
aE:
	cu = m.T0[aj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cu != 0 {
		aH = s
		f = cu
		goto aG
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto e
	}
	eF = m.G37
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = Fn9832(m, cv, eG)
	a = m.M
	if eH != 0 {
		goto aV
	}
	bj = 0
	X = bj
	Y = o
	Z = 1158
	aa = k
	ab = bj
	ac = bj
	ad = c
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(bh))) = ct + 1
	bi = bh
	goto K
aF:
	if cq <= s {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+16+s<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cs {
		bi = bg
		goto K
	}
	ct = cs
	bh = bg
	goto J
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aH:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto aW
	}
	eL = m.G8
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cE, eM)
	a = m.M
	if eN == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cF = Fn9816(m, bk)
	a = m.M
	if cF == 0 {
		goto R
	}
	t = cF
	goto L
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cG + 1
aX:
	cH = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cH + 1
aY:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cI {
		goto V
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	cK = 2
	al = bl
	O = bm
	cL = b + 8
	goto aJ
aK:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aL
	}
	X = cR
	Y = f
	Z = am
	aa = k
	ab = e
	ac = 0
	ad = c
	goto t
b:
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e1 = m.G22
	if da == e1 {
		goto aZ
	}
	e2 = m.G16
	if da != e2 {
		goto a0
	}
aZ:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if db <= 1073741823 {
		goto a1
	}
	g = d
	aN = 0
	aq = 0
w:
	l = k
	v = aN
x:
	if aq != 0 {
		goto a2
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e6 = m.G22
	dj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e5 != e6 {
		goto a3
	}
	if dj <= v {
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(e7+v<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dk < 1073741824 {
		dm = dk
		bu = bs
		goto W
	}
	bv = bs
X:
	w = bv
	aO = v + 1
a4:
	if l == 0 {
		goto y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+52))
	dw = *(*int32)(unsafe.Add(a, uint32(du)+56))
	if dw == 0 {
		goto Y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto Y
	}
	fb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, i, w)
	a = m.M
	h = fb
Z:
	if h != 0 {
		goto a5
	}
	dy = 0
	Q = dy
	R = f
	S = 1160
	T = w
	U = g
	V = dy
	W = c
	goto c
aa:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = bq
	goto b
aM:
	if 1073741823 < E {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	if E == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		bq = e
		goto aa
	}
	d = e
	goto b
aN:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto a6
	}
	eW = m.G8
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cX, eX)
	a = m.M
	if eY == 0 {
		ar = am
		as = aI
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cY = Fn9816(m, bn)
	a = m.M
	if cY == 0 {
		ar = am
		as = aI
		goto f
	}
	u = cY
	goto P
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cZ + 1
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c0 + 1
a8:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	c3 = 2
	ao = bo
	P = bp
	c4 = b + 8
	goto aP
aQ:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	if ap == 1073741823 {
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		d = y
		goto b
	}
	bq = y
	goto aa
ac:
	if 1073741823 < br {
		g = aK
		aN = aL
		aq = aM
		goto w
	}
	di = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		g = aK
		aN = aL
		aq = aM
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = aK
	aN = aL
	aq = aM
	goto w
a0:
	de = 0
	df = 1159
	aJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aJ != 0 {
		goto a9
	}
	dg = 0
	by = d
	bz = dg
	bA = df
	bB = k
	bC = dg
	bD = de
	goto v
a1:
	dc = db + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	dd = 0
	br = dc
	aK = d
	aL = dd
	aM = dd
	goto ac
a9:
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(e3)+112))
	if dh == 0 {
		by = d
		bz = 0
		bA = df
		bB = k
		bC = aJ
		bD = de
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	br = e4
	aK = aJ
	aL = -1
	aM = dh
	goto ac
g:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		o = f
		k = l
		s = aH
		goto p
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		o = f
		k = l
		s = aH
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
	k = l
	s = aH
	goto p
a2:
	dn = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dn != 0 {
		w = dn
		aO = v
		goto a4
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto g
	}
	e8 = m.G37
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = Fn9832(m, do, e9)
	a = m.M
	if fa != 0 {
		goto ba
	}
	dp = 0
	Q = dp
	R = f
	S = 1159
	T = l
	U = g
	V = dp
	W = c
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(bu))) = dm + 1
	bv = bu
	goto X
a3:
	if dj <= v {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g+16+v<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		bv = bt
		goto X
	}
	dm = dl
	bu = bt
	goto W
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
Y:
	if dv == 0 {
		goto bb
	}
	fc = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if fc != 0 {
		fd = Fn10121(m, i, w)
		a = m.M
		h = fd
		goto Z
	}
bb:
	fe = Fn10122(m, i, w)
	a = m.M
	h = fe
	goto Z
a5:
	ff = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[166])))
	fg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if dA == 0 {
		goto bc
	}
	fh = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, f, dz)
	a = m.M
	x = fh
bd:
	dB = 0
	if x != 0 {
		goto be
	}
	bw = 0
	bx = dB
ad:
	goto aU
bc:
	fi = m.Env.PyObject_GetAttr(m, f, dz)
	a = m.M
	x = fi
	goto bd
be:
	dC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = m.G23
	fk = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[167])))
	if dC == fj {
		goto bf
	}
	fl = m.G18
	if dC != fl {
		goto bg
	}
bf:
	fm = Fn10078(m, x, dD)
	a = m.M
	n = fm
bh:
	if n == 0 {
		bw = x
		bx = dB
		goto ad
	}
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	fo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fp = m.G22
	if fo != fp {
		goto bi
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dG <= aP {
		goto af
	}
	if aP <= dG>>1 {
		goto af
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dH + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aP + 1
	fq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(fq+aP<<2))) = n
d:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ag
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dP {
		l = w
		v = aO
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dQ
	if dQ != 0 {
		l = w
		v = aO
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = w
	v = aO
	goto x
bg:
	fn = m.Env.PyObject_GetItem(m, x, dD)
	a = m.M
	n = fn
	goto bh
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dL {
		goto d
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dM
	if dM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto d
ah:
	bw = dK
	bx = n
	goto ad
bi:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	dJ = 0
	aQ = m.Env.PyObject_VectorcallMethod(m, ft, b+8, int32(-2147483646), dJ)
	a = m.M
	if aQ != 0 {
		goto bk
	}
	dK = dJ
	goto ah
af:
	dI = 0
	fr = m.Env.PyList_Append(m, h, n)
	a = m.M
	if fr < dI {
		dK = dI
		goto ah
	}
	goto d
	goto d
}
func Fn10642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cr, f, e, cs, ct, az, cu, cv, cw, cx, aA, ab, cy, aB, cz, cA int32
	var j, H, ac, aC, aD, aE, aF, cB, cC, cD, cE, h, I, aG, cF, cG int32
	var cH, cI, aH, aI, aJ, aK, aL, cJ, ad, t, cK, aM, ae, aN, af, aO int32
	var cL, u, v, w, cM, aP, ag, cN, aQ, cO, cP, r, aR, aS, aT, aU int32
	var aV, J, aW, aX, aY, aZ, a0, a1, a2, a3, x, a4, cQ, cR, cS, a5 int32
	var a6, a7, cT, cU, cV, cW, cX, a8, cY, cZ, c0, K, a9, ba, bb, c1 int32
	var bc, c2, c3, L, bd, be, d, z, c4, b, bf, c5, c6, ah, c7, bg int32
	var o, c8, c9, da, db, dc, N, bh, bi, dd, bj, de, O, ai, bk, bl int32
	var bm, bn, A, bo, bp, aj, ak, al, df, dg, bq, br, dh, am, di, bs int32
	var p, dj, dk, dl, dm, dn, P, bt, bu, do, dp, dq, dr, ds, bv, dt int32
	var an, du, dv, dw, bw, dx, dy, ao, dz, dA, bx, dB, dC, dD, by, dE int32
	var Q, dF, bz, dG, bA, dH, dI, dJ, R, dK, bB, dL, bC, dM, dN, q int32
	var dO, dP, dQ, dR, dS, S, bD, bE, ap, aq, s, dT, dU, bF, y, bG int32
	var dV, dW, dX, l, bH, bI, ar, bJ, dY, bK, T, bL, bM, dZ, d0, d1 int32
	var d2, bN, bO, bP, bQ, d3, bR, as, d4, bS, d5, d6, n, at, bT, bU int32
	var bV, bW, d7, d8, d9, ea, g, bX, bY, eb, ec, B, bZ, U, b0, ed int32
	var ee, ef, eg, V, b1, b2, b3, b4, W, X, b5, b6, eh, b7, au, ei int32
	var b8, ej, ek, k, C, av, b9, ca, cb, cc, el, em, en, eo, i, Y int32
	var cd, ce, cf, ep, eq, cg, ch, aw, ci, cj, ck, Z, cl, cm, cn, D int32
	var E, co, cp, c, ax, er, cq, ay, aa int32
	var es, et, F, G float64
	_ = cX
	cr = m.G0
	f = cr - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cs {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
		aa = 0
	}
h:
	m.G0 = f + 16
	return aa
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10533(m, l0)
	a = m.M
	aa = ay
	goto h
b:
	ax = 0
	er = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if er == ax {
		ay = ax
		goto i
	}
	cq = m.G1
	Fn10626(m)
	a = m.M
	Fn10523(m, cq+22018, c, cq+1780)
	a = m.M
	ay = ax
	goto i
j:
	cx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[169])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aB == 0 {
		goto V
	}
	cz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, ab, aA)
	a = m.M
	j = cz
W:
	H = 142
	if j == 0 {
		c = H
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF == 0 {
		goto v
	}
	cB = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, j, ac)
	a = m.M
	h = cB
w:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto X
	}
	if 1073741823 < I {
		goto x
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	cF = m.G33
	if h == cF {
		goto y
	}
	cG = m.G34
	if h == cG {
		goto y
	}
	cH = m.G5
	if h != cH {
		goto Y
	}
y:
	cI = m.G33
	aJ = base.B2i32(h == cI)
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if aJ != 0 {
		goto aa
	}
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ad = cJ
ab:
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if t == 0 {
		goto ac
	}
	cK = m.G5
	if t != cK {
		goto ad
	}
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aM != 0 {
		ad = aM
		goto ab
	}
	ae = 0
	u = ae
	v = ae
	w = ae
ae:
	cM = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[170])))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aQ == 0 {
		goto af
	}
	cO = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, ag, aP)
	a = m.M
	r = cO
ag:
	if r == 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if aS == 0 {
		goto ah
	}
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aT != 0 {
		goto ai
	}
	Fn10637(m)
	a = m.M
A:
	Fn10508(m, r)
	a = m.M
	a8 = 0
	Fn10508(m, a8)
	a = m.M
	cY = m.G37
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn10629(m, l1, cZ)
	a = m.M
	if c0 == a8 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = a9
	if K == a9 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	c1 = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bc {
		goto ak
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bc + 1
ak:
	Fn10630(m, l1, w, u, v)
	a = m.M
	c3 = m.G5
	ay = c3
	goto i
U:
	if l2 != 0 {
		goto j
	}
	c = 154
	goto b
T:
	if l2 != 0 {
		goto j
	}
	c = 143
	goto b
S:
	ct = m.G5
	if l2 == ct {
		goto j
	}
	az = 133
	if l2 == 0 {
		c = az
		goto b
	}
	cu = m.G1
	cv = m.G26
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.Env.PyErr_SetString(m, cw, cu+35711)
	a = m.M
	c = az
	goto b
V:
	cA = m.Env.PyObject_GetAttr(m, ab, aA)
	a = m.M
	j = cA
	goto W
v:
	if aD == 0 {
		goto al
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cC != 0 {
		cD = Fn10635(m, j, ac)
		a = m.M
		h = cD
		goto w
	}
al:
	cE = Fn10636(m, j, ac)
	a = m.M
	h = cE
	goto w
l:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		c = E
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		c = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = E
	goto b
X:
	if 1073741823 < I {
		c = H
		goto b
	}
	aI = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		c = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = H
	goto b
Y:
	aH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aH {
		aJ = aH
		goto Z
	}
	D = h
	E = 142
	goto l
aa:
	eh = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[169])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if b8 == 0 {
		goto am
	}
	ej = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, au, b7)
	a = m.M
	k = ej
an:
	C = 143
	if k == 0 {
		c = C
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+56))
	if cb == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc == 0 {
		goto B
	}
	el = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	i = el
C:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto ao
	}
	if 1073741823 < Y {
		goto D
	}
	cd = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ce + 1
ap:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cf
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	cg = m.Env.PyObject_VectorcallMethod(m, eq, f+8, int32(-2147483647), cf)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto m
	}
	aw = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		cj = aw
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci
aq:
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if cg == 0 {
		c = C
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aa = cg
	goto h
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		c = X
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		c = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	c = X
	goto b
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aN + 1
as:
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
at:
	cL = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	v = cL
	w = af
	goto ae
af:
	cP = m.Env.PyObject_GetAttr(m, ag, aP)
	a = m.M
	r = cP
	goto ag
au:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a5
	if L == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G12
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z != c4 {
		goto av
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = m.G12
	if bf != c5 {
		goto aw
	}
	es = *(*float64)(unsafe.Add(a, uint32(d)+8))
	et = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(es, et) != 0 {
		goto a
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bJ {
		bK = ar
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + 1
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = dY
ax:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aa = bK
	goto h
ah:
	cT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	cU = m.G1
	cV = m.G26
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, cU+35421, f)
	a = m.M
	goto A
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	if J == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cQ
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	a5 = m.Env.PyObject_VectorcallMethod(m, cS, f+8, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if a5 != 0 {
		goto au
	}
	c = 152
	goto b
aj:
	Fn10630(m, l1, w, u, v)
	a = m.M
	c = 149
	goto b
az:
	dZ = m.G33
	if l == dZ {
		goto G
	}
	d0 = m.G34
	if l == d0 {
		goto G
	}
	d1 = m.G5
	if l != d1 {
		goto aA
	}
G:
	d2 = m.G33
	bO = base.B2i32(l == d2)
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bO == 0 {
		goto f
	}
	d3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[169])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bS == 0 {
		goto aC
	}
	d5 = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, as, bR)
	a = m.M
	n = d5
aD:
	if n != 0 {
		goto aE
	}
	c = 157
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bG + 1
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dV
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	l = m.Env.PyObject_VectorcallMethod(m, dX, f+8, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if l != 0 {
		goto az
	}
	c = 156
	goto b
J:
	if bF != 0 {
		goto c
	}
	goto a
aG:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dT-dU != 0 {
		goto a
	}
	goto c
d:
	if 0 <= s {
		bF = s
		goto J
	}
	c = 153
	goto b
u:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	s = ap
	goto d
e:
	q = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if q != 0 {
		goto aH
	}
	c = 153
	goto b
av:
	dd = m.G11
	if z != dd {
		goto aI
	}
	if d == b {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	de = m.G11
	if bj != de {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != ai {
		goto aK
	}
	A = int32(uint32(O) >> 3)
aL:
	if A == 0 {
		goto c
	}
	if A == 1 {
		goto aG
	}
	bo = A << 2
	bp = 8
	aj = A
	ak = b + bo + bp
	al = d + bo + bp
aM:
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	bq = df - dg
	if uint32(aj) < 2 {
		goto aN
	}
	br = -4
	if bq == 0 {
		aj = aj + -1
		ak = ak + br
		al = al + br
		goto aM
	}
aN:
	if bq != 0 {
		goto a
	}
	goto c
aw:
	c6 = m.G11
	if bf != c6 {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ah) {
		goto aO
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ne(F, base.F64_convert_i32_s(c7*(1-ah&3))) != 0 {
		goto a
	}
	goto c
aO:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto a
	}
	bg = ah & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aP
	}
	if 1 < uint32(bg) {
		goto a
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aQ:
	o = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if o != 0 {
		goto aR
	}
	c = 153
	goto b
aP:
	if bg == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aQ
aR:
	c8 = m.G33
	if o == c8 {
		goto K
	}
	c9 = m.G34
	if o == c9 {
		goto K
	}
	da = m.G5
	if o != da {
		goto aS
	}
K:
	db = m.G33
	N = base.B2i32(o == db)
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		s = N
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi == 0 {
		ap = N
		aq = o
		goto u
	}
	s = N
	goto d
aS:
	dc = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	N = dc
	goto aT
aI:
	do = m.G15
	if z != do {
		goto aU
	}
	if d == b {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dq = m.G15
	if dp != dq {
		goto e
	}
	dr = m.Env.PyUnicode_Equal(m, d, b)
	a = m.M
	bF = base.B2i32(dr != 0)
	goto J
aJ:
	dh = m.G12
	if bj != dh {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(am) {
		goto aV
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(G, base.F64_convert_i32_s(di*(1-am&3))) != 0 {
		goto a
	}
	goto c
aK:
	bk = 3
	bl = O & bk
	if bl != ai&bk {
		goto a
	}
	bm = 3
	bn = int32(uint32(O) >> (uint(bm) % 32))
	if base.B2i32(bn-int32(uint32(ai)>>(uint(bm)%32)) != 0)&base.B2i32(bl != 1) != 0 {
		goto a
	}
	A = bn
	goto aL
aV:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(G)<<1) {
		goto a
	}
	bs = am & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aW
	}
	if 1 < uint32(bs) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto a
	}
aX:
	p = m.Env.PyObject_RichCompare(m, d, b, int32(2))
	a = m.M
	if p != 0 {
		goto aY
	}
	c = 153
	goto b
aW:
	if bs == 0 {
		goto a
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aX
aY:
	dj = m.G33
	if p == dj {
		goto L
	}
	dk = m.G34
	if p == dk {
		goto L
	}
	dl = m.G5
	if p != dl {
		goto aZ
	}
L:
	dm = m.G33
	P = base.B2i32(p == dm)
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		s = P
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu == 0 {
		ap = P
		aq = p
		goto u
	}
	s = P
	goto d
aZ:
	dn = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	P = dn
	goto a0
aU:
	ds = m.G17
	if z != ds {
		goto a1
	}
	if d == b {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G17
	if bv != dt {
		goto a2
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	du = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an != du {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dv != dw {
		goto a
	}
	if an == 1 {
		goto c
	}
	bw = 16
	dx = m.Env.Memcmp(m, d+bw, b+bw, an)
	a = m.M
	if dx != 0 {
		goto a
	}
	goto c
a1:
	dD = m.G25
	if z != dD {
		goto e
	}
	if d == b {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = m.G25
	if by != dE {
		goto a3
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != dF {
		goto a
	}
	if Q == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dG != dH {
		goto a
	}
	if Q == 1 {
		goto c
	}
	dI = m.Env.Memcmp(m, bz, bA, Q)
	a = m.M
	if dI == 0 {
		goto c
	}
	goto a
a2:
	dy = m.G25
	if bv != dy {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != dz {
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dA != dB {
		goto a
	}
	if ao == 1 {
		goto c
	}
	dC = m.Env.Memcmp(m, d+16, bx, ao)
	a = m.M
	if dC != 0 {
		goto a
	}
	goto c
a3:
	dJ = m.G17
	if by != dJ {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != dK {
		goto a
	}
	if R == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	bC = b + 16
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dL != dM {
		goto a
	}
	if R == 1 {
		goto c
	}
	dN = m.Env.Memcmp(m, bB, bC, R)
	a = m.M
	if dN != 0 {
		goto a
	}
	goto c
aH:
	dO = m.G33
	if q == dO {
		goto M
	}
	dP = m.G34
	if q == dP {
		goto M
	}
	dQ = m.G5
	if q != dQ {
		goto a4
	}
M:
	dR = m.G33
	S = base.B2i32(q == dR)
a5:
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		s = S
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		s = S
		goto d
	}
	ap = S
	aq = q
	goto u
a4:
	dS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	S = dS
	goto a5
N:
	goto ar
aA:
	bN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto aB
	}
	W = l
	X = 156
	goto N
aC:
	d6 = m.Env.PyObject_GetAttr(m, as, bR)
	a = m.M
	n = d6
	goto aD
aE:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	if bV == 0 {
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto O
	}
	d7 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, n, at)
	a = m.M
	g = d7
P:
	if g != 0 {
		goto a6
	}
	W = n
	X = 157
	goto N
O:
	if bU == 0 {
		goto a7
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if d8 != 0 {
		d9 = Fn10635(m, n, at)
		a = m.M
		g = d9
		goto P
	}
a7:
	ea = Fn10636(m, n, at)
	a = m.M
	g = ea
	goto P
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = m.G22
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eb != ec {
		goto a8
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bZ <= U {
		goto R
	}
	if U <= bZ>>1 {
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U + 1
	ed = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ed+U<<2))) = B
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
a8:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	V = m.Env.PyObject_VectorcallMethod(m, eg, f+8, int32(-2147483646), int32(0))
	a = m.M
	if V != 0 {
		goto ba
	}
	D = g
	E = 157
	goto l
R:
	ee = m.Env.PyList_Append(m, g, B)
	a = m.M
	if 0 <= ee {
		goto g
	}
	D = g
	E = 157
	goto l
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto g
am:
	ek = m.Env.PyObject_GetAttr(m, au, b7)
	a = m.M
	k = ek
	goto an
B:
	if ca == 0 {
		goto bb
	}
	em = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if em != 0 {
		en = Fn10635(m, k, av)
		a = m.M
		i = en
		goto C
	}
bb:
	eo = Fn10636(m, k, av)
	a = m.M
	i = eo
	goto C
ao:
	if 1073741823 < Y {
		c = C
		goto b
	}
	cn = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		c = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = C
	goto b
}
func Fn12264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, x, cW, W, X, av, Y, aw, Z, ax, aa, ay, ab, az, ac int32
	var aA, cX, cY, aB, cZ, aC, c0, aD, ad, aE, c1, aF, c2, aG, ae, aH int32
	var c3, aI, c4, aJ, af, aK, c5, aL, c6, aM, ag, c7, c8, aN, c9, da int32
	var db, y, dc, dd, de, z, aO, aP, e, q, ah, aQ, aR, A, aS, aT int32
	var aU, B, aV, aW, aX, aY, C, aZ, a0, a1, a2, a3, D, a4, ai, aj int32
	var ak, al, a5, am, a6, df, a7, dg, a8, an, dh, a9, di, ba, ao, dj int32
	var bb, dk, bc, ap, dl, bd, dm, be, aq, dn, bf, do, dp, i, j, g int32
	var r, dq, c, dr, ds, bg, n, dt, bh, bi, bj, du, dv, dw, E, bk int32
	var bl, F, bm, bn, G, bo, bp, H, bq, br, I, bs, bt, bu, bv, dx int32
	var dy, bw, dz, dA, s, bx, by, bz, bA, dB, dC, dD, bB, bC, dE, dF int32
	var bD, dG, dH, t, bE, bF, bG, bH, k, dI, bI, dJ, bJ, dK, dL, bK int32
	var bL, bM, dM, bN, dN, bO, dO, dP, bP, bQ, bR, bS, dQ, bT, dR, dS int32
	var bU, dT, bV, dU, bW, dV, dW, bX, bY, dX, ar, dY, u, bZ, b0, dZ int32
	var d0, d1, b1, f, d2, b2, d3, b3, d4, d5, h, J, b4, d6, d7, as int32
	var at, b5, b6, b7, b8, b9, o, v, ca, cb, l, cc, cd, ce, cf, d8 int32
	var cg, d9, ch, ea, eb, ci, cj, ck, ec, cl, ed, cm, ee, ef, eg, eh int32
	var cn, ei, co, ej, cp, ek, el, em, en, cq, eo, ep, eq, er, cr, cs int32
	var ct, cu, cv, es, et, K, cw, cx, cy, cz, eu, cA, ev, cB, ew, ex int32
	var cC, cD, cE, cF, L, N, cG, cH, O, P, d, cI, p, Q, cJ, cK int32
	var R, cL, cM, S, cN, cO, T, cP, cQ, U, cR, cS, V, cT, cU, w int32
	var au, ey, ez, eA int64
	_, _, _ = de, dt, dw
	cV = m.G0
	b = cV - 128
	m.G0 = b
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	x = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	ey = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	if l3 == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 77850
	dt = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	bh = n + 7019
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto V
	}
	bi = 6
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto X
	}
	bj = n + 26280
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	du = m.G26
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, n+98397, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	bu = m.G1
	Fn12152(m, bu+74921, 140, bu+3385)
	a = m.M
	w = 0
c:
	m.G0 = b + 128
	return w
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cN {
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cO
	if cO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cR {
		goto r
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		w = p
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cT {
		w = p
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cU
	if cU != 0 {
		w = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	w = p
	goto c
a:
	cI = m.G1
	Fn12152(m, cI+74921, d, cI+3385)
	a = m.M
	p = 0
	goto m
d:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = O
	goto a
A:
	dB = m.G5
	if i == dB {
		goto B
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[181])))
	bB = Fn12265(m, i, dD)
	a = m.M
	if 0 <= bB {
		goto Z
	}
	d = 150
	goto a
aa:
	if bg == 0 {
		goto A
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	bw = 149
	dz = m.G39
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	s = Fn12145(m, dA, b+68, -2147483647)
	a = m.M
	if s == bv {
		d = bw
		goto a
	}
	bx = 0
	Fn12187(m, s, bx, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		d = bw
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	bA = 149
	if bz == 0 {
		O = bA
		P = s
		goto d
	}
	d = bA
	goto a
e:
	dq = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == dq {
		goto A
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[181])))
	bg = Fn12265(m, j, ds)
	a = m.M
	if 0 <= bg {
		goto aa
	}
	d = 148
	goto a
t:
	e = 0
	q = 1
	switch l2 + -1 {
	case 0:
		ai = e
		aj = e
		ak = e
		al = e
		a5 = q
		goto C
	case 1:
		a0 = e
		a1 = q
		a2 = e
		a3 = e
		goto D
	case 2:
		aW = e
		aX = q
		aY = e
		goto E
	case 3:
		aT = e
		aU = q
		goto F
	case 4:
		aR = q
		goto G
	case 5:
		goto ab
	default:
		goto S
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
u:
	cX = m.G1
	cY = Fn12239(m, l3, l1+l2<<2, b+64, b+96, l2, W, cX+77850)
	a = m.M
	if cY < 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB != 0 {
		ad = aB
		goto ac
	}
	cZ = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aC {
		goto ad
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aC + 1
ad:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	ad = aD
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		ae = aE
		goto ae
	}
	c1 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aF {
		goto af
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aF + 1
af:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	ae = aG
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH != 0 {
		af = aH
		goto ag
	}
	c3 = m.G33
	aI = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aI {
		goto ah
	}
	c4 = m.G33
	*(*int32)(unsafe.Add(a, uint32(c4))) = aI + 1
ah:
	aJ = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	af = aJ
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK != 0 {
		ag = aK
		goto ai
	}
	c5 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aL {
		goto aj
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aL + 1
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	ag = aM
ai:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c7 != 0 {
		goto ak
	}
	c8 = m.G34
	aN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aN {
		goto al
	}
	c9 = m.G34
	*(*int32)(unsafe.Add(a, uint32(c9))) = aN + 1
al:
	da = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
ak:
	if l2 != 0 {
		i = ag
		j = ad
		g = ae
		r = af
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if db != 0 {
		i = ag
		j = ad
		g = ae
		r = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 99017
	dc = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, y+98397, b+32)
	a = m.M
	goto g
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto u
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto v
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto w
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	goto x
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto y
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto z
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	if aj != 0 {
		an = aj
		goto at
	}
	df = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < a7 {
		goto au
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = a7 + 1
au:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	an = a8
at:
	if ak != 0 {
		ao = ak
		goto av
	}
	dh = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a9 {
		goto aw
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a9 + 1
aw:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	ao = ba
av:
	if al != 0 {
		ap = al
		goto ax
	}
	dj = m.G33
	bb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < bb {
		goto ay
	}
	dk = m.G33
	*(*int32)(unsafe.Add(a, uint32(dk))) = bb + 1
ay:
	bc = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	ap = bc
ax:
	if ai != 0 {
		aq = ai
		goto az
	}
	dl = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < bd {
		goto aA
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = bd + 1
aA:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	aq = be
az:
	if a5 == 0 {
		i = aq
		j = an
		g = ao
		r = ap
		goto e
	}
	dn = m.G34
	bf = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bf {
		goto aB
	}
	do = m.G34
	*(*int32)(unsafe.Add(a, uint32(do))) = bf + 1
aB:
	dp = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	i = aq
	j = an
	g = ao
	r = ap
	goto e
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	ai = a0
	aj = D
	ak = a3
	al = a2
	a5 = a1
	goto C
E:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = C
	goto D
F:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	aW = aT
	aX = aU
	aY = B
	goto E
G:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	aT = A
	aU = aR
	goto F
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	aR = 0
	goto G
T:
	bh = n + 7679
	goto U
V:
	bi = 1
	goto W
X:
	bj = n + 99017
	goto Y
B:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aH
	}
	d = 152
	goto a
Z:
	if bB == 0 {
		goto B
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	bD = 151
	dG = m.G39
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	t = Fn12145(m, dH, b+68, -2147483647)
	a = m.M
	if t == bC {
		d = bD
		goto a
	}
	bE = 0
	Fn12187(m, t, bE, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		d = bD
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	bH = 151
	if bG == 0 {
		O = bH
		P = t
		goto d
	}
	d = bH
	goto a
aH:
	dI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[179])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	if bJ == 0 {
		goto aI
	}
	dK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, k)
	a = m.M
	bK = dK
aJ:
	if 0 <= bK {
		goto aK
	}
	L = 152
	N = k
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		d = L
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		d = L
		goto a
	}
	O = L
	P = N
	goto d
aI:
	dL = m.Env.PyObject_SetAttr(m, c, bI, k)
	a = m.M
	bK = dL
	goto aJ
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	dM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[180])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bO == 0 {
		goto aM
	}
	dO = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, j)
	a = m.M
	bP = dO
aN:
	if 0 <= bP {
		goto aO
	}
	d = 153
	goto a
aM:
	dP = m.Env.PyObject_SetAttr(m, c, bN, j)
	a = m.M
	bP = dP
	goto aN
aO:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[181])))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[182])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bT == 0 {
		goto aP
	}
	dR = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, bR)
	a = m.M
	bU = dR
aQ:
	if 0 <= bU {
		goto aR
	}
	d = 154
	goto a
aP:
	dS = m.Env.PyObject_SetAttr(m, c, bS, bR)
	a = m.M
	bU = dS
	goto aQ
aR:
	dT = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[183])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bW == 0 {
		goto aS
	}
	dV = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, c, bV, i)
	a = m.M
	bX = dV
aT:
	if 0 <= bX {
		goto aU
	}
	d = 155
	goto a
aS:
	dW = m.Env.PyObject_SetAttr(m, c, bV, i)
	a = m.M
	bX = dW
	goto aT
aU:
	bY = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[184])))
	ar = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[185])))
	dY = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dX, ar, dY)
	a = m.M
	if u == 0 {
		goto aV
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		f = u
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ + 1
	f = u
I:
	d2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[186])))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if b3 == 0 {
		goto aW
	}
	d4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, f, b2)
	a = m.M
	h = d4
aX:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aY
	}
	if 1073741823 < J {
		goto J
	}
	b4 = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d7 = m.G32
	if d6 == d7 {
		goto aZ
	}
	b9 = b + 68
	o = 0
	v = h
	ca = -2147483648
a0:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	l = Fn12145(m, v, b9, ca)
	a = m.M
	if o == cb {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if l != 0 {
		goto a1
	}
	d = 156
	goto a
aV:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto L
	}
	dZ = m.G8
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, b0, d0)
	a = m.M
	if d1 != 0 {
		goto a2
	}
	d = 156
	goto a
L:
	b1 = Fn12155(m, ar)
	a = m.M
	if b1 != 0 {
		f = b1
		goto I
	}
	d = 156
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aW:
	d5 = m.Env.PyObject_GetAttr(m, f, b2)
	a = m.M
	h = d5
	goto aX
M:
	if cu == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if K != 0 {
		goto a4
	}
	d = 163
	goto a
aY:
	if J <= 1073741823 {
		goto a5
	}
	d = 156
	goto a
aZ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b5 + 1
a6:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b6 + 1
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	b9 = b + 64
	o = at
	v = as
	ca = 1
	goto a0
a1:
	d8 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[187])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if ch == 0 {
		goto a8
	}
	ea = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, l)
	a = m.M
	ci = ea
a9:
	if 0 <= ci {
		goto ba
	}
	L = 156
	N = l
	goto aL
a8:
	eb = m.Env.PyObject_SetAttr(m, c, cg, l)
	a = m.M
	ci = eb
	goto a9
ba:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto P
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	ec = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[188])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cm == 0 {
		goto bb
	}
	ee = m.G34
	ef = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, c, cl, ee)
	a = m.M
	cn = ef
bc:
	if 0 <= cn {
		goto bd
	}
	d = 159
	goto a
bb:
	eg = m.G34
	eh = m.Env.PyObject_SetAttr(m, c, cl, eg)
	a = m.M
	cn = eh
	goto bc
bd:
	ei = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[189])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if cp == 0 {
		goto be
	}
	ek = m.G34
	el = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, ek)
	a = m.M
	cq = el
bf:
	if 0 <= cq {
		goto bg
	}
	d = 161
	goto a
be:
	em = m.G34
	en = m.Env.PyObject_SetAttr(m, c, co, em)
	a = m.M
	cq = en
	goto bf
bg:
	eo = m.G33
	if g == eo {
		goto Q
	}
	ep = m.G34
	if g == ep {
		goto Q
	}
	eq = m.G5
	if g != eq {
		goto bh
	}
Q:
	er = m.G33
	cu = base.B2i32(g == er)
	goto M
bh:
	cr = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cr {
		cu = cr
		goto M
	}
	d = 162
	goto a
a5:
	cs = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	ct = 156
	if cs != 0 {
		d = ct
		goto a
	}
	O = ct
	P = f
	goto d
f:
	eu = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[189])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if cB == 0 {
		goto bi
	}
	ew = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, r)
	a = m.M
	cC = ew
bj:
	if 0 <= cC {
		goto bk
	}
	d = 164
	goto a
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
bi:
	ex = m.Env.PyObject_SetAttr(m, c, cA, r)
	a = m.M
	cC = ex
	goto bj
bk:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		p = cD
		goto m
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	p = cF
	goto m
}
