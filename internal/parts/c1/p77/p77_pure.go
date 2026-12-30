//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p76"
	"unsafe"
)

func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, ek, el, em, en, bd, be int64
	var eo, b, aF, ep, am, bf, aG, bg, aH, bh, aI, bi, aJ, bj, aK, eq int32
	var er, aL, bk, aM, bl, aN, bm, aO, bn, an, es, et, eu, aP, ev, ew int32
	var bo, bp, aQ, bq, aR, ex, br, bs, aS, I, J, ey, ez, eA, eB, bt int32
	var bu, bv, n, e, eC, eD, aT, eE, X, bw, bx, eF, eG, eH, by, k int32
	var eI, eJ, aU, aV, bz, bA, bB, bC, Y, K, bD, bE, bF, h, bG, bH int32
	var bI, bJ, bK, eK, aW, eL, Z, bL, bM, eM, eN, eO, bN, u, bO, bP int32
	var bQ, bR, bS, eP, eQ, bT, aX, bU, bV, bW, bX, eR, eS, eT, eU, eV int32
	var eW, eX, eY, aa, aY, bY, bZ, eZ, aZ, e0, ab, b0, b1, e1, e2, e3 int32
	var b2, v, b3, b4, b5, b6, b7, e4, a0, e5, ac, b8, b9, e6, e7, e8 int32
	var ca, l, e9, fa, a1, a2, cb, cc, cd, ce, ad, cf, L, cg, ch, i int32
	var ci, cj, ck, cl, ao, cm, fb, fc, fd, fe, cn, co, cp, cq, cr, cs int32
	var ct, ap, aq, cu, cv, cw, cx, cy, cz, c, cA, ff, fg, N, a3, cB int32
	var cC, cD, fh, fi, fj, fk, fl, fm, fn, fo, cE, cF, fp, O, w, cG int32
	var fq, fr, cH, a4, cI, cJ, cK, fs, ft, fu, fv, fw, fx, fy, fz, ae int32
	var cL, x, cM, f, cN, cO, cP, cQ, cR, cS, cT, cU, fA, a5, fB, af int32
	var cV, cW, fC, fD, fE, cX, g, cY, fF, a6, fG, ag, cZ, c0, fH, fI int32
	var fJ, c1, j, c2, c3, c4, c5, fK, fL, fM, fN, y, c6, c7, fO, fP int32
	var a7, a8, c8, c9, da, db, ah, P, dc, dd, de, d, df, dg, dh, di int32
	var dj, dk, dl, fQ, fR, dm, a9, dn, do, dp, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, ai, o, aj, ar, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var ba, Q, z, A, B, C, D, dA, dB, dC, dD, p, q, r, s, bb int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, R, S, T, U, dM, V, W, dN int32
	var as, at, au, av, dO, dP, dQ, dR, E, F, G, H, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, t, aw, d0, d1, ax, d2, d3, ay, d4, d5, az, d6 int32
	var d7, ak, aA, f0, f1, f2, aB, d8, d9, aC, ea, eb, aD, ec, ed, aE int32
	var ee, ef, eg, al int32
	var eh, f3, ei, ej float64
	_, _ = eu, f2
	bc = 0
	eo = m.G0
	b = eo - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	aF = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	ek = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	if l3 == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto e
	}
	if am == 0 {
		goto E
	}
	bf = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 51069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 26280
	es = m.G26
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, an+98397, b)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ea {
		goto p
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eb
	if eb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ec {
		goto q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ed
	if ed != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	eg = m.G1
	Fn508(m, eg+51053, 563, eg+2099)
	a = m.M
	al = 0
g:
	m.G0 = b + 112
	return al
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d8 {
		goto f
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d9
	if d9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 51069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 26280
	f0 = m.G26
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aA+98397, b+32)
	a = m.M
	goto e
au:
	ak = J + 2
	goto b
av:
	ak = J + 3
	goto b
h:
	bv = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	aT = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	eE = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aT, eE)
	a = m.M
	if X == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		k = X
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bw + 1
	k = X
I:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eJ = m.G32
	if eI == eJ {
		goto ax
	}
	Y = k
	K = 0
	bD = b + 68
	bE = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	bF = 0
	h = Fn492(m, Y, bD, bE, bF)
	a = m.M
	if K == bF {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	if h == 0 {
		goto t
	}
	bK = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5])))
	eL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aW, eL)
	a = m.M
	if Z == 0 {
		goto az
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		u = Z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL + 1
	u = Z
K:
	bO = 0
	bP = m.Env.PySequence_Contains(m, u, h)
	a = m.M
	if bO <= bP {
		goto aA
	}
	dx = u
	dy = bO
	dz = 565
aB:
	ba = 0
	Q = dx
	z = dy
	A = ba
	B = ba
	C = ba
	D = dz
u:
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	if A == 0 {
		p = z
		q = B
		r = C
		s = D
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		p = z
		q = B
		r = C
		s = D
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		p = z
		q = B
		r = C
		s = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = z
	q = B
	r = C
	s = D
i:
	bb = 0
	if p == bb {
		R = bb
		S = q
		T = r
		U = s
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		R = bb
		S = q
		T = r
		U = s
		goto c
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	dG = 0
	if dF != 0 {
		R = dG
		S = q
		T = r
		U = s
		goto c
	}
	dH = p
	dI = dG
	dJ = q
	dK = r
	dL = s
aC:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	R = dI
	S = dJ
	T = dK
	U = dL
c:
	dM = m.G1
	Fn508(m, dM+51053, U, dM+2099)
	a = m.M
	dP = R
	dQ = S
	dR = T
aD:
	E = 0
	F = dP
	G = dQ
	H = dR
v:
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if G == 0 {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		goto w
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dV
	if dV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if F == 0 {
		t = E
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		t = E
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		t = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = E
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		goto y
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		goto z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto A
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d4 {
		goto A
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d5
	if d5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		al = t
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d6 {
		al = t
		goto g
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d7
	if d7 != 0 {
		al = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	al = t
	goto g
N:
	bo = 0
	bp = (bo - l2) & 3
	if bp == bo {
		aS = l2
		goto aE
	}
	aQ = b + 96 + l2<<2
	bq = bp
	aR = l2
aF:
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ex == 0 {
		ak = aR
		goto b
	}
	br = aR + 1
	bs = bq + -1
	if bs != 0 {
		aQ = aQ + 4
		bq = bs
		aR = br
		goto aF
	}
	aS = br
aE:
	if uint32(l2+-1) < 3 {
		goto h
	}
	I = b + 96 + aS<<2
	J = aS
aG:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if ey == 0 {
		ak = J
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ez != 0 {
		goto aH
	}
	ak = J + 1
	goto b
ar:
	aP = 0
	ev = m.G1
	ew = Fn641(m, l3, bf, b+64, aP, b+96, l2, am, ev+51069, aP)
	a = m.M
	if ew < aP {
		goto e
	}
	goto N
E:
	if l2 != 4 {
		goto at
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bk {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bk + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = 0
	eq = m.G1
	er = Fn641(m, l3, bf, b+64, aK, b+96, l2, am, eq+51069, aK)
	a = m.M
	if er < aK {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto N
G:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	goto F
H:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bh {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bh + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	goto G
as:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto H
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eA == 0 {
		goto au
	}
	eB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eB == 0 {
		goto av
	}
	bt = 4
	bu = J + bt
	if bu != bt {
		I = I + 16
		J = bu
		goto aG
	}
	goto h
k:
	dO = m.G1
	Fn508(m, dO+51053, as, dO+2099)
	a = m.M
	dP = at
	dQ = au
	dR = av
	goto aD
a:
	dN = 0
	as = V
	at = W
	au = dN
	av = dN
	goto k
O:
	V = 565
	W = 0
	goto a
P:
	V = 567
	W = 0
	goto a
Q:
	V = 568
	W = 0
	goto a
R:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if cv == 0 {
		goto aQ
	}
	cy = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if cy == 0 {
		V = cm
		W = ao
		goto a
	}
	c = cy
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G11
	fg = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[6])))
	if cA != ff {
		goto aS
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a3&1 == 0 {
		goto aT
	}
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cB {
		w = N
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cB + 1
	w = N
T:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = m.G11
	fr = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[6])))
	if cG != fq {
		goto aU
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4&1 == 0 {
		goto aV
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		x = c
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
	x = c
U:
	cM = 0
	f = Fn680(m, w, x, cM)
	a = m.M
	if f != 0 {
		goto aW
	}
	cN = x
	cO = cM
	cP = 569
aX:
	Q = w
	z = cN
	A = cO
	B = c
	C = 0
	D = cP
	goto u
l:
	cu = 0
	E = ap
	F = cu
	G = aq
	H = cu
	goto v
t:
	ct = m.G1
	Fn508(m, ct+51053, 564, ct+2099)
	a = m.M
	t = 0
	goto j
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aY
	}
	eF = m.G8
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bx, eG)
	a = m.M
	if eH == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	by = Fn509(m, aT)
	a = m.M
	if by == 0 {
		goto t
	}
	k = by
	goto I
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aZ:
	bA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bA + 1
a0:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto V
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	Y = aU
	K = aV
	bD = b + 64
	bE = 2
	goto ay
az:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto a1
	}
	eM = m.G8
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bM, eN)
	a = m.M
	if eO == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bN = Fn509(m, aW)
	a = m.M
	if bN == 0 {
		goto O
	}
	u = bN
	goto K
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if bP != 1 {
		goto a2
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eP = m.G11
	eQ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[6])))
	if bS != eP {
		goto a3
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aX&1 == 0 {
		goto a4
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		ap = e
		aq = bU
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
	ap = e
	aq = bU
	goto l
a2:
	bZ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[7])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, aZ, e0)
	a = m.M
	if ab == 0 {
		goto a5
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		v = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0 + 1
	v = ab
X:
	b3 = 0
	b4 = m.Env.PySequence_Contains(m, v, h)
	a = m.M
	if b3 <= b4 {
		goto a6
	}
	dx = v
	dy = b3
	dz = 567
	goto aB
m:
	aY = 0
	if aa == aY {
		goto a7
	}
	bY = 0
	E = aa
	F = aY
	G = bY
	H = bY
	goto v
a3:
	eW = m.G12
	if bS != eW {
		goto a8
	}
	eh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eX = m.Env.PyFloat_FromDouble(m, base.F64_add(eh, eh))
	a = m.M
	aa = eX
	goto m
a4:
	if aX&-8 != 8 {
		goto a9
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aX&2 != 0 {
		goto ba
	}
	bX = bW
bb:
	eR = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bX)<<1)
	a = m.M
	aa = eR
	goto m
a9:
	eS = m.G11
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	eV = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, e, bT)
	a = m.M
	aa = eV
	goto m
ba:
	bX = 0 - bW
	goto bb
a8:
	eY = m.Env.PyNumber_Multiply(m, e, bT)
	a = m.M
	aa = eY
	goto m
a7:
	V = 566
	W = aY
	goto a
a5:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto bc
	}
	e1 = m.G8
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, b1, e2)
	a = m.M
	if e3 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b2 = Fn509(m, aZ)
	a = m.M
	if b2 == 0 {
		goto P
	}
	v = b2
	goto X
a6:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	if b4 != 1 {
		goto bd
	}
	b7 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[8])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a0, e5)
	a = m.M
	if ac == 0 {
		goto be
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		l = ac
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
	l = ac
Z:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fa = m.G32
	if e9 == fa {
		goto bf
	}
	ad = l
	cf = b + 68
	L = 0
	cg = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	ch = 0
	i = Fn492(m, ad, cf, cg, ch)
	a = m.M
	if L == ch {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		goto aa
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl
	if cl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	ao = 0
	cm = 568
	if i == ao {
		V = cm
		W = ao
		goto a
	}
	fb = m.G33
	if i == fb {
		goto ab
	}
	fc = m.G34
	if i == fc {
		goto ab
	}
	fd = m.G5
	if i != fd {
		goto bh
	}
ab:
	fe = m.G33
	cv = base.B2i32(i == fe)
	goto R
bd:
	cp = 0
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		ap = cq
		aq = cp
		goto l
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	ap = cs
	aq = cp
	goto l
be:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto bi
	}
	e6 = m.G8
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, b9, e7)
	a = m.M
	if e8 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	ca = Fn509(m, a0)
	a = m.M
	if ca == 0 {
		goto Q
	}
	l = ca
	goto Z
bf:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cb {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb + 1
bj:
	cc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cc + 1
bk:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto ac
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	ad = a1
	cf = b + 64
	L = a2
	cg = 2
	goto bg
bh:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cn <= co {
		cv = co
		goto R
	}
	p = i
	q = 0
	r = cn
	s = 568
	goto i
aQ:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
bl:
	c = e
	goto aR
d:
	if O != 0 {
		w = O
		goto T
	}
	as = 569
	at = ao
	au = c
	av = 0
	goto k
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cC != 0 {
		goto bn
	}
	cF = cE
bo:
	fp = m.Env.PyLong_FromLong(m, cF+2)
	a = m.M
	O = fp
	goto d
aS:
	fm = m.G12
	if cA != fm {
		goto bp
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	fn = m.Env.PyFloat_FromDouble(m, base.F64_add(f3, float64(2)))
	a = m.M
	O = fn
	goto d
aT:
	cC = a3 & 2
	cD = int32(uint32(a3) >> 3)
	if cD == 1 {
		goto bm
	}
	if cD != 2 {
		goto bq
	}
	em = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	en = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	bd = em<<30 | en
	if cC != 0 {
		goto br
	}
	be = bd
bs:
	fh = m.Env.PyLong_FromLongLong(m, be+2)
	a = m.M
	O = fh
	goto d
bq:
	fi = m.G11
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+48))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, n, N)
	a = m.M
	O = fl
	goto d
br:
	be = 0 - bd
	goto bs
bp:
	fo = m.Env.PyNumber_Add(m, n, N)
	a = m.M
	O = fo
	goto d
bn:
	cF = 0 - cE
	goto bo
aW:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto ad
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	cU = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[9])))
	fB = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fA, a5, fB)
	a = m.M
	if af == 0 {
		goto bt
	}
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cV {
		g = af
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cV + 1
	g = af
af:
	cY = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[3])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[10])))
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a6, fG)
	a = m.M
	if ag == 0 {
		goto bu
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		j = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ + 1
	j = ag
ag:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(c2)+56))
	if c4 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if c5 == 0 {
		goto ah
	}
	fK = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, j, h)
	a = m.M
	y = fK
ai:
	if y != 0 {
		goto bv
	}
	Q = g
	z = 0
	A = j
	B = c
	C = f
	D = 570
	goto u
n:
	if ae != 0 {
		x = ae
		goto U
	}
	cL = 0
	cN = cL
	cO = cL
	cP = 569
	goto aX
aU:
	fx = m.G12
	if cG != fx {
		goto bw
	}
	ei = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fy = m.Env.PyFloat_FromDouble(m, base.F64_add(ei, ei))
	a = m.M
	ae = fy
	goto n
aV:
	if a4&-8 != 8 {
		goto bx
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4&2 != 0 {
		goto by
	}
	cK = cJ
bz:
	fs = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cK)<<1)
	a = m.M
	ae = fs
	goto n
bx:
	ft = m.G11
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	fw = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	ae = fw
	goto n
by:
	cK = 0 - cJ
	goto bz
bw:
	fz = m.Env.PyNumber_Multiply(m, c, cH)
	a = m.M
	ae = fz
	goto n
C:
	as = 570
	at = 0
	au = c
	av = f
	goto k
bt:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bA
	}
	fC = m.G8
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cW, fD)
	a = m.M
	if fE == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cX = Fn509(m, a5)
	a = m.M
	if cX == 0 {
		goto C
	}
	g = cX
	goto af
aj:
	dw = 0
	Q = g
	z = dw
	A = dw
	B = c
	C = f
	D = 570
	goto u
bu:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bB
	}
	fH = m.G8
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, c0, fI)
	a = m.M
	if fJ == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	c1 = Fn509(m, a6)
	a = m.M
	if c1 == 0 {
		goto aj
	}
	j = c1
	goto ag
ah:
	if c3 == 0 {
		goto bC
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if fL != 0 {
		fM = Fn660(m, j, h)
		a = m.M
		y = fM
		goto ai
	}
bC:
	fN = Fn661(m, j, h)
	a = m.M
	y = fN
	goto ai
bv:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	fO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fP = m.G32
	if fO == fP {
		goto bD
	}
	ah = g
	P = 0
	dc = b + 68
	dd = -2147483647
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	de = 0
	d = Fn492(m, ah, dc, dd, de)
	a = m.M
	if P == de {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	if d == 0 {
		goto C
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = m.G11
	fR = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[6])))
	if dl != fQ {
		goto bF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto bG
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		o = d
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn + 1
	o = d
an:
	aj = Fn680(m, f, o, 1)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if aj == 0 {
		goto bH
	}
	if 1073741823 < ar {
		goto ao
	}
	dq = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt + 1
bI:
	E = aj
	F = d
	G = c
	H = aj
	goto v
bD:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c8 + 1
bJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c9 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c9 + 1
bK:
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	ah = a7
	P = a8
	dc = b + 64
	dd = 2
	goto bE
o:
	if ai != 0 {
		o = ai
		goto an
	}
	as = 571
	at = d
	au = c
	av = f
	goto k
bF:
	fX = m.G12
	if dl != fX {
		goto bL
	}
	ej = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fY = m.Env.PyFloat_FromDouble(m, base.F64_add(ej, ej))
	a = m.M
	ai = fY
	goto o
bG:
	if a9&-8 != 8 {
		goto bM
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a9&2 != 0 {
		goto bN
	}
	dp = do
bO:
	fS = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dp)<<1)
	a = m.M
	ai = fS
	goto o
bM:
	fT = m.G11
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	fW = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, dm, d)
	a = m.M
	ai = fW
	goto o
bN:
	dp = 0 - do
	goto bO
bL:
	fZ = m.Env.PyNumber_Multiply(m, dm, d)
	a = m.M
	ai = fZ
	goto o
bH:
	if 1073741823 < ar {
		R = d
		S = c
		T = f
		U = 571
		goto c
	}
	du = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	dv = 571
	if du != 0 {
		R = d
		S = c
		T = f
		U = dv
		goto c
	}
	dH = o
	dI = d
	dJ = c
	dK = f
	dL = dv
	goto aC
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, dl, c, dm, au, av, aG, dn, do, J, ad, dp, dq, dr, ae, aH int32
	var b, aw, f, ds, aI, dt, aJ, du, dv, s, dw, aK, dx, aL, dy, dz int32
	var K, af, ax, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, dA, aV, dB int32
	var aW, dC, dD, j, dE, aX, dF, aY, dG, dH, u, aZ, a0, a1, a2, dI int32
	var dJ, dK, dL, v, a3, a4, a5, a6, dM, a7, dN, a8, dO, dP, L, ay int32
	var a9, ba, bb, bc, bd, dQ, ag, dR, be, dS, dT, g, bf, dU, dV, P int32
	var az, bg, bh, bi, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bj, d5, d6 int32
	var k, d7, bk, d8, bl, d9, ea, w, bm, bn, bo, bp, eb, ec, ed, ee int32
	var d, bq, br, bs, bt, bu, ef, bv, eg, eh, ei, ej, U, aA, bw, bx int32
	var ek, by, el, em, en, eo, ep, bz, eq, bA, er, V, bB, es, bC, bD int32
	var bE, et, ah, bF, bG, bH, bI, eu, ev, x, bJ, bK, bL, ai, bM, ew int32
	var ex, ey, bN, ez, bO, eA, eB, l, eC, bP, eD, bQ, eE, eF, y, bR int32
	var bS, bT, bU, eG, eH, eI, eJ, e, bV, bW, bX, bY, bZ, eK, b0, eL int32
	var eM, eN, eO, W, aB, b1, b2, eP, b3, eQ, eR, eS, eT, eU, b4, eV int32
	var b5, eW, X, eX, b6, Y, b7, b8, eY, aj, eZ, b9, e0, e1, h, ca int32
	var cb, e2, e3, t, cc, cd, e4, e5, ce, ak, cf, e6, cg, e7, e8, e9 int32
	var aC, al, ch, ci, cj, ck, cl, cm, fa, cn, fb, fc, n, fd, co, fe int32
	var cp, ff, fg, z, cq, aD, cr, cs, ct, cu, fh, fi, fj, fk, A, cv int32
	var cw, cx, cy, fl, cz, fm, cA, fn, fo, N, cB, cC, cD, cE, cF, cG int32
	var cH, cI, fp, cJ, fq, cK, fr, fs, Q, ft, fu, B, cL, cM, cN, cO int32
	var cP, am, cQ, fv, fw, cR, cS, cT, cU, cV, cW, cX, R, F, cY, cZ int32
	var fx, c0, fy, c1, fz, fA, c2, c3, c4, an, ao, ap, aq, o, p, q int32
	var r, c5, c6, Z, aa, ab, C, D, E, c7, c8, S, T, G, H, c9 int32
	var da, i, db, fB, aE, ar, dc, dd, I, as, de, df, dg, dh, at, fC int32
	var fD, fE, di, ac int32
	var fF, fG, fH, dj, dk int64
	var fI float64
	_, _ = dr, fE
	aF = 0
	dl = m.G0
	c = dl - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	dm = m.G1
	fF = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fF
	if l3 == aF {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto e
	}
	if au == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 7179
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at + 99017
	fC = m.G26
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, at+98397, c)
	a = m.M
e:
	di = m.G1
	Fn1421(m, di+7148, 495, di+2539)
	a = m.M
	ac = 0
i:
	m.G0 = c + 64
	return ac
al:
	if J == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
s:
	aw = 0
	f = m.Env.PyList_New(m, aw)
	a = m.M
	if f == aw {
		goto am
	}
b:
	ds = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[12])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aJ == 0 {
		goto an
	}
	du = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, b, aI)
	a = m.M
	s = du
ao:
	if s != 0 {
		goto ap
	}
	i = 504
a:
	db = m.G1
	Fn1421(m, db+7148, i, db+2539)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = fB
	ar = 0
aq:
	if 1073741823 < aE {
		I = ar
		goto j
	}
	dc = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		I = ar
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = ar
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if as == 0 {
		ac = I
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		ac = I
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		ac = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ac = I
	goto i
u:
	if l2 != 1 {
		goto ak
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	b = ae
	goto s
v:
	dn = m.G1
	do = Fn1462(m, l3, l1+l2<<2, c+56, c+52, l2, au, dn+7179)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if do < 0 {
		goto al
	}
	if l2 != 0 {
		b = J
		goto s
	}
	if J != 0 {
		b = J
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad + 7179
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad + 99017
	dp = m.G26
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ad+98397, c+32)
	a = m.M
	goto e
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	goto v
am:
	dd = m.G1
	Fn1421(m, dd+7148, 502, dd+2539)
	a = m.M
	I = aw
	goto j
f:
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c9 {
		i = H
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	if da != 0 {
		i = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	goto a
g:
	if S == 0 {
		i = T
		goto a
	}
	G = S
	H = T
	goto f
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		S = C
		T = E
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		S = C
		T = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	S = C
	T = E
	goto g
k:
	if aa == 0 {
		S = Z
		T = ab
		goto g
	}
	C = Z
	D = aa
	E = ab
	goto d
c:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		Z = o
		aa = q
		ab = r
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		Z = o
		aa = q
		ab = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Z = o
	aa = q
	ab = r
	goto k
at:
	o = 0
	p = ao
	q = ap
	r = aq
	goto c
an:
	dv = m.Env.PyObject_GetAttr(m, b, aI)
	a = m.M
	s = dv
	goto ao
ap:
	dw = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[13])))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if aL == 0 {
		goto au
	}
	dy = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	K = dy
av:
	af = 504
	ax = 0
	if K != 0 {
		goto aw
	}
	o = ax
	p = s
	q = 0
	r = af
	goto c
au:
	dz = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	K = dz
	goto av
aw:
	aM = m.Env.PyObject_Size(m, K)
	a = m.M
	if aM == -1 {
		o = ax
		p = s
		q = K
		r = af
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	O = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if O == 0 {
		o = ax
		p = s
		q = 0
		r = af
		goto c
	}
	aP = 0
	aQ = Fn1491(m, s, O)
	a = m.M
	if aQ < aP {
		o = aP
		p = s
		q = O
		r = af
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	if aQ == 0 {
		goto z
	}
	dA = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[13])))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if aW == 0 {
		goto ax
	}
	dC = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, b, aV)
	a = m.M
	j = dC
ay:
	if j != 0 {
		goto az
	}
	i = 505
	goto a
l:
	goto at
m:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto b
t:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto A
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	fx = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[12])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if c1 == 0 {
		goto aA
	}
	fz = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, b, c0, F)
	a = m.M
	c2 = fz
aB:
	if 0 <= c2 {
		goto aC
	}
	G = F
	H = 506
	goto f
h:
	if R != 0 {
		F = R
		goto t
	}
	ao = g
	ap = 0
	aq = 506
	goto l
B:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto b
	}
	an = x
	goto m
C:
	o = h
	p = t
	q = cV
	r = 510
	goto c
D:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto b
	}
	an = B
	goto m
z:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cR <= 1073741823 {
		goto aD
	}
	I = f
	goto j
ax:
	dD = m.Env.PyObject_GetAttr(m, b, aV)
	a = m.M
	j = dD
	goto ay
az:
	dE = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[12])))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if aY == 0 {
		goto aE
	}
	dG = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, b, aX)
	a = m.M
	u = dG
aF:
	if u != 0 {
		goto aG
	}
	C = 0
	D = j
	E = 505
	goto d
aE:
	dH = m.Env.PyObject_GetAttr(m, b, aX)
	a = m.M
	u = dH
	goto aF
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto E
	}
	dI = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, j, u)
	a = m.M
	v = dI
F:
	if v != 0 {
		goto aH
	}
	ao = u
	ap = j
	aq = 505
	goto l
E:
	if a0 == 0 {
		goto aI
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if dJ != 0 {
		dK = Fn1503(m, j, u)
		a = m.M
		v = dK
		goto F
	}
aI:
	dL = Fn1504(m, j, u)
	a = m.M
	v = dL
	goto F
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	dM = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[14])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if a8 == 0 {
		goto aJ
	}
	dO = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	L = dO
aK:
	if L != 0 {
		goto aL
	}
	G = v
	H = 505
	goto f
aJ:
	dP = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	L = dP
	goto aK
aL:
	ay = 0
	a9 = m.Env.PySequence_Contains(m, L, v)
	a = m.M
	if !(ay <= a9) {
		o = v
		p = L
		q = ay
		r = 505
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if a9 != 1 {
		goto aM
	}
	dR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[12])))
	if ag == 0 {
		goto aN
	}
	dS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, be)
	a = m.M
	g = dS
aO:
	if g != 0 {
		goto aP
	}
	i = 506
	goto a
n:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if ah == 0 {
		goto aQ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bH + 1
aR:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bI
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, ev, c+56, int32(-2147483647), bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
L:
	if x != 0 {
		goto aS
	}
	i = 508
	goto a
aT:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bh != 0 {
		goto aU
	}
	bE = bD
aV:
	et = m.Env.PyLong_FromLong(m, bE+1)
	a = m.M
	R = et
	goto h
aM:
	d4 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[13])))
	if ag == 0 {
		goto aW
	}
	d5 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, bj)
	a = m.M
	k = d5
aX:
	if k != 0 {
		goto aY
	}
	i = 507
	goto a
aN:
	dT = m.Env.PyObject_GetAttr(m, b, be)
	a = m.M
	g = dT
	goto aO
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G11
	dV = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[16])))
	if bf != dU {
		goto aZ
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az&1 == 0 {
		goto a0
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		F = P
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bg + 1
	F = P
	goto t
aZ:
	d1 = m.G12
	if bf != d1 {
		goto a1
	}
	fI = *(*float64)(unsafe.Add(a, uint32(g)+8))
	d2 = m.Env.PyFloat_FromDouble(m, base.F64_add(fI, float64(1)))
	a = m.M
	R = d2
	goto h
a0:
	bh = az & 2
	bi = int32(uint32(az) >> 3)
	if bi == 1 {
		goto aT
	}
	if bi != 2 {
		goto a2
	}
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	dj = fG<<30 | fH
	if bh != 0 {
		goto a3
	}
	dk = dj
a4:
	dW = m.Env.PyLong_FromLongLong(m, dk+1)
	a = m.M
	R = dW
	goto h
a2:
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	R = d0
	goto h
a3:
	dk = 0 - dj
	goto a4
a1:
	d3 = m.Env.PyNumber_InPlaceAdd(m, g, P)
	a = m.M
	R = d3
	goto h
aW:
	d6 = m.Env.PyObject_GetAttr(m, b, bj)
	a = m.M
	k = d6
	goto aX
aY:
	d7 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[12])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bl == 0 {
		goto a5
	}
	d9 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, b, bk)
	a = m.M
	w = d9
a6:
	if w != 0 {
		goto a7
	}
	G = k
	H = 507
	goto f
a5:
	ea = m.Env.PyObject_GetAttr(m, b, bk)
	a = m.M
	w = ea
	goto a6
a7:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	if bo == 0 {
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto M
	}
	eb = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, k, w)
	a = m.M
	d = eb
N:
	if d != 0 {
		goto a8
	}
	o = k
	p = w
	q = ay
	r = 507
	goto c
M:
	if bn == 0 {
		goto a9
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if ec != 0 {
		ed = Fn1503(m, k, w)
		a = m.M
		d = ed
		goto N
	}
a9:
	ee = Fn1504(m, k, w)
	a = m.M
	d = ee
	goto N
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	bu = 1
	ef = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[17])))
	if d == bv {
		ah = bu
		goto n
	}
	eg = m.G5
	if d == eg {
		goto Q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = m.G15
	if eh != ei {
		goto ba
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej != 1 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = U & 32
	bw = int32(uint32(U)>>2) & 7
	if bw == 1 {
		goto bb
	}
	if bw != 2 {
		goto bc
	}
	if aA == 0 {
		goto bd
	}
	if U&64 != 0 {
		goto be
	}
	bx = 28
bf:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(d+bx))))
	V = ek
o:
	if V == 34 {
		ah = bu
		goto n
	}
Q:
	ah = 0
	goto n
ba:
	bB = 0
	es = m.Env.PyObject_RichCompare(m, d, bv, int32(2))
	a = m.M
	bC = Fn1480(m, es)
	a = m.M
	if bB <= bC {
		ah = bC
		goto n
	}
	Z = bB
	aa = d
	ab = 507
	goto k
bc:
	if aA == 0 {
		goto bg
	}
	if U&64 != 0 {
		goto bh
	}
	bz = 28
bi:
	bA = d + bz
bj:
	er = *(*int32)(unsafe.Add(a, uint32(bA)))
	V = er
	goto o
bd:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo))))
	V = ep
	goto o
bb:
	if aA == 0 {
		goto bk
	}
	if U&64 != 0 {
		goto bl
	}
	by = 28
bm:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d+by))))
	V = el
	goto o
be:
	bx = 20
	goto bf
bk:
	em = *(*int32)(unsafe.Add(a, uint32(d)+28))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	V = en
	goto o
bl:
	by = 20
	goto bm
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = eq
	goto bj
bh:
	bz = 20
	goto bi
aU:
	bE = 0 - bD
	goto aV
aQ:
	ey = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[13])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bO == 0 {
		goto bn
	}
	eA = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, b, bN)
	a = m.M
	l = eA
bo:
	if l != 0 {
		goto bp
	}
	i = 509
	goto a
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bL <= ai {
		goto R
	}
	if ai <= bL>>1 {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai + 1
	ew = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+ai<<2))) = x
	goto B
R:
	ex = m.Env.PyList_Append(m, f, x)
	a = m.M
	if ex != -1 {
		goto B
	}
	C = 0
	D = x
	E = 508
	goto d
bn:
	eB = m.Env.PyObject_GetAttr(m, b, bN)
	a = m.M
	l = eB
	goto bo
bp:
	eC = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[12])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bQ == 0 {
		goto br
	}
	eE = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, b, bP)
	a = m.M
	y = eE
bs:
	if y != 0 {
		goto bt
	}
	C = 0
	D = l
	E = 509
	goto d
br:
	eF = m.Env.PyObject_GetAttr(m, b, bP)
	a = m.M
	y = eF
	goto bs
bt:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bT == 0 {
		goto S
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto S
	}
	eG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	e = eG
T:
	if e != 0 {
		goto bu
	}
	ao = y
	ap = l
	aq = 509
	goto l
S:
	if bS == 0 {
		goto bv
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if eH != 0 {
		eI = Fn1503(m, l, y)
		a = m.M
		e = eI
		goto T
	}
bv:
	eJ = Fn1504(m, l, y)
	a = m.M
	e = eJ
	goto T
bu:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	bZ = 1
	eK = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[18])))
	if e == b0 {
		Y = bZ
		goto p
	}
	eL = m.G5
	if e != eL {
		goto bw
	}
	Y = 0
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if Y == 0 {
		goto bx
	}
	eZ = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[19])))
	if aj == 0 {
		goto by
	}
	e0 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, b9)
	a = m.M
	h = e0
bz:
	if h != 0 {
		goto bA
	}
	i = 510
	goto a
bw:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G15
	if eM != eN {
		goto bB
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eO != 1 {
		goto bC
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = W & 32
	b1 = int32(uint32(W)>>2) & 7
	if b1 == 1 {
		goto bD
	}
	if b1 != 2 {
		goto bE
	}
	if aB == 0 {
		goto bF
	}
	if W&64 != 0 {
		goto bG
	}
	b2 = 28
bH:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(e+b2))))
	X = eP
q:
	if X == 40 {
		Y = bZ
		goto p
	}
bC:
	Y = 0
	goto p
bB:
	eX = m.Env.PyObject_RichCompare(m, e, b0, int32(2))
	a = m.M
	b6 = Fn1480(m, eX)
	a = m.M
	if b6 < 0 {
		S = e
		T = 509
		goto g
	}
	Y = b6
	goto p
bE:
	if aB == 0 {
		goto bI
	}
	if W&64 != 0 {
		goto bJ
	}
	b4 = 28
bK:
	b5 = e + b4
bL:
	eW = *(*int32)(unsafe.Add(a, uint32(b5)))
	X = eW
	goto q
bF:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	X = eU
	goto q
bD:
	if aB == 0 {
		goto bM
	}
	if W&64 != 0 {
		goto bN
	}
	b3 = 28
bO:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+b3))))
	X = eQ
	goto q
bG:
	b2 = 20
	goto bH
bM:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	X = eS
	goto q
bN:
	b3 = 20
	goto bO
bI:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b5 = eV
	goto bL
bJ:
	b4 = 20
	goto bK
bx:
	fa = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[13])))
	if aj == 0 {
		goto bP
	}
	fb = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, cn)
	a = m.M
	n = fb
bQ:
	if n != 0 {
		goto bR
	}
	i = 511
	goto a
by:
	e1 = m.Env.PyObject_GetAttr(m, b, b9)
	a = m.M
	h = e1
	goto bz
bA:
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ca {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ca + 1
bS:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cb
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, e3, c+56, int32(-2147483647), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cc {
		goto X
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	if t == 0 {
		G = h
		H = 510
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e5 = m.G22
	if e4 != e5 {
		goto bT
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ce <= ak {
		goto Y
	}
	if ak <= ce>>1 {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cf + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ak + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(e6+ak<<2))) = t
r:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto b
	}
	an = t
	goto m
bT:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	aC = 0
	al = m.Env.PyObject_VectorcallMethod(m, e9, c+56, int32(-2147483646), aC)
	a = m.M
	if al == aC {
		cV = aC
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto r
Y:
	cg = 0
	e7 = m.Env.PyList_Append(m, h, t)
	a = m.M
	if cg <= e7 {
		goto r
	}
	cV = cg
	goto C
bP:
	fc = m.Env.PyObject_GetAttr(m, b, cn)
	a = m.M
	n = fc
	goto bQ
bR:
	fd = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[12])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cp == 0 {
		goto bV
	}
	ff = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, b, co)
	a = m.M
	z = ff
bW:
	cq = 511
	aD = 0
	if z == aD {
		ao = n
		ap = aD
		aq = cq
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(cr)+56))
	if ct == 0 {
		goto aa
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu == 0 {
		goto aa
	}
	fh = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, n, z)
	a = m.M
	A = fh
ab:
	if A == 0 {
		o = z
		p = n
		q = aD
		r = cq
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[22])))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cA == 0 {
		goto bX
	}
	fn = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, b, cz)
	a = m.M
	N = fn
bY:
	cB = 511
	cC = 0
	if N != 0 {
		goto bZ
	}
	C = cC
	D = A
	E = cB
	goto d
bV:
	fg = m.Env.PyObject_GetAttr(m, b, co)
	a = m.M
	z = fg
	goto bW
aa:
	if cs == 0 {
		goto b0
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if fi != 0 {
		fj = Fn1503(m, n, z)
		a = m.M
		A = fj
		goto ab
	}
b0:
	fk = Fn1504(m, n, z)
	a = m.M
	A = fk
	goto ab
bX:
	fo = m.Env.PyObject_GetAttr(m, b, cz)
	a = m.M
	N = fo
	goto bY
bZ:
	cD = m.Env.PySequence_Contains(m, N, A)
	a = m.M
	if !(0 <= cD) {
		C = N
		D = A
		E = cB
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	if cD == 1 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cI {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cI + 1
b1:
	fp = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[22])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cK == 0 {
		goto b2
	}
	fr = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, b, cJ)
	a = m.M
	Q = fr
b3:
	if Q != 0 {
		goto b4
	}
	C = cC
	D = b
	E = 514
	goto d
b2:
	fs = m.Env.PyObject_GetAttr(m, b, cJ)
	a = m.M
	Q = fs
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	B = m.Env.PyObject_VectorcallMethod(m, fu, c+56, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	if B == 0 {
		i = 514
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cP <= am {
		goto ai
	}
	if am <= cP>>1 {
		goto ai
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am + 1
	fv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fv+am<<2))) = B
	goto D
ai:
	fw = m.Env.PyList_Append(m, f, B)
	a = m.M
	if fw != -1 {
		goto D
	}
	G = B
	H = 514
	goto f
aD:
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	aE = cS
	ar = f
	goto aq
aA:
	fA = m.Env.PyObject_SetAttr(m, b, c0, F)
	a = m.M
	c2 = fA
	goto aB
aC:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto b
	}
	an = F
	goto m
}
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eQ, b, bd, eR, aN, bN, be, bO, bf, bP, bg, bQ, bh, bR, eS, eT int32
	var bi, bS, bj, bT, bk, bU, bl, bV, aO, eU, eV, eW, eX, eY, bW, bX int32
	var bm, bY, bn, eZ, bZ, b0, bo, E, F, e0, e1, e2, e3, b1, b2, c int32
	var b3, e4, G, b4, e5, bp, e6, Z, b5, b6, e7, e8, e9, b7, p, fa int32
	var b8, fb, b9, fc, fd, i, ca, cb, bq, cc, cd, ce, fe, br, ff, aa int32
	var cf, cg, fg, fh, fi, ch, A, fj, fk, H, ci, cj, fl, fm, I, ck int32
	var cl, cm, cn, ab, fn, fo, bs, bt, co, cp, cq, cr, ac, J, cs, ct int32
	var f, cu, cv, cw, cx, cy, cz, cA, cB, K, n, fp, fq, fr, fs, cC int32
	var cD, cE, cF, cG, u, ft, bu, cH, fu, fv, cI, fw, cJ, cK, cL, fx int32
	var fy, fz, fA, fB, cM, fC, fD, fE, cN, cO, fF, fG, fH, bv, fI, fJ int32
	var fK, fL, fM, fN, fO, L, cP, cQ, cR, l, v, cS, cT, cU, fP, cV int32
	var cW, cX, cY, o, cZ, c0, fQ, bw, fR, c1, bx, fS, fT, by, c2, fU int32
	var fV, fW, fX, bz, c3, j, c4, c5, c6, fY, fZ, c7, c8, c9, aP, f0 int32
	var da, db, f1, aQ, bA, aR, aS, dc, d, aT, ad, q, g, h, f2, f3 int32
	var dd, f4, bB, de, bC, df, bD, dg, bE, dh, di, f5, f6, f7, dj, dk int32
	var dl, dm, dn, do, e, aU, dp, f8, f9, dq, dr, aV, ds, ga, dt, bF int32
	var du, dv, ae, gb, gc, gd, ge, bG, dw, dx, dy, gf, gg, gh, aW, dz int32
	var bH, dA, dB, bI, dC, af, ag, dD, dE, bJ, k, dF, dG, gi, bK, B int32
	var ah, dH, gj, gk, dI, dJ, dK, dL, dM, r, s, dN, dO, dP, dQ, dR int32
	var gl, gm, aX, dS, dT, dU, dV, dW, dX, dY, gn, dZ, d0, gp, gq, gr int32
	var d1, ai, aj, ak, al, am, an, d2, d3, d4, d5, w, x, y, z, d6 int32
	var d7, d8, d9, ea, bL, ao, ap, N, aq, ar, as, at, C, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, au, av, aw, ax, ay, az, aA, ek, el, aB int32
	var aC, aD, aE, aF, aG, bM, O, P, Q, R, S, T, em, en, D, aY int32
	var aZ, a0, a1, a2, eo, ep, eq, U, V, W, X, Y, er, aH, t, aI int32
	var a3, aJ, es, et, eu, ev, ew, ex, a4, ey, ez, a5, eA, eB, a6, eC int32
	var eD, a7, eE, eF, aK, a8, gs, gt, gu, a9, eG, eH, ba, eI, eJ, bb int32
	var eK, eL, bc, eM, eN, eO, aL, aM int32
	var eP, gv, gw int64
	_, _, _, _, _, _ = eW, fB, ge, gh, gr, gu
	eQ = m.G0
	b = eQ - 176
	m.G0 = b
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eP
	bd = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eR
	gv = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gw
	if l3 == 0 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto f
	}
	if aN == 0 {
		goto E
	}
	bN = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO + 11280
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO + 26280
	eU = m.G26
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, aO+98397, b+64)
	a = m.M
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == 0 {
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eK {
		goto n
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eL
	if eL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bc == 0 {
		goto o
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eM {
		goto o
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eN
	if eN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	eO = m.G1
	Fn2297(m, eO+11251, 490, eO+2516)
	a = m.M
	aL = b
	aM = 0
h:
	m.G0 = aL + 176
	return aM
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eG {
		goto g
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eH
	if eH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8 + 11280
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8 + 26280
	gs = m.G26
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, a8+98397, b+96)
	a = m.M
	goto f
ay:
	aK = F + 2
	goto b
az:
	aK = F + 3
	goto b
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aA:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	G = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[27])))
	bp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[28])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e5, bp, e6)
	a = m.M
	if Z == 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		p = Z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5 + 1
	p = Z
I:
	fa = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[29])))
	fb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if b9 == 0 {
		goto aC
	}
	fc = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, p, b8)
	a = m.M
	i = fc
aD:
	ca = 504
	cb = 0
	if i != 0 {
		goto aE
	}
	bq = 0
	au = bq
	av = bq
	aw = p
	ax = bq
	ay = c
	az = ca
	aA = cb
J:
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		aB = au
		aC = av
		aD = ax
		aE = ay
		aF = az
		aG = aA
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		aB = au
		aC = av
		aD = ax
		aE = ay
		aF = az
		aG = aA
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aB = au
	aC = av
	aD = ax
	aE = ay
	aF = az
	aG = aA
p:
	if aB == 0 {
		D = aC
		aY = b
		aZ = aD
		a0 = aE
		a1 = aF
		a2 = aG
		goto q
	}
	O = aB
	P = aC
	Q = aD
	R = aE
	S = aF
	T = aG
r:
	em = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < em {
		D = P
		aY = b
		aZ = Q
		a0 = R
		a1 = S
		a2 = T
		goto q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = en
	if en != 0 {
		D = P
		aY = b
		aZ = Q
		a0 = R
		a1 = S
		a2 = T
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = P
	aY = b
	aZ = Q
	a0 = R
	a1 = S
	a2 = T
q:
	if D == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	U = aZ
	V = aY
	W = a0
	X = a1
	Y = a2
c:
	er = m.G1
	Fn2297(m, er+11251, X, er+2516)
	a = m.M
	aH = U
	t = V
	aI = 0
	a3 = W
	aJ = Y
aF:
	if aJ == 0 {
		goto t
	}
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < es {
		goto t
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = et
	if et != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	if aH == 0 {
		goto u
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eu {
		goto u
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ev
	if ev != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	ew = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ew {
		goto K
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ex
	if ex != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+160))
	if a4 == 0 {
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ey {
		goto v
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ez
	if ez != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+164))
	if a5 == 0 {
		goto w
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eA {
		goto w
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eB
	if eB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+168))
	if a6 == 0 {
		goto x
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eC {
		goto x
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eD
	if eD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if a7 == 0 {
		aL = t
		aM = aI
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eE {
		aL = t
		aM = aI
		goto h
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF
	if eF != 0 {
		aL = t
		aM = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aL = t
	aM = aI
	goto h
L:
	bW = 0
	bX = (bW - l2) & 3
	if bX == bW {
		bo = l2
		goto aG
	}
	bm = b + 160 + l2<<2
	bY = bX
	bn = l2
aH:
	eZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if eZ == 0 {
		aK = bn
		goto b
	}
	bZ = bn + 1
	b0 = bY + -1
	if b0 != 0 {
		bm = bm + 4
		bY = b0
		bn = bZ
		goto aH
	}
	bo = bZ
aG:
	if uint32(l2+-1) < 3 {
		goto i
	}
	E = b + 160 + bo<<2
	F = bo
aI:
	e0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if e0 == 0 {
		aK = F
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if e1 != 0 {
		goto aJ
	}
	aK = F + 1
	goto b
av:
	eX = m.G1
	eY = Fn2386(m, l3, bN, b+128, b+160, l2, aN, eX+11280)
	a = m.M
	if eY < 0 {
		goto f
	}
	goto L
E:
	if l2 != 4 {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bS + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bV + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	goto i
F:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bR + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	eS = m.G1
	eT = Fn2386(m, l3, bN, b+128, b+160, l2, aN, eS+11280)
	a = m.M
	if eT < 0 {
		goto f
	}
	if 3 < uint32(l2) {
		goto i
	}
	goto L
G:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bQ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bg
	goto F
H:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bP + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	goto G
aw:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bO {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bO + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	goto H
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if e2 == 0 {
		goto ay
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if e3 == 0 {
		goto az
	}
	b1 = 4
	b2 = F + b1
	if b2 != b1 {
		E = E + 16
		F = b2
		goto aI
	}
	goto i
y:
	eq = 0
	U = eq
	V = b
	W = c
	X = 504
	Y = eq
	goto c
aB:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aS
	}
	e7 = m.G8
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, b6, e8)
	a = m.M
	if e9 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	b7 = Fn2300(m, bp)
	a = m.M
	if b7 == 0 {
		goto y
	}
	p = b7
	goto I
aC:
	fd = m.Env.PyObject_GetAttr(m, p, b8)
	a = m.M
	i = fd
	goto aD
M:
	bM = 0
	O = i
	P = bM
	Q = bM
	R = c
	S = 504
	T = bM
	goto r
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	ce = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[27])))
	br = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[30])))
	ff = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fe, br, ff)
	a = m.M
	if aa == 0 {
		goto aT
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		A = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf + 1
	A = aa
O:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[31])))
	H = m.Env.PyNumber_Add(m, fk, A)
	a = m.M
	if H == 0 {
		eg = A
		eh = ca
		ei = cb
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[32])))
	I = m.Env.PyNumber_Add(m, H, fm)
	a = m.M
	if I != 0 {
		goto aU
	}
	ck = 0
	O = i
	P = H
	Q = ck
	R = c
	S = 504
	T = ck
	goto r
aT:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aV
	}
	fg = m.G8
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cg, fh)
	a = m.M
	if fi == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	ch = Fn2300(m, br)
	a = m.M
	if ch == 0 {
		goto M
	}
	A = ch
	goto O
P:
	ej = 0
	au = i
	av = ej
	aw = eg
	ax = ej
	ay = c
	az = eh
	aA = ei
	goto J
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto R
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	cn = 0
	ab = Fn2407(m, c, e4, cn)
	a = m.M
	if ab == 0 {
		eg = I
		eh = 504
		ei = cn
		goto P
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fo = m.G32
	if fn == fo {
		goto aW
	}
	ac = i
	J = 0
	cs = b + 132
	ct = -2147483646
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	f = Fn2289(m, ac, cs, ct)
	a = m.M
	if J == 0 {
		goto z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	if cv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
T:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto U
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	if f == 0 {
		goto y
	}
	K = 0
	n = Fn2393(m, f, K, K)
	a = m.M
	if n != 0 {
		goto aY
	}
	U = K
	V = b
	W = c
	X = 505
	Y = f
	goto c
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < co {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = co + 1
aZ:
	cp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cp + 1
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	ac = bs
	J = bt
	cs = b + 128
	ct = 3
	goto aX
aY:
	fp = m.G33
	if n == fp {
		goto W
	}
	fq = m.G34
	if n == fq {
		goto W
	}
	fr = m.G5
	if n != fr {
		goto a1
	}
W:
	fs = m.G33
	cE = base.B2i32(n == fs)
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto X
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	if cE == 0 {
		goto a3
	}
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u != 0 {
		goto a4
	}
	U = K
	V = b
	W = c
	X = 506
	Y = f
	goto c
Y:
	O = ef
	P = cY
	Q = 0
	R = c
	S = 509
	T = f
	goto r
j:
	eb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eb {
		goto Z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ec
	if ec != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	if C == 0 {
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		goto A
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if aq == 0 {
		aB = ao
		aC = ap
		aD = ar
		aE = as
		aF = at
		aG = f
		goto p
	}
	au = ao
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = f
	goto J
aa:
	bL = 0
	ao = bL
	ap = bL
	N = d6
	aq = bL
	ar = d7
	as = d8
	at = d9
	C = ea
	goto j
a:
	d6 = w
	d7 = x
	d8 = y
	d9 = z
	ea = 0
	goto aa
a1:
	cC = 0
	cD = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cC <= cD {
		cE = cD
		goto a2
	}
	w = n
	x = cC
	y = c
	z = 505
	goto a
d:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l != 0 {
		goto a5
	}
	U = K
	V = b
	W = c
	X = 509
	Y = f
	goto c
ab:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto d
a3:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fG = m.G22
	fH = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[33])))
	if fF != fG {
		goto a6
	}
	fI = Fn2408(m, f, bv)
	a = m.M
	L = fI
ac:
	if L != 0 {
		goto a7
	}
	U = K
	V = b
	W = c
	X = 508
	Y = f
	goto c
a4:
	ft = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[34])))
	cH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cH {
		cI = bu
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cH + 1
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[34])))
	cI = fv
a8:
	fw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+56))
	if cK == 0 {
		goto a9
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if cL != 0 {
		goto ba
	}
a9:
	fx = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fx
	fy = m.G1
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+9702, b+48)
	a = m.M
	w = u
	x = 0
	y = c
	z = 506
	goto a
ba:
	cM = 0
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[35])))
	fE = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, f, fD, u)
	a = m.M
	if !(cM <= fE) {
		w = u
		x = cM
		y = c
		z = 506
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO == 0 {
		cR = u
		goto ab
	}
	goto d
a6:
	fJ = m.G5
	if bv == fJ {
		fK = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		fL = Fn2409(m, f, fK)
		a = m.M
		L = fL
		goto ac
	}
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	fO = m.Env.PyObject_VectorcallMethod(m, fN, b+128, int32(-2147483646), int32(0))
	a = m.M
	L = fO
	goto ac
a7:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto d
	}
	cR = L
	goto ab
a5:
	v = m.Env.PyList_New(m, int32(2))
	a = m.M
	if v == 0 {
		w = l
		x = 0
		y = c
		z = 509
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cS + 1
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(cT))) = l
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		cV = cT
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cU + 1
	fP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cV = fP
bc:
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = l
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	cY = 0
	o = m.Env.PySequence_Tuple(m, v)
	a = m.M
	if o == cY {
		ef = v
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto ae
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	fQ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[37])))
	fR = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fR)+64))
	if c1 == 0 {
		goto bd
	}
	bx = 509
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+12836)
	a = m.M
	if fT == 0 {
		goto be
	}
	w = o
	x = 0
	y = c
	z = bx
	goto a
af:
	w = d3
	x = d4
	y = d5
	z = 509
	goto a
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fY = m.G22
	if c6 == fY {
		goto bf
	}
	fZ = m.G16
	if c6 != fZ {
		goto bg
	}
bf:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c7 <= 1073741823 {
		goto bh
	}
	d = j
	aT = 0
	ad = 0
B:
	q = aT
	g = 0
	h = c
C:
	if ad != 0 {
		goto bi
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = m.G22
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 != f3 {
		goto bj
	}
	if dd <= q {
		goto k
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f4+q<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	if de < 1073741824 {
		bD = bB
		dg = de
		goto ai
	}
	bE = bB
aj:
	e = bE
	aU = q + 1
bk:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = m.G16
	if dp == f8 {
		goto bl
	}
	f9 = m.G22
	if dp != f9 {
		goto bm
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dq != 2 {
		ae = dq
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ds {
		dt = dr
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ds + 1
	ga = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dt = ga
bn:
	bF = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bF)))
	if du <= 1073741823 {
		dB = aV
		bI = bF
		dC = du
		goto al
	}
	af = aV
	ag = bF
am:
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		r = af
		s = ag
		goto l
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dE
	if dE == 0 {
		dK = e
		dL = af
		dM = ag
		goto an
	}
	r = af
	s = ag
l:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ao
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	if g == 0 {
		goto D
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		goto D
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	aX = m.Env.PyObject_VectorcallMethod(m, gm, b+128, int32(-2147483645), int32(0))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	if aX != 0 {
		goto bp
	}
	d6 = d
	d7 = s
	d8 = r
	d9 = 510
	ea = 0
	goto aa
bd:
	bz = 0
	c3 = m.Env.PyObject_Call(m, bw, o, bz)
	a = m.M
	if c3 == bz {
		d3 = o
		d4 = bz
		d5 = c
		goto af
	}
	j = c3
	goto ag
be:
	by = 0
	c2 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, bw, o, by)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c2 != 0 {
		j = c2
		goto ag
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		w = o
		x = by
		y = c
		z = bx
		goto a
	}
	fV = m.G1
	fW = m.G28
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+47128)
	a = m.M
	w = o
	x = by
	y = c
	z = bx
	goto a
e:
	d2 = 0
	ao = ai
	ap = d2
	N = aj
	aq = d2
	ar = ak
	as = al
	at = am
	C = an
	goto j
aq:
	if 1073741823 < bA {
		d = aQ
		aT = aR
		ad = aS
		goto B
	}
	dc = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		d = aQ
		aT = aR
		ad = aS
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = aQ
	aT = aR
	ad = aS
	goto B
bg:
	aP = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aP == 0 {
		ef = j
		goto Y
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	da = *(*int32)(unsafe.Add(a, uint32(f0)+112))
	if da != 0 {
		goto bq
	}
	db = 0
	ai = j
	aj = aP
	ak = db
	al = c
	am = 509
	an = db
	goto e
bh:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	c9 = 0
	aQ = j
	bA = c8
	aR = c9
	aS = c9
	goto aq
bq:
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = aP
	bA = f1
	aR = -1
	aS = da
	goto aq
br:
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto ar
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	gn = Fn2390(m)
	a = m.M
	if gn != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dW
	dZ = m.G1
	if B != 0 {
		goto bt
	}
	d0 = 26280
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + d0
	gp = m.G39
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, dZ+49410, b+32)
	a = m.M
bs:
	d1 = 0
	ao = d1
	ap = B
	N = d
	aq = d1
	ar = g
	as = h
	at = bJ
	C = 0
	goto j
k:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto as
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	dl = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		do = dl
		goto bv
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm + 1
	do = dn
bv:
	aH = g
	t = b
	aI = do
	a3 = h
	aJ = f
	goto aF
bi:
	dh = m.T0[ad].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dh != 0 {
		e = dh
		aU = q
		goto bk
	}
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto k
	}
	f5 = m.G37
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = Fn2319(m, di, f6)
	a = m.M
	if f7 == 0 {
		d3 = d
		d4 = g
		d5 = h
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dg + 1
	bE = bD
	goto aj
bj:
	if dd <= q {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < df {
		bE = bC
		goto aj
	}
	bD = bC
	dg = df
	goto ai
at:
	goto br
an:
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	r = dL
	s = dM
	goto l
bm:
	bJ = 509
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto bw
	}
	ai = e
	aj = d
	ak = g
	al = h
	am = bJ
	an = 0
	goto e
al:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dC + 1
	af = dB
	ag = bI
	goto am
bx:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dz + 1
by:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dA {
		af = aW
		ag = bH
		goto am
	}
	dB = aW
	bI = bH
	dC = dA
	goto al
ak:
	if ae < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gb = m.G1
	gc = m.G39
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+98481, b)
	a = m.M
	ai = e
	aj = d
	ak = g
	al = h
	am = 509
	an = 0
	goto e
bl:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dv == 2 {
		goto bx
	}
	ae = dv
	goto ak
bz:
	bG = 0
	dw = 509
	if ae < bG {
		ai = e
		aj = d
		ak = g
		al = h
		am = dw
		an = bG
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	dx = m.G1
	if ae == 1 {
		goto bA
	}
	dy = 26280
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx + dy
	gf = m.G39
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, dx+49410, b+16)
	a = m.M
	ai = e
	aj = d
	ak = g
	al = h
	am = dw
	an = bG
	goto e
bA:
	dy = 99017
	goto bB
bw:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	gi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(gi)+112))
	B = m.T0[bK].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if B == 0 {
		dW = 0
		goto at
	}
	ah = m.T0[bK].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ah == 0 {
		dW = 1
		goto at
	}
	dH = 0
	gj = m.T0[bK].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gk = Fn2391(m, gj, 2)
	a = m.M
	if gk < dH {
		ao = dH
		ap = B
		N = d
		aq = ah
		ar = g
		as = h
		at = bJ
		C = k
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		r = B
		s = ah
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		r = B
		s = ah
		goto l
	}
	dK = k
	dL = B
	dM = ah
	goto an
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dU {
		q = aU
		g = s
		h = r
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV
	if dV != 0 {
		q = aU
		g = s
		h = r
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	q = aU
	g = s
	h = r
	goto C
bt:
	d0 = 99017
	goto bu
}
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d1, b, c, d2, d3, bk, d4, d5, d6, bl, d7, aN, d8, T, bm int32
	var bn, d9, ea, eb, aO, bo, bp, bq, ec, ed, aP, aQ, aR, ee, br, ef int32
	var eg, bs, bt, bu, eh, U, ei, bv, bw, bx, z, by, ej, ek, el, em int32
	var en, C, bz, bA, bB, bC, bD, av, bE, bF, aS, bG, bH, bI, bJ, eo int32
	var j, aT, bK, ep, eq, er, bL, es, et, eu, V, ev, ew, ex, ey, aw int32
	var W, ez, aU, A, eA, bM, aV, bN, aW, bO, eB, X, Y, Z, B, bP int32
	var eC, eD, eE, eF, eG, aa, bQ, bR, bS, bT, bU, bV, aX, bW, bX, ab int32
	var ac, ad, bY, bZ, b0, b1, b2, b3, d, e, f, ax, eH, eI, eJ, b4 int32
	var ae, b5, b6, eK, eL, u, eM, eN, aY, aZ, b7, b8, b9, ca, af, a0 int32
	var cb, cc, eO, cd, ce, cf, ay, eP, cg, eQ, eR, D, eS, ch, ci, cj int32
	var eT, eU, eV, az, ag, eW, eX, i, eY, eZ, v, e0, e1, a1, a2, ck int32
	var cl, cm, cn, co, ah, a3, cp, e2, e3, ai, cq, cr, e4, e5, a4, a5 int32
	var cs, ct, cu, cv, aj, cw, a6, cx, e6, ak, cy, cz, cA, cB, a7, cC int32
	var cD, cE, e7, e8, e9, E, F, G, H, cF, fa, w, fb, fc, a8, a9 int32
	var cG, cH, cI, cJ, al, I, cK, cL, fd, fe, ff, am, cM, cN, cO, cP int32
	var ba, cQ, cR, cS, cT, bb, cU, cV, cW, an, ao, bc, cX, cY, cZ, aA int32
	var c0, c1, c2, aB, c3, c4, c5, aC, c6, c7, c8, aD, c9, da, db, dc int32
	var dd, de, df, fg, fh, fi, k, l, n, o, p, q, J, K, L, N int32
	var r, O, aE, dg, dh, di, dj, dk, s, bd, fj, dl, dm, be, dn, ap int32
	var do, bf, dp, aq, ar, dq, bg, dr, ds, dt, du, aF, dv, dw, dx, dy int32
	var dz, dA, P, aG, aH, fk, fl, aI, dB, dC, dD, dE, dF, dG, bh, Q int32
	var dH, as, at, au, dI, aJ, dJ, dK, dL, dM, dN, dO, g, h, aK, dP int32
	var dQ, x, y, aL, dR, dS, aM, dT, dU, fm, dV, dW, dX, dY, fn, R int32
	var S, fo, dZ, d0 int32
	var bi, bj int64
	_ = fl
	t = 0
	d1 = m.G0
	b = d1 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	default:
		dZ = b
		d0 = t
	}
aq:
	m.G0 = dZ + 48
	return d0
g:
	fo = *(*int32)(unsafe.Add(a, uint32(S)+44))
	dZ = S
	d0 = fo
	goto aq
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3463(m, l0)
	a = m.M
	S = R
	goto g
d:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		R = b
		goto e
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = dY + 1
	R = b
	goto e
H:
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto d
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aL == 0 {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dR {
		goto i
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dS
	if dS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aM == 0 {
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dT {
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU
	if dU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	fm = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if fm == 0 {
		R = b
		goto e
	}
	dV = m.G1
	Fn3559(m)
	a = m.M
	Fn3450(m, dV+85870, y, dV+1139)
	a = m.M
	R = b
	goto e
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK == 0 {
		x = g
		y = h
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dP {
		x = g
		y = h
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dQ
	if dQ != 0 {
		x = g
		y = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	x = g
	y = h
	goto c
I:
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH
	if aJ == 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	if at == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	if au == 0 {
		g = Q
		h = as
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		g = Q
		h = as
		goto a
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		g = Q
		h = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	g = Q
	h = as
	goto a
f:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	if r == aE {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	dk = *(*int32)(unsafe.Add(a, uint32(O)+92))
	s = *(*int32)(unsafe.Add(a, uint32(dk)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(dk))) = bd
	if s == bd {
		goto ar
	}
	fj = m.G5
	if s != fj {
		goto as
	}
ar:
	if s == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	dp = 0
	aq = dp
	ar = dp
	dq = bd
at:
	Fn3560(m, O, b+28, b+24, b+20)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dq
	if aF == dt {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto p
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if ar == 0 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	if aq == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aH == 0 {
		goto K
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if fk == P {
		goto K
	}
	fl = m.Env.PyException_SetTraceback(m, aH, P)
	a = m.M
K:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = aH
	if aI == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	if P == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	Q = O
	dH = J
	as = K
	at = L
	au = N
	goto I
b:
	q = k
	J = l
	K = n
	L = o
	N = p
	r = 0
	goto f
au:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
	fh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fi
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	S = b
	goto g
L:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cZ
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA == cZ {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aB == c2 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aC == c5 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = cW
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	if aD == c9 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if ao == 0 {
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df == 0 {
		dW = ao
		goto H
	}
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		w = E
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cF + 1
	fa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = fa
av:
	fb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fc = m.G32
	if fb == fc {
		goto aw
	}
	al = w
	I = 0
	cK = b | 4
	cL = -2147483645
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	fd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ff
	am = Fn3480(m, al, cK, cL)
	a = m.M
	if I == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cO {
		goto N
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	ba = 0
	cQ = 101
	if am == ba {
		k = ba
		l = F
		n = cQ
		o = G
		p = H
		goto b
	}
	cR = Fn3579(m, l0, am, b+44)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto O
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	if cR == 1 {
		goto au
	}
	if cR != 0 {
		k = ba
		l = F
		n = cQ
		o = G
		p = H
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cW = F
	an = G
	ao = H
	goto L
C:
	ax = 0
	Fn3433(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn3433(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	eH = m.G8
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = Fn3585(m, l1, eI)
	a = m.M
	if eJ != 0 {
		goto ay
	}
	Q = l1
	dH = d
	as = 95
	at = e
	au = f
	goto I
az:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y
	Fn3473(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	S = b
	goto g
Q:
	if ac == 0 {
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto D
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	if ab == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if ad == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	if b3 != 0 {
		goto d
	}
	dW = ad
	goto H
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j != 0 {
		goto aB
	}
	x = l1
	y = 88
	goto c
h:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		R = b
		goto e
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = bJ + 1
	R = b
	goto e
R:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = m.Env.PySequence_Contains(m, ei, U)
	a = m.M
	if 0 <= bv {
		goto aC
	}
	g = l1
	h = 79
	goto a
ap:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bj
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bj
	bu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eh
	if l2 != 0 {
		cW = bs
		an = bt
		ao = bu
		goto L
	}
	k = 0
	l = bs
	n = 101
	o = bt
	p = bu
	goto b
ao:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bi
	aP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bi
	aR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ee
	if l2 != 0 {
		goto aD
	}
	k = 0
	l = aP
	n = 100
	o = aQ
	p = aR
	goto b
an:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 != 0 {
		ab = bo
		ac = bp
		ad = bq
		goto Q
	}
	d = bo
	e = bp
	f = bq
	goto C
am:
	if l2 != 0 {
		goto h
	}
	g = l1
	h = 80
	goto a
al:
	d3 = m.G5
	if l2 == d3 {
		goto aE
	}
	bk = 78
	if l2 == 0 {
		g = l1
		h = bk
		goto a
	}
	d4 = m.G1
	d5 = m.G26
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+60006)
	a = m.M
	g = l1
	h = bk
	goto a
aE:
	bl = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[39])))
	aN = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[40])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aN, d8)
	a = m.M
	if T == 0 {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = T
	goto R
aF:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto S
	}
	d9 = m.G8
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bn, ea)
	a = m.M
	if eb != 0 {
		goto aH
	}
	x = l1
	y = 79
	goto c
S:
	aO = Fn3453(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	if aO != 0 {
		U = aO
		goto R
	}
	x = l1
	y = 79
	goto c
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aD:
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < br {
		E = l2
		F = aP
		G = aQ
		H = aR
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = br + 1
	E = l2
	F = aP
	G = aQ
	H = aR
	goto A
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if bv != 0 {
		goto aA
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = by + 1
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = el
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	C = m.Env.PyObject_VectorcallMethod(m, en, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto U
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if C == 0 {
		g = l1
		h = 80
		goto a
	}
	bB = Fn3579(m, l0, C, b+44)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if bB == 1 {
		goto aJ
	}
	if bB != 0 {
		x = l1
		y = 80
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto h
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = b
	goto g
aB:
	aT = 88
	bK = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[42])))
	eq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	er = m.Env.PyDict_SetItem(m, j, ep, eq)
	a = m.M
	if er < 0 {
		g = l1
		h = aT
		goto a
	}
	bL = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44])))
	et = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[45])))
	eu = m.Env.PyDict_SetItem(m, j, es, et)
	a = m.M
	if eu < 0 {
		g = l1
		h = aT
		goto a
	}
	V = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[46])))
	ew = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[47])))
	ex = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[48])))
	aw = Fn3447(m, V+739956, 8, ev, c, ew, ex, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	if aw == 0 {
		g = l1
		h = aT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = j
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	if W == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aU = ez
aK:
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	if A == 0 {
		goto aL
	}
	eA = m.G5
	if A != eA {
		goto aM
	}
aL:
	bM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bM != 0 {
		aU = bM
		goto aK
	}
	aV = 0
	X = aV
	Y = aV
	Z = aV
aN:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bP + 1
aO:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eE
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	aa = m.Env.PyObject_VectorcallMethod(m, eG, b, int32(-2147483644), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	if aa == bS {
		d = X
		e = Y
		f = Z
		goto C
	}
	bT = Fn3579(m, l0, aa, b+44)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		goto X
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV
	if bV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bT == 1 {
		goto az
	}
	if bT != 0 {
		d = X
		e = Y
		f = Z
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ab = X
	ac = Y
	ad = Z
	goto Q
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
aP:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
aQ:
	eB = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	X = A
	Y = aW
	Z = eB
	goto aN
ay:
	b4 = m.G1
	Fn3450(m, b4+85572, 95, b4+1139)
	a = m.M
	Fn3560(m, l1, b+36, b+40, b+32)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	b6 = 97
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[49])))
	u = Fn3444(m, eL)
	a = m.M
	if u == 0 {
		k = 0
		l = d
		n = b6
		o = e
		p = f
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eN = m.G32
	if eM == eN {
		goto aS
	}
	af = u
	a0 = 0
	cb = b + 4
	cc = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	cd = Fn3480(m, af, cb, cc)
	a = m.M
	Fn3433(m, a0)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	ay = 0
	if cd != 0 {
		goto aU
	}
	q = 0
	J = d
	K = b6
	L = e
	N = f
	r = ay
	goto f
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b7 + 1
aV:
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b8 + 1
aW:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto aa
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	af = aY
	a0 = aZ
	cb = b
	cc = 2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	eP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eP != 0 {
		goto ab
	}
	cg = 98
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[50])))
	D = Fn3444(m, eR)
	a = m.M
	if D != 0 {
		goto aX
	}
	q = 0
	J = d
	K = cg
	L = e
	N = f
	r = ay
	goto f
aY:
	ag = 100
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[51])))
	i = Fn3444(m, eX)
	a = m.M
	if i != 0 {
		goto aZ
	}
	q = 0
	J = d
	K = ag
	L = e
	N = f
	r = ay
	goto f
ab:
	eT = m.Env.PyThreadState_Get(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3481(m, eT, eU, ae, eV)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	k = az
	l = d
	n = 99
	o = e
	p = f
	goto b
aX:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = m.Env.PyObject_IsInstance(m, eS, D)
	a = m.M
	if ch == -1 {
		q = 0
		J = d
		K = cg
		L = e
		N = f
		r = D
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	if ch != 0 {
		goto aY
	}
	goto ab
aZ:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[52])))
	v = Fn3444(m, eZ)
	a = m.M
	if v == 0 {
		q = i
		J = d
		K = ag
		L = e
		N = f
		r = ay
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e1 = m.G32
	if e0 == e1 {
		goto a0
	}
	co = b + 4
	ah = v
	a3 = 0
	cp = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e3
	ai = Fn3480(m, ah, co, cp)
	a = m.M
	Fn3433(m, a3)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if ai == 0 {
		k = i
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e5 = m.G32
	if e4 == e5 {
		goto a2
	}
	aj = i
	cw = b + 4
	a6 = 0
	cx = -2147483646
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	ak = Fn3480(m, aj, cw, cx)
	a = m.M
	Fn3433(m, a6)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cA {
		goto af
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cB
	if cB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	a7 = 0
	if ak == a7 {
		k = a7
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	cC = Fn3579(m, l0, ak, b+44)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	if cC == 1 {
		goto a4
	}
	if cC != 0 {
		k = a7
		l = d
		n = ag
		o = e
		p = f
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	E = e7
	F = d
	G = e
	H = f
	goto A
a0:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ck + 1
a5:
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl + 1
a6:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	co = b
	ah = a1
	a3 = a2
	cp = 3
	goto a1
a2:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cs + 1
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto ai
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	aj = a4
	cw = b
	a6 = a5
	cx = 3
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e9
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	S = b
	goto g
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cG + 1
a9:
	cH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cH {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cH + 1
ba:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	al = a8
	I = a9
	cK = b
	cL = 4
	goto ax
as:
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dn + 1
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ap != 0 {
		goto bc
	}
	bf = 0
ak:
	aq = bf
	ar = be
	dq = s
	goto at
bc:
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		bf = ap
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = do + 1
	bf = ap
	goto ak
}
func Fn5108(m *base.Module, l0 int32) int32 {
	a := m.M
	var dw, b, dx, aV, dy, dz, dA, aW, aX, ab, ap, aY, aZ, a0, a1, a2 int32
	var a3, aq, dB, dC, dD, dE, ar, a4, as, a5, dF, a6, at, dG, a7, dH int32
	var a8, a9, ba, bb, bc, bd, be, au, h, Q, bf, bg, av, dI, dJ, D int32
	var ac, w, dK, dL, bh, bi, dM, bj, bk, aw, R, dN, dO, ax, ad, ay int32
	var az, ae, af, aA, ag, aB, aC, dP, dQ, bl, bm, ah, dR, ai, bn, bo int32
	var dS, bp, bq, dT, aD, br, dU, bs, bt, dV, bu, bv, bw, aE, bx, by int32
	var dW, dX, dY, bz, dZ, bA, d0, bB, S, bC, bD, bE, bF, d1, d2, aF int32
	var d3, d4, d5, bG, bH, bI, bJ, bK, bL, bM, d6, d7, d8, d9, ea, aG int32
	var eb, ec, ed, ee, aH, ef, eg, bN, eh, ei, s, aI, ej, ek, el, em int32
	var en, eo, bO, ep, bP, eq, x, bQ, er, bR, E, es, et, eu, bS, bT int32
	var bU, bV, aJ, ev, ew, bW, ex, l, bX, bY, aj, bZ, F, ey, ez, eA int32
	var b0, b1, G, eB, eC, eD, b2, b3, b4, b5, b6, eE, b7, eF, y, b8 int32
	var eG, b9, H, eH, eI, eJ, ca, cb, cc, cd, ce, eK, cf, eL, z, cg int32
	var eM, ch, I, eN, eO, eP, ci, cj, ck, cl, cm, eQ, cn, eR, A, co int32
	var eS, cp, J, eT, eU, eV, cq, cr, cs, ct, cu, eW, aK, eX, B, cv int32
	var eY, cw, K, eZ, e0, e1, cx, cy, cz, cA, aL, e2, e3, e4, n, cB int32
	var cC, ak, cD, L, e5, e6, e7, cE, cF, N, e8, e9, fa, cG, cH, cI int32
	var cJ, cK, fb, T, fc, C, cL, fd, cM, O, fe, ff, fg, cN, cO, cP int32
	var cQ, i, cR, al, cS, fh, fi, fj, cT, cU, fk, fl, fm, aM, cV, fn int32
	var fo, fp, U, fq, fr, fs, ft, t, fu, V, cW, fv, fw, fx, cX, cY int32
	var j, am, cZ, fy, fz, fA, c0, fB, fC, fD, c1, fE, fF, fG, W, fH int32
	var fI, fJ, fK, u, fL, X, c2, c3, fM, fN, fO, c4, c5, k, c6, an int32
	var c7, fP, fQ, fR, c8, c9, fS, fT, fU, aN, da, fV, fW, fX, Y, fY int32
	var fZ, f0, f1, v, f2, Z, db, f3, f4, f5, dc, dd, P, de, f6, f7 int32
	var f8, df, dg, o, p, e, f, g, dh, di, q, r, aO, dj, dk, aa int32
	var aP, aQ, dl, dm, f9, ga, gb, aR, aS, dn, do, dp, dq, c, d, gc int32
	var dr, gd, ge, aT, ds, ao, gf, dt, du, gg, gh, gi, gj, gk, gl, dv int32
	var aU int32
	_, _, _, _ = dF, fu, fL, f2
	dw = m.G0
	b = dw - 256
	m.G0 = b
	dx = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[53])))
	if aV == 0 {
		goto N
	}
	if aV != l0 {
		goto O
	}
	aU = 0
l:
	m.G0 = b + 256
	return aU
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aW {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW + 1
P:
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[53]))) = l0
	ab = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[54]))) = ab
	ap = 0
	if ab != 0 {
		goto Q
	}
	c = ap
	d = 1
a:
	gc = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[53])))
	if dr == 0 {
		goto R
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[54])))
	if c^1|base.B2i32(ge == 0) != 0 {
		ao = dr
		goto S
	}
	aT = m.G1
	Fn5119(m, aT+17263, d, aT+1501)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[53])))
	if ds == 0 {
		goto e
	}
	ao = ds
S:
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[53]))) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
e:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[53])))
	if gl != 0 {
		goto T
	}
	dv = -1
U:
	aU = dv
	goto l
O:
	dy = m.G1
	dz = m.G6
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+92651)
	a = m.M
	aU = -1
	goto l
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aY {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY + 1
V:
	aZ = m.G1
	a0 = m.Env.PyImport_AddModuleRef(m, aZ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[55]))) = a0
	if a0 == 0 {
		c = ap
		d = 1
		goto a
	}
	a1 = m.G1
	a2 = m.Env.PyImport_AddModuleRef(m, a1+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[56]))) = a2
	if a2 == 0 {
		c = ap
		d = 1
		goto a
	}
	a3 = 0
	aq = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[55])))
	dD = m.Env.PyObject_SetAttrString(m, dB, aq+79331, dC)
	a = m.M
	if !(a3 <= dD) {
		c = a3
		d = 1
		goto a
	}
	dE = m.G7
	ar = *(*int32)(unsafe.Add(a, uint32(dE)))
	if ar&-65536 == 51314688 {
		goto W
	}
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ar) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ar)>>(uint(a4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + 17268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + 50919
	a5 = b + 48
	dF = m.Env.PyOS_snprintf(m, a5, int32(200), as+70480, b+a4)
	a = m.M
	a6 = 1
	at = 0
	dG = m.Env.PyErr_WarnEx(m, at, a5, a6)
	a = m.M
	if dG < at {
		c = at
		d = a6
		goto a
	}
W:
	a7 = 0
	dH = m.G1
	a8 = m.Env.PyTuple_New(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[57]))) = a8
	if a8 == 0 {
		c = a7
		d = 1
		goto a
	}
	a9 = 0
	ba = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, ba+99017, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58]))) = bb
	if bb == 0 {
		c = a9
		d = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, bd+99017, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59]))) = be
	if be == 0 {
		c = bc
		d = 1
		goto a
	}
	au = 0
	h = m.Env.PyBytes_FromStringAndSize(m, au, int32(800))
	a = m.M
	if h == au {
		c = au
		d = 1
		goto a
	}
	Q = h + 16
	bf = 0
	bg = bf
	av = bf
X:
	dI = m.G1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+315680+av))))
	D = bg
	ac = dJ | 65280
	w = av + 1
Y:
	if ac&1 == 0 {
		goto Z
	}
	dK = m.G1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+315680+w))))
	*(*uint8)(unsafe.Add(a, uint32(Q+D))) = uint8(dL)
	bh = 1
	ae = D + bh
	af = w + bh
aa:
	if 800 <= uint32(ae) {
		goto ab
	}
	if ac&512 == 0 {
		bg = ae
		av = af
		goto X
	}
	D = ae
	ac = int32(uint32(ac) >> 1)
	w = af
	goto Y
ab:
	if af != 525 {
		goto ac
	}
	aA = 0
	ag = aA
	aB = aA
	aC = aA
ad:
	dP = m.G1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+315424+ag))))
	bl = dQ & 63
	bm = 0
	ah = m.Env.PyUnicode_DecodeUTF8(m, Q+aB, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	if ah == bm {
		ai = ah
		goto m
	}
	if uint32(aC) < 7 {
		ai = ah
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = dR
m:
	if ai != 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	c = 0
	d = 1
	goto a
Z:
	bi = w + 2
	dM = m.G1
	bj = dM + 315680 + w
	bk = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	aw = bk & 255
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	if bk <= -1 {
		goto af
	}
	ax = bi
	ad = R
	ay = aw
o:
	az = ad + 3
	if az == 0 {
		goto ag
	}
	base.MemoryCopy(m, Q+D, Q+(D-(ay+ad))+-3, az)
ag:
	ae = az + D
	af = ax
	goto aa
af:
	if !(base.I32_extend8_s(R) < 0) {
		ax = bi
		ad = R & 31
		ay = R<<2&384 + aw
		goto o
	}
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+315680+w+2))))
	ax = w + 3
	ad = dO
	ay = R<<7&16256 + aw
	goto o
p:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = dp
	d = dq
	goto a
ac:
	f9 = m.G1
	ga = m.G6
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetString(m, gb, f9+69012)
	a = m.M
	aR = 0
	aS = 1
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		c = aR
		d = aS
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		c = aR
		d = aS
		goto a
	}
	dp = aR
	dq = aS
	goto p
ah:
	dT = m.G1
	aD = Q + bp
	br = m.Env.PyBytes_FromStringAndSize(m, aD, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[60]))) = br
	if br == 0 {
		goto h
	}
	dU = m.G1
	bs = 10
	bt = m.Env.PyBytes_FromStringAndSize(m, aD+bs, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[61]))) = bt
	if bt == 0 {
		goto h
	}
	dV = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, aD+20, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[62]))) = bu
	if bu == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aE = 132
ai:
	bx = 0
	by = 1
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW+920500+aE)))
	dY = m.Env.PyObject_Hash(m, dX)
	a = m.M
	if dY == -1 {
		c = bx
		d = by
		goto a
	}
	bz = aE + 4
	if bz != 392 {
		aE = bz
		goto ai
	}
	dZ = m.G1
	bA = m.Env.PyLong_FromLong(m, int32(422))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[63]))) = bA
	if bA == 0 {
		c = bx
		d = by
		goto a
	}
	d0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	bB = 1
	S = m.Env.PyTuple_Pack(m, bB, b)
	a = m.M
	if S == 0 {
		goto aj
	}
	bC = m.G1
	bD = Fn5109(m, 0, bC+766480, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[64]))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		aF = bD
		goto ak
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[64])))
	aF = d2
ak:
	if aF != 0 {
		bG = aF
		goto am
	}
aj:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		aa = bB
		goto g
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[64])))
	bG = d5
am:
	bH = m.G1
	bI = 0
	bJ = Fn5109(m, bG, bH+766568, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[65]))) = bJ
	if bJ == bI {
		goto an
	}
	bK = m.G1
	bL = 0
	bM = Fn5109(m, bL, bK+766588, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[66]))) = bM
	if bM != 0 {
		goto ao
	}
an:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 != 0 {
		goto c
	}
ao:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 != 0 {
		goto c
	}
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 != 0 {
		goto c
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[67])))
	if ea == 0 {
		goto ap
	}
	aG = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[53])))
	ec = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[68])))
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[69])))
	ee = m.Env.PyObject_SetAttr(m, eb, ec, ed)
	a = m.M
	if ee < 0 {
		goto c
	}
ap:
	aH = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aH == 0 {
		goto c
	}
	ef = m.G1
	eg = m.Env.PyDict_GetItemString(m, aH, ef+17268)
	a = m.M
	if eg != 0 {
		goto aq
	}
	bN = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	ei = m.Env.PyDict_SetItemString(m, aH, bN+17268, eh)
	a = m.M
	if ei < 0 {
		goto c
	}
aq:
	s = m.G1
	aI = m.G23
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73]))) = s + 920868
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74]))) = s + 920812
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75]))) = s + 920800
	ej = Fn5110(m)
	a = m.M
	if ej < 0 {
		goto c
	}
	ek = Fn5111(m)
	a = m.M
	if ek < 0 {
		goto c
	}
	el = Fn5112(m)
	a = m.M
	if el < 0 {
		goto c
	}
	em = Fn5113(m)
	a = m.M
	if em < 0 {
		goto c
	}
	en = Fn5114(m)
	a = m.M
	if en < 0 {
		goto c
	}
	eo = Fn5115(m)
	a = m.M
	if eo < 0 {
		goto c
	}
	bO = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	bP = 1
	eq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[77])))
	x = Fn5116(m, eq, b+48, bP)
	a = m.M
	if x == 0 {
		aa = bP
		goto g
	}
	bQ = 1
	er = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[76])))
	E = Fn5117(m, x, bR)
	a = m.M
	if E == 0 {
		o = x
		p = bQ
		goto d
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[54])))
	eu = m.Env.PyDict_SetItem(m, et, bR, E)
	a = m.M
	if eu < 0 {
		e = x
		f = bQ
		g = E
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto r
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	aJ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	bW = 2
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[80])))
	l = Fn5116(m, ex, b+48, bW)
	a = m.M
	if l == 0 {
		aa = bW
		goto g
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[79])))
	aj = 2
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[78])))
	F = Fn5117(m, l, bZ)
	a = m.M
	if F == 0 {
		o = l
		p = aj
		goto d
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[54])))
	eA = m.Env.PyDict_SetItem(m, ez, bZ, F)
	a = m.M
	if eA < 0 {
		e = l
		f = aj
		g = F
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	G = Fn5117(m, l, bY)
	a = m.M
	if G == 0 {
		o = l
		p = aj
		goto d
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[54])))
	eD = m.Env.PyDict_SetItem(m, eC, bY, G)
	a = m.M
	if eD < 0 {
		e = l
		f = aj
		g = G
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	b6 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	b7 = 1
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[82])))
	y = Fn5116(m, eF, b+48, b7)
	a = m.M
	if y != 0 {
		goto ar
	}
	c = b7
	d = 3
	goto a
ae:
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(dS+920500+ag+132))) = ai
	bp = aB + bl
	bq = aC + 1
	if bq != 62 {
		ag = ag + 4
		aB = bp
		aC = bq
		goto ad
	}
	goto ah
h:
	aP = 0
	aQ = 1
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		c = aP
		d = aQ
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm == 0 {
		dp = aP
		dq = aQ
		goto p
	}
	c = aP
	d = aQ
	goto a
g:
	c = 1
	d = aa
	goto a
c:
	aa = 1
	goto g
f:
	aO = 1
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		c = aO
		d = q
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		c = aO
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aO
	d = q
	goto a
b:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if g == 0 {
		aa = f
		goto g
	}
	q = f
	r = g
	goto f
d:
	e = o
	f = p
	g = 0
	goto b
ar:
	b8 = 3
	eG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[81])))
	H = Fn5117(m, y, b9)
	a = m.M
	if H == 0 {
		o = y
		p = b8
		goto d
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[54])))
	eJ = m.Env.PyDict_SetItem(m, eI, b9, H)
	a = m.M
	if eJ < 0 {
		e = y
		f = b8
		g = H
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	ce = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	cf = 1
	eL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[84])))
	z = Fn5116(m, eL, b+48, cf)
	a = m.M
	if z == 0 {
		c = cf
		d = 4
		goto a
	}
	cg = 4
	eM = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[83])))
	I = Fn5117(m, z, ch)
	a = m.M
	if I == 0 {
		o = z
		p = cg
		goto d
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[54])))
	eP = m.Env.PyDict_SetItem(m, eO, ch, I)
	a = m.M
	if eP < 0 {
		e = z
		f = cg
		g = I
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cm = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	cn = 1
	eR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[86])))
	A = Fn5116(m, eR, b+48, cn)
	a = m.M
	if A == 0 {
		c = cn
		d = 5
		goto a
	}
	co = 5
	eS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[85])))
	J = Fn5117(m, A, cp)
	a = m.M
	if J == 0 {
		o = A
		p = co
		goto d
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[54])))
	eV = m.Env.PyDict_SetItem(m, eU, cp, J)
	a = m.M
	if eV < 0 {
		e = A
		f = co
		g = J
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	cu = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	aK = 1
	eX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[88])))
	B = Fn5116(m, eX, b+48, aK)
	a = m.M
	if B == 0 {
		c = aK
		d = 6
		goto a
	}
	cv = 6
	eY = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[87])))
	K = Fn5117(m, B, cw)
	a = m.M
	if K == 0 {
		o = B
		p = cv
		goto d
	}
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[54])))
	e1 = m.Env.PyDict_SetItem(m, e0, cw, K)
	a = m.M
	if e1 < 0 {
		e = B
		f = cv
		g = K
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto D
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cz {
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cA
	if cA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	aL = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[91])))
	n = Fn5116(m, e4, b+48, 2)
	a = m.M
	if n == 0 {
		c = aK
		d = 7
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[90])))
	ak = 7
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[89])))
	L = Fn5117(m, n, cD)
	a = m.M
	if L == 0 {
		o = n
		p = ak
		goto d
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[54])))
	e7 = m.Env.PyDict_SetItem(m, e6, cD, L)
	a = m.M
	if e7 < 0 {
		e = n
		f = ak
		g = L
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	N = Fn5117(m, n, cC)
	a = m.M
	if N == 0 {
		o = n
		p = ak
		goto d
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[54])))
	fa = m.Env.PyDict_SetItem(m, e9, cC, N)
	a = m.M
	if fa < 0 {
		e = n
		f = ak
		g = N
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	cK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	T = 1
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[93])))
	C = Fn5116(m, fc, b+48, T)
	a = m.M
	if C == 0 {
		c = T
		d = 8
		goto a
	}
	cL = 8
	fd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[92])))
	O = Fn5117(m, C, cM)
	a = m.M
	if O == 0 {
		o = C
		p = cL
		goto d
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[54])))
	fg = m.Env.PyDict_SetItem(m, ff, cM, O)
	a = m.M
	if fg < 0 {
		e = C
		f = cL
		g = O
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto J
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = T
		d = 11
		goto a
	}
	cR = 0
	al = 11
	cS = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[94])))
	fi = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[87])))
	fj = m.Env.PyDict_SetItem(m, i, fh, fi)
	a = m.M
	if fj < cR {
		e = i
		f = al
		g = cR
		goto b
	}
	cT = 0
	cU = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[95])))
	fl = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[85])))
	fm = m.Env.PyDict_SetItem(m, i, fk, fl)
	a = m.M
	if fm < cT {
		e = i
		f = al
		g = cT
		goto b
	}
	aM = 0
	cV = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[96])))
	fo = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[90])))
	fp = m.Env.PyDict_SetItem(m, i, fn, fo)
	a = m.M
	if fp < aM {
		e = i
		f = al
		g = aM
		goto b
	}
	U = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	fr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	fs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	ft = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	t = Fn5118(m, U+766432, fq, fr, fs, ft)
	a = m.M
	if t == 0 {
		e = i
		f = al
		g = aM
		goto b
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = i
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	if V == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	cW = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[54])))
	fw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[97])))
	fx = m.Env.PyDict_SetItem(m, fv, fw, t)
	a = m.M
	if !(0 <= fx) {
		q = 11
		r = t
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = T
		d = 20
		goto a
	}
	am = 20
	cZ = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[94])))
	fz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[87])))
	fA = m.Env.PyDict_SetItem(m, j, fy, fz)
	a = m.M
	if fA < 0 {
		q = am
		r = j
		goto f
	}
	c0 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[95])))
	fC = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[78])))
	fD = m.Env.PyDict_SetItem(m, j, fB, fC)
	a = m.M
	if fD < 0 {
		q = am
		r = j
		goto f
	}
	c1 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[96])))
	fF = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[89])))
	fG = m.Env.PyDict_SetItem(m, j, fE, fF)
	a = m.M
	if fG < 0 {
		q = am
		r = j
		goto f
	}
	W = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[100])))
	fI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[98])))
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
	fK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[101])))
	u = Fn5118(m, W+766448, fH, fI, fJ, fK)
	a = m.M
	if u == 0 {
		q = am
		r = j
		goto f
	}
	fL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = j
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	if X == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	c2 = 0
	c3 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[54])))
	fN = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[100])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, u)
	a = m.M
	if !(c2 <= fO) {
		e = u
		f = 20
		g = c2
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		c = T
		d = 29
		goto a
	}
	c6 = 0
	an = 29
	c7 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[102])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[83])))
	fR = m.Env.PyDict_SetItem(m, k, fP, fQ)
	a = m.M
	if fR < c6 {
		e = k
		f = an
		g = c6
		goto b
	}
	c8 = 0
	c9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[95])))
	fT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[79])))
	fU = m.Env.PyDict_SetItem(m, k, fS, fT)
	a = m.M
	if fU < c8 {
		e = k
		f = an
		g = c8
		goto b
	}
	aN = 0
	da = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[96])))
	fW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[103])))
	fX = m.Env.PyDict_SetItem(m, k, fV, fW)
	a = m.M
	if fX < aN {
		e = k
		f = an
		g = aN
		goto b
	}
	Y = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98])))
	f0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[54])))
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
	v = Fn5118(m, Y+766464, fY, fZ, f0, f1)
	a = m.M
	if v == 0 {
		e = k
		f = an
		g = aN
		goto b
	}
	f2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	if Z == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	db = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[54])))
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[104])))
	f5 = m.Env.PyDict_SetItem(m, f3, f4, v)
	a = m.M
	if !(0 <= f5) {
		q = 29
		r = v
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dd
	if dd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto c
	}
	de = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[54])))
	f7 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[106])))
	f8 = m.Env.PyDict_SetItem(m, f6, f7, P)
	a = m.M
	if !(0 <= f8) {
		q = 1
		r = P
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto e
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
R:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto e
	}
	gh = m.G1
	gi = m.G3
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+17263)
	a = m.M
	goto e
T:
	dv = 0
	goto U
}
func Fn6014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, dh, b, di, aq, ar, aW, dj, dk, D, ae, dl, dm, dn, af, aX int32
	var d, do, aY, dp, aZ, dq, ag, dr, ds, dt, a0, a1, du, i, a2, dv int32
	var N, dw, dx, as, dy, dz, dA, a3, q, dB, dC, dD, dE, dF, at, a4 int32
	var a5, a6, dG, O, a7, a8, dH, a9, dI, ba, dJ, dK, k, dL, dM, dN int32
	var dO, bb, bc, bd, be, bf, bg, dP, dQ, bh, dR, dS, P, bi, bj, bk int32
	var dT, bl, dU, bm, dV, dW, F, bn, bo, dX, dY, G, bp, dZ, bq, d0 int32
	var d1, ah, br, bs, bt, bu, bv, bw, bx, d2, by, d3, bz, d4, d5, H int32
	var bA, d6, bB, bC, d7, d8, bD, d9, bE, ea, eb, h, ec, r, ed, au int32
	var bF, ee, av, bG, ef, bH, bI, bJ, s, eg, eh, ei, ej, ek, ai, bK int32
	var bL, el, Q, aw, bM, ax, bN, bO, bP, bQ, R, bR, ay, az, aA, em int32
	var en, aB, bS, eo, ep, S, bT, eq, er, T, bU, aj, o, bV, bW, bX int32
	var es, et, bY, eu, ev, U, bZ, b0, b1, ew, b2, ex, b3, ey, ez, I int32
	var b4, b5, eA, eB, b6, eC, b7, eD, eE, t, eF, b8, eG, b9, eH, eI int32
	var e, ca, cb, eJ, cc, eK, cd, eL, eM, c, V, eN, ce, eO, eP, aC int32
	var cf, eQ, aD, cg, aE, u, eR, eS, eT, eU, eV, ak, ch, ci, eW, cj int32
	var eX, al, aF, ck, cl, cm, cn, co, W, cp, aG, aH, aI, eY, eZ, aJ int32
	var cq, e0, aK, cr, e1, aL, cs, aM, v, e2, e3, e4, e5, e6, am, ct int32
	var cu, e7, e8, e9, fa, fb, cv, fc, fd, fe, ff, fg, cw, fh, fi, fj int32
	var fk, w, fl, fm, fn, fo, fp, an, cx, cy, aN, aO, z, fq, fr, aP int32
	var f, cz, cA, cB, cC, fs, x, cD, cE, ft, aQ, fu, X, cF, cG, fv int32
	var fw, fx, cH, p, fy, cI, fz, cJ, fA, fB, J, cK, fC, fD, aR, aS int32
	var cL, cM, cN, cO, Y, K, cP, cQ, Z, cR, cS, cT, cU, cV, cW, cX int32
	var fE, fF, ao, cY, cZ, c0, c1, c2, c3, c4, c5, c6, l, j, n, c7 int32
	var c8, E, A, B, c9, da, db, dc, aT, aU, g, dd, C, y, ap, de int32
	var df, dg, aa, ab int32
	var fG int64
	var L, fH, fI, ac, ad float64
	_, _ = dn, dt
	aV = 0
	dh = m.G0
	b = dh - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	di = m.G1
	fG = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	if l3 == aV {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 73688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 99017
	dr = m.G26
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ag+98397, b)
	a = m.M
g:
	dg = m.G1
	Fn5924(m, dg+73621, 804, dg+1755)
	a = m.M
	aa = 0
	ab = b
j:
	m.G0 = ab + 80
	return aa
z:
	a2 = 805
	if i == 0 {
		g = a2
		goto b
	}
	dv = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[108])))
	dw = m.G5
	if N != dw {
		goto ag
	}
	dx = m.G5
	if i != dx {
		goto k
	}
	O = 1
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	dH = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[109])))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if ba == 0 {
		goto ah
	}
	dJ = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	k = dJ
ai:
	if k == 0 {
		g = a2
		goto b
	}
	dL = m.G33
	if k == dL {
		goto C
	}
	dM = m.G34
	if k == dM {
		goto C
	}
	dN = m.G5
	if k != dN {
		goto aj
	}
C:
	dO = m.G33
	bd = base.B2i32(k == dO)
ak:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if bd != 0 {
		goto B
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	bh = 806
	dR = m.G39
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	P = Fn5921(m, dS, b+68, -2147483647)
	a = m.M
	if P == bg {
		g = bh
		goto b
	}
	Fn6006(m, P, 0)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		g = bh
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	bk = 806
	if bj == 0 {
		aT = P
		aU = bk
		goto q
	}
	g = bk
b:
	dd = m.G1
	Fn5924(m, dd+73621, g, dd+1755)
	a = m.M
	C = 0
	y = b
m:
	ap = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if ap == 0 {
		aa = C
		ab = y
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < de {
		aa = C
		ab = y
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = df
	if df != 0 {
		aa = C
		ab = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aa = C
	ab = y
	goto j
al:
	du = m.Env.PyObject_GetAttr(m, d, aY)
	a = m.M
	i = du
	goto z
am:
	if D == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto g
r:
	do = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[111])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if aZ == 0 {
		goto al
	}
	dq = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	i = dq
	goto z
x:
	if l2 != 1 {
		goto af
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	d = af
	goto r
y:
	dj = m.G1
	dk = Fn5981(m, l3, l1+l2<<2, b+64, b+60, l2, aq, dj+73688)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dk < 0 {
		goto am
	}
	if l2 != 0 {
		d = D
		goto r
	}
	if D != 0 {
		d = D
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 73688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 99017
	dl = m.G26
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, ae+98397, b+32)
	a = m.M
	goto g
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto y
q:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	g = aU
	goto b
i:
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	if A == 0 {
		g = B
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < db {
		g = B
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dc
	if dc != 0 {
		g = B
		goto b
	}
	aT = A
	aU = B
	goto q
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if l != 0 {
		goto ap
	}
	g = n
	goto b
aq:
	dG = m.Env.PyUnicode_Equal(m, i, N)
	a = m.M
	O = base.B2i32(dG != 0)
	goto l
k:
	a3 = 805
	q = m.Env.PyObject_RichCompare(m, i, N, int32(2))
	a = m.M
	if q != 0 {
		goto ar
	}
	l = 0
	j = i
	n = a3
	goto c
ag:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dy = m.G12
	if as == dy {
		goto k
	}
	dz = m.G11
	if as != dz {
		goto as
	}
	if i != N {
		goto k
	}
	O = 1
	goto l
as:
	dA = m.G15
	if as != dA {
		goto k
	}
	if i != N {
		goto aq
	}
	O = 1
	goto l
ar:
	dB = m.G33
	if q == dB {
		goto G
	}
	dC = m.G34
	if q == dC {
		goto G
	}
	dD = m.G5
	if q != dD {
		goto at
	}
G:
	dE = m.G33
	at = base.B2i32(q == dE)
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	a6 = 0
	if at < a6 {
		l = a6
		j = i
		n = a3
		goto c
	}
	O = at
	goto l
at:
	dF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	at = dF
	goto au
B:
	dT = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[112])))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bm == 0 {
		goto av
	}
	dV = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	F = dV
aw:
	if F != 0 {
		goto ax
	}
	g = 807
	goto b
ah:
	dK = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	k = dK
	goto ai
aj:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bb <= bc {
		bd = bc
		goto ak
	}
	l = bb
	j = k
	n = 805
	goto c
av:
	dW = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	F = dW
	goto aw
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	dX = m.G5
	if F != dX {
		goto ay
	}
	dY = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[113])))
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	bq = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	ah = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483644), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	if ah != 0 {
		goto aA
	}
	g = 808
	goto b
ay:
	d2 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[112])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bz == 0 {
		goto aB
	}
	d4 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	H = d4
aC:
	bA = 810
	if H == 0 {
		g = bA
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	d7 = m.G11
	if d6 != d7 {
		goto aD
	}
	d8 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[112])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bE == 0 {
		goto aE
	}
	ea = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	h = ea
aF:
	if h == 0 {
		g = bA
		goto b
	}
	ec = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[116])))
	ed = m.G5
	if r == ed {
		goto L
	}
	au = 0
	if h == r {
		o = au
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = m.G12
	if bF != ee {
		goto aG
	}
	L = *(*float64)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(av) {
		goto aH
	}
	bG = 1
	ef = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if base.F64_lt(L, base.F64_convert_i32_s(ef*(bG-av&3))) != 0 {
		o = bG
		goto d
	}
s:
	o = 0
d:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if o == 0 {
		goto aI
	}
aD:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	bY = 811
	eu = m.G39
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	U = Fn5921(m, ev, b+68, -2147483647)
	a = m.M
	if U == bX {
		g = bY
		goto b
	}
	Fn6006(m, U, 0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		g = bY
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	b1 = 811
	if b0 == 0 {
		aT = U
		aU = b1
		goto q
	}
	g = b1
	goto b
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		C = bv
		y = b
		goto m
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	C = bx
	y = b
	goto m
aB:
	d5 = m.Env.PyObject_GetAttr(m, d, by)
	a = m.M
	H = d5
	goto aC
aI:
	ew = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[114])))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b3 == 0 {
		goto aJ
	}
	ey = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, d, b2)
	a = m.M
	I = ey
aK:
	if I != 0 {
		goto aL
	}
	g = 814
	goto b
aE:
	eb = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	h = eb
	goto aF
n:
	o = int32(uint32(aj) >> 31)
	goto d
t:
	if T == 0 {
		o = au
		goto d
	}
	if Q&2 != 0 {
		goto aM
	}
	bU = T
aN:
	aj = bU
	goto n
aO:
	eq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	er = *(*int32)(unsafe.Add(a, uint32(r)+12))
	T = eq - er
	goto t
o:
	bT = 0
	if bT <= S {
		o = S
		goto d
	}
	l = bT
	j = h
	n = 810
	goto c
L:
	eo = m.Env.PyObject_RichCompare(m, h, r, int32(0))
	a = m.M
	ep = Fn5998(m, eo)
	a = m.M
	S = ep
	goto o
aG:
	el = m.G11
	if bF != el {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if Q != aw {
		goto aP
	}
	R = int32(uint32(Q) >> 3)
aQ:
	if R == 0 {
		o = au
		goto d
	}
	if R == 1 {
		goto aO
	}
	bR = R<<2 + 8
	ay = R
	az = h + bR
	aA = r + bR
aR:
	em = *(*int32)(unsafe.Add(a, uint32(az)))
	en = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = em - en
	if uint32(ay) < 2 {
		T = aB
		goto t
	}
	bS = -4
	if aB == 0 {
		ay = ay + -1
		az = az + bS
		aA = aA + bS
		goto aR
	}
	T = aB
	goto t
aH:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto aS
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto s
	}
	o = 1
	goto d
aS:
	bH = av & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto aT
	}
	bI = 1
	if uint32(bI) < uint32(bH) {
		goto s
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		o = bI
		goto d
	}
aU:
	bJ = 0
	s = m.Env.PyObject_RichCompare(m, h, r, bJ)
	a = m.M
	if s != 0 {
		goto aV
	}
	l = bJ
	j = h
	n = 810
	goto c
aT:
	if bH == 0 {
		o = 1
		goto d
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		goto s
	}
	goto aU
aV:
	eg = m.G33
	if s == eg {
		goto O
	}
	eh = m.G34
	if s == eh {
		goto O
	}
	ei = m.G5
	if s != ei {
		goto aW
	}
O:
	ej = m.G33
	ai = base.B2i32(s == ej)
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		S = ai
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		S = ai
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = ai
	goto o
aW:
	ek = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	ai = ek
	goto aX
aP:
	bM = 3
	ax = Q & bM
	bN = aw & bM
	if !(uint32(ax) <= uint32(bN)) {
		aj = -1
		goto n
	}
	if !(uint32(bN) <= uint32(ax)) {
		aj = 1
		goto n
	}
	bO = 3
	bP = int32(uint32(Q) >> (uint(bO) % 32))
	bQ = (bP - int32(uint32(aw)>>(uint(bO)%32))) * (1 - ax)
	if bQ != 0 {
		aj = bQ
		goto n
	}
	R = bP
	goto aQ
aM:
	bU = 0 - T
	goto aN
aJ:
	ez = m.Env.PyObject_GetAttr(m, d, b2)
	a = m.M
	I = ez
	goto aK
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	eA = m.G5
	if I == eA {
		goto Q
	}
	eB = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[114])))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if b7 == 0 {
		goto aY
	}
	eD = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, d, b6)
	a = m.M
	t = eD
aZ:
	if t != 0 {
		goto a0
	}
	g = 815
	goto b
R:
	E = x
	A = 0
	B = 818
	goto i
p:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		C = c4
		y = b
		goto m
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	C = c6
	y = b
	goto m
Q:
	fs = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[113])))
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cD + 1
a1:
	cE = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[118])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[119])))
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ft, aQ, fu)
	a = m.M
	if X == 0 {
		goto a2
	}
	cF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cF {
		p = X
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cF + 1
	p = X
S:
	fy = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[112])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cJ == 0 {
		goto a3
	}
	fA = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	J = fA
a4:
	cK = 818
	if J == 0 {
		E = x
		A = p
		B = cK
		goto i
	}
	fC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fD = m.G32
	if fC == fD {
		goto a5
	}
	Y = p
	K = 0
	cP = b + 68
	cQ = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	Z = Fn5921(m, Y, cP, cQ)
	a = m.M
	if K == 0 {
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto u
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto T
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto U
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	if Z != 0 {
		goto a7
	}
	E = x
	A = 0
	B = cK
	goto i
aY:
	eE = m.Env.PyObject_GetAttr(m, d, b6)
	a = m.M
	t = eE
	goto aZ
a0:
	eF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[112])))
	eG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b9 == 0 {
		goto a8
	}
	eH = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, t, b8)
	a = m.M
	e = eH
a9:
	if e != 0 {
		goto ba
	}
	l = 0
	j = t
	n = 815
	goto c
a8:
	eI = m.Env.PyObject_GetAttr(m, t, b8)
	a = m.M
	e = eI
	goto a9
ba:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	eJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[112])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cd == 0 {
		goto bb
	}
	eL = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	c = eL
bc:
	if c != 0 {
		goto bd
	}
	E = e
	A = 0
	B = 815
	goto i
bb:
	eM = m.Env.PyObject_GetAttr(m, d, cc)
	a = m.M
	c = eM
	goto bc
bd:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G12
	if V != eN {
		goto be
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = m.G12
	if ce != eO {
		goto bf
	}
	fH = *(*float64)(unsafe.Add(a, uint32(e)+8))
	fI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(fH, fI) != 0 {
		goto e
	}
	f = 1
a:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if f == 0 {
		goto p
	}
	goto Q
v:
	f = base.B2i32(aP != 0)
	goto a
e:
	f = 0
	goto a
bg:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = fq - fr
	goto v
f:
	if 0 <= z {
		f = z
		goto a
	}
	l = e
	j = c
	n = 815
	goto c
w:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	z = aO
	goto f
h:
	w = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if w != 0 {
		goto bh
	}
	l = e
	j = c
	n = 815
	goto c
be:
	eW = m.G11
	if V != eW {
		goto bi
	}
	if e == c {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G11
	if cj != eX {
		goto bj
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al != aF {
		goto bk
	}
	W = int32(uint32(al) >> 3)
bl:
	if W != 0 {
		goto bm
	}
	f = 0
	goto a
bf:
	eP = m.G11
	if ce != eP {
		goto h
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aC) {
		goto bn
	}
	cf = 1
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(ac, base.F64_convert_i32_s(eQ*(cf-aC&3))) != 0 {
		goto e
	}
	f = cf
	goto a
bn:
	aD = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ac)<<1) {
		f = aD
		goto a
	}
	cg = aC & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bo
	}
	aE = 1
	if uint32(aE) < uint32(cg) {
		f = aE
		goto a
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		f = aE
		goto a
	}
bp:
	u = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if u != 0 {
		goto bq
	}
	l = e
	j = c
	n = 815
	goto c
bo:
	if cg == 0 {
		f = aD
		goto a
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		f = aD
		goto a
	}
	goto bp
bq:
	eR = m.G33
	if u == eR {
		goto Y
	}
	eS = m.G34
	if u == eS {
		goto Y
	}
	eT = m.G5
	if u != eT {
		goto br
	}
Y:
	eU = m.G33
	ak = base.B2i32(u == eU)
bs:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		z = ak
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci == 0 {
		aN = u
		aO = ak
		goto w
	}
	z = ak
	goto f
br:
	eV = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	ak = eV
	goto bs
bi:
	e7 = m.G15
	if V != e7 {
		goto bt
	}
	if e == c {
		goto e
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = m.G15
	if e8 != e9 {
		goto h
	}
	fa = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	f = base.B2i32(fa == 0)
	goto a
bj:
	e0 = m.G12
	if cj != e0 {
		goto h
	}
	ad = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aK) {
		goto bu
	}
	cr = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(ad, base.F64_convert_i32_s(e1*(cr-aK&3))) != 0 {
		f = cr
		goto a
	}
	goto e
bk:
	ck = 3
	cl = al & ck
	if cl != aF&ck {
		f = 1
		goto a
	}
	cm = 1
	cn = 3
	co = int32(uint32(al) >> (uint(cn) % 32))
	if base.B2i32(co-int32(uint32(aF)>>(uint(cn)%32)) != 0)&base.B2i32(cl != cm) != 0 {
		f = cm
		goto a
	}
	W = co
	goto bl
bm:
	if W == 1 {
		goto bg
	}
	cp = W<<2 + 8
	aG = W
	aH = e + cp
	aI = c + cp
bv:
	eY = *(*int32)(unsafe.Add(a, uint32(aH)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = eY - eZ
	if uint32(aG) < 2 {
		aP = aJ
		goto v
	}
	cq = -4
	if aJ == 0 {
		aG = aG + -1
		aH = aH + cq
		aI = aI + cq
		goto bv
	}
	aP = aJ
	goto v
bu:
	aL = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ad)<<1) {
		f = aL
		goto a
	}
	cs = aK & 3
	if base.F64_ge(ad, float64(0)) == 0 {
		goto bw
	}
	aM = 1
	if uint32(aM) < uint32(cs) {
		f = aM
		goto a
	}
	if base.F64_lt(ad, float64(1.073741824e+09)) != 0 {
		f = aM
		goto a
	}
bx:
	v = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if v != 0 {
		goto by
	}
	l = e
	j = c
	n = 815
	goto c
bw:
	if cs == 0 {
		f = aL
		goto a
	}
	if base.F64_gt(ad, float64(-1.073741824e+09)) != 0 {
		f = aL
		goto a
	}
	goto bx
by:
	e2 = m.G33
	if v == e2 {
		goto Z
	}
	e3 = m.G34
	if v == e3 {
		goto Z
	}
	e4 = m.G5
	if v != e4 {
		goto bz
	}
Z:
	e5 = m.G33
	am = base.B2i32(v == e5)
bA:
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		z = am
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu == 0 {
		aN = v
		aO = am
		goto w
	}
	z = am
	goto f
bz:
	e6 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	am = e6
	goto bA
bt:
	fb = m.G17
	if V != fb {
		goto bB
	}
	if e == c {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G17
	if cv != fc {
		goto bC
	}
	fd = Fn6015(m, e, c)
	a = m.M
	f = fd
	goto a
bB:
	fg = m.G25
	if V != fg {
		goto h
	}
	if e == c {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G25
	if cw != fh {
		goto bD
	}
	fi = Fn6017(m, e, c)
	a = m.M
	f = fi
	goto a
bC:
	fe = m.G25
	if cv != fe {
		goto h
	}
	ff = Fn6016(m, e, c)
	a = m.M
	f = ff
	goto a
bD:
	fj = m.G17
	if cw != fj {
		goto h
	}
	fk = Fn6018(m, e, c)
	a = m.M
	f = fk
	goto a
bh:
	fl = m.G33
	if w == fl {
		goto aa
	}
	fm = m.G34
	if w == fm {
		goto aa
	}
	fn = m.G5
	if w != fn {
		goto bE
	}
aa:
	fo = m.G33
	an = base.B2i32(w == fo)
bF:
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cx {
		z = an
		goto f
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cy
	if cy != 0 {
		z = an
		goto f
	}
	aN = w
	aO = an
	goto w
bE:
	fp = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	an = fp
	goto bF
a2:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bG
	}
	fv = m.G8
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cG, fw)
	a = m.M
	if fx == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cH = Fn5927(m, aQ)
	a = m.M
	if cH == 0 {
		goto R
	}
	p = cH
	goto S
a3:
	fB = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	J = fB
	goto a4
a5:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cL + 1
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cM {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cM + 1
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	Y = aR
	K = aS
	cP = b + 64
	cQ = 2
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	cX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	ao = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto ad
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	if ao == 0 {
		g = 817
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto p
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto p
ap:
	E = l
	A = 0
	B = n
	goto i
}
func Fn6553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d3, b, E, d4, ax, ay, a7, az, a8, aA, a9, aB, ba, aC, bb, aD int32
	var bc, aE, bd, aF, be, d5, d6, bf, d7, bg, d8, bh, F, bi, d9, bj int32
	var ea, bk, G, bl, eb, bm, ec, bn, H, bo, ed, bp, ee, bq, I, br int32
	var ef, bs, eg, bt, J, eh, aG, ei, aH, ej, aI, bu, aJ, bv, aK, bw int32
	var aL, bx, aM, by, aN, bz, aO, bA, aP, bB, bC, ek, bD, el, bE, aQ int32
	var bF, em, bG, en, bH, aR, bI, eo, bJ, ep, bK, aS, bL, eq, bM, er int32
	var bN, aT, bO, es, bP, et, bQ, K, eu, bR, bS, ev, ew, ex, c, u int32
	var v, w, x, ey, ez, eA, bT, eB, eC, eD, eE, bU, bV, aa, bW, bX int32
	var y, bY, eF, aU, eG, L, bZ, b0, eH, eI, eJ, b1, d, b2, eK, aV int32
	var eL, N, b3, b4, eM, eN, eO, b5, e, b6, eP, aW, eQ, O, b7, b8 int32
	var eR, eS, eT, b9, h, P, f, ca, eU, eV, eW, cb, eX, eY, eZ, cc int32
	var e0, e1, e2, cd, e3, e4, e5, e6, e7, aX, aY, ce, cf, cg, ch, ci int32
	var Q, z, cj, i, ck, cl, cm, cn, co, cp, cq, cr, aZ, e8, e9, R int32
	var p, cs, ct, cu, cv, fa, cw, a0, fb, cx, cy, cz, cA, q, S, cB int32
	var cC, T, cD, A, cE, cF, cG, cH, cI, cJ, cK, cL, r, fc, fd, fe int32
	var cM, cN, cO, ab, a1, ff, fg, fh, cP, cQ, fi, fj, g, cR, cS, cT int32
	var fk, s, cU, fl, fm, ac, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, a2, c6, c7, c8, c9, U, V, W, X, da, db, dc, dd, de, df int32
	var j, k, l, n, o, t, B, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, a3, C, D, dr, ds, ad, a4, a5, dt, ae, Y, du, dv, af int32
	var dw, dx, ag, dy, dz, ah, dA, dB, ai, dC, dD, aj, dE, dF, ak, dG int32
	var dH, al, dI, dJ, am, dK, dL, a6, an, fn, fo, fp, ao, dM, dN, ap int32
	var dO, dP, aq, dQ, dR, ar, dS, dT, as, dU, dV, at, dW, dX, au, dY int32
	var dZ, av, d0, d1, d2, Z int32
	var aw, fq, fr, fs, ft int64
	_, _, _ = eu, ex, fp
	d3 = m.G0
	b = d3 - 144
	m.G0 = b
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	E = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
	fq = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	if l3 == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto f
	}
	if ax == 0 {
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
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	case 8:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 26280
	eu = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto av
	}
	bR = K + 7019
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	if l2 < 3 {
		goto ax
	}
	bS = 8
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	ev = m.G26
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, K+98397, b)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap == 0 {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto g
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dP
	if dP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto h
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar == 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as == 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dV
	if dV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at == 0 {
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if au == 0 {
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dY {
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dZ
	if dZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av == 0 {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d0 {
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d1
	if d1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	d2 = m.G1
	Fn6430(m, d2+75543, 553, d2+3728)
	a = m.M
	Z = 0
e:
	m.G0 = b + 144
	return Z
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dM {
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	if dN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 26280
	fn = m.G26
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, an+98397, b+32)
	a = m.M
	goto f
a:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
az:
	eB = m.G33
	if c == eB {
		goto P
	}
	eC = m.G34
	if c == eC {
		goto P
	}
	eD = m.G5
	if c != eD {
		goto aA
	}
P:
	eE = m.G33
	bV = base.B2i32(c == eE)
aB:
	if bV == 0 {
		goto aC
	}
	y = c
o:
	bY = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[125])))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[126])))
	eG = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aU, eG)
	a = m.M
	if L == 0 {
		goto aD
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		d = L
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ + 1
	d = L
Q:
	b2 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[125])))
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[127])))
	eL = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aV, eL)
	a = m.M
	if N == 0 {
		goto aE
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		e = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b3 + 1
	e = N
R:
	b6 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[125])))
	aW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[128])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eP, aW, eQ)
	a = m.M
	if O == 0 {
		goto aF
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		h = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b7 + 1
	h = O
S:
	P = 628
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aG
	}
	da = h
	db = 0
	dc = e
	dd = d
	de = P
aH:
	df = 0
	j = df
	k = da
	l = db
	n = dc
	o = dd
	t = df
	B = de
b:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if l == 0 {
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto p
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto r
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dn
	if dn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		goto s
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	dq = m.G1
	Fn6430(m, dq+75543, B, dq+3728)
	a = m.M
	a3 = 0
	if t == a3 {
		ad = a3
		goto t
	}
	C = a3
	D = t
u:
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		ad = C
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		ad = C
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ad = C
t:
	ae = y
	Y = ad
aI:
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto U
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == 0 {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dD
	if dD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aj == 0 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dG {
		goto A
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	if dH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if al == 0 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto B
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if am == 0 {
		Z = Y
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		Z = Y
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		Z = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Z = Y
	goto e
G:
	switch l2 + -3 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aJ
	default:
		goto au
	}
H:
	d5 = m.G1
	d6 = Fn6535(m, l3, l1+l2<<2, b+64, b+112, l2, ax, d5+77850)
	a = m.M
	if d6 < 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bf != 0 {
		F = bf
		goto aK
	}
	d7 = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bg {
		goto aL
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bg + 1
aL:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	F = bh
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi != 0 {
		G = bi
		goto aM
	}
	d9 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bj {
		goto aN
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bj + 1
aN:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	G = bk
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bl != 0 {
		H = bl
		goto aO
	}
	eb = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bm {
		goto aP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bm + 1
aP:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	H = bn
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bo != 0 {
		I = bo
		goto aQ
	}
	ed = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bp {
		goto aR
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bp + 1
aR:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	I = bq
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if br != 0 {
		J = br
		goto aS
	}
	ef = m.G33
	bs = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bs {
		goto aT
	}
	eg = m.G33
	*(*int32)(unsafe.Add(a, uint32(eg))) = bs + 1
aT:
	bt = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	J = bt
aS:
	if 2 < uint32(l2) {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if eh != 0 {
		goto aU
	}
	a6 = l2
	goto n
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	goto H
J:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	goto I
K:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	goto J
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	goto K
M:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	goto L
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	goto M
O:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	goto N
at:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	goto O
aU:
	aG = l2 + 1
	if aG == 3 {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b+112+aG<<2)))
	if ei == 0 {
		a6 = aG
		goto n
	}
	aH = l2 + 2
	if aH == 3 {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b+112+aH<<2)))
	if ej == 0 {
		a6 = aH
		goto n
	}
	c = H
	u = F
	v = G
	w = I
	x = J
	goto a
V:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bz + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bA + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	bC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bC != 0 {
		aQ = bC
		goto a6
	}
	ek = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bD {
		goto a7
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bD + 1
a7:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	aQ = bE
a6:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		aR = bF
		goto a8
	}
	em = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bG {
		goto a9
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bG + 1
a9:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	aR = bH
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bI != 0 {
		aS = bI
		goto ba
	}
	eo = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bJ {
		goto bb
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bJ + 1
bb:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	aS = bK
ba:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		aT = bL
		goto bc
	}
	eq = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bM {
		goto bd
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = bM + 1
bd:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	aT = bN
bc:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO != 0 {
		c = aS
		u = aQ
		v = aR
		w = aT
		x = bO
		goto a
	}
	es = m.G33
	bP = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < bP {
		goto be
	}
	et = m.G33
	*(*int32)(unsafe.Add(a, uint32(et))) = bP + 1
be:
	bQ = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	c = aS
	u = aQ
	v = aR
	w = aT
	x = bQ
	goto a
W:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = by + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	goto V
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bx + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	goto W
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bw + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	goto X
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bv + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	goto Y
aJ:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	goto Z
av:
	bR = K + 7679
	goto aw
ax:
	bS = 3
	goto ay
C:
	dt = m.G1
	Fn6430(m, dt+75543, a5, dt+3728)
	a = m.M
	ae = a4
	Y = 0
	goto aI
aA:
	bU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aB
	}
	a4 = c
	a5 = 622
	goto C
aC:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		a4 = c
		a5 = 623
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		y = aa
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		y = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = aa
	goto o
D:
	a4 = y
	a5 = 624
	goto C
aD:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto bk
	}
	eH = m.G8
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, b0, eI)
	a = m.M
	if eJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	b1 = Fn6437(m, aU)
	a = m.M
	if b1 == 0 {
		goto D
	}
	d = b1
	goto Q
c:
	da = 0
	db = U
	dc = V
	dd = W
	de = X
	goto aH
aa:
	c9 = 0
	U = c9
	V = c9
	W = d
	X = 625
	goto c
aE:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bl
	}
	eM = m.G8
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, b4, eN)
	a = m.M
	if eO == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	b5 = Fn6437(m, aV)
	a = m.M
	if b5 == 0 {
		goto aa
	}
	e = b5
	goto R
ab:
	U = 0
	V = c7
	W = d
	X = c8
	goto c
ac:
	c7 = e
	c8 = 626
	goto ab
aF:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto bm
	}
	eR = m.G8
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, b8, eS)
	a = m.M
	if eT == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	b9 = Fn6437(m, aW)
	a = m.M
	if b9 == 0 {
		goto ac
	}
	h = b9
	goto S
aG:
	ca = 0
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[129])))
	eW = m.Env.PyDict_SetItem(m, f, eV, ez)
	a = m.M
	if !(ca <= eW) {
		j = f
		k = h
		l = ca
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cb = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[130])))
	eZ = m.Env.PyDict_SetItem(m, f, eY, ey)
	a = m.M
	if !(cb <= eZ) {
		j = f
		k = h
		l = cb
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cc = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[131])))
	e2 = m.Env.PyDict_SetItem(m, f, e1, u)
	a = m.M
	if !(cc <= e2) {
		j = f
		k = h
		l = cc
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cd = 0
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[132])))
	e5 = m.Env.PyDict_SetItem(m, f, e4, y)
	a = m.M
	if !(cd <= e5) {
		j = f
		k = h
		l = 0
		n = e
		o = d
		t = cd
		B = P
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G32
	if e6 == e7 {
		goto bn
	}
	ci = b + 68
	Q = e
	z = 0
	cj = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	i = Fn6428(m, Q, ci, cj)
	a = m.M
	if z == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cq {
		goto af
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cr
	if cr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	aZ = 0
	if i != 0 {
		goto bp
	}
	c7 = aZ
	c8 = 625
	goto ab
bn:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ce {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ce + 1
bq:
	cf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cf {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cf + 1
br:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	ci = b + 64
	Q = aX
	z = aY
	cj = 3
	goto bo
bp:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e9 = m.G32
	if e8 != e9 {
		goto bs
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cs {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cs + 1
bt:
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ct {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ct + 1
bu:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	fa = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[133])))
	if cw == 0 {
		goto bv
	}
	q = cw
	S = R
	cB = b + 64
	cC = 1
	T = p
bw:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cD + 1
bx:
	A = m.Env.PyObject_Vectorcall(m, S, cB, cC, q)
	a = m.M
	if T == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	if A == 0 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto by
	}
	fc = m.G1
	fd = m.G6
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetString(m, fe, fc+46945)
	a = m.M
al:
	c6 = m.G1
	Fn6430(m, c6+75543, 635, c6+3728)
	a = m.M
	C = 0
	D = A
	goto u
bv:
	cy = 624
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto am
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	U = i
	V = aZ
	W = R
	X = cy
	goto c
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fb = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[133])))
	if cx != a0 {
		q = cx
		S = d
		cB = b + 68
		cC = -2147483648
		T = a0
		goto bw
	}
	U = i
	V = 0
	W = d
	X = 624
	goto c
am:
	U = i
	V = aZ
	W = R
	X = cy
	goto c
by:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cN = b + 68
	cO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[134])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[135])))
	if a1 != ff {
		goto bA
	}
	cP = 24
bB:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab+cP)))
	if cQ == 0 {
		goto an
	}
	fi = m.T0[cQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, cN, -2147483646, 0)
	a = m.M
	g = fi
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if g == 0 {
		goto al
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cT + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	fk = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[136])))
	if s == 0 {
		goto bE
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
bF:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[137])))
	ac = m.Env.PyObject_VectorcallMethod(m, fm, b+64, int32(-2147483647), s)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto aq
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto ar
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if ac == 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto as
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	c3 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		C = c3
		D = A
		goto u
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	C = c5
	D = A
	goto u
an:
	fj = m.Env.PyObject_VectorcallDict(m, ab, cN, int32(-2147483646), int32(0))
	a = m.M
	g = fj
	goto bC
bA:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+85)))
	if fg&8 == 0 {
		goto an
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	cP = fh
	goto bB
bE:
	a2 = 0
	j = a2
	k = a2
	l = a2
	n = g
	o = g
	t = A
	B = 635
	goto b
}
func Fn7025(m *base.Module, l0 int32) {
	a := m.M
	var bB, bC, bD, bE, bF, bG, bH, b, X, Y, c, Z, aa, d, ab, ac int32
	var e, ad, ae, f, af, ag, g, ah, ai, h, aj, ak, i, al, am, j int32
	var an, ao, k, ap, aq, l, ar, as, n, at, au, o, av, aw, p, ax int32
	var ay, q, az, aA, r, aB, aC, s, aD, aE, t, aF, aG, u, aH, aI int32
	var v, aJ, aK, w, aL, aM, x, aN, aO, y, aP, aQ, z, aR, aS, A int32
	var aT, aU, B, aV, aW, C, aX, aY, D, aZ, a0, E, a1, a2, F, a3 int32
	var a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc, K, bd, be int32
	var L, bf, bg, N, bh, bi, O, bj, bk, P, bl, bm, Q, bn, bo, R int32
	var bp, bq, S, br, bs, T, bt, bu, U, bv, bw, V, bx, by, bI, bz int32
	var W, bJ, bA, bK int32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+196))
	if bC == 0 {
		goto a
	}
	bD = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bD != 0 {
		goto a
	}
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if bG != bE+3749 {
		goto a
	}
	bH = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bH != 0 {
		goto U
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if T == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if U == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if V == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	bI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[138])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[138]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+935732+W<<2+1912))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn9198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d4, b, bf, d5, aL, aM, bg, aN, bh, aO, d6, d7, bi, d8, ae, bj int32
	var aP, d9, af, ea, eb, ec, ag, bk, bl, ah, bm, aQ, aR, bn, ed, ai int32
	var bo, F, v, R, S, ee, aS, G, ef, bp, aT, N, eg, bq, br, bs int32
	var eh, ei, ej, aj, bt, bu, bv, bw, aU, bx, ek, aV, w, x, by, bz int32
	var el, em, H, bA, bB, en, bC, ak, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var eo, bL, ep, al, am, I, A, eq, bM, er, es, et, eu, ev, aW, ew int32
	var bN, aX, bO, ex, bP, aY, bQ, ey, ez, aZ, eA, c, bR, bS, eB, an int32
	var bT, eC, bU, bV, eD, eE, a0, d, bW, eF, ao, bX, eG, bY, bZ, eH int32
	var eI, a1, b0, e, eJ, b1, eK, b2, eL, eM, f, a2, eN, b3, eO, b4 int32
	var eP, eQ, g, eR, b5, eS, b6, eT, eU, J, s, a3, K, b7, b8, eV int32
	var a4, ap, eW, eX, eY, b9, h, ca, cb, eZ, cc, e0, cd, e1, e2, t int32
	var L, ce, cf, cg, e3, ch, e4, ci, e5, e6, y, cj, a5, e7, e8, T int32
	var e9, O, ck, cl, cm, cn, co, cp, U, fa, fb, u, cq, cr, cs, ct int32
	var fc, aq, fd, fe, ff, cu, B, a6, fg, fh, fi, cv, cw, fj, fk, fl int32
	var a7, a8, a9, ba, cx, V, cy, cz, cA, cB, cC, cD, cE, fm, fn, fo int32
	var ar, bb, fp, fq, cF, cG, fr, fs, P, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, as, W, ft, cR, cS, X, Y, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, at, au, av, aw, ax, ay int32
	var az, c9, fu, fv, fw, fx, fy, da, i, j, k, l, n, o, p, q int32
	var r, Z, aA, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, z, bc, fz, ds, dt, bd, du, aa, dv, be, dw, ab int32
	var dx, ac, dy, dz, dA, aB, dB, dC, dD, dE, dF, dG, Q, aC, aD, fA int32
	var fB, aE, dH, dI, dJ, dK, fC, fD, dL, dM, fE, fF, C, D, dN, aF int32
	var dO, dP, dQ, dR, dS, dT, aG, dU, dV, aH, dW, dX, aI, dY, dZ, fG int32
	var E, aJ, d0, d1, aK, d2, d3, ad int32
	var fH int64
	_, _, _, _, _ = ec, eg, ej, fy, fB
	d4 = m.G0
	b = d4 - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bf = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	fH = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fH
	if l3 == 0 {
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto j
	}
	if aL == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 64735
	eg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ar
	}
	bq = N + 7019
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	if l2 < 1 {
		goto at
	}
	br = 2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	if l2 < 1 {
		goto av
	}
	bs = N + 26280
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	eh = m.G26
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, N+98397, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	bv = m.G1
	Fn9099(m, bv+64701, 173, bv+1117)
	a = m.M
	ad = 0
e:
	m.G0 = b + 176
	return ad
M:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
ax:
	bz = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	H = m.Env.PyObject_VectorcallMethod(m, em, b+128, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	en = m.G1
	if H == 0 {
		goto ay
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aV
	if ak == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	if w == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto m
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		E = H
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		E = H
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		E = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	E = H
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d1
	if d1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		ad = E
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d2 {
		ad = E
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3
	if d3 != 0 {
		ad = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ad = E
	goto e
az:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx + 1
aB:
	ek = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	aV = G
	w = aU
	x = ek
	goto M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aS = ee
aC:
	G = *(*int32)(unsafe.Add(a, uint32(aS)))
	if G == 0 {
		goto aD
	}
	ef = m.G5
	if G != ef {
		goto az
	}
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bp != 0 {
		aS = bp
		goto aC
	}
	aT = 0
	aV = aT
	w = aT
	x = aT
	goto M
J:
	switch l2 + -1 {
	case 0:
		aQ = 0
		goto O
	case 1:
		goto aE
	default:
		goto aq
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
K:
	aO = 0
	d6 = m.G1
	d7 = Fn9199(m, l3, l1+l2<<2, b+128, aO, b+72, l2, aL, d6+64735, aO)
	a = m.M
	if d7 < aO {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi != 0 {
		aP = bi
		goto aF
	}
	d8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[143])))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	aP = ae
aF:
	if l2 != 0 {
		F = aP
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d9 != 0 {
		F = aP
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 64735
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 99017
	ea = m.G26
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, af+98397, b+48)
	a = m.M
	goto j
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	goto K
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto L
O:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bn + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	if aQ != 0 {
		F = aQ
		goto g
	}
	ed = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[143])))
	bo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bo + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	F = ai
	goto g
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	aQ = ah
	goto O
ar:
	bq = N + 7679
	goto as
at:
	br = 1
	goto au
av:
	bs = N + 99017
	goto aw
ay:
	bJ = 176
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	eo = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(S)+88))
	ep = m.G54
	if bL != 0 {
		goto aM
	}
	C = bJ
	D = eo + 1117
b:
	dN = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aV
	if aF == 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto o
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dP
	if dP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto p
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if x == 0 {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		goto q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aG == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dU {
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dV
	if dV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aH == 0 {
		goto s
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto s
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dX
	if dX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aI == 0 {
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto t
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	fG = m.G1
	Fn9099(m, fG+64701, C, D)
	a = m.M
	E = 0
	goto f
aM:
	if H != 0 {
		goto aN
	}
	al = 176
aO:
	if H != 0 {
		goto aP
	}
	am = en + 1117
aQ:
	I = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ep)))
	if I == A {
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	if bM&67108864 == 0 {
		goto aR
	}
	er = Fn9110(m, I, A)
	a = m.M
	aZ = er
P:
	if aZ != 0 {
		goto h
	}
	C = al
	D = am
	goto b
aN:
	al = 0
	goto aO
aP:
	am = 0
	goto aQ
h:
	eA = m.G1
	Fn9099(m, eA+64701, al, am)
	a = m.M
	Fn9200(m, S, b+172, b+168, b+164)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G54
	if bS != eB {
		goto aT
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bT {
		d = an
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bT + 1
	d = an
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = m.G54
	if bW != eF {
		goto aU
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bX {
		e = ao
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bX + 1
	e = ao
R:
	eJ = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[144])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b2 == 0 {
		goto aV
	}
	eL = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	f = eL
aW:
	a2 = 0
	if f != 0 {
		goto aX
	}
	cY = 181
	cZ = a2
	c0 = 0
	c1 = d
	c2 = e
aY:
	c3 = cY
	c4 = cZ
	c5 = c0
	c6 = 0
	c7 = c1
	c8 = c2
aZ:
	at = c3
	au = c4
	av = c5
	aw = c6
	ax = 0
	ay = c7
	az = c8
u:
	c9 = 0
	i = c9
	j = at
	k = au
	l = av
	n = aw
	o = ax
	p = ay
	q = az
	r = c9
a:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if p == aA {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto v
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		goto x
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if o == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto B
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	if do != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if r == 0 {
		goto C
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto C
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	dr = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	z = *(*int32)(unsafe.Add(a, uint32(dr)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(dr))) = bc
	if z == bc {
		goto a0
	}
	fz = m.G5
	if z != fz {
		goto a1
	}
a0:
	if z == 0 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	dw = 0
	ab = dw
	dx = bc
	ac = dw
a2:
	Fn9200(m, Z, b+124, b+120, b+116)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto S
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dx
	if aB == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
E:
	if ac == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	if ab == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dG
	if dG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == 0 {
		goto T
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if fA == Q {
		goto T
	}
	fB = m.Env.PyException_SetTraceback(m, aD, Q)
	a = m.M
T:
	aE = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = aD
	if aE == 0 {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		goto H
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	if aC == 0 {
		goto I
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dJ {
		goto I
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dK
	if dK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
I:
	fC = m.G1
	if Q != 0 {
		goto a3
	}
	C = j
	D = fC + 1117
	goto b
aR:
	es = *(*int32)(unsafe.Add(a, uint32(I)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if -1 < et {
		goto i
	}
	if -1 < bM {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if eu&1073741824 == 0 {
		goto i
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if ev&64 == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if aW == 0 {
		goto a4
	}
	ew = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if 1 <= bN {
		goto a5
	}
	C = bJ
	D = ew + 1117
	goto b
i:
	ez = m.Env.PyErr_GivenExceptionMatches(m, I, A)
	a = m.M
	aZ = ez
	goto P
a4:
	aY = I
a6:
	if aY == 0 {
		goto a7
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if bQ == A {
		goto h
	}
	aY = bQ
	goto a6
a5:
	aX = aW + 16
	bO = bN
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ex == A {
		goto h
	}
	bP = bO + -1
	if bP != 0 {
		aX = aX + 4
		bO = bP
		goto a8
	}
	C = al
	D = am
	goto b
a7:
	ey = m.G30
	aZ = base.B2i32(A == ey)
	goto P
U:
	da = 0
	i = h
	j = s
	k = da
	l = da
	n = f
	o = g
	p = d
	q = e
	r = O
	goto a
V:
	fu = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	fv = m.G1
	fw = m.G26
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, fv+62991, b+32)
	a = m.M
	i = h
	j = s
	k = t
	l = y
	n = f
	o = g
	p = d
	q = e
	r = L
	goto a
W:
	cY = cU
	cZ = cV
	c0 = cW
	c1 = cX
	c2 = 0
	goto aY
c:
	cT = 0
	cU = X
	cV = Y
	cW = cT
	cX = cT
	goto W
aT:
	eC = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[145])))
	bV = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if bV == 0 {
		goto a9
	}
	eD = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	a0 = eD
ba:
	if a0 != 0 {
		d = a0
		goto Q
	}
	X = 179
	Y = 0
	goto c
a9:
	eE = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	a0 = eE
	goto ba
aU:
	eG = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[146])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if bZ == 0 {
		goto bb
	}
	eH = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	a1 = eH
bc:
	if a1 != 0 {
		e = a1
		goto R
	}
	b0 = 0
	cU = 180
	cV = b0
	cW = b0
	cX = d
	goto W
bb:
	eI = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	a1 = eI
	goto bc
aV:
	eM = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	f = eM
	goto aW
aX:
	eN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[147])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b4 == 0 {
		goto bd
	}
	eP = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	g = eP
be:
	if g != 0 {
		goto bf
	}
	c3 = 182
	c4 = a2
	c5 = 0
	c6 = f
	c7 = d
	c8 = e
	goto aZ
bd:
	eQ = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	g = eQ
	goto be
bf:
	eR = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[148])))
	eS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b6 == 0 {
		goto bg
	}
	eT = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, F, b5)
	a = m.M
	J = eT
bh:
	s = 185
	if J != 0 {
		goto bi
	}
	at = s
	au = a2
	av = 0
	aw = f
	ax = g
	ay = d
	az = e
	goto u
bg:
	eU = m.Env.PyObject_GetAttr(m, F, b5)
	a = m.M
	J = eU
	goto bh
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	a3 = 0
	K = Fn9083(m, J, b+128|4, -2147483648, a3)
	a = m.M
	if K == a3 {
		ce = J
		cf = a3
		goto bj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	eV = m.G1
	a4 = 0
	ap = m.Env.PyObject_Str(m, K)
	a = m.M
	if ap == a4 {
		at = s
		au = K
		av = a4
		aw = f
		ax = g
		ay = d
		az = e
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[149])))
	eX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eY = m.G15
	if eX == eY {
		h = ap
		goto bk
	}
	b9 = Fn9201(m, ap, eW)
	a = m.M
	if b9 == 0 {
		at = s
		au = K
		av = a4
		aw = f
		ax = g
		ay = d
		az = e
		goto u
	}
	h = b9
bk:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	eZ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[144])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cd == 0 {
		goto bl
	}
	e1 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	t = e1
bm:
	L = 0
	if t != 0 {
		goto bn
	}
	ce = h
	cf = L
bj:
	cg = 0
	i = ce
	j = s
	k = cg
	l = cg
	n = f
	o = g
	p = d
	q = e
	r = cf
	goto a
bn:
	e3 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[147])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if ci == 0 {
		goto bo
	}
	e5 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	y = e5
bp:
	if y != 0 {
		goto bq
	}
	i = h
	j = s
	k = t
	l = 0
	n = f
	o = g
	p = d
	q = e
	r = L
	goto a
bl:
	e2 = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	t = e2
	goto bm
bo:
	e6 = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	y = e6
	goto bp
bq:
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+56))
	if a5 == 0 {
		goto V
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if e7 == 0 {
		goto V
	}
	e8 = m.G5
	T = m.Env.PySlice_New(m, t, y, e8)
	a = m.M
	if T == 0 {
		i = h
		j = s
		k = t
		l = y
		n = f
		o = g
		p = d
		q = e
		r = L
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	O = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, v, T)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if O == 0 {
		i = h
		j = s
		k = t
		l = y
		n = f
		o = g
		p = d
		q = e
		r = L
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto aa
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	U = m.Env.PyObject_Repr(m, O)
	a = m.M
	if U == 0 {
		goto U
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[150])))
	u = m.Env.PyObject_Format(m, U, fb)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ac:
	if u == 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	fc = m.G1
	aq = m.Env.PyObject_Str(m, F)
	a = m.M
	if aq == 0 {
		i = h
		j = s
		k = 0
		l = u
		n = f
		o = g
		p = d
		q = e
		r = L
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[149])))
	fe = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ff = m.G15
	if fe == ff {
		B = aq
		goto ae
	}
	cu = Fn9201(m, aq, fd)
	a = m.M
	if cu != 0 {
		B = cu
		goto ae
	}
	i = h
	j = s
	k = 0
	l = u
	n = f
	o = g
	p = d
	q = e
	r = L
	goto a
ae:
	a6 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	cv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	cw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a7 = 25
	a8 = 31
	a9 = 2
	ba = 7
	cx = *(*int32)(unsafe.Add(a, uint32(B)+16))
	V = Fn9202(m, b+128, 6, fj+fk+fl+87, cw<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cw)>>(uint(a9)%32))&ba|(cv<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cv)>>(uint(a9)%32))&ba)|(cx<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cx)>>(uint(a9)%32))&ba))
	a = m.M
	if V == 0 {
		i = h
		j = 183
		k = 0
		l = u
		n = f
		o = g
		p = d
		q = e
		r = B
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cE = b + 80 | 4
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[154])))
	fo = m.G54
	ar = *(*int32)(unsafe.Add(a, uint32(fo)))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if fn != bb {
		goto br
	}
	cF = 24
bs:
	cG = *(*int32)(unsafe.Add(a, uint32(ar+cF)))
	if cG == 0 {
		goto ai
	}
	fr = m.T0[cG].(func(*base.Module, int32, int32, int32, int32) int32)(m, ar, cE, -2147483643, 0)
	a = m.M
	P = fr
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto ak
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	if cK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto al
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto am
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto an
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ
	if cQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	as = 178
	if P != 0 {
		goto bu
	}
	X = as
	Y = 0
	goto c
ai:
	fs = m.Env.PyObject_VectorcallDict(m, ar, cE, int32(-2147483643), int32(0))
	a = m.M
	P = fs
	goto bt
br:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+85)))
	if fp&8 == 0 {
		goto ai
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	cF = fq
	goto bs
bu:
	W = 0
	ft = m.G5
	Fn9136(m, P, W, W, ft)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		X = as
		Y = W
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		X = as
		Y = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	X = as
	Y = W
	goto c
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < du {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = du + 1
bv:
	aa = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aa != 0 {
		goto bw
	}
	be = 0
ao:
	ab = be
	dx = z
	ac = bd
	goto a2
bw:
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		be = aa
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dv + 1
	be = aa
	goto ao
a3:
	fD = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(dL <= 1073741823) {
		C = j
		D = fD + 1117
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dM
	fE = m.G1
	if dM != 0 {
		C = j
		D = fE + 1117
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	fF = m.G1
	C = j
	D = fF + 1117
	goto b
}
func Fn11789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dJ, b, aV, dK, am, aW, aA, aX, aB, aY, dL, dM, aC, aZ, aD, a0 int32
	var an, dN, dO, dP, dQ, dR, a1, aE, aF, a2, dS, a3, a4, aG, R, S int32
	var dT, dU, dV, dW, a5, n, e, a6, a7, dX, dY, a8, ao, a9, dZ, d0 int32
	var T, ba, bb, bc, aH, d1, aI, bd, be, Y, d2, ap, bf, bg, bh, bi int32
	var f, bj, d3, aJ, d4, Z, bk, bl, d5, d6, d7, bm, x, d8, bn, d9 int32
	var bo, ea, eb, y, bp, bq, ec, ed, aK, aL, br, bs, bt, bu, bv, aa int32
	var U, bw, g, bx, by, bz, bA, bB, ee, aM, ef, ab, bC, bD, eg, eh int32
	var ei, bE, ej, ek, el, em, en, z, eo, bF, ep, bG, eq, er, A, bH int32
	var bI, es, bJ, et, bK, eu, ev, k, bL, bM, bN, bO, bP, ew, ex, ac int32
	var bQ, bR, ey, ez, c, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, eA, eB, d, b5, b6, b7, b8, b9, eC, aN, eD, ad, ca, cb int32
	var eE, eF, eG, cc, K, cd, ce, cf, cg, eH, aO, eI, ae, ch, ci, eJ int32
	var eK, eL, cj, t, ck, cl, cm, cn, eM, eN, eO, eP, V, co, cp, cq int32
	var cr, eQ, cs, eR, ct, eS, eT, o, eU, cu, eV, cv, cw, eW, eX, cx int32
	var cy, eY, eZ, e0, e1, cz, cA, p, cB, cC, cD, cE, e2, cF, e3, cG int32
	var e4, e5, q, e6, cH, e7, cI, cJ, e8, e9, cK, fa, fb, fc, fd, cL int32
	var l, cM, cN, cO, cP, cQ, fe, aP, ff, af, cR, cS, fg, fh, fi, cT int32
	var L, aQ, cU, cV, cW, cX, fj, aR, fk, ag, cY, cZ, fl, fm, fn, c0 int32
	var u, c1, c2, c3, c4, fo, fp, fq, fr, W, c5, c6, c7, c8, c9, da int32
	var v, r, fs, ft, X, aq, db, dc, ah, ai, aj, dd, ar, de, df, dg int32
	var dh, di, as, at, au, dj, dk, h, i, j, dl, aS, aT, dm, B, C int32
	var w, D, s, E, dn, do, dp, dq, dr, aU, F, G, H, I, ds, dt int32
	var N, O, P, du, dv, dw, dx, J, Q, dy, dz, av, dA, dB, aw, dC int32
	var dD, ak, ax, fu, fv, fw, ay, dE, dF, az, dG, dH, dI, al int32
	var fx int64
	_, _, _ = dP, en, fw
	dJ = m.G0
	b = dJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aV = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dK
	fx = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fx
	if l3 == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto g
	}
	if am == 0 {
		goto u
	}
	aW = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto v
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an + 52261
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an + 26280
	dN = m.G26
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, an+98397, b+16)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	dI = m.G1
	Fn11639(m, dI+52254, 352, dI+3007)
	a = m.M
	al = 0
i:
	m.G0 = b + 96
	return al
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dE {
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dF
	if dF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 52261
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 26280
	fu = m.G26
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ax+98397, b+48)
	a = m.M
	goto g
au:
	ak = R + 2
	goto e
av:
	ak = R + 3
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a6 + 1
aw:
	a7 = 0
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[157])))
	a8 = m.Env.PySequence_Contains(m, n, dY)
	a = m.M
	if a7 <= a8 {
		goto ax
	}
	dw = 353
ay:
	dx = m.G1
	Fn11639(m, dx+52254, dw, dx+3007)
	a = m.M
	J = a7
	Q = e
k:
	dy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		al = J
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		al = J
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		al = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	al = J
	goto i
x:
	a1 = (2 - l2) & 3
	if a1 == 0 {
		aG = l2
		goto az
	}
	aE = l2
	aF = b + 72 + l2<<2
	a2 = a1
aA:
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dS == 0 {
		ak = aE
		goto e
	}
	a3 = aE + 1
	a4 = a2 + -1
	if a4 != 0 {
		aE = a3
		aF = aF + 4
		a2 = a4
		goto aA
	}
	aG = a3
az:
	if uint32(l2+1) < 3 {
		goto j
	}
	R = aG
	S = b + 72 + aG<<2
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if dT == 0 {
		ak = R
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if dU != 0 {
		goto aC
	}
	ak = R + 1
	goto e
ar:
	dQ = m.G1
	dR = Fn11735(m, l3, aW, b+80, b+72, l2, am, dQ+52261)
	a = m.M
	if dR < 0 {
		goto g
	}
	goto x
u:
	if l2 != 2 {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto j
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aY {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aY + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	dL = m.G1
	dM = Fn11735(m, l3, aW, b+80, b+72, l2, am, dL+52261)
	a = m.M
	if dM < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto x
as:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aX + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto v
aC:
	dV = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if dV == 0 {
		goto au
	}
	dW = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if dW == 0 {
		goto av
	}
	a5 = R + 4
	if a5 != 2 {
		R = a5
		S = S + 16
		goto aB
	}
	goto j
ax:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 != 1 {
		goto aH
	}
	if 1073741823 < ao {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
aI:
	a9 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	T = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if T != 0 {
		goto aJ
	}
	dw = 354
	goto ay
l:
	if N == 0 {
		J = O
		Q = P
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < du {
		J = O
		Q = P
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dv
	if dv != 0 {
		J = O
		Q = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	J = O
	Q = P
	goto k
c:
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		N = G
		O = H
		P = I
		goto l
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		N = G
		O = H
		P = I
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	N = G
	O = H
	P = I
	goto l
b:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if s == 0 {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		goto p
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	if dq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	dr = m.G1
	Fn11639(m, dr+52254, E, dr+3007)
	a = m.M
	aU = 0
	if B == aU {
		N = C
		O = aU
		P = D
		goto l
	}
	F = B
	G = C
	H = aU
	I = D
	goto c
q:
	dm = 0
	B = dm
	C = dm
	w = T
	D = e
	s = aS
	E = aT
	goto b
a:
	dl = m.G1
	Fn11639(m, dl+52254, i, dl+3007)
	a = m.M
	F = f
	G = h
	H = 0
	I = j
	goto c
r:
	h = 0
	i = 358
	j = e
	goto a
A:
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dj {
		h = as
		i = at
		j = e
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dk
	if dk != 0 {
		h = as
		i = at
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	h = as
	i = at
	j = e
	goto a
s:
	eo = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[159])))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bG == 0 {
		goto aK
	}
	eq = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, z, bF)
	a = m.M
	A = eq
aL:
	if A != 0 {
		goto aM
	}
	B = f
	C = g
	w = z
	D = e
	s = 0
	E = 360
	goto b
B:
	ej = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	ek = m.G1
	el = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+62991, b)
	a = m.M
	aS = 0
	aT = 354
	goto q
f:
	bj = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[160])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[161])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aJ, d4)
	a = m.M
	if Z == 0 {
		goto aN
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		x = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
	x = Z
C:
	d8 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[162])))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bo == 0 {
		goto aO
	}
	ea = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, x, bn)
	a = m.M
	y = ea
aP:
	if y != 0 {
		goto aQ
	}
	as = 0
	at = 358
	au = x
	goto A
aH:
	if 1073741823 < ao {
		f = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
	f = n
	goto f
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if aH == 0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if d1 == 0 {
		goto B
	}
	aI = 0
	bd = 354
	be = m.G5
	Y = m.Env.PySlice_New(m, be, T, be)
	a = m.M
	if Y == aI {
		aS = aI
		aT = bd
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ap = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, n, Y)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if ap == 0 {
		aS = aI
		aT = bd
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bh {
		f = ap
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bi
	if bi != 0 {
		f = ap
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	f = ap
	goto f
aN:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aR
	}
	d5 = m.G8
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bl, d6)
	a = m.M
	if d7 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bm = Fn11659(m, aJ)
	a = m.M
	if bm == 0 {
		goto r
	}
	x = bm
	goto C
aO:
	eb = m.Env.PyObject_GetAttr(m, x, bn)
	a = m.M
	y = eb
	goto aP
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	ec = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ed = m.G32
	if ec == ed {
		goto aS
	}
	bv = b + 84
	aa = y
	U = 0
	bw = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	g = Fn11643(m, aa, bv, bw)
	a = m.M
	if U == 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if g == 0 {
		goto r
	}
	bB = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[160])))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[161])))
	ef = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aM, ef)
	a = m.M
	if ab == 0 {
		goto aU
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		z = ab
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC + 1
	z = ab
	goto s
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
aV:
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aW:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bv = b + 80
	aa = aK
	U = aL
	bw = 2
	goto aT
aU:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto H
	}
	eg = m.G8
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bD, eh)
	a = m.M
	if ei != 0 {
		goto aX
	}
	h = g
	i = 360
	j = e
	goto a
H:
	bE = Fn11659(m, aM)
	a = m.M
	if bE != 0 {
		z = bE
		goto s
	}
	h = g
	i = 360
	j = e
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aK:
	er = m.Env.PyObject_GetAttr(m, z, bF)
	a = m.M
	A = er
	goto aL
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	es = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[159])))
	et = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bK == 0 {
		goto aY
	}
	eu = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, A, bJ)
	a = m.M
	k = eu
aZ:
	if k != 0 {
		goto a0
	}
	as = g
	at = 360
	au = A
	goto A
aY:
	ev = m.Env.PyObject_GetAttr(m, A, bJ)
	a = m.M
	k = ev
	goto aZ
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
a1:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bO + 1
a2:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	ac = m.Env.PyObject_VectorcallMethod(m, ex, b+80, int32(-2147483647), bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if ac == 0 {
		B = f
		C = g
		w = k
		D = e
		s = k
		E = 360
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	c = m.Env.PyObject_VectorcallMethod(m, ez, b+80, int32(-2147483645), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if c == 0 {
		h = g
		i = 360
		j = e
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
a3:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
a4:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, eB, b+80, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if d == 0 {
		h = c
		i = 364
		j = c
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	b9 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[160])))
	aN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[165])))
	eD = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aN, eD)
	a = m.M
	if ad == 0 {
		goto a5
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		K = ad
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ca + 1
	K = ad
S:
	cd = m.Env.PySequence_Contains(m, K, d)
	a = m.M
	if 0 <= cd {
		goto a6
	}
	ah = d
	ai = K
	aj = 365
m:
	dd = ah
	ar = ai
	de = c
	df = aj
a7:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
T:
	di = m.G1
	Fn11639(m, di+52254, df, di+3007)
	a = m.M
	F = f
	G = dd
	H = 0
	I = de
	goto c
U:
	h = d
	i = 365
	j = c
	goto a
a5:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto a8
	}
	eE = m.G8
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, cb, eF)
	a = m.M
	if eG == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cc = Fn11659(m, aN)
	a = m.M
	if cc == 0 {
		goto U
	}
	K = cc
	goto S
a6:
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	if cd != 1 {
		goto a9
	}
	cg = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[160])))
	aO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[165])))
	eI = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aO, eI)
	a = m.M
	if ae == 0 {
		goto ba
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		t = ae
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch + 1
	t = ae
W:
	ck = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+52))
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+56))
	if cm == 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn == 0 {
		goto X
	}
	eM = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, t, d)
	a = m.M
	V = eM
Y:
	if V != 0 {
		goto bb
	}
	ah = d
	ai = t
	aj = 366
	goto m
Z:
	h = d
	i = 366
	j = c
	goto a
aa:
	ah = p
	ai = q
	aj = cJ
	goto m
ab:
	h = l
	i = 370
	j = c
	goto a
ac:
	h = l
	i = 371
	j = c
	goto a
d:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[157])))
	X = m.Env.PyNumber_Add(m, f, ft)
	a = m.M
	if X != 0 {
		goto bc
	}
	h = v
	i = 373
	j = r
	goto a
ad:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = c9
	r = da
	goto d
a9:
	eQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[166])))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if ct == 0 {
		goto bd
	}
	eS = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	o = eS
be:
	if o != 0 {
		goto bf
	}
	h = d
	i = 368
	j = c
	goto a
ba:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bg
	}
	eJ = m.G8
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, ci, eK)
	a = m.M
	if eL == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cj = Fn11659(m, aO)
	a = m.M
	if cj == 0 {
		goto Z
	}
	t = cj
	goto W
X:
	if cl == 0 {
		goto bh
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if eN != 0 {
		eO = Fn11765(m, t, d)
		a = m.M
		V = eO
		goto Y
	}
bh:
	eP = Fn11766(m, t, d)
	a = m.M
	V = eP
	goto Y
bb:
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		v = d
		r = V
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr == 0 {
		c9 = d
		da = V
		goto ad
	}
	v = d
	r = V
	goto d
bd:
	eT = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	o = eT
	goto be
bf:
	eU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[167])))
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cv == 0 {
		goto bi
	}
	cw = 368
	eW = m.G1
	eX = m.Env.Py_EnterRecursiveCall(m, eW+12836)
	a = m.M
	if eX == 0 {
		goto bj
	}
	B = f
	C = d
	w = o
	D = c
	s = 0
	E = cw
	goto b
af:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto ah
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	if cE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	e2 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[166])))
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cG == 0 {
		goto bk
	}
	e4 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, p, cF)
	a = m.M
	q = e4
bl:
	if q != 0 {
		goto bm
	}
	h = p
	i = 369
	j = c
	goto a
bi:
	cz = 0
	cA = m.Env.PyObject_Call(m, o, cu, cz)
	a = m.M
	if cA != 0 {
		p = cA
		goto af
	}
	B = f
	C = d
	w = o
	D = c
	s = cz
	E = 368
	goto b
bj:
	cx = 0
	cy = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, o, cu, cx)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cy != 0 {
		p = cy
		goto af
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto bn
	}
	eZ = m.G1
	e0 = m.G28
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+47128)
	a = m.M
bn:
	B = f
	C = d
	w = o
	D = c
	s = cx
	E = cw
	goto b
bk:
	e5 = m.Env.PyObject_GetAttr(m, p, cF)
	a = m.M
	q = e5
	goto bl
bm:
	e6 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[168])))
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(e7)+64))
	if cI == 0 {
		goto bo
	}
	cJ = 369
	e8 = m.G1
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+12836)
	a = m.M
	if e9 != 0 {
		goto aa
	}
	cK = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, q, cH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cK != 0 {
		l = cK
		goto ai
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		goto aa
	}
	fb = m.G1
	fc = m.G28
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+47128)
	a = m.M
	ah = p
	ai = q
	aj = cJ
	goto m
ai:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto aj
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	cQ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[160])))
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[165])))
	ff = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fe, aP, ff)
	a = m.M
	if af == 0 {
		goto bp
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		L = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cR + 1
	L = af
al:
	aQ = 0
	cU = m.Env.PySequence_Contains(m, L, l)
	a = m.M
	if aQ <= cU {
		goto bq
	}
	B = f
	C = l
	w = L
	D = c
	s = aQ
	E = 370
	goto b
bo:
	cL = m.Env.PyObject_Call(m, q, cH, int32(0))
	a = m.M
	if cL != 0 {
		l = cL
		goto ai
	}
	ah = p
	ai = q
	aj = 369
	goto m
bp:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto br
	}
	fg = m.G8
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cS, fh)
	a = m.M
	if fi == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cT = Fn11659(m, aP)
	a = m.M
	if cT == 0 {
		goto ab
	}
	L = cT
	goto al
bq:
	cV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cV {
		goto am
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cW
	if cW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	if cU != 1 {
		v = l
		r = c
		goto d
	}
	cX = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[160])))
	aR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[165])))
	fk = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fj, aR, fk)
	a = m.M
	if ag == 0 {
		goto bs
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		u = ag
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY + 1
	u = ag
an:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+52))
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+56))
	if c3 == 0 {
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4 == 0 {
		goto ao
	}
	fo = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, u, l)
	a = m.M
	W = fo
ap:
	if W != 0 {
		goto bt
	}
	B = f
	C = l
	w = u
	D = c
	s = aQ
	E = 371
	goto b
bs:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bu
	}
	fl = m.G8
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, cZ, fm)
	a = m.M
	if fn == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	c0 = Fn11659(m, aR)
	a = m.M
	if c0 == 0 {
		goto ac
	}
	u = c0
	goto an
ao:
	if c2 == 0 {
		goto bv
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if fp != 0 {
		fq = Fn11765(m, u, l)
		a = m.M
		W = fq
		goto ap
	}
bv:
	fr = Fn11766(m, u, l)
	a = m.M
	W = fr
	goto ap
bt:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto aq
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		v = l
		r = W
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		v = l
		r = W
		goto d
	}
	c9 = l
	da = W
	goto ad
bc:
	aq = Fn11768(m, X, r, 0)
	a = m.M
	if aq == 0 {
		dd = v
		ar = X
		de = r
		df = 373
		goto a7
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		F = f
		G = v
		H = aq
		I = r
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		F = f
		G = v
		H = aq
		I = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = f
	G = v
	H = aq
	I = r
	goto c
}
func Fn11796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, fI, b, fJ, bb, bc, co, fK, fL, S, fM, bd, cp, fN, be, cq int32
	var T, fO, cr, cs, fP, fQ, fR, ct, cu, bf, cv, bg, az, ac, U, cw int32
	var E, fS, bh, F, fT, cx, bi, cy, bj, cz, fU, i, aA, j, bk, fV int32
	var fW, k, cA, cB, fX, fY, e, cC, cD, z, cE, fZ, f0, cF, cG, aB int32
	var cH, f1, cI, bl, cJ, cK, ad, f2, f3, f4, f5, cL, cM, f6, f7, f8 int32
	var aC, cN, bm, cO, cP, cQ, bn, ae, af, cR, cS, l, cT, cU, f9, bo int32
	var s, ag, ga, gb, cV, cW, cX, cY, cZ, t, u, aD, c0, c1, c2, aE int32
	var c3, c4, c5, c6, c7, c8, c9, bp, da, db, dc, gc, dd, de, gd, ge int32
	var gf, bq, ah, ai, df, dg, dh, di, dj, dk, dl, dm, dn, v, do, gg int32
	var h, gh, G, gi, p, gj, gk, gl, aj, br, bs, dp, dq, bt, bu, dr int32
	var bv, gm, bw, ds, gn, dt, bx, du, by, bz, dv, dw, bA, dx, gp, n int32
	var aF, gq, gr, dy, dz, aG, dA, dB, dC, dD, aH, dE, dF, dG, dH, dI int32
	var dJ, aI, gs, gt, o, dK, gu, dL, gv, dM, gw, gx, w, aJ, gy, dN int32
	var gz, dO, gA, gB, f, bB, dP, dQ, dR, gC, gD, dS, dT, aK, aL, gE int32
	var dU, d, bC, dV, dW, r, q, H, gF, gG, dX, gH, bD, dY, bE, dZ int32
	var d0, bF, bG, d1, d2, gI, gJ, gK, d3, d4, gL, bH, d5, gM, gN, ak int32
	var d6, d7, g, d8, d9, ea, eb, gO, gP, al, am, ec, ed, bI, bJ, ee int32
	var ef, I, aM, A, aN, gQ, c, eg, eh, ei, ej, ek, el, gR, gS, gT int32
	var gU, em, en, gV, an, gW, gX, bK, gY, gZ, g0, g1, eo, ep, x, g2 int32
	var g3, g4, g5, g6, bL, eq, er, es, et, eu, g7, g8, V, ev, ew, ex int32
	var aO, ey, ez, eA, eB, W, eC, eD, eE, eF, eG, J, B, eH, g9, bM int32
	var ha, ao, eI, eJ, hb, hc, hd, eK, y, he, hf, bN, bO, eL, eM, eN int32
	var eO, ap, X, eP, eQ, eR, eS, eT, eU, eV, bP, eW, eX, aP, bQ, bR int32
	var bS, bT, eY, eZ, e0, aq, ar, as, at, Y, Z, aa, ab, e1, e2, e3 int32
	var aQ, au, av, aw, e4, aR, e5, e6, e7, e8, bU, e9, fa, C, fb, fc int32
	var fd, fe, ff, fg, fh, fi, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, fj, fk, fl, fm, fn, fo, fp, b9, ca, cb, cc, cd int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, fq, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, a1, a2, a3, a4, a5, a6, a7, a8, a9, fr, fs, K, D int32
	var L, N, O, P, Q, R, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, ba, fF, fG, fH, ax, ay int32
	var hg int64
	_, _, _, _ = fR, f5, f8, gf
	cn = 0
	fI = m.G0
	b = fI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	fJ = m.G1
	hg = *(*int64)(unsafe.Add(a, uint32(fJ)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hg
	if l3 == cn {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb <= -1 {
		goto d
	}
	if bb == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 63153
	fO = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fO
	if -1 < l2 {
		goto aA
	}
	cr = T + 7679
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	if -1 < l2 {
		goto aC
	}
	cs = T + 26280
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, T+98397, b)
	a = m.M
d:
	fH = m.G1
	Fn11639(m, fH+63146, 565, fH+3007)
	a = m.M
	ax = b
	ay = 0
f:
	m.G0 = ax + 96
	return ay
R:
	cw = b + 84
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(E)+92))
	bh = fS
aE:
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	if F == 0 {
		goto aF
	}
	fT = m.G5
	if F != fT {
		goto aG
	}
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if cx != 0 {
		bh = cx
		goto aE
	}
	bi = 0
	i = bi
	aA = bi
	j = bi
aH:
	bk = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[170])))
	k = Fn11632(m, fW, bk, bk)
	a = m.M
	if k != 0 {
		goto aI
	}
	v = 568
b:
	do = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if do == 0 {
		h = bk
		goto aJ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(do)+4))
	h = gg
aJ:
	gh = m.G3
	G = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = m.G4
	if h == G {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(gi)))
	if h == p {
		goto g
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if -1 < gk {
		goto S
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if gl&64 == 0 {
		goto S
	}
	if G == 0 {
		goto aK
	}
	aj = 1
	if h == G {
		n = aj
		goto a
	}
	if h == p {
		n = aj
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if br != 0 {
		goto aL
	}
	bs = h
aM:
	if bs == 0 {
		goto aN
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dp != G {
		bs = dp
		goto aM
	}
	n = aj
a:
	aF = n
p:
	dy = aF
aO:
	if dy != 0 {
		goto g
	}
	dz = 0
	au = dz
	av = v
	aw = dz
aP:
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = aA
	if aR == 0 {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto q
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e7 {
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e8
	if e8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bU = 0
	if j == bU {
		b9 = au
		ca = bU
		cb = av
		cc = aw
		goto s
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e9 {
		b9 = au
		ca = bU
		cb = av
		cc = aw
		goto s
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fa
	C = 0
	if fa != 0 {
		aS = C
		aT = b
		aU = au
		aV = C
		aW = C
		aX = k
		aY = av
		aZ = aw
		a0 = C
		goto t
	}
	fb = C
	fc = C
	fd = au
	fe = j
	ff = C
	fg = av
	fh = aw
	fi = C
aQ:
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	bV = fb
	bW = fc
	bX = fd
	bY = ff
	bZ = fg
	b0 = fh
	b1 = fi
T:
	b2 = bW
	b3 = bX
	b4 = bV
	b5 = bY
	b6 = bZ
	b7 = b0
	b8 = b1
U:
	fj = b2
	fk = b3
	fl = b4
	fm = b5
	fn = b6
	fo = b7
	fp = b8
aR:
	aS = fj
	aT = b
	aU = fk
	aV = fl
	aW = fm
	aX = k
	aY = fn
	aZ = fo
	a0 = fp
t:
	fq = m.G1
	Fn11639(m, fq+63146, aY, fq+3007)
	a = m.M
	ce = aS
	cf = aT
	cg = aU
	ch = aV
	ci = 0
	cj = aW
	ck = aX
	cl = aZ
	cm = a0
aS:
	if ck == 0 {
		K = ce
		D = cf
		L = cg
		N = ch
		O = ci
		P = cj
		Q = cl
		R = cm
		goto u
	}
	a1 = ce
	a2 = cf
	a3 = cg
	a4 = ch
	a5 = ci
	a6 = cj
	a7 = ck
	a8 = cl
	a9 = cm
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fr {
		K = a1
		D = a2
		L = a3
		N = a4
		O = a5
		P = a6
		Q = a8
		R = a9
		goto u
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fs
	if fs != 0 {
		K = a1
		D = a2
		L = a3
		N = a4
		O = a5
		P = a6
		Q = a8
		R = a9
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	K = a1
	D = a2
	L = a3
	N = a4
	O = a5
	P = a6
	Q = a8
	R = a9
u:
	if L == 0 {
		goto v
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto v
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fv {
		goto w
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw
	if fw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if R == 0 {
		goto x
	}
	fx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fx {
		goto x
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fy
	if fy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	if K == 0 {
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fz {
		goto y
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fA
	if fA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	fB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fB {
		goto z
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fC
	if fC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if P == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fD {
		goto A
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fE
	if fE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(D)+76))
	if ba == 0 {
		ax = D
		ay = O
		goto f
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fF {
		ax = D
		ay = O
		goto f
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fG
	if fG != 0 {
		ax = D
		ay = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	ax = D
	ay = O
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	U = ac
	goto R
B:
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
	ac = az
	goto h
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= cv {
		ac = bf
		goto h
	}
	bg = cv
	az = bf
	goto B
aV:
	if S == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
P:
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto aU
	default:
		goto az
	}
Q:
	fK = m.G1
	fL = Fn11735(m, l3, l1+l2<<2, b+80, b+76, l2, bb, fK+63153)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fL < 0 {
		goto aV
	}
	if S != 0 {
		U = S
		goto R
	}
	fM = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[171])))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cp < 1073741824 {
		bg = cp
		az = bd
		goto B
	}
	ac = bd
	goto h
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < co {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = co + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	goto Q
aW:
	fN = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[171])))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if cq < 1073741824 {
		bg = cq
		az = be
		goto B
	}
	ac = be
	goto h
aA:
	cr = T + 7019
	goto aB
aC:
	cs = T + 99017
	goto aD
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cy {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cy + 1
aY:
	bj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cz + 1
aZ:
	fU = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	i = bj
	aA = F
	j = fU
	goto aH
s:
	cd = 0
	aS = cd
	aT = b
	aU = b9
	aV = cd
	aW = ca
	aX = k
	aY = cb
	aZ = cc
	a0 = cd
	goto t
aI:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cA + 1
a0:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	e = m.Env.PyObject_VectorcallMethod(m, fY, b+80, int32(-2147483647), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto V
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	z = 569
	if e == 0 {
		v = z
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G16
	if cE == fZ {
		goto a1
	}
	f0 = m.G22
	if cE != f0 {
		goto a2
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != 2 {
		ad = cF
		goto W
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cH {
		cI = cG
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cH + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = f1
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cJ <= 1073741823 {
		cP = aB
		cQ = cJ
		bn = bl
		goto X
	}
	ae = aB
	af = bl
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		t = ae
		u = af
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS == 0 {
		cX = e
		cY = ae
		cZ = af
		goto Z
	}
	t = ae
	u = af
i:
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aD != 0 {
		goto a4
	}
	au = t
	av = 575
	aw = u
	goto aP
aa:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	v = z
	goto b
j:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		v = z
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm != 0 {
		v = z
		goto b
	}
	dn = e
	goto aa
ab:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if ai == 0 {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	if ah == 0 {
		v = z
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		v = z
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		v = z
		goto b
	}
	dn = ah
	goto aa
ad:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	gc = Fn11646(m)
	a = m.M
	if gc != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	dd = m.G1
	if s != 0 {
		goto a6
	}
	de = 26280
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd + de
	gd = m.G39
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, dd+49410, b+64)
	a = m.M
a5:
	bq = 0
	if s == bq {
		v = z
		goto b
	}
	ah = bq
	ai = bq
	goto ab
Z:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	t = cY
	u = cZ
	goto i
a2:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(f9)+112))
	s = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if s != 0 {
		goto a8
	}
	da = 0
	goto ad
X:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cQ + 1
	ae = cP
	af = bn
	goto Y
a9:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cN {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN + 1
ba:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cO {
		ae = aC
		af = bm
		goto Y
	}
	cP = aC
	cQ = cO
	bn = bm
	goto X
W:
	if ad < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	f2 = m.G1
	f3 = m.G39
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, f2+98481, b+32)
	a = m.M
	goto j
a1:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cK == 2 {
		goto a9
	}
	ad = cK
	goto W
bb:
	if ad < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	cL = m.G1
	if ad == 1 {
		goto bc
	}
	cM = 26280
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL + cM
	f6 = m.G39
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, cL+49410, b+48)
	a = m.M
	goto j
bc:
	cM = 99017
	goto bd
a8:
	ag = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ag == 0 {
		da = 1
		goto ad
	}
	ga = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gb = Fn11647(m, ga, 2)
	a = m.M
	if !(0 <= gb) {
		ah = l
		ai = ag
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		t = s
		u = ag
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		t = s
		u = ag
		goto i
	}
	cX = l
	cY = s
	cZ = ag
	goto Z
a4:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c0 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = t
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c1 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = u
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA
	if aE == 0 {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c3 {
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto E
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	c7 = 0
	if j == c7 {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bp = 0
	a1 = bp
	a2 = b
	a3 = t
	a4 = bp
	a5 = aD
	a6 = bp
	a7 = k
	a8 = u
	a9 = c7
	goto aT
a6:
	de = 99017
	goto a7
g:
	aG = *(*int32)(unsafe.Add(a, uint32(E)+88))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = dA
	if aG == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aA
	if aH == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto J
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	aI = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[173])))
	o = Fn11632(m, gt, aI, aI)
	a = m.M
	if o != 0 {
		goto bg
	}
	dK = 0
	b9 = aI
	ca = dK
	cb = 578
	cc = dK
	goto s
S:
	gq = m.Env.PyErr_GivenExceptionMatches(m, h, G)
	a = m.M
	if gq != 0 {
		goto g
	}
	gr = m.Env.PyErr_GivenExceptionMatches(m, h, p)
	a = m.M
	dy = gr
	goto aO
aK:
	dt = 1
	if h == p {
		n = dt
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bx == 0 {
		goto bh
	}
	du = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= du {
		goto bi
	}
	aF = 0
	goto p
aN:
	gm = m.G30
	if G == gm {
		n = aj
		goto a
	}
	bw = h
bj:
	if bw == 0 {
		goto bk
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if ds != p {
		bw = ds
		goto bj
	}
	n = aj
	goto a
aL:
	dq = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if !(1 <= dq) {
		aF = 0
		goto p
	}
	bt = br + 16
	bu = dq + -1
bl:
	dr = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = base.B2i32(dr == G) | base.B2i32(dr == p)
	if bv != 0 {
		n = bv
		goto a
	}
	if bu != 0 {
		bt = bt + 4
		bu = bu + -1
		goto bl
	}
	n = bv
	goto a
bk:
	gn = m.G30
	aF = base.B2i32(p == gn)
	goto p
bh:
	bA = h
bm:
	if bA == 0 {
		goto bn
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dx != p {
		bA = dx
		goto bm
	}
	n = dt
	goto a
bi:
	by = bx + 16
	bz = du + -1
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(by)))
	dw = base.B2i32(dv == p)
	if dv == p {
		n = dw
		goto a
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bo
	}
	n = dw
	goto a
bn:
	gp = m.G30
	n = base.B2i32(p == gp)
	goto a
bg:
	gu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[174])))
	gv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dM == 0 {
		goto bp
	}
	gw = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, o, dL)
	a = m.M
	w = gw
bq:
	if w != 0 {
		goto br
	}
	aJ = 0
	fj = aJ
	fk = aI
	fl = aJ
	fm = aJ
	fn = 579
	fo = aJ
	fp = o
	goto aR
bp:
	gx = m.Env.PyObject_GetAttr(m, o, dL)
	a = m.M
	w = gx
	goto bq
br:
	gy = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[164])))
	gz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dO == 0 {
		goto bs
	}
	gA = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, w, dN)
	a = m.M
	f = gA
bt:
	if f != 0 {
		goto bu
	}
	bB = 0
	aP = w
	bQ = bB
	bR = bB
	bS = bB
	bT = 579
bv:
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto ag
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	if bS != 0 {
		aq = bQ
		ar = bR
		as = bS
		at = bT
		goto e
	}
	e0 = 0
	b2 = f
	b3 = e0
	b4 = bR
	b5 = bQ
	b6 = bT
	b7 = e0
	b8 = o
	goto U
bs:
	gB = m.Env.PyObject_GetAttr(m, w, dN)
	a = m.M
	f = gB
	goto bt
k:
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e1 <= 1073741823 {
		goto bw
	}
	e2 = 0
	bV = Y
	bW = f
	bX = e2
	bY = aa
	bZ = ab
	b0 = e2
	b1 = o
	goto T
e:
	Y = ar
	Z = as
	aa = aq
	ab = at
	goto k
bu:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gC = m.G22
	if dR == gC {
		goto bx
	}
	gD = m.G16
	if dR != gD {
		goto by
	}
bx:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		dT = 0
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dS + 1
	dT = 0
bz:
	d = U
	bC = dT
	dV = 0
bA:
	dW = 0
	r = dW
	q = dW
	H = dV
bB:
	if bC != 0 {
		goto bC
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G22
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gF != gG {
		goto bD
	}
	if dX <= H {
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(gH+H<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dY < 1073741824 {
		d0 = dY
		bF = bD
		goto ai
	}
	bG = bD
aj:
	g = bG
	d8 = H + 1
bE:
	if r == 0 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eb + 1
bF:
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = m.G32
	if gO == gP {
		goto bG
	}
	I = f
	aM = -2147483646
	A = 0
	aN = cw
L:
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	c = Fn11643(m, I, aN, aM)
	a = m.M
	if A == 0 {
		goto M
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		goto M
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto ak
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if c != 0 {
		goto bH
	}
	Y = g
	Z = d
	aa = q
	ab = 581
	goto k
c:
	eH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[160])))
	bM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[175])))
	ha = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bM, ha)
	a = m.M
	if ao == 0 {
		goto bI
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eI {
		y = ao
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI + 1
	y = ao
al:
	he = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hf = m.G32
	if he == hf {
		goto bJ
	}
	ap = y
	X = 0
	eP = -2147483647
	eQ = cw
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	eR = Fn11643(m, ap, eQ, eP)
	a = m.M
	if X == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	eU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eU {
		goto am
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eV
	if eV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
am:
	bP = 0
	if eR == bP {
		goto bL
	}
	ce = f
	cf = b
	cg = bP
	ch = J
	ci = eR
	cj = B
	ck = k
	cl = 0
	cm = o
	goto aS
an:
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	J = eE
	B = eF
	goto c
m:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if eC <= 1073741823 {
		goto bM
	}
	J = g
	B = W
	goto c
n:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bN:
	eu = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	V = m.Env.PyObject_VectorcallMethod(m, g8, b+80, int32(-2147483646), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto ao
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if V != 0 {
		goto bO
	}
	aq = c
	ar = g
	as = d
	at = 584
	goto e
ap:
	if es != 0 {
		goto n
	}
	W = c
	goto m
o:
	ep = 583
	x = m.Env.PyObject_RichCompare(m, g, an, int32(2))
	a = m.M
	if x == 0 {
		aq = c
		ar = g
		as = d
		at = ep
		goto e
	}
	g2 = m.G33
	if x == g2 {
		goto aq
	}
	g3 = m.G34
	if x == g3 {
		goto aq
	}
	g4 = m.G5
	if x != g4 {
		goto bP
	}
aq:
	g5 = m.G33
	bL = base.B2i32(x == g5)
bQ:
	eq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eq {
		goto ar
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = er
	if er != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	if bL < 0 {
		aq = c
		ar = g
		as = d
		at = ep
		goto e
	}
	es = bL
	goto ap
bR:
	eo = 0
	Y = eo
	Z = aK
	aa = eo
	ab = 580
	goto k
by:
	aK = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aK == 0 {
		aL = 0
		b2 = f
		b3 = aL
		b4 = aL
		b5 = aL
		b6 = 580
		b7 = aL
		b8 = o
		goto U
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gE)+112))
	if dU == 0 {
		goto bR
	}
	d = aK
	bC = dU
	dV = -1
	goto bA
bS:
	gV = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[178])))
	gW = m.G5
	if an != gW {
		goto bT
	}
	gX = m.G5
	if g != gX {
		goto o
	}
	goto n
l:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	gL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[179])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d5 {
		ak = bH
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d5 + 1
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[179])))
	ak = gN
bU:
	if q == 0 {
		J = r
		B = ak
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		J = r
		B = ak
		goto c
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d7
	if d7 == 0 {
		eE = r
		eF = ak
		eG = q
		goto an
	}
	J = r
	B = ak
	goto c
bC:
	d1 = m.T0[bC].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if d1 != 0 {
		g = d1
		d8 = H
		goto bE
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto l
	}
	gI = m.G37
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn11660(m, d2, gJ)
	a = m.M
	if gK != 0 {
		goto bV
	}
	Y = r
	Z = d
	aa = q
	ab = 580
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(bF))) = d0 + 1
	bG = bF
	goto aj
bD:
	if dX <= H {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+16+H<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dZ {
		bG = bE
		goto aj
	}
	d0 = dZ
	bF = bE
	goto ai
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bG:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ec + 1
bW:
	ed = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ed {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ed + 1
bX:
	bI = 3
	bJ = b + 80
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		I = al
		aM = bI
		A = am
		aN = bJ
		goto L
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	if ef != 0 {
		I = al
		aM = bI
		A = am
		aN = bJ
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = al
	aM = bI
	A = am
	aN = bJ
	goto L
bH:
	if q == 0 {
		goto O
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ek {
		goto O
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = el
	if el != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	gR = m.G33
	if c == gR {
		goto at
	}
	gS = m.G34
	if c == gS {
		goto at
	}
	gT = m.G5
	if c != gT {
		goto bY
	}
at:
	gU = m.G33
	en = base.B2i32(c == gU)
bZ:
	if en == 0 {
		r = g
		q = c
		H = d8
		goto bB
	}
	goto bS
bY:
	em = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= em {
		en = em
		goto bZ
	}
	aq = c
	ar = g
	as = d
	at = 582
	goto e
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gY = m.G12
	if bK == gY {
		goto o
	}
	gZ = m.G11
	if bK != gZ {
		goto b0
	}
	if g == an {
		goto n
	}
	goto o
b0:
	g0 = m.G15
	if bK != g0 {
		goto o
	}
	if g == an {
		goto n
	}
	g1 = m.Env.PyUnicode_Equal(m, g, an)
	a = m.M
	es = base.B2i32(g1 != 0)
	goto ap
bP:
	g6 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bL = g6
	goto bQ
bO:
	ex = 0
	aO = Fn11767(m, V, ex, ex)
	a = m.M
	if aO == 0 {
		aP = V
		bQ = c
		bR = g
		bS = d
		bT = 584
		goto bv
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto au
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ez
	if ez != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eA {
		W = aO
		goto m
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eB
	if eB != 0 {
		W = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = aO
	goto m
bM:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		J = g
		B = W
		goto c
	}
	eE = g
	eF = W
	eG = d
	goto an
av:
	bV = J
	bW = f
	bX = eW
	bY = B
	bZ = eX
	b0 = 0
	b1 = o
	goto T
aw:
	eW = 0
	eX = 588
	goto av
bI:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b1
	}
	hb = m.G8
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, eJ, hc)
	a = m.M
	if hd == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eK = Fn11659(m, bM)
	a = m.M
	if eK == 0 {
		goto aw
	}
	y = eK
	goto al
bJ:
	bN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eL {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eL + 1
b2:
	eM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eM {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eM + 1
b3:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	ap = bN
	X = bO
	eP = 2
	eQ = b + 80
	goto bK
bL:
	eW = bP
	eX = 588
	goto av
bw:
	e3 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e3
	aQ = 0
	if e3 != 0 {
		aS = f
		aT = b
		aU = aQ
		aV = Y
		aW = aa
		aX = k
		aY = ab
		aZ = aQ
		a0 = o
		goto t
	}
	fb = Y
	fc = f
	fd = aQ
	fe = Z
	ff = aa
	fg = ab
	fh = aQ
	fi = o
	goto aQ
}
func Fn11948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, d6, b, br, aG, aH, bs, aI, bt, aJ, bu, d7, d8, bv, d9, bw int32
	var ea, bx, ak, eb, aK, ec, al, by, aL, aM, bz, aN, bA, ed, bB, ee int32
	var bC, Y, ef, bD, bE, eg, eh, ei, R, g, B, bF, bG, ej, ek, aO int32
	var l, aP, el, em, C, bH, en, eo, aQ, h, bI, bJ, bK, bL, Z, bM int32
	var bN, ep, bO, eq, bP, er, es, i, bQ, et, eu, aa, d, bR, aR, bS int32
	var bT, bU, bV, ab, ev, bW, ew, bX, ex, ey, j, bY, ez, eA, eB, eC int32
	var bZ, b0, b1, b2, b3, eD, b4, eE, b5, eF, eG, O, b6, b7, b8, eH int32
	var b9, eI, ca, eJ, eK, e, eL, cb, eM, cc, eN, eO, c, aS, cd, ce int32
	var eP, ac, eQ, eR, aT, eS, eT, eU, eV, w, eW, eX, eY, eZ, e0, aU int32
	var cf, cg, ch, ci, aV, e1, e2, x, cj, e3, ck, e4, cl, e5, e6, S int32
	var e7, e8, cm, cn, co, cp, cq, aW, cr, cs, ct, cu, cv, cw, cx, e9 int32
	var fa, cy, f, cz, cA, fb, y, fc, cB, fd, aX, fe, cC, aY, z, ff int32
	var fg, fh, fi, fj, am, cD, cE, fk, ad, aZ, cF, a0, cG, cH, cI, cJ int32
	var ae, cK, a1, a2, a3, fl, fm, a4, cL, fn, fo, af, cM, fp, fq, ag int32
	var cN, an, cO, fr, a5, cP, fs, ft, cQ, cR, cS, ao, ap, aq, cT, cU int32
	var a6, fu, fv, fw, cV, n, cW, cX, cY, cZ, c0, c1, c2, fx, fy, c3 int32
	var ar, c4, as, c5, A, a7, c6, fz, fA, c7, fB, fC, c8, fD, a8, c9 int32
	var fE, fF, at, da, db, D, au, dc, fG, dd, fH, fI, av, de, df, dg int32
	var ah, a9, dh, ba, fJ, P, di, fK, fL, dj, dk, dl, dm, dn, bb, do int32
	var dp, dq, aw, bc, bd, be, bf, bg, bh, bi, T, U, V, W, dr, ds int32
	var dt, du, dv, dw, dx, dy, bj, ax, bk, bl, bm, bn, bo, bp, bq, o int32
	var p, q, r, s, t, u, v, dz, E, F, G, H, I, J, K, L int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var Q, k, N, dQ, dR, ay, dS, dT, az, dU, dV, aA, dW, dX, dY, aB int32
	var fM, fN, fO, aC, dZ, d0, aD, d1, d2, aE, d3, d4, d5, ai, aj int32
	var fP, fQ int64
	var X float64
	_, _, _ = ef, ei, fO
	aF = 0
	d6 = m.G0
	b = d6 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	br = m.G1
	fP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fQ
	if l3 == aF {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto n
	}
	if aG == 0 {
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
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 58573
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 26280
	ef = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ar
	}
	bD = Y + 7019
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if l2 < 2 {
		goto at
	}
	bE = 3
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	eg = m.G26
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, Y+98397, b)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	d5 = m.G1
	Fn11824(m, d5+58553, 120, d5+2174)
	a = m.M
	ai = b
	aj = 0
g:
	m.G0 = ai + 112
	return aj
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dZ {
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d0
	if d0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 58573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 26280
	fM = m.G26
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aB+98397, b+32)
	a = m.M
	goto n
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
av:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[182])))
	aO = 0
	l = Fn11820(m, ek, aO, aO)
	a = m.M
	if l == aO {
		goto aw
	}
	aP = 0
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[183])))
	C = Fn11820(m, em, aP, aP)
	a = m.M
	if C != 0 {
		goto ax
	}
	bK = 0
	bL = 141
ay:
	Z = 0
	o = B
	p = Z
	q = Z
	r = bK
	s = Z
	t = bL
	u = Z
	v = Z
a:
	dz = m.G1
	Fn11824(m, dz+58553, t, dz+2174)
	a = m.M
	E = o
	F = p
	G = q
	H = r
	I = s
	J = aP
	K = u
	L = v
h:
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if C == 0 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto r
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto s
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if G == 0 {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dK {
		goto u
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	if dL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto v
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if K == 0 {
		Q = E
		k = b
		N = J
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		Q = E
		k = b
		N = J
		goto i
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		Q = E
		k = b
		N = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = E
	k = b
	N = J
i:
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dQ {
		goto M
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR
	if dR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if ay == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if az == 0 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto x
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if aA == 0 {
		ai = k
		aj = N
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		ai = k
		aj = N
		goto g
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		ai = k
		aj = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ai = k
	aj = N
	goto g
G:
	switch l2 + -2 {
	case 0:
		aL = aF
		goto N
	case 1:
		goto az
	default:
		goto aq
	}
H:
	d7 = m.G1
	d8 = Fn11928(m, l3, l1+l2<<2, b+80, b+64, l2, aG, d7+58573)
	a = m.M
	if d8 < 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv != 0 {
		ak = bv
		goto aA
	}
	d9 = m.G33
	bw = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bw {
		goto aB
	}
	ea = m.G33
	*(*int32)(unsafe.Add(a, uint32(ea))) = bw + 1
aB:
	bx = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ak = bx
aA:
	if 1 < uint32(l2) {
		R = ak
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if eb == 0 {
		dY = l2
		goto K
	}
	aK = l2 + 1
	if aK == 2 {
		R = ak
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b+64+aK<<2)))
	if ec == 0 {
		dY = aK
		goto K
	}
	R = ak
	goto d
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	goto H
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	goto I
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	goto J
N:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bz + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bA {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	if aL != 0 {
		R = aL
		goto d
	}
	ed = m.G33
	bB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bB {
		goto aH
	}
	ee = m.G33
	*(*int32)(unsafe.Add(a, uint32(ee))) = bB + 1
aH:
	bC = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	R = bC
	goto d
az:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aL = al
	goto N
ar:
	bD = Y + 7679
	goto as
at:
	bE = 2
	goto au
y:
	o = h
	p = bk
	q = bl
	r = bm
	s = bn
	t = bo
	u = bp
	v = bq
	goto a
z:
	ax = 0
	bk = d
	bl = ax
	bm = aa
	bn = ax
	bo = bj
	bp = ax
	bq = ax
	goto y
O:
	dy = 0
	E = dt
	F = d
	G = dy
	H = dy
	I = du
	J = dv
	K = dw
	L = dx
	goto h
c:
	dr = m.G1
	Fn11824(m, dr+58553, U, dr+2174)
	a = m.M
	ds = 0
	dt = T
	du = ds
	dv = ds
	dw = V
	dx = W
	goto O
A:
	T = h
	U = bh
	V = 0
	W = bi
	goto c
B:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	T = bc
	U = bd
	V = bf
	W = bg
	goto c
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		ba = a9
		goto aJ
	}
	dh = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	ba = dh
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	fJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[184])))
	if P == 0 {
		goto aK
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = di + 1
aL:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[185])))
	dj = m.Env.PyObject_VectorcallMethod(m, fL, b+80, int32(-2147483646), P)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto Q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	bb = 0
	if dj == bb {
		goto aM
	}
	do = 0
	dt = h
	du = do
	dv = dj
	dw = do
	dx = bb
	goto O
S:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if de <= 1073741823 {
		goto aN
	}
	bh = 146
	bi = 0
	goto A
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if b1 == 0 {
		goto P
	}
	eD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[186])))
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if b5 == 0 {
		goto aO
	}
	eF = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	O = eF
aP:
	if O == 0 {
		bj = bY
		goto z
	}
	b6 = m.Env.PyObject_Size(m, O)
	a = m.M
	if b6 != -1 {
		goto aQ
	}
	av = O
	goto S
aw:
	b0 = m.G1
	Fn11824(m, b0+58553, 140, b0+2174)
	a = m.M
	Q = B
	k = b
	N = 0
	goto i
aR:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ep = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[187])))
	eq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bP == 0 {
		goto aS
	}
	er = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, C, bO)
	a = m.M
	i = er
aT:
	if i == 0 {
		bV = aQ
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aa = 0
	d = m.Env.PyObject_VectorcallMethod(m, eu, b+80, int32(-2147483646), aa)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto C
	}
	aR = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		bT = aR
		goto aW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS
aW:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if d != 0 {
		goto aX
	}
	bV = aa
aU:
	ab = 0
	bk = ab
	bl = ab
	bm = bV
	bn = ab
	bo = 145
	bp = ab
	bq = ab
	goto y
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aQ = 0
	h = m.Env.PyObject_VectorcallMethod(m, eo, b+80, int32(-2147483646), aQ)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto W
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	if h != 0 {
		goto aR
	}
	bK = aQ
	bL = 144
	goto ay
aS:
	es = m.Env.PyObject_GetAttr(m, C, bO)
	a = m.M
	i = es
	goto aT
aX:
	ev = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[186])))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bX == 0 {
		goto aZ
	}
	ex = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, d, bW)
	a = m.M
	j = ex
a0:
	bY = 146
	if j == 0 {
		bj = bY
		goto z
	}
	ez = m.G33
	if j == ez {
		goto X
	}
	eA = m.G34
	if j == eA {
		goto X
	}
	eB = m.G5
	if j != eB {
		goto a1
	}
X:
	eC = m.G33
	b1 = base.B2i32(j == eC)
	goto T
aZ:
	ey = m.Env.PyObject_GetAttr(m, d, bW)
	a = m.M
	j = ey
	goto a0
a1:
	bZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bZ {
		b1 = bZ
		goto T
	}
	av = j
	goto S
aO:
	eG = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	O = eG
	goto aP
aQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if b6 < 2 {
		goto P
	}
	eH = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[186])))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if ca == 0 {
		goto a2
	}
	eJ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	e = eJ
a3:
	if e != 0 {
		goto a4
	}
	bj = 147
	goto z
a2:
	eK = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	e = eK
	goto a3
a4:
	eL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[190])))
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cc == 0 {
		goto a5
	}
	eN = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, d, cb)
	a = m.M
	c = eN
a6:
	if c != 0 {
		goto a7
	}
	aS = 0
	bk = d
	bl = aS
	bm = aa
	bn = aS
	bo = 148
	bp = aS
	bq = e
	goto y
a5:
	eO = m.Env.PyObject_GetAttr(m, d, cb)
	a = m.M
	c = eO
	goto a6
a7:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto Z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	eP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[191])))
	eQ = m.G5
	if ac != eQ {
		goto a8
	}
	eR = m.G5
	if e != eR {
		goto j
	}
D:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cw + 1
a9:
	cx = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cy = 0
	f = m.Env.PyObject_VectorcallMethod(m, fa, b+80, int32(-2147483646), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if f != 0 {
		goto ba
	}
	ao = cy
	ap = 0
	aq = 158
E:
	cT = 0
	o = c
	p = d
	q = ao
	r = ap
	s = cT
	t = aq
	u = cT
	v = e
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c2 = 0
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[194])))
	c3 = Fn11949(m, n, fy)
	a = m.M
	if c2 <= c3 {
		goto bc
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 163
	u = c2
	v = e
	goto a
ab:
	c1 = 0
	o = c
	p = d
	q = c1
	r = cY
	s = c1
	t = cZ
	u = c0
	v = e
	goto a
b:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	a6 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cV = 0
	n = m.Env.PyObject_VectorcallMethod(m, fw, b+80, int32(-2147483644), cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto ac
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if n != 0 {
		goto bb
	}
	cY = f
	cZ = 162
	c0 = cV
	goto ab
ad:
	ao = 0
	ap = cv
	aq = 151
	goto E
ae:
	if ci != 0 {
		goto D
	}
	aV = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[196])))
	x = Fn11820(m, e2, aV, aV)
	a = m.M
	if x != 0 {
		goto be
	}
	ao = 0
	ap = aV
	aq = 172
	goto E
j:
	w = m.Env.PyObject_RichCompare(m, e, ac, int32(2))
	a = m.M
	if w == 0 {
		cv = aa
		goto ad
	}
	eW = m.G33
	if w == eW {
		goto af
	}
	eX = m.G34
	if w == eX {
		goto af
	}
	eY = m.G5
	if w != eY {
		goto bf
	}
af:
	eZ = m.G33
	aU = base.B2i32(w == eZ)
bg:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto ag
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	ch = 0
	if aU < ch {
		cv = ch
		goto ad
	}
	ci = aU
	goto ae
a8:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = m.G12
	if aT == eS {
		goto j
	}
	eT = m.G11
	if aT != eT {
		goto bh
	}
	if e == ac {
		goto D
	}
	goto j
bh:
	eU = m.G15
	if aT != eU {
		goto j
	}
	if e == ac {
		goto D
	}
	eV = m.Env.PyUnicode_Equal(m, e, ac)
	a = m.M
	ci = base.B2i32(eV != 0)
	goto ae
bf:
	e0 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aU = e0
	goto bg
be:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cj + 1
bi:
	e3 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[197])))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cl == 0 {
		goto bj
	}
	e5 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, x, ck)
	a = m.M
	S = e5
bk:
	if S == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	cm = m.Env.PyObject_VectorcallMethod(m, e8, b+80, int32(-2147483644), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto ah
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto ai
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	aW = 0
	if cm == aW {
		goto bm
	}
	cr = 0
	E = c
	F = d
	G = cr
	H = aW
	I = cr
	J = cm
	K = x
	L = e
	goto h
bj:
	e6 = m.Env.PyObject_GetAttr(m, x, ck)
	a = m.M
	S = e6
	goto bk
bl:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if cs <= 1073741823 {
		goto bn
	}
	T = c
	U = 174
	V = x
	W = e
	goto c
bm:
	cY = aW
	cZ = 174
	c0 = x
	goto ab
bn:
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	cu = 174
	if ct == 0 {
		bc = c
		bd = cu
		be = g
		bf = x
		bg = e
		goto B
	}
	T = c
	U = cu
	V = x
	W = e
	goto c
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	fb = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[194])))
	fc = m.G5
	if y == fc {
		goto aj
	}
	if f == y {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = m.G12
	if cB != fd {
		goto bo
	}
	X = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 15 < uint32(aX) {
		goto bp
	}
	fe = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if base.F64_lt(X, base.F64_convert_i32_s(fe*(1-aX&3))) != 0 {
		goto e
	}
	goto b
ak:
	ao = cS
	ap = f
	aq = 159
	goto E
e:
	fr = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[199])))
	cP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cP {
		cQ = a5
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cP + 1
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[199])))
	cQ = ft
bq:
	cR = 0
	E = c
	F = d
	G = cR
	H = f
	I = 0
	J = cQ
	K = cR
	L = e
	goto h
al:
	if cO == 0 {
		goto b
	}
	goto e
k:
	cO = int32(uint32(an) >> 31)
	goto al
F:
	if ag == 0 {
		goto b
	}
	if ad&2 != 0 {
		goto br
	}
	cN = ag
bs:
	an = cN
	goto k
bt:
	fp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ag = fp - fq
	goto F
l:
	cM = 0
	if af < cM {
		cS = cM
		goto ak
	}
	cO = af
	goto al
aj:
	fn = m.Env.PyObject_RichCompare(m, f, y, int32(0))
	a = m.M
	fo = Fn11926(m, fn)
	a = m.M
	af = fo
	goto l
bo:
	fk = m.G11
	if cB != fk {
		goto aj
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ad != aZ {
		goto bu
	}
	ae = int32(uint32(ad) >> 3)
bv:
	if ae == 0 {
		goto b
	}
	if ae == 1 {
		goto bt
	}
	cK = ae<<2 + 8
	a1 = ae
	a2 = f + cK
	a3 = y + cK
bw:
	fl = *(*int32)(unsafe.Add(a, uint32(a2)))
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = fl - fm
	if uint32(a1) < 2 {
		ag = a4
		goto F
	}
	cL = -4
	if a4 == 0 {
		a1 = a1 + -1
		a2 = a2 + cL
		a3 = a3 + cL
		goto bw
	}
	ag = a4
	goto F
bp:
	if uint64(base.I64_reinterpret_f64(X)<<1) < 18437736874454810624 {
		goto bx
	}
	if base.F64_lt(X, float64(0)) == 0 {
		goto b
	}
	goto e
bx:
	cC = aX & 3
	if base.F64_ge(X, float64(0)) == 0 {
		goto by
	}
	if 1 < uint32(cC) {
		goto b
	}
	if base.F64_lt(X, float64(1.073741824e+09)) != 0 {
		goto e
	}
bz:
	aY = 0
	z = m.Env.PyObject_RichCompare(m, f, y, aY)
	a = m.M
	if z == aY {
		cS = aY
		goto ak
	}
	ff = m.G33
	if z == ff {
		goto am
	}
	fg = m.G34
	if z == fg {
		goto am
	}
	fh = m.G5
	if z != fh {
		goto bA
	}
am:
	fi = m.G33
	am = base.B2i32(z == fi)
bB:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cD {
		af = am
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		af = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	af = am
	goto l
by:
	if cC == 0 {
		goto e
	}
	if base.F64_gt(X, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bz
bA:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	am = fj
	goto bB
bu:
	cF = 3
	a0 = ad & cF
	cG = aZ & cF
	if !(uint32(a0) <= uint32(cG)) {
		an = -1
		goto k
	}
	if !(uint32(cG) <= uint32(a0)) {
		an = 1
		goto k
	}
	cH = 3
	cI = int32(uint32(ad) >> (uint(cH) % 32))
	cJ = (cI - int32(uint32(aZ)>>(uint(cH)%32))) * (1 - a0)
	if cJ != 0 {
		an = cJ
		goto k
	}
	ae = cI
	goto bv
br:
	cN = 0 - ag
	goto bs
bc:
	if c3 == 0 {
		goto bC
	}
	ar = 0
	c4 = Fn11950(m, c, ar, b+104, ar, ar)
	a = m.M
	if c4 != 0 {
		A = c4
		goto an
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 164
	u = ar
	v = e
	goto a
an:
	a7 = 0
	c6 = 167
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[200])))
	c7 = m.Env.PySequence_Contains(m, A, fA)
	a = m.M
	if a7 <= c7 {
		goto bD
	}
	o = c
	p = d
	q = n
	r = f
	s = A
	t = c6
	u = a7
	v = e
	goto a
bC:
	as = 0
	c5 = Fn11950(m, c, as, b+108, as, as)
	a = m.M
	if c5 != 0 {
		A = c5
		goto an
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 166
	u = as
	v = e
	goto a
bD:
	if c7 == 1 {
		goto ao
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[201])))
	c8 = m.Env.PySequence_Contains(m, A, fC)
	a = m.M
	if 0 <= c8 {
		goto bE
	}
	o = c
	p = d
	q = n
	r = f
	s = A
	t = c6
	u = 0
	v = e
	goto a
m:
	au = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if au != 0 {
		goto bF
	}
	o = c
	p = d
	q = n
	r = f
	s = D
	t = 169
	u = a7
	v = e
	goto a
ao:
	fD = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[202])))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c9 {
		at = a8
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c9 + 1
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[202])))
	at = fF
bG:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < da {
		D = at
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		D = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = at
	goto m
bE:
	if c8 == 0 {
		goto ao
	}
	D = A
	goto m
bF:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dc + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = D
	fG = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < dd {
		goto bI
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = dd + 1
bI:
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = fI
	E = c
	F = d
	G = n
	H = f
	I = D
	J = au
	K = 0
	L = e
	goto h
aN:
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = df
	dg = 146
	ah = 0
	if df == ah {
		bc = h
		bd = dg
		be = av
		bf = ah
		bg = ah
		goto B
	}
	T = h
	U = dg
	V = ah
	W = ah
	goto c
aK:
	if ba <= 1073741823 {
		goto bJ
	}
	bh = 150
	bi = 0
	goto A
aM:
	bh = 150
	bi = bb
	goto A
bJ:
	dp = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	dq = 150
	aw = 0
	if dp != 0 {
		T = h
		U = dq
		V = aw
		W = aw
		goto c
	}
	bc = h
	bd = dq
	be = g
	bf = aw
	bg = aw
	goto B
}
