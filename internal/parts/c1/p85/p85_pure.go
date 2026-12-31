//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p84"
	"unsafe"
)

func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dV, b, bu, dW, az, bv, aT, bw, aU, bx, aV, dX, dY, aW, by, aX int32
	var bz, aA, dZ, d0, d1, aY, d2, d3, bA, aZ, a0, bB, d4, bC, bD, a1 int32
	var J, K, d5, d6, d7, d8, bE, d9, bF, u, a2, ea, bG, eb, ec, F int32
	var ed, ee, ef, eg, bH, bI, bJ, aa, a3, bK, eh, H, bL, ei, ej, aB int32
	var bM, bN, bO, bP, bQ, ek, el, bR, bS, aC, em, bT, L, g, bU, a4 int32
	var ab, r, j, k, n, o, x, en, eo, bV, ep, a5, bW, a6, bX, a7 int32
	var bY, a8, bZ, b0, eq, er, es, b1, b2, c, aD, b3, b4, et, b5, eu int32
	var b6, ev, ew, s, b7, p, ex, ey, ez, eA, b8, b9, ca, cb, cc, cd int32
	var a9, ce, cf, ba, cg, ch, ci, cj, eB, h, ck, cl, eC, cm, eD, cn int32
	var eE, eF, d, bb, bc, bd, be, co, cp, eG, cq, eH, cr, eI, eJ, e int32
	var cs, ct, eK, cu, eL, cv, eM, eN, f, cw, cx, bf, eO, cy, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, aE, l, bg, e0, cz, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, aF, ac, q, bh, fc, cA, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aG, aH, t, fo, cB, fp int32
	var cC, fq, fr, i, ad, bi, bj, fs, cD, cE, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, aI, cF, fE, aJ, bk, cG, v, fF, fG, fH, w int32
	var cH, ae, fI, fJ, fK, fL, fM, cI, fN, fO, fP, fQ, fR, cJ, af, ag int32
	var ah, ai, cK, cL, cM, N, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, fS, I, cY, fT, fU, aK, cZ, c0, c1, c2, c3, c4, aj, ak, al int32
	var am, an, c5, c6, c7, c8, c9, da, db, dc, ao, ap, aq, ar, as, at int32
	var au, av, bl, bm, bn, bo, bp, bq, br, bs, bt, aw, y, O, P, Q int32
	var R, z, A, G, S, B, C, T, D, E, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aL, aM, aN, dt, du, dv int32
	var dw, dx, dy, dz, U, V, W, X, Y, Z, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, aO, dM, dN, aP, dO, dP, ax, aQ, fV, fW int32
	var fX, aR, dQ, dR, aS, dS, dT, dU, ay int32
	var fY int64
	_, _ = d1, fX
	dV = m.G0
	b = dV - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bu = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
	fY = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fY
	if l3 == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto d
	}
	if az == 0 {
		goto H
	}
	bv = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto I
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 71510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 29060
	dZ = m.G16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aA+106803, b)
	a = m.M
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS == 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dS {
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dT
	if dT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i:
	dU = m.G1
	Fn277(m, dU+71496, 544, dU+2009)
	a = m.M
	ay = 0
f:
	m.G0 = b + 128
	return ay
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dQ {
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dR
	if dR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 71510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 29060
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aQ+106803, b+32)
	a = m.M
	goto d
ao:
	ax = J + 2
	goto b
ap:
	ax = J + 3
	goto b
g:
	d9 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[2])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ea = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bG == 0 {
		goto aq
	}
	eb = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, a2, bF)
	a = m.M
	F = eb
ar:
	if F != 0 {
		goto as
	}
	aL = 0
	aM = 545
j:
	aN = 0
	dt = aN
	du = aL
	dv = aN
	dw = aM
	dx = aN
	dy = aN
at:
	dz = m.G1
	Fn277(m, dz+71496, dw, dz+2009)
	a = m.M
	U = dt
	V = du
	W = dv
	X = 0
	Y = dx
	Z = dy
J:
	if F == 0 {
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dA {
		goto k
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dB
	if dB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if U == 0 {
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dC {
		goto l
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	if W == 0 {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dE {
		goto m
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	if dF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	if Z == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	if Y == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	if V == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		ay = X
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dO {
		ay = X
		goto f
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dP
	if dP != 0 {
		ay = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ay = X
	goto f
K:
	bA = (2 - l2) & 3
	if bA == 0 {
		a1 = l2
		goto au
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bB = bA
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if d4 == 0 {
		ax = aZ
		goto b
	}
	bC = aZ + 1
	bD = bB + -1
	if bD != 0 {
		aZ = bC
		a0 = a0 + 4
		bB = bD
		goto av
	}
	a1 = bC
au:
	if uint32(l2+1) < 3 {
		goto g
	}
	J = a1
	K = b + 56 + a1<<2
aw:
	d5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d5 == 0 {
		ax = J
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if d6 != 0 {
		goto ax
	}
	ax = J + 1
	goto b
al:
	aY = 0
	d2 = m.G1
	d3 = Fn411(m, l3, bv, b+80, aY, b+56, l2, az, d2+71510, aY)
	a = m.M
	if d3 < aY {
		goto d
	}
	goto K
H:
	if l2 != 2 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto g
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = 0
	dX = m.G1
	dY = Fn411(m, l3, bv, b+80, aV, b+56, l2, az, dX+71510, aV)
	a = m.M
	if dY < aV {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto K
am:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bw + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto I
ax:
	d7 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if d7 == 0 {
		goto ao
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if d8 == 0 {
		goto ap
	}
	bE = J + 4
	if bE != 2 {
		J = bE
		K = K + 16
		goto aw
	}
	goto g
aq:
	ec = m.Env.PyObject_GetAttr(m, a2, bF)
	a = m.M
	F = ec
	goto ar
as:
	ed = m.G26
	if u == ed {
		goto L
	}
	ee = m.G14
	if u == ee {
		goto L
	}
	ef = m.G5
	if u != ef {
		goto aC
	}
L:
	eg = m.G26
	bJ = base.B2i32(u == eg)
aD:
	if bJ != 0 {
		goto aE
	}
	aa = 0
	aj = aa
	ak = aa
	al = aa
	am = aa
	an = aa
r:
	c5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < c6 {
		U = aj
		V = ak
		W = al
		X = c5
		Y = am
		Z = an
		goto J
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6 + 1
	U = aj
	V = ak
	W = al
	X = c7
	Y = am
	Z = an
	goto J
aC:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bH <= bI {
		bJ = bI
		goto aD
	}
	aL = bH
	aM = 546
	goto j
a:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto M
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if D == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto t
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto u
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		goto v
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto w
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto x
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if E == 0 {
		goto y
	}
	dr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dr {
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	if ds != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	dt = P
	du = R
	dv = T
	dw = S
	dx = O
	dy = Q
	goto at
z:
	aw = 0
	y = aw
	O = bl
	P = bm
	Q = bn
	R = bo
	z = aw
	A = aw
	G = bp
	S = bq
	B = aw
	C = aw
	T = br
	D = bs
	E = bt
	goto a
c:
	bl = ao
	bm = ap
	bn = aq
	bo = ar
	bp = as
	bq = at
	br = au
	bs = av
	bt = 0
	goto z
N:
	ao = n
	ap = c8
	aq = c9
	ar = j
	as = g
	at = da
	au = db
	av = dc
	goto c
aE:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	bK = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eh
	H = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	if H == a3 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bL + 1
aG:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[5])))
	aB = m.Env.PyObject_Vectorcall(m, ej, b+84, int32(-2147483647), H)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if aB != 0 {
		goto aH
	}
aF:
	aL = a3
	aM = 547
	goto j
aH:
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ek = m.G11
	if bQ == ek {
		goto aI
	}
	el = m.G13
	if bQ != el {
		goto aJ
	}
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		bS = 0
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bR + 1
	bS = 0
aK:
	g = u
	bU = bS
	a4 = 0
aL:
	ab = 0
	r = ab
	j = ab
	k = ab
	n = ab
	o = ab
	x = bU
A:
	if a4 != 0 {
		goto aM
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G11
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if en != eo {
		goto aN
	}
	if bV <= x {
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ep+x<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bW < 1073741824 {
		a7 = a5
		bY = bW
		goto Q
	}
	a8 = a5
R:
	c = a8
	aD = x + 1
aO:
	if r == 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	et = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[6])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b6 == 0 {
		goto aP
	}
	ev = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	s = ev
aQ:
	b7 = 549
	p = 0
	if s != 0 {
		goto aR
	}
	bb = c
	bc = b7
	bd = k
	be = p
S:
	c8 = bb
	c9 = o
	da = bc
	db = bd
	dc = be
	goto N
aJ:
	aC = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aC == 0 {
		aL = 0
		aM = 548
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(em)+112))
	if bT != 0 {
		g = aC
		bU = -1
		a4 = bT
		goto aL
	}
	L = 0
	ao = L
	ap = L
	aq = L
	ar = L
	as = aC
	at = 548
	au = L
	av = L
	goto c
aS:
	if o == 0 {
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto C
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	eG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[7])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cr == 0 {
		goto aT
	}
	eI = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	e = eI
aU:
	if e != 0 {
		goto aV
	}
	c8 = c
	c9 = d
	da = 551
	db = h
	dc = p
	goto N
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		aj = r
		ak = j
		al = k
		am = n
		an = o
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		aj = r
		ak = j
		al = k
		am = n
		an = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aj = r
	ak = j
	al = k
	am = n
	an = o
	goto r
aM:
	bZ = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bZ != 0 {
		c = bZ
		aD = x
		goto aO
	}
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto h
	}
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn276(m, b0, er)
	a = m.M
	if es != 0 {
		goto aW
	}
	bb = r
	bc = 548
	bd = k
	be = 0
	goto S
Q:
	*(*int32)(unsafe.Add(a, uint32(a7))) = bY + 1
	a8 = a7
	goto R
aN:
	if bV <= x {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+16+x<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bX {
		a8 = a6
		goto R
	}
	a7 = a6
	bY = bX
	goto Q
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aP:
	ew = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	s = ew
	goto aQ
aR:
	ex = m.G26
	if s == ex {
		goto T
	}
	ey = m.G14
	if s == ey {
		goto T
	}
	ez = m.G5
	if s != ez {
		goto aX
	}
T:
	eA = m.G26
	ca = base.B2i32(s == eA)
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if ca == 0 {
		goto aZ
	}
	cd = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[8])))
	ce = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= ce {
		h = a9
		goto V
	}
	ch = ce
	ci = cd + 908564
	cj = a9
a0:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ch + 1
	eB = *(*int32)(unsafe.Add(a, uint32(ci)))
	h = eB
V:
	if k == 0 {
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	eC = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[9])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cn == 0 {
		goto a1
	}
	eE = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	d = eE
a2:
	if d != 0 {
		goto aS
	}
	bb = c
	bc = 550
	bd = h
	be = p
	goto S
aX:
	b8 = 0
	b9 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if b8 <= b9 {
		ca = b9
		goto aY
	}
	bl = n
	bm = c
	bn = o
	bo = j
	bp = g
	bq = b7
	br = k
	bs = s
	bt = b8
	goto z
aZ:
	cf = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[10])))
	cg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cg {
		h = ba
		goto V
	}
	ch = cg
	ci = cf + 908508
	cj = ba
	goto a0
a1:
	eF = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	d = eF
	goto a2
aT:
	eJ = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	e = eJ
	goto aU
aV:
	if n == 0 {
		goto E
	}
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	eK = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[11])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cv == 0 {
		goto a3
	}
	eM = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	f = eM
a4:
	if f != 0 {
		goto a5
	}
	ao = e
	ap = c
	aq = d
	ar = j
	as = g
	at = 552
	au = h
	av = p
	goto c
a3:
	eN = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	f = eN
	goto a4
a5:
	if j == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto F
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = m.G33
	if bf != eO {
		goto a6
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		l = d
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cy + 1
	l = d
W:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e0 = m.G33
	if bg != e0 {
		goto a7
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		q = e
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
	q = e
X:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fc = m.G33
	if bh != fc {
		goto a8
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		t = f
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	t = f
Y:
	fo = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[12])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cC == 0 {
		goto a9
	}
	fq = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, c, cB)
	a = m.M
	i = fq
ba:
	ad = 553
	if i != 0 {
		goto bb
	}
	bi = 0
	y = bi
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = q
	G = g
	S = ad
	B = bi
	C = t
	T = h
	D = p
	E = bi
	goto a
a6:
	eP = m.G27
	if bf != eP {
		goto bc
	}
	eQ = m.G27
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
	eS = m.T0[eR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aE = eS
Z:
	if aE != 0 {
		l = aE
		goto W
	}
	ao = e
	ap = c
	aq = d
	ar = f
	as = g
	at = 553
	au = h
	av = p
	goto c
bc:
	eT = m.G25
	if bf == eT {
		eU = m.G25
		eV = *(*int32)(unsafe.Add(a, uint32(eU)+44))
		eW = m.T0[eV].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aE = eW
		goto Z
	}
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[13])))
	eZ = m.Env.PyObject_Format(m, d, eY)
	a = m.M
	aE = eZ
	goto Z
a7:
	e1 = m.G27
	if bg != e1 {
		goto bd
	}
	e2 = m.G27
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+44))
	e4 = m.T0[e3].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aF = e4
aa:
	if aF != 0 {
		q = aF
		goto X
	}
	ac = 0
	y = ac
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = ac
	G = g
	S = 553
	B = ac
	C = ac
	T = h
	D = p
	E = ac
	goto a
bd:
	e5 = m.G25
	if bg == e5 {
		e6 = m.G25
		e7 = *(*int32)(unsafe.Add(a, uint32(e6)+44))
		e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aF = e8
		goto aa
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[13])))
	fb = m.Env.PyObject_Format(m, e, fa)
	a = m.M
	aF = fb
	goto aa
a8:
	fd = m.G27
	if bh != fd {
		goto be
	}
	fe = m.G27
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aG = fg
ab:
	if aG != 0 {
		t = aG
		goto Y
	}
	aH = 0
	y = aH
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = q
	G = g
	S = 553
	B = aH
	C = aH
	T = h
	D = p
	E = aH
	goto a
be:
	fh = m.G25
	if bh == fh {
		fi = m.G25
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aG = fk
		goto ab
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[13])))
	fn = m.Env.PyObject_Format(m, f, fm)
	a = m.M
	aG = fn
	goto ab
a9:
	fr = m.Env.PyObject_GetAttr(m, c, cB)
	a = m.M
	i = fr
	goto ba
bb:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fs = m.G33
	if bj != fs {
		goto bf
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if cD <= 1073741823 {
		goto bg
	}
	v = i
G:
	fF = m.G5
	if h != fF {
		w = h
		goto bh
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[14])))
	w = fH
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cH + 1
bi:
	ae = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	cI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	fN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	cK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = Fn462(m, b+80, 10, fN+fO+fP+fQ+fR+16, cJ<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cJ)>>(uint(ah)%32))&ai|(cI<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cI)>>(uint(ah)%32))&ai)|(cK<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cK)>>(uint(ah)%32))&ai)|(cL<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cL)>>(uint(ah)%32))&ai)|(cM<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cM)>>(uint(ah)%32))&ai))
	a = m.M
	if N != 0 {
		goto bj
	}
	y = w
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = q
	G = g
	S = ad
	B = v
	C = t
	T = h
	D = p
	E = 0
	goto a
ac:
	if 1073741823 < bk {
		v = aJ
		goto G
	}
	cG = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		v = aJ
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	v = aJ
	goto G
bf:
	ft = m.G27
	if bj != ft {
		goto bk
	}
	fu = m.G27
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
	fw = m.T0[fv].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aI = fw
ad:
	if aI != 0 {
		goto bl
	}
	cF = 0
	y = i
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = q
	G = g
	S = ad
	B = cF
	C = t
	T = h
	D = p
	E = cF
	goto a
bg:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	aJ = i
	bk = cE
	goto ac
bk:
	fx = m.G25
	if bj == fx {
		fy = m.G25
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aI = fA
		goto ad
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[13])))
	fD = m.Env.PyObject_Format(m, i, fC)
	a = m.M
	aI = fD
	goto ad
bl:
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = aI
	bk = fE
	goto ac
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto af
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto ag
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto ah
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cU
	if cU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	fS = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[4])))
	if I == cX {
		bl = e
		bm = c
		bn = d
		bo = f
		bp = g
		bq = ad
		br = h
		bs = p
		bt = N
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cY {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cY + 1
bm:
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[5])))
	aK = m.Env.PyObject_Vectorcall(m, fU, b+72, int32(-2147483647), I)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c1 {
		goto ak
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c2
	if c2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if aK == 0 {
		ao = e
		ap = c
		aq = d
		ar = f
		as = g
		at = ad
		au = h
		av = p
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c3 {
		r = c
		j = f
		k = h
		n = e
		o = d
		x = aD
		goto A
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c4
	if c4 != 0 {
		r = c
		j = f
		k = h
		n = e
		o = d
		x = aD
		goto A
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	r = c
	j = f
	k = h
	n = e
	o = d
	x = aD
	goto A
}
func Fn2570(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, P, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				P = m.G33
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = P
				g = m.G9
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = c + 931376
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = c + 931452
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = c + 931236
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = c + 931028
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G17
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+77837, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G17
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+77837, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G17
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+77837, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bu, eh, aS, aT, bv, aU, bw, aV, ei, ej, bx, ek, by, el int32
	var bz, aW, em, aw, en, eo, ep, ax, bA, bB, ay, bC, aX, aY, bD, eq int32
	var bE, er, bF, p, E, aZ, bG, es, z, bH, Y, et, bI, bJ, bK, eu int32
	var ev, ew, az, bL, bM, bN, bO, bP, ex, ey, d, bQ, bR, ez, bS, a0 int32
	var bT, bU, bV, eA, eB, a1, a2, e, eC, bW, eD, eE, eF, eG, eH, bX int32
	var bY, bZ, F, b0, eI, a3, b1, eJ, eK, a4, h, ac, ad, ae, eL, a5 int32
	var G, eM, b2, a6, b3, a7, b4, eN, H, t, q, b5, w, b6, b7, eO int32
	var eP, I, b8, a8, b9, ca, cb, cc, cd, eQ, eR, eS, a9, eT, eU, ce int32
	var eV, cf, eW, eX, eY, eZ, Z, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var x, A, aA, cp, e0, i, e1, J, e2, v, e3, e4, e5, af, ba, bb int32
	var cq, cr, bc, bd, cs, be, e6, bf, ct, e7, cu, bg, cv, bh, bi, cw int32
	var cx, bj, cy, e8, u, aB, e9, fa, cz, cA, ag, ah, cB, aC, cC, cD int32
	var cE, cF, fb, cG, cH, aD, cI, cJ, cK, aE, cL, cM, cN, aF, cO, cP int32
	var cQ, aG, cR, cS, cT, cU, cV, fc, fd, cW, cX, fe, cY, ff, cZ, c0 int32
	var fg, c1, c2, c3, c4, c5, f, g, B, C, c, K, fh, bk, L, fi int32
	var c6, bl, c7, bm, c8, fj, N, r, s, c9, fk, aa, da, fl, fm, db int32
	var O, dc, dd, fn, de, df, dg, dh, di, dj, dk, dl, dm, dn, fo, ab int32
	var bn, fp, fq, bo, do, dp, fr, aH, dq, dr, ds, aI, dt, du, bp, ai int32
	var fs, P, D, ft, dv, fu, fv, fw, fx, fy, bq, dw, br, dx, fz, dy int32
	var bs, dz, fA, fB, bt, fC, aJ, dA, aK, dB, dC, dD, dE, aL, dF, dG int32
	var dH, dI, dJ, dK, dL, aM, dM, dN, dO, dP, aj, ak, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, j, k, l, n, o, aN, dY, dZ, aO, d0, d1, al int32
	var am, an, ao, ap, aP, d2, d3, fD, Q, R, S, T, aq, ar, as, at int32
	var d4, d5, U, y, V, W, X, d6, d7, d8, d9, ea, eb, aQ, ec, ed int32
	var aR, ee, ef, au, av int32
	var fE int64
	_, _, _ = ep, et, ew
	eg = m.G0
	b = eg - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bu = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eh
	fE = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	if l3 == 0 {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto m
	}
	if aS == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 12494
	et = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto am
	}
	bI = Y + 7696
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto ao
	}
	bJ = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto aq
	}
	bK = Y + 29060
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, Y+106803, b)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	bN = m.G1
	Fn2591(m, bN+12472, 925, bN+2886)
	a = m.M
	au = b
	av = 0
g:
	m.G0 = au + 96
	return av
h:
	if U == 0 {
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto o
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if X == 0 {
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d8 {
		goto p
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d9
	if d9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if aQ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if aR == 0 {
		au = y
		av = V
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ee {
		au = y
		av = V
		goto g
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ef
	if ef != 0 {
		au = y
		av = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	au = y
	av = V
	goto g
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	U = aq
	y = b
	V = ar
	W = as
	X = at
	goto h
d:
	if z == 0 {
		U = Q
		y = b
		V = R
		W = S
		X = T
		goto h
	}
	aq = Q
	ar = R
	as = S
	at = T
	goto s
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	fD = m.G1
	Fn2591(m, fD+12472, ap, al)
	a = m.M
	Q = am
	R = 0
	S = an
	T = ao
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	bP = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	d = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ez = m.G1
	bS = ez + 2886
	if d != 0 {
		goto au
	}
	a0 = 0
	j = bS
	k = a0
	l = a0
	n = a0
	o = 933
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1
	if d1 != 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	al = j
	am = k
	an = l
	ao = n
	ap = o
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[24])))
	z = Fn2583(m, es, b+76, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z != 0 {
		goto as
	}
	bH = 0
	al = bG + 2886
	am = bH
	an = aZ
	ao = bH
	ap = 932
	goto e
T:
	switch l2 + -1 {
	case 0:
		aX = 0
		goto X
	case 1:
		goto av
	default:
		goto al
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto f
U:
	aV = 0
	ei = m.G1
	ej = Fn2694(m, l3, l1+l2<<2, b+72, aV, b+64, l2, aS, ei+12494, aV)
	a = m.M
	if ej < aV {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx != 0 {
		aW = bx
		goto aw
	}
	ek = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < by {
		goto ax
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = by + 1
ax:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	aW = bz
aw:
	if l2 != 0 {
		p = aW
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if em != 0 {
		p = aW
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 12494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 107423
	en = m.G16
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, aw+106803, b+32)
	a = m.M
	goto m
V:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto U
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bv {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bv + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto V
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	if aX != 0 {
		p = aX
		goto i
	}
	eq = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto aB
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
aB:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	p = bF
	goto i
av:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	aX = ay
	goto X
am:
	bI = Y + 8377
	goto an
ao:
	bJ = 1
	goto ap
aq:
	bK = Y + 107423
	goto ar
au:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if d != z {
		goto aD
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if bV <= 1073741823 {
		goto aE
	}
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+87)))
	if eB&4 != 0 {
		goto aF
	}
	a1 = 0
	f = a1
	g = a1
	B = bT
	C = a1
	c = d
c:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bk = fh
aG:
	L = *(*int32)(unsafe.Add(a, uint32(bk)))
	if L == 0 {
		goto aH
	}
	fi = m.G5
	if L != fi {
		goto aI
	}
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if c6 != 0 {
		bk = c6
		goto aG
	}
	bl = 0
	N = bl
	r = bl
	s = bl
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		aa = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = fk
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	da = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[40])))
	db = 0
	O = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if aa == db {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	fn = m.G1
	if O == 0 {
		goto aL
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	if r == dg {
		goto w
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	if di != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		ab = c
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = fo
aM:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[41])))
	bo = m.Env.PyObject_VectorcallMethod(m, fq, b+72, int32(-2147483647), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	if ab == bn {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fr = m.G1
	if bo != 0 {
		goto aN
	}
	j = fr + 2886
	k = c
	l = f
	n = g
	o = 953
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(p))) = bV + 1
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
Z:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	j = dS
	k = dT
	l = dU
	n = dV
	o = dW
	goto b
aF:
	a2 = 0
	e = Fn2708(m, d, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	eC = m.G1
	bW = 938
	if e == 0 {
		j = eC + 2886
		k = d
		l = a2
		n = 0
		o = bW
		goto b
	}
	eD = m.G26
	if e == eD {
		goto aa
	}
	eE = m.G14
	if e == eE {
		goto aa
	}
	eF = m.G5
	if e != eF {
		goto aO
	}
aa:
	eG = m.G26
	bZ = base.B2i32(e == eG)
aP:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if bZ != 0 {
		goto aQ
	}
	if 1073741823 < F {
		goto ab
	}
	b0 = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eI = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[39])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		a4 = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[39])))
	a4 = eK
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	h = a4
j:
	if d != 0 {
		goto aS
	}
	ac = 933
aT:
	if d != 0 {
		goto aU
	}
	ad = bS
aV:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	a5 = eL
aW:
	G = *(*int32)(unsafe.Add(a, uint32(a5)))
	if G == 0 {
		goto aX
	}
	eM = m.G5
	if G != eM {
		goto aY
	}
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if b2 != 0 {
		a5 = b2
		goto aW
	}
	a6 = 0
	H = a6
	t = a6
	q = a6
aZ:
	b5 = 0
	w = Fn2708(m, d, 2, b5)
	a = m.M
	if w != 0 {
		goto a0
	}
	x = 0
	A = 943
ac:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if cp == aA {
		i = b5
		goto a1
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	i = e0
a1:
	e1 = m.G52
	J = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = m.G56
	if i == J {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(e2)))
	if i == v {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+84))
	if -1 < e4 {
		goto ad
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e5&64 == 0 {
		goto ad
	}
	if J == 0 {
		goto a2
	}
	af = 1
	if i == J {
		u = af
		goto a
	}
	if i == v {
		u = af
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ba != 0 {
		goto a3
	}
	bb = i
a4:
	if bb == 0 {
		goto a5
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cq != J {
		bb = cq
		goto a4
	}
	u = af
a:
	aB = u
B:
	cz = aB
a6:
	if cz == 0 {
		ah = A
		goto a7
	}
A:
	cA = m.G1
	Fn2591(m, cA+12472, A, cA+2886)
	a = m.M
	Fn2705(m, ae, b+92, b+84, b+88)
	a = m.M
	ag = Fn2708(m, d, 2, 0)
	a = m.M
	if ag != 0 {
		goto a8
	}
	ah = 946
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = H
	if aC == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	fb = m.G1
	if t != 0 {
		goto a9
	}
	j = fb + 2886
	k = d
	l = x
	n = h
	o = ah
	goto b
aO:
	eH = m.G1
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto aP
	}
	j = eH + 2886
	k = d
	l = bX
	n = 0
	o = bW
	goto b
aQ:
	if !(F < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if F == 1073741823 {
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		h = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = e
	goto j
aS:
	ac = 0
	goto aT
aU:
	ad = 0
	goto aV
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b3 + 1
ba:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b4 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4 + 1
bb:
	eN = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	t = eN
	q = a7
	goto aZ
ae:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = c2
	g = h
	B = c3
	C = c4
	c = c5
	goto c
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b6 + 1
bc:
	b7 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	I = m.Env.PyObject_VectorcallMethod(m, eP, b+72, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b8 < 1073741824 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
E:
	if I != 0 {
		goto be
	}
	x = 0
	A = 943
	goto ac
bd:
	a8 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = a8
bg:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto E
bf:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9
	goto bg
be:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = b + 76
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[43])))
	eS = m.G33
	a9 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eR != a9 {
		goto bh
	}
	ce = 24
bi:
	eV = m.G33
	cf = *(*int32)(unsafe.Add(a, uint32(eV+ce)))
	if cf == 0 {
		goto af
	}
	eW = m.G33
	eX = m.T0[cf].(func(*base.Module, int32, int32, int32, int32) int32)(m, eW, cd, -2147483646, 0)
	a = m.M
	Z = eX
bj:
	if Z != 0 {
		goto bk
	}
	x = I
	A = 944
	goto ac
af:
	eY = m.G33
	eZ = m.Env.PyObject_VectorcallDict(m, eY, cd, int32(-2147483646), int32(0))
	a = m.M
	Z = eZ
	goto bj
bh:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+85)))
	if eT&8 == 0 {
		goto af
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ce = eU
	goto bi
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	if q == ci {
		goto F
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if H == 0 {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if t == 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	c2 = I
	c3 = ac
	c4 = ad
	c5 = Z
	goto ae
a9:
	ff = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if cZ <= 1073741823 {
		goto bl
	}
	j = ff + 2886
	k = d
	l = x
	n = h
	o = ah
	goto b
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == cK {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = H
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	if aG == cR {
		goto K
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	if q == 0 {
		goto L
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	fc = m.G1
	if t != 0 {
		goto bm
	}
	f = x
	g = h
	B = A
	C = fc + 2886
	c = ag
	goto c
ad:
	e9 = m.Env.PyErr_GivenExceptionMatches(m, i, J)
	a = m.M
	if e9 != 0 {
		goto A
	}
	fa = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	cz = fa
	goto a6
a2:
	cu = 1
	if i == v {
		u = cu
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bg == 0 {
		goto bn
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= cv {
		goto bo
	}
	aB = 0
	goto B
a5:
	e6 = m.G23
	if J == e6 {
		u = af
		goto a
	}
	bf = i
bp:
	if bf == 0 {
		goto bq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if ct != v {
		bf = ct
		goto bp
	}
	u = af
	goto a
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= cr) {
		aB = 0
		goto B
	}
	bc = ba + 16
	bd = cr + -1
br:
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(cs == J) | base.B2i32(cs == v)
	if be != 0 {
		u = be
		goto a
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto br
	}
	u = be
	goto a
bq:
	e7 = m.G23
	aB = base.B2i32(v == e7)
	goto B
bn:
	bj = i
bs:
	if bj == 0 {
		goto bt
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cy != v {
		bj = cy
		goto bs
	}
	u = cu
	goto a
bo:
	bh = bg + 16
	bi = cv + -1
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	cx = base.B2i32(cw == v)
	if cw == v {
		u = cx
		goto a
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bu
	}
	u = cx
	goto a
bt:
	e8 = m.G23
	u = base.B2i32(v == e8)
	goto a
bm:
	fd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(cW <= 1073741823) {
		f = x
		g = h
		B = A
		C = fd + 2886
		c = ag
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	fe = m.G1
	cY = fe + 2886
	if cX == 0 {
		c2 = x
		c3 = A
		c4 = cY
		c5 = ag
		goto ae
	}
	f = x
	g = h
	B = A
	C = cY
	c = ag
	goto c
bl:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	fg = m.G1
	c1 = fg + 2886
	if c0 != 0 {
		j = c1
		k = d
		l = x
		n = h
		o = ah
		goto b
	}
	dS = c1
	dT = d
	dU = x
	dV = h
	dW = ah
	dX = t
	goto Z
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c7 + 1
bv:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bw:
	fj = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	r = bm
	s = fj
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Q = c
	R = bo
	S = f
	T = g
	goto d
aL:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto M
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	ai = *(*int32)(unsafe.Add(a, uint32(K)+88))
	fs = m.G56
	if ai == bp {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = *(*int32)(unsafe.Add(a, uint32(fs)))
	if P != D {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = 0
	aK = ai
by:
	dB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dB {
		goto O
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dD + 1
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = N
	if aL == 0 {
		goto P
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dG
	if dG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if r == 0 {
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		goto Q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if s != 0 {
		goto bA
	}
	Q = c
	R = p
	S = f
	T = g
	goto d
k:
	dL = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = N
	if aM == 0 {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	if r == 0 {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto S
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if O != 0 {
		goto bB
	}
	aj = 949
bC:
	if O != 0 {
		goto bD
	}
	ak = fn + 2886
bE:
	if s != 0 {
		goto bF
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if dv&67108864 == 0 {
		goto bG
	}
	fu = Fn2704(m, P, D)
	a = m.M
	bt = fu
ai:
	if bt == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aJ = fC
aj:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = dA
	if aJ == dA {
		goto O
	}
	aK = aJ
	goto by
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+84))
	if -1 < fw {
		goto l
	}
	if -1 < dv {
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if fx&1073741824 == 0 {
		goto l
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if fy&64 == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if bq == 0 {
		goto bH
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if dw < 1 {
		goto k
	}
	br = bq + 16
	dx = dw
bI:
	fz = *(*int32)(unsafe.Add(a, uint32(br)))
	if fz == D {
		aJ = ai
		goto aj
	}
	dy = dx + -1
	if dy == 0 {
		goto k
	}
	br = br + 4
	dx = dy
	goto bI
l:
	fB = m.Env.PyErr_GivenExceptionMatches(m, P, D)
	a = m.M
	bt = fB
	goto ai
bH:
	bs = P
bJ:
	if bs == 0 {
		goto bK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dz != D {
		bs = dz
		goto bJ
	}
	aJ = ai
	goto aj
bK:
	fA = m.G23
	bt = base.B2i32(D == fA)
	goto ai
bA:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dJ <= 1073741823) {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Q = c
	R = p
	S = f
	T = g
	goto d
bB:
	aj = B
	goto bC
bD:
	ak = C
	goto bE
bF:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dQ <= 1073741823) {
		j = ak
		k = c
		l = f
		n = g
		o = aj
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR == 0 {
		dS = ak
		dT = c
		dU = f
		dV = g
		dW = aj
		dX = s
		goto Z
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
}
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cj, b, ck, j, D, E, at, F, au, G, cl, cm, cn, H, av int32
	var co, cp, aw, cq, cr, cs, ct, ax, cu, cv, cw, cx, ay, cy, cz, cA int32
	var cB, az, cC, cD, cE, cF, aA, cG, cH, cI, cJ, I, aB, cK, cL, aC int32
	var cM, cN, cO, cP, aD, cQ, cR, cS, cT, aE, cU, cV, cW, cX, aF, cY int32
	var cZ, c0, c1, aG, c2, c3, c4, c5, aH, c6, c7, c8, c9, aI, da, db int32
	var dc, dd, aJ, de, df, dg, dh, aK, di, dj, dk, dl, aL, dm, dn, do int32
	var dp, aM, dq, dr, ds, J, aN, dt, du, aO, dv, dw, dx, dy, aP, dz int32
	var dA, aQ, r, aR, s, aS, dB, aT, dC, aU, t, aV, dD, aW, dE, aX int32
	var u, dF, K, dG, L, aY, N, aZ, dH, O, a0, dI, dJ, a1, dK, dL int32
	var dM, dN, a2, dO, dP, dQ, dR, a3, dS, dT, dU, dV, a4, dW, dX, dY int32
	var dZ, a5, d0, d1, d2, d3, P, a6, d4, d5, a7, d6, d7, d8, d9, a8 int32
	var ea, eb, ec, ed, a9, ee, ef, eg, eh, ba, ei, ej, ek, el, bb, em int32
	var en, eo, ep, bc, eq, er, es, et, bd, eu, ev, ew, ex, be, ey, ez int32
	var eA, eB, bf, eC, eD, eE, eF, bg, eG, eH, eI, eJ, bh, eK, eL, eM int32
	var Q, bi, eN, eO, bj, eP, eQ, eR, eS, bk, eT, eU, bl, v, bm, R int32
	var bn, eV, bo, eW, bp, S, bq, eX, br, eY, bs, w, eZ, e0, e1, f int32
	var g, h, bt, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, x, bu, e2, bv, bw, y int32
	var e3, e4, bx, by, bz, bA, bB, c, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, z, d, b2, e5, e6, e7, b3, e8, e9, fa, n, b4, fb, fc int32
	var fd, fe, e, o, p, b5, b6, k, l, b7, q, i, b8, b9, aq, A int32
	var ca, cb, cc, cd, B, ff, fg, fh, ar, C, ce, cf, cg, ch, ci int32
	_, _, _ = e1, e3, fh
	as = 0
	cj = m.G0
	b = cj - 288
	m.G0 = b
	base.MemoryFill(m, b+176, as, int32(104))
	ck = m.G1
	base.MemoryCopy(m, b+64, ck+764368, int32(108))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 62534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29060
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, w+106803, b)
	a = m.M
d:
	ar = 0
q:
	C = *(*int32)(unsafe.Add(a, uint32(b+176+ar)))
	if C == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	cg = ar + 4
	if cg != 104 {
		ar = cg
		goto q
	}
	ch = m.G1
	Fn3811(m, ch+62505, 1427, ch+1634)
	a = m.M
	ci = 0
r:
	m.G0 = b + 288
	return ci
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 62534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29060
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, B+106803, b+32)
	a = m.M
	goto d
b:
	bt = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+264))
	U = *(*int32)(unsafe.Add(a, uint32(b)+260))
	V = *(*int32)(unsafe.Add(a, uint32(b)+256))
	W = *(*int32)(unsafe.Add(a, uint32(b)+252))
	X = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+220))
	af = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+196))
	al = *(*int32)(unsafe.Add(a, uint32(b)+192))
	am = *(*int32)(unsafe.Add(a, uint32(b)+188))
	an = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+176))
	x = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[45])))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[46])))
	if bu < 1 {
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if e2 != 112 {
		goto m
	}
	bv = m.G1
	bw = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[46]))) = bw
	y = *(*int32)(unsafe.Add(a, uint32(bv+939556+bw<<2)+2528))
	base.MemoryFill(m, y, int32(0), int32(112))
	e3 = m.Env.PyObject_Init(m, y, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	c = y
s:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ap
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bD {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bE + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = am
	bF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bF {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bF + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = al
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bG {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bG + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bH {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aj
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bI {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bI + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bK {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bK + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ag
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bL + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bM {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bM + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bN + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bO {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ac
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bP + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bQ + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aa
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Z
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bT {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = X
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bU + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bV + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bY + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
S:
	z = 1480
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		k = c
		l = z
		goto a
	}
	b2 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[47])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[48])))
	e7 = m.Env.PyDict_SetItem(m, d, e5, e6)
	a = m.M
	if e7 < 0 {
		goto f
	}
	b3 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[49])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[48])))
	fa = m.Env.PyDict_SetItem(m, d, e8, e9)
	a = m.M
	if fa < 0 {
		goto f
	}
	n = m.G1
	b4 = 0
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	fe = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	e = Fn3795(m, n+764476, b4, fb, c, fc, fd, fe)
	a = m.M
	if e == b4 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		q = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		q = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		q = e
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = e
	i = c
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aq = 0
T:
	A = *(*int32)(unsafe.Add(a, uint32(b+176+aq)))
	if A == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	cc = aq + 4
	if cc != 104 {
		aq = cc
		goto T
	}
	ci = q
	goto r
i:
	if l2 != 2 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aY {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aY + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	dH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dH != 0 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a0 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
W:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dI != 0 {
		goto Y
	}
	dJ = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < a1 {
		goto Z
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = a1 + 1
Z:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dL
Y:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dM != 0 {
		goto aa
	}
	dN = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < a2 {
		goto ab
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = a2 + 1
ab:
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
aa:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dQ != 0 {
		goto ac
	}
	dR = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < a3 {
		goto ad
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = a3 + 1
ad:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dT
ac:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dU != 0 {
		goto ae
	}
	dV = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < a4 {
		goto af
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = a4 + 1
af:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dX
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dY != 0 {
		goto ag
	}
	dZ = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < a5 {
		goto ah
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = a5 + 1
ah:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d1
ag:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if d2 != 0 {
		goto ai
	}
	d3 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[44])))
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a6 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = P
ai:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d4 != 0 {
		goto ak
	}
	d5 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < a7 {
		goto al
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = a7 + 1
al:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
ak:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d8 != 0 {
		goto am
	}
	d9 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < a8 {
		goto an
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = a8 + 1
an:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
am:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ec != 0 {
		goto ao
	}
	ed = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a9 {
		goto ap
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a9 + 1
ap:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
ao:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eg != 0 {
		goto aq
	}
	eh = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ba {
		goto ar
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = ba + 1
ar:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ej
aq:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ek != 0 {
		goto as
	}
	el = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bb {
		goto at
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bb + 1
at:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = en
as:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eo != 0 {
		goto au
	}
	ep = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bc {
		goto av
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bc + 1
av:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = er
au:
	es = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if es != 0 {
		goto aw
	}
	et = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bd {
		goto ax
	}
	eu = m.G26
	*(*int32)(unsafe.Add(a, uint32(eu))) = bd + 1
ax:
	ev = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ev
aw:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ew != 0 {
		goto ay
	}
	ex = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < be {
		goto az
	}
	ey = m.G14
	*(*int32)(unsafe.Add(a, uint32(ey))) = be + 1
az:
	ez = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ez
ay:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eA != 0 {
		goto aA
	}
	eB = m.G14
	bf = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bf {
		goto aB
	}
	eC = m.G14
	*(*int32)(unsafe.Add(a, uint32(eC))) = bf + 1
aB:
	eD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eD
aA:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eE != 0 {
		goto aC
	}
	eF = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < bg {
		goto aD
	}
	eG = m.G14
	*(*int32)(unsafe.Add(a, uint32(eG))) = bg + 1
aD:
	eH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eH
aC:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eI != 0 {
		goto aE
	}
	eJ = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bh {
		goto aF
	}
	eK = m.G26
	*(*int32)(unsafe.Add(a, uint32(eK))) = bh + 1
aF:
	eL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eL
aE:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eM != 0 {
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Q
aG:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eN != 0 {
		goto aI
	}
	eO = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < bj {
		goto aJ
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = bj + 1
aJ:
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eQ
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eR != 0 {
		goto aK
	}
	eS = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < bk {
		goto aL
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = bk + 1
aL:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eU
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bl != 0 {
		R = bl
		goto aM
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bm + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = v
	R = v
aM:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bn != 0 {
		S = bn
		goto aO
	}
	eV = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bo {
		goto aP
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bo + 1
aP:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bp
	S = bp
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bq != 0 {
		f = bq
		g = S
		h = R
		goto b
	}
	eX = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < br {
		goto aQ
	}
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(eY))) = br + 1
aQ:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bs
	f = bs
	g = S
	h = R
	goto b
j:
	G = 0
	cl = m.G1
	cm = Fn3972(m, l3, l1+l2<<2, b+64, G, b+176, l2, D, cl+62534, G)
	a = m.M
	if cm < G {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cn != 0 {
		goto aR
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
aR:
	co = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if co != 0 {
		goto aT
	}
	cp = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aw {
		goto aU
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aw + 1
aU:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cr
aT:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cs != 0 {
		goto aV
	}
	ct = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ax {
		goto aW
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax + 1
aW:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cv
aV:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cw != 0 {
		goto aX
	}
	cx = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ay {
		goto aY
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = ay + 1
aY:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cz
aX:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cA != 0 {
		goto aZ
	}
	cB = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < az {
		goto a0
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = az + 1
a0:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cE != 0 {
		goto a1
	}
	cF = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aA {
		goto a2
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aA + 1
a2:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cH
a1:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cI != 0 {
		goto a3
	}
	cJ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[44])))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = I
a3:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cK != 0 {
		goto a5
	}
	cL = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aC {
		goto a6
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aC + 1
a6:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
a5:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cO != 0 {
		goto a7
	}
	cP = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aD {
		goto a8
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aD + 1
a8:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cR
a7:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cS != 0 {
		goto a9
	}
	cT = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aE {
		goto ba
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aE + 1
ba:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cV
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cW != 0 {
		goto bb
	}
	cX = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aF {
		goto bc
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aF + 1
bc:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cZ
bb:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c0 != 0 {
		goto bd
	}
	c1 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aG {
		goto be
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aG + 1
be:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c3
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c4 != 0 {
		goto bf
	}
	c5 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aH {
		goto bg
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aH + 1
bg:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c7
bf:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c8 != 0 {
		goto bh
	}
	c9 = m.G26
	aI = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aI {
		goto bi
	}
	da = m.G26
	*(*int32)(unsafe.Add(a, uint32(da))) = aI + 1
bi:
	db = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = db
bh:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dc != 0 {
		goto bj
	}
	dd = m.G14
	aJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aJ {
		goto bk
	}
	de = m.G14
	*(*int32)(unsafe.Add(a, uint32(de))) = aJ + 1
bk:
	df = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = df
bj:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dg != 0 {
		goto bl
	}
	dh = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aK {
		goto bm
	}
	di = m.G14
	*(*int32)(unsafe.Add(a, uint32(di))) = aK + 1
bm:
	dj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dj
bl:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dk != 0 {
		goto bn
	}
	dl = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aL {
		goto bo
	}
	dm = m.G14
	*(*int32)(unsafe.Add(a, uint32(dm))) = aL + 1
bo:
	dn = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dn
bn:
	do = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if do != 0 {
		goto bp
	}
	dp = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aM {
		goto bq
	}
	dq = m.G26
	*(*int32)(unsafe.Add(a, uint32(dq))) = aM + 1
bq:
	dr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dr
bp:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ds != 0 {
		goto br
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
br:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dt != 0 {
		goto bt
	}
	du = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aO {
		goto bu
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = aO + 1
bu:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dw
bt:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dx != 0 {
		goto bv
	}
	dy = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aP {
		goto bw
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = aP + 1
bw:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dA
bv:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aQ != 0 {
		s = aQ
		goto bx
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = r
	s = r
bx:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aS != 0 {
		t = aS
		goto bz
	}
	dB = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aT {
		goto bA
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aT + 1
bA:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aU
	t = aU
bz:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aV != 0 {
		u = aV
		goto bB
	}
	dD = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < aW {
		goto bC
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = aW + 1
bC:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aX
	u = aX
bB:
	if 1 < uint32(l2) {
		f = u
		g = t
		h = s
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if dF == 0 {
		cd = l2
		goto l
	}
	K = l2 + 1
	if K == 2 {
		f = u
		g = t
		h = s
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b+176+K<<2)))
	if dG == 0 {
		cd = K
		goto l
	}
	f = u
	g = t
	h = s
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	goto j
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	goto k
a:
	b7 = m.G1
	Fn3811(m, b7+62505, l, b7+1634)
	a = m.M
	q = 0
	i = k
	goto c
m:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	bx = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if bx != 0 {
		c = bx
		goto s
	}
	by = 1427
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		k = bz
		l = by
		goto a
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	k = bB
	l = by
	goto a
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		k = c
		l = z
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		k = c
		l = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = c
	l = z
	goto a
}
func Fn4955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dY, b, dZ, aC, aD, ba, d0, d1, E, ai, d2, d3, d4, aj, bb int32
	var R, bc, aE, S, d5, aF, F, d6, bd, aG, ak, d7, d8, d9, be, bf int32
	var bg, aH, bh, ea, G, c, d, bi, eb, aI, ec, T, bj, bk, ed, ee int32
	var ef, aJ, H, eg, bl, eh, bm, ei, ej, g, bn, bo, ek, el, al, aK int32
	var bp, bq, br, bs, q, h, bt, bu, em, en, r, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, s, bE, bF, bG, bH, bI, aL, bJ, bK, aM, bL, bM int32
	var bN, am, bO, bP, bQ, bR, bS, bT, bU, j, bV, eo, an, I, t, ep int32
	var bW, eq, er, es, et, eu, aN, bX, bY, aO, ev, bZ, aP, b0, ew, ex int32
	var aQ, ao, ey, aR, ez, U, b1, b2, eA, eB, eC, b3, k, eD, b4, eE int32
	var b5, eF, eG, u, aS, ap, b6, b7, eH, eI, l, eJ, eK, eL, eM, eN int32
	var aT, b8, b9, ca, cb, cc, cd, eO, aq, ce, eP, P, eQ, eR, e, V int32
	var cf, cg, ch, eS, aU, eT, W, ci, cj, eU, eV, eW, ck, n, eX, cl int32
	var eY, cm, eZ, e0, i, aV, cn, co, e1, cp, e2, cq, e3, e4, J, e5 int32
	var e6, aW, aX, cr, cs, ct, cu, cv, K, cw, Q, e7, L, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, aY, cH, cI, cJ, cK, cL, e8, aZ, e9 int32
	var X, cM, cN, fa, fb, fc, cO, o, fd, cP, fe, cQ, ff, fg, p, cR int32
	var cS, cT, fh, fi, Y, Z, cU, cV, a0, a1, cW, cX, v, N, ar, as int32
	var cY, cZ, c0, c1, c2, c3, w, aa, ab, at, c4, c5, c6, au, c7, c8 int32
	var c9, av, da, db, dc, aw, dd, de, df, dg, dh, di, dj, dk, dl, f int32
	var O, ac, dm, a2, a3, a4, dn, a5, a6, a7, do, x, y, a8, dp, dq int32
	var dr, ds, dt, du, ad, z, A, B, C, D, ae, dv, ax, dw, dx, dy int32
	var dz, dA, dB, ay, dC, dD, dE, dF, az, dG, dH, aA, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, af, ag, dT, dU, aB, dV, dW, dX, ah int32
	var fj int64
	_, _ = d4, d9
	a9 = 0
	dY = m.G0
	b = dY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	dZ = m.G1
	fj = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fj
	if l3 == a9 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto b
	}
	if aC == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 66211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 107423
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ak+106803, b)
	a = m.M
b:
	dX = m.G1
	Fn4659(m, dX+66184, 266, dX+1823)
	a = m.M
	ah = 0
g:
	m.G0 = b + 80
	return ah
P:
	bi = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[55])))
	aI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56])))
	ec = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aI, ec)
	a = m.M
	if T == 0 {
		goto at
	}
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bj + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	H = T
av:
	eg = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[57])))
	eh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bm == 0 {
		goto aw
	}
	ei = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, H, bl)
	a = m.M
	g = ei
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if g == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto Q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	ek = *(*int32)(unsafe.Add(a, uint32(g)+4))
	el = m.G32
	if ek == el {
		goto ay
	}
	q = g
	h = 0
	bt = aE
	bu = -2147483647
az:
	em = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	en = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aB:
	bw = m.Env.PyObject_Vectorcall(m, q, bt, bu, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	if h == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bw == bD {
		goto aC
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	if c == bE {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	aL = 0
	if d == aL {
		f = s
		O = aL
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		f = s
		O = aL
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	aM = 0
	if bK == aM {
		dk = s
		dl = aM
		goto T
	}
	f = s
	O = aM
c:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= ac {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	if ac == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	af = O
	ag = f
aD:
	if af == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == 0 {
		ah = ag
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		ah = ag
		goto g
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		ah = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = ag
	goto g
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 1
aF:
	aH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bh + 1
aG:
	ea = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	c = aH
	d = ea
	goto P
aH:
	if E == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
o:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	aE = b + 60
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aF = d5
aI:
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	if F == 0 {
		goto aJ
	}
	d6 = m.G5
	if F != d6 {
		goto aE
	}
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bd != 0 {
		aF = bd
		goto aI
	}
	aG = 0
	G = aG
	c = aG
	d = aG
	goto P
N:
	if l2 != 1 {
		goto as
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	R = aj
	goto o
O:
	d0 = m.G1
	d1 = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, aC, d0+66211)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d1 < 0 {
		goto aH
	}
	if l2 != 0 {
		R = E
		goto o
	}
	if E != 0 {
		R = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 66211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 107423
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ai+106803, b+32)
	a = m.M
	goto b
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	goto O
e:
	dv = *(*int32)(unsafe.Add(a, uint32(S)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = G
	if ax == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dC {
		goto s
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dD
	if dD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto t
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if az == 0 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		goto u
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dI {
		goto v
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dJ
	if dJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		goto w
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	if dL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dO {
		goto y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dP
	if dP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	dS = m.G1
	Fn4659(m, dS+66184, ae, dS+1823)
	a = m.M
	af = ad
	ag = 0
	goto aD
U:
	du = 0
	ad = du
	z = dp
	A = du
	B = dq
	C = dr
	D = ds
	ae = dt
	goto e
a:
	a8 = 0
	dp = x
	dq = a8
	dr = a8
	ds = a8
	dt = y
	goto U
V:
	x = j
	y = 272
	goto a
A:
	do = 0
	dp = a5
	dq = do
	dr = a6
	ds = do
	dt = a7
	goto U
B:
	dn = 0
	ad = e
	z = aq
	A = dn
	B = a2
	C = dn
	D = a3
	ae = a4
	goto e
W:
	dm = 0
	a2 = dm
	a3 = dm
	a4 = 275
	goto B
X:
	x = 0
	y = 277
	goto a
T:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = dk
	O = dl
	goto c
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bV = *(*int32)(unsafe.Add(a, uint32(S)+88))
	eo = m.G17
	an = 268
	if bV == j {
		x = j
		y = an
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	t = *(*int32)(unsafe.Add(a, uint32(eo)))
	if I == t {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if bW&67108864 == 0 {
		goto aM
	}
	eq = Fn4921(m, I, t)
	a = m.M
	aQ = eq
Y:
	if aQ == 0 {
		x = j
		y = an
		goto a
	}
C:
	ao = m.G1
	Fn4659(m, ao+66184, 268, ao+1823)
	a = m.M
	Fn4920(m, S, b+76, b+68, b+72)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[55])))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[59])))
	ez = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aR, ez)
	a = m.M
	if U == 0 {
		goto aN
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		k = U
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1 + 1
	k = U
Z:
	eD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[60])))
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if b5 == 0 {
		goto aO
	}
	eF = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, k, b4)
	a = m.M
	u = eF
aP:
	aS = 272
	if u != 0 {
		goto aQ
	}
	ap = 0
	ad = ap
	z = j
	A = k
	B = ap
	C = ap
	D = ap
	ae = aS
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto f
at:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aR
	}
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bk, ee)
	a = m.M
	if ef == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	aJ = Fn4666(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ == 0 {
		goto aa
	}
	H = aJ
	goto av
aw:
	ej = m.Env.PyObject_GetAttr(m, H, bl)
	a = m.M
	g = ej
	goto ax
aA:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	if h == bQ {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto h
d:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == bN {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	if bP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto f
ay:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto ab
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	q = al
	h = aK
	bt = b + 56
	bu = 2
	goto az
aC:
	if s == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
aM:
	er = *(*int32)(unsafe.Add(a, uint32(I)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto i
	}
	if -1 < bW {
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if et&1073741824 == 0 {
		goto i
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if eu&64 == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if aN == 0 {
		goto aU
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if bX < 1 {
		x = j
		y = an
		goto a
	}
	bY = bX
	aO = aN + 16
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ev == t {
		goto C
	}
	bZ = bY + -1
	if bZ == 0 {
		x = j
		y = an
		goto a
	}
	bY = bZ
	aO = aO + 4
	goto aV
i:
	ex = m.Env.PyErr_GivenExceptionMatches(m, I, t)
	a = m.M
	aQ = ex
	goto Y
aU:
	aP = I
aW:
	if aP == 0 {
		goto aX
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if b0 != t {
		aP = b0
		goto aW
	}
	goto C
aX:
	ew = m.G23
	aQ = base.B2i32(t == ew)
	goto Y
aN:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aY
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, b2, eB)
	a = m.M
	if eC == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b3 = Fn4666(m, aR)
	a = m.M
	if b3 == 0 {
		goto V
	}
	k = b3
	goto Z
aO:
	eG = m.Env.PyObject_GetAttr(m, k, b4)
	a = m.M
	u = eG
	goto aP
aQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto ac
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[61])))
	l = m.Env.PyObject_RichCompare(m, u, eI, int32(5))
	a = m.M
	if l == 0 {
		a5 = j
		a6 = u
		a7 = aS
		goto A
	}
	eJ = m.G26
	if l == eJ {
		goto ad
	}
	eK = m.G14
	if l == eK {
		goto ad
	}
	eL = m.G5
	if l != eL {
		goto aZ
	}
ad:
	eM = m.G26
	aT = base.B2i32(l == eM)
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto ae
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	ca = 0
	if aT < ca {
		a5 = ca
		a6 = u
		a7 = aS
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto af
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if aT == 0 {
		goto a1
	}
	cd = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	aq = 0
	ce = 273
	eP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[63])))
	P = Fn4651(m, eP, b+56, 1)
	a = m.M
	if P == aq {
		x = aq
		y = ce
		goto a
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[62])))
	e = Fn4652(m, P, eR)
	a = m.M
	if e == 0 {
		a5 = aq
		a6 = P
		a7 = ce
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	if V == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto ag
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	ch = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[55])))
	aU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[56])))
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aU, eT)
	a = m.M
	if W == 0 {
		goto a2
	}
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		n = W
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ci + 1
	n = W
ah:
	eX = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[57])))
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cm == 0 {
		goto a3
	}
	eZ = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, n, cl)
	a = m.M
	i = eZ
a4:
	aV = 275
	if i != 0 {
		goto a5
	}
	a2 = 0
	a3 = n
	a4 = aV
	goto B
aZ:
	eN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aT = eN
	goto a0
ai:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c6
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == c6 {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == c9 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	dc = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = G
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	if aw == dd {
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
I:
	if c == 0 {
		goto J
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto J
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if d == 0 {
		f = aa
		O = ab
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		f = aa
		O = ab
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		f = aa
		O = ab
		goto c
	}
	dk = aa
	dl = ab
	goto T
a1:
	cL = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[55])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[56])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aZ, e9)
	a = m.M
	if X == 0 {
		goto a6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		o = X
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cM + 1
	o = X
aj:
	fd = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[57])))
	fe = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cQ == 0 {
		goto a7
	}
	ff = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, o, cP)
	a = m.M
	p = ff
a8:
	cR = 277
	if p == 0 {
		x = o
		y = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto ak
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fi = m.G32
	if fh == fi {
		goto a9
	}
	v = 0
	N = p
	ar = -2147483647
	as = aE
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cY = 0
	cZ = Fn4655(m, N, as, ar, cY)
	a = m.M
	if v == cY {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	w = 0
	if cZ == w {
		ad = w
		z = w
		A = w
		B = w
		C = w
		D = w
		ae = cR
		goto e
	}
	aa = cZ
	ab = w
	goto ai
a2:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto ba
	}
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cj, eV)
	a = m.M
	if eW == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	ck = Fn4666(m, aU)
	a = m.M
	if ck == 0 {
		goto W
	}
	n = ck
	goto ah
a3:
	e0 = m.Env.PyObject_GetAttr(m, n, cl)
	a = m.M
	i = e0
	goto a4
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto am
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	e1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[64])))
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cq == 0 {
		goto bb
	}
	e3 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, e, cp)
	a = m.M
	J = e3
bc:
	if J != 0 {
		goto bd
	}
	a2 = i
	a3 = 0
	a4 = aV
	goto B
bb:
	e4 = m.Env.PyObject_GetAttr(m, e, cp)
	a = m.M
	J = e4
	goto bc
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e6 = m.G32
	if e5 == e6 {
		goto be
	}
	cv = -2147483647
	K = 0
	cw = aE
	Q = i
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	e7 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[65])))
	if L == 0 {
		cH = K
		cI = Q
		cJ = J
		goto bg
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cx + 1
bh:
	cy = m.Env.PyObject_Vectorcall(m, Q, cw, cv, L)
	a = m.M
	if K == 0 {
		goto M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto an
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cD {
		goto ao
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cE
	if cE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto ap
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ap:
	if cy != 0 {
		goto bi
	}
	aY = 0
	cH = aY
	cI = aY
	cJ = aY
bg:
	cK = 0
	ad = e
	z = cK
	A = cH
	B = cI
	C = cK
	D = cJ
	ae = aV
	goto e
be:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cr {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cr + 1
bj:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
bk:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto aq
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	cv = 2
	K = aX
	cw = b + 56
	Q = aW
	goto bf
bi:
	aa = cy
	ab = e
	goto ai
a6:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bl
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cN, fb)
	a = m.M
	if fc == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cO = Fn4666(m, aZ)
	a = m.M
	if cO == 0 {
		goto X
	}
	o = cO
	goto aj
a7:
	fg = m.Env.PyObject_GetAttr(m, o, cP)
	a = m.M
	p = fg
	goto a8
a9:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cU {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU + 1
bm:
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV + 1
bn:
	a0 = 2
	a1 = b + 56
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		v = Z
		N = Y
		ar = a0
		as = a1
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		v = Z
		N = Y
		ar = a0
		as = a1
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = Z
	N = Y
	ar = a0
	as = a1
	goto K
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bD, eu, b, c, ev, ew, bE, ex, ey, ez, bF, eA, a7, eB, W, bG int32
	var bH, eC, eD, eE, bI, u, v, K, X, bJ, Y, eF, bK, eG, eH, eI int32
	var eJ, eK, bL, o, eL, bM, a8, eM, bN, eN, eO, s, bO, bP, eP, bQ int32
	var eQ, bR, eR, eS, L, bS, bT, eT, eU, a9, ba, bU, bV, bW, bX, bY int32
	var Z, N, bZ, b0, O, b1, b2, b3, b4, b5, b6, b7, eV, eW, b8, b9 int32
	var ca, cb, aJ, bb, cc, eX, cd, ce, P, eY, eZ, cf, cg, ch, ci, w int32
	var cj, ck, e0, aa, e1, e2, e3, e4, e5, p, cl, cm, e6, e7, bc, ab int32
	var aK, cn, co, cp, bd, e8, e9, q, cq, cr, fa, fb, fc, fd, cs, ct int32
	var be, cu, cv, cw, aL, fe, ff, cx, fg, bf, fh, ac, cy, cz, fi, fj int32
	var fk, cA, cB, fl, bg, fm, ad, cC, cD, fn, fo, fp, cE, r, bh, fq int32
	var ae, aM, fr, fs, bi, bj, cF, cG, cH, cI, af, Q, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, ag, cW, ft, bk, fu, ah, cX int32
	var cY, fv, fw, fx, cZ, t, fy, fz, bl, bm, c0, c1, c2, c3, c4, ai int32
	var R, c5, fA, fB, c6, n, c7, c8, c9, da, fC, bn, fD, db, dc, dd int32
	var de, fE, fF, fG, fH, fI, df, fJ, aN, bo, dg, aO, dh, f, g, d int32
	var bp, D, S, aj, di, dj, dk, fK, aP, dl, dm, dn, fL, fM, do, dp int32
	var aQ, dq, fN, bq, aR, dr, fO, ds, br, dt, du, ak, fP, dv, fQ, fR int32
	var fS, fT, fU, dw, al, fV, fW, fX, fY, dx, dy, fZ, f0, f1, aS, dz int32
	var aT, dA, bs, dB, dC, dD, dE, bt, am, an, ao, dF, dG, h, dH, dI int32
	var f2, f3, aU, E, dJ, f4, T, f5, ap, f6, f7, dK, dL, bu, dM, dN int32
	var dO, aq, ar, as, at, aV, dP, dQ, aW, dR, dS, aX, dT, dU, f8, f9 int32
	var ga, bv, bw, aY, dV, dW, gb, gc, gd, ge, gf, au, dX, av, aw, ax int32
	var ay, az, aA, aB, dY, dZ, aZ, U, d0, d1, gg, d2, bx, a0, d3, d4 int32
	var aC, aD, aE, aF, aG, aH, aI, d5, i, j, k, l, d6, d7, V, d8 int32
	var d9, ea, eb, ec, ed, ee, x, y, z, A, B, C, by, bz, bA, bB int32
	var ef, a1, a2, a3, a4, a5, a6, eg, eh, F, G, H, I, J, ei, ej int32
	var ek, el, em, en, eo, ep, e, gh, eq, bC, gi, er, es int32
	var et int64
	_, _, _, _, _, _ = eY, e9, fI, fY, f1, gf
	bD = 0
	eu = m.G0
	b = eu - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ev {
	case 0:
		goto al
	case 1:
		goto am
	default:
		er = b
		es = bD
	}
an:
	m.G0 = er + 80
	return es
B:
	gi = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	er = bC
	es = gi
	goto an
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	bC = b
	goto B
a:
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gh == 0 {
		goto c
	}
	Fn4949(m, 0)
	a = m.M
	eq = m.G1
	Fn4659(m, eq+53710, e, eq+1823)
	a = m.M
	goto c
f:
	if H == 0 {
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ei {
		goto i
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ej
	if ej != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	if F == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if I == 0 {
		e = G
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		e = G
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ep
	if ep != 0 {
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = G
	goto a
C:
	eg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eg {
		F = a1
		G = a2
		H = a4
		I = a5
		J = a6
		goto f
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eh
	if eh != 0 {
		F = a1
		G = a2
		H = a4
		I = a5
		J = a6
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	F = a1
	G = a2
	H = a4
	I = a5
	J = a6
	goto f
l:
	ef = 0
	a1 = ef
	a2 = by
	a3 = bz
	a4 = bA
	a5 = ef
	a6 = bB
	goto C
d:
	if z == 0 {
		F = x
		G = y
		H = A
		I = B
		J = C
		goto f
	}
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	goto C
D:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	x = ed
	y = d9
	z = ea
	A = eb
	B = ec
	C = ee
	goto d
ao:
	d7 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d7
	V = 0
	if d7 != 0 {
		x = V
		y = aG
		z = aH
		A = aI
		B = V
		C = V
		goto d
	}
	d8 = aF
	d9 = aG
	ea = aH
	eb = aI
	ec = V
	ed = V
	ee = V
	goto D
b:
	d6 = 0
	x = d6
	y = i
	z = j
	A = k
	B = l
	C = d6
	goto d
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if d5 <= 1073741823 {
		goto ao
	}
	i = aG
	j = aH
	k = aI
	l = 0
	goto b
e:
	aF = aC
	aG = aD
	aH = aE
	aI = 0
	goto m
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	if a0 == 0 {
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d3 {
		goto c
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d4
	if d4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto c
o:
	d2 = 0
	by = 1296
	bz = ag
	bA = d2
	bB = d2
	goto l
g:
	m.Env.PyErr_Clear(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	Fn4616(m, gg)
	a = m.M
	goto c
p:
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if dY <= 1073741823 {
		goto ap
	}
	x = aB
	y = aw
	z = ax
	A = ay
	B = az
	C = aA
	goto d
F:
	d = l2
	bp = dh
G:
	switch bp {
	case 0:
		goto aq
	default:
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = m.G13
	if dn == fL {
		goto ar
	}
	fM = m.G11
	if dn != fM {
		goto as
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if do != 3 {
		al = do
		goto H
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dq {
		bq = dp
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dq + 1
	fN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = fN
at:
	aR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dr {
		ds = bq
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dr + 1
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ds = fO
au:
	br = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(br)))
	if dt <= 1073741823 {
		dC = aQ
		dD = dt
		dE = aR
		bt = br
		goto I
	}
	am = aQ
	an = aR
	ao = br
J:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		aq = d
		ar = am
		as = an
		at = ao
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG == 0 {
		bu = d
		dM = am
		dN = an
		dO = ao
		goto K
	}
	aq = d
	ar = am
	as = an
	at = ao
h:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	if aV == 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dQ
	if dQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	if aW == 0 {
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dR {
		goto r
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dS
	if dS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	if aX == 0 {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dT {
		goto s
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dU
	if dU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ga = m.Env.PyDict_SetItem(m, f, f8, f9)
	a = m.M
	if ga == 0 {
		goto av
	}
	i = 1295
	j = f
	k = g
	l = 0
	goto b
t:
	eL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[66])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if bN == 0 {
		goto aw
	}
	eN = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, a8, bM)
	a = m.M
	s = eN
ax:
	bO = 1288
	bP = 0
	if s != 0 {
		goto ay
	}
	by = bO
	bz = o
	bA = 0
	bB = bP
	goto l
am:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		goto az
	}
	K = 0
	X = 1296
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bJ == K {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if Y == 0 {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eF = m.G63
	bK = *(*int32)(unsafe.Add(a, uint32(eF)))
	if Y == bK {
		aZ = v
		U = u
		goto g
	}
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G35
	if Y == eH {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if Y == eJ {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eK = Fn4694(m, Y, bK)
	a = m.M
	if eK == 0 {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	aZ = v
	U = u
	goto g
al:
	ew = m.G5
	if l2 == ew {
		goto aA
	}
	bE = 1283
	if l2 == 0 {
		e = bE
		goto a
	}
	ex = m.G1
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.Env.PyErr_SetString(m, ez, ex+68460)
	a = m.M
	e = bE
	goto a
aA:
	bF = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[55])))
	a7 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[67])))
	eB = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eA, a7, eB)
	a = m.M
	if W == 0 {
		goto aB
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		o = W
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
	o = W
	goto t
aB:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto L
	}
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bH, eD)
	a = m.M
	if eE != 0 {
		goto aC
	}
	e = 1288
	goto a
L:
	bI = Fn4666(m, a7)
	a = m.M
	if bI != 0 {
		o = bI
		goto t
	}
	e = 1288
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL + 1
aD:
	dh = 1
	f = v
	g = u
	goto F
aw:
	eO = m.Env.PyObject_GetAttr(m, a8, bM)
	a = m.M
	s = eO
	goto ax
ay:
	eP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[68])))
	eQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bR == 0 {
		goto aE
	}
	eR = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, s, bQ)
	a = m.M
	L = eR
aF:
	if L == 0 {
		by = bO
		bz = o
		bA = s
		bB = bP
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eU = m.G32
	if eT == eU {
		goto aG
	}
	bY = b + 68
	Z = o
	N = 0
	bZ = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	b0 = 0
	O = Fn4655(m, Z, bY, bZ, b0)
	a = m.M
	if N == b0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto N
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if O != 0 {
		goto aI
	}
	e = 1288
	goto a
aE:
	eS = m.Env.PyObject_GetAttr(m, s, bQ)
	a = m.M
	L = eS
	goto aF
aG:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bU + 1
aJ:
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aK:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bY = b + 64
	Z = a9
	N = ba
	bZ = 2
	goto aH
aI:
	b7 = 0
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	b8 = m.Env.PySequence_Contains(m, O, eW)
	a = m.M
	if !(b7 <= b8) {
		aC = O
		aD = 1288
		aE = b7
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if b8 != 1 {
		goto R
	}
	cb = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[69])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[70])))
	if cc < 1 {
		goto S
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if eX != 20 {
		goto S
	}
	cd = m.G1
	ce = cc + -1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[70]))) = ce
	P = *(*int32)(unsafe.Add(a, uint32(cd+946148+ce<<2)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	et = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(P))) = et
	eY = m.Env.PyObject_Init(m, P, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	w = P
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bb
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ck {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ck + 1
aN:
	e0 = m.G2
	aa = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[72])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[75])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[76])))
	p = Fn4943(m, e1, e0+2566, e2, w, e3, e4, e5)
	a = m.M
	if p == 0 {
		ab = w
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+60)))
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(e7)
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	if e6 == bc {
		goto aO
	}
	Fn4676(m, p)
	a = m.M
	aC = p
	aD = 1289
	aE = bc
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cV
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto aP
	}
	e = 1294
	goto a
aQ:
	cT = 0
	cU = m.Env.PyList_New(m, cT)
	a = m.M
	if cU == cT {
		e = aL
		goto a
	}
	cV = cU
	goto U
aR:
	cB = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[55])))
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[77])))
	fm = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bg, fm)
	a = m.M
	if ad == 0 {
		goto aS
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		r = ad
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC + 1
	r = ad
V:
	bh = 0
	fq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = Fn4965(m, fq, bh, bh)
	a = m.M
	if ae != 0 {
		goto aT
	}
	aM = 0
	av = r
	aw = 1293
	ax = aM
	ay = aM
	az = bh
	aA = aM
	aB = aM
	goto p
aU:
	cx = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[55])))
	bf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[78])))
	fh = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bf, fh)
	a = m.M
	if ac == 0 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		bx = ac
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy + 1
	bx = ac
	goto n
R:
	aL = 1293
	fe = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ff = m.Env.PyObject_Size(m, fe)
	a = m.M
	switch ff + 1 {
	case 0:
		e = aL
		goto a
	default:
		goto aQ
	case 2:
		goto aR
	}
aO:
	bd = 0
	e8 = m.G5
	e9 = Fn4679(m, p, e8, b+64, bd)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(bd)
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q != 0 {
		goto aW
	}
	aC = p
	aD = 1289
	aE = bd
	goto e
v:
	aK = 1289
	cn = m.G1
	Fn4659(m, cn+35736, aK, cn+1823)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		e = aK
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		e = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = aK
	goto a
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cf = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cf != 0 {
		w = cf
		goto aL
	}
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		ab = cg
		goto v
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	ab = ci
	goto v
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	fa = m.G26
	if q == fa {
		goto X
	}
	fb = m.G14
	if q == fb {
		goto X
	}
	fc = m.G5
	if q != fc {
		goto aX
	}
X:
	fd = m.G26
	cu = base.B2i32(q == fd)
aY:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if cu == 0 {
		goto aU
	}
	goto R
aX:
	cs = 0
	ct = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cs <= ct {
		cu = ct
		goto aY
	}
	be = 0
	x = be
	y = 1289
	z = q
	A = be
	B = cs
	C = be
	goto d
aV:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto Z
	}
	fi = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cz, fj)
	a = m.M
	if fk != 0 {
		goto aZ
	}
	e = 1291
	goto a
Z:
	cA = Fn4666(m, bf)
	a = m.M
	if cA != 0 {
		bx = cA
		goto n
	}
	e = 1291
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aS:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto a0
	}
	fn = m.G20
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cD, fo)
	a = m.M
	if fp == 0 {
		e = aL
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cE = Fn4666(m, bg)
	a = m.M
	if cE == 0 {
		e = aL
		goto a
	}
	r = cE
	goto V
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fs = m.G32
	if fr == fs {
		goto a1
	}
	af = r
	Q = 0
	cJ = b + 68
	cK = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	cL = 0
	cM = Fn4655(m, af, cJ, cK, cL)
	a = m.M
	if Q == cL {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	if cM != 0 {
		cV = cM
		goto U
	}
	e = 1293
	goto a
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cF + 1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cG + 1
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	af = bi
	Q = bj
	cJ = b + 64
	cK = 2
	goto a2
aP:
	cW = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[55])))
	bk = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[79])))
	fu = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bk, fu)
	a = m.M
	if ah == 0 {
		goto a5
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		t = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX + 1
	t = ah
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fz = m.G32
	if fy == fz {
		goto a6
	}
	c4 = b + 68
	ai = t
	R = 0
	c5 = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	fA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fB
	c6 = 0
	n = Fn4655(m, ai, c4, c5, c6)
	a = m.M
	if R == c6 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto x
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if n == 0 {
		goto o
	}
	fC = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[80])))
	if bn != fD {
		goto a8
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if db <= 1073741823 {
		goto a9
	}
	aO = n
y:
	dh = 0
	f = ag
	g = aO
	goto F
a5:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ba
	}
	fv = m.G20
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cY, fw)
	a = m.M
	if fx == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cZ = Fn4666(m, bk)
	a = m.M
	if cZ == 0 {
		goto o
	}
	t = cZ
	goto ad
a6:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c0 + 1
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c1 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c1 + 1
bc:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	c4 = b + 64
	ai = bl
	R = bm
	c5 = 3
	goto a7
ag:
	if 1073741823 < bo {
		aO = aN
		goto y
	}
	dg = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		aO = aN
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aO = aN
	goto y
a8:
	dd = *(*int32)(unsafe.Add(a, uint32(bn)+40))
	if dd == 0 {
		goto bd
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if de != 0 {
		goto be
	}
bd:
	fE = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	fF = m.G1
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, fF+28917, b+48)
	a = m.M
	aC = n
	aD = 1296
	aE = ag
	goto e
a9:
	dc = db + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	aN = n
	bo = dc
	goto ag
be:
	df = m.T0[de].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if df == 0 {
		aC = n
		aD = 1296
		aE = ag
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = df
	bo = fJ
	goto ag
z:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	gb = Fn4931(m)
	a = m.M
	if gb != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	gc = m.G1
	gd = m.G34
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+55889, b+32)
	a = m.M
bf:
	au = 0
	dX = 1296
	if E == au {
		x = au
		y = dX
		z = f
		A = g
		B = au
		C = aY
		goto d
	}
	av = E
	aw = dX
	ax = f
	ay = g
	az = au
	aA = aY
	aB = au
	goto p
bg:
	d = fK
	bp = 1
	goto G
K:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aq = bu
	ar = dM
	as = dN
	at = dO
	goto h
bh:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto ai
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	if dI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f3)+112))
	E = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E != 0 {
		goto bi
	}
	dJ = 0
	bv = f2 + 29060
	bw = dJ
	aY = dJ
	goto z
aj:
	aF = d
	aG = 1296
	aH = f
	aI = g
	goto m
as:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto bh
	}
	goto aj
I:
	*(*int32)(unsafe.Add(a, uint32(bt))) = dD + 1
	am = dC
	an = dE
	ao = bt
	goto J
bj:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dz {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dz + 1
bk:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dA + 1
bl:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741824 <= dB {
		am = aS
		an = aT
		ao = bs
		goto J
	}
	dC = aS
	dD = dB
	dE = aT
	bt = bs
	goto I
H:
	if al < 4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fV = m.G1
	fW = m.G34
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, fV+106887, b)
	a = m.M
	goto aj
ar:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw == 3 {
		goto bj
	}
	al = dw
	goto H
bn:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if du == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if ak == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fP = m.G63
	dv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if ak == dv {
		aZ = f
		U = g
		goto g
	}
	fQ = m.G15
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.G35
	if ak == fR {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if ak == fT {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fU = Fn4694(m, ak, dv)
	a = m.M
	if fU == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	aZ = f
	U = g
	goto g
aq:
	D = 0
	S = 1296
	aj = Fn5038(m, g)
	a = m.M
	if aj == D {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	di = Fn4994(m, l0, aj, b+76)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dj {
		goto ak
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dk
	if dk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	if di == 1 {
		goto bo
	}
	if di != 0 {
		goto bn
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bg
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bC = b
	goto B
bm:
	if al < 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	dx = m.G1
	if al == 1 {
		goto bq
	}
	dy = 29060
br:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx + dy
	fZ = m.G34
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, dx+55889, b+16)
	a = m.M
bp:
	aF = d
	aG = 1296
	aH = f
	aI = g
	goto m
bq:
	dy = 107423
	goto br
bi:
	f4 = m.G1
	T = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if T == 0 {
		bv = f4 + 107423
		bw = 1
		aY = 0
		goto z
	}
	f5 = m.G1
	ap = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ap == 0 {
		bv = f5 + 29060
		bw = 2
		aY = T
		goto z
	}
	f6 = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	f7 = Fn4934(m, f6, 3)
	a = m.M
	if !(0 <= f7) {
		av = E
		aw = 1296
		ax = f
		ay = g
		az = h
		aA = T
		aB = ap
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		aq = d
		ar = E
		as = T
		at = ap
		goto h
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dL
	if dL != 0 {
		aq = h
		ar = E
		as = T
		at = ap
		goto h
	}
	bu = h
	dM = E
	dN = T
	dO = ap
	goto K
av:
	d = aq
	bp = 0
	goto G
ap:
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		x = aB
		y = aw
		z = ax
		A = ay
		B = az
		C = aA
		goto d
	}
	d8 = av
	d9 = aw
	ea = ax
	eb = ay
	ec = az
	ed = aB
	ee = aA
	goto D
}
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, ci, b, cj, c, v, w, ay, ck, cl, cm, x, az, cn, y, aA int32
	var co, cp, aB, cq, cr, cs, ct, z, aC, cu, A, aD, cv, B, aE, cw int32
	var C, aF, cx, D, aG, cy, E, aH, cz, F, aI, cA, cB, aJ, cC, cD int32
	var cE, cF, aK, cG, cH, cI, cJ, aL, cK, cL, cM, cN, aM, cO, cP, cQ int32
	var cR, aN, cS, cT, cU, cV, aO, cW, cX, cY, cZ, aP, c0, c1, c2, c3 int32
	var aQ, c4, c5, c6, G, aR, c7, H, aS, c8, I, aT, c9, J, aU, da int32
	var K, aV, db, L, aW, dc, N, aX, dd, O, aY, de, P, aZ, df, Q int32
	var a0, dg, R, a1, dh, di, a2, dj, dk, dl, S, a3, dm, dn, a4, do int32
	var dp, a5, o, a6, T, a7, U, a8, V, a9, W, dq, X, ba, dr, ds int32
	var bb, dt, du, dv, dw, Y, bc, dx, Z, bd, dy, aa, be, dz, ab, bf int32
	var dA, ac, bg, dB, ad, bh, dC, ae, bi, dD, dE, bj, dF, dG, dH, dI int32
	var bk, dJ, dK, dL, dM, bl, dN, dO, dP, dQ, bm, dR, dS, dT, dU, bn int32
	var dV, dW, dX, dY, bo, dZ, d0, d1, d2, bp, d3, d4, d5, d6, bq, d7 int32
	var d8, d9, af, br, ea, ag, bs, eb, ah, bt, ec, ai, bu, ed, aj, bv int32
	var ee, ak, bw, ef, al, bx, eg, am, by, eh, an, bz, ei, ao, bA, ej int32
	var ap, bB, ek, el, bC, em, en, eo, aq, bD, ep, eq, bE, er, es, bF int32
	var p, bG, i, et, bH, bI, eu, ev, ew, ar, q, bJ, bK, bL, bM, j int32
	var as, bN, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, at, e4, k, bO, bP, e5, e6, e7, bQ, e, e8, bR, e9 int32
	var bS, fa, fb, g, r, bT, fc, fd, l, n, bU, bV, au, av, bW, bX int32
	var f, d, s, t, fe, h, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, aw, u, ce, cf, cg, ch int32
	_ = ew
	ax = 0
	ci = m.G0
	b = ci - 320
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(132))
	cj = m.G1
	base.MemoryCopy(m, b+176, cj+797104, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 4455
	et = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	if -1 < l2 {
		goto u
	}
	bH = i + 8377
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if -1 < l2 {
		goto w
	}
	bI = i + 29060
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, i+106803, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bL = ar + 4
	if bL != 132 {
		ar = bL
		goto y
	}
	bM = m.G1
	Fn5882(m, bM+4431, 1386, bM+1538)
	a = m.M
	ch = 0
z:
	m.G0 = b + 320
	return ch
d:
	bN = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[82])))
	at = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[83])))
	e4 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, e3, at, e4)
	a = m.M
	if k == 0 {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
	e = k
m:
	e8 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[84])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if bS == 0 {
		goto B
	}
	fa = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, e, bR)
	a = m.M
	g = fa
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bT = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fd = m.G32
	if fc == fd {
		goto E
	}
	f = g
	d = 0
	s = b + 176 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	fe = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[85])))
	if h == 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bY + 1
G:
	bZ = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bZ == 0 {
		goto a
	}
	cd = bZ
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	cg = aw + 4
	if cg != 132 {
		aw = cg
		goto I
	}
	ch = cd
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ck = m.G1
	cl = Fn5937(m, l3, l1+l2<<2, b+176, b+32, l2, v, ck+4455)
	a = m.M
	if cl < 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cm != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cn != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if co != 0 {
		goto P
	}
	cp = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aB {
		goto Q
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aB + 1
Q:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
P:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cs != 0 {
		goto R
	}
	ct = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[81])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
R:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cu != 0 {
		goto T
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
T:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv != 0 {
		goto V
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
V:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cw != 0 {
		goto X
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
X:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cx != 0 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
Z:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cy != 0 {
		goto ab
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cz != 0 {
		goto ad
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cA != 0 {
		goto af
	}
	cB = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aJ {
		goto ag
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aJ + 1
ag:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
af:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cE != 0 {
		goto ah
	}
	cF = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aK {
		goto ai
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aK + 1
ai:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cH
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cI != 0 {
		goto aj
	}
	cJ = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aL {
		goto ak
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aL + 1
ak:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cM != 0 {
		goto al
	}
	cN = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aM {
		goto am
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aM + 1
am:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cQ != 0 {
		goto an
	}
	cR = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aN {
		goto ao
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aN + 1
ao:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
an:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cU != 0 {
		goto ap
	}
	cV = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aO {
		goto aq
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = aO + 1
aq:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
ap:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cY != 0 {
		goto ar
	}
	cZ = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aP {
		goto as
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aP + 1
as:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c1
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c2 != 0 {
		goto at
	}
	c3 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aQ {
		goto au
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aQ + 1
au:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c6 != 0 {
		goto av
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c7 != 0 {
		goto ax
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
ax:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c8 != 0 {
		goto az
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c9 != 0 {
		goto aB
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
aB:
	da = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if da != 0 {
		goto aD
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
aD:
	db = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if db != 0 {
		goto aF
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dc != 0 {
		goto aH
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dd != 0 {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
aJ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if de != 0 {
		goto aL
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
aL:
	df = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if df != 0 {
		goto aN
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
aN:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dg != 0 {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a1 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dh != 0 {
		goto aR
	}
	di = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < a2 {
		goto aS
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = a2 + 1
aS:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
aR:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dl != 0 {
		goto aT
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a3 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
aT:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dm != 0 {
		goto aV
	}
	dn = m.G26
	a4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < a4 {
		goto aW
	}
	do = m.G26
	*(*int32)(unsafe.Add(a, uint32(do))) = a4 + 1
aW:
	dp = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dp
aV:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a5 != 0 {
		as = a5
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dq != 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dr != 0 {
		goto a0
	}
	ds = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bb {
		goto a1
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = bb + 1
a1:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
a0:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dv != 0 {
		goto a2
	}
	dw = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[81])))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
a2:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dx != 0 {
		goto a4
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a4:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dy != 0 {
		goto a6
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a6:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dz != 0 {
		goto a8
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
a8:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dA != 0 {
		goto ba
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
ba:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dB != 0 {
		goto bc
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bh {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bh + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
bc:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dC != 0 {
		goto be
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
be:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dD != 0 {
		goto bg
	}
	dE = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bj {
		goto bh
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = bj + 1
bh:
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
bg:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dH != 0 {
		goto bi
	}
	dI = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < bk {
		goto bj
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bk + 1
bj:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dK
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dL != 0 {
		goto bk
	}
	dM = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bl {
		goto bl
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bl + 1
bl:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
bk:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dP != 0 {
		goto bm
	}
	dQ = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bm {
		goto bn
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bm + 1
bn:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS
bm:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dT != 0 {
		goto bo
	}
	dU = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bn {
		goto bp
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = bn + 1
bp:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
bo:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dX != 0 {
		goto bq
	}
	dY = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bo {
		goto br
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo + 1
br:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d0
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d1 != 0 {
		goto bs
	}
	d2 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bp {
		goto bt
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bp + 1
bt:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
bs:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d5 != 0 {
		goto bu
	}
	d6 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bq {
		goto bv
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bq + 1
bv:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d8
bu:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d9 != 0 {
		goto bw
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ea != 0 {
		goto by
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
by:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eb != 0 {
		goto bA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
bA:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ec != 0 {
		goto bC
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
bC:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ed != 0 {
		goto bE
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
bE:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ee != 0 {
		goto bG
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
bG:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ef != 0 {
		goto bI
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
bI:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eg != 0 {
		goto bK
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
bK:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eh != 0 {
		goto bM
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
bM:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ei != 0 {
		goto bO
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bA {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
bO:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		goto bQ
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
bQ:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ek != 0 {
		goto bS
	}
	el = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bC {
		goto bT
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bC + 1
bT:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = en
bS:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eo != 0 {
		goto bU
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bD + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
bU:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ep != 0 {
		goto bW
	}
	eq = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto bX
	}
	er = m.G26
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
bX:
	es = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
bW:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bF != 0 {
		as = bF
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bG + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a9 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		W = U
		goto h
	}
	V = U
	a9 = a8
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a7 < 1073741824 {
		V = T
		a9 = a7
		goto q
	}
	W = T
	goto h
u:
	bH = i + 7696
	goto v
w:
	bI = i + 107423
	goto x
a:
	cc = m.G1
	Fn5882(m, cc+4431, 1694, cc+1538)
	a = m.M
	cd = 0
	goto H
A:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto bY
	}
	e5 = m.G20
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, bP, e6)
	a = m.M
	if e7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	bQ = Fn5889(m, at)
	a = m.M
	if bQ == 0 {
		goto a
	}
	e = bQ
	goto m
B:
	fb = m.Env.PyObject_GetAttr(m, e, bR)
	a = m.M
	g = fb
	goto C
r:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	ca = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto a
	}
	cb = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bU + 1
bZ:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
b0:
	au = 1
	av = b + 176
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 == 0 {
		cb = f
		goto r
	}
	goto a
	goto a
}
func Fn6769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var eC, b, bn, eD, eE, aK, eF, Q, bo, bp, eG, eH, eI, bq, q, br int32
	var bs, bt, eJ, bu, eK, bv, eL, eM, B, bw, bx, eN, eO, ay, eP, by int32
	var eQ, eR, aL, eS, bz, eT, eU, C, bA, bB, eV, eW, bC, eX, bD, eY int32
	var eZ, r, e0, e1, bE, bF, bG, e2, bH, e3, bI, e4, e5, g, bJ, bK int32
	var bL, e6, e7, bM, bN, aM, bO, bP, bQ, bR, e8, aN, e9, R, bS, bT int32
	var fa, fb, fc, bU, bV, bW, bX, bY, fd, aO, fe, S, bZ, b0, ff, fg int32
	var fh, b1, e, b2, b3, fi, fj, fk, b4, h, b5, b6, fl, fm, b7, D int32
	var b8, aP, b9, ca, cb, fn, fo, aQ, aR, cc, cd, ce, cf, s, cg, ch int32
	var E, fp, t, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aS, cs, ct int32
	var cu, T, n, fq, cv, fr, cw, fs, ft, i, aT, cx, cy, cz, fu, aU int32
	var fv, U, cA, cB, fw, fx, fy, cC, j, cD, fz, aV, fA, V, cE, cF int32
	var fB, fC, fD, cG, k, fE, cH, fF, cI, fG, fH, F, cJ, fI, fJ, aW int32
	var aX, cK, cL, cM, cN, G, W, cO, cP, cQ, X, cR, cS, cT, cU, cV int32
	var cW, fK, fL, aY, aZ, cX, cY, cZ, c0, H, c1, Y, c2, c3, Z, c4 int32
	var c5, c6, c7, c8, c9, fM, fN, a0, a1, da, db, dc, dd, I, de, df int32
	var aa, dg, dh, di, dj, dk, dl, dm, dn, f, do, fO, a2, fP, ab, dp int32
	var dq, fQ, fR, fS, dr, d, fT, ds, fU, dt, fV, fW, l, az, fX, du int32
	var fY, dv, fZ, f0, o, a3, a4, a5, a6, a7, dw, f1, dx, f2, dy, f3 int32
	var f4, p, f5, dz, f6, dA, f7, f8, u, dB, f9, ga, a8, a9, dC, dD int32
	var dE, dF, J, v, dG, dH, gb, w, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, K, dY, dZ, d0, d1, d2, d3, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ac, ad, ae, af, ag, ah, ai, aj, ak, ed, ee, al, am, an, ao int32
	var ap, aq, ar, x, ef, eg, bj, bk, bl, eh, ei, ej, ek, el, aA, aB int32
	var aC, aD, aE, aF, aG, em, en, y, as, z, at, au, A, eo, ep, eq int32
	var er, es, et, L, N, O, eu, ev, av, aH, ew, bm, aw, ax, ex, ey int32
	var aI, aJ, ez, eA, c, eB, P int32
	_ = fk
	eC = m.G0
	b = eC - 48
	m.G0 = b
	bn = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eE = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[86])))
	aK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[87])))
	eF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aK, eF)
	a = m.M
	if Q == 0 {
		goto al
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		q = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
	q = Q
y:
	br = m.Env.PyObject_IsInstance(m, l1, q)
	a = m.M
	if br != -1 {
		goto am
	}
	aI = q
	aJ = 606
an:
	ez = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ez {
		c = aJ
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eA
	if eA != 0 {
		c = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	c = aJ
a:
	eB = m.G1
	Fn6255(m, eB+51835, c, eB+2714)
	a = m.M
	P = 0
b:
	m.G0 = b + 48
	return P
al:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto z
	}
	eG = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, bp, eH)
	a = m.M
	if eI != 0 {
		goto ao
	}
	c = 606
	goto a
z:
	bq = Fn6258(m, aK)
	a = m.M
	if bq != 0 {
		q = bq
		goto y
	}
	c = 606
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
am:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if br == 0 {
		goto ap
	}
	eJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[91])))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if bv == 0 {
		goto aq
	}
	eL = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l1, bu)
	a = m.M
	B = eL
ar:
	if B != 0 {
		goto as
	}
	c = 611
	goto a
h:
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ex {
		P = ax
		goto b
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ey
	if ey != 0 {
		P = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	P = ax
	goto b
d:
	ew = m.G1
	Fn6255(m, ew+51835, aH, ew+2714)
	a = m.M
	bm = 0
	if av == bm {
		P = bm
		goto b
	}
	aw = av
	ax = bm
	goto h
e:
	eu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eu {
		av = L
		aH = O
		goto d
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ev
	if ev != 0 {
		av = L
		aH = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	av = L
	aH = O
	goto d
f:
	if y == 0 {
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto i
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eq {
		goto j
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = er
	if er != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto k
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if at == 0 {
		av = as
		aH = au
		goto d
	}
	L = as
	N = at
	O = au
	goto e
B:
	em = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < em {
		y = aA
		as = aB
		z = aC
		at = aE
		au = aF
		A = aG
		goto f
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = en
	if en != 0 {
		y = aA
		as = aB
		z = aC
		at = aE
		au = aF
		A = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	y = aA
	as = aB
	z = aC
	at = aE
	au = aF
	A = aG
	goto f
C:
	el = 0
	aA = el
	aB = el
	aC = eh
	aD = i
	aE = ei
	aF = ej
	aG = ek
	goto B
l:
	bl = 0
	eh = bl
	ei = bl
	ej = 618
	ek = bl
	goto C
m:
	eh = j
	ei = bj
	ej = bk
	ek = 0
	goto C
D:
	bj = 0
	bk = 619
	goto m
g:
	if x == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if ao == 0 {
		y = al
		as = am
		z = an
		at = ap
		au = aq
		A = ar
		goto f
	}
	aA = al
	aB = am
	aC = an
	aD = ao
	aE = ap
	aF = aq
	aG = ar
	goto B
o:
	ed = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ed {
		al = ad
		am = ae
		an = af
		ao = ag
		ap = ah
		aq = ai
		ar = aj
		x = ak
		goto g
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ee
	if ee != 0 {
		al = ad
		am = ae
		an = af
		ao = ag
		ap = ah
		aq = ai
		ar = aj
		x = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	al = ad
	am = ae
	an = af
	ao = ag
	ap = ah
	aq = ai
	ar = aj
	x = ak
	goto g
E:
	ec = 0
	ac = d5
	ad = d6
	ae = d7
	af = d8
	ag = d9
	ah = ec
	ai = ea
	aj = ec
	ak = eb
	goto o
F:
	d4 = m.G1
	Fn6255(m, d4+51835, 624, d4+2714)
	a = m.M
	aw = f
	ax = 0
	goto h
G:
	if ba == 0 {
		al = bb
		am = bc
		an = bd
		ao = be
		ap = bf
		aq = bg
		ar = bh
		x = bi
		goto g
	}
	ac = ba
	ad = bb
	ae = bc
	af = bd
	ag = be
	ah = bf
	ai = bg
	aj = bh
	ak = bi
	goto o
at:
	f1 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[92])))
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dy == 0 {
		goto au
	}
	f3 = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, l1, dx)
	a = m.M
	p = f3
av:
	if p != 0 {
		goto aw
	}
	d5 = d
	d6 = 0
	d7 = f
	d8 = o
	d9 = az
	ea = 628
	eb = l
	goto E
p:
	dw = 0
	d5 = a3
	d6 = dw
	d7 = a4
	d8 = dw
	d9 = a5
	ea = a6
	eb = a7
	goto E
c:
	do = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[86])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[88])))
	fP = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fO, a2, fP)
	a = m.M
	if ab == 0 {
		goto ax
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		d = ab
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp + 1
	d = ab
H:
	fT = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[93])))
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if dt == 0 {
		goto ay
	}
	fV = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, l1, ds)
	a = m.M
	l = fV
az:
	az = 0
	if l != 0 {
		goto aA
	}
	a3 = d
	a4 = f
	a5 = az
	a6 = 626
	a7 = 0
	goto p
q:
	fq = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[94])))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cw == 0 {
		goto aB
	}
	fs = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, n, cv)
	a = m.M
	i = fs
aC:
	if i != 0 {
		goto aD
	}
	aT = 0
	a3 = n
	a4 = aT
	a5 = aT
	a6 = 617
	a7 = aT
	goto p
ap:
	bY = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[86])))
	aO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[88])))
	fe = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aO, fe)
	a = m.M
	if S == 0 {
		goto aE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		e = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ + 1
	e = S
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(eD)+20))
	if b2 != 0 {
		goto aF
	}
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b3 + 81080
	fi = m.G17
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, b3+67870, b)
	a = m.M
	L = 0
	N = e
	O = 635
	goto e
aq:
	eM = m.Env.PyObject_GetAttr(m, l1, bu)
	a = m.M
	B = eM
	goto ar
as:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	eN = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if B == eN {
		goto aG
	}
	eP = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[91])))
	if ay == 0 {
		goto aH
	}
	eQ = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l1, by)
	a = m.M
	aL = eQ
aI:
	if aL != 0 {
		f = aL
		goto c
	}
	c = 612
	goto a
aG:
	eS = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[95])))
	if ay == 0 {
		goto aJ
	}
	eT = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l1, bz)
	a = m.M
	C = eT
aK:
	if C != 0 {
		goto aL
	}
	c = 613
	goto a
aH:
	eR = m.Env.PyObject_GetAttr(m, l1, by)
	a = m.M
	aL = eR
	goto aI
aJ:
	eU = m.Env.PyObject_GetAttr(m, l1, bz)
	a = m.M
	C = eU
	goto aK
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	eV = m.G5
	if C == eV {
		goto aM
	}
	eW = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[95])))
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bD == 0 {
		goto aN
	}
	eY = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, l1, bC)
	a = m.M
	r = eY
aO:
	if r != 0 {
		goto aP
	}
	c = 614
	goto a
aM:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		f = bV
		goto c
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	f = bX
	goto c
aN:
	eZ = m.Env.PyObject_GetAttr(m, l1, bC)
	a = m.M
	r = eZ
	goto aO
aP:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[96])))
	bE = m.Env.PyObject_HasAttrWithError(m, r, e1)
	a = m.M
	if bE == -1 {
		aI = r
		aJ = 614
		goto an
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if bE == 0 {
		goto aQ
	}
	e2 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[95])))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bI == 0 {
		goto aR
	}
	e4 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l1, bH)
	a = m.M
	g = e4
aS:
	bJ = 615
	if g == 0 {
		c = bJ
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aT:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bM = m.Env.PyObject_VectorcallMethod(m, e7, b+16, int32(-2147483647), bL)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto r
	}
	aM = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		bP = aM
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO
aU:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if bM != 0 {
		f = bM
		goto c
	}
	c = bJ
	goto a
aQ:
	bR = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[86])))
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[97])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aN, e9)
	a = m.M
	if R == 0 {
		goto aV
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		n = R
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bS + 1
	n = R
	goto q
aR:
	e5 = m.Env.PyObject_GetAttr(m, l1, bH)
	a = m.M
	g = e5
	goto aS
aV:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto M
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, bT, fb)
	a = m.M
	if fc != 0 {
		goto aW
	}
	c = 617
	goto a
M:
	bU = Fn6258(m, aN)
	a = m.M
	if bU != 0 {
		n = bU
		goto q
	}
	c = 617
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aE:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto N
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, b0, fg)
	a = m.M
	if fh != 0 {
		goto aX
	}
	c = 634
	goto a
N:
	b1 = Fn6258(m, aO)
	a = m.M
	if b1 != 0 {
		e = b1
		goto I
	}
	c = 634
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aF:
	b4 = 635
	h = Fn6767(m, b2, l1)
	a = m.M
	if h == 0 {
		L = 0
		N = e
		O = b4
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b5 + 1
aY:
	b6 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	b7 = 0
	D = m.Env.PyObject_VectorcallMethod(m, fm, b+16, int32(-2147483646), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto s
	}
	aP = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		ca = aP
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9
aZ:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if D == 0 {
		L = b7
		N = e
		O = b4
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = m.G32
	if fn == fo {
		goto a0
	}
	s = 0
	cg = -2147483648
	ch = b + 20
	E = e
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	fp = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[98])))
	if t == 0 {
		cs = s
		ct = D
		cu = E
		goto a2
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ci + 1
a3:
	cj = m.Env.PyObject_Vectorcall(m, E, ch, cg, t)
	a = m.M
	if s == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto Q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if cj != 0 {
		P = cj
		goto b
	}
	aS = 0
	cs = aS
	ct = aS
	cu = aS
a2:
	T = 0
	ba = cs
	bb = ct
	bc = T
	bd = T
	be = T
	bf = cu
	bg = 634
	bh = T
	bi = T
	goto G
a0:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cc {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cc + 1
a4:
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cd + 1
a5:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	s = aR
	cg = 1
	ch = b + 16
	E = aQ
	goto a1
aB:
	ft = m.Env.PyObject_GetAttr(m, n, cv)
	a = m.M
	i = ft
	goto aC
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	cz = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[86])))
	aU = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[99])))
	fv = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aU, fv)
	a = m.M
	if U == 0 {
		goto a6
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		j = U
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	j = U
T:
	cD = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[86])))
	aV = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[100])))
	fA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fz, aV, fA)
	a = m.M
	if V == 0 {
		goto a7
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		k = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cE + 1
	k = V
U:
	fE = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[95])))
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cI == 0 {
		goto a8
	}
	fG = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, l1, cH)
	a = m.M
	F = fG
a9:
	cJ = 619
	if F == 0 {
		bj = k
		bk = cJ
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fJ = m.G32
	if fI == fJ {
		goto ba
	}
	G = 0
	W = k
	cO = b + 20
	cP = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	cQ = 0
	X = Fn6235(m, W, cO, cP, cQ)
	a = m.M
	if G == cQ {
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto u
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cS
	if cS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto V
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	if X != 0 {
		goto bc
	}
	bj = 0
	bk = cJ
	goto m
a6:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bd
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cB, fx)
	a = m.M
	if fy == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cC = Fn6258(m, aU)
	a = m.M
	if cC == 0 {
		goto l
	}
	j = cC
	goto T
a7:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto be
	}
	fB = m.G20
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cF, fC)
	a = m.M
	if fD == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cG = Fn6258(m, aV)
	a = m.M
	if cG == 0 {
		goto D
	}
	k = cG
	goto U
a8:
	fH = m.Env.PyObject_GetAttr(m, l1, cH)
	a = m.M
	F = fH
	goto a9
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
bf:
	cL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cL + 1
bg:
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	G = aX
	W = aW
	cO = b + 16
	cP = 2
	goto bb
bc:
	fK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fL = m.G32
	if fK == fL {
		goto bh
	}
	H = 0
	c1 = b + 20
	Y = j
	c2 = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	c3 = 0
	Z = Fn6235(m, Y, c1, c2, c3)
	a = m.M
	if H == c3 {
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c4 {
		goto v
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c5
	if c5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c6 {
		goto Y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c7
	if c7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c8 {
		goto Z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c9
	if c9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	if Z == 0 {
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fN = m.G32
	if fM == fN {
		goto bj
	}
	I = 0
	de = b + 20
	df = -2147483647
	aa = i
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	dg = 0
	dh = Fn6235(m, aa, de, df, dg)
	a = m.M
	if I == dg {
		goto w
	}
	di = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dm {
		goto ab
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn
	if dn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	if dh != 0 {
		f = dh
		goto c
	}
	c = 617
	goto a
bh:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cX {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cX + 1
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cY {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cY + 1
bm:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	H = aZ
	c1 = b + 16
	Y = aY
	c2 = 2
	goto bi
bj:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = da + 1
bn:
	db = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < db {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = db + 1
bo:
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dc {
		goto ad
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	if dd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	I = a1
	de = b + 16
	df = 2
	aa = a0
	goto bk
ax:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bp
	}
	fQ = m.G20
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, dq, fR)
	a = m.M
	if fS == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	dr = Fn6258(m, a2)
	a = m.M
	if dr == 0 {
		goto F
	}
	d = dr
	goto H
ay:
	fW = m.Env.PyObject_GetAttr(m, l1, ds)
	a = m.M
	l = fW
	goto az
aA:
	fX = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[101])))
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dv == 0 {
		goto bq
	}
	fZ = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, l1, du)
	a = m.M
	o = fZ
br:
	if o != 0 {
		goto at
	}
	a3 = d
	a4 = f
	a5 = az
	a6 = 627
	a7 = l
	goto p
bq:
	f0 = m.Env.PyObject_GetAttr(m, l1, du)
	a = m.M
	o = f0
	goto br
au:
	f4 = m.Env.PyObject_GetAttr(m, l1, dx)
	a = m.M
	p = f4
	goto av
aw:
	f5 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[102])))
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dA == 0 {
		goto bs
	}
	f7 = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, l1, dz)
	a = m.M
	u = f7
bt:
	if u != 0 {
		goto bu
	}
	dB = 0
	ac = d
	ad = dB
	ae = f
	af = o
	ag = az
	ah = dB
	ai = 629
	aj = p
	ak = l
	goto o
bs:
	f8 = m.Env.PyObject_GetAttr(m, l1, dz)
	a = m.M
	u = f8
	goto bt
bu:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G32
	if f9 == ga {
		goto bv
	}
	J = d
	v = 0
	dG = b + 16 | 4
	dH = -2147483648
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	gb = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[103])))
	if w == 0 {
		dY = J
		dZ = u
		d0 = o
		d1 = v
		d2 = p
		d3 = l
		goto bx
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dI + 1
by:
	dJ = m.Env.PyObject_Vectorcall(m, J, dG, dH, w)
	a = m.M
	if v == 0 {
		goto x
	}
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto x
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		goto ae
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dN
	if dN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto ah
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	dU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dU {
		goto ai
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dV
	if dV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	if dJ != 0 {
		aw = f
		ax = dJ
		goto h
	}
	K = 0
	dY = K
	dZ = K
	d0 = K
	d1 = K
	d2 = K
	d3 = K
bx:
	ba = dY
	bb = dZ
	bc = f
	bd = d0
	be = d1
	bf = 0
	bg = 624
	bh = d2
	bi = d3
	goto G
bv:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dC + 1
bz:
	dD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dD + 1
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	J = a8
	v = a9
	dG = b + 16
	dH = 1
	goto bw
}
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dD, b, bd, dE, ag, be, aC, bf, aD, bg, aE, dF, dG, aF, bh, aG int32
	var bi, ah, dH, dI, dJ, aH, dK, dL, bj, aI, aJ, bk, dM, bl, bm, aK int32
	var z, A, dN, dO, dP, dQ, bn, dR, bo, t, c, dS, bp, dT, dU, p int32
	var bq, dV, aL, dW, K, br, bs, dX, dY, dZ, bt, u, bu, bv, bw, bx int32
	var by, d0, ai, d1, aj, d2, d3, e, bz, d4, bA, d5, bB, d6, d7, B int32
	var d8, d9, bC, bD, bE, bF, bG, bH, bI, ea, eb, q, bJ, ec, aM, ed int32
	var L, bK, bL, ee, ef, eg, bM, v, bN, bO, bP, bQ, bR, bS, eh, ei int32
	var ej, bT, ek, bU, el, em, C, bV, bW, bX, en, eo, ep, aN, eq, bY int32
	var er, bZ, es, et, h, b0, b1, eu, ev, b2, b3, aO, b4, b5, b6, b7 int32
	var ew, ex, b8, ey, ez, eA, f, eB, N, eC, eD, aP, eE, eF, eG, b9 int32
	var k, eH, eI, eJ, eK, eL, aQ, ca, cb, cc, eM, O, cd, ce, eN, cf int32
	var eO, aR, eP, P, cg, ch, eQ, eR, eS, ci, eT, aS, eU, Q, cj, ck int32
	var eV, eW, eX, cl, l, eY, eZ, aT, aU, cm, cn, co, cp, D, cq, R int32
	var cr, cs, r, ct, cu, cv, cw, e0, cx, e1, cy, e2, e3, i, cz, cA int32
	var e4, e5, cB, g, cC, aV, cD, cE, cF, e6, e7, e8, e9, cG, cH, fa int32
	var fb, s, fc, cI, fd, cJ, fe, ff, S, cK, cL, aW, ak, cM, fg, aX int32
	var fh, T, cN, cO, fi, fj, fk, cP, n, fl, fm, aY, aZ, cQ, cR, cS int32
	var cT, E, U, cU, cV, cW, cX, cY, cZ, c0, c1, a0, a1, a2, c2, o int32
	var fn, c3, fo, c4, fp, fq, V, c5, c6, a3, c7, al, c8, a4, a5, a6 int32
	var c9, d, da, a7, db, am, W, an, ao, dc, dd, X, w, Y, Z, aa int32
	var ab, de, df, a8, a9, ba, bb, dg, dh, di, dj, dk, ap, ac, aq, ar int32
	var as, dl, dm, at, au, av, aw, dn, do, F, ad, G, dp, bc, H, I int32
	var J, dq, dr, x, y, ds, dt, j, ax, du, dv, ay, dw, dx, ae, az int32
	var fr, fs, ft, aA, dy, dz, aB, dA, dB, dC, af int32
	var fu int64
	_, _ = dJ, ft
	dD = m.G0
	b = dD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bd = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dE
	fu = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fu
	if l3 == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto f
	}
	if ag == 0 {
		goto w
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto x
	case 2:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 29060
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ah+106803, b)
	a = m.M
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	dC = m.G1
	Fn6255(m, dC+26989, 1688, dC+2714)
	a = m.M
	af = 0
h:
	m.G0 = b + 80
	return af
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 29060
	fr = m.G16
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, az+106803, b+32)
	a = m.M
	goto f
an:
	ae = z + 2
	goto c
ao:
	ae = z + 3
	goto c
i:
	dR = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[106])))
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bp == 0 {
		goto ap
	}
	dT = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	p = dT
aq:
	if p != 0 {
		goto ar
	}
	d = 1689
a:
	da = m.G1
	Fn6255(m, da+26989, d, da+2714)
	a = m.M
	j = 0
b:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ax == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		af = j
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		af = j
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		af = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	af = j
	goto h
y:
	bj = (2 - l2) & 3
	if bj == 0 {
		aK = l2
		goto as
	}
	aI = l2
	aJ = b + 56 + l2<<2
	bk = bj
at:
	dM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dM == 0 {
		ae = aI
		goto c
	}
	bl = aI + 1
	bm = bk + -1
	if bm != 0 {
		aI = bl
		aJ = aJ + 4
		bk = bm
		goto at
	}
	aK = bl
as:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = aK
	A = b + 56 + aK<<2
au:
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if dN == 0 {
		ae = z
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dO != 0 {
		goto av
	}
	ae = z + 1
	goto c
ak:
	aH = 0
	dK = m.G1
	dL = Fn6687(m, l3, be, b+64, aH, b+56, l2, ag, dK+27298, aH)
	a = m.M
	if dL < aH {
		goto f
	}
	goto y
w:
	if l2 != 2 {
		goto am
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	goto i
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = 0
	dF = m.G1
	dG = Fn6687(m, l3, be, b+64, aE, b+56, l2, ag, dF+27298, aE)
	a = m.M
	if dG < aE {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto y
al:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	goto x
av:
	dP = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dP == 0 {
		goto an
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dQ == 0 {
		goto ao
	}
	bn = z + 4
	if bn != 2 {
		z = bn
		A = A + 16
		goto au
	}
	goto i
ap:
	dU = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	p = dU
	goto aq
j:
	if y == 0 {
		j = x
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		j = x
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		j = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	j = x
	goto b
k:
	dq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dq {
		x = H
		y = J
		goto j
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dr
	if dr != 0 {
		x = H
		y = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = H
	y = J
	goto j
d:
	dp = m.G1
	Fn6255(m, dp+26989, ad, dp+2714)
	a = m.M
	bc = 0
	if F == bc {
		x = bc
		y = G
		goto j
	}
	H = bc
	I = F
	J = G
	goto k
z:
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		F = au
		ad = av
		G = aw
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = do
	if do != 0 {
		F = au
		ad = av
		G = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	F = au
	ad = av
	G = aw
	goto d
p:
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	if ap == 0 {
		F = aq
		ad = ar
		G = as
		goto d
	}
	at = ap
	au = aq
	av = ar
	aw = as
	goto z
B:
	ap = dg
	ac = dh
	aq = di
	ar = dk
	as = dj
	goto p
C:
	if a8 != 0 {
		goto aA
	}
	F = a9
	ad = bb
	G = ba
	goto d
e:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < de {
		goto D
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = df
	if df != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	a8 = Y
	a9 = Z
	ba = aa
	bb = ab
	goto C
q:
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	X = 0
	if am == X {
		a8 = an
		a9 = X
		ba = X
		bb = ao
		goto C
	}
	w = am
	Y = an
	Z = X
	aa = X
	ab = ao
	goto e
F:
	db = 0
	am = db
	W = p
	an = db
	ao = 1689
	goto q
G:
	a7 = 0
	w = q
	Y = a7
	Z = a7
	aa = a7
	ab = 1691
	goto e
ar:
	bq = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[86])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[107])))
	dW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aL, dW)
	a = m.M
	if K == 0 {
		goto aB
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		u = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = br + 1
	u = K
H:
	bu = m.Env.PyObject_IsInstance(m, p, u)
	a = m.M
	if bu != -1 {
		goto aC
	}
	am = u
	W = p
	an = 0
	ao = 1689
	goto q
aB:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aD
	}
	dX = m.G20
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bs, dY)
	a = m.M
	if dZ == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bt = Fn6258(m, aL)
	a = m.M
	if bt == 0 {
		goto F
	}
	u = bt
	goto H
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	d0 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[106])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bu == 0 {
		goto aE
	}
	if aj == 0 {
		goto aF
	}
	d2 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	e = d2
aG:
	if e != 0 {
		goto aH
	}
	d = 1690
	goto a
aE:
	if aj == 0 {
		goto aI
	}
	ea = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	q = ea
aJ:
	if q != 0 {
		goto aK
	}
	d = 1691
	goto a
aF:
	d3 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	e = d3
	goto aG
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
aL:
	d4 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[108])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bB == 0 {
		goto aM
	}
	d6 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	B = d6
aN:
	if B != 0 {
		goto aO
	}
	am = 0
	W = e
	an = e
	ao = 1690
	goto q
aM:
	d7 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	B = d7
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bC = m.Env.PyObject_VectorcallMethod(m, d9, b+64, int32(-2147483645), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if bC != 0 {
		j = bC
		goto b
	}
	d = 1690
	goto a
aI:
	eb = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	q = eb
	goto aJ
aK:
	bJ = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[86])))
	aM = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[110])))
	ed = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aM, ed)
	a = m.M
	if L == 0 {
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		v = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bK + 1
	v = L
N:
	bN = m.Env.PyObject_IsInstance(m, q, v)
	a = m.M
	if bN != -1 {
		goto aQ
	}
	bO = 0
	w = q
	Y = v
	Z = bO
	aa = bO
	ab = 1691
	goto e
aP:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aR
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bL, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bM = Fn6258(m, aM)
	a = m.M
	if bM == 0 {
		goto G
	}
	v = bM
	goto N
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	if bN != 0 {
		goto aS
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[111])))
	if ei == 0 {
		goto Q
	}
	ej = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[112])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bU == 0 {
		goto aT
	}
	el = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	C = el
aU:
	bV = 1692
	if C == 0 {
		d = bV
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	en = m.G5
	if C != en {
		goto Q
	}
	eo = m.G12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aN = 0
	Fn6291(m, ep, aN, aN, aN)
	a = m.M
	d = bV
	goto a
aS:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ew = m.G9
	ex = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[113])))
	if b7 == ew {
		goto aV
	}
	ey = m.G10
	if b7 != ey {
		goto aW
	}
aV:
	ez = Fn6799(m, t, b8)
	a = m.M
	f = ez
aX:
	if f != 0 {
		goto aY
	}
	d = 1694
	goto a
Q:
	eq = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[112])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bZ == 0 {
		goto aZ
	}
	es = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	h = es
a0:
	b0 = 1693
	if h == 0 {
		d = b0
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	b2 = m.Env.PyObject_VectorcallMethod(m, ev, b+64, int32(-2147483646), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto r
	}
	aO = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		b5 = aO
		goto a2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4
a2:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if b2 == 0 {
		d = b0
		goto a
	}
	j = b2
	goto b
aT:
	em = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	C = em
	goto aU
aZ:
	et = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	h = et
	goto a0
aW:
	eA = m.Env.PyObject_GetItem(m, t, b8)
	a = m.M
	f = eA
	goto aX
aY:
	eB = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[115])))
	eC = m.G5
	if N != eC {
		goto a3
	}
	eD = m.G5
	if f != eD {
		goto l
	}
	O = 0
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	eN = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[86])))
	if O == 0 {
		goto a4
	}
	eO = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[116])))
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cf, aR, eP)
	a = m.M
	if P == 0 {
		goto a5
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		o = P
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cg + 1
	o = P
T:
	fn = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[117])))
	fo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if c4 == 0 {
		goto a6
	}
	fp = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, o, c3)
	a = m.M
	V = fp
a7:
	if V != 0 {
		goto a8
	}
	a4 = o
	a5 = 0
	a6 = 1695
U:
	c9 = 0
	ap = c9
	ac = a4
	aq = a5
	ar = a6
	as = c9
	goto p
a9:
	eM = m.Env.PyUnicode_Equal(m, f, N)
	a = m.M
	O = base.B2i32(eM == 0)
	goto m
l:
	b9 = 1694
	k = m.Env.PyObject_RichCompare(m, f, N, int32(3))
	a = m.M
	if k != 0 {
		goto ba
	}
	a4 = f
	a5 = 0
	a6 = b9
	goto U
a3:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G25
	if aP == eE {
		goto l
	}
	eF = m.G27
	if aP != eF {
		goto bb
	}
	if f != N {
		goto l
	}
	O = 0
	goto m
bb:
	eG = m.G33
	if aP != eG {
		goto l
	}
	if f != N {
		goto a9
	}
	O = 0
	goto m
ba:
	eH = m.G26
	if k == eH {
		goto V
	}
	eI = m.G14
	if k == eI {
		goto V
	}
	eJ = m.G5
	if k != eJ {
		goto bc
	}
V:
	eK = m.G26
	aQ = base.B2i32(k == eK)
bd:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	cc = 0
	if cc <= aQ {
		O = aQ
		goto m
	}
	a4 = f
	a5 = cc
	a6 = b9
	goto U
bc:
	eL = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aQ = eL
	goto bd
a4:
	eT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[118])))
	eU = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, cf, aS, eU)
	a = m.M
	if Q == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cj {
		l = Q
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj + 1
	l = Q
X:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eZ = m.G32
	if eY == eZ {
		goto bf
	}
	D = 0
	cq = b + 68
	R = l
	cr = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	cs = 0
	r = Fn6235(m, R, cq, cr, cs)
	a = m.M
	if D == cs {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto s
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	if r != 0 {
		goto bh
	}
	d = 1696
	goto a
a5:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto Z
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, ch, eR)
	a = m.M
	if eS != 0 {
		goto bi
	}
	d = 1695
	goto a
Z:
	ci = Fn6258(m, aR)
	a = m.M
	if ci != 0 {
		o = ci
		goto T
	}
	d = 1695
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
be:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto aa
	}
	eV = m.G20
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, ck, eW)
	a = m.M
	if eX != 0 {
		goto bj
	}
	d = 1696
	goto a
aa:
	cl = Fn6258(m, aS)
	a = m.M
	if cl != 0 {
		l = cl
		goto X
	}
	d = 1696
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bf:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cm + 1
bk:
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn + 1
bl:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	D = aU
	cq = b + 64
	R = aT
	cr = 2
	goto bg
bh:
	e0 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[119])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cy == 0 {
		goto bm
	}
	e2 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	i = e2
bn:
	cz = 1697
	if i != 0 {
		goto bo
	}
	a1 = cz
	a2 = 0
ac:
	c2 = m.G1
	Fn6255(m, c2+26989, a1, c2+2714)
	a = m.M
	H = 0
	I = r
	J = a2
	goto k
bm:
	e3 = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	i = e3
	goto bn
bo:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cB = 0
	g = m.Env.PyObject_VectorcallMethod(m, e5, b+64, int32(-2147483646), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto t
	}
	aV = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		cE = aV
		goto bq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD
bq:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if g == 0 {
		a1 = cz
		a2 = cB
		goto ac
	}
	e6 = m.G26
	if g == e6 {
		goto ad
	}
	e7 = m.G14
	if g == e7 {
		goto ad
	}
	e8 = m.G5
	if g != e8 {
		goto br
	}
ad:
	e9 = m.G26
	cH = base.B2i32(g == e9)
bs:
	if cH != 0 {
		goto bt
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[116])))
	s = Fn6228(m, fb)
	a = m.M
	if s != 0 {
		goto bu
	}
	a0 = 1699
ae:
	a1 = a0
	a2 = g
	goto ac
br:
	cG = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cG {
		cH = cG
		goto bs
	}
	a0 = 1698
	goto ae
bt:
	cM = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[86])))
	aX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[121])))
	fh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fg, aX, fh)
	a = m.M
	if T == 0 {
		goto bv
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		n = T
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cN + 1
	n = T
af:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fm = m.G32
	if fl == fm {
		goto bw
	}
	E = 0
	U = n
	cU = -2147483645
	cV = b + 64 | 4
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	cW = 0
	cX = Fn6235(m, U, cV, cU, cW)
	a = m.M
	if E == cW {
		goto u
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cY {
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ
	if cZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto ag
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	if cX == 0 {
		goto v
	}
	H = cX
	I = r
	J = g
	goto k
bu:
	fc = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[117])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cJ == 0 {
		goto by
	}
	fe = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, s, cI)
	a = m.M
	S = fe
bz:
	if S != 0 {
		goto bA
	}
	w = s
	Y = 0
	Z = r
	aa = g
	ab = 1699
	goto e
by:
	ff = m.Env.PyObject_GetAttr(m, s, cI)
	a = m.M
	S = ff
	goto bz
bA:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		goto ah
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		dg = 0
		dh = S
		di = r
		dj = g
		dk = 1699
		goto B
	}
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak == 0 {
		w = aW
		Y = S
		Z = r
		aa = g
		ab = 1699
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = S
	H = ak
	I = r
	J = g
	goto k
v:
	a0 = 1700
	goto ae
bv:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bB
	}
	fi = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cO, fj)
	a = m.M
	if fk == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	cP = Fn6258(m, aX)
	a = m.M
	if cP == 0 {
		goto v
	}
	n = cP
	goto af
bw:
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cQ + 1
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cR {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cR + 1
bD:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	E = aZ
	U = aY
	cU = 4
	cV = b + 64
	goto bx
a6:
	fq = m.Env.PyObject_GetAttr(m, o, c3)
	a = m.M
	V = fq
	goto a7
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto aj
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		c7 = 0
		at = V
		au = c7
		av = 1695
		aw = c7
		goto z
	}
	al = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if al == 0 {
		c8 = 0
		ap = V
		ac = a3
		aq = c8
		ar = 1695
		as = c8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = V
	j = al
	goto b
aA:
	dg = 0
	dh = a8
	di = a9
	dj = ba
	dk = bb
	goto B
}
func Fn7431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, dS, b, T, au, av, a2, aw, a3, ax, a4, ay, a5, az, a6, aA int32
	var a7, aB, a8, dT, dU, a9, dV, ba, dW, bb, U, bc, dX, bd, dY, be int32
	var V, bf, dZ, bg, d0, bh, W, bi, d1, bj, d2, bk, X, bl, d3, bm int32
	var d4, bn, Y, d5, aC, d6, aD, bo, aE, bp, aF, bq, aG, br, aH, bs int32
	var aI, bt, aJ, bu, bv, d7, bw, d8, bx, aK, by, d9, bz, ea, bA, aL int32
	var bB, eb, bC, ec, bD, aM, bE, ed, bF, ee, bG, aN, bH, ef, bI, eg int32
	var bJ, z, eh, bK, bL, ei, ej, ek, c, A, B, C, D, el, em, bM int32
	var en, eo, ep, eq, bN, bO, Z, bP, bQ, t, bR, er, aO, es, E, bS int32
	var bT, et, eu, ev, bU, d, bV, ew, aP, ex, F, bW, bX, ey, ez, eA int32
	var bY, e, bZ, eB, aQ, eC, G, b0, b1, eD, eE, eF, b2, h, aa, g int32
	var b3, eG, eH, eI, b4, eJ, eK, eL, b5, eM, eN, eO, eP, eQ, aR, aS int32
	var b6, b7, b8, b9, H, ca, u, cb, i, cc, cd, ce, cf, cg, ch, ci int32
	var cj, aT, eR, eS, I, o, ck, cl, cm, cn, eT, co, aU, eU, cp, cq int32
	var cr, cs, p, J, ct, cu, K, cv, v, cw, cx, cy, cz, cA, cB, cC int32
	var cD, q, eV, eW, eX, cE, cF, cG, ab, aV, eY, eZ, e0, cH, cI, e1 int32
	var e2, f, cJ, cK, cL, e3, r, cM, e4, e5, ac, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aW, cY, cZ, c0, c1, L, N, O, P, c2 int32
	var c3, c4, c5, c6, c7, j, k, s, l, n, w, Q, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, aX, x, y, dj, dk, ad, aY, aZ, dl int32
	var ae, R, dm, dn, af, do, dp, ag, dq, dr, ah, ds, dt, ai, du, dv int32
	var aj, dw, dx, ak, dy, dz, al, dA, dB, dC, am, e6, e7, e8, an, dD int32
	var dE, ao, dF, dG, ap, dH, dI, aq, dJ, dK, ar, dL, dM, as, dN, dO int32
	var at, dP, dQ, dR, S int32
	var a0, e9, fa, fb, fc int64
	_, _, _ = eh, ek, e8
	a1 = 0
	dS = m.G0
	b = dS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	T = m.G1
	e9 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	if l3 == a1 {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto f
	}
	if au == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29060
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto as
	}
	bK = z + 7696
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	if l2 < 2 {
		goto au
	}
	bL = 7
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	ei = m.G16
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, z+106803, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dH {
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dI
	if dI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dJ {
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dK
	if dK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		goto j
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM
	if dM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	dR = m.G1
	Fn7312(m, dR+84707, 442, dR+3488)
	a = m.M
	S = 0
d:
	m.G0 = b + 128
	return S
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 29060
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, am+106803, b+32)
	a = m.M
	goto f
a:
	el = *(*int32)(unsafe.Add(a, uint32(b)+100))
	em = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aw:
	en = m.G26
	if c == en {
		goto M
	}
	eo = m.G14
	if c == eo {
		goto M
	}
	ep = m.G5
	if c != ep {
		goto ax
	}
M:
	eq = m.G26
	bO = base.B2i32(c == eq)
ay:
	if bO == 0 {
		goto az
	}
	t = c
m:
	bR = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[126])))
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[127])))
	es = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, er, aO, es)
	a = m.M
	if E == 0 {
		goto aA
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		d = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bS + 1
	d = E
N:
	bV = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[126])))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[128])))
	ex = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aP, ex)
	a = m.M
	if F == 0 {
		goto aB
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		e = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
	e = F
O:
	bZ = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[126])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[129])))
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aQ, eC)
	a = m.M
	if G == 0 {
		goto aC
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b0 {
		h = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b0 + 1
	h = G
P:
	aa = 523
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto aD
	}
	c2 = h
	c3 = d
	c4 = e
	c5 = 0
	c6 = aa
aE:
	c7 = 0
	j = c7
	k = c2
	s = c3
	l = c4
	n = c5
	w = c7
	Q = c6
e:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto Q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if n == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dc {
		goto o
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dd
	if dd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto p
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	di = m.G1
	Fn7312(m, di+84707, Q, di+3488)
	a = m.M
	aX = 0
	if w == aX {
		ad = aX
		goto r
	}
	x = aX
	y = w
s:
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		ad = x
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		ad = x
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ad = x
r:
	ae = t
	R = ad
aF:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af == 0 {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		goto t
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dp
	if dp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto v
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto w
	}
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto w
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto x
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dw {
		goto x
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	if dx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == 0 {
		S = R
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dA {
		S = R
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dB
	if dB != 0 {
		S = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	S = R
	goto d
D:
	switch l2 + -2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto aG
	default:
		goto ar
	}
E:
	dT = m.G1
	dU = Fn7418(m, l3, l1+l2<<2, b+64, b+96, l2, au, dT+87280)
	a = m.M
	if dU < 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 != 0 {
		U = a9
		goto aH
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aI
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aI:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	U = bb
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		V = bc
		goto aJ
	}
	dX = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bd {
		goto aK
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bd + 1
aK:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	V = be
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf != 0 {
		W = bf
		goto aL
	}
	dZ = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bg {
		goto aM
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bg + 1
aM:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	W = bh
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		X = bi
		goto aN
	}
	d1 = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bj {
		goto aO
	}
	d2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d2))) = bj + 1
aO:
	bk = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	X = bk
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl != 0 {
		Y = bl
		goto aP
	}
	d3 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bm {
		goto aQ
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bm + 1
aQ:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	Y = bn
aP:
	if 1 < uint32(l2) {
		c = V
		A = Y
		B = U
		C = W
		D = X
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if d5 == 0 {
		dC = l2
		goto L
	}
	aC = l2 + 1
	if aC == 2 {
		c = V
		A = Y
		B = U
		C = W
		D = X
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if d6 == 0 {
		dC = aC
		goto L
	}
	c = V
	A = Y
	B = U
	C = W
	D = X
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a8 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	goto E
G:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto F
H:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto G
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	goto I
K:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	goto J
aq:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	goto K
S:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bv != 0 {
		aK = bv
		goto a0
	}
	d7 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bw {
		goto a1
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bw + 1
a1:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	aK = bx
a0:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if by != 0 {
		aL = by
		goto a2
	}
	d9 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bz {
		goto a3
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bz + 1
a3:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	aL = bA
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bB != 0 {
		aM = bB
		goto a4
	}
	eb = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bC {
		goto a5
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bC + 1
a5:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	aM = bD
a4:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bE != 0 {
		aN = bE
		goto a6
	}
	ed = m.G26
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bF {
		goto a7
	}
	ee = m.G26
	*(*int32)(unsafe.Add(a, uint32(ee))) = bF + 1
a7:
	bG = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	aN = bG
a6:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bH != 0 {
		c = aL
		A = bH
		B = aK
		C = aM
		D = aN
		goto a
	}
	ef = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bI {
		goto a8
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bI + 1
a8:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	c = aL
	A = bJ
	B = aK
	C = aM
	D = aN
	goto a
T:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	goto S
U:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < br {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = br + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto T
V:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	goto U
W:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bp + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	goto V
aG:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bo {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	goto W
as:
	bK = z + 8377
	goto at
au:
	bL = 2
	goto av
z:
	dl = m.G1
	Fn7312(m, dl+84707, aZ, dl+3488)
	a = m.M
	ae = aY
	R = 0
	goto aF
ax:
	bN = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto ay
	}
	aY = c
	aZ = 517
	goto z
az:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		aY = c
		aZ = 518
		goto z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		t = Z
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		t = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = Z
	goto m
A:
	aY = t
	aZ = 519
	goto z
aA:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto be
	}
	et = m.G20
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bT, eu)
	a = m.M
	if ev == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bU = Fn7319(m, aO)
	a = m.M
	if bU == 0 {
		goto A
	}
	d = bU
	goto N
b:
	c2 = 0
	c3 = L
	c4 = N
	c5 = O
	c6 = P
	goto aE
X:
	c1 = 0
	L = d
	N = c1
	O = c1
	P = 520
	goto b
aB:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto bf
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bX, ez)
	a = m.M
	if eA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	bY = Fn7319(m, aP)
	a = m.M
	if bY == 0 {
		goto X
	}
	e = bY
	goto O
Y:
	L = d
	N = cZ
	O = 0
	P = c0
	goto b
Z:
	cZ = e
	c0 = 521
	goto Y
aC:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto bg
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, b1, eE)
	a = m.M
	if eF == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	b2 = Fn7319(m, aQ)
	a = m.M
	if b2 == 0 {
		goto Z
	}
	h = b2
	goto P
aD:
	b3 = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[130])))
	eI = m.Env.PyDict_SetItem(m, g, eH, el)
	a = m.M
	if !(b3 <= eI) {
		j = g
		k = h
		s = d
		l = e
		n = b3
		w = 0
		Q = aa
		goto e
	}
	b4 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[131])))
	eL = m.Env.PyDict_SetItem(m, g, eK, A)
	a = m.M
	if !(b4 <= eL) {
		j = g
		k = h
		s = d
		l = e
		n = b4
		w = 0
		Q = aa
		goto e
	}
	b5 = 0
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[132])))
	eO = m.Env.PyDict_SetItem(m, g, eN, t)
	a = m.M
	if !(b5 <= eO) {
		j = g
		k = h
		s = d
		l = e
		n = 0
		w = b5
		Q = aa
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = m.G32
	if eP == eQ {
		goto bh
	}
	H = e
	ca = b + 68
	u = 0
	cb = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	i = Fn7310(m, H, ca, cb)
	a = m.M
	if u == 0 {
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto B
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	aT = 0
	if i != 0 {
		goto bj
	}
	cZ = aT
	c0 = 520
	goto Y
bh:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + 1
bk:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
bl:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	H = aR
	ca = b + 64
	u = aS
	cb = 3
	goto bi
bj:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = m.G32
	if eR != eS {
		goto bm
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ck + 1
bn:
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cl + 1
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	eT = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[133])))
	if co == 0 {
		goto bp
	}
	p = co
	J = I
	ct = b + 64
	cu = 1
	K = o
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cv + 1
br:
	v = m.Env.PyObject_Vectorcall(m, J, ct, cu, p)
	a = m.M
	if K == 0 {
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	if v == 0 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto bs
	}
	eV = m.G1
	eW = m.G6
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+53166)
	a = m.M
ai:
	cY = m.G1
	Fn7312(m, cY+84707, 529, cY+3488)
	a = m.M
	x = 0
	y = v
	goto s
bp:
	cq = 519
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto aj
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	L = I
	N = aT
	O = i
	P = cq
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	eU = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[133])))
	if cp != aU {
		p = cp
		J = d
		ct = b + 68
		cu = -2147483648
		K = aU
		goto bq
	}
	L = d
	N = 0
	O = i
	P = 519
	goto b
aj:
	L = I
	N = aT
	O = i
	P = cq
	goto b
bs:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cE + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cF = b + 68
	cG = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[134])))
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[135])))
	if aV != eY {
		goto bu
	}
	cH = 24
bv:
	cI = *(*int32)(unsafe.Add(a, uint32(ab+cH)))
	if cI == 0 {
		goto ak
	}
	e1 = m.T0[cI].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, cF, -2147483646, 0)
	a = m.M
	f = e1
bw:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	if f == 0 {
		goto ai
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cL + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	e3 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[136])))
	if r == 0 {
		goto by
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cM + 1
bz:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[137])))
	ac = m.Env.PyObject_VectorcallMethod(m, e5, b+64, int32(-2147483647), r)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto am
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto an
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if ac == 0 {
		goto ai
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cT {
		goto ap
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU
	if cU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	cV = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < cW {
		x = cV
		y = v
		goto s
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW + 1
	x = cX
	y = v
	goto s
ak:
	e2 = m.Env.PyObject_VectorcallDict(m, ab, cF, int32(-2147483646), int32(0))
	a = m.M
	f = e2
	goto bw
bu:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+85)))
	if eZ&8 == 0 {
		goto ak
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	cH = e0
	goto bv
by:
	aW = 0
	j = aW
	k = aW
	s = f
	l = f
	n = aW
	w = v
	Q = 529
	goto e
}
func Fn8413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, dQ, b, dR, aF, aG, a9, dS, dT, y, aj, dU, dV, dW, ak, ba int32
	var c, v, aH, bb, j, al, dX, dY, dZ, bc, bd, be, d0, bf, d1, d2 int32
	var d3, bg, d4, d5, bh, d6, bi, bj, bk, bl, z, bm, bn, d7, d8, aI int32
	var aJ, bo, bp, d9, am, an, R, aK, aL, bq, e, br, ea, eb, bs, bt int32
	var bu, bv, ao, ec, bw, h, bx, aM, w, i, ed, ee, by, ef, aN, bz int32
	var aO, bA, aP, bB, aQ, bC, bD, eg, eh, ei, bE, bF, bG, bH, aR, aS int32
	var x, bI, bJ, bK, bL, ej, aT, ek, S, bM, bN, el, em, en, bO, n int32
	var eo, ep, ap, aU, bP, bQ, bR, bS, T, bT, bU, bV, bW, A, aq, bX int32
	var bY, bZ, b0, eq, aV, er, es, b1, b2, B, C, aW, b3, b4, et, eu int32
	var ev, b5, ew, aX, ex, U, b6, b7, ey, ez, eA, b8, o, eB, b9, eC int32
	var ca, eD, eE, p, cb, cc, cd, eF, eG, aY, aZ, ce, cf, cg, ch, ci int32
	var K, V, cj, ck, k, cl, cm, cn, co, eH, eI, eJ, eK, cp, cq, cr int32
	var cs, ct, eL, eM, cu, cv, a0, cw, eN, cx, cy, eO, eP, D, cz, eQ int32
	var eR, l, cA, cB, cC, a1, eS, eT, cD, cE, a2, cF, cG, cH, eU, cI int32
	var cJ, eV, eW, E, cK, eX, eY, ar, cL, cM, cN, W, X, Y, q, cO int32
	var cP, cQ, L, r, s, eZ, Z, cR, cS, aa, cT, cU, a3, cV, e0, a4 int32
	var e1, ab, cW, cX, e2, e3, e4, cY, t, e5, e6, as, a5, cZ, c0, c1 int32
	var c2, ac, c3, c4, c5, c6, e7, at, c7, c8, c9, da, e8, db, dc, e9 int32
	var a6, fa, ad, dd, de, fb, fc, fd, df, u, fe, ff, au, a7, dg, dh int32
	var di, dj, ae, dk, dl, dm, dn, N, av, do, dp, dq, dr, aw, fg, ds int32
	var dt, du, dv, dw, dx, ax, af, ag, ah, dy, dz, ay, dA, dB, F, G int32
	var H, I, J, O, P, Q, dC, dD, az, aA, aB, dE, dF, d, g, aC int32
	var dG, dH, aD, dI, dJ, dK, dL, dM, f, aE, dN, dO, dP, ai int32
	var fh int64
	_, _, _ = dW, dZ, d3
	a8 = 0
	dQ = m.G0
	b = dQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	dR = m.G1
	fh = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fh
	if l3 == a8 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto d
	}
	if aF == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 71877
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 107423
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, al+106803, b+16)
	a = m.M
d:
	dP = m.G1
	Fn8163(m, dP+71861, 280, dP+1010)
	a = m.M
	ai = 0
g:
	m.G0 = b + 96
	return ai
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		ai = f
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		ai = f
		goto g
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		ai = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ai = f
	goto g
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto n
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	dM = m.G1
	Fn8163(m, dM+71861, g, dM+1010)
	a = m.M
	f = 0
	goto b
D:
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dE {
		d = aA
		g = aB
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dF
	if dF != 0 {
		d = aA
		g = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	g = aB
	goto a
e:
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto E
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dD
	if dD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if O == 0 {
		d = P
		g = Q
		goto a
	}
	az = O
	aA = P
	aB = Q
	goto D
c:
	J = G
	O = F
	P = H
	Q = I
	goto e
F:
	cQ = b + 76
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	r = L
	s = L
o:
	eZ = Fn8414(m, q, cO, b+92, b+88, b+84, cP)
	a = m.M
	switch eZ + 1 {
	case 0:
		af = r
		ag = s
		ah = L
		goto ak
	case 1:
		goto al
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	cV = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[139])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[140])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e0, a4, e1)
	a = m.M
	if ab == a3 {
		goto am
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cW {
		t = ab
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW + 1
	t = ab
G:
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e6 = m.G32
	if e5 == e6 {
		goto an
	}
	ac = t
	c3 = 0
	c4 = -2147483647
	c5 = cQ
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	c6 = 0
	e7 = Fn8156(m, ac, c5, c4, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == c6 {
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		goto r
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		goto H
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = da
	if da != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e8 == 0 {
		goto s
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = db
	dc = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[139])))
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[140])))
	fa = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a6, fa)
	a = m.M
	if ad == db {
		goto ap
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dd {
		u = ad
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd + 1
	u = ad
I:
	fe = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ff = m.G32
	if fe == ff {
		goto aq
	}
	ae = u
	dk = 0
	dl = -2147483647
	dm = cQ
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	dn = 0
	N = Fn8156(m, ae, dm, dl, dn)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == dn {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < do {
		goto t
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dp
	if dp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dq {
		goto J
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr
	if dr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if N != 0 {
		goto as
	}
s:
	ax = 0
u:
	af = aa
	ag = Z
	ah = ax
ak:
	if ag == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	ay = 283
	if af == 0 {
		F = q
		G = j
		H = ah
		I = ay
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dA {
		F = q
		G = j
		H = ah
		I = ay
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dB
	if dB != 0 {
		F = q
		G = j
		H = ah
		I = ay
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = q
	G = j
	H = ah
	I = ay
	goto c
K:
	q = z
	cO = 0
	cP = bl
	goto F
f:
	J = W
	O = X
	P = 0
	Q = Y
	goto e
at:
	if bb&100663296 == 0 {
		goto au
	}
	bq = 0
	e = m.Env.PyList_New(m, bq)
	a = m.M
	if e != 0 {
		goto av
	}
	d = bq
	g = 285
	goto a
aw:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	d0 = m.G5
	if c != d0 {
		goto ax
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 21168
	d1 = m.G4
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, bf+107063, b)
	a = m.M
	W = j
	X = be
	Y = 283
	goto f
ay:
	if y == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if bb&536870912 == v {
		goto at
	}
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto aw
	}
	d = v
	g = 283
	goto a
B:
	if l2 != 1 {
		goto aj
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	c = ak
	goto w
C:
	dS = m.G1
	dT = Fn8352(m, l3, l1+l2<<2, b+72, b+68, l2, aF, dS+71877)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dT < 0 {
		goto ay
	}
	if l2 != 0 {
		c = y
		goto w
	}
	if y != 0 {
		c = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 71877
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 107423
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, aj+106803, b+48)
	a = m.M
	goto d
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a9 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a9 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	goto C
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G9
	d5 = m.G1
	if bg == d4 {
		goto aB
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[141])))
	d6 = m.G10
	if bg != d6 {
		goto aC
	}
aB:
	bi = m.Env.PyDict_Size(m, c)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		R = c
		aK = bi
		aL = 1
		goto L
	}
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + bk
	R = c
	aK = bi
	aL = bk
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	if R != 0 {
		q = R
		cO = aK
		cP = aL
		goto F
	}
	W = j
	X = 0
	Y = 283
	goto f
aC:
	if bh == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bl = 0
	z = m.Env.PyObject_VectorcallMethod(m, bh, b+72, int32(-2147483647), bl)
	a = m.M
	if z != 0 {
		goto aE
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	W = j
	X = bm
	Y = 283
	goto f
h:
	R = am
	aK = an
	aL = 0
	goto L
aD:
	d9 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	am = d9
	an = 0
	goto h
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d7 = m.G13
	if bn == d7 {
		goto K
	}
	d8 = m.G11
	if bn == d8 {
		goto K
	}
	aI = m.Env.PyObject_GetIter(m, z)
	a = m.M
	aJ = 0
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		am = aI
		an = aJ
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		am = aI
		an = aJ
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	am = aI
	an = aJ
	goto h
au:
	et = m.G25
	if aH == et {
		goto aF
	}
	eu = m.G25
	ev = m.Env.PyType_IsSubtype(m, aH, eu)
	a = m.M
	if ev == 0 {
		goto M
	}
aF:
	b5 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[139])))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[142])))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aX, ex)
	a = m.M
	if U == 0 {
		goto aG
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		o = U
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b6 + 1
	o = U
N:
	eB = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[143])))
	eC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if ca == 0 {
		goto aH
	}
	eD = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, o, b9)
	a = m.M
	p = eD
aI:
	cb = 286
	if p != 0 {
		goto aJ
	}
	d = o
	g = cb
	goto a
av:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = m.G11
	if br == ea {
		goto aK
	}
	eb = m.G13
	if br != eb {
		goto aL
	}
aK:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		bt = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	bt = 0
aM:
	h = c
	bx = bt
	aM = 0
aN:
	w = bx
	i = 0
O:
	if aM != 0 {
		goto aO
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = m.G11
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ed != ee {
		goto aP
	}
	if by <= w {
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ef+w<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bz < 1073741824 {
		aP = aN
		bB = bz
		goto P
	}
	aQ = aN
Q:
	aS = w + 1
	x = aQ
aQ:
	if i == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[139])))
	aT = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[140])))
	ek = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aT, ek)
	a = m.M
	if S == bK {
		goto aR
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		n = S
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	n = S
R:
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ep = m.G32
	if eo == ep {
		goto aS
	}
	T = n
	bT = 0
	bU = -2147483647
	bV = b + 76
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	bW = 0
	A = Fn8156(m, T, bV, bU, bW)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq == bW {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	if A != 0 {
		goto aU
	}
	B = x
	C = 0
j:
	aW = 285
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		F = h
		G = e
		H = C
		I = aW
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		F = h
		G = e
		H = C
		I = aW
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	J = e
	O = h
	P = C
	Q = aW
	goto e
aL:
	bu = 285
	bv = 0
	ao = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ao == 0 {
		J = e
		O = 0
		P = bv
		Q = bu
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	if bw == 0 {
		F = ao
		G = e
		H = bv
		I = bu
		goto c
	}
	h = ao
	bx = -1
	aM = bw
	goto aN
aV:
	B = x
	C = A
	goto j
aW:
	aR = 0
	if i == aR {
		goto aX
	}
	B = i
	C = aR
	goto j
i:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto T
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if i == 0 {
		f = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		f = e
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = e
	goto b
aO:
	bC = m.T0[aM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bC != 0 {
		aS = w
		x = bC
		goto aQ
	}
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto i
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = Fn8197(m, bD, eh)
	a = m.M
	if ei == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
	aQ = aP
	goto Q
aP:
	if by <= w {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+16+w<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bA {
		aQ = aO
		goto Q
	}
	aP = aO
	bB = bA
	goto P
aX:
	J = e
	O = h
	P = aR
	Q = 285
	goto e
aR:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto U
	}
	el = m.G20
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bN, em)
	a = m.M
	if en != 0 {
		goto aY
	}
	B = x
	C = 0
	goto j
U:
	bO = Fn8166(m, aT)
	a = m.M
	if bO != 0 {
		n = bO
		goto R
	}
	B = x
	C = 0
	goto j
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aS:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP + 1
aZ:
	bQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bQ + 1
a0:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	T = aU
	bT = ap
	bU = 2
	bV = b + 72
	goto aT
aU:
	eq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(eq <= aV) {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV + 1
		er = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(er+aV<<2))) = A
		w = aS
		i = x
		goto O
	}
	es = m.Env.PyList_Append(m, e, A)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto W
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	if es == 0 {
		w = aS
		i = x
		goto O
	}
	goto aV
k:
	f = c
	goto b
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if cw&268435456 == 0 {
		goto a1
	}
	eN = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[144])))
	cy = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if cy == 0 {
		goto a2
	}
	eO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	D = eO
a3:
	if D != 0 {
		goto a4
	}
	d = v
	g = 289
	goto a
aG:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto X
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, b7, ez)
	a = m.M
	if eA != 0 {
		goto a5
	}
	d = v
	g = 286
	goto a
X:
	b8 = Fn8166(m, aX)
	a = m.M
	if b8 != 0 {
		o = b8
		goto N
	}
	d = v
	g = 286
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aH:
	eE = m.Env.PyObject_GetAttr(m, o, b9)
	a = m.M
	p = eE
	goto aI
aJ:
	cc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cc {
		goto Y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eG = m.G32
	if eF == eG {
		goto a6
	}
	ci = b + 76
	K = 0
	V = p
	cj = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	ck = 0
	k = Fn8156(m, V, ci, cj, ck)
	a = m.M
	if K == ck {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	if k != 0 {
		goto a8
	}
	d = 0
	g = cb
	goto a
a6:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ce {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ce + 1
a9:
	cf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cf + 1
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	ci = b + 72
	K = aZ
	V = aY
	cj = 2
	goto a7
a8:
	eH = m.G26
	if k == eH {
		goto ab
	}
	eI = m.G14
	if k == eI {
		goto ab
	}
	eJ = m.G5
	if k != eJ {
		goto bb
	}
ab:
	eK = m.G26
	cr = base.B2i32(k == eK)
bc:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	if cr != 0 {
		goto M
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = m.G33
	if eL != eM {
		goto bd
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
	goto k
bb:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cp <= cq {
		cr = cq
		goto bc
	}
	W = k
	X = cp
	Y = 286
	goto f
bd:
	cv = m.Env.PyObject_Str(m, c)
	a = m.M
	if cv != 0 {
		f = cv
		goto b
	}
	d = 0
	g = 287
	goto a
a1:
	if cw&134217728 == 0 {
		goto be
	}
	eU = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[145])))
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if cJ == 0 {
		goto bf
	}
	eV = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, c, cI)
	a = m.M
	E = eV
bg:
	if E != 0 {
		goto bh
	}
	d = v
	g = 291
	goto a
a2:
	eP = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	D = eP
	goto a3
a4:
	cz = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[146])))
	l = Fn8198(m, D, eR, cz)
	a = m.M
	if l == 0 {
		az = D
		aA = cz
		aB = 289
		goto D
	}
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cA {
		goto ad
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cB
	if cB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cC + 1
bi:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	cD = m.Env.PyObject_VectorcallMethod(m, eT, b+72, int32(-2147483647), a1)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto A
	}
	a2 = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		cG = a2
		goto bj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto A
	}
	cG = cF
bj:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if cD != 0 {
		f = cD
		goto b
	}
	d = a1
	g = 289
	goto a
be:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
	goto k
bf:
	eW = m.Env.PyObject_GetAttr(m, c, cI)
	a = m.M
	E = eW
	goto bg
bh:
	cK = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[146])))
	ar = Fn8198(m, E, eY, cK)
	a = m.M
	if ar == 0 {
		W = E
		X = cK
		Y = 291
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(cL <= 1073741823) {
		f = ar
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		f = ar
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = ar
	goto b
al:
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dw {
		goto ae
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	Fn8127(m, s)
	a = m.M
	Fn8127(m, r)
	a = m.M
	f = j
	goto b
am:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto bk
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cX, e3)
	a = m.M
	if e4 == 0 {
		ax = L
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cY = Fn8166(m, a4)
	a = m.M
	if cY == 0 {
		ax = L
		goto u
	}
	t = cY
	goto G
an:
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cZ + 1
bl:
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = c0 + 1
bm:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		goto af
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	ac = a5
	c3 = as
	c4 = 2
	c5 = b + 72
	goto ao
as:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fg = m.Env.PyDict_SetItem(m, j, aw, N)
	a = m.M
	if fg == 0 {
		goto bn
	}
	ax = N
	goto u
ap:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bo
	}
	fb = m.G20
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, de, fc)
	a = m.M
	if fd == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	df = Fn8166(m, a6)
	a = m.M
	if df == 0 {
		goto s
	}
	u = df
	goto I
aq:
	au = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dg + 1
bp:
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh + 1
bq:
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	ae = a7
	dk = au
	dl = 2
	dm = b + 72
	goto ar
bn:
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		goto ah
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < du {
		r = aa
		s = Z
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dv
	if dv != 0 {
		r = aa
		s = Z
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	r = aa
	s = Z
	goto o
}
func Fn9125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dS, b, bk, aX, aY, bl, aZ, bm, a0, bn, a1, dT, dU, bo, dV int32
	var bp, dW, bq, aB, dX, a2, dY, aC, br, a3, a4, bs, a5, bt, dZ, bu int32
	var d0, bv, ao, d1, bw, bx, d2, d3, d4, Z, d5, by, bz, f, d6, bA int32
	var d7, d8, E, bB, d9, ea, eb, ec, bC, ed, ee, bD, aa, c, bE, bF int32
	var ef, bG, eg, eh, bH, ei, ej, ap, aq, bI, bJ, a6, a7, bK, bL, F int32
	var A, aD, aE, d, bM, bN, bO, bP, ek, el, bQ, em, bR, en, eo, ab int32
	var ep, bS, bT, bU, eq, a8, er, ar, bV, bW, es, et, eu, ev, ew, bX int32
	var e, ex, a9, bY, x, bZ, ey, b0, ez, b1, eA, eB, k, eC, eD, eE int32
	var b2, b3, eF, b4, eG, ba, aF, b5, B, eH, i, b6, b7, b8, b9, eI int32
	var ca, eJ, cb, eK, eL, g, eM, G, cc, eN, cd, eO, eP, eQ, eR, eS int32
	var aG, ce, cf, eT, aH, eU, cg, ch, ci, h, eV, cj, eW, eX, eY, ck int32
	var eZ, e0, cl, e1, e2, e3, cm, H, cn, co, cp, cq, cr, cs, e4, ct int32
	var e5, cu, e6, I, e7, bb, J, e8, cv, bc, cw, bd, cx, e9, K, l int32
	var j, fa, cy, fb, cz, fc, fd, y, fe, cA, ff, cB, fg, fh, cC, aI int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, as, fi, L, C, fj, cL, fk, fl int32
	var fm, fn, fo, be, cM, bf, cN, fp, cO, bg, cP, fq, fr, bh, fs, aJ int32
	var cQ, aK, cR, cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, aM, c1, c2 int32
	var c3, c4, c5, c6, ft, N, c7, c8, fu, fv, p, c9, da, fw, db, dc int32
	var fx, fy, aN, dd, bi, de, df, dg, fz, fA, dh, fB, di, fC, at, au int32
	var z, av, dj, O, P, Q, R, S, dk, dl, dm, dn, do, fD, fE, q int32
	var n, r, s, t, u, v, w, dp, dq, ac, ad, ae, af, ag, ah, ai int32
	var dr, ds, aw, ax, ay, aO, T, U, dt, du, dv, dw, dx, bj, aj, ak int32
	var al, am, an, dy, dz, V, W, X, Y, dA, dB, dC, dD, o, D, aP int32
	var dE, dF, aQ, dG, dH, aR, dI, dJ, dK, aS, fF, fG, fH, aT, dL, dM int32
	var aU, dN, dO, aV, dP, dQ, dR, az, aA int32
	var fI, fJ int64
	_, _, _ = d1, d4, fH
	aW = 0
	dS = m.G0
	b = dS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bk = m.G1
	fI = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	if l3 == aW {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto n
	}
	if aX == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 87597
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 29060
	d1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bw = ao + 7696
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 2 {
		goto ap
	}
	bx = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ao+106803, b)
	a = m.M
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dN {
		goto o
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO
	if dO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dQ
	if dQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	dR = m.G1
	Fn8882(m, dR+87498, 472, dR+1770)
	a = m.M
	az = b
	aA = 0
g:
	m.G0 = az + 96
	return aA
n:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 87597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 29060
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aS+106803, b+32)
	a = m.M
	goto n
d:
	d5 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[149])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bA == 0 {
		goto ar
	}
	d7 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	E = d7
as:
	if E != 0 {
		goto at
	}
	bB = m.G1
	Fn8882(m, bB+87498, 473, bB+1770)
	a = m.M
	o = b
	D = 0
h:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+80))
	if aP == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if aQ == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aR == 0 {
		az = o
		aA = D
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		az = o
		aA = D
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		az = o
		aA = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	az = o
	aA = D
	goto g
K:
	switch l2 + -2 {
	case 0:
		a3 = aW
		goto P
	case 1:
		goto au
	default:
		goto am
	}
L:
	a1 = 0
	dT = m.G1
	dU = Fn9043(m, l3, l1+l2<<2, b+64, a1, b+80, l2, aX, dT+87597, a1)
	a = m.M
	if dU < a1 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo != 0 {
		aB = bo
		goto av
	}
	dV = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bp {
		goto aw
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bp + 1
aw:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	aB = bq
av:
	if 1 < uint32(l2) {
		Z = aB
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if dX == 0 {
		dK = l2
		goto O
	}
	a2 = l2 + 1
	if a2 == 2 {
		Z = aB
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+80+a2<<2)))
	if dY == 0 {
		dK = a2
		goto O
	}
	Z = aB
	goto d
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	goto L
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	goto M
al:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	goto N
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bs {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bs + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	if a3 != 0 {
		Z = a3
		goto d
	}
	dZ = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bu {
		goto aC
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bu + 1
aC:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	Z = bv
	goto d
au:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	a3 = aC
	goto P
an:
	bw = ao + 8377
	goto ao
ap:
	bx = 2
	goto aq
ar:
	d8 = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	E = d8
	goto as
at:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[150])))
	eb = m.Env.PyObject_GetOptionalAttr(m, E, ea, b+64)
	a = m.M
	if eb != 0 {
		goto aE
	}
	ec = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bC {
		goto aF
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bC + 1
aF:
	ee = m.G5
	c = ee
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	ef = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bG {
		goto aH
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bG + 1
aH:
	eh = m.G5
	if c != eh {
		goto aI
	}
	N = 0
R:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c7 + 1
aJ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	fw = m.G5
	db = 488
	if p == 0 {
		O = fw
		P = db
		Q = b
		R = c
		S = N
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = m.Env.PyObject_VectorcallMethod(m, fy, b+64, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto s
	}
	bi = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		df = bi
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto s
	}
	df = de
aL:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	fz = m.G5
	if aN == 0 {
		O = fz
		P = db
		Q = b
		R = c
		S = N
		goto b
	}
	fA = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < dh {
		at = b
		au = c
		z = aN
		av = N
		goto t
	}
	fB = m.G5
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = di
	if di != 0 {
		at = b
		au = c
		z = aN
		av = N
		goto t
	}
	fC = m.G5
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	at = b
	au = c
	z = aN
	av = N
t:
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if dj <= 1073741823 {
		goto aM
	}
	aj = z
	ak = at
	al = au
	am = z
	an = av
u:
	dy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dy {
		V = aj
		W = ak
		X = am
		Y = an
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dz
	if dz != 0 {
		V = aj
		W = ak
		X = am
		Y = an
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	V = aj
	W = ak
	X = am
	Y = an
v:
	if V == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if Y == 0 {
		o = W
		D = X
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dC {
		o = W
		D = X
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dD
	if dD != 0 {
		o = W
		D = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = W
	D = X
	goto h
i:
	if T == 0 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if U == 0 {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	dx = m.G1
	Fn8882(m, dx+87498, aO, dx+1770)
	a = m.M
	bj = 0
	if ax == bj {
		V = aw
		W = b
		X = bj
		Y = ay
		goto v
	}
	aj = aw
	ak = b
	al = ax
	am = bj
	an = ay
	goto u
j:
	dr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dr {
		aw = ac
		ax = ad
		ay = ae
		aO = af
		T = ag
		U = ah
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds
	if ds != 0 {
		aw = ac
		ax = ad
		ay = ae
		aO = af
		T = ag
		U = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aw = ac
	ax = ad
	ay = ae
	aO = af
	T = ag
	U = ah
	goto i
a:
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if w == 0 {
		aw = q
		ax = r
		ay = s
		aO = t
		T = u
		U = v
		goto i
	}
	ac = q
	ad = r
	ae = s
	af = t
	ag = u
	ah = v
	ai = w
	goto j
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD != 0 {
		c = bD
		goto aG
	}
	aa = 0
	q = aa
	n = E
	r = aa
	s = aa
	t = 473
	u = aa
	v = aa
	w = aa
	goto a
U:
	fD = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, fD, dl)
	a = m.M
	fE = m.G5
	q = fE
	n = i
	r = c
	s = d
	t = G
	u = dm
	v = dn
	w = e
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(z))) = dj + 1
	aj = z
	ak = at
	al = au
	am = z
	an = av
	goto u
b:
	dk = m.G1
	Fn8882(m, dk+87498, P, dk+1770)
	a = m.M
	aj = O
	ak = Q
	al = R
	am = 0
	an = S
	goto u
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aN:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G32
	if ei == ej {
		goto aO
	}
	F = c
	A = 0
	aD = b + 68
	aE = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	d = Fn8870(m, F, aD, aE)
	a = m.M
	if A == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto A
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	ek = m.G5
	if d != 0 {
		goto aP
	}
	O = ek
	P = 476
	Q = b
	R = c
	S = 0
	goto b
aO:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + 1
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aR:
	a6 = 3
	a7 = b + 64
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		F = ap
		A = aq
		aD = a7
		aE = a6
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		F = ap
		A = aq
		aD = a7
		aE = a6
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = ap
	A = aq
	aD = a7
	aE = a6
	goto z
aP:
	el = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[149])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bR == 0 {
		goto aS
	}
	en = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	ab = en
aT:
	ep = m.G5
	if ab != 0 {
		goto aU
	}
	O = ep
	P = 477
	Q = b
	R = c
	S = d
	goto b
aS:
	eo = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	ab = eo
	goto aT
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	if d == ab {
		N = d
		goto R
	}
	bU = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[152])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[153])))
	er = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, eq, a8, er)
	a = m.M
	if ar == 0 {
		goto aV
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bV {
		e = ar
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bV + 1
	e = ar
X:
	ex = m.G5
	a9 = 480
	bY = 0
	x = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if x != 0 {
		goto aW
	}
	ac = ex
	ad = c
	ae = d
	af = a9
	ag = 0
	ah = bY
	ai = e
	goto j
aV:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto Y
	}
	es = m.G20
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.G5
	ev = m.Env.PyErr_GivenExceptionMatches(m, bW, et)
	a = m.M
	if ev != 0 {
		goto aX
	}
	O = eu
	P = 480
	Q = b
	R = c
	S = d
	goto b
Y:
	ew = m.G5
	bX = Fn8880(m, a8)
	a = m.M
	if bX != 0 {
		e = bX
		goto X
	}
	O = ew
	P = 480
	Q = b
	R = c
	S = d
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	ey = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[154])))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b1 == 0 {
		goto aZ
	}
	eA = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, b0)
	a = m.M
	k = eA
a0:
	eC = m.G5
	if k == 0 {
		ac = eC
		ad = c
		ae = d
		af = a9
		ag = x
		ah = bY
		ai = e
		goto j
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G13
	if eD != eE {
		goto a1
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b2 <= 1073741823 {
		goto a2
	}
	B = k
B:
	eH = m.G5
	i = m.Env.PyNumber_Add(m, x, B)
	a = m.M
	if i == 0 {
		ac = eH
		ad = c
		ae = d
		af = a9
		ag = x
		ah = B
		ai = e
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	eI = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[155])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if cb == 0 {
		goto a3
	}
	eK = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, f, ca)
	a = m.M
	g = eK
a4:
	eM = m.G5
	G = 480
	if g != 0 {
		goto a5
	}
	cc = 0
	q = eM
	n = i
	r = c
	s = d
	t = G
	u = cc
	v = cc
	w = e
	goto a
aZ:
	eB = m.Env.PyObject_GetAttr(m, f, b0)
	a = m.M
	k = eB
	goto a0
ab:
	if 1073741823 < ba {
		B = aF
		goto B
	}
	b5 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		B = aF
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	B = aF
	goto B
a1:
	eF = m.G5
	b4 = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if b4 != 0 {
		goto a6
	}
	q = eF
	n = k
	r = c
	s = d
	t = 480
	u = x
	v = 0
	w = e
	goto a
a2:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	ba = b3
	aF = k
	goto ab
a6:
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = eG
	aF = b4
	goto ab
a3:
	eL = m.Env.PyObject_GetAttr(m, f, ca)
	a = m.M
	g = eL
	goto a4
a5:
	eN = m.G1
	cd = m.G5
	eO = m.G16
	if g == cd {
		dl = eN + 67586
		dm = cd
		dn = 0
		do = eO
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = m.G9
	if eP != eQ {
		goto a7
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if eR != 1 {
		goto a8
	}
	h = g
e:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cj == 0 {
		goto a9
	}
	eW = m.G1
	eX = m.G5
	eY = m.Env.Py_EnterRecursiveCall(m, eW+14034)
	a = m.M
	if eY == 0 {
		goto ba
	}
	q = eX
	n = i
	r = c
	s = d
	t = G
	u = 0
	v = h
	w = e
	goto a
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ci
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eT = m.G9
	aH = Fn8870(m, eT, b+68, -2147483647)
	a = m.M
	eU = m.G5
	if aH != 0 {
		goto bb
	}
	q = eU
	n = i
	r = c
	s = d
	t = G
	u = g
	v = 0
	w = e
	goto a
a8:
	eS = m.G5
	aG = m.Env.PyDict_Copy(m, g)
	a = m.M
	if aG == 0 {
		q = eS
		n = i
		r = c
		s = d
		t = G
		u = g
		v = 0
		w = e
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		h = aG
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf == 0 {
		ci = aG
		goto ac
	}
	h = aG
	goto e
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		h = aH
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		h = aH
		goto e
	}
	ci = aH
	goto ac
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto ae
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	e4 = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ct {
		goto ah
	}
	e5 = m.G5
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = cu
	if cu != 0 {
		goto ah
	}
	e6 = m.G5
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ah:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bb = e7
bc:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto bd
	}
	e8 = m.G5
	if J != e8 {
		goto be
	}
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cv != 0 {
		bb = cv
		goto bc
	}
	bc = 0
	K = bc
	l = bc
	j = bc
bf:
	fa = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[156])))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cz == 0 {
		goto bg
	}
	fc = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	y = fc
bh:
	if y == 0 {
		goto k
	}
	fe = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[156])))
	ff = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ff)+76))
	if cB == 0 {
		goto bi
	}
	fg = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, H, cA, y)
	a = m.M
	cC = fg
bj:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if cC < 0 {
		goto bk
	}
	if 1073741823 < aI {
		goto ai
	}
	cD = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	if j == 0 {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if K == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if l == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto c
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto c
	}
bl:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	ft = m.G5
	if H != ft {
		at = b
		au = c
		z = H
		av = d
		goto t
	}
	N = d
	goto R
a9:
	e3 = m.G5
	cm = m.Env.PyObject_Call(m, e, i, h)
	a = m.M
	if cm != 0 {
		H = cm
		goto ad
	}
	q = e3
	n = i
	r = c
	s = d
	t = G
	u = 0
	v = h
	w = e
	goto a
ba:
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, e, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		H = ck
		goto ad
	}
	eZ = m.G1
	e0 = m.G5
	cl = 0
	e1 = m.G24
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		q = e0
		n = i
		r = c
		s = d
		t = G
		u = cl
		v = h
		w = e
		goto a
	}
	dl = eZ + 53319
	dm = cl
	dn = h
	do = e1
	goto U
be:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cw + 1
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cx + 1
bn:
	e9 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	l = e9
	j = bd
	goto bf
bg:
	fd = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	y = fd
	goto bh
k:
	as = *(*int32)(unsafe.Add(a, uint32(I)+88))
	fi = m.G4
	if as == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	C = *(*int32)(unsafe.Add(a, uint32(fi)))
	if L != C {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	aK = as
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = K
	if aL == 0 {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto G
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if l == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ == 0 {
		goto bl
	}
	goto c
bi:
	fh = m.Env.PyObject_SetAttr(m, H, cA, y)
	a = m.M
	cC = fh
	goto bj
bk:
	if 1073741823 < aI {
		goto k
	}
	cK = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto k
l:
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = K
	if aM == 0 {
		goto H
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto J
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	if c6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	O = H
	P = 482
	Q = b
	R = c
	S = d
	goto b
bo:
	fj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if cL&67108864 == 0 {
		goto bq
	}
	fk = Fn8889(m, L, C)
	a = m.M
	bh = fk
aj:
	if bh == 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aJ = fs
ak:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = cQ
	if aJ == cQ {
		goto E
	}
	aK = aJ
	goto bp
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+84))
	if -1 < fm {
		goto m
	}
	if -1 < cL {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if fn&1073741824 == 0 {
		goto m
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if fo&64 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if be == 0 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cM < 1 {
		goto l
	}
	bf = be + 16
	cN = cM
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fp == C {
		aJ = as
		goto ak
	}
	cO = cN + -1
	if cO == 0 {
		goto l
	}
	bf = bf + 4
	cN = cO
	goto bs
m:
	fr = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bh = fr
	goto aj
br:
	bg = L
bt:
	if bg == 0 {
		goto bu
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if cP != C {
		bg = cP
		goto bt
	}
	aJ = as
	goto ak
bu:
	fq = m.G23
	bh = base.B2i32(C == fq)
	goto aj
}
func Fn12475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, z, dj, ah, ai, aC, dk, dl, aD, dm, aE, dn, aF, aj, aG int32
	var do, aH, dp, aI, ak, aJ, dq, aK, dr, aL, al, aM, ds, aN, dt, aO int32
	var am, aP, du, aQ, dv, aR, an, aS, dw, aT, dx, aU, ao, aV, dy, aW int32
	var dz, aX, ap, dA, G, dB, dC, dD, H, aY, aZ, aq, a0, dE, x, dF int32
	var a1, a2, dG, a3, dH, dI, a4, ar, dJ, dK, dL, dM, a5, dN, dO, dP int32
	var I, dQ, a6, dR, t, dS, J, g, h, e, K, L, N, dT, a7, c int32
	var dU, a8, dV, O, dW, dX, dY, P, a9, ba, Q, bb, bc, R, bd, be int32
	var S, bf, bg, T, bh, bi, U, bj, bk, V, bl, bm, bn, dZ, bo, bp int32
	var d0, d1, d2, d3, bq, br, bs, as, bt, at, bu, o, d4, bv, d5, bw int32
	var d6, d7, bx, by, bz, d8, d9, ea, eb, bA, bB, bC, au, bD, bE, av int32
	var p, ec, bF, ed, bG, ee, ef, bH, bI, bJ, eg, eh, ei, ej, bK, bL int32
	var bM, bN, ek, aw, el, A, bO, bP, em, en, eo, bQ, l, ep, bR, eq int32
	var bS, er, es, i, bT, bU, B, f, et, bV, eu, bW, ev, ew, bX, bY int32
	var bZ, ex, b0, ey, b1, ez, eA, b2, eB, b3, eC, b4, eD, eE, b5, eF int32
	var b6, eG, b7, eH, eI, b8, b9, eJ, ax, eK, C, ca, cb, eL, eM, eN int32
	var cc, q, eO, cd, eP, ce, eQ, eR, cf, cg, ch, ci, eS, ay, eT, D int32
	var cj, ck, eU, eV, eW, cl, r, eX, cm, eY, cn, eZ, e0, co, cp, cq int32
	var e1, e2, u, e3, cr, e4, cs, e5, e6, ct, cu, cv, v, e7, cw, e8 int32
	var cx, e9, fa, cy, cz, cA, fb, fc, s, fd, cB, fe, cC, ff, fg, n int32
	var cD, cE, fh, fi, az, aA, cF, cG, cH, cI, E, cJ, aB, cK, w, cL int32
	var cM, fj, cN, fk, cO, fl, fm, cP, cQ, cR, cS, cT, cU, W, X, cV int32
	var cW, j, k, cX, cY, cZ, c0, d, c1, y, Y, c2, c3, Z, c4, c5 int32
	var aa, c6, c7, ab, c8, c9, ac, da, db, ad, dc, dd, ae, de, df, af int32
	var dg, dh, F int32
	var ag, fn, fo, fp, fq int64
	_, _ = dD, dY
	di = m.G0
	b = di - 144
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	z = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	fn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fq
	if l3 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 107423
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, O+106803, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if V == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bn = m.G1
	Fn12367(m, bn+84898, 296, bn+2383)
	a = m.M
	F = 0
e:
	m.G0 = b + 144
	return F
x:
	bp = 0
	if bp <= bo {
		goto ad
	}
	d = 339
a:
	c1 = m.G1
	Fn12367(m, c1+84898, d, c1+2383)
	a = m.M
	y = bp
y:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ab == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ac == 0 {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ad == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ae == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if af == 0 {
		F = y
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dg {
		F = y
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dh
	if dh != 0 {
		F = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = y
	goto e
ae:
	dZ = m.Env.PyObject_SetAttr(m, c, a7, K)
	a = m.M
	bo = dZ
	goto x
u:
	dT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[162])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if a8 == 0 {
		goto ae
	}
	dV = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, K)
	a = m.M
	bo = dV
	goto x
v:
	if l2 != 1 {
		goto ac
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	dE = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(dE)))
	if x < 1073741824 {
		goto ag
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
ah:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	dG = *(*int32)(unsafe.Add(a, uint32(a2)))
	ar = dG
ai:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	if 1073741823 < ar {
		goto z
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = ar + 1
z:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < a5 {
		goto aj
	}
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(dN))) = a5 + 1
aj:
	dO = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dO
	dP = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(dP)))
	if I < 1073741824 {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dQ
A:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	dS = m.G26
	J = t
	g = t
	h = t
	e = t
	K = t
	L = dS
	N = t
	goto u
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
w:
	dk = m.G1
	dl = Fn12445(m, l3, l1+l2<<2, b+64, b+112, l2, ah, dk+87280)
	a = m.M
	if dl < 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD != 0 {
		aj = aD
		goto al
	}
	dm = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aE {
		goto am
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aE + 1
am:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	aj = aF
al:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		ak = aG
		goto an
	}
	do = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aH {
		goto ao
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = aH + 1
ao:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	ak = aI
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		al = aJ
		goto ap
	}
	dq = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aK {
		goto aq
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aK + 1
aq:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	al = aL
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		am = aM
		goto ar
	}
	ds = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < aN {
		goto as
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = aN + 1
as:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	am = aO
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		an = aP
		goto at
	}
	du = m.G26
	aQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aQ {
		goto au
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aQ + 1
au:
	aR = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	an = aR
at:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ao = aS
		goto av
	}
	dw = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aT {
		goto aw
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aT + 1
aw:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ao = aU
av:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		ap = aV
		goto ax
	}
	dy = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aW {
		goto ay
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = aW + 1
ay:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	ap = aX
ax:
	if l2 != 0 {
		J = ap
		g = ak
		h = al
		e = am
		K = aj
		L = an
		N = ao
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dA != 0 {
		J = ap
		g = ak
		h = al
		e = am
		K = aj
		L = an
		N = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 107423
	dB = m.G16
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, G+106803, b+32)
	a = m.M
	goto f
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	goto w
aA:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = x + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	if x < 1073741822 {
		goto aB
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dH
	goto z
ag:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	if x != 1073741823 {
		goto aA
	}
	goto ah
aB:
	dI = m.G5
	a4 = x + 3
	*(*int32)(unsafe.Add(a, uint32(dI))) = a4
	ar = a4
	goto ai
ak:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	if I == 1073741823 {
		goto A
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = I + 2
	goto A
ad:
	d0 = m.G26
	if g == d0 {
		goto B
	}
	d1 = m.G14
	if g == d1 {
		goto B
	}
	d2 = m.G5
	if g != d2 {
		goto aC
	}
B:
	d3 = m.G26
	br = base.B2i32(g == d3)
aD:
	if br == 0 {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs < 1073741824 {
		at = g
		bu = bs
		goto C
	}
	o = g
D:
	d4 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[163])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if bw == 0 {
		goto aF
	}
	d6 = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, o)
	a = m.M
	bx = d6
aG:
	if 0 <= bx {
		goto aH
	}
	j = 340
	k = o
b:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		d = j
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		d = j
		goto a
	}
	cZ = j
	c0 = k
aI:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	d = cZ
	goto a
aC:
	bq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aD
	}
	d = 340
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
	o = at
	goto D
aE:
	as = m.G25
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bt {
		o = as
		goto D
	}
	at = as
	bu = bt
	goto C
aF:
	d7 = m.Env.PyObject_SetAttr(m, c, bv, o)
	a = m.M
	bx = d7
	goto aG
aH:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	d8 = m.G26
	if h == d8 {
		goto F
	}
	d9 = m.G14
	if h == d9 {
		goto F
	}
	ea = m.G5
	if h != ea {
		goto aJ
	}
F:
	eb = m.G26
	bB = base.B2i32(h == eb)
aK:
	if bB == 0 {
		goto aL
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if bC < 1073741824 {
		bE = bC
		av = h
		goto G
	}
	p = h
H:
	ec = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[164])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if bG == 0 {
		goto aM
	}
	ee = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, p)
	a = m.M
	bH = ee
aN:
	if 0 <= bH {
		goto aO
	}
	j = 341
	k = p
	goto b
aJ:
	bA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto aK
	}
	d = 341
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(av))) = bE + 1
	p = av
	goto H
aL:
	au = m.G27
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bD {
		p = au
		goto H
	}
	bE = bD
	av = au
	goto G
aM:
	ef = m.Env.PyObject_SetAttr(m, c, bF, p)
	a = m.M
	bH = ef
	goto aN
aO:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	eg = m.G26
	if e == eg {
		goto J
	}
	eh = m.G14
	if e == eh {
		goto J
	}
	ei = m.G5
	if e != ei {
		goto aP
	}
J:
	ej = m.G26
	bL = base.B2i32(e == ej)
aQ:
	if bL == 0 {
		goto aR
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
	f = e
c:
	et = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[165])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if bW == 0 {
		goto aS
	}
	ev = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, c, bV, f)
	a = m.M
	bX = ev
aT:
	if 0 <= bX {
		goto aU
	}
	j = 342
	k = f
	goto b
aP:
	bK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bK {
		bL = bK
		goto aQ
	}
	d = 342
	goto a
K:
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		d = W
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		d = W
		goto a
	}
	cZ = W
	c0 = X
	goto aI
aR:
	bN = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[166])))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[167])))
	el = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aw, el)
	a = m.M
	if A == 0 {
		goto aV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		l = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
	l = A
L:
	ep = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[168])))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bS == 0 {
		goto aW
	}
	er = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l, bR)
	a = m.M
	i = er
aX:
	if i != 0 {
		goto aY
	}
	W = 342
	X = l
	goto K
aV:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto M
	}
	em = m.G20
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, bP, en)
	a = m.M
	if eo != 0 {
		goto aZ
	}
	d = 342
	goto a
M:
	bQ = Fn12389(m, aw)
	a = m.M
	if bQ != 0 {
		l = bQ
		goto L
	}
	d = 342
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aW:
	es = m.Env.PyObject_GetAttr(m, l, bR)
	a = m.M
	i = es
	goto aX
aY:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	if B == 1073741823 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto c
aS:
	ew = m.Env.PyObject_SetAttr(m, c, bV, f)
	a = m.M
	bX = ew
	goto aT
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	ex = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[169])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if b1 == 0 {
		goto a0
	}
	ez = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, c, b0, L)
	a = m.M
	b2 = ez
a1:
	if 0 <= b2 {
		goto a2
	}
	d = 343
	goto a
a0:
	eA = m.Env.PyObject_SetAttr(m, c, b0, L)
	a = m.M
	b2 = eA
	goto a1
a2:
	eB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[170])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)+76))
	if b4 == 0 {
		goto a3
	}
	eD = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, c, b3, N)
	a = m.M
	b5 = eD
a4:
	if 0 <= b5 {
		goto a5
	}
	d = 344
	goto a
a3:
	eE = m.Env.PyObject_SetAttr(m, c, b3, N)
	a = m.M
	b5 = eE
	goto a4
a5:
	eF = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[171])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if b7 == 0 {
		goto a6
	}
	eH = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, J)
	a = m.M
	b8 = eH
a7:
	if 0 <= b8 {
		goto a8
	}
	d = 345
	goto a
a6:
	eI = m.Env.PyObject_SetAttr(m, c, b6, J)
	a = m.M
	b8 = eI
	goto a7
a8:
	b9 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[166])))
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[172])))
	eK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ax, eK)
	a = m.M
	if C == 0 {
		goto a9
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		q = C
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ca + 1
	q = C
P:
	eO = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[173])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if ce == 0 {
		goto ba
	}
	eQ = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, c, cd, q)
	a = m.M
	cf = eQ
bb:
	if 0 <= cf {
		goto bc
	}
	j = 346
	k = q
	goto b
a9:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto Q
	}
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cb, eM)
	a = m.M
	if eN != 0 {
		goto bd
	}
	d = 346
	goto a
Q:
	cc = Fn12389(m, ax)
	a = m.M
	if cc != 0 {
		q = cc
		goto P
	}
	d = 346
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
ba:
	eR = m.Env.PyObject_SetAttr(m, c, cd, q)
	a = m.M
	cf = eR
	goto bb
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	ci = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[166])))
	ay = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[174])))
	eT = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eS, ay, eT)
	a = m.M
	if D == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		r = D
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cj + 1
	r = D
S:
	eX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[175])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if cn == 0 {
		goto bf
	}
	eZ = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, r)
	a = m.M
	co = eZ
bg:
	if 0 <= co {
		goto bh
	}
	j = 347
	k = r
	goto b
be:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto T
	}
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, ck, eV)
	a = m.M
	if eW != 0 {
		goto bi
	}
	d = 347
	goto a
T:
	cl = Fn12389(m, ay)
	a = m.M
	if cl != 0 {
		r = cl
		goto S
	}
	d = 347
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bf:
	e0 = m.Env.PyObject_SetAttr(m, c, cm, r)
	a = m.M
	co = e0
	goto bg
bh:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[176])))
	u = Fn12371(m, e2)
	a = m.M
	if u == 0 {
		d = 348
		goto a
	}
	e3 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[177])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cs == 0 {
		goto bj
	}
	e5 = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, cr, u)
	a = m.M
	ct = e5
bk:
	if 0 <= ct {
		goto bl
	}
	j = 348
	k = u
	goto b
bj:
	e6 = m.Env.PyObject_SetAttr(m, c, cr, u)
	a = m.M
	ct = e6
	goto bk
bl:
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 349
		goto a
	}
	e7 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[178])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(e8)+76))
	if cx == 0 {
		goto bm
	}
	e9 = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, v)
	a = m.M
	cy = e9
bn:
	if 0 <= cy {
		goto bo
	}
	j = 349
	k = v
	goto b
bm:
	fa = m.Env.PyObject_SetAttr(m, c, cw, v)
	a = m.M
	cy = fa
	goto bn
bo:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[179])))
	s = Fn12371(m, fc)
	a = m.M
	if s == 0 {
		d = 350
		goto a
	}
	fd = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[180])))
	fe = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cC == 0 {
		goto bp
	}
	ff = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, s, cB)
	a = m.M
	n = ff
bq:
	if n != 0 {
		goto br
	}
	W = 350
	X = s
	goto K
bp:
	fg = m.Env.PyObject_GetAttr(m, s, cB)
	a = m.M
	n = fg
	goto bq
br:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	fh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fi = m.G32
	if fh == fi {
		goto bs
	}
	E = n
	cJ = b + 68
	aB = 0
	cK = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	w = Fn12379(m, E, cJ, cK)
	a = m.M
	Fn12354(m, aB)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if w != 0 {
		goto bu
	}
	d = 350
	goto a
bs:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cF + 1
bv:
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cG + 1
bw:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	E = az
	cJ = b + 64
	aB = aA
	cK = 2
	goto bt
bu:
	fj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[181])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if cO == 0 {
		goto bx
	}
	fl = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, c, cN, w)
	a = m.M
	cP = fl
by:
	if 0 <= cP {
		goto bz
	}
	j = 350
	k = w
	goto b
bx:
	fm = m.Env.PyObject_SetAttr(m, c, cN, w)
	a = m.M
	cP = fm
	goto by
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto aa
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		y = cS
		goto y
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	y = cU
	goto y
}
