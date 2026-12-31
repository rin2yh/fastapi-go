//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p81"
	"unsafe"
)

func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 58031
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 29060
	es = m.G16
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, an+106516, b)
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
	Fn277(m, eg+58015, 563, eg+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 58031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 29060
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aA+106516, b+32)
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
	h = Fn261(m, Y, bD, bE, bF)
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
	Fn277(m, dM+58015, U, dM+2009)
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
	ew = Fn411(m, l3, bf, b+64, aP, b+96, l2, am, ev+58031, aP)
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
	er = Fn411(m, l3, bf, b+64, aK, b+96, l2, am, eq+58031, aK)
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
	Fn277(m, dO+58015, as, dO+2009)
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
	ff = m.G27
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
	fq = m.G27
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
	f = Fn450(m, w, x, cM)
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
	Fn277(m, ct+58015, 564, ct+2009)
	a = m.M
	t = 0
	goto j
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aY
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bx, eG)
	a = m.M
	if eH == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	by = Fn278(m, aT)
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
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bM, eN)
	a = m.M
	if eO == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bN = Fn278(m, aW)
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
	eP = m.G27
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
	eW = m.G25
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
	eS = m.G27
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
	e1 = m.G20
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, b1, e2)
	a = m.M
	if e3 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b2 = Fn278(m, aZ)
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
	i = Fn261(m, ad, cf, cg, ch)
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
	fb = m.G26
	if i == fb {
		goto ab
	}
	fc = m.G14
	if i == fc {
		goto ab
	}
	fd = m.G5
	if i != fd {
		goto bh
	}
ab:
	fe = m.G26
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
	e6 = m.G20
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, b9, e7)
	a = m.M
	if e8 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	ca = Fn278(m, a0)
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
	fm = m.G25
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
	fi = m.G27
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
	fx = m.G25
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
	ft = m.G27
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
	fC = m.G20
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cW, fD)
	a = m.M
	if fE == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cX = Fn278(m, a5)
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
	fH = m.G20
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, c0, fI)
	a = m.M
	if fJ == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	c1 = Fn278(m, a6)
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
		fM = Fn430(m, j, h)
		a = m.M
		y = fM
		goto ai
	}
bC:
	fN = Fn431(m, j, h)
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
	d = Fn261(m, ah, dc, dd, de)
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
	fQ = m.G27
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
	aj = Fn450(m, f, o, 1)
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
	fX = m.G25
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
	fT = m.G27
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
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 7856
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at + 107136
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, at+106516, c)
	a = m.M
e:
	di = m.G1
	Fn1193(m, di+7825, 495, di+2429)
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
	Fn1193(m, db+7825, i, db+2429)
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
	do = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, au, dn+7856)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad + 7856
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad + 107136
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ad+106516, c+32)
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
	Fn1193(m, dd+7825, 502, dd+2429)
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
	aQ = Fn1263(m, s, O)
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
		dK = Fn1275(m, j, u)
		a = m.M
		v = dK
		goto F
	}
aI:
	dL = Fn1276(m, j, u)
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
	dU = m.G27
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
	d1 = m.G25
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
	dX = m.G27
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
		ed = Fn1275(m, k, w)
		a = m.M
		d = ed
		goto N
	}
a9:
	ee = Fn1276(m, k, w)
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
	ei = m.G33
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
	bC = Fn1252(m, es)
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
		eI = Fn1275(m, l, y)
		a = m.M
		e = eI
		goto T
	}
bv:
	eJ = Fn1276(m, l, y)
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
	eN = m.G33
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
	b6 = Fn1252(m, eX)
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
	e5 = m.G11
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
		fj = Fn1275(m, n, z)
		a = m.M
		A = fj
		goto ab
	}
b0:
	fk = Fn1276(m, n, z)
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
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO + 12158
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO + 29060
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, aO+106516, b+64)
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
	Fn2071(m, eO+12129, 490, eO+2406)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8 + 12158
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8 + 29060
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, a8+106516, b+96)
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
	Fn2071(m, er+12129, X, er+2406)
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
	eY = Fn2161(m, l3, bN, b+128, b+160, l2, aN, eX+12158)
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
	eT = Fn2161(m, l3, bN, b+128, b+160, l2, aN, eS+12158)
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
	e7 = m.G20
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, b6, e8)
	a = m.M
	if e9 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	b7 = Fn2074(m, bp)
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
	fg = m.G20
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cg, fh)
	a = m.M
	if fi == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	ch = Fn2074(m, br)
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
	ab = Fn2182(m, c, e4, cn)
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
	f = Fn2063(m, ac, cs, ct)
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
	n = Fn2168(m, f, K, K)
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
	fp = m.G26
	if n == fp {
		goto W
	}
	fq = m.G14
	if n == fq {
		goto W
	}
	fr = m.G5
	if n != fr {
		goto a1
	}
W:
	fs = m.G26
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
	fG = m.G11
	fH = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[33])))
	if fF != fG {
		goto a6
	}
	fI = Fn2183(m, f, bv)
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
	fz = m.G16
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+10588, b+48)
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
		fL = Fn2184(m, f, fK)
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
	fT = m.Env.Py_EnterRecursiveCall(m, fS+14034)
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
	fY = m.G11
	if c6 == fY {
		goto bf
	}
	fZ = m.G13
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
	f3 = m.G11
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
	f8 = m.G13
	if dp == f8 {
		goto bl
	}
	f9 = m.G11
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
	fW = m.G24
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+53068)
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
	gn = Fn2165(m)
	a = m.M
	if gn != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dW
	dZ = m.G1
	if B != 0 {
		goto bt
	}
	d0 = 29060
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + d0
	gp = m.G34
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, dZ+55638, b+32)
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
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = Fn2093(m, di, f6)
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
	gc = m.G34
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+106600, b)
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
	dy = 29060
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx + dy
	gf = m.G34
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, dx+55638, b+16)
	a = m.M
	ai = e
	aj = d
	ak = g
	al = h
	am = dw
	an = bG
	goto e
bA:
	dy = 107136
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
	gk = Fn2166(m, gj, 2)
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
	d0 = 107136
	goto bu
}
func Fn3365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3243(m, l0)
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
	Fn3340(m)
	a = m.M
	Fn3230(m, dV+94624, y, dV+1058)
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
	Fn3341(m, O, b+28, b+24, b+20)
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
	am = Fn3260(m, al, cK, cL)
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
	cR = Fn3360(m, l0, am, b+44)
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
	Fn3213(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn3213(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = Fn3366(m, l1, eI)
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
	Fn3253(m, l0+16)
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
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+68209)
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
	d9 = m.G20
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
	aO = Fn3233(m, aN)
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
	bB = Fn3360(m, l0, C, b+44)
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
	aw = Fn3227(m, V+751956, 8, ev, c, ew, ex, ey)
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
	bT = Fn3360(m, l0, aa, b+44)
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
	Fn3230(m, b4+94288, 95, b4+1058)
	a = m.M
	Fn3341(m, l1, b+36, b+40, b+32)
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
	u = Fn3224(m, eL)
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
	cd = Fn3260(m, af, cb, cc)
	a = m.M
	Fn3213(m, a0)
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
	D = Fn3224(m, eR)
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
	i = Fn3224(m, eX)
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
	Fn3261(m, eT, eU, ae, eV)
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
	v = Fn3224(m, eZ)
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
	ai = Fn3260(m, ah, co, cp)
	a = m.M
	Fn3213(m, a3)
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
	ak = Fn3260(m, aj, cw, cx)
	a = m.M
	Fn3213(m, a6)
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
	cC = Fn3360(m, l0, ak, b+44)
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
func Fn3987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, eu, b, ev, bh, bi, bN, bj, ew, ex, V, aT, ey, ez, eA, aU int32
	var bO, ap, bP, aV, bQ, eB, bR, bS, aC, eC, aW, eD, eE, eF, bT, bU int32
	var bk, eG, bV, bW, bX, bY, bZ, b0, c, b1, eH, aX, eI, b2, eJ, b3 int32
	var eK, eL, h, eM, eN, eO, eP, bl, b4, b5, y, b6, b7, b8, z, b9 int32
	var ca, eQ, eR, eS, aY, cb, eT, eU, eV, aD, eW, eX, eY, eZ, A, aE int32
	var B, cc, e0, aZ, e1, cd, e2, ce, e3, e4, W, e5, e6, X, cf, e7 int32
	var e8, a0, cg, ch, ci, cj, ck, cl, cm, bm, bn, cn, Y, co, cp, d int32
	var e9, cq, bo, fa, cr, fb, fc, i, cs, fd, fe, ff, fg, ct, cu, cv int32
	var cw, cx, fh, cy, bp, fi, cz, fj, fk, j, fl, fm, fn, fo, cA, cB int32
	var cC, cD, cE, k, cF, bq, cG, fp, fq, fr, a1, cH, fs, ft, fu, aF int32
	var fv, fw, fx, fy, e, aG, C, cI, fz, a2, fA, cJ, fB, cK, fC, fD int32
	var Z, fE, fF, aa, cL, fG, fH, a3, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, fI, cX, br, fJ, cY, fK, fL, l, fM, fN, fO, fP, cZ int32
	var c0, c1, c2, c3, n, c4, bs, c5, fQ, fR, fS, c6, c7, fT, fU, fV int32
	var bt, aH, fW, fX, fY, fZ, N, aI, D, c8, f0, a4, f1, c9, f2, da int32
	var f3, f4, ab, f5, f6, ac, db, f7, f8, a5, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, bu, bv, bw, bx, ad, ae, af, ag, by int32
	var dp, dq, a6, a7, a8, a9, dr, f, g, f9, ds, bz, ga, dt, gb, gc int32
	var o, du, gd, ge, gf, gg, dv, dw, dx, dy, dz, gh, dA, bA, gi, dB int32
	var gj, gk, p, gl, gm, gn, gp, dC, dD, dE, dF, dG, q, dH, bB, dI int32
	var gq, gr, gs, ba, dJ, gt, gu, gv, aJ, gw, gx, gy, gz, E, aK, F int32
	var dK, gA, bb, gB, dL, gC, dM, gD, gE, ah, gF, gG, ai, dN, gH, gI int32
	var bc, dO, dP, dQ, dR, dS, dT, dU, bC, bD, dV, dW, dX, aq, dY, dZ int32
	var d0, bE, bF, d1, d2, aL, aM, aN, aO, aP, aQ, bG, bH, bI, d3, bJ int32
	var d4, d5, d6, d7, d8, d9, ea, r, s, t, u, v, w, x, bK, eb int32
	var ec, O, P, Q, R, S, T, U, ed, ee, ar, as, at, au, av, aw int32
	var aj, ak, al, am, an, ao, ef, eg, bd, be, bf, bL, G, H, I, J int32
	var K, L, eh, ax, aR, ay, az, aA, aB, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, bg, es, et, aS int32
	var gJ int64
	_, _, _ = eA, eC, eF
	bM = 0
	eu = m.G0
	b = eu - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	ev = m.G1
	gJ = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gJ
	if l3 == bM {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto c
	}
	if bh == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 45011
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW + 107136
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, aW+106516, b)
	a = m.M
c:
	b0 = m.G1
	Fn3811(m, b0+44982, 1152, b0+1634)
	a = m.M
	aS = 0
j:
	m.G0 = b + 80
	return aS
n:
	if aA == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	if ax == 0 {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ek {
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = el
	if el != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	if aB == 0 {
		goto q
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	if az == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ep
	if ep != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eq {
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		aS = ay
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < es {
		aS = ay
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = et
	if et != 0 {
		aS = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aS = ay
	goto j
a:
	eh = m.G1
	Fn3811(m, eh+44982, L, eh+1634)
	a = m.M
	ax = G
	aR = H
	ay = 0
	az = I
	aA = J
	aB = K
	goto n
k:
	bL = 0
	G = bd
	H = be
	I = bL
	J = bL
	K = bL
	L = bf
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b1 {
		aX = ap
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b1 + 1
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = eH
am:
	eI = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[56])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b3 == 0 {
		goto an
	}
	eK = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aX, b2)
	a = m.M
	h = eK
ao:
	if h != 0 {
		goto ap
	}
	bd = 0
	be = c
	bf = 1153
	goto k
D:
	bk = 0
	eG = *(*int32)(unsafe.Add(a, uint32(aV)+152))
	bV = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, aV, bk)
	a = m.M
	if bV != 0 {
		c = bV
		goto C
	}
	bW = 1152
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		bd = bk
		be = bX
		bf = bW
		goto k
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	bd = bk
	be = bZ
	bf = bW
	goto k
aq:
	if V == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
s:
	bP = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[54])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[55])))
	if bQ < 1 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if eB != 12 {
		goto D
	}
	bR = m.G1
	bS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[55]))) = bS
	aC = *(*int32)(unsafe.Add(a, uint32(bR+938036+bS<<2)+2312))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	eC = m.Env.PyObject_Init(m, aC, aV)
	a = m.M
	m.Env.PyObject_GC_Track(m, aC)
	a = m.M
	c = aC
	goto C
z:
	if l2 != 1 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	ap = aU
	goto s
A:
	bj = 0
	ew = m.G1
	ex = Fn3972(m, l3, l1+l2<<2, b+64, bj, b+60, l2, bh, ew+45011, bj)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ex < bj {
		goto aq
	}
	if l2 != 0 {
		ap = V
		goto s
	}
	if V != 0 {
		ap = V
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 45011
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 107136
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, aT+106516, b+32)
	a = m.M
	goto c
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	goto A
an:
	eL = m.Env.PyObject_GetAttr(m, aX, b2)
	a = m.M
	h = eL
	goto ao
ap:
	eM = m.G26
	if h == eM {
		goto E
	}
	eN = m.G14
	if h == eN {
		goto E
	}
	eO = m.G5
	if h != eO {
		goto at
	}
E:
	eP = m.G26
	b6 = base.B2i32(h == eP)
au:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto F
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if b6 != 0 {
		goto av
	}
	d = 0
t:
	e9 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[56])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cr == 0 {
		goto aw
	}
	fb = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, bo, cq)
	a = m.M
	i = fb
ax:
	cs = 1168
	if i == 0 {
		bG = cs
		goto G
	}
	fd = m.G26
	if i == fd {
		goto H
	}
	fe = m.G14
	if i == fe {
		goto H
	}
	ff = m.G5
	if i != ff {
		goto ay
	}
H:
	fg = m.G26
	cv = base.B2i32(i == fg)
az:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if cv == 0 {
		goto J
	}
	fh = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[61])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cz == 0 {
		goto aA
	}
	fj = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, bp, cy)
	a = m.M
	j = fj
aB:
	if j == 0 {
		bG = cs
		goto G
	}
	fl = m.G26
	if j == fl {
		goto K
	}
	fm = m.G14
	if j == fm {
		goto K
	}
	fn = m.G5
	if j != fn {
		goto aC
	}
K:
	fo = m.G26
	cC = base.B2i32(j == fo)
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if cC == 0 {
		goto J
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aE
	}
	bG = 1170
G:
	bH = 0
	bI = bG
M:
	d3 = 0
	G = bH
	H = c
	I = d3
	J = d
	K = d3
	L = bI
	goto a
d:
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		G = aj
		H = c
		I = ak
		J = al
		K = am
		L = an
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		G = aj
		H = c
		I = ak
		J = al
		K = am
		L = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	G = aj
	H = c
	I = ak
	J = al
	K = am
	L = an
	goto a
e:
	if aw == 0 {
		G = ar
		H = c
		I = as
		J = at
		K = au
		L = av
		goto a
	}
	aj = ar
	ak = as
	al = at
	am = au
	an = av
	ao = aw
	goto d
f:
	if T == 0 {
		ar = O
		as = P
		at = Q
		au = R
		av = S
		aw = U
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ed {
		ar = O
		as = P
		at = Q
		au = R
		av = S
		aw = U
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ee
	if ee != 0 {
		ar = O
		as = P
		at = Q
		au = R
		av = S
		aw = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ar = O
	as = P
	at = Q
	au = R
	av = S
	aw = U
	goto e
b:
	bK = 0
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		U = bK
		goto f
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		O = r
		P = t
		Q = u
		R = v
		S = w
		T = x
		U = bK
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = r
	P = t
	Q = u
	R = v
	S = w
	T = x
	U = bK
	goto f
N:
	ea = 0
	r = ea
	s = d5
	t = d6
	u = d7
	v = ea
	w = d8
	x = d9
	goto b
u:
	d4 = 0
	d5 = z
	d6 = d4
	d7 = d4
	d8 = 1155
	d9 = bJ
	goto N
g:
	O = aL
	P = aM
	Q = aN
	R = aO
	S = aP
	T = aQ
	U = 0
	goto f
at:
	bl = 0
	b4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bl <= b4 {
		b6 = b4
		goto au
	}
	b5 = 1153
	y = 0
	if h == y {
		aL = bl
		aM = y
		aN = y
		aO = y
		aP = b5
		aQ = y
		goto g
	}
	r = bl
	s = h
	t = y
	u = y
	v = y
	w = b5
	x = y
	goto b
av:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		bd = 0
		be = c
		bf = 1155
		goto k
	}
	b9 = 0
	ca = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[57])))
	eR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[58])))
	eS = m.Env.PyDict_SetItem(m, z, eQ, eR)
	a = m.M
	if eS < b9 {
		bJ = b9
		goto u
	}
	aY = 0
	cb = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[59])))
	eU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[60])))
	eV = m.Env.PyDict_SetItem(m, z, eT, eU)
	a = m.M
	if eV < aY {
		bJ = aY
		goto u
	}
	aD = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[62])))
	eX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[63])))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[64])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[65])))
	A = Fn3795(m, aD+763152, 8, eW, c, eX, eY, eZ)
	a = m.M
	if A == 0 {
		bJ = aY
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = z
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	if aE == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		aZ = B
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cc + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = e0
aF:
	e1 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[56])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if ce == 0 {
		goto aG
	}
	e3 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, aZ, cd)
	a = m.M
	W = e3
aH:
	if W != 0 {
		goto aI
	}
	d5 = B
	d6 = 0
	d7 = A
	d8 = 1167
	d9 = aY
	goto N
aG:
	e4 = m.Env.PyObject_GetAttr(m, aZ, cd)
	a = m.M
	W = e4
	goto aH
aI:
	e5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	e6 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[66])))
	if X != 0 {
		goto aJ
	}
	bm = B
	bn = W
aK:
	cn = 1167
	Y = 0
	if bm == Y {
		aL = Y
		aM = Y
		aN = A
		aO = Y
		aP = cn
		aQ = bn
		goto g
	}
	r = Y
	s = bm
	t = Y
	u = A
	v = Y
	w = cn
	x = bn
	goto b
aL:
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		d = A
		goto t
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cp
	if cp != 0 {
		d = A
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	d = A
	goto t
aJ:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cf + 1
aM:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[67])))
	a0 = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483645), X)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	if a0 != 0 {
		goto aL
	}
	cm = 0
	bm = cm
	bn = cm
	goto aK
aw:
	fc = m.Env.PyObject_GetAttr(m, bo, cq)
	a = m.M
	i = fc
	goto ax
h:
	f9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[56])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if dt == 0 {
		goto aN
	}
	gb = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, bz, ds)
	a = m.M
	o = gb
aO:
	du = 1196
	if o != 0 {
		goto aP
	}
	G = f
	H = c
	I = 0
	J = d
	K = g
	L = du
	goto a
J:
	dr = 0
	f = dr
	g = dr
	goto h
l:
	aL = a6
	aM = 0
	aN = d
	aO = a7
	aP = a8
	aQ = a9
	goto g
i:
	by = 0
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		a6 = ad
		a7 = by
		a8 = af
		a9 = ag
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dq
	if dq != 0 {
		a6 = ad
		a7 = by
		a8 = af
		a9 = ag
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	a6 = ad
	a7 = by
	a8 = af
	a9 = ag
	goto l
R:
	if bv != 0 {
		ad = bu
		ae = bv
		af = bw
		ag = bx
		goto i
	}
	a6 = bu
	a7 = 0
	a8 = bw
	a9 = bx
	goto l
S:
	bu = dn
	bv = do
	bw = 1168
	bx = 0
	goto R
ay:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cu < ct {
		dn = ct
		do = i
		goto S
	}
	cv = cu
	goto az
aA:
	fk = m.Env.PyObject_GetAttr(m, bp, cy)
	a = m.M
	j = fk
	goto aB
aC:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cB < cA {
		dn = cA
		do = j
		goto S
	}
	cC = cB
	goto aD
aE:
	cF = 0
	bq = 1170
	cG = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[57])))
	fq = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[58])))
	fr = m.Env.PyDict_SetItem(m, k, fp, fq)
	a = m.M
	if !(cF <= fr) {
		ad = 0
		ae = k
		af = bq
		ag = cF
		goto i
	}
	a1 = 0
	cH = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[59])))
	ft = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[68])))
	fu = m.Env.PyDict_SetItem(m, k, fs, ft)
	a = m.M
	if !(a1 <= fu) {
		ad = 0
		ae = k
		af = bq
		ag = a1
		goto i
	}
	aF = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[69])))
	fw = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[63])))
	fx = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[64])))
	fy = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[70])))
	e = Fn3795(m, aF+763168, 8, fv, c, fw, fx, fy)
	a = m.M
	if e == 0 {
		ad = 0
		ae = k
		af = bq
		ag = a1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = k
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
	if aG == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		a2 = C
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cI + 1
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = fz
aQ:
	fA = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[61])))
	fB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cK == 0 {
		goto aR
	}
	fC = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, a2, cJ)
	a = m.M
	Z = fC
aS:
	if Z != 0 {
		goto aT
	}
	ad = e
	ae = C
	af = 1184
	ag = a1
	goto i
aR:
	fD = m.Env.PyObject_GetAttr(m, a2, cJ)
	a = m.M
	Z = fD
	goto aS
aT:
	fE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	fF = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[66])))
	if aa != 0 {
		goto aU
	}
	cT = C
	cU = Z
aV:
	bu = e
	bv = cT
	bw = 1184
	bx = cU
	goto R
aW:
	cV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cV {
		goto T
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cW
	if cW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
T:
	fI = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[71])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cY == 0 {
		goto aX
	}
	fK = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, br, cX)
	a = m.M
	l = fK
aY:
	if l != 0 {
		goto aZ
	}
	bH = e
	bI = 1186
	goto M
aU:
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL + 1
a0:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[67])))
	a3 = m.Env.PyObject_VectorcallMethod(m, fH, b+64, int32(-2147483645), aa)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	if a3 != 0 {
		goto aW
	}
	cS = 0
	cT = cS
	cU = cS
	goto aV
aX:
	fL = m.Env.PyObject_GetAttr(m, br, cX)
	a = m.M
	l = fL
	goto aY
aZ:
	fM = m.G26
	if l == fM {
		goto X
	}
	fN = m.G14
	if l == fN {
		goto X
	}
	fO = m.G5
	if l != fO {
		goto a1
	}
X:
	fP = m.G26
	c1 = base.B2i32(l == fP)
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto Y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	if c1 != 0 {
		goto a3
	}
	f = e
	g = 0
	goto h
a1:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cZ <= c0 {
		c1 = c0
		goto a2
	}
	ar = e
	as = cZ
	at = d
	au = 0
	av = 1186
	aw = l
	goto e
a3:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		bH = e
		bI = 1188
		goto M
	}
	c4 = 0
	bs = 1188
	c5 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[57])))
	fR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[58])))
	fS = m.Env.PyDict_SetItem(m, n, fQ, fR)
	a = m.M
	if !(c4 <= fS) {
		aj = e
		ak = 0
		al = d
		am = c4
		an = bs
		ao = n
		goto d
	}
	c6 = 0
	c7 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[59])))
	fU = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[68])))
	fV = m.Env.PyDict_SetItem(m, n, fT, fU)
	a = m.M
	if !(c6 <= fV) {
		aj = e
		ak = 0
		al = d
		am = c6
		an = bs
		ao = n
		goto d
	}
	bt = 0
	aH = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[72])))
	fX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[63])))
	fY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[73])))
	N = Fn3795(m, aH+763184, 8, fW, bt, fX, fY, fZ)
	a = m.M
	if N == 0 {
		aj = e
		ak = bt
		al = d
		am = 0
		an = bs
		ao = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = n
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI + 1
	if aI == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c8 {
		a4 = D
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c8 + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = f0
a4:
	f1 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[71])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	da = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if da == 0 {
		goto a5
	}
	f3 = m.T0[da].(func(*base.Module, int32, int32) int32)(m, a4, c9)
	a = m.M
	ab = f3
a6:
	if ab != 0 {
		goto a7
	}
	aj = e
	ak = bt
	al = d
	am = N
	an = 1192
	ao = D
	goto d
a5:
	f4 = m.Env.PyObject_GetAttr(m, a4, c9)
	a = m.M
	ab = f4
	goto a6
a7:
	f5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	f6 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[66])))
	if ac == 0 {
		dj = ab
		dk = D
		goto a8
	}
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = db + 1
a9:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[67])))
	a5 = m.Env.PyObject_VectorcallMethod(m, f8, b+64, int32(-2147483645), ac)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto Z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	if a5 != 0 {
		goto ba
	}
	di = 0
	dj = di
	dk = di
a8:
	O = e
	P = 0
	Q = d
	R = N
	S = 1191
	T = dj
	U = dk
	goto f
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dl {
		f = e
		g = N
		goto h
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm
	if dm != 0 {
		f = e
		g = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	f = e
	g = N
	goto h
aN:
	gc = m.Env.PyObject_GetAttr(m, bz, ds)
	a = m.M
	o = gc
	goto aO
aP:
	gd = m.G26
	if o == gd {
		goto ac
	}
	ge = m.G14
	if o == ge {
		goto ac
	}
	gf = m.G5
	if o != gf {
		goto bb
	}
ac:
	gg = m.G26
	dx = base.B2i32(o == gg)
bc:
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if dx != 0 {
		goto bd
	}
	aq = 0
m:
	dY = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		ax = f
		aR = c
		ay = dY
		az = aq
		aA = d
		aB = g
		goto n
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = dZ + 1
	ax = f
	aR = c
	ay = d0
	az = aq
	aA = d
	aB = g
	goto n
ae:
	d1 = 1196
	d2 = 0
	if bE != 0 {
		r = f
		s = bE
		t = bF
		u = d
		v = g
		w = d1
		x = d2
		goto b
	}
	aL = f
	aM = bF
	aN = d
	aO = g
	aP = d1
	aQ = d2
	goto g
bb:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dw < dv {
		bE = o
		bF = dv
		goto ae
	}
	dx = dw
	goto bc
bd:
	gh = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[74])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if dB == 0 {
		goto be
	}
	gj = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bA, dA)
	a = m.M
	p = gj
bf:
	if p != 0 {
		goto bg
	}
	G = f
	H = c
	I = 0
	J = d
	K = g
	L = du
	goto a
be:
	gk = m.Env.PyObject_GetAttr(m, bA, dA)
	a = m.M
	p = gk
	goto bf
bg:
	gl = m.G26
	if p == gl {
		goto af
	}
	gm = m.G14
	if p == gm {
		goto af
	}
	gn = m.G5
	if p != gn {
		goto bh
	}
af:
	gp = m.G26
	dE = base.B2i32(p == gp)
bi:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto ag
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if dE != 0 {
		goto bj
	}
	aq = 0
	goto m
bh:
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dD < dC {
		bE = p
		bF = dC
		goto ae
	}
	dE = dD
	goto bi
bj:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		G = f
		H = c
		I = 0
		J = d
		K = g
		L = 1198
		goto a
	}
	dH = 0
	bB = 1198
	dI = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[57])))
	gr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[58])))
	gs = m.Env.PyDict_SetItem(m, q, gq, gr)
	a = m.M
	if !(dH <= gs) {
		r = f
		s = q
		t = 0
		u = d
		v = g
		w = bB
		x = dH
		goto b
	}
	ba = 0
	dJ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[59])))
	gu = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[68])))
	gv = m.Env.PyDict_SetItem(m, q, gt, gu)
	a = m.M
	if !(ba <= gv) {
		r = f
		s = q
		t = 0
		u = d
		v = g
		w = bB
		x = ba
		goto b
	}
	aJ = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[75])))
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[63])))
	gy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[64])))
	gz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[76])))
	E = Fn3795(m, aJ+763200, 8, gw, c, gx, gy, gz)
	a = m.M
	if E == 0 {
		r = f
		s = q
		t = 0
		u = d
		v = g
		w = bB
		x = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = q
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	if aK == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		bb = F
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dK + 1
	gA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = gA
bk:
	gB = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[74])))
	gC = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dM == 0 {
		goto bl
	}
	gD = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, bb, dL)
	a = m.M
	ah = gD
bm:
	if ah != 0 {
		goto bn
	}
	r = f
	s = F
	t = E
	u = d
	v = g
	w = 1205
	x = ba
	goto b
bl:
	gE = m.Env.PyObject_GetAttr(m, bb, dL)
	a = m.M
	ah = gE
	goto bm
bn:
	gF = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	gG = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[66])))
	if ai != 0 {
		goto bo
	}
	bC = F
	bD = ah
bp:
	dV = 1205
	if bC == 0 {
		aL = f
		aM = E
		aN = d
		aO = g
		aP = dV
		aQ = bD
		goto g
	}
	r = f
	s = bC
	t = E
	u = d
	v = g
	w = dV
	x = bD
	goto b
bq:
	dW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dW {
		aq = E
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dX
	if dX != 0 {
		aq = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aq = E
	goto m
bo:
	dN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dN + 1
br:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[67])))
	bc = m.Env.PyObject_VectorcallMethod(m, gI, b+64, int32(-2147483645), ai)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		goto ah
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if dR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	if bc != 0 {
		goto bq
	}
	dU = 0
	bC = dU
	bD = dU
	goto bp
}
func Fn4765(m *base.Module, l0 int32) {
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
	if bG != bE+2502 {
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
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
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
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
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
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
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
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
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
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
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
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
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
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
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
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
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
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
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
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
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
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
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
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
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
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
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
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
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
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
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[77])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[77]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+944628+W<<2+3644))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn5161(m *base.Module, l0 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[78]))) = l0
	ab = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[79]))) = ab
	ap = 0
	if ab != 0 {
		goto Q
	}
	c = ap
	d = 1
a:
	gc = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[78])))
	if dr == 0 {
		goto R
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[79])))
	if c^1|base.B2i32(ge == 0) != 0 {
		ao = dr
		goto S
	}
	aT = m.G1
	Fn5172(m, aT+19275, d, aT+1420)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[78])))
	if ds == 0 {
		goto e
	}
	ao = ds
S:
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[78]))) = 0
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[78])))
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
	m.Env.PyErr_SetString(m, dA, dy+101333)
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
	a0 = m.Env.PyImport_AddModuleRef(m, aZ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[80]))) = a0
	if a0 == 0 {
		c = ap
		d = 1
		goto a
	}
	a1 = m.G1
	a2 = m.Env.PyImport_AddModuleRef(m, a1+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[81]))) = a2
	if a2 == 0 {
		c = ap
		d = 1
		goto a
	}
	a3 = 0
	aq = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[78])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[80])))
	dD = m.Env.PyObject_SetAttrString(m, dB, aq+88284, dC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + 19280
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + 57881
	a5 = b + 48
	dF = m.Env.PyOS_snprintf(m, a5, int32(200), as+79303, b+a4)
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
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[82]))) = a8
	if a8 == 0 {
		c = a7
		d = 1
		goto a
	}
	a9 = 0
	ba = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, ba+107136, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[83]))) = bb
	if bb == 0 {
		c = a9
		d = 1
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, bd+107136, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[84]))) = be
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
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+341584+av))))
	D = bg
	ac = dJ | 65280
	w = av + 1
Y:
	if ac&1 == 0 {
		goto Z
	}
	dK = m.G1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+341584+w))))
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
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+341328+ag))))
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
	bj = dM + 341584 + w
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
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+341584+w+2))))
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
	m.Env.PyErr_SetString(m, gb, f9+77807)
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
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[85]))) = br
	if br == 0 {
		goto h
	}
	dU = m.G1
	bs = 10
	bt = m.Env.PyBytes_FromStringAndSize(m, aD+bs, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[86]))) = bt
	if bt == 0 {
		goto h
	}
	dV = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, aD+20, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[87]))) = bu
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
	dX = *(*int32)(unsafe.Add(a, uint32(dW+950692+aE)))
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
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[88]))) = bA
	if bA == 0 {
		c = bx
		d = by
		goto a
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	bB = 1
	S = m.Env.PyTuple_Pack(m, bB, b)
	a = m.M
	if S == 0 {
		goto aj
	}
	bC = m.G1
	bD = Fn5162(m, 0, bC+784160, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[89]))) = bD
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[89])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[89])))
	bG = d5
am:
	bH = m.G1
	bI = 0
	bJ = Fn5162(m, bG, bH+784248, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[90]))) = bJ
	if bJ == bI {
		goto an
	}
	bK = m.G1
	bL = 0
	bM = Fn5162(m, bL, bK+784268, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91]))) = bM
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[92])))
	if ea == 0 {
		goto ap
	}
	aG = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[78])))
	ec = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[93])))
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[94])))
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
	eg = m.Env.PyDict_GetItemString(m, aH, ef+19280)
	a = m.M
	if eg != 0 {
		goto aq
	}
	bN = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[78])))
	ei = m.Env.PyDict_SetItemString(m, aH, bN+19280, eh)
	a = m.M
	if ei < 0 {
		goto c
	}
aq:
	s = m.G1
	aI = m.G9
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97]))) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98]))) = s + 951060
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99]))) = s + 951004
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100]))) = s + 950992
	ej = Fn5163(m)
	a = m.M
	if ej < 0 {
		goto c
	}
	ek = Fn5164(m)
	a = m.M
	if ek < 0 {
		goto c
	}
	el = Fn5165(m)
	a = m.M
	if el < 0 {
		goto c
	}
	em = Fn5166(m)
	a = m.M
	if em < 0 {
		goto c
	}
	en = Fn5167(m)
	a = m.M
	if en < 0 {
		goto c
	}
	eo = Fn5168(m)
	a = m.M
	if eo < 0 {
		goto c
	}
	bO = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	bP = 1
	eq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[102])))
	x = Fn5169(m, eq, b+48, bP)
	a = m.M
	if x == 0 {
		aa = bP
		goto g
	}
	bQ = 1
	er = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[101])))
	E = Fn5170(m, x, bR)
	a = m.M
	if E == 0 {
		o = x
		p = bQ
		goto d
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[79])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	bW = 2
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105])))
	l = Fn5169(m, ex, b+48, bW)
	a = m.M
	if l == 0 {
		aa = bW
		goto g
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[104])))
	aj = 2
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[103])))
	F = Fn5170(m, l, bZ)
	a = m.M
	if F == 0 {
		o = l
		p = aj
		goto d
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[79])))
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
	G = Fn5170(m, l, bY)
	a = m.M
	if G == 0 {
		o = l
		p = aj
		goto d
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[79])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	b7 = 1
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[107])))
	y = Fn5169(m, eF, b+48, b7)
	a = m.M
	if y != 0 {
		goto ar
	}
	c = b7
	d = 3
	goto a
ae:
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(dS+950692+ag+132))) = ai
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[106])))
	H = Fn5170(m, y, b9)
	a = m.M
	if H == 0 {
		o = y
		p = b8
		goto d
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[79])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	cf = 1
	eL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[109])))
	z = Fn5169(m, eL, b+48, cf)
	a = m.M
	if z == 0 {
		c = cf
		d = 4
		goto a
	}
	cg = 4
	eM = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[108])))
	I = Fn5170(m, z, ch)
	a = m.M
	if I == 0 {
		o = z
		p = cg
		goto d
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[79])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	cn = 1
	eR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[111])))
	A = Fn5169(m, eR, b+48, cn)
	a = m.M
	if A == 0 {
		c = cn
		d = 5
		goto a
	}
	co = 5
	eS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[110])))
	J = Fn5170(m, A, cp)
	a = m.M
	if J == 0 {
		o = A
		p = co
		goto d
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[79])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	aK = 1
	eX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[113])))
	B = Fn5169(m, eX, b+48, aK)
	a = m.M
	if B == 0 {
		c = aK
		d = 6
		goto a
	}
	cv = 6
	eY = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[112])))
	K = Fn5170(m, B, cw)
	a = m.M
	if K == 0 {
		o = B
		p = cv
		goto d
	}
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[79])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	n = Fn5169(m, e4, b+48, 2)
	a = m.M
	if n == 0 {
		c = aK
		d = 7
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[115])))
	ak = 7
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[114])))
	L = Fn5170(m, n, cD)
	a = m.M
	if L == 0 {
		o = n
		p = ak
		goto d
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[79])))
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
	N = Fn5170(m, n, cC)
	a = m.M
	if N == 0 {
		o = n
		p = ak
		goto d
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[79])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	T = 1
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[118])))
	C = Fn5169(m, fc, b+48, T)
	a = m.M
	if C == 0 {
		c = T
		d = 8
		goto a
	}
	cL = 8
	fd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[117])))
	O = Fn5170(m, C, cM)
	a = m.M
	if O == 0 {
		o = C
		p = cL
		goto d
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[79])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[119])))
	fi = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[112])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[120])))
	fl = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[110])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[121])))
	fo = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[115])))
	fp = m.Env.PyDict_SetItem(m, i, fn, fo)
	a = m.M
	if fp < aM {
		e = i
		f = al
		g = aM
		goto b
	}
	U = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[122])))
	fr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	fs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	ft = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[124])))
	t = Fn5171(m, U+784112, fq, fr, fs, ft)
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
	fv = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[79])))
	fw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[122])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[119])))
	fz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[112])))
	fA = m.Env.PyDict_SetItem(m, j, fy, fz)
	a = m.M
	if fA < 0 {
		q = am
		r = j
		goto f
	}
	c0 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[120])))
	fC = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[103])))
	fD = m.Env.PyDict_SetItem(m, j, fB, fC)
	a = m.M
	if fD < 0 {
		q = am
		r = j
		goto f
	}
	c1 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[121])))
	fF = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[114])))
	fG = m.Env.PyDict_SetItem(m, j, fE, fF)
	a = m.M
	if fG < 0 {
		q = am
		r = j
		goto f
	}
	W = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[125])))
	fI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[123])))
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[79])))
	fK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[126])))
	u = Fn5171(m, W+784128, fH, fI, fJ, fK)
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
	fM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[79])))
	fN = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[125])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[127])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[108])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[120])))
	fT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[104])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[121])))
	fW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[128])))
	fX = m.Env.PyDict_SetItem(m, k, fV, fW)
	a = m.M
	if fX < aN {
		e = k
		f = an
		g = aN
		goto b
	}
	Y = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	f0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79])))
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[130])))
	v = Fn5171(m, Y+784144, fY, fZ, f0, f1)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[79])))
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[129])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[79])))
	f7 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[131])))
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
	m.Env.PyErr_SetString(m, gj, gh+19275)
	a = m.M
	goto e
T:
	dv = 0
	goto U
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fG = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 82502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 107136
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ag+106516, b)
	a = m.M
g:
	dg = m.G1
	Fn5981(m, dg+82435, 804, dg+1665)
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
	N = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[133])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[134])))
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
	dL = m.G26
	if k == dL {
		goto C
	}
	dM = m.G14
	if k == dM {
		goto C
	}
	dN = m.G5
	if k != dN {
		goto aj
	}
C:
	dO = m.G26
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
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	bh = 806
	dR = m.G34
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	P = Fn5978(m, dS, b+68, -2147483647)
	a = m.M
	if P == bg {
		g = bh
		goto b
	}
	Fn6063(m, P, 0)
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
	Fn5981(m, dd+82435, g, dd+1665)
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
	aY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[136])))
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
	dk = Fn6038(m, l3, l1+l2<<2, b+64, b+60, l2, aq, dj+82502)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 82502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 107136
	dl = m.G16
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, ae+106516, b+32)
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
	dy = m.G25
	if as == dy {
		goto k
	}
	dz = m.G27
	if as != dz {
		goto as
	}
	if i != N {
		goto k
	}
	O = 1
	goto l
as:
	dA = m.G33
	if as != dA {
		goto k
	}
	if i != N {
		goto aq
	}
	O = 1
	goto l
ar:
	dB = m.G26
	if q == dB {
		goto G
	}
	dC = m.G14
	if q == dC {
		goto G
	}
	dD = m.G5
	if q != dD {
		goto at
	}
G:
	dE = m.G26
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
	bl = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[137])))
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
	G = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[138])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[140])))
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
	by = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[137])))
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
	d7 = m.G27
	if d6 != d7 {
		goto aD
	}
	d8 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[137])))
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
	r = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[141])))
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
	ee = m.G25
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
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	bY = 811
	eu = m.G34
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	U = Fn5978(m, ev, b+68, -2147483647)
	a = m.M
	if U == bX {
		g = bY
		goto b
	}
	Fn6063(m, U, 0)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[139])))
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
	ep = Fn6055(m, eo)
	a = m.M
	S = ep
	goto o
aG:
	el = m.G27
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
	eg = m.G26
	if s == eg {
		goto O
	}
	eh = m.G14
	if s == eh {
		goto O
	}
	ei = m.G5
	if s != ei {
		goto aW
	}
O:
	ej = m.G26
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
	b6 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[139])))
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
	x = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[138])))
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cD + 1
a1:
	cE = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[143])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[144])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[137])))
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
	Z = Fn5978(m, Y, cP, cQ)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[137])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[137])))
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
	eN = m.G25
	if V != eN {
		goto be
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = m.G25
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
	eW = m.G27
	if V != eW {
		goto bi
	}
	if e == c {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G27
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
	eP = m.G27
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
	eR = m.G26
	if u == eR {
		goto Y
	}
	eS = m.G14
	if u == eS {
		goto Y
	}
	eT = m.G5
	if u != eT {
		goto br
	}
Y:
	eU = m.G26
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
	e7 = m.G33
	if V != e7 {
		goto bt
	}
	if e == c {
		goto e
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = m.G33
	if e8 != e9 {
		goto h
	}
	fa = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	f = base.B2i32(fa == 0)
	goto a
bj:
	e0 = m.G25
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
	e2 = m.G26
	if v == e2 {
		goto Z
	}
	e3 = m.G14
	if v == e3 {
		goto Z
	}
	e4 = m.G5
	if v != e4 {
		goto bz
	}
Z:
	e5 = m.G26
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
	fb = m.G42
	if V != fb {
		goto bB
	}
	if e == c {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G42
	if cv != fc {
		goto bC
	}
	fd = Fn6072(m, e, c)
	a = m.M
	f = fd
	goto a
bB:
	fg = m.G38
	if V != fg {
		goto h
	}
	if e == c {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G38
	if cw != fh {
		goto bD
	}
	fi = Fn6074(m, e, c)
	a = m.M
	f = fi
	goto a
bC:
	fe = m.G38
	if cv != fe {
		goto h
	}
	ff = Fn6073(m, e, c)
	a = m.M
	f = ff
	goto a
bD:
	fj = m.G42
	if cw != fj {
		goto h
	}
	fk = Fn6075(m, e, c)
	a = m.M
	f = fk
	goto a
bh:
	fl = m.G26
	if w == fl {
		goto aa
	}
	fm = m.G14
	if w == fm {
		goto aa
	}
	fn = m.G5
	if w != fn {
		goto bE
	}
aa:
	fo = m.G26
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
	fv = m.G20
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cG, fw)
	a = m.M
	if fx == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cH = Fn5984(m, aQ)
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
	fE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[140])))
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
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dY, b, a8, dZ, Z, a9, aA, ba, aB, bb, aC, d0, d1, aD, bc, aE int32
	var bd, aa, d2, d3, d4, aF, d5, d6, be, aG, aH, bf, d7, bg, bh, aI int32
	var D, E, d8, d9, ea, eb, bi, F, c, aJ, ec, bj, ed, bk, ee, ef int32
	var G, bl, bm, eg, eh, bn, ei, bo, ej, ek, s, el, bp, bq, t, em int32
	var br, bs, en, eo, bt, d, bu, ep, bv, bw, u, aK, bx, by, aL, eq int32
	var p, aM, er, ab, aN, bz, bA, bB, bC, bD, S, bE, bF, aO, ac, ad int32
	var bG, bH, bI, bJ, bK, bL, aP, bM, bN, ae, es, aQ, v, et, bO, aR int32
	var bP, aS, bQ, eu, w, f, g, ev, bR, ew, bS, ex, ey, H, aT, bT int32
	var bU, ez, bV, eA, aU, eB, T, bW, bX, eC, eD, eE, bY, j, eF, bZ int32
	var eG, b0, eH, eI, i, b1, b2, eJ, b3, eK, b4, eL, eM, k, eN, b5 int32
	var eO, b6, eP, eQ, q, eR, b7, eS, b8, eT, eU, x, aV, eV, eW, I int32
	var U, b9, ca, aW, aX, cb, cc, af, l, ag, y, eX, r, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, J, eY, ct int32
	var eZ, cu, e0, e1, cv, cw, cx, aY, aZ, a0, a1, a2, V, cy, cz, cA int32
	var cB, ah, ai, aj, ak, al, cC, cD, z, A, B, C, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, e2, cO, e3, cP, e4, e5, e6, cQ, e7, e8 int32
	var e9, fa, K, cR, cS, cT, cU, fb, fc, a3, cV, cW, cX, a4, a5, cY int32
	var n, L, o, am, cZ, c0, c1, c2, c3, an, c4, c5, c6, c7, c8, c9 int32
	var N, O, P, Q, fd, da, fe, ff, fg, db, fh, fi, fj, fk, h, dc int32
	var dd, de, df, fl, fm, fn, fo, fp, a6, dg, dh, fq, a7, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, ao, dr, ds, dt, du, dv, dw, dx, dy, fr int32
	var dz, fs, dA, ft, fu, ap, dB, aq, dC, dD, dE, dF, ar, dG, dH, e int32
	var as, dI, dJ, R, at, dK, dL, au, dM, dN, dO, W, av, dP, dQ, aw int32
	var dR, dS, X, ax, fv, fw, fx, ay, dT, dU, az, dV, dW, dX, Y int32
	var fy int64
	_, _ = d4, fx
	dY = m.G0
	b = dY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a8 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	fy = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fy
	if l3 == 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto J
	}
	a9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto K
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 6503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 29060
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aa+106516, b)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dV {
		goto k
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dW
	if dW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dX = m.G1
	Fn6255(m, dX+6471, 1865, dX+2714)
	a = m.M
	Y = 0
h:
	m.G0 = b + 96
	return Y
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dT {
		goto g
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dU
	if dU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 6503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 29060
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ax+106516, b+32)
	a = m.M
	goto f
as:
	X = D + 2
	goto c
at:
	X = D + 3
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	ec = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[147])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bk == aJ {
		goto au
	}
	ee = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	G = ee
av:
	if G != 0 {
		goto aw
	}
	R = 1868
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dK {
		goto l
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dL
	if dL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto m
	}
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto m
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	dO = m.G1
	Fn6255(m, dO+6471, R, dO+2714)
	a = m.M
	W = 0
ax:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		Y = W
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		Y = W
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		Y = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Y = W
	goto h
L:
	be = (2 - l2) & 3
	if be == 0 {
		aI = l2
		goto ay
	}
	aG = l2
	aH = b + 56 + l2<<2
	bf = be
az:
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if d7 == 0 {
		X = aG
		goto c
	}
	bg = aG + 1
	bh = bf + -1
	if bh != 0 {
		aG = bg
		aH = aH + 4
		bf = bh
		goto az
	}
	aI = bg
ay:
	if uint32(l2+1) < 3 {
		goto i
	}
	D = aI
	E = b + 56 + aI<<2
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d8 == 0 {
		X = D
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d9 != 0 {
		goto aB
	}
	X = D + 1
	goto c
ap:
	aF = 0
	d5 = m.G1
	d6 = Fn6687(m, l3, a9, b+64, aF, b+56, l2, Z, d5+6503, aF)
	a = m.M
	if d6 < aF {
		goto f
	}
	goto L
J:
	if l2 != 2 {
		goto ar
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto i
K:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = 0
	d0 = m.G1
	d1 = Fn6687(m, l3, a9, b+64, aC, b+56, l2, Z, d0+6503, aC)
	a = m.M
	if d1 < aC {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto L
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto K
aB:
	ea = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ea == 0 {
		goto as
	}
	eb = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if eb == 0 {
		goto at
	}
	bi = D + 4
	if bi != 2 {
		D = bi
		E = E + 16
		goto aA
	}
	goto i
au:
	ef = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	G = ef
	goto av
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eg = m.G5
	if G != eg {
		goto b
	}
	eh = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[148])))
	ei = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bo == 0 {
		goto aG
	}
	ej = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, F, bn)
	a = m.M
	s = ej
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		goto aI
	}
	R = 1869
	goto d
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		R = e
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		R = e
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dJ
	if dJ != 0 {
		R = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	R = e
	goto d
j:
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = w
	if aq == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ar = 1869
	if f == 0 {
		e = ar
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		e = ar
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		e = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = ar
	goto a
b:
	fr = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[147])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if dA == 0 {
		goto aJ
	}
	ft = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	ap = ft
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	if ap != 0 {
		W = ap
		goto ax
	}
	e = 1876
	goto a
aG:
	ek = m.Env.PyObject_GetAttr(m, F, bn)
	a = m.M
	s = ek
	goto aH
aI:
	el = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[149])))
	t = m.Env.X_PyType_Lookup(m, bp, bq)
	a = m.M
	if t == 0 {
		goto aL
	}
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(em)+136))
	if br != 0 {
		goto aM
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = t
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
	d = t
N:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	ep = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[150])))
	u = m.Env.X_PyType_Lookup(m, bv, bw)
	a = m.M
	if u == bu {
		goto aN
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)+136))
	if bx != 0 {
		goto aO
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		p = u
		aM = aK
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = by + 1
	p = u
	aM = aK
O:
	er = m.G32
	if aM == er {
		goto aP
	}
	bD = 0
	S = p
	bE = b + 68
	bF = -2147483648
aQ:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ac = Fn6235(m, S, bE, bF, aO)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == aO {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if ac == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aQ = es
aR:
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if v == 0 {
		goto aS
	}
	et = m.G5
	if v != et {
		goto aT
	}
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bO != 0 {
		aQ = bO
		goto aR
	}
	aR = 0
	w = aR
	f = aR
	g = aR
aU:
	ev = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[147])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bS == 0 {
		goto aV
	}
	ex = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	H = ex
aW:
	if H != 0 {
		goto aX
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	n = aT
	L = 1870
	o = aT
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am == 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto s
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	if o == c1 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	if n == c6 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	c9 = m.G1
	Fn6255(m, c9+6471, L, c9+2714)
	a = m.M
	Fn6697(m, ae, b+92, b+88, b+84)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if Q == 0 {
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fd)+64))
	if da != 0 {
		goto aY
	}
	fe = m.Env.PyObject_Call(m, d, Q, int32(0))
	a = m.M
	h = fe
S:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto T
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto U
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	if h == 0 {
		goto j
	}
	fl = m.G26
	if h == fl {
		goto V
	}
	fm = m.G14
	if h == fm {
		goto V
	}
	fn = m.G5
	if h != fn {
		goto aZ
	}
V:
	fo = m.G26
	a6 = base.B2i32(h == fo)
a0:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if a6 < 0 {
		goto j
	}
	if a6 != 0 {
		goto a1
	}
	fq = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6286(m, fq, N, O, P)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
aM:
	bt = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, t, s, bp)
	a = m.M
	if bt != 0 {
		d = bt
		goto N
	}
	e = 1869
	goto a
aL:
	en = m.G4
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetObject(m, eo, bq)
	a = m.M
	e = 1869
	goto a
X:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto b
w:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	n = a4
	L = a5
	o = cY
	goto e
Y:
	a4 = 0
	a5 = cX
	goto w
Z:
	cX = 1871
	goto Y
r:
	a3 = 1869
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		e = a3
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		e = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = a3
	goto a
aN:
	fb = m.G4
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	m.Env.PyErr_SetObject(m, fc, bw)
	a = m.M
	goto r
aO:
	aL = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, u, s, bv)
	a = m.M
	if aL == 0 {
		goto r
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	p = aL
	aM = eq
	goto O
aP:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz + 1
a2:
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA + 1
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto aa
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	bD = ab
	S = aN
	bE = b + 64
	bF = 1
	goto aQ
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bP + 1
a4:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ + 1
a5:
	eu = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	f = eu
	g = aS
	goto aU
aV:
	ey = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	H = ey
	goto aW
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto ab
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ez = m.G5
	if H != ez {
		goto ac
	}
	bV = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[151])))
	aU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[152])))
	eB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aU, eB)
	a = m.M
	if T == 0 {
		goto a6
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		j = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
	j = T
ad:
	eF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[153])))
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b0 == 0 {
		goto a7
	}
	eH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	i = eH
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	if i != 0 {
		goto a9
	}
	a4 = j
	a5 = 1871
	goto w
ac:
	if g == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if w == 0 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	e2 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[154])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(e3)+64))
	if cP != 0 {
		goto ba
	}
	e4 = m.Env.PyObject_Call(m, d, cO, int32(0))
	a = m.M
	K = e4
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if K != 0 {
		goto bb
	}
	e = 1869
	goto a
a6:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto bc
	}
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bX, eD)
	a = m.M
	if eE == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	bY = Fn6258(m, aU)
	a = m.M
	if bY == 0 {
		goto Z
	}
	j = bY
	goto ad
a7:
	eI = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	i = eI
	goto a8
a9:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto ag
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	eJ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[155])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b4 == 0 {
		goto bd
	}
	eL = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	k = eL
be:
	if k != 0 {
		goto bf
	}
	cX = 1872
	goto Y
bd:
	eM = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	k = eM
	goto be
bf:
	eN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[156])))
	eO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b6 == 0 {
		goto bg
	}
	eP = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, F, b5)
	a = m.M
	q = eP
bh:
	if q != 0 {
		goto bi
	}
	a4 = k
	a5 = 1873
	goto w
bg:
	eQ = m.Env.PyObject_GetAttr(m, F, b5)
	a = m.M
	q = eQ
	goto bh
bi:
	eR = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[157])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b8 == 0 {
		goto bj
	}
	eT = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	x = eT
bk:
	if x != 0 {
		goto bl
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	ah = aV
	ai = k
	aj = 1874
	ak = q
	al = aV
bm:
	cC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cC {
		z = ah
		A = ai
		B = aj
		C = al
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cD
	if cD != 0 {
		z = ah
		A = ai
		B = aj
		C = al
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = ah
	A = ai
	B = aj
	C = al
A:
	if z == 0 {
		n = A
		L = B
		o = C
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cE {
		n = A
		L = B
		o = C
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cF
	if cF != 0 {
		n = A
		L = B
		o = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
	L = B
	o = C
	goto e
bj:
	eU = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	x = eU
	goto bk
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ac
bl:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eW = m.G32
	if eV == eW {
		goto bo
	}
	af = b + 64 | 4
	l = 0
	ag = -2147483648
	y = i
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	eX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	if r == 0 {
		aZ = x
		a0 = k
		a1 = q
		a2 = l
		V = 0
		goto bp
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cd + 1
bq:
	ce = m.Env.PyObject_Vectorcall(m, y, af, ag, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	if l == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto aj
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto ak
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto al
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cq {
		goto am
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	if cr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ce == cs {
		cx = cp
		goto br
	}
	eY = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[147])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if cu == 0 {
		goto bs
	}
	e0 = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, c, ct, J)
	a = m.M
	cv = e0
bt:
	cw = 0
	if cw <= cv {
		goto bn
	}
	cx = cw
br:
	aY = 0
	aZ = cx
	a0 = aY
	a1 = aY
	a2 = aY
	V = J
bp:
	if V == 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	cB = 1871
	if a1 == cA {
		z = aZ
		A = a0
		B = cB
		C = a2
		goto A
	}
	ah = aZ
	ai = a0
	aj = cB
	ak = a1
	al = a2
	goto bm
bo:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9 + 1
bu:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ca + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	aW = 1
	aX = b + 64
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		af = aX
		l = U
		ag = aW
		y = I
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		af = aX
		l = U
		ag = aW
		y = I
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	af = aX
	l = U
	ag = aW
	y = I
	goto B
bs:
	e1 = m.Env.PyObject_SetAttr(m, c, ct, J)
	a = m.M
	cv = e1
	goto bt
ba:
	e5 = m.G1
	e6 = m.Env.Py_EnterRecursiveCall(m, e5+14034)
	a = m.M
	if e6 != 0 {
		goto an
	}
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cQ != 0 {
		K = cQ
		goto ae
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 != 0 {
		goto an
	}
	e8 = m.G1
	e9 = m.G24
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	m.Env.PyErr_SetString(m, fa, e8+53068)
	a = m.M
an:
	K = 0
	goto ae
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto b
	}
	dy = K
	goto X
aY:
	ff = m.G1
	fg = m.Env.Py_EnterRecursiveCall(m, ff+14034)
	a = m.M
	if fg != 0 {
		goto ao
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		h = db
		goto S
	}
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh != 0 {
		goto ao
	}
	fi = m.G1
	fj = m.G24
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, fk, fi+53068)
	a = m.M
ao:
	h = 0
	goto S
aZ:
	fp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	a6 = fp
	goto a0
a1:
	if N == 0 {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	if O == dk {
		goto F
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	if P == dn {
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto G
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = w
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dr
	if ao == dr {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if f == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dw {
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto b
	}
	dy = f
	goto X
aJ:
	fu = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	ap = fu
	goto aK
}
func Fn6897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, ep, b, c, eq, er, bu, bv, es, et, eu, ev, aR, C, ew, bw int32
	var aS, bx, aT, by, ex, h, i, j, bz, ey, aU, ez, ae, bA, bB, eA int32
	var eB, eC, aV, d, eD, bC, aW, eE, bD, eF, eG, D, eH, eI, O, af int32
	var bE, bF, aX, aY, bG, bH, E, aw, s, ax, eJ, bI, P, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, eK, ay, bT, bU, aZ, a0, a1, bV, bW int32
	var a2, a3, Q, R, bX, az, bY, bZ, b0, b1, b2, b3, b4, aA, b5, b6 int32
	var b7, b8, a4, a5, a6, ag, t, u, b9, aB, ca, cb, cc, cd, eL, F int32
	var v, eM, ce, eN, eO, eP, eQ, eR, a7, cf, cg, a8, eS, ch, a9, ci int32
	var eT, eU, ba, aC, eV, bb, eW, ah, cj, ck, eX, eY, eZ, cl, k, e0 int32
	var e1, bc, bd, cm, cn, co, cp, G, S, cq, cr, cs, e2, H, ct, ai int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, aj, e3, be, cD, cE, e4, cF int32
	var I, w, e5, cG, e6, e7, e8, e9, fa, bf, cH, cI, bg, fb, cJ, bh int32
	var cK, fc, fd, bi, cL, T, cM, fe, cN, ff, cO, fg, fh, l, aD, cP int32
	var fi, bj, fj, ak, cQ, cR, fk, fl, fm, cS, n, fn, cT, fo, cU, fp int32
	var fq, J, cV, cW, cX, cY, cZ, c0, c1, c2, al, fr, fs, x, c3, ft int32
	var fu, bk, bl, c4, c5, c6, c7, aE, U, c8, c9, da, fv, K, db, am int32
	var dc, dd, de, df, dg, dh, di, an, fw, dj, dk, aF, fx, ao, ap, dl int32
	var dm, fy, fz, fA, bm, V, fB, y, fC, fD, bn, bo, dn, do, dp, dq int32
	var W, aG, dr, ds, dt, fE, L, du, aq, dv, dw, dx, dy, ar, fF, dz int32
	var dA, dB, z, A, as, B, X, aH, dC, dD, dE, dF, dG, dH, dI, o int32
	var bp, fG, dJ, dK, bq, dL, at, dM, br, dN, au, dO, av, bs, dP, dQ int32
	var dR, dS, aI, dT, dU, dV, dW, dX, dY, Y, aJ, aK, fH, fI, aL, dZ int32
	var d0, d1, d2, d3, d4, aM, e, f, g, N, Z, aa, ab, d5, aN, d6 int32
	var d7, d8, d9, ea, eb, ac, p, q, ad, aO, ec, ed, aP, ee, ef, aQ int32
	var eg, eh, ei, ej, ek, el, fJ, em, bt, fK, en, eo int32
	_ = fI
	r = 0
	ep = m.G0
	b = ep - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eq {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		en = b
		eo = r
	}
ar:
	m.G0 = en + 48
	return eo
N:
	fK = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	en = bt
	eo = fK
	goto ar
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	bt = b
	goto N
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO == 0 {
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ec {
		goto k
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ed
	if ed != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aP == 0 {
		goto l
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ee {
		goto l
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef
	if ef != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ == 0 {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eg {
		goto m
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eh
	if eh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ei {
		goto n
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	if ej != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ek {
		goto o
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = el
	if el != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if fJ == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	em = m.G1
	Fn6255(m, em+56715, ad, em+2714)
	a = m.M
	goto b
d:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aB == b9 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eL = m.G70
	if cd == cc {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	v = *(*int32)(unsafe.Add(a, uint32(eL)))
	if F == v {
		goto q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eM)+84))
	if ce&67108864 == 0 {
		goto as
	}
	eN = Fn6732(m, F, v)
	a = m.M
	ba = eN
O:
	if ba == 0 {
		goto r
	}
q:
	aC = m.G1
	Fn6255(m, aC+56678, 2352, aC+2714)
	a = m.M
	Fn6697(m, l1, b+40, b+36, b+32)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[151])))
	bb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[159])))
	eW = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eV, bb, eW)
	a = m.M
	if ah == 0 {
		goto at
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		k = ah
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj + 1
	k = ah
P:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G32
	if e0 == e1 {
		goto au
	}
	G = 0
	S = k
	cq = -2147483648
	cr = b + 12
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	cs = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e2
	H = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[161])))
	if H == 0 {
		cB = G
		cC = S
		goto aw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
ax:
	ai = m.Env.PyObject_Vectorcall(m, S, cr, cq, H)
	a = m.M
	if G == 0 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto s
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	if ai != 0 {
		goto ay
	}
	cA = 0
	cB = cA
	cC = cA
aw:
	N = l1
	Z = cB
	aa = cC
	ab = 2354
S:
	d5 = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = ag
	if aN == 0 {
		goto t
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		goto t
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if u == 0 {
		ac = N
		p = Z
		q = aa
		ad = ab
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		ac = N
		p = Z
		q = aa
		ad = ab
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		ac = N
		p = Z
		q = aa
		ad = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ac = N
	p = Z
	q = aa
	ad = ab
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ag = a4
	t = a5
	u = a6
	goto d
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		ag = h
		t = i
		u = j
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		ag = h
		t = i
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = h
	t = i
	u = j
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ag = h
	t = i
	u = j
	goto d
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b5 {
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b6
	if b6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto f
w:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	az = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = a3
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	if az == bY {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	if Q == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if R == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bV
	if l2 == bV {
		a4 = aZ
		a5 = a0
		a6 = a1
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		a2 = l2
		a3 = aZ
		Q = a0
		R = a1
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
	a2 = l2
	a3 = aZ
	Q = a0
	R = a1
	goto w
ap:
	er = m.G5
	if l2 == er {
		goto aB
	}
	bu = 0
	bv = 2350
	if l2 != 0 {
		goto aC
	}
	ac = l1
	p = 0
	q = bu
	ad = bv
	goto c
aB:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = ev
aD:
	C = *(*int32)(unsafe.Add(a, uint32(aR)))
	if C == 0 {
		goto aE
	}
	ew = m.G5
	if C != ew {
		goto aF
	}
aE:
	bw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bw != 0 {
		aR = bw
		goto aD
	}
	aS = 0
	h = aS
	i = aS
	j = aS
aG:
	bz = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[151])))
	aU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[162])))
	ez = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aU, ez)
	a = m.M
	if ae == 0 {
		goto aH
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bA + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	d = ae
aJ:
	eD = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[163])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bD == 0 {
		goto aK
	}
	eF = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, aW, bC)
	a = m.M
	D = eF
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	if D == 0 {
		goto az
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = m.G32
	if eH == eI {
		goto aM
	}
	E = d
	aw = b + 12
	s = 0
	ax = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	bI = 0
	P = Fn6235(m, E, aw, ax, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	if s == bI {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto A
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	if P == bP {
		goto aA
	}
	bQ = Fn6701(m, l0, P, b+44)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	if bQ == 1 {
		goto aN
	}
	if bQ != 0 {
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = eK
	a3 = h
	Q = i
	R = j
	goto w
aC:
	es = m.G1
	et = m.G16
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetString(m, eu, es+68209)
	a = m.M
	ac = l1
	p = 0
	q = bu
	ad = bv
	goto c
aF:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bx + 1
aO:
	aT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = by + 1
aP:
	ex = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	h = C
	i = aT
	j = ex
	goto aG
aH:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto W
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bB, eB)
	a = m.M
	if eC != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a4 = h
	a5 = i
	a6 = j
	goto v
W:
	aV = Fn6258(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	if aV == 0 {
		a4 = h
		a5 = i
		a6 = j
		goto v
	}
	d = aV
	goto aJ
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aK:
	eG = m.Env.PyObject_GetAttr(m, aW, bC)
	a = m.M
	D = eG
	goto aL
aM:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bE {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bE + 1
aR:
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	aX = 3
	aY = b + 8
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		E = O
		aw = aY
		s = af
		ax = aX
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		E = O
		aw = aY
		s = af
		ax = aX
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = O
	aw = aY
	s = af
	ax = aX
	goto z
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bT {
		goto B
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU
	if bU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bt = b
	goto N
a:
	N = e
	Z = 0
	aa = f
	ab = g
	goto S
X:
	e = l1
	f = 0
	g = 2354
	goto a
g:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if A == aH {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if z == 0 {
		goto E
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto E
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dI = *(*int32)(unsafe.Add(a, uint32(X)+92))
	o = *(*int32)(unsafe.Add(a, uint32(dI)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(dI))) = bp
	if o == bp {
		goto aT
	}
	fG = m.G5
	if o != fG {
		goto aU
	}
aT:
	if o == 0 {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	dN = 0
	au = dN
	dO = bp
	av = dN
aV:
	Fn6697(m, X, b+28, b+24, b+20)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Y:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(X)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dO
	if aI == dR {
		goto G
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if av == 0 {
		goto H
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto H
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	if au == 0 {
		goto I
	}
	dX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dX {
		goto I
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aK == 0 {
		goto Z
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if fH == Y {
		goto Z
	}
	fI = m.Env.PyException_SetTraceback(m, aK, Y)
	a = m.M
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(X)+88))
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = aK
	if aL == 0 {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if aJ == 0 {
		goto K
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	if Y == 0 {
		goto L
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d3 {
		goto L
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d4
	if d4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	e = X
	f = aM
	g = as
	goto a
aa:
	dB = 0
	z = l
	A = dB
	as = aD
	B = dB
	goto g
e:
	dm = 0
	fy = m.G34
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn6734(m, l1, fz)
	a = m.M
	if fA != 0 {
		goto aW
	}
	e = l1
	f = dm
	g = 2352
	goto a
r:
	e4 = m.G71
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cF == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e4)))
	if I == w {
		goto M
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(e5)+84))
	if cG&67108864 == 0 {
		goto aX
	}
	e6 = Fn6732(m, I, w)
	a = m.M
	bi = e6
ab:
	if bi == 0 {
		goto e
	}
M:
	cL = m.G1
	Fn6255(m, cL+56678, 2352, cL+2714)
	a = m.M
	Fn6697(m, l1, b+32, b+36, b+40)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cM + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	fe = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[164])))
	ff = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cO == 0 {
		goto aZ
	}
	fg = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, T, cN)
	a = m.M
	l = fg
a0:
	aD = 2356
	if l == 0 {
		c3 = aD
		goto ac
	}
	cP = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[151])))
	bj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[164])))
	fj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fi, bj, fj)
	a = m.M
	if ak == 0 {
		goto a1
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		n = ak
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ + 1
	n = ak
ad:
	fn = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[165])))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cU == 0 {
		goto a2
	}
	fp = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, n, cT)
	a = m.M
	J = fp
a3:
	if J != 0 {
		goto a4
	}
	z = l
	A = n
	as = aD
	B = 0
	goto g
as:
	eO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+84))
	if -1 < eP {
		goto i
	}
	if -1 < ce {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if eQ&1073741824 == 0 {
		goto i
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if eR&64 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if a7 == 0 {
		goto a5
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if cf < 1 {
		goto r
	}
	cg = cf
	a8 = a7 + 16
a6:
	eS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eS == v {
		goto q
	}
	ch = cg + -1
	if ch == 0 {
		goto r
	}
	cg = ch
	a8 = a8 + 4
	goto a6
i:
	eU = m.Env.PyErr_GivenExceptionMatches(m, F, v)
	a = m.M
	ba = eU
	goto O
a5:
	a9 = F
a7:
	if a9 == 0 {
		goto a8
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if ci != v {
		a9 = ci
		goto a7
	}
	goto q
a8:
	eT = m.G23
	ba = base.B2i32(v == eT)
	goto O
at:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto a9
	}
	eX = m.G20
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, ck, eY)
	a = m.M
	if eZ == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cl = Fn6258(m, bb)
	a = m.M
	if cl == 0 {
		goto X
	}
	k = cl
	goto P
au:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cm + 1
ba:
	cn = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cn + 1
bb:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	G = bd
	S = bc
	cq = 1
	cr = b + 8
	goto av
ay:
	aj = 0
	e3 = m.G5
	Fn6291(m, ai, aj, aj, e3)
	a = m.M
	be = 2354
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cD {
		e = l1
		f = aj
		g = be
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE
	if cE != 0 {
		e = l1
		f = aj
		g = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = l1
	f = aj
	g = be
	goto a
aX:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+84))
	if -1 < e8 {
		goto j
	}
	if -1 < cG {
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if e9&1073741824 == 0 {
		goto j
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if fa&64 == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bf == 0 {
		goto bc
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if cH < 1 {
		goto e
	}
	cI = cH
	bg = bf + 16
bd:
	fb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fb == w {
		goto M
	}
	cJ = cI + -1
	if cJ == 0 {
		goto e
	}
	cI = cJ
	bg = bg + 4
	goto bd
j:
	fd = m.Env.PyErr_GivenExceptionMatches(m, I, w)
	a = m.M
	bi = fd
	goto ab
bc:
	bh = I
be:
	if bh == 0 {
		goto bf
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if cK != w {
		bh = cK
		goto be
	}
	goto M
bf:
	fc = m.G23
	bi = base.B2i32(w == fc)
	goto ab
aZ:
	fh = m.Env.PyObject_GetAttr(m, T, cN)
	a = m.M
	l = fh
	goto a0
h:
	dl = 0
	z = dl
	A = dl
	as = ao
	B = ap
	goto g
bg:
	aF = 0
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn6291(m, fx, aF, aF, aF)
	a = m.M
	ao = 2358
	ap = aF
	goto h
bh:
	ft = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fu = m.G32
	if ft == fu {
		goto bi
	}
	aE = 0
	U = x
	c8 = -2147483648
	c9 = b + 12
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	da = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fv
	K = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[161])))
	if K == 0 {
		dh = aE
		di = U
		goto bk
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = db + 1
bl:
	am = m.Env.PyObject_Vectorcall(m, U, c9, c8, K)
	a = m.M
	Fn6160(m, aE)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dc {
		goto af
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dd
	if dd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	if am != 0 {
		goto bm
	}
	dg = 0
	dh = dg
	di = dg
bk:
	z = dh
	A = di
	as = al
	B = 0
	goto g
ac:
	ao = c3
	ap = 0
	goto h
a1:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bn
	}
	fk = m.G20
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cR, fl)
	a = m.M
	if fm == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cS = Fn6258(m, bj)
	a = m.M
	if cS == 0 {
		goto aa
	}
	n = cS
	goto ad
a2:
	fq = m.Env.PyObject_GetAttr(m, n, cT)
	a = m.M
	J = fq
	goto a3
a4:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto ah
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	cX = 0
	cY = Fn6847(m, l, J)
	a = m.M
	if cY < cX {
		z = l
		A = cX
		as = aD
		B = J
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto ai
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	if cY == 0 {
		goto bg
	}
	al = 2357
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[159])))
	x = Fn6228(m, fs)
	a = m.M
	if x != 0 {
		goto bh
	}
	c3 = al
	goto ac
bi:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c4 + 1
bo:
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c5 + 1
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	aE = bl
	U = bk
	c8 = 1
	c9 = b + 8
	goto bj
bm:
	an = 0
	fw = m.G5
	Fn6291(m, am, an, an, fw)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		ao = al
		ap = an
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		ao = al
		ap = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ao = al
	ap = an
	goto h
aW:
	bm = m.G1
	Fn6255(m, bm+56678, 2352, bm+2714)
	a = m.M
	Fn6697(m, l1, b+40, b+36, b+32)
	a = m.M
	V = 2360
	fB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[159])))
	y = Fn6228(m, fB)
	a = m.M
	if y == 0 {
		e = l1
		f = dm
		g = V
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fD = m.G32
	if fC == fD {
		goto bq
	}
	W = y
	aG = 0
	dr = -2147483648
	ds = b + 12
br:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	dt = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	L = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[161])))
	if L == 0 {
		N = l1
		Z = W
		aa = aG
		ab = V
		goto S
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < du {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = du + 1
bs:
	aq = m.Env.PyObject_Vectorcall(m, W, ds, dr, L)
	a = m.M
	Fn6160(m, aG)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	dx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	if aq != 0 {
		goto bt
	}
	e = l1
	f = 0
	g = V
	goto a
bq:
	bn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dn + 1
bu:
	do = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = do + 1
bv:
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	W = bn
	aG = bo
	dr = 1
	ds = b + 8
	goto br
bt:
	ar = 0
	fF = m.G5
	Fn6291(m, aq, ar, ar, fF)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		e = l1
		f = ar
		g = V
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		e = l1
		f = ar
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = l1
	f = ar
	g = V
	goto a
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dL {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dL + 1
bw:
	at = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if at != 0 {
		goto bx
	}
	br = 0
ao:
	au = br
	dO = o
	av = bq
	goto aV
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		br = at
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dM + 1
	br = at
	goto ao
}
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, el, b, bR, aB, bS, a7, bT, a8, bU, a9, bV, ba, em, en, bb int32
	var bW, bc, bX, bd, bY, aC, eo, ep, eq, be, er, es, bZ, b0, bf, bg int32
	var et, bh, bi, Q, R, eu, ev, ew, ex, b1, b2, i, z, b3, ey, ez int32
	var b4, eA, eB, eC, g, eD, W, eE, eF, bj, eG, eH, eI, b5, n, eJ int32
	var eK, eL, eM, eN, bk, b6, b7, b8, eO, X, b9, ca, cb, eP, bl, eQ int32
	var Y, cc, cd, eR, eS, eT, ce, o, eU, cf, eV, cg, eW, eX, Z, ch int32
	var ci, bm, aa, aD, bn, cj, ck, eY, bo, eZ, ab, cl, cm, e0, e1, e2 int32
	var cn, p, e3, e4, bp, bq, co, cp, cq, cr, ac, cs, S, ct, cu, ad int32
	var cv, cw, cx, cy, e5, e6, h, cz, cA, cB, cC, e7, cD, e8, br, e9 int32
	var ae, cE, cF, fa, fb, fc, fd, fe, cG, q, ff, cH, fg, cI, fh, fi int32
	var af, fj, bs, cJ, cK, fk, cL, cM, bt, bu, fl, aE, cN, fm, c, cO int32
	var fn, bv, fo, ag, cP, cQ, fp, fq, fr, cR, e, aF, cS, f, cT, cU int32
	var fs, bw, ft, ah, cV, cW, fu, fv, fw, cX, A, bx, fx, cY, cZ, c0 int32
	var fy, by, fz, ai, c1, c2, fA, fB, fC, c3, r, c4, fD, bz, fE, aj int32
	var c5, c6, fF, fG, fH, c7, s, fI, fJ, bA, bB, c8, c9, da, db, ak int32
	var dc, T, dd, de, U, df, dg, dh, di, fK, dj, dk, dl, dm, dn, fL int32
	var do, dp, dq, dr, ds, fM, fN, dt, fO, fP, fQ, y, fR, du, fS, dv int32
	var fT, fU, B, dw, dx, dy, dz, dA, dB, dC, dD, fV, fW, d, fX, dE int32
	var fY, dF, fZ, f0, aG, dG, dH, aH, dI, f1, dJ, f2, dK, f3, f4, aI int32
	var dL, dM, aJ, dN, dO, bC, bD, bE, aK, dP, aL, t, u, v, w, x int32
	var dQ, aM, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, dR, V, al, am int32
	var an, ao, ap, aq, ar, dS, dT, C, D, E, F, G, H, I, dU, dV int32
	var as, at, au, av, aw, ax, aN, aO, aP, aQ, aR, aS, dW, dX, J, K int32
	var L, N, O, dY, dZ, d0, d1, bP, d2, j, k, l, d3, aT, aU, aV int32
	var aW, aX, aY, d4, d5, aZ, P, d6, d7, ay, a0, d8, d9, a1, ea, eb int32
	var a2, ec, ed, az, a3, f5, f6, f7, a4, ee, ef, a5, eg, eh, a6, ei int32
	var ej, ek, aA int32
	var f8, f9 int64
	_, _ = eq, f7
	bQ = 0
	el = m.G0
	b = el - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bR = m.G1
	f8 = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f9
	if l3 == bQ {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto d
	}
	if aB == 0 {
		goto y
	}
	bS = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 56858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 29060
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, aC+106516, b)
	a = m.M
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 == 0 {
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eg {
		goto k
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eh
	if eh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a6 == 0 {
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ei {
		goto l
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ej
	if ej != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	ek = m.G1
	Fn6255(m, ek+56827, 2445, ek+2714)
	a = m.M
	aA = 0
f:
	m.G0 = b + 96
	return aA
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a4 == 0 {
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ee {
		goto e
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ef
	if ef != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 56858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 29060
	f5 = m.G16
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, a3+106516, b+32)
	a = m.M
	goto d
as:
	az = R + 2
	goto c
at:
	az = R + 3
	goto c
au:
	az = l2 + bg
	goto c
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ey = m.G9
	ez = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[169])))
	if b3 == ey {
		goto av
	}
	eA = m.G10
	if b3 != eA {
		goto aw
	}
av:
	eB = Fn6799(m, z, b4)
	a = m.M
	g = eB
ax:
	if g != 0 {
		goto ay
	}
	bP = 2446
B:
	d2 = 0
	j = d2
	k = bP
	l = d2
a:
	d3 = m.G1
	Fn6255(m, d3+56827, k, d3+2714)
	a = m.M
	aT = j
	aU = 0
	aV = l
C:
	if aT == 0 {
		aZ = aU
		P = aV
		goto m
	}
	aW = aT
	aX = aU
	aY = aV
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d4 {
		aZ = aX
		P = aY
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d5
	if d5 != 0 {
		aZ = aX
		P = aY
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aZ = aX
	P = aY
m:
	if P == 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	ay = aZ
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d8 {
		goto o
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d9
	if d9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a1 == 0 {
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ea {
		goto p
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eb
	if eb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a2 == 0 {
		aA = ay
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ec {
		aA = ay
		goto f
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ed
	if ed != 0 {
		aA = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	aA = ay
	goto f
D:
	bZ = 3
	b0 = l2 & bZ
	if b0 == bZ {
		bi = l2
		goto aB
	}
	bf = b + 80 + l2<<2
	bg = 0
aC:
	et = *(*int32)(unsafe.Add(a, uint32(bf)))
	if et == 0 {
		goto au
	}
	bh = bg + 1
	if b0^bh != 3 {
		bf = bf + 4
		bg = bh
		goto aC
	}
	bi = l2 + bh
aB:
	if uint32(l2) < 3 {
		goto g
	}
	Q = b + 80 + bi<<2
	R = bi
aD:
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eu == 0 {
		az = R
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if ev != 0 {
		goto aE
	}
	az = R + 1
	goto c
ap:
	be = 0
	er = m.G1
	es = Fn6687(m, l3, bS, b+64, be, b+80, l2, aB, er+56858, be)
	a = m.M
	if es < be {
		goto d
	}
	goto D
y:
	if l2 != 3 {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bW + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bX + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	goto g
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = 0
	em = m.G1
	en = Fn6687(m, l3, bS, b+64, ba, b+80, l2, aB, em+56858, ba)
	a = m.M
	if en < ba {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto D
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	goto z
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	goto A
aE:
	ew = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if ew == 0 {
		goto as
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if ex == 0 {
		goto at
	}
	b1 = R + 4
	if b1 != 3 {
		Q = Q + 16
		R = b1
		goto aD
	}
	goto g
aw:
	eC = m.Env.PyObject_GetItem(m, z, b4)
	a = m.M
	g = eC
	goto ax
ay:
	eD = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[170])))
	eE = m.G5
	if W != eE {
		goto aL
	}
	eF = m.G5
	if g != eF {
		goto h
	}
	X = 0
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if X == 0 {
		goto aM
	}
	cb = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[151])))
	bl = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[171])))
	eQ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eP, bl, eQ)
	a = m.M
	if Y == 0 {
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		o = Y
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cc + 1
	o = Y
F:
	eU = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[172])))
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cg == 0 {
		goto aO
	}
	eW = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, o, cf)
	a = m.M
	Z = eW
aP:
	if Z != 0 {
		goto aQ
	}
	bF = o
	bG = 0
	bH = 2447
G:
	bI = 0
	bJ = bF
	bK = bI
	bL = bG
	bM = bH
	bN = bI
	bO = bI
H:
	dR = 0
	V = bJ
	al = bK
	am = dR
	an = bL
	ao = bM
	ap = bN
	aq = bO
	ar = dR
q:
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dS {
		goto I
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dT
	if dT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if al == 0 {
		as = am
		at = an
		au = ao
		av = ap
		aw = aq
		ax = ar
		goto r
	}
	C = al
	D = am
	E = an
	F = ao
	G = ap
	H = aq
	I = ar
j:
	dU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dU {
		as = D
		at = E
		au = F
		av = G
		aw = H
		ax = I
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dV
	if dV != 0 {
		as = D
		at = E
		au = F
		av = G
		aw = H
		ax = I
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	as = D
	at = E
	au = F
	av = G
	aw = H
	ax = I
r:
	if aw == 0 {
		J = as
		K = at
		L = au
		N = av
		O = ax
		goto s
	}
	aN = as
	aO = at
	aP = au
	aQ = av
	aR = aw
	aS = ax
aR:
	dW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dW {
		J = aN
		K = aO
		L = aP
		N = aQ
		O = aS
		goto s
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX
	if dX != 0 {
		J = aN
		K = aO
		L = aP
		N = aQ
		O = aS
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	J = aN
	K = aO
	L = aP
	N = aQ
	O = aS
s:
	if N == 0 {
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dY {
		goto t
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ
	if dZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	if K == 0 {
		j = J
		k = L
		l = O
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		j = J
		k = L
		l = O
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		j = J
		k = L
		l = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	j = J
	k = L
	l = O
	goto a
aS:
	eO = m.Env.PyUnicode_Equal(m, g, W)
	a = m.M
	X = base.B2i32(eO == 0)
	goto i
h:
	b5 = 2446
	n = m.Env.PyObject_RichCompare(m, g, W, int32(3))
	a = m.M
	if n != 0 {
		goto aT
	}
	bF = g
	bG = 0
	bH = b5
	goto G
aL:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eG = m.G25
	if bj == eG {
		goto h
	}
	eH = m.G27
	if bj != eH {
		goto aU
	}
	if g != W {
		goto h
	}
	X = 0
	goto i
aU:
	eI = m.G33
	if bj != eI {
		goto h
	}
	if g != W {
		goto aS
	}
	X = 0
	goto i
aT:
	eJ = m.G26
	if n == eJ {
		goto J
	}
	eK = m.G14
	if n == eK {
		goto J
	}
	eL = m.G5
	if n != eL {
		goto aV
	}
J:
	eM = m.G26
	bk = base.B2i32(n == eM)
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto K
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	b8 = 0
	if b8 <= bk {
		X = bk
		goto i
	}
	bF = g
	bG = b8
	bH = b5
	goto G
aV:
	eN = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bk = eN
	goto aW
L:
	bP = 2447
	goto B
aM:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
aX:
	ck = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[151])))
	bo = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[173])))
	eZ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eY, bo, eZ)
	a = m.M
	if ab == 0 {
		goto aY
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		p = ab
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cl + 1
	p = ab
M:
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e4 = m.G32
	if e3 == e4 {
		goto aZ
	}
	ac = p
	cs = b + 68
	S = 0
	ct = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	cu = 0
	ad = Fn6235(m, ac, cs, ct, cu)
	a = m.M
	if S == cu {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		goto N
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	if ad == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	h = m.Env.PyObject_VectorcallMethod(m, e6, b+64, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cz {
		goto O
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cA
	if cA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	if h != 0 {
		goto a1
	}
	bP = 2448
	goto B
aN:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a2
	}
	eR = m.G20
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, cd, eS)
	a = m.M
	if eT == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ce = Fn6258(m, bl)
	a = m.M
	if ce == 0 {
		goto L
	}
	o = ce
	goto F
aO:
	eX = m.Env.PyObject_GetAttr(m, o, cf)
	a = m.M
	Z = eX
	goto aP
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto Q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		aa = 0
		C = Z
		D = aa
		E = aa
		F = 2447
		G = aa
		H = aa
		I = aa
		goto j
	}
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aD == 0 {
		bn = 0
		bJ = bm
		bK = Z
		bL = bn
		bM = 2447
		bN = bn
		bO = bn
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = Z
	ay = aD
	goto aA
v:
	aM = 0
	bJ = i
	bK = aM
	bL = aM
	bM = 2448
	bN = aM
	bO = aM
	goto H
aY:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto a3
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cm, e1)
	a = m.M
	if e2 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cn = Fn6258(m, bo)
	a = m.M
	if cn == 0 {
		goto v
	}
	p = cn
	goto M
aZ:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = co + 1
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cp + 1
a5:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	ac = bp
	cs = b + 64
	S = bq
	ct = 2
	goto a0
a1:
	e7 = m.G5
	if h != e7 {
		goto a6
	}
	cD = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[151])))
	br = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[171])))
	e9 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, e8, br, e9)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		q = ae
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE + 1
	q = ae
S:
	ff = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[172])))
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cI == 0 {
		goto a8
	}
	fh = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, q, cH)
	a = m.M
	af = fh
a9:
	fj = m.G5
	if af != 0 {
		goto ba
	}
	bs = 0
	aN = fj
	aO = bs
	aP = 2450
	aQ = bs
	aR = q
	aS = bs
	goto aR
T:
	j = dQ
	k = 2450
	l = 0
	goto a
a6:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto bb
	}
	j = h
	k = 2452
	l = 0
	goto a
a7:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bc
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.G5
	fd = m.Env.PyErr_GivenExceptionMatches(m, cF, fb)
	a = m.M
	if fd == 0 {
		dQ = fc
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	fe = m.G5
	cG = Fn6258(m, br)
	a = m.M
	if cG == 0 {
		dQ = fe
		goto T
	}
	q = cG
	goto S
a8:
	fi = m.Env.PyObject_GetAttr(m, q, cH)
	a = m.M
	af = fi
	goto a9
ba:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	fk = m.G5
	cL = 2450
	cM = 0
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		bu = 0
		C = af
		D = fk
		E = cM
		F = cL
		G = bu
		H = bu
		I = bu
		goto j
	}
	fl = m.G5
	aE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aE == 0 {
		cN = 0
		C = af
		D = fl
		E = cM
		F = cL
		G = cN
		H = bt
		I = cN
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = af
	fm = m.G5
	aW = fm
	aX = aE
	aY = 0
	goto az
bb:
	cO = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[151])))
	bv = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[175])))
	fo = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fn, bv, fo)
	a = m.M
	if ag == 0 {
		goto bd
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		e = ag
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP + 1
	e = ag
V:
	aF = 2453
	cS = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto be
	}
	cT = 0
	t = cT
	u = cS
	v = aF
	w = cT
	x = e
b:
	V = c
	al = t
	am = h
	an = u
	ao = v
	ap = w
	aq = x
	ar = 0
	goto q
W:
	aL = 0
	t = aL
	u = aL
	v = 2452
	w = aL
	x = aL
	goto b
bd:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bf
	}
	fp = m.G20
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cQ, fq)
	a = m.M
	if fr == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cR = Fn6258(m, bv)
	a = m.M
	if cR == 0 {
		goto W
	}
	e = cR
	goto V
be:
	cU = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[151])))
	bw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[176])))
	ft = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bw, ft)
	a = m.M
	if ah == 0 {
		goto bg
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		A = ah
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV + 1
	A = ah
X:
	bx = 0
	fx = m.Env.PyDict_SetItem(m, f, A, h)
	a = m.M
	if bx <= fx {
		goto bh
	}
	t = f
	u = A
	v = aF
	w = bx
	x = e
	goto b
Y:
	t = f
	u = cS
	v = aF
	w = 0
	x = e
	goto b
bg:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bi
	}
	fu = m.G20
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, cW, fv)
	a = m.M
	if fw == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cX = Fn6258(m, bw)
	a = m.M
	if cX == 0 {
		goto Y
	}
	A = cX
	goto X
bh:
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	c0 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[151])))
	by = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[177])))
	fz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fy, by, fz)
	a = m.M
	if ai == 0 {
		goto bj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c1 {
		r = ai
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1 + 1
	r = ai
aa:
	c4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[151])))
	bz = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[178])))
	fE = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bz, fE)
	a = m.M
	if aj == 0 {
		goto bk
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c5 {
		s = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5 + 1
	s = aj
ab:
	fI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fJ = m.G32
	if fI == fJ {
		goto bl
	}
	ak = s
	dc = b + 68
	T = 0
	dd = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	de = 0
	U = Fn6235(m, ak, dc, dd, de)
	a = m.M
	if T == de {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	dh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dh {
		goto ac
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	if di != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	if U != 0 {
		goto bn
	}
	t = f
	u = r
	v = 2454
	w = 0
	x = e
	goto b
ad:
	dP = 0
	t = f
	u = dP
	v = 2454
	w = dP
	x = e
	goto b
bj:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bo
	}
	fA = m.G20
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, c2, fB)
	a = m.M
	if fC == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	c3 = Fn6258(m, by)
	a = m.M
	if c3 == 0 {
		goto ad
	}
	r = c3
	goto aa
ae:
	t = f
	u = r
	v = 2454
	w = bx
	x = e
	goto b
bk:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	fF = m.G20
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, c6, fG)
	a = m.M
	if fH == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn6258(m, bz)
	a = m.M
	if c7 == 0 {
		goto ae
	}
	s = c7
	goto ab
bl:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	ak = bA
	dc = b + 64
	T = bB
	dd = 2
	goto bm
bn:
	fK = m.Env.PyDict_SetItem(m, f, r, U)
	a = m.M
	if fK < 0 {
		t = f
		u = r
		v = aF
		w = U
		x = e
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	dn = 0
	fL = m.Env.PyDict_SetItem(m, c, e, f)
	a = m.M
	if !(dn <= fL) {
		t = f
		u = dn
		v = 2452
		w = 0
		x = e
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	ds = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fM = m.G9
	fN = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[179])))
	if ds == fM {
		goto bs
	}
	fO = m.G10
	if ds != fO {
		goto bt
	}
bs:
	fP = Fn6799(m, z, dt)
	a = m.M
	y = fP
bu:
	if y != 0 {
		goto bv
	}
	j = h
	k = 2457
	l = c
	goto a
bt:
	fQ = m.Env.PyObject_GetItem(m, z, dt)
	a = m.M
	y = fQ
	goto bu
bv:
	fR = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[180])))
	fS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if dv == 0 {
		goto bw
	}
	fT = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, i, du)
	a = m.M
	B = fT
bx:
	dw = 2457
	if B == 0 {
		bD = y
		bE = dw
		goto x
	}
	dx = 0
	dy = m.Env.PySequence_Contains(m, B, y)
	a = m.M
	if dx <= dy {
		goto by
	}
	dz = 0
	V = y
	al = B
	am = h
	an = dx
	ao = dw
	ap = dz
	aq = dz
	ar = c
	goto q
bw:
	fU = m.Env.PyObject_GetAttr(m, i, du)
	a = m.M
	B = fU
	goto bx
x:
	aK = 0
	V = bD
	al = aK
	am = h
	an = aK
	ao = bE
	ap = aK
	aq = aK
	ar = c
	goto q
by:
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dA {
		goto ak
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dB
	if dB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[171])))
	d = Fn6228(m, fW)
	a = m.M
	if dy != 0 {
		goto bz
	}
	if d != 0 {
		goto bA
	}
	j = h
	k = 2458
	l = c
	goto a
am:
	bC = 0
	C = d
	D = h
	E = bC
	F = dO
	G = bC
	H = bC
	I = c
	goto j
bz:
	if d != 0 {
		goto bB
	}
	j = h
	k = 2459
	l = c
	goto a
bA:
	fX = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[181])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dF == 0 {
		goto bC
	}
	fZ = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, d, dE)
	a = m.M
	aG = fZ
bD:
	if aG != 0 {
		goto bE
	}
	dO = 2458
	goto am
bC:
	f0 = m.Env.PyObject_GetAttr(m, d, dE)
	a = m.M
	aG = f0
	goto bD
bE:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	aH = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aH == 0 {
		bD = aG
		bE = 2458
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = aG
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dI + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = c
	aT = h
	aU = aH
	aV = c
	goto C
bB:
	f1 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[182])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dK == 0 {
		goto bG
	}
	f3 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, d, dJ)
	a = m.M
	aI = f3
bH:
	if aI != 0 {
		goto bI
	}
	dO = 2459
	goto am
bG:
	f4 = m.Env.PyObject_GetAttr(m, d, dJ)
	a = m.M
	aI = f4
	goto bH
bI:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto ao
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	if dM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	aJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aJ == 0 {
		bD = aI
		bE = 2459
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = aI
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = c
	aT = h
	aU = aJ
	aV = c
	goto C
}
func Fn10130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	fH = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 73129
	eg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ar
	}
	bq = N + 7696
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
	bs = N + 29060
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, N+106516, b)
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
	Fn10030(m, bv+73095, 173, bv+1036)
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
	el = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	em = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[186])))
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
	d7 = Fn10131(m, l3, l1+l2<<2, b+128, aO, b+72, l2, aL, d6+73129, aO)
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
	ae = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[187])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 73129
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 107136
	ea = m.G16
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, af+106516, b+48)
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
	ai = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[187])))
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
	bq = N + 8377
	goto as
at:
	br = 1
	goto au
av:
	bs = N + 107136
	goto aw
ay:
	bJ = 176
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	eo = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(S)+88))
	ep = m.G51
	if bL != 0 {
		goto aM
	}
	C = bJ
	D = eo + 1036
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
	Fn10030(m, fG+73095, C, D)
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
	am = en + 1036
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
	er = Fn10041(m, I, A)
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
	Fn10030(m, eA+73095, al, am)
	a = m.M
	Fn10132(m, S, b+172, b+168, b+164)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G51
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
	eF = m.G51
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
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[188])))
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
	Fn10132(m, Z, b+124, b+120, b+116)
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
	D = fC + 1036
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
	D = ew + 1036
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
	ey = m.G23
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
	fw = m.G16
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, fv+71579, b+32)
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
	bU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[189])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[190])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[191])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[192])))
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
	K = Fn10014(m, J, b+128|4, -2147483648, a3)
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[193])))
	eX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eY = m.G33
	if eX == eY {
		h = ap
		goto bk
	}
	b9 = Fn10133(m, ap, eW)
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
	cc = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[188])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[191])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[194])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[193])))
	fe = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ff = m.G33
	if fe == ff {
		B = aq
		goto ae
	}
	cu = Fn10133(m, aq, fd)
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
	fg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[197])))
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
	V = Fn10134(m, b+128, 6, fj+fk+fl+87, cw<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cw)>>(uint(a9)%32))&ba|(cv<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cv)>>(uint(a9)%32))&ba)|(cx<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(cx)>>(uint(a9)%32))&ba))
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
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[198])))
	fo = m.G51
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
	Fn10067(m, P, W, W, ft)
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
		D = fD + 1036
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dM
	fE = m.G1
	if dM != 0 {
		C = j
		D = fE + 1036
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	fF = m.G1
	C = j
	D = fF + 1036
	goto b
}
