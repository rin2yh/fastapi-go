//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p78"
	"unsafe"
)

func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 62671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 26280
	dZ = m.G26
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aA+98397, b)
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
	Fn508(m, dU+62657, 544, dU+2099)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 62671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 26280
	fV = m.G26
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aQ+98397, b+32)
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
	Fn508(m, dz+62657, dw, dz+2099)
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
	d3 = Fn641(m, l3, bv, b+80, aY, b+56, l2, az, d2+62671, aY)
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
	dY = Fn641(m, l3, bv, b+80, aV, b+56, l2, az, dX+62671, aV)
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
	ed = m.G33
	if u == ed {
		goto L
	}
	ee = m.G34
	if u == ee {
		goto L
	}
	ef = m.G5
	if u != ef {
		goto aC
	}
L:
	eg = m.G33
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
	ek = m.G22
	if bQ == ek {
		goto aI
	}
	el = m.G16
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
	eo = m.G22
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
	eq = m.G37
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn507(m, b0, er)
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
	ex = m.G33
	if s == ex {
		goto T
	}
	ey = m.G34
	if s == ey {
		goto T
	}
	ez = m.G5
	if s != ez {
		goto aX
	}
T:
	eA = m.G33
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
	ci = cd + 879620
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
	ci = cf + 879564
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
	eO = m.G15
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
	e0 = m.G15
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
	fc = m.G15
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
	eP = m.G11
	if bf != eP {
		goto bc
	}
	eQ = m.G11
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
	eT = m.G12
	if bf == eT {
		eU = m.G12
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
	e1 = m.G11
	if bg != e1 {
		goto bd
	}
	e2 = m.G11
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
	e5 = m.G12
	if bg == e5 {
		e6 = m.G12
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
	fd = m.G11
	if bh != fd {
		goto be
	}
	fe = m.G11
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
	fh = m.G12
	if bh == fh {
		fi = m.G12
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
	fs = m.G15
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
	N = Fn692(m, b+80, 10, fN+fO+fP+fQ+fR+16, cJ<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cJ)>>(uint(ah)%32))&ai|(cI<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cI)>>(uint(ah)%32))&ai)|(cK<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cK)>>(uint(ah)%32))&ai)|(cL<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cL)>>(uint(ah)%32))&ai)|(cM<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cM)>>(uint(ah)%32))&ai))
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
	ft = m.G11
	if bj != ft {
		goto bk
	}
	fu = m.G11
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
	fx = m.G12
	if bj == fx {
		fy = m.G12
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
func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dU, b, V, aC, aD, a6, aE, dV, dW, a7, dX, a8, dY, a9, aF int32
	var ba, dZ, bb, d0, bc, aG, bd, d1, be, d2, bf, aH, bg, d3, bh, d4 int32
	var bi, aI, bj, d5, bk, d6, bl, aJ, bm, d7, bn, d8, bo, aK, d9, W int32
	var ea, eb, ec, X, bp, bq, aL, br, ed, Y, ee, bs, ef, eg, eh, E int32
	var ei, bt, bu, ej, bv, ek, el, bw, aM, em, en, J, bx, c, F, Z int32
	var aa, ab, ac, ad, by, bz, eo, aN, ep, K, bA, ae, eq, er, es, af int32
	var bB, bC, ag, bD, bE, ah, bF, bG, ai, bH, bI, aj, bJ, bK, ak, bL int32
	var bM, bN, bO, et, eu, ev, bP, r, ew, ex, aO, aP, bQ, bR, bS, bT int32
	var bU, o, y, bV, ey, z, bW, al, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, ez, eA, b7, b8, eB, eC, b9, aQ, eD, ca, cb, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, cc, aR, cd, ce, cf, cg, eM, s, ch, ci, e int32
	var eN, cj, eO, ck, eP, eQ, g, cl, eR, eS, cm, cn, co, L, eT, cp int32
	var eU, am, aS, an, ao, cq, ap, d, N, cr, p, q, eV, eW, cs, eX int32
	var aT, ct, aU, cu, cv, aV, aW, cw, cx, eY, eZ, e0, cy, cz, cA, O int32
	var f, cB, cC, G, e1, e2, e3, cD, e4, A, cE, e5, e6, aq, cF, cG int32
	var cH, cI, e7, P, ar, e8, e9, fa, cJ, x, cK, fb, fc, fd, cL, H int32
	var cM, cN, fe, B, cO, ff, fg, as, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var fh, aX, fi, Q, cX, cY, fj, fk, fl, cZ, t, fm, fn, aY, aZ, c0 int32
	var c1, c2, c3, C, I, c4, c5, fo, D, c6, at, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, R, dl, dm, dn, do, dp, dq int32
	var a0, a1, a2, a3, dr, h, i, n, j, k, l, ds, dt, du, dv, dw int32
	var dx, dy, u, v, w, dz, S, T, au, dA, dB, dC, dD, av, dE, dF int32
	var aw, dG, dH, ax, dI, dJ, ay, dK, dL, az, dM, dN, aA, dO, dP, aB int32
	var dQ, dR, U int32
	var a4, fp, fq, fr, fs, ft, fu, dS, dT int64
	var fv float64
	_, _ = ec, es
	a5 = 0
	a4 = 0
	dU = m.G0
	b = dU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	V = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	if l3 == a5 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto i
	}
	if aC == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 53404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 99017
	eq = m.G26
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ae+98397, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bJ {
		goto n
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bK
	if bK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	bN = m.G1
	Fn508(m, bN+53400, 847, bN+2099)
	a = m.M
	U = 0
e:
	m.G0 = b + 144
	return U
H:
	if T == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	dC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aw == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ
	if dJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dM {
		goto u
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dN
	if dN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		U = S
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		U = S
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		U = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	U = S
	goto e
b:
	dz = m.G1
	Fn508(m, dz+53400, v, dz+2099)
	a = m.M
	S = 0
	T = u
	au = w
	goto H
J:
	u = 0
	v = dy
	w = c
	goto b
K:
	dy = 848
	goto J
w:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G32
	if ew == ex {
		goto an
	}
	bU = b + 96 | 4
	o = 0
	y = r
	bV = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ey = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[24])))
	if z == 0 {
		goto ap
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
aq:
	al = m.Env.PyObject_Vectorcall(m, y, bU, bV, z)
	a = m.M
	if o == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	b3 = 0
	if al != 0 {
		goto ar
	}
	u = b3
	v = 848
	w = c
	goto b
as:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto at
	}
	et = m.G8
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bO, eu)
	a = m.M
	if ev == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bP = Fn509(m, aN)
	a = m.M
	if bP == 0 {
		goto K
	}
	r = bP
	goto w
y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
au:
	bz = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[25])))
	aN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[26])))
	ep = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aN, ep)
	a = m.M
	if K == 0 {
		goto as
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		r = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bA + 1
	r = K
	goto w
F:
	if l2 != 1 {
		goto am
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	ed = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ed)))
	if Y < 1073741824 {
		goto aw
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
N:
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = m.G34
	E = *(*int32)(unsafe.Add(a, uint32(eh)))
	if E < 1073741824 {
		goto ax
	}
	ei = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ei
ay:
	bu = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	ej = *(*int32)(unsafe.Add(a, uint32(bu)))
	aM = ej
az:
	em = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	if 1073741823 < aM {
		goto O
	}
	en = m.G34
	*(*int32)(unsafe.Add(a, uint32(en))) = aM + 1
O:
	J = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	bx = m.G5
	c = bx
	F = bx
	Z = J
	aa = J
	ab = J
	ac = J
	goto y
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bp {
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bq
	if bq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
G:
	aE = 0
	dV = m.G1
	dW = Fn641(m, l3, l1+l2<<2, b+96, aE, b+64, l2, aC, dV+53404, aE)
	a = m.M
	if dW < aE {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a7 != 0 {
		aF = a7
		goto aA
	}
	dX = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < a8 {
		goto aB
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = a8 + 1
aB:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	aF = a9
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ba != 0 {
		aG = ba
		goto aC
	}
	dZ = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bb {
		goto aD
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bb + 1
aD:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	aG = bc
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bd != 0 {
		aH = bd
		goto aE
	}
	d1 = m.G34
	be = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < be {
		goto aF
	}
	d2 = m.G34
	*(*int32)(unsafe.Add(a, uint32(d2))) = be + 1
aF:
	bf = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	aH = bf
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bg != 0 {
		aI = bg
		goto aG
	}
	d3 = m.G34
	bh = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bh {
		goto aH
	}
	d4 = m.G34
	*(*int32)(unsafe.Add(a, uint32(d4))) = bh + 1
aH:
	bi = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	aI = bi
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj != 0 {
		aJ = bj
		goto aI
	}
	d5 = m.G34
	bk = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bk {
		goto aJ
	}
	d6 = m.G34
	*(*int32)(unsafe.Add(a, uint32(d6))) = bk + 1
aJ:
	bl = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	aJ = bl
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bm != 0 {
		aK = bm
		goto aK
	}
	d7 = m.G34
	bn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bn {
		goto aL
	}
	d8 = m.G34
	*(*int32)(unsafe.Add(a, uint32(d8))) = bn + 1
aL:
	bo = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	aK = bo
aK:
	if l2 != 0 {
		c = aG
		F = aF
		Z = aH
		aa = aI
		ab = aJ
		ac = aK
		goto y
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d9 != 0 {
		c = aG
		F = aF
		Z = aH
		aa = aI
		ab = aJ
		ac = aK
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 53404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 99017
	ea = m.G26
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, W+98397, b+32)
	a = m.M
	goto i
al:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	goto G
aw:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	if Y == 1073741823 {
		goto N
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = Y + 2
	goto N
aN:
	bv = m.G34
	*(*int32)(unsafe.Add(a, uint32(bv))) = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	if E < 1073741822 {
		goto aO
	}
	ek = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	goto O
ax:
	bt = m.G34
	*(*int32)(unsafe.Add(a, uint32(bt))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if E != 1073741823 {
		goto aN
	}
	goto ay
aO:
	el = m.G34
	bw = E + 3
	*(*int32)(unsafe.Add(a, uint32(el))) = bw
	aM = bw
	goto az
an:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bQ + 1
aP:
	bR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bR + 1
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bU = b + 96
	o = aP
	y = aO
	bV = 2
	goto ao
a:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto Q
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if h == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if j == 0 {
		u = i
		v = k
		w = l
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		u = i
		v = k
		w = l
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		u = i
		v = k
		w = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = i
	v = k
	w = l
	goto b
A:
	dr = 0
	h = dr
	i = a0
	n = a1
	j = dr
	k = a2
	l = a3
	goto a
R:
	a0 = f
	a1 = d
	a2 = 856
	a3 = e
	goto A
S:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		dq = dn
		goto aR
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	dq = dp
aR:
	S = dq
	T = dl
	au = dm
	goto H
f:
	eN = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[27])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if ck == 0 {
		goto aS
	}
	eP = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, ad, cj)
	a = m.M
	g = eP
aT:
	if g != 0 {
		goto aU
	}
	u = b3
	v = 852
	w = e
	goto b
c:
	if s != 0 {
		goto aV
	}
	dy = 851
	goto J
B:
	a0 = aR
	a1 = y
	a2 = cc
	a3 = c
	goto A
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca != 0 {
		goto aX
	}
	cg = cf
aY:
	eM = m.Env.PyLong_FromLong(m, cg+-1)
	a = m.M
	s = eM
	goto c
ap:
	cc = 848
	aR = 0
	if o == aR {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a0 = aR
	a1 = y
	a2 = cc
	a3 = c
	goto A
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	b6 = m.G5
	if c == b6 {
		e = b6
		goto f
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[28])))
	b7 = Fn699(m, c, eA)
	a = m.M
	if !(0 <= b7) {
		u = 0
		v = 849
		w = c
		goto b
	}
	if b7 == 0 {
		dl = 0
		dm = c
		goto S
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G11
	eC = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[29])))
	if b8 != eB {
		goto aZ
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ&1 == 0 {
		goto a0
	}
	eD = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = eD
	goto c
aZ:
	eJ = m.G12
	if b8 != eJ {
		goto a1
	}
	fv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eK = m.Env.PyFloat_FromDouble(m, base.F64_add(fv, float64(-1)))
	a = m.M
	s = eK
	goto c
a0:
	ca = aQ & 2
	cb = int32(uint32(aQ) >> 3)
	if cb == 1 {
		goto aW
	}
	if cb != 2 {
		goto a2
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dS = ft<<30 | fu
	if ca != 0 {
		goto a3
	}
	dT = dS
a4:
	eE = m.Env.PyLong_FromLongLong(m, dT+-1)
	a = m.M
	s = eE
	goto c
a2:
	eF = m.G11
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+48))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	s = eI
	goto c
a3:
	dT = 0 - dS
	goto a4
a1:
	eL = m.Env.PyNumber_Subtract(m, c, b9)
	a = m.M
	s = eL
	goto c
aX:
	cg = 0 - cf
	goto aY
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		e = s
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
	goto f
aS:
	eQ = m.Env.PyObject_GetAttr(m, ad, cj)
	a = m.M
	g = eQ
	goto aT
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eR = m.G22
	if cl == eR {
		goto a5
	}
	eS = m.G16
	if cl != eS {
		goto a6
	}
a5:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm <= 1073741823 {
		goto a7
	}
	ap = 0
	d = g
	N = 0
C:
	cr = b + 100
	p = 0
	q = ap
g:
	if N != 0 {
		goto a8
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eV != eW {
		goto a9
	}
	if cs <= q {
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eX+q<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ct < 1073741824 {
		cv = ct
		aV = aT
		goto U
	}
	aW = aT
V:
	O = q + 1
	f = aW
ba:
	if p == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	G = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[30])))
	e3 = m.Env.PyObject_HasAttrWithError(m, f, e2)
	a = m.M
	switch e3 + 1 {
	case 0:
		h = G
		i = f
		n = d
		j = G
		k = 853
		l = e
		goto a
	case 1:
		p = f
		q = O
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	e4 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[4])))
	if A == cD {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cE + 1
bc:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[5])))
	aq = m.Env.PyObject_Vectorcall(m, e6, cr, int32(-2147483648), A)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	if aq != 0 {
		goto bd
	}
bb:
	h = 0
	i = f
	n = d
	j = G
	k = 854
	l = e
	goto a
X:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto Y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	dk = 852
	R = 0
	if L == R {
		u = R
		v = dk
		w = e
		goto b
	}
	h = R
	i = R
	n = L
	j = R
	k = dk
	l = e
	goto a
Z:
	if 1073741823 < aS {
		ap = am
		d = an
		N = ao
		goto C
	}
	cq = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		ap = am
		d = an
		N = ao
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ap = am
	d = an
	N = ao
	goto C
a6:
	L = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if L == 0 {
		goto X
	}
	eT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	if cp == 0 {
		goto X
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	am = -1
	aS = eU
	an = L
	ao = cp
	goto Z
a7:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	co = 0
	am = co
	aS = cn
	an = g
	ao = co
	goto Z
h:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	dl = p
	dm = e
	goto S
a8:
	cw = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cw != 0 {
		O = q
		f = cw
		goto ba
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto h
	}
	eY = m.G37
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = Fn507(m, cx, eZ)
	a = m.M
	if e0 != 0 {
		goto be
	}
	cy = 0
	h = cy
	i = p
	n = d
	j = cy
	k = 852
	l = e
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv + 1
	aW = aV
	goto V
a9:
	if cs <= q {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cu {
		aW = aU
		goto V
	}
	cv = cu
	aV = aU
	goto U
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	e7 = m.G1
	P = 855
	ar = m.Env.PyObject_Repr(m, f)
	a = m.M
	if ar == 0 {
		h = 0
		i = f
		n = d
		j = G
		k = P
		l = e
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[13])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fa = m.G15
	if e9 == fa {
		x = ar
		goto ac
	}
	cJ = Fn731(m, ar, e8)
	a = m.M
	if cJ != 0 {
		x = cJ
		goto ac
	}
	h = 0
	i = f
	n = d
	j = G
	k = P
	l = e
	goto a
ac:
	cK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	fd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	H = Fn692(m, b+132, 3, fd+16, cL<<25>>31+int32(uint32(cL)>>2)&7)
	a = m.M
	if H == 0 {
		h = x
		i = f
		n = d
		j = G
		k = P
		l = e
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	fe = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[4])))
	if B == 0 {
		h = 0
		i = f
		n = d
		j = H
		k = P
		l = e
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cO + 1
bf:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[5])))
	as = m.Env.PyObject_Vectorcall(m, fg, cr, int32(-2147483647), B)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	if as == 0 {
		cT = 0
		h = cT
		i = f
		n = d
		j = cT
		k = P
		l = e
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto ag
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	cW = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[25])))
	aX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[33])))
	fi = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aX, fi)
	a = m.M
	if Q == 0 {
		goto bg
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		t = Q
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX + 1
	t = Q
ah:
	fm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fn = m.G32
	if fm == fn {
		goto bh
	}
	C = 0
	I = t
	c4 = -2147483647
	c5 = b + 96 | 4
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	fo = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[34])))
	if D == 0 {
		de = C
		df = I
		goto bj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c6 + 1
bk:
	at = m.Env.PyObject_Vectorcall(m, I, c5, c4, D)
	a = m.M
	if C == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	if at != 0 {
		goto bl
	}
	dd = 0
	de = dd
	df = dd
bj:
	h = de
	i = f
	n = d
	j = df
	k = 856
	l = e
	goto a
bg:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bm
	}
	fj = m.G8
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cY, fk)
	a = m.M
	if fl == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cZ = Fn509(m, aX)
	a = m.M
	if cZ == 0 {
		goto R
	}
	t = cZ
	goto ah
bh:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c0 + 1
bn:
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c1 + 1
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	C = aZ
	I = aY
	c4 = 2
	c5 = b + 96
	goto bi
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		p = f
		q = O
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		p = f
		q = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = f
	q = O
	goto g
}
func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, dm, b, a0, a1, ar, as, a2, at, a3, au, a4, dn, do, a5, dp int32
	var T, a6, av, a7, U, a8, aw, dq, V, dr, ds, dt, W, a9, ba, X int32
	var bb, bc, Y, bd, ax, ay, az, be, du, Z, bf, aA, aa, bg, E, d int32
	var dv, n, dw, dx, dy, z, dz, bh, bi, bj, dA, dB, dC, ab, bk, bl int32
	var ac, bm, bn, bo, bp, bq, dD, aB, br, dE, dF, dG, dH, dI, dJ, bs int32
	var bt, bu, dK, ad, dL, h, bv, bw, dM, dN, dO, bx, by, bz, dP, dQ int32
	var dR, bA, i, dS, dT, ae, F, bB, bC, bD, bE, dU, bF, aC, dV, bG int32
	var G, bH, v, H, bI, bJ, j, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var dW, dX, f, bT, aD, bU, bV, bW, bX, dY, aE, dZ, I, bY, bZ, d0 int32
	var d1, d2, b0, c, J, d3, b1, d4, d5, aF, b2, d6, aG, b3, aH, o int32
	var d7, d8, d9, ea, eb, af, b4, b5, ec, b6, ed, ag, aI, b7, b8, b9 int32
	var ca, cb, K, cc, aJ, aK, aL, ee, ef, aM, cd, eg, aN, ce, eh, aO int32
	var cf, aP, p, ei, ej, ek, el, em, ah, cg, ch, en, eo, ep, eq, er int32
	var ci, es, et, eu, ev, ew, cj, ex, ey, ez, eA, q, eB, eC, eD, eE int32
	var eF, ai, ck, cl, aQ, aR, s, cm, cn, co, eG, eH, aS, e, cp, cq int32
	var cr, cs, eI, aT, eJ, L, ct, cu, eK, eL, eM, cv, A, eN, eO, aj int32
	var cw, cx, cy, cz, cA, cB, t, cC, cD, cE, cF, cG, cH, cI, u, cJ int32
	var eP, aU, aV, ak, cK, k, eQ, eR, B, w, cL, cM, cN, cO, eS, eT int32
	var cP, eU, aW, eV, cQ, cR, cS, N, x, O, cT, l, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, eW, eX, c3, c4, aX, c5, c6, c7, r, c8, aY int32
	var aZ, c9, da, C, y, D, db, dc, al, am, dd, de, an, df, g, ao int32
	var dg, dh, ap, di, dj, aq, dk, dl, P int32
	var eY, eZ int64
	var e0, e1, Q, R float64
	_, _, _ = dt, dz, dC
	S = 0
	dm = m.G0
	b = dm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eZ
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == S {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto n
	}
	if ar == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 64546
	dz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bh = z + 7019
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto ak
	}
	bi = 3
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto am
	}
	bj = z + 26280
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dA = m.G26
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, z+98397, b)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	bo = m.G1
	Fn1690(m, bo+64529, 73, bo+2980)
	a = m.M
	P = 0
j:
	m.G0 = b + 96
	return P
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < di {
		goto r
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dj
	if dj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		P = g
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dk {
		P = g
		goto j
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dl
	if dl != 0 {
		P = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	P = g
	goto j
k:
	df = m.G1
	Fn1690(m, df+64529, an, df+2980)
	a = m.M
	g = 0
	goto b
E:
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		an = am
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	if de != 0 {
		an = am
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	an = am
	goto k
h:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if C == 0 {
		an = D
		goto k
	}
	al = C
	am = D
	goto E
ao:
	C = 0
	y = k
	D = 87
	goto h
ap:
	aY = 87
	aZ = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c9 <= 1073741823 {
		goto aq
	}
	C = aZ
	y = B
	D = aY
	goto h
c:
	c8 = m.G1
	Fn1690(m, c8+64529, r, c8+2980)
	a = m.M
	g = 0
	goto b
G:
	if bq != 0 {
		goto ar
	}
	dD = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[37])))
	br = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < br {
		g = aB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = br + 1
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[37])))
	g = dF
	goto b
as:
	bp = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto G
	}
	r = 83
	goto c
l:
	dv = m.G33
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dv == n {
		goto H
	}
	dw = m.G34
	if n == dw {
		goto H
	}
	dx = m.G5
	if n != dx {
		goto as
	}
H:
	dy = m.G33
	bq = base.B2i32(n == dy)
	goto G
A:
	switch l2 + -1 {
	case 0:
		ax = 0
		ay = S
		goto I
	case 1:
		bc = S
		goto J
	case 2:
		goto at
	default:
		goto ah
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto i
B:
	dn = m.G1
	do = Fn1737(m, l3, l1+l2<<2, b+64, b+80, l2, ar, dn+64546)
	a = m.M
	if do < 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 != 0 {
		av = a5
		goto au
	}
	dp = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[38])))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a6 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	av = T
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 != 0 {
		aw = a7
		goto aw
	}
	U = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a8 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aw = U
aw:
	if l2 != 0 {
		E = av
		d = aw
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dq != 0 {
		E = av
		d = aw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 64546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 99017
	dr = m.G26
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, V+98397, b+32)
	a = m.M
	goto n
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	goto B
D:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	goto C
ag:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a2 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	goto D
I:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	if ax != 0 {
		aA = ax
		goto aC
	}
	du = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38])))
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aA = Z
aC:
	if ay != 0 {
		E = aA
		d = ay
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	E = aA
	d = aa
	goto l
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	ax = Y
	ay = bc
	goto I
at:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bb + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	bc = X
	goto J
ai:
	bh = z + 7679
	goto aj
ak:
	bi = 1
	goto al
am:
	bj = z + 99017
	goto an
ar:
	dG = m.G33
	if d == dG {
		goto K
	}
	dH = m.G34
	if d == dH {
		goto K
	}
	dI = m.G5
	if d != dI {
		goto aH
	}
K:
	dJ = m.G33
	bt = base.B2i32(d == dJ)
aI:
	bu = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[39])))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
	dL = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ad, dL)
	a = m.M
	if bt != 0 {
		goto aJ
	}
	if h == 0 {
		goto aK
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		k = h
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
	k = h
L:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eR = m.G32
	if eQ != eR {
		goto aL
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cL + 1
aM:
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cM + 1
aN:
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	eS = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	eT = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[41])))
	if cP == 0 {
		goto ap
	}
	cR = 2
	cS = b + 64
	N = B
	x = cP
	O = w
aO:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cT + 1
aP:
	l = m.Env.PyObject_Vectorcall(m, N, cS, cR, x)
	a = m.M
	if O == 0 {
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto N
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto O
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	c0 = 87
	if l == 0 {
		r = c0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c1 + 1
aQ:
	c2 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c3 = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto t
	}
	aX = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		c6 = aX
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto t
	}
	c6 = c5
aR:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if c3 != 0 {
		g = c3
		goto b
	}
	r = c0
	goto c
aH:
	bs = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bs {
		bt = bs
		goto aI
	}
	r = 86
	goto c
aJ:
	if h == 0 {
		goto aS
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		i = h
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
	i = h
P:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dT = m.G32
	if dS != dT {
		goto aT
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bB + 1
aU:
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dU = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[44])))
	if bF == 0 {
		goto aW
	}
	G = ae
	bH = b + 64
	v = bF
	H = F
	bI = 2
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ + 1
aY:
	j = m.Env.PyObject_Vectorcall(m, G, bH, bI, v)
	a = m.M
	if H == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if j != 0 {
		goto aZ
	}
	bQ = m.G1
	Fn1690(m, bQ+64529, 91, bQ+2980)
	a = m.M
	g = 0
	goto b
aK:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto T
	}
	dM = m.G8
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bw, dN)
	a = m.M
	if dO != 0 {
		goto a0
	}
	r = 87
	goto c
T:
	bx = Fn1696(m, ad)
	a = m.M
	if bx != 0 {
		k = bx
		goto L
	}
	r = 87
	goto c
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aS:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto U
	}
	dP = m.G8
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bz, dQ)
	a = m.M
	if dR != 0 {
		goto a1
	}
	r = 91
	goto c
U:
	bA = Fn1696(m, ad)
	a = m.M
	if bA != 0 {
		i = bA
		goto P
	}
	r = 91
	goto c
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
V:
	if 1073741823 < aU {
		g = ak
		goto b
	}
	cK = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cK
	if cK != 0 {
		g = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	g = ak
	goto b
d:
	cJ = m.G1
	Fn1690(m, cJ+64529, u, cJ+2980)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = eP
	aV = f
	ak = 0
	goto V
v:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = m.G12
	if J != d3 {
		goto a2
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G12
	if b1 != d4 {
		goto a3
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(e0, e1) != 0 {
		goto e
	}
	e = 1
a:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if e != 0 {
		goto a4
	}
	t = f
w:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		g = t
		goto b
	}
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	aU = cD
	aV = t
	ak = t
	goto V
a5:
	al = i
	am = 91
	goto E
aW:
	C = ae
	y = F
	D = 91
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	dV = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[44])))
	if bG == aC {
		goto a5
	}
	G = i
	bH = b + 68
	v = bG
	H = aC
	bI = -2147483647
	goto aX
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bR + 1
a6:
	bS = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	f = m.Env.PyObject_VectorcallMethod(m, dX, b+64, int32(-2147483646), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto x
	}
	aD = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		bV = aD
		goto a7
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU
a7:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if f == 0 {
		r = 91
		goto c
	}
	bX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[39])))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[45])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aE, dZ)
	a = m.M
	if I == 0 {
		goto a8
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		c = I
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bY + 1
	c = I
	goto v
a8:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto X
	}
	d0 = m.G8
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d1)
	a = m.M
	if d2 != 0 {
		goto a9
	}
	u = 92
	goto d
X:
	b0 = Fn1696(m, aE)
	a = m.M
	if b0 != 0 {
		c = b0
		goto v
	}
	u = 92
	goto d
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Y:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	u = cI
	goto d
y:
	e = base.B2i32(aS != 0)
	goto a
e:
	e = 0
	goto a
ba:
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = eG - eH
	goto y
m:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm <= 1073741823 {
		goto bb
	}
	u = 92
	goto d
f:
	if 0 <= s {
		e = s
		goto a
	}
	goto m
z:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	s = aQ
	goto f
g:
	q = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if q == 0 {
		goto m
	}
	eB = m.G33
	if q == eB {
		goto Z
	}
	eC = m.G34
	if q == eC {
		goto Z
	}
	eD = m.G5
	if q != eD {
		goto bc
	}
Z:
	eE = m.G33
	ai = base.B2i32(q == eE)
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		s = ai
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		s = ai
		goto f
	}
	aQ = ai
	aR = q
	goto z
a2:
	ec = m.G11
	if J != ec {
		goto be
	}
	if d == c {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = m.G11
	if b6 != ed {
		goto bf
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag != aI {
		goto bg
	}
	K = int32(uint32(ag) >> 3)
bh:
	if K != 0 {
		goto bi
	}
	e = 0
	goto a
a3:
	d5 = m.G11
	if b1 != d5 {
		goto g
	}
	Q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aF) {
		goto bj
	}
	b2 = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(Q, base.F64_convert_i32_s(d6*(b2-aF&3))) != 0 {
		goto e
	}
	e = b2
	goto a
bj:
	aG = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(Q)<<1) {
		e = aG
		goto a
	}
	b3 = aF & 3
	if base.F64_ge(Q, float64(0)) == 0 {
		goto bk
	}
	aH = 1
	if uint32(aH) < uint32(b3) {
		e = aH
		goto a
	}
	if base.F64_lt(Q, float64(1.073741824e+09)) != 0 {
		e = aH
		goto a
	}
bl:
	o = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if o == 0 {
		goto m
	}
	d7 = m.G33
	if o == d7 {
		goto aa
	}
	d8 = m.G34
	if o == d8 {
		goto aa
	}
	d9 = m.G5
	if o != d9 {
		goto bm
	}
aa:
	ea = m.G33
	af = base.B2i32(o == ea)
bn:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		s = af
		goto f
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 == 0 {
		aQ = af
		aR = o
		goto z
	}
	s = af
	goto f
bk:
	if b3 == 0 {
		e = aG
		goto a
	}
	if base.F64_gt(Q, float64(-1.073741824e+09)) != 0 {
		e = aG
		goto a
	}
	goto bl
bm:
	eb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	af = eb
	goto bn
be:
	en = m.G15
	if J != en {
		goto bo
	}
	if d == c {
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G15
	if eo != ep {
		goto g
	}
	eq = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(eq == 0)
	goto a
bf:
	eg = m.G12
	if b6 != eg {
		goto g
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aN) {
		goto bp
	}
	ce = 1
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(R, base.F64_convert_i32_s(eh*(ce-aN&3))) != 0 {
		e = ce
		goto a
	}
	goto e
bg:
	b7 = 3
	b8 = ag & b7
	if b8 != aI&b7 {
		e = 1
		goto a
	}
	b9 = 1
	ca = 3
	cb = int32(uint32(ag) >> (uint(ca) % 32))
	if base.B2i32(cb-int32(uint32(aI)>>(uint(ca)%32)) != 0)&base.B2i32(b8 != b9) != 0 {
		e = b9
		goto a
	}
	K = cb
	goto bh
bi:
	if K == 1 {
		goto ba
	}
	cc = K<<2 + 8
	aJ = d + cc
	aK = K
	aL = c + cc
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = ee - ef
	if uint32(aK) < 2 {
		aS = aM
		goto y
	}
	cd = -4
	if aM == 0 {
		aJ = aJ + cd
		aK = aK + -1
		aL = aL + cd
		goto bq
	}
	aS = aM
	goto y
bp:
	aO = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(R)<<1) {
		e = aO
		goto a
	}
	cf = aN & 3
	if base.F64_ge(R, float64(0)) == 0 {
		goto br
	}
	aP = 1
	if uint32(aP) < uint32(cf) {
		e = aP
		goto a
	}
	if base.F64_lt(R, float64(1.073741824e+09)) != 0 {
		e = aP
		goto a
	}
bs:
	p = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if p == 0 {
		goto m
	}
	ei = m.G33
	if p == ei {
		goto ab
	}
	ej = m.G34
	if p == ej {
		goto ab
	}
	ek = m.G5
	if p != ek {
		goto bt
	}
ab:
	el = m.G33
	ah = base.B2i32(p == el)
bu:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		s = ah
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch == 0 {
		aQ = ah
		aR = p
		goto z
	}
	s = ah
	goto f
br:
	if cf == 0 {
		e = aO
		goto a
	}
	if base.F64_gt(R, float64(-1.073741824e+09)) != 0 {
		e = aO
		goto a
	}
	goto bs
bt:
	em = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	ah = em
	goto bu
bo:
	er = m.G17
	if J != er {
		goto bv
	}
	if d == c {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = m.G17
	if ci != es {
		goto bw
	}
	et = Fn1746(m, d, c)
	a = m.M
	e = et
	goto a
bv:
	ew = m.G25
	if J != ew {
		goto g
	}
	if d == c {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G25
	if cj != ex {
		goto bx
	}
	ey = Fn1748(m, d, c)
	a = m.M
	e = ey
	goto a
bw:
	eu = m.G25
	if ci != eu {
		goto g
	}
	ev = Fn1747(m, d, c)
	a = m.M
	e = ev
	goto a
bx:
	ez = m.G17
	if cj != ez {
		goto g
	}
	eA = Fn1749(m, d, c)
	a = m.M
	e = eA
	goto a
bc:
	eF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	ai = eF
	goto bd
bb:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	co = 92
	if cn != 0 {
		u = co
		goto d
	}
	cH = c
	cI = co
	goto Y
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if cE <= 1073741823 {
		goto by
	}
	u = 93
	goto d
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cr + 1
bz:
	cs = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[39])))
	aT = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[45])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aT, eJ)
	a = m.M
	if L == 0 {
		goto bA
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		A = L
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ct + 1
	A = L
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aj = m.Env.PyObject_VectorcallMethod(m, eO, b+64, int32(-2147483645), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	if aj != 0 {
		goto bB
	}
	u = 93
	goto d
bA:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bC
	}
	eK = m.G8
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cu, eL)
	a = m.M
	if eM == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cv = Fn1696(m, aT)
	a = m.M
	if cv == 0 {
		goto ac
	}
	A = cv
	goto ad
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		t = aj
		goto w
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		t = aj
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = aj
	goto w
by:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	cG = 93
	if cF != 0 {
		u = cG
		goto d
	}
	cH = f
	cI = cG
	goto Y
aL:
	eU = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	eV = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[41])))
	if cQ == aW {
		goto ao
	}
	cR = -2147483647
	cS = b + 68
	N = k
	x = cQ
	O = aW
	goto aO
aq:
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da != 0 {
		C = aZ
		y = B
		D = aY
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	C = aZ
	y = B
	D = aY
	goto h
}
func Fn3399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, eF, b, eG, bj, bk, bQ, eH, eI, w, aL, eJ, eK, eL, aM, bR int32
	var q, bS, bT, eM, bl, eN, aa, bU, aN, eO, eP, eQ, bV, bW, bX, eR int32
	var eS, eT, bY, r, eU, eV, bm, bn, bZ, b0, b1, b2, J, ab, b3, b4 int32
	var l, b5, b6, b7, b8, b9, ca, cb, cc, eW, bo, cd, eX, eY, ac, ce int32
	var eZ, bp, e0, ad, cf, cg, e1, e2, e3, ch, s, e4, e5, bq, br, ci int32
	var cj, ck, cl, K, ae, cm, cn, n, co, cp, cq, cr, cs, e6, e7, ct int32
	var cu, cv, cw, aO, cx, e8, cy, e9, bs, aP, aQ, aR, cz, aS, g, af int32
	var cA, c, k, e, f, fa, fb, cB, fc, bt, cC, bu, cD, cE, bv, bw int32
	var cF, cG, fd, fe, ff, bx, cH, cI, fg, cJ, fh, cK, fi, fj, fk, fl int32
	var cL, fm, fn, fo, cM, cN, by, i, o, cO, fp, fq, cP, cQ, aT, cR int32
	var fr, cS, bz, cT, cU, ag, fs, ft, fu, fv, cV, cW, fw, fx, fy, aU int32
	var cX, bA, cY, bB, cZ, c0, ah, ai, c1, c2, p, c3, c4, fz, bC, t int32
	var aj, fA, fB, c5, c6, c7, c8, c9, d, j, da, db, dc, dd, fC, de int32
	var fD, fE, fF, fG, ak, bD, df, dg, fH, dh, fI, fJ, fK, fL, fM, di int32
	var fN, dj, fO, al, dk, fP, dl, dm, fQ, fR, L, bE, dn, do, dp, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, dq, dr, f3, N, am, ds int32
	var dt, f4, du, f5, f6, f7, an, bF, dv, dw, f8, dx, f9, ga, gb, gc int32
	var gd, dy, ge, dz, gf, ao, dA, gg, dB, dC, gh, gi, dD, bG, gj, dE int32
	var dF, gk, gl, gm, gn, gp, gq, gr, gs, dG, dH, gt, h, dI, dJ, gu int32
	var gv, O, gw, ap, bH, dK, bI, dL, dM, dN, dO, aq, dP, dQ, bJ, bK int32
	var bL, gx, gy, bM, dR, bN, gz, dS, gA, gB, ar, dT, aV, dU, gC, dV int32
	var gD, dW, gE, dX, gF, gG, as, at, au, dY, dZ, d0, d1, d2, d3, gH int32
	var d4, d5, gI, gJ, gK, P, u, Q, R, S, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, av, aw, ax, ay, az, aA, aB, aC, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, ef, eg, x, y, z, A, B, C, D, E, F int32
	var eh, ei, ej, ek, el, em, aD, aE, aF, aG, aH, aI, en, eo, bO, a6 int32
	var a7, a8, a9, ba, bb, ep, T, U, V, W, X, Y, bc, bd, be, bf int32
	var bg, bh, eq, er, G, Z, v, H, I, es, et, eu, ev, ew, ex, bi int32
	var ey, ez, eA, aJ, aK int32
	var gL, gM, gN, eB, eC, gO, gP, eD, eE int64
	var gQ, gR, gS float64
	_, _, _, _, _ = eL, eQ, fv, fy, gK
	bP = 0
	eF = m.G0
	b = eF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	eG = m.G1
	gL = *(*int64)(unsafe.Add(a, uint32(eG)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	if l3 == bP {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto b
	}
	if bj == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 20549
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 99017
	eO = m.G26
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aN+98397, b+48)
	a = m.M
b:
	eA = m.G1
	Fn3282(m, eA+20537, 193, eA+1950)
	a = m.M
	aJ = b
	aK = 0
g:
	m.G0 = aJ + 112
	return aK
h:
	if I == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if bi == 0 {
		aJ = v
		aK = H
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ey {
		aJ = v
		aK = H
		goto g
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ez
	if ez != 0 {
		aJ = v
		aK = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aJ = v
	aK = H
	goto g
J:
	eq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eq {
		G = bc
		Z = bd
		v = be
		H = bg
		I = bh
		goto h
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = er
	if er != 0 {
		G = bc
		Z = bd
		v = be
		H = bg
		I = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	G = bc
	Z = bd
	v = be
	H = bg
	I = bh
	goto h
d:
	if W == 0 {
		G = T
		Z = U
		v = V
		H = X
		I = Y
		goto h
	}
	bc = T
	bd = U
	be = V
	bf = W
	bg = X
	bh = Y
	goto J
i:
	ep = m.G1
	Fn3282(m, ep+20537, ba, ep+1950)
	a = m.M
	T = a6
	U = a7
	V = a8
	W = a9
	X = 0
	Y = bb
	goto d
K:
	bO = 0
	a6 = bO
	a7 = q
	a8 = b
	a9 = bO
	ba = 195
	bb = bO
	goto i
r:
	eU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eV = m.G32
	if eU == eV {
		goto am
	}
	J = 0
	ab = r
	b3 = b + 108
	b4 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	l = Fn3280(m, ab, b3, b4)
	a = m.M
	if J == 0 {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	b9 = 0
	if l != 0 {
		goto ao
	}
	ca = 0
	a6 = ca
	a7 = q
	a8 = b
	a9 = ca
	ba = 195
	bb = b9
	goto i
ap:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aq
	}
	eR = m.G8
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, bX, eS)
	a = m.M
	if eT == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bY = Fn3285(m, bl)
	a = m.M
	if bY == 0 {
		goto K
	}
	r = bY
	goto r
ar:
	if w == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
t:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bS + 1
as:
	bT = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[48])))
	bl = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[49])))
	eN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eM, bl, eN)
	a = m.M
	if aa == 0 {
		goto ap
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		r = aa
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU + 1
	r = aa
	goto r
G:
	if l2 != 1 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	q = aM
	goto t
H:
	eH = m.G1
	eI = Fn3370(m, l3, l1+l2<<2, b+104, b+100, l2, bj, eH+20549)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eI < 0 {
		goto ar
	}
	if l2 != 0 {
		q = w
		goto t
	}
	if w != 0 {
		q = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 20549
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL + 99017
	eJ = m.G26
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, aL+98397, b+80)
	a = m.M
	goto b
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto H
am:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
av:
	b0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b0 + 1
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	J = bn
	ab = bm
	b3 = b + 104
	b4 = 2
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	eW = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[50])))
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cd {
		ac = bo
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd + 1
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[50])))
	ac = eY
ax:
	ce = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[48])))
	bp = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[51])))
	e0 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, bp, e0)
	a = m.M
	if ad == 0 {
		goto ay
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		s = ad
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	s = ad
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e5 = m.G32
	if e4 == e5 {
		goto az
	}
	K = 0
	ae = s
	cm = b + 108
	cn = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	n = Fn3280(m, ae, cm, cn)
	a = m.M
	if K == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	if n != 0 {
		goto aB
	}
	en = 198
	eo = 0
aC:
	a6 = 0
	a7 = l
	a8 = b
	a9 = ac
	ba = en
	bb = eo
	goto i
Q:
	en = 198
	eo = b9
	goto aC
ay:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aD
	}
	e1 = m.G8
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cg, e2)
	a = m.M
	if e3 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	ch = Fn3285(m, bp)
	a = m.M
	if ch == 0 {
		goto Q
	}
	s = ch
	goto O
az:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cj {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cj + 1
aF:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	K = br
	ae = bq
	cm = b + 104
	cn = 2
	goto aA
aB:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G22
	if cs == e6 {
		goto aG
	}
	e7 = m.G16
	if cs != e7 {
		goto aH
	}
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if ct <= 1073741823 {
		goto aI
	}
	aS = 0
	g = n
	af = 0
v:
	cA = 0
	c = ac
	k = aS
	e = cA
	f = cA
a:
	if af != 0 {
		goto aJ
	}
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G22
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fa != fb {
		goto aK
	}
	if cB <= k {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fc+k<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cC < 1073741824 {
		cE = cC
		bv = bt
		goto S
	}
	bw = bt
T:
	i = bw
	o = k + 1
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G16
	if cO == fp {
		goto aM
	}
	fq = m.G22
	if cO != fq {
		goto aN
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cP != 2 {
		ag = cP
		goto U
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cR {
		cS = cQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cR + 1
	fr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cS = fr
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cT <= 1073741823 {
		bB = bz
		cZ = cT
		c0 = aT
		goto V
	}
	ah = bz
	ai = aT
W:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		d = ah
		j = ai
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 == 0 {
		c7 = ah
		c8 = i
		c9 = ai
		goto X
	}
	d = ah
	j = ai
k:
	if e == 0 {
		goto w
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto w
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	fC = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[52])))
	if d == de {
		goto y
	}
	fD = m.G5
	if d == fD {
		goto aP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = m.G15
	if fE != fF {
		goto aQ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fG != 1 {
		goto Y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = ak & 32
	df = int32(uint32(ak)>>2) & 7
	if df == 1 {
		goto aR
	}
	if df != 2 {
		goto aS
	}
	if bD == 0 {
		goto aT
	}
	if ak&64 != 0 {
		goto aU
	}
	dg = 28
aV:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(d+dg))))
	al = fH
l:
	if al == 40 {
		goto y
	}
Y:
	f4 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[53])))
	if d == du {
		goto z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = m.G15
	if f5 != f6 {
		goto aW
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f7 != 1 {
		k = o
		e = j
		f = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = an & 32
	dv = int32(uint32(an)>>2) & 7
	if dv == 1 {
		goto aX
	}
	if dv != 2 {
		goto aY
	}
	if bF == 0 {
		goto aZ
	}
	if an&64 != 0 {
		goto a0
	}
	dw = 28
a1:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+dw))))
	ao = f8
m:
	if ao != 41 {
		k = o
		e = j
		f = d
		goto a
	}
z:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G11
	gi = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[54])))
	if dC != gh {
		goto a2
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG&1 == 0 {
		goto a3
	}
	gj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = gj
e:
	if h != 0 {
		goto a4
	}
	as = c
	at = 202
	au = 0
n:
	dY = 0
	av = as
	aw = dY
	ax = at
	ay = j
	az = d
	aA = dY
	aB = g
	aC = au
A:
	if aB == 0 {
		x = av
		y = aw
		z = b
		A = ax
		B = ay
		C = az
		D = l
		E = aA
		F = aC
		goto B
	}
	aW = av
	aX = aw
	aY = b
	aZ = ax
	a0 = ay
	a1 = az
	a2 = l
	a3 = aA
	a4 = aB
	a5 = aC
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ef {
		x = aW
		y = aX
		z = aY
		A = aZ
		B = a0
		C = a1
		D = a2
		E = a3
		F = a5
		goto B
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eg
	if eg != 0 {
		x = aW
		y = aX
		z = aY
		A = aZ
		B = a0
		C = a1
		D = a2
		E = a3
		F = a5
		goto B
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	x = aW
	y = aX
	z = aY
	A = aZ
	B = a0
	C = a1
	D = a2
	E = a3
	F = a5
B:
	if E == 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eh {
		goto C
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ei
	if ei != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ej {
		goto D
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ek
	if ek != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if F == 0 {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aD = x
	aE = z
	aF = A
	aG = B
	aH = C
	aI = D
o:
	a6 = aH
	a7 = aI
	a8 = aE
	a9 = aD
	ba = aF
	bb = aG
	goto i
Z:
	av = d8
	aw = d9
	ax = ea
	ay = eb
	az = ec
	aA = ed
	aB = ee
	aC = 0
	goto A
c:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aa
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	d8 = P
	d9 = 0
	ea = 198
	eb = Q
	ec = R
	ed = 0
	ee = S
	goto Z
ab:
	if 1073741823 < bs {
		aS = aP
		g = aQ
		af = aR
		goto v
	}
	cz = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		aS = aP
		g = aQ
		af = aR
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = aP
	g = aQ
	af = aR
	goto v
aH:
	cw = 0
	aO = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aO != 0 {
		goto a6
	}
	cx = 0
	P = ac
	u = n
	Q = cw
	R = cx
	S = cx
	goto c
aI:
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	cv = 0
	bs = cu
	aP = cv
	aQ = n
	aR = cv
	goto ab
a6:
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	if cy == 0 {
		P = ac
		u = n
		Q = cw
		R = 0
		S = aO
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bs = e9
	aP = -1
	aQ = aO
	aR = cy
	goto ab
ac:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	d2 = 198
	d3 = 0
	gH = Fn3383(m)
	a = m.M
	if gH != 0 {
		d8 = c
		d9 = d3
		ea = d2
		eb = e
		ec = f
		ed = t
		ee = g
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dZ
	d4 = m.G1
	if t != 0 {
		goto a7
	}
	d5 = 26280
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4 + d5
	gI = m.G39
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, d4+49410, b+32)
	a = m.M
	av = c
	aw = d3
	ax = d2
	ay = e
	az = f
	aA = t
	aB = g
	aC = 0
	goto A
a9:
	gC = m.G34
	dV = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dV {
		goto ba
	}
	gD = m.G34
	*(*int32)(unsafe.Add(a, uint32(gD))) = dV + 1
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	gE = m.G34
	if dW <= 1073741823 {
		goto bb
	}
	T = d
	U = l
	V = b
	W = h
	X = gE
	Y = j
	goto d
j:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto ae
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	fg = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[50])))
	fh = m.G33
	if c != cJ {
		goto bc
	}
	T = f
	U = l
	V = b
	W = c
	X = fh
	Y = e
	goto d
aJ:
	cF = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cF != 0 {
		i = cF
		o = k
		goto aL
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto j
	}
	fd = m.G37
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = Fn3304(m, cG, fe)
	a = m.M
	if ff != 0 {
		goto bd
	}
	bx = 0
	aW = c
	aX = bx
	aY = b
	aZ = 198
	a0 = e
	a1 = f
	a2 = l
	a3 = bx
	a4 = g
	a5 = bx
	goto a5
S:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cE + 1
	bw = bv
	goto T
aK:
	if cB <= k {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+16+k<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cD {
		bw = bu
		goto T
	}
	cE = cD
	bv = bu
	goto S
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = m.G11
	if cK != fi {
		goto be
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	fk = m.G34
	fl = m.G33
	if fj&1 != 0 {
		goto bf
	}
	cL = fk
bg:
	by = cL
af:
	bc = f
	bd = l
	be = b
	bf = c
	bg = by
	bh = e
	goto J
bh:
	aD = c
	aE = b
	aF = 205
	aG = e
	aH = f
	aI = l
	goto o
be:
	fm = m.G12
	if cK != fm {
		goto bi
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fn = m.G34
	fo = m.G33
	if base.F64_eq(gQ, float64(0)) != 0 {
		goto bj
	}
	cM = fn
bk:
	by = cM
	goto af
bf:
	cL = fl
	goto bg
bi:
	cN = m.Env.PyObject_RichCompare(m, c, cJ, int32(2))
	a = m.M
	if cN == 0 {
		goto bh
	}
	by = cN
	goto af
bj:
	cM = fo
	goto bk
X:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	d = c7
	j = c9
	goto k
aN:
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == 0 {
		P = c
		u = i
		Q = e
		R = f
		S = g
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	fz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	t = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if t != 0 {
		goto bl
	}
	dZ = 0
	goto ac
V:
	*(*int32)(unsafe.Add(a, uint32(bB))) = cZ + 1
	ah = bB
	ai = c0
	goto W
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cX + 1
bn:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= cY {
		ah = bA
		ai = aU
		goto W
	}
	bB = bA
	cZ = cY
	c0 = aU
	goto V
U:
	if ag < 3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fs = m.G1
	ft = m.G39
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+98481, b)
	a = m.M
	P = c
	u = i
	Q = e
	R = f
	S = g
	goto c
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cU == 2 {
		goto bm
	}
	ag = cU
	goto U
bo:
	if ag < 0 {
		P = c
		u = i
		Q = e
		R = f
		S = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	cV = m.G1
	if ag == 1 {
		goto bp
	}
	cW = 26280
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV + cW
	fw = m.G39
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cV+49410, b+16)
	a = m.M
	P = c
	u = i
	Q = e
	R = f
	S = g
	goto c
bp:
	cW = 99017
	goto bq
bl:
	aj = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aj == 0 {
		dZ = 1
		goto ac
	}
	fA = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	fB = Fn3379(m, fA, 2)
	a = m.M
	if !(0 <= fB) {
		av = c
		aw = aj
		ax = 198
		ay = e
		az = f
		aA = t
		aB = g
		aC = p
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		d = aj
		j = t
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		d = aj
		j = t
		goto k
	}
	c7 = aj
	c8 = p
	c9 = t
	goto X
E:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		c = am
		k = o
		e = j
		f = d
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	if dt != 0 {
		c = am
		k = o
		e = j
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = am
	k = o
	e = j
	f = d
	goto a
f:
	if N != 0 {
		am = N
		goto E
	}
	as = c
	at = 200
	au = 0
	goto n
br:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if do != 0 {
		goto bs
	}
	dr = dq
bt:
	f3 = m.Env.PyLong_FromLong(m, dr+1)
	a = m.M
	N = f3
	goto f
aP:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[53])))
	f2 = m.G5
	if f1 != f2 {
		k = o
		e = j
		f = d
		goto a
	}
	goto z
y:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = m.G11
	fR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[54])))
	if dm != fQ {
		goto bu
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE&1 == 0 {
		goto bv
	}
	dn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dn {
		am = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dn + 1
	am = L
	goto E
aQ:
	dk = 0
	fP = m.Env.PyObject_RichCompare(m, d, de, int32(2))
	a = m.M
	dl = Fn3387(m, fP)
	a = m.M
	if dk <= dl {
		goto bw
	}
	as = c
	at = 199
	au = dk
	goto n
aS:
	if bD == 0 {
		goto bx
	}
	if ak&64 != 0 {
		goto by
	}
	di = 28
bz:
	dj = d + di
bA:
	fO = *(*int32)(unsafe.Add(a, uint32(dj)))
	al = fO
	goto l
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	al = fM
	goto l
aR:
	if bD == 0 {
		goto bB
	}
	if ak&64 != 0 {
		goto bC
	}
	dh = 28
bD:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d+dh))))
	al = fI
	goto l
aU:
	dg = 20
	goto aV
bB:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	al = fK
	goto l
bC:
	dh = 20
	goto bD
bx:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dj = fN
	goto bA
by:
	di = 20
	goto bz
bw:
	if dl == 0 {
		goto Y
	}
	goto y
bu:
	fX = m.G12
	if dm != fX {
		goto bE
	}
	gR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fY = m.Env.PyFloat_FromDouble(m, base.F64_add(gR, float64(1)))
	a = m.M
	N = fY
	goto f
bv:
	do = bE & 2
	dp = int32(uint32(bE) >> 3)
	if dp == 1 {
		goto br
	}
	if dp != 2 {
		goto bF
	}
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eB = gM<<30 | gN
	if do != 0 {
		goto bG
	}
	eC = eB
bH:
	fS = m.Env.PyLong_FromLongLong(m, eC+1)
	a = m.M
	N = fS
	goto f
bF:
	fT = m.G11
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	N = fW
	goto f
bG:
	eC = 0 - eB
	goto bH
bE:
	fZ = m.Env.PyNumber_InPlaceAdd(m, c, L)
	a = m.M
	N = fZ
	goto f
bs:
	dr = 0 - dq
	goto bt
aW:
	dA = 0
	gg = m.Env.PyObject_RichCompare(m, d, du, int32(2))
	a = m.M
	dB = Fn3387(m, gg)
	a = m.M
	if dA <= dB {
		goto bI
	}
	as = c
	at = 201
	au = dA
	goto n
aY:
	if bF == 0 {
		goto bJ
	}
	if an&64 != 0 {
		goto bK
	}
	dy = 28
bL:
	dz = d + dy
bM:
	gf = *(*int32)(unsafe.Add(a, uint32(dz)))
	ao = gf
	goto m
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(gc))))
	ao = gd
	goto m
aX:
	if bF == 0 {
		goto bN
	}
	if an&64 != 0 {
		goto bO
	}
	dx = 28
bP:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+dx))))
	ao = f9
	goto m
a0:
	dw = 20
	goto a1
bN:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	ao = gb
	goto m
bO:
	dx = 20
	goto bP
bJ:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dz = ge
	goto bM
bK:
	dy = 20
	goto bL
bI:
	if dB == 0 {
		k = o
		e = j
		f = d
		goto a
	}
	goto z
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dE != 0 {
		goto bR
	}
	dH = dG
bS:
	gt = m.Env.PyLong_FromLong(m, dH+-1)
	a = m.M
	h = gt
	goto e
a2:
	gq = m.G12
	if dC != gq {
		goto bT
	}
	gS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(gS, float64(-1)))
	a = m.M
	h = gr
	goto e
a3:
	dE = bG & 2
	dF = int32(uint32(bG) >> 3)
	if dF == 1 {
		goto bQ
	}
	if dF != 2 {
		goto bU
	}
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eD = gO<<30 | gP
	if dE != 0 {
		goto bV
	}
	eE = eD
bW:
	gk = m.Env.PyLong_FromLongLong(m, eE+-1)
	a = m.M
	h = gk
	goto e
bU:
	gl = m.G11
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	gp = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	h = gp
	goto e
bV:
	eE = 0 - eD
	goto bW
bT:
	gs = m.Env.PyNumber_InPlaceSubtract(m, c, dD)
	a = m.M
	h = gs
	goto e
bR:
	dH = 0 - dG
	goto bS
a4:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	gu = m.G5
	gv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[50])))
	if h == gu {
		goto ai
	}
	gw = m.G5
	if O == gw {
		goto ai
	}
	if h == O {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ap != bH {
		goto bX
	}
	aq = int32(uint32(ap) >> 3)
bY:
	if aq == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	if aq == 1 {
		goto bZ
	}
	dP = aq << 2
	dQ = 8
	bJ = h + dP + dQ
	bK = aq
	bL = O + dP + dQ
b0:
	gx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = gx - gy
	if uint32(bK) < 2 {
		ar = bM
		goto aj
	}
	dR = -4
	if bM == 0 {
		bJ = bJ + dR
		bK = bK + -1
		bL = bL + dR
		goto b0
	}
	ar = bM
aj:
	if ar == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	if ap&2 != 0 {
		goto b1
	}
	dT = ar
b2:
	aV = dT
F:
	dU = int32(uint32(aV) >> 31)
b3:
	if dU == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	goto a9
bZ:
	gA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ar = gA - gB
	goto aj
ai:
	bN = 0
	gz = m.Env.PyObject_RichCompare(m, h, O, bN)
	a = m.M
	dS = Fn3387(m, gz)
	a = m.M
	if bN <= dS {
		dU = dS
		goto b3
	}
	as = h
	at = 203
	au = bN
	goto n
bX:
	dK = 3
	bI = ap & dK
	dL = bH & dK
	if !(uint32(bI) <= uint32(dL)) {
		aV = -1
		goto F
	}
	if !(uint32(dL) <= uint32(bI)) {
		aV = 1
		goto F
	}
	dM = 3
	dN = int32(uint32(ap) >> (uint(dM) % 32))
	dO = (dN - int32(uint32(bH)>>(uint(dM)%32))) * (1 - bI)
	if dO != 0 {
		aV = dO
		goto F
	}
	aq = dN
	goto bY
b1:
	dT = 0 - ar
	goto b2
bb:
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	gF = m.G34
	if dX != 0 {
		T = d
		U = l
		V = b
		W = h
		X = gF
		Y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	gG = m.G34
	T = d
	U = l
	V = b
	W = h
	X = gG
	Y = j
	goto d
a7:
	d5 = 99017
	goto a8
}
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, dI, b, bi, aM, aN, bj, aO, bk, aP, bl, dJ, dK, bm, dL, ah int32
	var bn, aQ, bo, dM, ai, bp, aR, dN, aj, dO, dP, dQ, ak, bq, br, al int32
	var bs, bt, am, bu, aS, aT, aU, bv, dR, an, bw, aV, dS, ao, bx, ap int32
	var L, f, A, dT, dU, S, dV, N, dW, by, bz, bA, dX, dY, dZ, aq int32
	var bB, bC, ar, bD, bE, bF, bG, bH, d0, aW, d1, T, bI, bJ, d2, d3 int32
	var d4, bK, aX, bL, d5, d6, bM, bN, as, bO, d7, aY, at, bP, d8, bQ int32
	var au, bR, bS, U, d9, ea, eb, ec, aZ, bT, bU, bV, ed, ee, ef, V int32
	var bW, W, bX, X, bY, av, g, eg, aw, Y, eh, Z, ei, aa, ej, bZ int32
	var ek, el, b0, b1, B, c, e, em, b2, en, b3, eo, b4, ep, h, b5 int32
	var eq, b6, er, es, a0, et, eu, b7, ev, b8, ew, ex, ey, ez, i, b9 int32
	var ca, O, eA, a1, C, eB, cb, a2, cc, a3, cd, eC, ax, j, k, eD int32
	var eE, ce, d, cf, eF, eG, ay, cg, ch, ci, cj, ck, eH, eI, eJ, a4 int32
	var eK, eL, cl, eM, cm, eN, eO, eP, eQ, P, cn, az, co, cp, cq, cr int32
	var cs, ct, cu, D, aA, cv, eR, E, w, eS, cw, eT, eU, eV, eW, eX int32
	var a5, cx, a6, cy, eY, cz, a7, cA, eZ, e0, a8, aB, e1, a9, e2, ab int32
	var cB, cC, e3, e4, e5, cD, n, e6, e7, ba, bb, cE, cF, cG, cH, cI int32
	var ac, Q, cJ, cK, cL, cM, cN, cO, bc, cP, cQ, bd, cR, cS, be, cT int32
	var cU, x, cV, aC, cW, cX, cY, cZ, ad, c0, c1, bf, bg, c2, c3, c4 int32
	var e8, e9, fa, fb, fc, y, fd, fe, aD, aE, c5, c6, c7, c8, c9, R int32
	var ae, da, bh, db, dc, dd, de, df, o, p, dg, dh, di, aF, F, G int32
	var H, l, I, J, K, aG, dj, dk, aH, dl, dm, aI, dn, do, dp, dq int32
	var dr, q, r, s, t, u, v, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, z, aJ, dC, dD, aK, dE, dF, aL, dG, dH, af int32
	var ff, fg int64
	_, _, _, _, _, _ = dQ, dW, dZ, ec, ef, fc
	ag = 0
	dI = m.G0
	b = dI - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bi = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fg
	if l3 == ag {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto k
	}
	if aM == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 54371
	dW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	by = N + 7019
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 1 {
		goto al
	}
	bz = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	if l2 < 1 {
		goto an
	}
	bA = N + 26280
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	dX = m.G26
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, N+98397, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	bF = m.G1
	Fn3282(m, bF+54359, 452, bF+1950)
	a = m.M
	af = 0
h:
	m.G0 = b + 160
	return af
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		af = z
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		af = z
		goto h
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		af = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	af = z
	goto h
c:
	if q == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto r
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if s == 0 {
		z = r
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		z = r
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		z = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = r
	goto d
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aG == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aH == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if l == 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto w
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	dr = m.G1
	Fn3282(m, dr+54359, I, dr+1950)
	a = m.M
	q = F
	r = 0
	s = G
	t = H
	u = J
	v = K
	goto c
K:
	aF = 0
	F = aF
	G = dg
	H = aF
	l = dh
	I = di
	J = aF
	K = aF
	goto b
a:
	dg = 0
	dh = o
	di = p
	goto K
L:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = m.G32
	if fd == fe {
		goto ap
	}
	c9 = b + 132
	R = 0
	ae = y
	da = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	bh = Fn3280(m, ae, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	if R == 0 {
		goto x
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto x
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto M
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if bh != 0 {
		z = bh
		goto d
	}
	o = dd
	p = 455
	goto a
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d5 = m.G16
	if bL == d5 {
		goto as
	}
	d6 = m.G22
	if bL != d6 {
		goto at
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bM != 3 {
		U = bM
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		aY = bN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = d7
au:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	at = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bP {
		bQ = aY
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bP + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = d8
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	B = as
	c = au
	e = at
e:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	em = m.G5
	if B != em {
		h = B
		goto ax
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b2 + 1
ay:
	en = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < b3 {
		goto O
	}
	eo = m.G5
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = b4
	if b4 != 0 {
		goto O
	}
	ep = m.G5
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
O:
	h = L
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	b5 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	b6 = b + 132
	er = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[58])))
	es = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if er != a0 {
		goto az
	}
	b7 = 24
aA:
	ev = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(ev+b7)))
	if b8 == 0 {
		goto P
	}
	ew = m.G17
	ex = m.T0[b8].(func(*base.Module, int32, int32, int32, int32) int32)(m, ew, b6, -2147483646, 0)
	a = m.M
	i = ex
aB:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	if i != 0 {
		goto aC
	}
	ca = 0
	F = h
	G = ca
	H = ca
	l = b9
	I = 464
	J = c
	K = e
	goto b
Q:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[48])))
	aW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[59])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aW, d1)
	a = m.M
	if T == bG {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	y = T
	goto L
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+87)))
	if dU&4 == A {
		goto Q
	}
	S = 0
	dV = m.Env.PyObject_Size(m, f)
	a = m.M
	switch dV + 1 {
	case 0:
		F = S
		G = S
		H = S
		l = A
		I = 454
		J = S
		K = S
		goto b
	default:
		goto Q
	case 4:
		goto ar
	}
G:
	switch l2 + -1 {
	case 0:
		aS = 0
		aT = ag
		goto R
	case 1:
		bt = ag
		goto S
	case 2:
		goto aF
	default:
		goto ai
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
H:
	dJ = m.G1
	dK = Fn3370(m, l3, l1+l2<<2, b+128, b+112, l2, aM, dJ+54371)
	a = m.M
	if dK < 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bm != 0 {
		aQ = bm
		goto aG
	}
	dL = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[60])))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	aQ = ah
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != 0 {
		aR = bo
		goto aI
	}
	dM = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[61])))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aR = ai
aI:
	if l2 != 0 {
		ap = aQ
		L = aR
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN != 0 {
		ap = aQ
		L = aR
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 54371
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 99017
	dO = m.G26
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aj+98397, b+80)
	a = m.M
	goto k
I:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bl + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	goto H
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	goto I
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	goto J
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	if aS != 0 {
		aV = aS
		goto aO
	}
	dR = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[60])))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	aV = an
aO:
	if aT != 0 {
		ap = aV
		L = aT
		goto i
	}
	dS = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[61])))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = aV
	L = ao
	goto i
S:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	aS = am
	aT = bt
	goto R
aF:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	bt = al
	goto S
aj:
	by = N + 7679
	goto ak
al:
	bz = 1
	goto am
an:
	bA = N + 99017
	goto ao
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	d2 = m.G8
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bJ, d3)
	a = m.M
	if d4 != 0 {
		goto aT
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	o = bK
	p = 455
	goto a
T:
	aX = Fn3285(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	if aX != 0 {
		y = aX
		goto L
	}
	o = 0
	p = 455
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto U
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	c4 = 0
	e8 = Fn3383(m)
	a = m.M
	if e8 != 0 {
		o = c4
		p = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	e9 = m.G1
	fa = m.G39
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+49410, b+64)
	a = m.M
	o = c4
	p = av
	goto a
at:
	av = 459
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g == 0 {
		o = A
		p = av
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	Y = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	eh = m.G1
	if Y != 0 {
		goto aU
	}
	bf = 0
	bg = eh + 26280
	goto y
aV:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
aW:
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
aX:
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		B = V
		c = X
		e = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bY + 1
	B = V
	c = X
	e = W
	goto e
N:
	if U < 4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	d9 = m.G1
	ea = m.G39
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+98481, b+32)
	a = m.M
	o = A
	p = 459
	goto a
as:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bS == 3 {
		goto aV
	}
	U = bS
	goto N
aY:
	aZ = 0
	bT = 459
	if U < aZ {
		o = aZ
		p = bT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	bU = m.G1
	if U == 1 {
		goto aZ
	}
	bV = 26280
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + bV
	ed = m.G39
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, bU+49410, b+48)
	a = m.M
	o = aZ
	p = bT
	goto a
aZ:
	bV = 99017
	goto a0
aU:
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	ei = m.G1
	if Z == 0 {
		bf = 1
		bg = ei + 99017
		goto y
	}
	aa = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	ej = m.G1
	if aa == 0 {
		bf = 2
		bg = ej + 26280
		goto y
	}
	bZ = 0
	ek = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	el = Fn3379(m, ek, 3)
	a = m.M
	if !(bZ <= el) {
		dg = bZ
		dh = g
		di = av
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		B = Y
		c = aa
		e = Z
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 != 0 {
		B = Y
		c = aa
		e = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = Y
	c = aa
	e = Z
	goto e
P:
	ey = m.G17
	ez = m.Env.PyObject_VectorcallDict(m, ey, b6, int32(-2147483646), int32(0))
	a = m.M
	i = ez
	goto aB
az:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+85)))
	if et&8 == 0 {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	b7 = eu
	goto aA
aC:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(O)+92))
	a1 = eA
a1:
	C = *(*int32)(unsafe.Add(a, uint32(a1)))
	if C == 0 {
		goto a2
	}
	eB = m.G5
	if C != eB {
		goto a3
	}
a2:
	cb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cb != 0 {
		a1 = cb
		goto a1
	}
	a2 = 0
	ax = a2
	j = a2
	k = a2
a4:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[62])))
	ce = 0
	d = Fn3277(m, eE, ce, ce)
	a = m.M
	if d != 0 {
		goto a5
	}
	D = 468
V:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	cv = *(*int32)(unsafe.Add(a, uint32(O)+88))
	eR = m.G55
	if cv == aA {
		x = D
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	w = *(*int32)(unsafe.Add(a, uint32(eR)))
	if E == w {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if cw&67108864 == 0 {
		goto a6
	}
	eT = Fn3371(m, E, w)
	a = m.M
	a8 = eT
W:
	if a8 == 0 {
		x = D
		goto f
	}
z:
	aB = m.G1
	Fn3282(m, aB+54359, D, aB+1950)
	a = m.M
	Fn3380(m, O, b+152, b+148, b+156)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[48])))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[59])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a9, e2)
	a = m.M
	if ab == 0 {
		goto a7
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		n = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB + 1
	n = ab
X:
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e7 = m.G32
	if e6 == e7 {
		goto a8
	}
	cI = -2147483647
	ac = n
	Q = 0
	cJ = b + 132
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	cK = Fn3280(m, ac, cJ, cI)
	a = m.M
	if Q == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	if cK == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cT {
		goto ab
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = cU
	if cU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn3376(m, O, j, ax, k)
	a = m.M
	q = h
	r = cK
	s = d
	t = i
	u = c
	v = e
	goto c
a3:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cc + 1
ba:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
bb:
	eC = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	ax = C
	j = a3
	k = eC
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, eG, b+128, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if ay == 0 {
		D = 469
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ck = b + 128 | 4
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[58])))
	eJ = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eI != a4 {
		goto bd
	}
	cl = 24
be:
	eM = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(eM+cl)))
	if cm == 0 {
		goto ae
	}
	eN = m.G15
	eO = m.T0[cm].(func(*base.Module, int32, int32, int32, int32) int32)(m, eN, ck, -2147483645, 0)
	a = m.M
	P = eO
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if P != 0 {
		goto bg
	}
	D = 470
	goto V
ae:
	eP = m.G15
	eQ = m.Env.PyObject_VectorcallDict(m, eP, ck, int32(-2147483645), int32(0))
	a = m.M
	P = eQ
	goto bf
bd:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+85)))
	if eK&8 == 0 {
		goto ae
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	cl = eL
	goto be
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(O)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	if az == co {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = h
	r = P
	s = d
	t = i
	u = c
	v = e
	goto c
f:
	cV = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ax
	if aC == 0 {
		goto E
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cW {
		goto E
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cX
	if cX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ad = 0
	if k == ad {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = h
	G = d
	H = i
	l = ad
	I = x
	J = c
	K = e
	goto b
a6:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < eV {
		goto j
	}
	if -1 < cw {
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if eW&1073741824 == 0 {
		goto j
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if eX&64 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if a5 == 0 {
		goto bh
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if cx < 1 {
		x = D
		goto f
	}
	a6 = a5 + 16
	cy = cx
bi:
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eY == w {
		goto z
	}
	cz = cy + -1
	if cz == 0 {
		x = D
		goto f
	}
	a6 = a6 + 4
	cy = cz
	goto bi
j:
	e0 = m.Env.PyErr_GivenExceptionMatches(m, E, w)
	a = m.M
	a8 = e0
	goto W
bh:
	a7 = E
bj:
	if a7 == 0 {
		goto bk
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cA != w {
		a7 = cA
		goto bj
	}
	goto z
bk:
	eZ = m.G30
	a8 = base.B2i32(w == eZ)
	goto W
B:
	x = 473
	goto f
a7:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bl
	}
	e3 = m.G8
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cC, e4)
	a = m.M
	if e5 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cD = Fn3285(m, a9)
	a = m.M
	if cD == 0 {
		goto B
	}
	n = cD
	goto X
a8:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cE + 1
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	cI = 2
	ac = ba
	Q = bb
	cJ = b + 128
	goto a9
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5 + 1
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	c9 = b + 128
	R = aD
	ae = aE
	da = 2
	goto aq
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fj = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 57959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 99017
	d7 = m.G26
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ak+98397, b)
	a = m.M
b:
	dX = m.G1
	Fn4607(m, dX+57932, 266, dX+1913)
	a = m.M
	ah = 0
g:
	m.G0 = b + 80
	return ah
P:
	bi = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[65])))
	aI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[66])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[67])))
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
	em = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	en = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[68])))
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
	d1 = Fn4873(m, l3, l1+l2<<2, b+56, b+52, l2, aC, d0+57959)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 57959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 99017
	d2 = m.G26
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ai+98397, b+32)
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
	Fn4607(m, dS+57932, ae, dS+1913)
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
	eo = m.G9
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
	eq = Fn4868(m, I, t)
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
	Fn4607(m, ao+57932, 268, ao+1913)
	a = m.M
	Fn4867(m, S, b+76, b+68, b+72)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[65])))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[69])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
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
	ed = m.G8
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bk, ee)
	a = m.M
	if ef == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	aJ = Fn4614(m, aI)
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
	ew = m.G30
	aQ = base.B2i32(t == ew)
	goto Y
aN:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aY
	}
	eA = m.G8
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, b2, eB)
	a = m.M
	if eC == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b3 = Fn4614(m, aR)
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[71])))
	l = m.Env.PyObject_RichCompare(m, u, eI, int32(5))
	a = m.M
	if l == 0 {
		a5 = j
		a6 = u
		a7 = aS
		goto A
	}
	eJ = m.G33
	if l == eJ {
		goto ad
	}
	eK = m.G34
	if l == eK {
		goto ad
	}
	eL = m.G5
	if l != eL {
		goto aZ
	}
ad:
	eM = m.G33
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
	eO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	aq = 0
	ce = 273
	eP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[73])))
	P = Fn4599(m, eP, b+56, 1)
	a = m.M
	if P == aq {
		x = aq
		y = ce
		goto a
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[72])))
	e = Fn4600(m, P, eR)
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
	eS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[65])))
	aU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[66])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[67])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[65])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[66])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[67])))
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
	cZ = Fn4603(m, N, as, ar, cY)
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
	eU = m.G8
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cj, eV)
	a = m.M
	if eW == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	ck = Fn4614(m, aU)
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
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[74])))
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
	L = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[75])))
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
	fa = m.G8
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cN, fb)
	a = m.M
	if fc == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cO = Fn4614(m, aZ)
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
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eZ, b, bX, e0, aL, bY, bh, bZ, bi, b0, e1, e2, bj, b1, bk, b2 int32
	var aM, e3, e4, e5, e6, e7, b3, bl, bm, b4, e8, b5, b6, bn, S, T int32
	var e9, fa, fb, fc, b7, U, aN, b8, e, b9, ca, fd, bo, fe, Z, cb int32
	var cc, ff, fg, fh, cd, s, fi, fj, bp, bq, ce, cf, cg, ch, aa, ci int32
	var cj, V, ck, i, cl, cm, cn, co, br, bs, cp, fk, fl, cq, cr, cs int32
	var aO, fm, ct, fn, bt, aP, aQ, aR, cu, aS, f, ab, bu, j, k, l int32
	var t, fo, fp, cv, fq, bv, cw, bw, cx, cy, bx, by, cz, cA, fr, fs int32
	var ft, ac, cB, cC, cD, cE, cF, cG, cH, cI, fu, D, cJ, fv, cK, fw int32
	var fx, fy, fz, fA, cL, cM, fB, fC, cN, fD, cO, fE, fF, p, cP, cQ int32
	var cR, fG, fH, q, cS, bz, cT, cU, cV, cW, fI, fJ, cX, cY, fK, fL int32
	var cZ, c0, c1, c2, c3, fM, fN, fO, fP, c4, c5, fQ, fR, ad, c6, c7 int32
	var aT, c8, aU, u, c9, da, db, fS, bA, fT, ae, dc, dd, fU, fV, fW int32
	var de, v, fX, fY, bB, bC, df, dg, dh, di, af, dj, dk, W, dl, n int32
	var dm, dn, do, dp, E, ag, dq, fZ, f0, dr, ds, dt, aV, du, f1, dv int32
	var f2, aW, aX, bD, aY, dw, aZ, c, ah, F, g, h, f3, f4, dx, f5 int32
	var bE, dy, bF, dz, bG, dA, bH, dB, dC, f6, f7, f8, dD, dE, dF, dG int32
	var d, dH, f9, ga, dI, dJ, a0, dK, gb, dL, bI, dM, dN, ai, gc, gd int32
	var ge, gf, bJ, dO, dP, gg, gh, gi, a1, dQ, bK, dR, dS, bL, dT, aj int32
	var ak, dU, dV, o, dW, dX, gj, bM, G, al, dY, gk, gl, dZ, d0, d1 int32
	var d2, d3, H, X, d4, d5, d6, d7, gm, a2, d8, d9, ea, gn, eb, ec int32
	var gp, gq, gr, am, an, ao, ap, aq, ed, ee, ef, eg, eh, ei, ej, ek int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, ar, as, at, au, av, aw, ax, ay int32
	var az, a3, a4, a5, a6, a7, a8, a9, ba, bb, el, em, I, J, K, L int32
	var N, O, P, Q, en, eo, aA, ep, eq, er, aB, aC, aD, aE, es, et int32
	var eu, ev, ew, ex, ey, bV, w, x, y, Y, z, R, aF, A, B, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bW, aG int32
	var aH, eO, eP, C, r, bc, eQ, eR, bd, eS, eT, aI, be, gs, gt, gu int32
	var bf, eU, eV, bg, eW, eX, eY, aJ, aK int32
	var gv int64
	_, _, _, _, _, _ = e5, fz, gf, gi, gr, gu
	eZ = m.G0
	b = eZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bX = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e0
	gv = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	if l3 == 0 {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto c
	}
	if aL == 0 {
		goto M
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto N
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM + 69457
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM + 26280
	e3 = m.G26
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aM+98397, b+64)
	a = m.M
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bg == 0 {
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eW {
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eX
	if eX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	eY = m.G1
	Fn4607(m, eY+69430, 1267, eY+1913)
	a = m.M
	aJ = 0
	aK = b
e:
	m.G0 = aK + 144
	return aJ
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf == 0 {
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eU {
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eV
	if eV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be + 69457
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 26280
	gs = m.G26
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, be+98397, b+96)
	a = m.M
	goto c
ax:
	aI = S + 2
	goto a
ay:
	aI = S + 3
	goto a
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b8 = 0
	e = m.Env.PySet_New(m, b8)
	a = m.M
	if e != 0 {
		goto az
	}
	b9 = m.G1
	Fn4607(m, b9+69430, 1272, b9+1913)
	a = m.M
	C = b8
	r = b
g:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if bc == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eQ {
		goto p
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eR
	if eR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if bd == 0 {
		aJ = C
		aK = r
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eS {
		aJ = C
		aK = r
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eT
	if eT != 0 {
		aJ = C
		aK = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aJ = C
	aK = r
	goto e
O:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bn = l2
		goto aA
	}
	bl = l2
	bm = b + 136 + l2<<2
	b4 = b3
aB:
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if e8 == 0 {
		aI = bl
		goto a
	}
	b5 = bl + 1
	b6 = b4 + -1
	if b6 != 0 {
		bl = b5
		bm = bm + 4
		b4 = b6
		goto aB
	}
	bn = b5
aA:
	if uint32(l2+1) < 3 {
		goto f
	}
	S = bn
	T = b + 136 + bn<<2
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e9 == 0 {
		aI = S
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fa != 0 {
		goto aD
	}
	aI = S + 1
	goto a
au:
	e6 = m.G1
	e7 = Fn4873(m, l3, bY, b+120, b+136, l2, aL, e6+69457)
	a = m.M
	if e7 < 0 {
		goto c
	}
	goto O
M:
	if l2 != 2 {
		goto aw
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	goto f
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	e1 = m.G1
	e2 = Fn4873(m, l3, bY, b+120, b+136, l2, aL, e1+69457)
	a = m.M
	if e2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto O
av:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	goto N
aD:
	fb = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fb == 0 {
		goto ax
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fc == 0 {
		goto ay
	}
	b7 = S + 4
	if b7 != 2 {
		S = b7
		T = T + 16
		goto aC
	}
	goto f
az:
	ca = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[65])))
	bo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[78])))
	fe = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bo, fe)
	a = m.M
	if Z == 0 {
		goto aI
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		s = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb + 1
	s = Z
P:
	fi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fj = m.G32
	if fi == fj {
		goto aJ
	}
	aa = s
	ci = -2147483647
	cj = b + 124
	V = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	ck = 0
	i = Fn4603(m, aa, cj, ci, ck)
	a = m.M
	if V == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	br = 1274
	bs = 0
	if i != 0 {
		goto aL
	}
	aB = 0
	aC = bs
	aD = e
	aE = br
h:
	es = 0
	et = aB
	eu = es
	ev = aC
	ew = aD
	ex = aE
	ey = es
aM:
	bV = 0
	w = bV
	x = et
	y = eu
	Y = ev
	z = bV
	R = ew
	aF = ex
	A = ey
	B = bV
i:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if x == 0 {
		goto r
	}
	eB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eB {
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eC
	if eC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		goto t
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	if eG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto u
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eJ {
		goto v
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		goto w
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	eN = m.G1
	Fn4607(m, eN+69430, aF, eN+1913)
	a = m.M
	bW = 0
	if Y == bW {
		C = bW
		r = b
		goto g
	}
	aG = bW
	aH = Y
S:
	eO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eO {
		C = aG
		r = b
		goto g
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eP
	if eP != 0 {
		C = aG
		r = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	C = aG
	r = b
	goto g
T:
	er = 0
	aB = er
	aC = er
	aD = e
	aE = 1274
	goto h
aI:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aN
	}
	ff = m.G8
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cc, fg)
	a = m.M
	if fh == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	cd = Fn4614(m, bo)
	a = m.M
	if cd == 0 {
		goto T
	}
	s = cd
	goto P
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ce {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ce + 1
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 1
aP:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	aa = bp
	ci = 2
	cj = b + 120
	V = bq
	goto aK
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fk = m.G22
	if cp == fk {
		goto aQ
	}
	fl = m.G16
	if cp != fl {
		goto aR
	}
aQ:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq <= 1073741823 {
		goto aS
	}
	aS = 0
	f = i
	ab = 0
x:
	bu = 0
	j = bu
	k = bu
	l = bu
	t = aS
y:
	if ab != 0 {
		goto aT
	}
	fo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fp = m.G22
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fo != fp {
		goto aU
	}
	if cv <= t {
		goto j
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(fq+t<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cw < 1073741824 {
		cy = cw
		bx = bv
		goto V
	}
	by = bv
W:
	aU = t + 1
	u = by
aV:
	if j == 0 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	db = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[65])))
	bA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[79])))
	fT = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bA, fT)
	a = m.M
	if ae == 0 {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		v = ae
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc + 1
	v = ae
X:
	fX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = m.G32
	if fX == fY {
		goto aX
	}
	af = v
	dj = b + 124
	dk = -2147483647
	W = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	dl = 0
	n = Fn4603(m, af, dj, dk, dl)
	a = m.M
	if W == dl {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	E = 0
	ag = 1275
	if n == E {
		ej = ag
		ek = E
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fZ = m.G22
	if dq == fZ {
		goto aZ
	}
	f0 = m.G16
	if dq != f0 {
		goto a0
	}
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	if dr <= 1073741823 {
		goto a1
	}
	aZ = 0
	c = n
	ah = 0
B:
	F = aZ
	g = k
	h = l
a2:
	if ah != 0 {
		goto a3
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f4 = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f3 != f4 {
		goto a4
	}
	if dx <= F {
		goto k
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f5+F<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dy < 1073741824 {
		bG = bE
		dA = dy
		goto aa
	}
	bH = bE
ab:
	dG = F + 1
	d = bH
a5:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = m.G16
	if dH == f9 {
		goto a6
	}
	ga = m.G22
	if dH != ga {
		goto a7
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI != 2 {
		ai = dI
		goto ac
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dK {
		dL = dJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dK + 1
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = gb
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dM <= 1073741823 {
		dS = a0
		bL = bI
		dT = dM
		goto ad
	}
	aj = a0
	ak = bI
ae:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		H = aj
		X = ak
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV == 0 {
		d1 = d
		d2 = aj
		d3 = ak
		goto af
	}
	H = aj
	X = ak
l:
	if g == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	gm = m.Env.PySet_Add(m, e, H)
	a = m.M
	if gm == 0 {
		F = dG
		g = H
		h = X
		goto a2
	}
	a2 = 0
	a3 = u
	a4 = c
	a5 = a2
	a6 = a2
	a7 = H
	a8 = X
	a9 = a2
	ba = 1273
	bb = a2
a9:
	el = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < el {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a9
		P = ba
		Q = bb
		goto E
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = em
	if em != 0 {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a9
		P = ba
		Q = bb
		goto E
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	I = a3
	J = a4
	K = a5
	L = a6
	N = a7
	O = a9
	P = ba
	Q = bb
E:
	if N == 0 {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto F
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eo
	if eo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	aA = 0
	if I == aA {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = J
	x = K
	y = L
	Y = aA
	z = O
	R = e
	aF = P
	A = f
	B = Q
	goto i
ag:
	if 1073741823 < bt {
		aS = aP
		f = aQ
		ab = aR
		goto x
	}
	cu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		aS = aP
		f = aQ
		ab = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = aP
	f = aQ
	ab = aR
	goto x
aR:
	aO = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aO == 0 {
		aB = i
		aC = bs
		aD = e
		aE = br
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	if ct != 0 {
		goto ba
	}
	et = i
	eu = 0
	ev = bs
	ew = e
	ex = br
	ey = aO
	goto aM
aS:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	cs = 0
	bt = cr
	aP = cs
	aQ = i
	aR = cs
	goto ag
ba:
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = fn
	aP = -1
	aQ = aO
	aR = ct
	goto ag
m:
	if aw == 0 {
		I = ar
		J = as
		K = at
		L = au
		N = av
		O = ax
		P = ay
		Q = az
		goto E
	}
	a3 = ar
	a4 = as
	a5 = at
	a6 = au
	a7 = av
	a8 = aw
	a9 = ax
	ba = ay
	bb = az
	goto a9
G:
	ar = u
	as = bO
	at = 0
	au = bP
	av = bQ
	aw = bR
	ax = bS
	ay = bT
	az = bU
	goto m
Z:
	bN = 0
	bO = bN
	bP = bN
	bQ = k
	bR = l
	bS = bN
	bT = ej
	bU = ek
	goto G
ah:
	ej = 1275
	ek = 0
	goto Z
ai:
	ar = u
	as = ed
	at = ee
	au = 0
	av = ef
	aw = eg
	ax = eh
	ay = ag
	az = ei
	goto m
b:
	ed = am
	ee = an
	ef = ao
	eg = ap
	eh = 0
	ei = aq
	goto ai
aj:
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto ak
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	gn = Fn4878(m)
	a = m.M
	if gn != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	eb = m.G1
	if G != 0 {
		goto bc
	}
	ec = 26280
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	gp = m.G39
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, eb+49410, b+32)
	a = m.M
bb:
	bO = c
	bP = G
	bQ = g
	bR = h
	bS = 0
	bT = ag
	bU = 0
	goto G
j:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if l == 0 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto J
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	fu = m.G1
	D = Fn4947(m, fu+914804, e, U)
	a = m.M
	if D != 0 {
		goto be
	}
	aT = 1278
K:
	c8 = m.G1
	Fn4607(m, c8+69430, aT, c8+1913)
	a = m.M
	aG = 0
	aH = e
	goto S
aT:
	cz = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cz != 0 {
		aU = t
		u = cz
		goto aV
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto j
	}
	fr = m.G37
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = Fn4642(m, cA, fs)
	a = m.M
	if ft != 0 {
		goto bf
	}
	ac = 0
	ar = j
	as = ac
	at = ac
	au = ac
	av = k
	aw = l
	ax = ac
	ay = 1274
	az = ac
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cy + 1
	by = bx
	goto W
aU:
	if cv <= t {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cx {
		by = bw
		goto W
	}
	cy = cx
	bx = bw
	goto V
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
be:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fv = m.G24
	if cJ != fv {
		cK = m.G1
		fw = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK + 11993
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = fw
		fx = m.G26
		fy = *(*int32)(unsafe.Add(a, uint32(fx)))
		fz = m.Env.PyErr_Format(m, fy, cK+26051, b+48)
		a = m.M
		aB = 0
		aC = e
		aD = D
		aE = 1278
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	fB = m.G33
	if fA != 0 {
		ad = fB
		goto an
	}
	fC = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[80])))
	fD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cO == 0 {
		goto bg
	}
	fE = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, aN, cN)
	a = m.M
	p = fE
bh:
	cP = 1279
	if p == 0 {
		aT = cP
		goto K
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ + 1
bi:
	cR = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	q = m.Env.PyObject_VectorcallMethod(m, fH, b+120, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto L
	}
	bz = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		cU = bz
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT
bj:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if q == 0 {
		aT = cP
		goto K
	}
	cW = 0
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[83])))
	cX = Fn4928(m, q, fJ)
	a = m.M
	if cX < cW {
		c7 = cW
		goto ao
	}
	if cX != 0 {
		goto bk
	}
	cY = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[84])))
	cZ = Fn4928(m, q, fL)
	a = m.M
	if cZ < cY {
		c7 = cY
		goto ao
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c0 {
		goto ap
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c1
	if c1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	if cZ != 0 {
		goto n
	}
bl:
	fR = m.G34
	ad = fR
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c6 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6 + 1
bm:
	aG = ad
	aH = e
	goto S
ao:
	aB = c7
	aC = e
	aD = q
	aE = 1279
	goto h
bg:
	fF = m.Env.PyObject_GetAttr(m, aN, cN)
	a = m.M
	p = fF
	goto bh
n:
	fM = m.G33
	if U == fM {
		goto aq
	}
	fN = m.G34
	if U == fN {
		goto aq
	}
	fO = m.G5
	if U != fO {
		goto bn
	}
aq:
	fP = m.G33
	c5 = base.B2i32(U == fP)
bo:
	fQ = m.G33
	if c5 != 0 {
		ad = fQ
		goto an
	}
	goto bl
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto n
bn:
	c4 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bo
	}
	aT = 1279
	goto K
aW:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bp
	}
	fU = m.G8
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, dd, fV)
	a = m.M
	if fW == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	de = Fn4614(m, bA)
	a = m.M
	if de == 0 {
		goto ah
	}
	v = de
	goto X
aX:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dg + 1
br:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto ar
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	af = bB
	dj = b + 120
	dk = 2
	W = bC
	goto aY
as:
	if 1073741823 < bD {
		aZ = aW
		c = aX
		ah = aY
		goto B
	}
	dw = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		aZ = aW
		c = aX
		ah = aY
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aZ = aW
	c = aX
	ah = aY
	goto B
a0:
	aV = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aV != 0 {
		goto bs
	}
	du = 0
	ed = du
	ee = n
	ef = k
	eg = l
	eh = du
	ei = E
	goto ai
a1:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ds
	dt = 0
	aW = dt
	aX = n
	bD = ds
	aY = dt
	goto as
bs:
	f1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	if dv == 0 {
		am = aV
		an = n
		ao = k
		ap = l
		aq = E
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = -1
	aX = aV
	bD = f2
	aY = dv
	goto as
k:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		j = u
		k = g
		l = h
		t = aU
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		j = u
		k = g
		l = h
		t = aU
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
	k = g
	l = h
	t = aU
	goto y
a3:
	dB = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if dB != 0 {
		dG = F
		d = dB
		goto a5
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto k
	}
	f6 = m.G37
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = Fn4642(m, dC, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	dD = 0
	bO = c
	bP = dD
	bQ = g
	bR = h
	bS = dD
	bT = ag
	bU = E
	goto G
aa:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dA + 1
	bH = bG
	goto ab
a4:
	if dx <= F {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+16+F<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dz {
		bH = bF
		goto ab
	}
	bG = bF
	dA = dz
	goto aa
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
af:
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	H = d2
	X = d3
	goto l
a7:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o == 0 {
		am = c
		an = d
		ao = g
		ap = h
		aq = E
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	gj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	G = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if G != 0 {
		goto bu
	}
	d8 = 0
	goto aj
ad:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dT + 1
	aj = dS
	ak = bL
	goto ae
bv:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ + 1
bw:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= dR {
		aj = a1
		ak = bK
		goto ae
	}
	dS = a1
	bL = bK
	dT = dR
	goto ad
ac:
	if ai < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gc = m.G1
	gd = m.G39
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+98481, b)
	a = m.M
	am = c
	an = d
	ao = g
	ap = h
	aq = E
	goto b
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dN == 2 {
		goto bv
	}
	ai = dN
	goto ac
bx:
	bJ = 0
	if ai < bJ {
		am = c
		an = d
		ao = g
		ap = h
		aq = bJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	dO = m.G1
	if ai == 1 {
		goto by
	}
	dP = 26280
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO + dP
	gg = m.G39
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, dO+49410, b+16)
	a = m.M
	am = c
	an = d
	ao = g
	ap = h
	aq = bJ
	goto b
by:
	dP = 99017
	goto bz
bu:
	al = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if al == 0 {
		d8 = 1
		goto aj
	}
	dY = 0
	gk = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gl = Fn4881(m, gk, 2)
	a = m.M
	if !(dY <= gl) {
		ar = u
		as = c
		at = dY
		au = G
		av = g
		aw = h
		ax = al
		ay = ag
		az = o
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dZ {
		H = G
		X = al
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	if d0 != 0 {
		H = G
		X = al
		goto l
	}
	d1 = o
	d2 = G
	d3 = al
	goto af
bc:
	ec = 99017
	goto bd
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+176, cj+778416, int32(136))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 4688
	et = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	if -1 < l2 {
		goto u
	}
	bH = i + 7679
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if -1 < l2 {
		goto w
	}
	bI = i + 26280
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	eu = m.G26
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, i+98397, b)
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
	Fn5825(m, bM+4664, 1386, bM+1659)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[86])))
	at = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[87])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[88])))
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
	h = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[89])))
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
	cl = Fn5880(m, l3, l1+l2<<2, b+176, b+32, l2, v, ck+4688)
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
	z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[85])))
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
	dn = m.G33
	a4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < a4 {
		goto aW
	}
	do = m.G33
	*(*int32)(unsafe.Add(a, uint32(do))) = a4 + 1
aW:
	dp = m.G33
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
	Y = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[85])))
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
	eq = m.G33
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto bX
	}
	er = m.G33
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
bX:
	es = m.G33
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
	bH = i + 7019
	goto v
w:
	bI = i + 99017
	goto x
a:
	cc = m.G1
	Fn5825(m, cc+4664, 1694, cc+1659)
	a = m.M
	cd = 0
	goto H
A:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto bY
	}
	e5 = m.G8
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, bP, e6)
	a = m.M
	if e7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	bQ = Fn5832(m, at)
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
func Fn6548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e9 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 26280
	eh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto as
	}
	bK = z + 7019
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	if l2 < 2 {
		goto au
	}
	bL = 7
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, z+98397, b)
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
	Fn6430(m, dR+75606, 442, dR+3728)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 26280
	e6 = m.G26
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, am+98397, b+32)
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
	en = m.G33
	if c == en {
		goto M
	}
	eo = m.G34
	if c == eo {
		goto M
	}
	ep = m.G5
	if c != ep {
		goto ax
	}
M:
	eq = m.G33
	bO = base.B2i32(c == eq)
ay:
	if bO == 0 {
		goto az
	}
	t = c
m:
	bR = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[94])))
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[95])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[94])))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[96])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[97])))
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
	Fn6430(m, di+75606, Q, di+3728)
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
	dU = Fn6535(m, l3, l1+l2<<2, b+64, b+96, l2, au, dT+77850)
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
	d1 = m.G33
	bj = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bj {
		goto aO
	}
	d2 = m.G33
	*(*int32)(unsafe.Add(a, uint32(d2))) = bj + 1
aO:
	bk = m.G33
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
	ed = m.G33
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bF {
		goto a7
	}
	ee = m.G33
	*(*int32)(unsafe.Add(a, uint32(ee))) = bF + 1
a7:
	bG = m.G33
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
	bK = z + 7679
	goto at
au:
	bL = 2
	goto av
z:
	dl = m.G1
	Fn6430(m, dl+75606, aZ, dl+3728)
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
	et = m.G8
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bT, eu)
	a = m.M
	if ev == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bU = Fn6437(m, aO)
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
	ey = m.G8
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bX, ez)
	a = m.M
	if eA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	bY = Fn6437(m, aP)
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
	eD = m.G8
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, b1, eE)
	a = m.M
	if eF == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	b2 = Fn6437(m, aQ)
	a = m.M
	if b2 == 0 {
		goto Z
	}
	h = b2
	goto P
aD:
	b3 = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[98])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[99])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[100])))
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
	i = Fn6428(m, H, ca, cb)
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
	co = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[101])))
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
	m.Env.PyErr_SetString(m, eX, eV+46945)
	a = m.M
ai:
	cY = m.G1
	Fn6430(m, cY+75606, 529, cY+3728)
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
	cp = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[101])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[102])))
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[103])))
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
	r = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[104])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[105])))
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
func Fn7604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ee, b, bq, ef, aj, br, aR, bs, aS, bt, eg, eh, aT, bu, aU, bv int32
	var ak, ei, ej, ek, el, em, bw, aV, aW, bx, en, by, bz, aX, G, H int32
	var eo, ep, eq, er, bA, z, bB, I, bC, es, aY, et, N, bD, bE, eu int32
	var ev, ew, bF, r, ex, bG, ey, bH, ez, eA, g, aZ, bI, bJ, bK, eB int32
	var eC, d, bL, a0, bM, bN, bO, bP, bQ, bR, eD, a1, eE, O, bS, bT int32
	var eF, eG, eH, bU, s, eI, eJ, a2, a3, bV, bW, bX, bY, J, bZ, P int32
	var b0, c, b1, b2, b3, b4, b5, eK, a4, eL, Q, b6, b7, eM, eN, eO int32
	var b8, t, eP, b9, eQ, ca, eR, eS, u, cb, cc, cd, eT, a5, eU, R int32
	var ce, cf, eV, eW, eX, cg, K, ch, ci, cj, ck, cl, eY, a6, eZ, S int32
	var cm, cn, e0, e1, e2, co, v, e3, cp, e4, cq, e5, e6, w, a7, cr int32
	var cs, e7, e8, a8, a9, ct, cu, cv, cw, T, cx, L, cy, f, cz, cA int32
	var cB, cC, e9, fa, fb, cD, cE, cF, fc, ba, al, bb, cG, cH, e, cI int32
	var fd, fe, cJ, cK, am, ff, cL, cM, h, bc, x, k, fg, fh, cN, fi int32
	var bd, cO, be, cP, cQ, bf, bg, cR, cS, fj, fk, fl, cT, cU, cV, i int32
	var an, cW, cX, cY, cZ, fm, bh, fn, U, c0, c1, fo, fp, fq, c2, y int32
	var fr, c3, fs, c4, ft, fu, j, bi, c5, c6, c7, fv, fw, V, c8, bj int32
	var c9, da, db, fx, fy, W, X, dc, dd, bk, bl, de, df, ao, A, B int32
	var ap, Y, dg, dh, di, dj, dk, dl, dm, dn, do, fz, dp, aq, dq, fA int32
	var fB, dr, ds, dt, du, dv, dw, dx, bm, bn, dy, dz, dA, dB, dC, dD int32
	var dE, ar, as, Z, at, au, av, aw, ax, dF, dG, ay, az, aA, aB, aC int32
	var aD, aE, dH, dI, C, aa, ab, ac, aF, ad, dJ, dK, dL, dM, aG, aH int32
	var dN, dO, dP, dQ, ae, dR, dS, bo, bp, dT, dU, dV, l, n, o, p int32
	var q, dW, dX, D, E, af, ag, dY, dZ, d0, d1, aI, aJ, d2, aK, aL int32
	var d3, d4, F, aM, d5, d6, aN, d7, d8, ah, aO, fC, fD, fE, aP, d9 int32
	var ea, aQ, eb, ec, ed, ai int32
	var fF int64
	_, _ = ek, fE
	ee = m.G0
	b = ee - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bq = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	fF = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	if l3 == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto D
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto E
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 57747
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 26280
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, ak+98397, b)
	a = m.M
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	ed = m.G1
	Fn7522(m, ed+57739, 70, ed+2806)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == 0 {
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea
	if ea != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 57747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO + 26280
	fC = m.G26
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aO+98397, b+32)
	a = m.M
	goto d
aw:
	ah = G + 2
	goto b
ax:
	ah = G + 3
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
ay:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[108])))
	aY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[109])))
	et = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aY, et)
	a = m.M
	if N == 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		r = N
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	r = N
F:
	ex = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[110])))
	ey = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bH == 0 {
		goto aA
	}
	ez = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, r, bG)
	a = m.M
	g = ez
aB:
	if g != 0 {
		goto aC
	}
	aZ = 0
	dy = aZ
	dz = r
	dA = aZ
	dB = aZ
	dC = 72
	dD = z
aD:
	dE = 0
	ar = dE
	as = dy
	Z = dz
	at = dA
	au = dB
	av = dC
	aw = dD
	ax = dE
G:
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dG
	if dG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if ax == 0 {
		C = ar
		aa = as
		ab = at
		ac = au
		aF = av
		ad = aw
		goto k
	}
	ay = ar
	az = as
	aA = at
	aB = au
	aC = av
	aD = aw
	aE = ax
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		C = ay
		aa = az
		ab = aA
		ac = aB
		aF = aC
		ad = aD
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		C = ay
		aa = az
		ab = aA
		ac = aB
		aF = aC
		ad = aD
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	C = ay
	aa = az
	ab = aA
	ac = aB
	aF = aC
	ad = aD
k:
	if C == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	dL = m.G1
	Fn7522(m, dL+57739, aF, dL+2806)
	a = m.M
	dM = 0
	if aa != 0 {
		l = aa
		n = ab
		o = ac
		p = ad
		q = dM
		goto a
	}
	D = ab
	E = ac
	af = ad
	ag = dM
m:
	if D == 0 {
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto n
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d1
	if d1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if af == 0 {
		F = ag
		goto p
	}
	aK = af
	aL = ag
aF:
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		F = aL
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		F = aL
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	F = aL
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		ai = F
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		ai = F
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d8
	if d8 != 0 {
		ai = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = F
	goto f
I:
	bw = (2 - l2) & 3
	if bw == 0 {
		aX = l2
		goto aG
	}
	aV = l2
	aW = b + 56 + l2<<2
	bx = bw
aH:
	en = *(*int32)(unsafe.Add(a, uint32(aW)))
	if en == 0 {
		ah = aV
		goto b
	}
	by = aV + 1
	bz = bx + -1
	if bz != 0 {
		aV = by
		aW = aW + 4
		bx = bz
		goto aH
	}
	aX = by
aG:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aX
	H = b + 56 + aX<<2
aI:
	eo = *(*int32)(unsafe.Add(a, uint32(H)))
	if eo == 0 {
		ah = G
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ep != 0 {
		goto aJ
	}
	ah = G + 1
	goto b
at:
	el = m.G1
	em = Fn7597(m, l3, br, b+64, b+56, l2, aj, el+57747)
	a = m.M
	if em < 0 {
		goto d
	}
	goto I
D:
	if l2 != 2 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto g
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	eg = m.G1
	eh = Fn7597(m, l3, br, b+64, b+56, l2, aj, eg+57747)
	a = m.M
	if eh < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto I
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto E
aJ:
	eq = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eq == 0 {
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if er == 0 {
		goto ax
	}
	bA = G + 4
	if bA != 2 {
		G = bA
		H = H + 16
		goto aI
	}
	goto g
h:
	d2 = m.G1
	Fn7522(m, d2+57739, aI, d2+2806)
	a = m.M
	aK = aJ
	aL = 0
	goto aF
r:
	aI = 72
	aJ = z
	goto h
az:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aO
	}
	eu = m.G8
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bE, ev)
	a = m.M
	if ew == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bF = Fn7528(m, aY)
	a = m.M
	if bF == 0 {
		goto r
	}
	r = bF
	goto F
aA:
	eA = m.Env.PyObject_GetAttr(m, r, bG)
	a = m.M
	g = eA
	goto aB
a:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		D = n
		E = o
		af = p
		ag = q
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		D = n
		E = o
		af = p
		ag = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = n
	E = o
	af = p
	ag = q
	goto m
J:
	dV = 0
	l = c
	n = dU
	o = dV
	p = d
	q = dV
	goto a
s:
	dT = m.G1
	Fn7522(m, dT+57739, bo, dT+2806)
	a = m.M
	dU = bp
	goto J
K:
	bo = dS
	bp = 0
	goto s
L:
	dS = 74
	goto K
c:
	dR = m.G1
	Fn7522(m, dR+57739, ae, dR+2806)
	a = m.M
	dU = 0
	goto J
M:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	ae = dQ
	goto c
N:
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dN {
		ae = aH
		goto c
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO
	if dO != 0 {
		ae = aH
		goto c
	}
	dP = aG
	dQ = aH
	goto M
t:
	dS = 76
	goto K
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto u
	}
	a0 = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		bN = a0
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM
aQ:
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if d == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bR = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[108])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[112])))
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, a1, eE)
	a = m.M
	if O == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		s = O
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	s = O
Q:
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eJ = m.G32
	if eI == eJ {
		goto aS
	}
	J = 0
	bZ = -2147483647
	P = s
	b0 = b + 68
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	c = Fn7521(m, P, b0, bZ)
	a = m.M
	if J == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if c != 0 {
		goto aU
	}
	aI = 73
	aJ = d
	goto h
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto S
	}
	eF = m.G8
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bT, eG)
	a = m.M
	if eH != 0 {
		goto aV
	}
	aI = 73
	aJ = d
	goto h
S:
	bU = Fn7528(m, a1)
	a = m.M
	if bU != 0 {
		s = bU
		goto Q
	}
	aI = 73
	aJ = d
	goto h
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW + 1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	J = a3
	bZ = 2
	P = a2
	b0 = b + 64
	goto aT
aU:
	b5 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[108])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[109])))
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a4, eL)
	a = m.M
	if Q == 0 {
		goto aY
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b6 {
		t = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6 + 1
	t = Q
U:
	eP = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[110])))
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if ca == 0 {
		goto aZ
	}
	eR = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, t, b9)
	a = m.M
	u = eR
a0:
	if u != 0 {
		goto a1
	}
	aG = t
	aH = 74
	goto N
aY:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a2
	}
	eM = m.G8
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, b7, eN)
	a = m.M
	if eO == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	b8 = Fn7528(m, a4)
	a = m.M
	if b8 == 0 {
		goto L
	}
	t = b8
	goto U
aZ:
	eS = m.Env.PyObject_GetAttr(m, t, b9)
	a = m.M
	u = eS
	goto a0
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	cd = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[108])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[113])))
	eU = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eT, a5, eU)
	a = m.M
	if R == 0 {
		goto a3
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		K = R
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ce + 1
	K = R
W:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto Y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	if u != K {
		goto a4
	}
	cl = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[108])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[114])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a6, eZ)
	a = m.M
	if S == 0 {
		goto a5
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		v = S
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cm + 1
	v = S
Z:
	e3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[115])))
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cq == 0 {
		goto a6
	}
	e5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, v, cp)
	a = m.M
	w = e5
a7:
	if w != 0 {
		goto a8
	}
	a7 = 0
	ay = a7
	az = c
	aA = a7
	aB = a7
	aC = 76
	aD = d
	aE = v
	goto aE
a9:
	dy = c
	dz = am
	dA = e
	dB = 0
	dC = 79
	dD = d
	goto aD
w:
	ar = bm
	as = c
	Z = h
	at = e
	au = i
	av = bn
	aw = d
	ax = c
	goto G
aa:
	bm = 0
	bn = 80
	goto w
ab:
	ar = 0
	as = c
	Z = h
	at = e
	au = dv
	av = dw
	aw = d
	ax = dx
	goto G
ac:
	dv = i
	dw = du
	dx = dm
	goto ab
ad:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		ae = 74
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	dt = 74
	if ds != 0 {
		ae = dt
		goto c
	}
	dP = u
	dQ = dt
	goto M
a3:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ba
	}
	eV = m.G8
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cf, eW)
	a = m.M
	if eX == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cg = Fn7528(m, a5)
	a = m.M
	if cg == 0 {
		goto ad
	}
	K = cg
	goto W
a4:
	cH = 0
	e = m.Env.PyList_New(m, cH)
	a = m.M
	if e != 0 {
		goto bb
	}
	bo = 78
	bp = cH
	goto s
a5:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bc
	}
	e0 = m.G8
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cn, e1)
	a = m.M
	if e2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	co = Fn7528(m, a6)
	a = m.M
	if co == 0 {
		goto t
	}
	v = co
	goto Z
a6:
	e6 = m.Env.PyObject_GetAttr(m, v, cp)
	a = m.M
	w = e6
	goto a7
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e8 = m.G32
	if e7 == e8 {
		goto bd
	}
	T = w
	cx = b + 68
	L = 0
	cy = -2147483646
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	f = Fn7521(m, T, cx, cy)
	a = m.M
	if L == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	if f == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fa = m.G22
	if e9 != fa {
		goto ag
	}
	fb = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if fb == 0 {
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD <= 1073741823 {
		goto bf
	}
	l = c
	n = 0
	o = 0
	p = d
	q = f
	goto a
bd:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ct {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ct + 1
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cu {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cu + 1
bh:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto ah
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	T = a8
	cx = b + 64
	L = a9
	cy = 3
	goto be
ai:
	bb = 0
	if ba <= 1073741823 {
		goto bi
	}
	l = c
	n = bb
	o = 0
	p = d
	q = al
	goto a
ag:
	cF = m.Env.PySequence_List(m, f)
	a = m.M
	if cF != 0 {
		goto bj
	}
	aG = f
	aH = 76
	goto N
bf:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	ba = cE
	al = f
	goto ai
bj:
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = fc
	al = cF
	goto ai
bi:
	cG = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		l = c
		n = bb
		o = 0
		p = d
		q = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = c
	n = bb
	o = 0
	p = d
	q = al
	goto a
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fd = m.G22
	if cI == fd {
		goto bk
	}
	fe = m.G16
	if cI != fe {
		goto bl
	}
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		cK = 0
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ + 1
	cK = 0
bm:
	cM = 0
	h = I
	bc = cK
bn:
	x = cM
	k = 0
y:
	if bc != 0 {
		goto bo
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fh = m.G22
	cN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg != fh {
		goto bp
	}
	if cN <= x {
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fi+x<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cO < 1073741824 {
		cQ = cO
		bf = bd
		goto aj
	}
	bg = bd
ak:
	i = bg
	an = x + 1
bq:
	if k == 0 {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		goto z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if cX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
br:
	cZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[108])))
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[109])))
	fn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bh, fn)
	a = m.M
	if U == 0 {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		y = U
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c0 + 1
	y = U
al:
	fr = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[110])))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if c4 == 0 {
		goto bt
	}
	ft = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, y, c3)
	a = m.M
	j = ft
bu:
	bi = 80
	if j == 0 {
		bm = y
		bn = bi
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c7 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	V = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483646), int32(0))
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto A
	}
	bj = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		da = bj
		goto bw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9
bw:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if V != 0 {
		goto bx
	}
	bm = 0
	bn = bi
	goto w
bl:
	am = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if am == 0 {
		bo = 79
		bp = e
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cL == 0 {
		goto a9
	}
	cM = -1
	h = am
	bc = cL
	goto bn
an:
	du = 81
	goto ac
i:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if cV <= 1073741823 {
		goto by
	}
	l = c
	n = e
	o = k
	p = d
	q = e
	goto a
bo:
	cR = m.T0[bc].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cR != 0 {
		i = cR
		an = x
		goto bq
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto i
	}
	fj = m.G37
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn7543(m, cS, fk)
	a = m.M
	if fl != 0 {
		goto bz
	}
	dv = k
	dw = 79
	dx = 0
	goto ab
aj:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cQ + 1
	bg = bf
	goto ak
bp:
	if cN <= x {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+16+x<<2)))
	cP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cP {
		bg = be
		goto ak
	}
	cQ = cP
	bf = be
	goto aj
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
by:
	*(*int32)(unsafe.Add(a, uint32(e))) = cV + 1
	l = c
	n = e
	o = k
	p = d
	q = e
	goto a
bs:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bA
	}
	fo = m.G8
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c1, fp)
	a = m.M
	if fq == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	c2 = Fn7528(m, bh)
	a = m.M
	if c2 == 0 {
		goto aa
	}
	y = c2
	goto al
bt:
	fu = m.Env.PyObject_GetAttr(m, y, c3)
	a = m.M
	j = fu
	goto bu
bx:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = m.G32
	if fx == fy {
		goto bB
	}
	ao = -2147483647
	A = 0
	B = c
	ap = b + 68
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	Y = Fn7521(m, B, ap, ao)
	a = m.M
	if A == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	dm = 0
	if Y == dm {
		du = bi
		goto ac
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	fz = m.G5
	if Y != fz {
		x = an
		k = i
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp <= aq {
		goto as
	}
	if aq <= dp>>1 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq + 1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fA+aq<<2))) = i
	x = an
	k = i
	goto y
bB:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dc + 1
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dd + 1
bE:
	bk = 2
	bl = b + 64
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		ao = bk
		A = X
		B = W
		ap = bl
		goto B
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		ao = bk
		A = X
		B = W
		ap = bl
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = bk
	A = X
	B = W
	ap = bl
	goto B
as:
	fB = m.Env.PyList_Append(m, e, i)
	a = m.M
	if fB != -1 {
		x = an
		k = i
		goto y
	}
	goto an
	goto an
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, dp, b, aO, W, aP, al, aQ, am, aR, an, aS, dq, dr, ao, aT int32
	var ap, aU, aq, aV, X, ds, dt, du, dv, dw, aW, aX, ar, as, dx, at int32
	var au, A, B, dy, dz, dA, dB, aY, aZ, c, f, e, dC, av, dD, H int32
	var a0, a1, dE, dF, dG, a2, g, dH, a3, dI, a4, dJ, dK, x, Y, a5 int32
	var a6, a7, a8, a9, dL, ba, dM, bb, dN, dO, t, bc, aw, bd, dP, be int32
	var dQ, bf, dR, dS, y, u, bg, bh, bi, bj, dT, bk, dU, bl, dV, dW int32
	var v, ax, ay, dX, bm, dY, bn, dZ, d0, z, I, bo, bp, bq, br, d1 int32
	var d2, az, aA, bs, bt, bu, bv, C, bw, J, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, d3, d4, d5, bI, d6, aB, d7, K, bJ, bK, d8 int32
	var d9, ea, bL, eb, Z, bM, bN, bO, j, ec, bP, ed, bQ, ee, ef, k int32
	var bR, bS, eg, eh, aC, aD, bT, bU, bV, bW, bX, L, D, bY, h, bZ int32
	var b0, b1, b2, aE, ei, ej, ek, el, b3, b4, b5, b6, b7, em, aF, en int32
	var N, b8, b9, eo, ep, eq, ca, l, er, cb, es, cc, et, eu, n, aG int32
	var cd, ce, ev, ew, aH, aI, cf, cg, ch, ci, cj, O, E, ck, i, cl int32
	var cm, cn, co, ex, ey, ez, eA, cp, cq, cr, cs, ct, cu, eB, eC, P int32
	var cv, cw, eD, eE, aJ, aK, cx, cy, cz, cA, F, cB, Q, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, eF, eG, aL, aM, cL, cM, cN, cO, G, cP int32
	var R, cQ, eH, eI, cR, cS, cT, cU, cV, aa, ab, cW, cX, cY, cZ, c0 int32
	var o, p, q, r, w, c1, c2, c3, c4, c5, c6, c7, c8, S, T, c9 int32
	var da, ac, ad, d, db, s, ae, dc, dd, af, de, df, ag, dg, dh, U int32
	var ah, eJ, eK, eL, ai, di, dj, aj, dk, dl, ak, dm, dn, do, V int32
	var eM, eN int64
	_, _ = du, eL
	aN = 0
	dp = m.G0
	b = dp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aO = m.G1
	eM = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == aN {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
		goto v
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 41259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 26280
	ds = m.G26
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, X+98397, b)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto j
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	do = m.G1
	Fn7660(m, do+41240, 1021, do+1735)
	a = m.M
	V = 0
g:
	m.G0 = b + 96
	return V
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < di {
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj
	if dj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 41259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 26280
	eJ = m.G26
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ah+98397, b+32)
	a = m.M
	goto e
ak:
	U = B + 2
	goto c
al:
	U = B + 3
	goto c
am:
	U = l2 + as
	goto c
h:
	aZ = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118])))
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[119])))
	dD = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dC, av, dD)
	a = m.M
	if H == 0 {
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		g = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
	g = H
y:
	dH = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[120])))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if a4 == 0 {
		goto ao
	}
	dJ = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, g, a3)
	a = m.M
	x = dJ
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 0 {
		goto aq
	}
	if 1073741823 < Y {
		goto z
	}
	a5 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a6 = m.Env.PyObject_IsInstance(m, f, x)
	a = m.M
	if a6 != -1 {
		goto ar
	}
	S = x
	T = 1032
A:
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c9 {
		d = T
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = da
	if da != 0 {
		d = T
		goto a
	}
	ac = S
	ad = T
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ad
a:
	db = m.G1
	Fn7660(m, db+41240, d, db+1735)
	a = m.M
	s = 0
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		V = s
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		V = s
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		V = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	V = s
	goto g
B:
	aW = 3
	aX = l2 & aW
	if aX == aW {
		au = l2
		goto as
	}
	ar = b + 80 + l2<<2
	as = 0
at:
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dx == 0 {
		goto am
	}
	at = as + 1
	if aX^at != 3 {
		ar = ar + 4
		as = at
		goto at
	}
	au = l2 + at
as:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 80 + au<<2
	B = au
au:
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if dy == 0 {
		U = B
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dz != 0 {
		goto av
	}
	U = B + 1
	goto c
ah:
	dv = m.G1
	dw = Fn7760(m, l3, aP, b+64, b+80, l2, W, dv+41259)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto B
v:
	if l2 != 3 {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	goto h
w:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	dq = m.G1
	dr = Fn7760(m, l3, aP, b+64, b+80, l2, W, dq+41259)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto B
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto w
ai:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto x
av:
	dA = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dA == 0 {
		goto ak
	}
	dB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dB == 0 {
		goto al
	}
	aY = B + 4
	if aY != 3 {
		A = A + 16
		B = aY
		goto au
	}
	goto h
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto C
	}
	dE = m.G8
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, a1, dF)
	a = m.M
	if dG != 0 {
		goto aC
	}
	d = 1032
	goto a
C:
	a2 = Fn7656(m, av)
	a = m.M
	if a2 != 0 {
		g = a2
		goto y
	}
	d = 1032
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ao:
	dK = m.Env.PyObject_GetAttr(m, g, a3)
	a = m.M
	x = dK
	goto ap
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if o == 0 {
		d = r
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		d = r
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 == 0 {
		ac = o
		ad = r
		goto k
	}
	d = r
	goto a
E:
	o = cY
	p = 0
	q = cZ
	r = c0
	w = c
	goto b
p:
	ec = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[121])))
	ed = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bQ == 0 {
		goto aD
	}
	ee = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, j, bP)
	a = m.M
	k = ee
aE:
	if k != 0 {
		goto aF
	}
	aa = j
	ab = 1036
aG:
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		d = ab
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX == 0 {
		ac = aa
		ad = ab
		goto k
	}
	d = ab
	goto a
aq:
	if Y <= 1073741823 {
		goto aH
	}
	d = 1032
	goto a
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if a6 == 0 {
		goto aI
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aJ:
	dL = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[122])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bb == 0 {
		goto aK
	}
	dN = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, e, ba)
	a = m.M
	t = dN
aL:
	bc = 0
	aw = 1033
	if t != 0 {
		goto aM
	}
	bd = 0
	o = bc
	p = bd
	q = bd
	r = aw
	w = c
	goto b
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d3 = m.G12
	if bH == d3 {
		goto aN
	}
	d4 = m.G12
	d5 = m.Env.PyType_IsSubtype(m, bH, d4)
	a = m.M
	if d5 == 0 {
		goto aO
	}
aN:
	bI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[118])))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[123])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aB, d7)
	a = m.M
	if K == 0 {
		goto aP
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		j = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ + 1
	j = K
	goto p
aK:
	dO = m.Env.PyObject_GetAttr(m, e, ba)
	a = m.M
	t = dO
	goto aL
aM:
	dP = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[124])))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bf == 0 {
		goto aQ
	}
	dR = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	y = dR
aR:
	if y == 0 {
		cY = bc
		cZ = t
		c0 = aw
		goto E
	}
	u = Fn7776(m, t, y, 0)
	a = m.M
	if u != 0 {
		goto aS
	}
	o = 0
	p = y
	q = t
	r = aw
	w = c
	goto b
aQ:
	dS = m.Env.PyObject_GetAttr(m, f, be)
	a = m.M
	y = dS
	goto aR
aS:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	dT = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[125])))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bl == 0 {
		goto aT
	}
	dV = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, e, bk)
	a = m.M
	v = dV
aU:
	ax = 0
	ay = 1034
	if v == ax {
		cY = u
		cZ = ax
		c0 = ay
		goto E
	}
	dX = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[126])))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bn == 0 {
		goto aV
	}
	dZ = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, f, bm)
	a = m.M
	z = dZ
aW:
	if z != 0 {
		goto aX
	}
	o = u
	p = v
	q = ax
	r = ay
	w = c
	goto b
aT:
	dW = m.Env.PyObject_GetAttr(m, e, bk)
	a = m.M
	v = dW
	goto aU
aV:
	d0 = m.Env.PyObject_GetAttr(m, f, bm)
	a = m.M
	z = d0
	goto aW
aX:
	I = Fn7776(m, v, z, 0)
	a = m.M
	if I == 0 {
		o = u
		p = v
		q = z
		r = ay
		w = c
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aY
	}
	C = 0
	bw = b + 68
	J = c
	bx = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	by = Fn7646(m, J, bw, bx)
	a = m.M
	if C == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if by != 0 {
		s = by
		goto d
	}
	d = 1033
	goto a
aY:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bs {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bs + 1
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bt + 1
a1:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	C = aA
	bw = b + 64
	J = az
	bx = 3
	goto aZ
aO:
	eb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[127])))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		s = Z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM + 1
	s = Z
	goto d
aP:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto O
	}
	d8 = m.G8
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea != 0 {
		goto a2
	}
	d = 1036
	goto a
O:
	bL = Fn7656(m, aB)
	a = m.M
	if bL != 0 {
		j = bL
		goto p
	}
	d = 1036
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aH:
	bN = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	bO = 1032
	if bN != 0 {
		d = bO
		goto a
	}
	ac = g
	ad = bO
	goto k
aD:
	ef = m.Env.PyObject_GetAttr(m, j, bP)
	a = m.M
	k = ef
	goto aE
aF:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G32
	if eg == eh {
		goto a3
	}
	bX = b + 68
	L = k
	D = 0
	bY = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	h = Fn7646(m, L, bX, bY)
	a = m.M
	if D == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	aE = 1036
	if h == 0 {
		d = aE
		goto a
	}
	ei = m.G33
	if h == ei {
		goto R
	}
	ej = m.G34
	if h == ej {
		goto R
	}
	ek = m.G5
	if h != ek {
		goto a5
	}
R:
	el = m.G33
	b4 = base.B2i32(h == el)
a6:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if b4 != 0 {
		goto T
	}
	b7 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[118])))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[123])))
	en = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, em, aF, en)
	a = m.M
	if N == 0 {
		goto a7
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		l = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b8 + 1
	l = N
U:
	er = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[128])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cc == 0 {
		goto a8
	}
	et = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, l, cb)
	a = m.M
	n = et
a9:
	if n != 0 {
		goto ba
	}
	aG = 0
	o = aG
	p = aG
	q = aG
	r = 1036
	w = l
	goto b
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
bc:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bX = b + 64
	L = aC
	D = aD
	bY = 2
	goto a4
a5:
	b3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= b3 {
		b4 = b3
		goto a6
	}
	S = h
	T = 1036
	goto A
T:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cK + 1
bd:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = m.G32
	if eF == eG {
		goto be
	}
	G = 0
	cP = b + 68
	R = c
	cQ = -2147483646
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	cR = Fn7646(m, R, cP, cQ)
	a = m.M
	if G == 0 {
		goto s
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto W
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if cR != 0 {
		s = cR
		goto d
	}
	d = 1037
	goto a
a7:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto bg
	}
	eo = m.G8
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b9, ep)
	a = m.M
	if eq == 0 {
		d = aE
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	ca = Fn7656(m, aF)
	a = m.M
	if ca == 0 {
		d = aE
		goto a
	}
	l = ca
	goto U
a8:
	eu = m.Env.PyObject_GetAttr(m, l, cb)
	a = m.M
	n = eu
	goto a9
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto X
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ew = m.G32
	if ev == ew {
		goto bh
	}
	cj = b + 68
	O = n
	E = 0
	ck = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	i = Fn7646(m, O, cj, ck)
	a = m.M
	if E == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if i != 0 {
		goto bj
	}
	d = 1036
	goto a
bh:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cf {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cf + 1
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cg + 1
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cj = b + 64
	O = aH
	E = aI
	ck = 2
	goto bi
bj:
	ex = m.G33
	if i == ex {
		goto aa
	}
	ey = m.G34
	if i == ey {
		goto aa
	}
	ez = m.G5
	if i != ez {
		goto bm
	}
aa:
	eA = m.G33
	cq = base.B2i32(i == eA)
bn:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	if cq != 0 {
		goto T
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct + 1
bo:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cu + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	P = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	if P != 0 {
		goto bq
	}
	aa = c
	ab = 1039
	goto aG
bm:
	cp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cp {
		cq = cp
		goto bn
	}
	S = i
	T = 1036
	goto A
bq:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = m.G32
	if eD == eE {
		goto br
	}
	F = 0
	cB = b + 68
	Q = c
	cC = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cD = Fn7646(m, Q, cB, cC)
	a = m.M
	if F == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	if cD != 0 {
		s = cD
		goto d
	}
	d = 1039
	goto a
br:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cx + 1
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cy + 1
bu:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	F = aK
	cB = b + 64
	Q = aJ
	cC = 3
	goto bs
be:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cL {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cL + 1
bv:
	cM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cM {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cM + 1
bw:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	G = aM
	cP = b + 64
	R = aL
	cQ = 3
	goto bf
}
func Fn8251(m *base.Module) int32 {
	a := m.M
	var aW, b, V, c, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, W, J, bc, bd, be, bf, bg, X, o, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, Y, f, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, Z, g, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, aa, B, bO, bP, bQ, bR, bS, bT, ab, C, bU, bV, bW, bX int32
	var bY, bZ, ac, t, b0, b1, b2, b3, b4, b5, ad, p, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, ae, h, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, af, z, cq, cr, cs, ct, cu, cv, cw, ag, K, cx, cy, cz int32
	var cA, cB, ah, q, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ai, j, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aj, k, cW, cX, cY, cZ int32
	var c0, c1, ak, c2, c3, c4, c5, al, r, c6, c7, c8, c9, da, db, dc int32
	var dd, de, am, u, df, dg, dh, di, dj, dk, dl, dm, an, D, dn, do int32
	var dp, dq, dr, ds, ao, A, dt, du, dv, dw, dx, dy, dz, ap, E, dA int32
	var dB, dC, dD, dE, dF, aq, F, dG, dH, dI, dJ, dK, dL, ar, L, dM int32
	var dN, dO, dP, dQ, as, N, dR, dS, dT, dU, dV, at, G, dW, dX, dY int32
	var dZ, d0, d1, au, d, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, av, l, el, em, en, eo, ep, eq int32
	var er, es, et, eu, aw, s, ev, ew, ex, ey, ez, eA, eB, eC, eD, ax int32
	var O, eE, eF, eG, eH, eI, ay, P, eJ, eK, eL, eM, eN, az, H, eO int32
	var eP, eQ, eR, eS, eT, aA, Q, eU, eV, eW, eX, eY, aB, v, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, aC, I, e7, aD, e8, e9, fa, aE, w, fb int32
	var fc, aF, fd, fe, ff, fg, aG, x, fh, fi, aH, fj, fk, fl, fm, aI int32
	var n, fn, fo, fp, fq, aJ, fr, fs, ft, fu, aK, i, fv, fw, fx, fy int32
	var fz, aL, aM, fA, fB, fC, fD, aN, y, fE, fF, fG, aO, fH, fI, fJ int32
	var fK, aP, R, fL, fM, fN, fO, fP, aQ, aR, aS, T, aT, U, aU, aV int32
	var S int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	aW = m.G0
	b = aW - 240
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	e = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	W = Fn8279(m, b+156, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = W
	if W == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[143])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[149])))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150])))
	X = Fn8279(m, b+152, b+160, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[151]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	Y = Fn8279(m, b+148, b+160, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	Z = Fn8279(m, b+144, b+160, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	aa = Fn8279(m, b+140, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172]))) = aa
	if aa == 0 {
		goto a
	}
	B = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	ab = Fn8279(m, b+136, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177]))) = ab
	if ab == 0 {
		goto a
	}
	C = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	ac = Fn8279(m, b+132, b+160, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1
	fQ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143])))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	ad = Fn8279(m, b+128, b+160, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	ae = Fn8279(m, b+124, b+160, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194]))) = ae
	if ae == 0 {
		goto a
	}
	h = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	fS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = fS
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cp
	af = Fn8279(m, b+120, b+160, co, cn, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	ag = Fn8279(m, b+116, b+160, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[149])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[150])))
	ah = Fn8279(m, b+112, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[209]))) = ah
	if ah == 0 {
		goto a
	}
	q = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211])))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	ai = Fn8279(m, b+108, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	aj = Fn8279(m, b+104, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218]))) = aj
	if aj == 0 {
		goto a
	}
	k = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	al = Fn8279(m, b+100, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[225])))
	am = Fn8279(m, b+96, b+160, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229])))
	an = Fn8279(m, b+92, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[230]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[143])))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[232])))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[233])))
	ao = Fn8279(m, b+88, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[237])))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	ap = Fn8279(m, b+84, b+160, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[239]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[241])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[242])))
	aq = Fn8279(m, b+80, b+160, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[243]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[143])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[246])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[247])))
	ar = Fn8279(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[248]))) = ar
	if ar == 0 {
		goto a
	}
	L = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[143])))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[250])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[251])))
	as = Fn8279(m, b+72, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[252]))) = as
	if as == 0 {
		goto a
	}
	N = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
	dU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[254])))
	dV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[255])))
	at = Fn8279(m, b+68, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[256]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[143])))
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[259])))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260])))
	au = Fn8279(m, b+64, b+160, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[261]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	fT = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fT
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	av = Fn8279(m, b+60, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[284])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	aw = Fn8279(m, b+56, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286]))) = aw
	if aw == 0 {
		goto a
	}
	s = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[290])))
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	ax = Fn8279(m, b+52, b+160, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292]))) = ax
	if ax == 0 {
		goto a
	}
	O = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[143])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[294])))
	eI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[295])))
	ay = Fn8279(m, b+48, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[296]))) = ay
	if ay == 0 {
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[143])))
	eM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[298])))
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[295])))
	az = Fn8279(m, b+44, b+160, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[299]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[143])))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[302])))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[295])))
	aA = Fn8279(m, b+40, b+160, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[303]))) = aA
	if aA == 0 {
		goto a
	}
	Q = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[305])))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[295])))
	aB = Fn8279(m, b+36, b+160, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[306]))) = aB
	if aB == 0 {
		goto a
	}
	v = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[309])))
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[310])))
	aC = Fn8279(m, b+32, b+160, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[311]))) = aC
	if aC == 0 {
		goto a
	}
	I = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e7
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e8
	fU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(fU, int64(32))
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	fa = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[314])))
	aE = Fn8279(m, b+28, b+160, e9, aD, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[315]))) = aE
	if aE == 0 {
		goto a
	}
	w = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fb
	fV = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fV
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fc
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[318])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[319])))
	aG = Fn8279(m, b+24, b+160, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[320]))) = aG
	if aG == 0 {
		goto a
	}
	x = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fh
	fW = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fW
	fi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fi
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	fj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143])))
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[322])))
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[323])))
	aI = Fn8279(m, b+20, b+160, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[324]))) = aI
	if aI == 0 {
		goto a
	}
	n = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fn
	fX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fX
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fq
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[327])))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[328])))
	aK = Fn8279(m, b+16, b+160, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[329]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fv
	fY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fY
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fz
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	aN = Fn8279(m, b+12, b+160, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[298])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[337])))
	aP = Fn8279(m, b+8, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[338]))) = aP
	if aP == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143])))
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[305])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[340])))
	aQ = Fn8279(m, b+4, b+160, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[341]))) = aQ
	if aQ == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		S = 0
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	T = 0
	if aS == T {
		aV = T
		goto c
	}
	S = T
b:
	m.G0 = b + 240
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aV
	goto b
a:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		S = V
		goto b
	}
	U = -1
	aU = aT + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		S = U
		goto b
	}
	aV = U
	goto c
}
