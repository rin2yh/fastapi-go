//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p76"
	"unsafe"
)

func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aw, dV, ax, ay, a6, az, a7, aA, a8, aB, a9, aC, dW, dX int32
	var ba, dY, bb, dZ, bc, V, bd, d0, be, d1, bf, W, d2, aD, d3, aE int32
	var X, bg, bh, Y, bi, aF, aG, aH, bj, aI, bk, d4, bl, d5, bm, aJ int32
	var d6, bn, d7, bo, L, d8, bp, bq, d9, ea, eb, p, k, ec, h, d int32
	var ed, ee, ef, br, bs, bt, eg, bu, eh, bv, ei, ej, l, bw, bx, aK int32
	var ek, el, q, by, aL, bz, bA, bB, bC, em, en, eo, ep, bD, bE, bF int32
	var bG, bH, bI, eq, er, bJ, Z, bK, bL, bM, bN, N, es, bO, et, bP int32
	var eu, ev, n, bQ, bR, aM, ew, ex, r, bS, aN, bT, bU, bV, bW, ey int32
	var ez, eA, eB, bX, bY, bZ, b0, b1, b2, O, eC, eD, c, b3, b4, b5 int32
	var eE, aO, eF, P, b6, b7, eG, eH, eI, b8, b9, eJ, eK, ca, aa, cb int32
	var cc, cd, ce, ab, t, eL, cf, eM, cg, eN, eO, u, ch, ci, eP, eQ int32
	var aP, aQ, cj, ck, cl, cm, F, Q, cn, co, cp, ac, cq, cr, cs, ct int32
	var cu, cv, cw, cx, eR, eS, cy, cz, cA, ad, eT, cB, j, aR, ae, i int32
	var v, eU, eV, cC, eW, aS, cD, aT, cE, aU, cF, aV, cG, cH, eX, eY int32
	var eZ, cI, cJ, e0, e1, e2, e3, cK, cL, e4, e5, w, e6, cM, e7, cN int32
	var e8, e9, G, fa, fb, R, S, cO, cP, aW, aX, cQ, cR, af, D, T int32
	var ag, ah, cS, cT, cU, cV, cW, cX, o, ai, cY, cZ, c0, fc, c1, fd int32
	var c2, fe, ff, H, aY, fg, fh, s, c3, c4, c5, c6, c7, c8, fi, fj int32
	var aj, c9, aZ, da, db, dc, dd, de, a0, a1, a2, ak, al, am, df, dg int32
	var dh, x, y, di, dj, dk, a3, a4, a5, dl, z, E, A, B, C, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, e, f, g, dw, I, J, K int32
	var dx, dy, dz, dA, an, dB, dC, ao, dD, dE, ap, dF, dG, aq, dH, dI int32
	var dJ, ar, fk, fl, fm, as, dK, dL, at, dM, dN, au, dO, dP, av, dQ int32
	var dR, dS, U int32
	var dT, fn, fo int64
	_, _, _ = d8, eb, fm
	dU = m.G0
	b = dU - 112
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	aw = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	fn = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	if l3 == 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto h
	}
	if ax == 0 {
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
		goto E
	case 4:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 39575
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21106
	d8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bp = L + 4536
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 2 {
		goto ap
	}
	bq = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	d9 = m.G13
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, L+104387, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if at == 0 {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto j
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dP
	if dP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	dS = m.G1
	Fn225(m, dS+39562, 1320, dS+2828)
	a = m.M
	U = 0
f:
	m.G0 = b + 112
	return U
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 39575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 21106
	fk = m.G13
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, ar+104387, b+32)
	a = m.M
	goto h
c:
	ec = m.G12
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == ec {
		goto G
	}
	ed = m.G11
	if p == ed {
		goto G
	}
	ee = m.G5
	if p != ee {
		goto ar
	}
G:
	ef = m.G12
	bt = base.B2i32(p == ef)
as:
	if bt != 0 {
		goto H
	}
	eg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[3])))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bv == 0 {
		goto at
	}
	ei = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, h, bu)
	a = m.M
	l = ei
au:
	bw = 1324
	if l == 0 {
		du = bw
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bx + 1
av:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	q = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483647), aK)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto l
	}
	aL = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		bA = aL
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz
aw:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	bC = 0
	if q == bC {
		e = bC
		f = aK
		g = bw
		goto a
	}
	em = m.G12
	if q == em {
		goto J
	}
	en = m.G11
	if q == en {
		goto J
	}
	eo = m.G5
	if q != eo {
		goto ax
	}
J:
	ep = m.G12
	bF = base.B2i32(q == ep)
ay:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if bF == 0 {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bJ = 0
	Z = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483645), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if Z != 0 {
		goto aA
	}
	e = 0
	f = bJ
	g = 1325
a:
	dw = m.G1
	Fn225(m, dw+39562, g, dw+2828)
	a = m.M
	I = e
	J = 0
	K = f
M:
	if K == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	if dy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		U = J
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		U = J
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dI
	if dI != 0 {
		U = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	U = J
	goto f
A:
	aE = 0
	switch l2 + -2 {
	case 0:
		aF = aE
		aG = aE
		goto N
	case 1:
		bh = aE
		goto O
	case 2:
		goto aB
	default:
		goto am
	}
B:
	aC = 0
	dW = m.G1
	dX = Fn351(m, l3, l1+l2<<2, b+64, aC, b+96, l2, ax, dW+39575, aC)
	a = m.M
	if dX < aC {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba != 0 {
		V = ba
		goto aC
	}
	dY = m.G12
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bb {
		goto aD
	}
	dZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bb + 1
aD:
	bc = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	V = bc
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bd != 0 {
		W = bd
		goto aE
	}
	d0 = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < be {
		goto aF
	}
	d1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(d1))) = be + 1
aF:
	bf = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	W = bf
aE:
	if 1 < uint32(l2) {
		p = V
		k = W
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if d2 == 0 {
		dJ = l2
		goto F
	}
	aD = l2 + 1
	if aD == 2 {
		p = V
		k = W
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b+96+aD<<2)))
	if d3 == 0 {
		dJ = aD
		goto F
	}
	p = V
	k = W
	goto c
C:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	goto B
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	goto C
E:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	goto D
al:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto E
N:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	if aF != 0 {
		aJ = aF
		goto aM
	}
	d4 = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bl {
		goto aN
	}
	d5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(d5))) = bl + 1
aN:
	bm = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	aJ = bm
aM:
	if aG != 0 {
		p = aJ
		k = aG
		goto c
	}
	d6 = m.G11
	bn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bn {
		goto aO
	}
	d7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(d7))) = bn + 1
aO:
	bo = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	p = aJ
	k = bo
	goto c
O:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	aF = Y
	aG = bh
	goto N
aB:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	bh = X
	goto O
an:
	bp = L + 5039
	goto ao
ap:
	bq = 2
	goto aq
ar:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if br <= bs {
		bt = bs
		goto as
	}
	e = 0
	f = br
	g = 1324
	goto a
I:
	dv = 0
	e = dv
	f = dv
	g = du
	goto a
P:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	e = dq
	f = dr
	g = ds
	goto a
d:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if C == 0 {
		e = z
		f = A
		g = B
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		e = z
		f = A
		g = B
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	dq = z
	dr = A
	ds = B
	dt = C
	goto P
r:
	dl = 0
	z = dl
	E = a3
	A = a4
	B = a5
	C = dl
	goto d
b:
	di = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < dj {
		I = x
		J = di
		K = y
		goto M
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj + 1
	I = x
	J = dk
	K = y
	goto M
R:
	dh = 0
	x = dh
	y = dh
	goto b
S:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		e = ak
		f = c
		g = al
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg == 0 {
		dq = ak
		dr = c
		ds = al
		dt = am
		goto P
	}
	e = ak
	f = c
	g = al
	goto a
s:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	x = a0
	y = a2
	goto b
H:
	es = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[3])))
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bP == 0 {
		goto aR
	}
	eu = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, h, bO)
	a = m.M
	n = eu
aS:
	bQ = 1326
	if n == 0 {
		du = bQ
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bR + 1
aT:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	r = m.Env.PyObject_VectorcallMethod(m, ex, b+64, int32(-2147483647), aM)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto t
	}
	aN = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		bU = aN
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT
aU:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bW = 0
	if r == bW {
		e = bW
		f = aM
		g = bQ
		goto a
	}
	ey = m.G12
	if r == ey {
		goto T
	}
	ez = m.G11
	if r == ez {
		goto T
	}
	eA = m.G5
	if r != eA {
		goto aV
	}
T:
	eB = m.G12
	bZ = base.B2i32(r == eB)
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bZ == 0 {
		goto aX
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b2 + 1
aY:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, eD, b+64, int32(-2147483647), O)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if c != 0 {
		goto aZ
	}
	e = O
	f = 0
	g = 1327
	goto a
at:
	ej = m.Env.PyObject_GetAttr(m, h, bu)
	a = m.M
	l = ej
	goto au
ax:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bD <= bE {
		bF = bE
		goto ay
	}
	a3 = q
	a4 = bD
	a5 = 1324
	goto r
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	N = 0
	if bN == N {
		a0 = N
		a1 = Z
		a2 = N
		goto s
	}
	x = N
	y = N
	goto b
aR:
	ev = m.Env.PyObject_GetAttr(m, h, bO)
	a = m.M
	n = ev
	goto aS
aV:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto aW
	}
	a3 = r
	a4 = bX
	a5 = 1326
	goto r
u:
	eL = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[8])))
	eM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cg == 0 {
		goto a0
	}
	eN = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, t, cf)
	a = m.M
	u = eN
a1:
	if u != 0 {
		goto a2
	}
	ak = 0
	al = 1328
	am = t
	goto S
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ca = 0
	aa = m.Env.PyObject_VectorcallMethod(m, eK, b+64, int32(-2147483645), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if aa != 0 {
		goto a4
	}
	e = 0
	f = ca
	g = 1335
	goto a
aZ:
	b5 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[10])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[11])))
	eF = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aO, eF)
	a = m.M
	if P == 0 {
		goto a5
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		t = P
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b6 + 1
	t = P
	goto u
a5:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto X
	}
	eG = m.G17
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, b7, eH)
	a = m.M
	if eI != 0 {
		goto a6
	}
	e = O
	f = c
	g = 1328
	goto a
X:
	b8 = Fn244(m, aO)
	a = m.M
	if b8 != 0 {
		t = b8
		goto u
	}
	e = O
	f = c
	g = 1328
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a4:
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	ab = 0
	if ce != 0 {
		x = ab
		y = ab
		goto b
	}
	a0 = ab
	a1 = aa
	a2 = ab
	goto s
a0:
	eO = m.Env.PyObject_GetAttr(m, t, cf)
	a = m.M
	u = eO
	goto a1
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto Y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	eP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eQ = m.G22
	if eP == eQ {
		goto a7
	}
	F = 0
	Q = u
	cn = b + 68
	co = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cp = 0
	ac = Fn236(m, Q, cn, co, cp)
	a = m.M
	if F == cp {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cu = 0
	if ac != 0 {
		goto a9
	}
	e = cu
	f = c
	g = 1328
	goto a
a7:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cj {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj + 1
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ck + 1
bb:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	F = aQ
	Q = aP
	cn = b + 64
	co = 2
	goto a8
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = m.G37
	if cx == eR {
		goto bc
	}
	eS = m.G32
	if cx != eS {
		goto bd
	}
bc:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		j = c
		aR = cy
		ae = cy
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
	cA = 0
	j = c
	aR = cA
	ae = cA
ac:
	i = 0
	v = aR
w:
	if ae != 0 {
		goto be
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eV = m.G37
	cC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eU != eV {
		goto bf
	}
	if cC <= v {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(eW+v<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cD < 1073741824 {
		aU = aS
		cF = cD
		goto ad
	}
	aV = aS
ae:
	o = aV
	ai = v + 1
bg:
	if i == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
bh:
	fc = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[12])))
	fd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if c2 == 0 {
		goto bi
	}
	fe = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, o, c1)
	a = m.M
	H = fe
bj:
	aY = 1330
	if H != 0 {
		goto bk
	}
	z = o
	E = j
	A = c
	B = aY
	C = d
	goto d
bd:
	ad = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ad == 0 {
		e = cu
		f = c
		g = 1329
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	if cB != 0 {
		j = ad
		aR = -1
		ae = cB
		goto ac
	}
	a3 = ad
	a4 = c
	a5 = 1329
	goto r
g:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	e0 = m.G12
	if k == e0 {
		goto ag
	}
	e1 = m.G11
	if k == e1 {
		goto ag
	}
	e2 = m.G5
	if k != e2 {
		goto bl
	}
ag:
	e3 = m.G12
	cL = base.B2i32(k == e3)
bm:
	if cL == 0 {
		x = i
		y = c
		goto b
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[13])))
	w = Fn233(m, e5)
	a = m.M
	if w != 0 {
		goto bn
	}
	e = i
	f = c
	g = 1333
	goto a
be:
	cG = m.T0[ae].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cG != 0 {
		o = cG
		ai = v
		goto bg
	}
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto g
	}
	eX = m.G27
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn263(m, cH, eY)
	a = m.M
	if eZ != 0 {
		goto bo
	}
	z = i
	E = j
	A = c
	B = 1329
	C = 0
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cF + 1
	aV = aU
	goto ae
bf:
	if cC <= v {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j+16+v<<2)))
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cE {
		aV = aT
		goto ae
	}
	aU = aT
	cF = cE
	goto ad
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bl:
	cK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto bm
	}
	e = i
	f = c
	g = 1332
	goto a
bn:
	e6 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[3])))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cN == 0 {
		goto bp
	}
	e8 = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, h, cM)
	a = m.M
	G = e8
bq:
	if G != 0 {
		goto br
	}
	ak = i
	al = 1333
	am = w
	goto S
bp:
	e9 = m.Env.PyObject_GetAttr(m, h, cM)
	a = m.M
	G = e9
	goto bq
br:
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fb = m.G22
	if fa == fb {
		goto bs
	}
	af = -2147483646
	D = w
	T = 0
	ag = b + 68
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ah = Fn236(m, D, ag, af, 0)
	a = m.M
	Fn206(m, T)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto ai
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if ah != 0 {
		goto bt
	}
	e = i
	f = c
	g = 1333
	goto a
bs:
	R = *(*int32)(unsafe.Add(a, uint32(w)+8))
	S = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cO + 1
bu:
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cP + 1
bv:
	aW = 3
	aX = b + 64
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		af = aW
		D = R
		T = S
		ag = aX
		goto y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		af = aW
		D = R
		T = S
		ag = aX
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	af = aW
	D = R
	T = S
	ag = aX
	goto y
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		x = i
		y = c
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX == 0 {
		a0 = i
		a1 = ah
		a2 = c
		goto s
	}
	x = i
	y = c
	goto b
bi:
	ff = m.Env.PyObject_GetAttr(m, o, c1)
	a = m.M
	H = ff
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483646), int32(0))
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c7 = 0
	if s == 0 {
		z = o
		E = j
		A = c
		B = aY
		C = c7
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c8 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aj = m.Env.PyObject_VectorcallMethod(m, fj, b+64, int32(-2147483644), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto z
	}
	aZ = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		db = aZ
		goto bx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto z
	}
	db = da
bx:
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if aj == 0 {
		z = o
		E = j
		A = c
		B = aY
		C = c7
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		i = o
		v = ai
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		i = o
		v = ai
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	i = o
	v = ai
	goto w
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, aO, dJ, am, bj, aP, bk, aQ, bl, aR, bm, aS, bn, dK, dL int32
	var aT, bo, aU, bp, aV, bq, aW, br, an, dM, dN, dO, dP, dQ, bs, bt int32
	var aX, bu, aY, dR, bv, bw, aZ, B, C, dS, dT, dU, dV, bx, by, dW int32
	var f, s, bz, bA, bB, bC, bD, dX, dY, dZ, d0, e, ao, bE, d1, d2 int32
	var bF, d3, d4, d5, g, bG, bH, bI, d6, S, d7, d8, a0, d9, ea, eb int32
	var bJ, l, bK, ec, ed, ee, ef, eg, a1, bL, bM, bN, eh, T, bO, bP int32
	var bQ, bR, bS, bT, j, bU, bV, c, k, bW, ei, ej, bX, ek, el, em int32
	var h, en, U, eo, ep, a2, eq, er, es, bY, n, et, eu, ev, ew, ex int32
	var a3, bZ, b0, ey, V, b1, b2, b3, ez, a4, eA, W, b4, b5, eB, eC int32
	var eD, b6, o, eE, eF, a5, a6, b7, b8, b9, ca, cb, D, X, cc, i int32
	var cd, ce, cf, cg, eG, Y, eH, eI, a7, eJ, eK, eL, ch, p, eM, eN int32
	var eO, eP, eQ, a8, ci, cj, eR, Z, ck, cl, cm, eS, eT, cn, eU, eV int32
	var eW, d, co, cp, cq, cr, cs, eX, eY, eZ, e0, e1, e2, e3, ct, cu int32
	var e4, cv, ap, e5, e6, e7, cw, cx, cy, aa, e8, e9, q, a9, fa, cz int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aq, fm, cA, cB, cC int32
	var cD, fn, fo, fp, fq, E, cE, cF, fr, fs, ft, fu, fv, fw, fx, cG int32
	var cH, fy, cI, ar, fz, fA, fB, cJ, cK, ab, ac, F, G, H, I, J int32
	var cL, cM, fC, fD, K, ba, cN, cO, cP, fE, fF, cQ, ad, ae, cR, cS int32
	var bb, bc, cT, cU, t, L, as, at, cV, fG, af, cW, fH, cX, ag, cY int32
	var cZ, bd, c0, c1, c2, c3, c4, N, c5, c6, au, ah, ai, aj, c7, c8 int32
	var c9, da, u, v, av, aw, ax, ay, az, x, db, dc, dd, de, df, O int32
	var P, Q, r, R, aA, dg, dh, di, dj, dk, be, aB, bf, bg, fI, aC int32
	var bh, bi, aD, aE, dl, y, z, A, dm, dn, do, dp, w, aF, dq, dr int32
	var aG, ds, dt, aH, du, dv, aI, dw, dx, ak, aJ, fJ, fK, fL, aK, dy int32
	var dz, aL, dA, dB, aM, dC, dD, aN, dE, dF, dG, al int32
	var dH, fM, fN int64
	_, _ = dO, fL
	dI = m.G0
	b = dI - 128
	m.G0 = b
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	aO = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	fM = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	if l3 == 0 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto f
	}
	if am == 0 {
		goto H
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 37632
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21106
	dM = m.G13
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, an+104387, b)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL == 0 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dA {
		goto u
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dB
	if dB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	dG = m.G1
	Fn2460(m, dG+37583, 2987, dG+2690)
	a = m.M
	al = 0
h:
	m.G0 = b + 128
	return al
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dy {
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dz
	if dz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 37632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ + 21106
	fJ = m.G13
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aJ+104387, b+32)
	a = m.M
	goto f
az:
	ak = C + 2
	goto c
aA:
	ak = C + 3
	goto c
i:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bC == bz {
		goto L
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD == 0 {
		goto L
	}
	dX = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, s, f)
	a = m.M
	e = dX
M:
	ao = 0
	if e != 0 {
		goto aB
	}
	bG = 0
	bH = 2988
aC:
	bI = 0
	O = bG
	P = bI
	Q = bH
	r = ao
	R = bI
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dk = m.G1
	Fn2460(m, dk+37583, Q, dk+2690)
	a = m.M
	be = 0
	aB = O
	bf = P
	bg = R
aD:
	if aB == 0 {
		y = be
		z = bf
		A = bg
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = be
	bh = aB
	bi = fI
	aD = bf
	aE = bg
aE:
	if 1073741823 < bi {
		y = aC
		z = aD
		A = aE
		goto z
	}
	dl = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dl
	if dl != 0 {
		y = aC
		z = aD
		A = aE
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	y = aC
	z = aD
	A = aE
z:
	if A == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if z == 0 {
		w = y
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		w = y
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		w = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	w = y
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF == 0 {
		goto B
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dq {
		goto B
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr
	if dr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		al = w
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dw {
		al = w
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dx
	if dx != 0 {
		al = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	al = w
	goto h
N:
	bs = 0
	bt = (bs - l2) & 3
	if bt == bs {
		aZ = l2
		goto aF
	}
	aX = b + 96 + l2<<2
	bu = bt
	aY = l2
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dR == 0 {
		ak = aY
		goto c
	}
	bv = aY + 1
	bw = bu + -1
	if bw != 0 {
		aX = aX + 4
		bu = bw
		aY = bv
		goto aG
	}
	aZ = bv
aF:
	if uint32(l2+-1) < 3 {
		goto i
	}
	B = b + 96 + aZ<<2
	C = aZ
aH:
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if dS == 0 {
		ak = C
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dT != 0 {
		goto aI
	}
	ak = C + 1
	goto c
aw:
	dP = m.G1
	dQ = Fn2662(m, l3, bj, b+64, b+96, l2, am, dP+37632)
	a = m.M
	if dQ < 0 {
		goto f
	}
	goto N
H:
	if l2 != 4 {
		goto ay
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bo {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bo + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = br + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto i
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	dK = m.G1
	dL = Fn2662(m, l3, bj, b+64, b+96, l2, am, dK+37632)
	a = m.M
	if dL < 0 {
		goto f
	}
	if 3 < uint32(l2) {
		goto i
	}
	goto N
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bm + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	goto I
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	goto J
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	goto K
aI:
	dU = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dU == 0 {
		goto az
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dV == 0 {
		goto aA
	}
	bx = 4
	by = C + bx
	if by != bx {
		B = B + 16
		C = by
		goto aH
	}
	goto i
L:
	if bB == 0 {
		goto aR
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if dY != 0 {
		dZ = Fn2464(m, s, f)
		a = m.M
		e = dZ
		goto M
	}
aR:
	d0 = Fn2465(m, s, f)
	a = m.M
	e = d0
	goto M
aS:
	d6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[19])))
	d7 = m.G5
	if S != d7 {
		goto aT
	}
	d8 = m.G5
	if g != d8 {
		goto k
	}
	T = 0
l:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if T == 0 {
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ <= 1073741823 {
		goto aV
	}
	w = e
	goto j
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d1 = m.G10
	d2 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[20])))
	if bE == d1 {
		goto aW
	}
	d3 = m.G38
	if bE != d3 {
		goto aX
	}
aW:
	d4 = Fn2446(m, e, bF)
	a = m.M
	g = d4
aY:
	if g != 0 {
		goto aS
	}
	bG = e
	bH = 2989
	goto aC
aX:
	d5 = m.Env.PyObject_GetItem(m, e, bF)
	a = m.M
	g = d5
	goto aY
m:
	O = c
	P = k
	Q = 2995
	r = 0
	R = j
	goto d
P:
	O = de
	P = k
	Q = df
	r = 0
	R = j
	goto d
Q:
	de = c
	df = dd
	goto P
R:
	O = db
	P = d
	Q = dc
	r = 0
	R = j
	goto d
b:
	db = c
	dc = x
	goto R
S:
	x = 3004
	goto b
n:
	O = av
	P = aw
	Q = ax
	r = ay
	R = az
	goto d
a:
	av = c
	aw = d
	ax = u
	ay = v
	az = j
	goto n
T:
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	if ah == 0 {
		u = ai
		v = aj
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		u = ai
		v = aj
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		u = ai
		v = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	u = ai
	v = aj
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cV = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	af = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	if af == 0 {
		goto aZ
	}
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		cX = af
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cW + 1
	fH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cX = fH
a0:
	ag = m.Env.PyObject_Vectorcall(m, t, at, as, cX)
	a = m.M
	Fn2410(m, L)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cY {
		goto V
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cZ
	if cZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto X
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	if ag == 0 {
		u = aa
		v = c2
		goto a
	}
	N = 0
	Fn2495(m, ag, N, N, N)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		u = aa
		v = N
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6
	if c6 != 0 {
		u = aa
		v = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	u = aa
	v = N
	goto a
a1:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR + 1
a2:
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS + 1
a3:
	bb = 2
	bc = b + 64
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		t = ad
		L = ae
		as = bb
		at = bc
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		t = ad
		L = ae
		as = bb
		at = bc
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = ad
	L = ae
	as = bb
	at = bc
	goto o
Y:
	cQ = 0
	au = q
	ah = cQ
	ai = 3007
	aj = cQ
	goto T
Z:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[23])))
	K = Fn2784(m, b+124, fD)
	a = m.M
	if K == 0 {
		goto Y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cN {
		goto aa
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO
	if cO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	fE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fF = m.G22
	if fE == fF {
		goto a1
	}
	t = q
	L = cP
	as = -2147483647
	at = bV
	goto o
ab:
	dd = 3011
	goto Q
p:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		av = G
		aw = H
		ax = I
		ay = ao
		az = J
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		av = G
		aw = H
		ax = I
		ay = ao
		az = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	av = G
	aw = H
	ax = I
	ay = ao
	az = J
	goto n
a4:
	eh = m.Env.PyUnicode_Equal(m, g, S)
	a = m.M
	T = base.B2i32(eh == 0)
	goto l
k:
	bJ = 2989
	l = m.Env.PyObject_RichCompare(m, g, S, int32(3))
	a = m.M
	if l != 0 {
		goto a5
	}
	bK = 0
	F = g
	G = e
	H = bK
	I = bJ
	J = bK
	goto p
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d9 = m.G23
	if a0 == d9 {
		goto k
	}
	ea = m.G24
	if a0 != ea {
		goto a6
	}
	if g != S {
		goto k
	}
	T = 0
	goto l
a6:
	eb = m.G25
	if a0 != eb {
		goto k
	}
	if g != S {
		goto a4
	}
	T = 0
	goto l
a5:
	ec = m.G12
	if l == ec {
		goto ac
	}
	ed = m.G11
	if l == ed {
		goto ac
	}
	ee = m.G5
	if l != ee {
		goto a7
	}
ac:
	ef = m.G12
	a1 = base.B2i32(l == ef)
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto ad
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	bN = 0
	if bN <= a1 {
		T = a1
		goto l
	}
	F = g
	G = e
	H = 0
	I = bJ
	J = bN
	goto p
a7:
	eg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	a1 = eg
	goto a8
aU:
	bT = 0
	j = m.Env.PySet_New(m, bT)
	a = m.M
	if j != 0 {
		goto a9
	}
	bU = 0
	O = e
	P = bU
	Q = 2994
	r = bU
	R = bT
	goto d
aV:
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	bS = 0
	aC = e
	bh = e
	bi = bR
	aD = bS
	aE = bS
	goto aE
a9:
	bV = b + 68
	c = e
	k = 0
E:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = m.G10
	ej = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[20])))
	if bW == ei {
		goto ba
	}
	ek = m.G38
	if bW != ek {
		goto bb
	}
ba:
	el = Fn2446(m, c, bX)
	a = m.M
	h = el
bc:
	if h == 0 {
		goto m
	}
	en = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[19])))
	eo = m.G5
	if U != eo {
		goto bd
	}
	ep = m.G5
	if h != ep {
		goto q
	}
	V = 1
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto ae
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	if V == 0 {
		goto af
	}
	b3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[24])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[25])))
	eA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a4, eA)
	a = m.M
	if W == 0 {
		goto be
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		o = W
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b4 + 1
	o = W
ag:
	eE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eF = m.G22
	if eE == eF {
		goto bf
	}
	cb = -2147483647
	D = 0
	X = o
	cc = bV
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	i = Fn2447(m, X, cc, cb)
	a = m.M
	if D == 0 {
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto F
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto ah
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	if i == 0 {
		goto m
	}
	eG = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[26])))
	eH = m.G5
	if Y != eH {
		goto bh
	}
	eI = m.G5
	if i != eI {
		goto s
	}
	Z = 1
t:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto ai
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	if Z == 0 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = m.G10
	eT = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[27])))
	if cm == eS {
		goto bi
	}
	eU = m.G38
	if cm != eU {
		goto bj
	}
bi:
	eV = Fn2446(m, c, cn)
	a = m.M
	d = eV
bk:
	if d != 0 {
		goto bl
	}
	dd = 2996
	goto Q
e:
	F = ab
	G = c
	H = k
	I = ac
	J = j
	goto p
bm:
	ab = ar
	ac = 3011
	goto e
aj:
	be = cJ
	aB = c
	bf = cK
	bg = j
	goto aD
bn:
	fr = m.G5
	if c != fr {
		goto bo
	}
	fs = m.G1
	ft = m.G13
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	m.Env.PyErr_SetString(m, fu, fs+49899)
	a = m.M
	fv = m.G5
	de = fv
	df = 3011
	goto P
bb:
	em = m.Env.PyObject_GetItem(m, c, bX)
	a = m.M
	h = em
	goto bc
bp:
	ey = m.Env.PyUnicode_Equal(m, h, U)
	a = m.M
	V = base.B2i32(ey != 0)
	goto r
q:
	bY = 2995
	n = m.Env.PyObject_RichCompare(m, h, U, int32(2))
	a = m.M
	if n == 0 {
		ab = h
		ac = bY
		goto e
	}
	et = m.G12
	if n == et {
		goto ak
	}
	eu = m.G11
	if n == eu {
		goto ak
	}
	ev = m.G5
	if n != ev {
		goto bq
	}
ak:
	ew = m.G12
	a3 = base.B2i32(n == ew)
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto al
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	if 0 <= a3 {
		V = a3
		goto r
	}
	ab = h
	ac = bY
	goto e
bd:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = m.G23
	if a2 == eq {
		goto q
	}
	er = m.G24
	if a2 != er {
		goto bs
	}
	if h != U {
		goto q
	}
	V = 1
	goto r
bs:
	es = m.G25
	if a2 != es {
		goto q
	}
	if h != U {
		goto bp
	}
	V = 1
	goto r
bq:
	ex = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	a3 = ex
	goto br
af:
	goto bn
be:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bt
	}
	eB = m.G17
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, b5, eC)
	a = m.M
	if eD == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	b6 = Fn2463(m, a4)
	a = m.M
	if b6 == 0 {
		goto m
	}
	o = b6
	goto ag
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b7 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b7 + 1
bu:
	b8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b8 + 1
bv:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	cb = 2
	D = a6
	X = a5
	cc = b + 64
	goto bg
bw:
	eR = m.Env.PyUnicode_Equal(m, i, Y)
	a = m.M
	Z = base.B2i32(eR != 0)
	goto t
s:
	ch = 2995
	p = m.Env.PyObject_RichCompare(m, i, Y, int32(2))
	a = m.M
	if p == 0 {
		ab = i
		ac = ch
		goto e
	}
	eM = m.G12
	if p == eM {
		goto an
	}
	eN = m.G11
	if p == eN {
		goto an
	}
	eO = m.G5
	if p != eO {
		goto bx
	}
an:
	eP = m.G12
	a8 = base.B2i32(p == eP)
by:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto ao
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	if 0 <= a8 {
		Z = a8
		goto t
	}
	ab = i
	ac = ch
	goto e
bh:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eJ = m.G23
	if a7 == eJ {
		goto s
	}
	eK = m.G24
	if a7 != eK {
		goto bz
	}
	if i != Y {
		goto s
	}
	Z = 1
	goto t
bz:
	eL = m.G25
	if a7 != eL {
		goto s
	}
	if i != Y {
		goto bw
	}
	Z = 1
	goto t
bx:
	eQ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	a8 = eQ
	goto by
bj:
	eW = m.Env.PyObject_GetItem(m, c, cn)
	a = m.M
	d = eW
	goto bk
bl:
	if k == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto G
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	cq = 2997
	cr = m.Env.PySequence_Contains(m, dW, d)
	a = m.M
	if cr < 0 {
		x = cq
		goto b
	}
	if cr != 1 {
		goto ap
	}
	cs = Fn2858(m, d, f)
	a = m.M
	if cs < 0 {
		x = cq
		goto b
	}
	if cs == 0 {
		goto ap
	}
	eX = m.G5
	if c != eX {
		goto bA
	}
	eY = m.G1
	eZ = m.G13
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+49899)
	a = m.M
	e1 = m.G5
	db = e1
	dc = 3004
	goto R
ap:
	cw = m.Env.PySet_Contains(m, j, d)
	a = m.M
	if -1 < cw {
		cy = cw
		goto aq
	}
	cx = Fn2918(m, j, d)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto aq
	}
	x = 3005
	goto b
bA:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G10
	if e2 != e3 {
		goto bB
	}
	ct = m.Env.PyDict_Copy(m, c)
	a = m.M
	if ct != 0 {
		ap = ct
		goto ar
	}
	goto S
ar:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[28])))
	e7 = m.Env.PyDict_SetItem(m, ap, e6, f)
	a = m.M
	if e7 < 0 {
		goto bC
	}
	cJ = ap
	cK = d
	goto aj
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	e4 = m.G10
	cv = Fn2447(m, e4, b+68, -2147483647)
	a = m.M
	if cv == cu {
		goto S
	}
	ap = cv
	goto ar
bC:
	F = ap
	G = c
	H = d
	I = 3004
	J = j
	goto p
aq:
	if cy != 1 {
		goto bD
	}
	aa = 3006
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[29])))
	q = Fn2441(m, e9)
	a = m.M
	if q == 0 {
		x = aa
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fa = m.G25
	if a9 != fa {
		goto bE
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cz + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	goto Z
bD:
	fm = m.Env.PySet_Add(m, j, d)
	a = m.M
	if fm != -1 {
		goto bG
	}
	x = 3009
	goto b
bE:
	fb = m.G24
	if a9 != fb {
		goto bH
	}
	fc = m.G24
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+44))
	fe = m.T0[fd].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aq = fe
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	if aq != 0 {
		goto Z
	}
	goto Y
bH:
	ff = m.G23
	if a9 == ff {
		fg = m.G23
		fh = *(*int32)(unsafe.Add(a, uint32(fg)+44))
		fi = m.T0[fh].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aq = fi
		goto as
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[30])))
	fl = m.Env.PyObject_Format(m, f, fk)
	a = m.M
	aq = fl
	goto as
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+56))
	if cC == 0 {
		goto at
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cD == 0 {
		goto at
	}
	fn = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, s, d)
	a = m.M
	E = fn
au:
	if E != 0 {
		goto bI
	}
	x = 3010
	goto b
at:
	if cB == 0 {
		goto bJ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if fo != 0 {
		fp = Fn2464(m, s, d)
		a = m.M
		E = fp
		goto au
	}
bJ:
	fq = Fn2465(m, s, d)
	a = m.M
	E = fq
	goto au
bI:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		c = E
		k = d
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		c = E
		k = d
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = E
	k = d
	goto E
bo:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = m.G10
	if fw != fx {
		goto bK
	}
	cG = m.Env.PyDict_Copy(m, c)
	a = m.M
	if cG != 0 {
		ar = cG
		goto av
	}
	goto ab
av:
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[28])))
	fB = m.Env.PyDict_SetItem(m, ar, fA, f)
	a = m.M
	if fB <= -1 {
		goto bm
	}
	cJ = ar
	cK = k
	goto aj
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	fy = m.G10
	cI = Fn2447(m, fy, b+68, -2147483647)
	a = m.M
	if cI == cH {
		goto ab
	}
	ar = cI
	goto av
aZ:
	au = t
	ah = L
	ai = 3006
	aj = K
	goto T
}
func Fn3126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dZ, b, bt, d0, ai, bu, aL, bv, aM, bw, d1, d2, aN, bx, aO, by int32
	var aj, d3, d4, d5, d6, d7, bz, aP, aQ, bA, d8, bB, bC, aR, C, D int32
	var d9, ea, eb, ec, bD, h, i, ak, al, x, ed, aS, y, ee, bE, aT int32
	var bF, aU, bG, ef, E, j, k, bH, eg, eh, F, G, bI, bJ, aV, aW int32
	var bK, bL, z, p, am, an, bM, l, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, N, q, aX, bX, H, bY, I, bZ, n, c, b0, ei, aY, ej int32
	var O, b1, b2, ek, el, em, b3, d, en, eo, ep, eq, b4, er, b5, aZ int32
	var b6, a0, a1, b7, b8, a2, b9, es, P, ca, a3, a4, cb, et, cc, a5 int32
	var J, eu, ev, ew, ao, a6, cd, a7, ce, ex, cf, a8, cg, ey, ch, Q int32
	var a9, ez, ap, ci, cj, eA, eB, aq, ck, cl, cm, cn, co, cp, ba, cq int32
	var e, ar, bb, eC, eD, K, cr, cs, bc, as, r, ct, cu, cv, eE, eF int32
	var cw, eG, eH, eI, A, bd, cx, cy, cz, eJ, eK, cA, cB, cC, s, cD int32
	var eL, eM, eN, be, eO, cE, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, R, f, bf, e1, cF, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, at, bg, g, t, cG, fd, fe, ff, bh, fg, cH, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, S, u, au, ft, fu, fv, fw int32
	var cI, av, fx, fy, fz, cJ, bi, bj, bk, cK, T, cL, cM, cN, cO, cP int32
	var cQ, bl, fA, fB, U, cR, cS, aw, V, cT, cU, v, w, bm, bn, bo int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, bp, W, X, Y, Z int32
	var aa, ab, ac, ax, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, o int32
	var bq, fC, dh, di, br, dj, ad, dk, bs, dl, ae, af, dm, dn, do, dp int32
	var ay, dq, dr, ds, dt, du, dv, L, az, aA, fD, fE, aB, dw, dx, dy int32
	var dz, dA, dB, B, dC, aC, dD, dE, dF, dG, dH, dI, aD, dJ, dK, aE int32
	var dL, dM, aF, dN, dO, dP, aG, dQ, dR, aH, dS, dT, ag, aI, fF, fG int32
	var fH, aJ, dU, dV, aK, dW, dX, dY, ah int32
	var fI int64
	_, _, _, _, _, _ = d5, eB, eN, ff, fE, fH
	dZ = m.G0
	b = dZ - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d0
	fI = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fI
	if l3 == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto g
	}
	if ai == 0 {
		goto T
	}
	bu = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto U
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 36191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 21106
	d3 = m.G13
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aj+104387, b+32)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK == 0 {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	dY = m.G1
	Fn3004(m, dY+36125, 236, dY+2604)
	a = m.M
	ah = 0
i:
	m.G0 = b + 176
	return ah
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI + 36191
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI + 21106
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aI+104387, b+64)
	a = m.M
	goto g
ax:
	ag = C + 2
	goto c
ay:
	ag = C + 3
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aS = ed
az:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	if y == 0 {
		goto aA
	}
	ee = m.G5
	if y != ee {
		goto aB
	}
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bE != 0 {
		aS = bE
		goto az
	}
	aT = 0
	E = aT
	j = aT
	k = aT
aC:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bH + 1
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G22
	if eg == eh {
		goto aE
	}
	z = h
	p = 0
	am = -2147483647
	an = b + 132
m:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	bM = 0
	l = Fn2997(m, z, an, am, bM)
	a = m.M
	if p == bM {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if l == 0 {
		goto aF
	}
	if j == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= N {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	if N == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dQ {
		goto r
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dR
	if dR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		ah = l
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		ah = l
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT
	if dT != 0 {
		ah = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ah = l
	goto i
W:
	bz = (2 - l2) & 3
	if bz == 0 {
		aR = l2
		goto aG
	}
	aP = l2
	aQ = b + 96 + l2<<2
	bA = bz
aH:
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d8 == 0 {
		ag = aP
		goto c
	}
	bB = aP + 1
	bC = bA + -1
	if bC != 0 {
		aP = bB
		aQ = aQ + 4
		bA = bC
		goto aH
	}
	aR = bB
aG:
	if uint32(l2+1) < 3 {
		goto j
	}
	C = aR
	D = b + 96 + aR<<2
aI:
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d9 == 0 {
		ag = C
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ea != 0 {
		goto aJ
	}
	ag = C + 1
	goto c
au:
	d6 = m.G1
	d7 = Fn3099(m, l3, bu, b+128, b+96, l2, ai, d6+36191)
	a = m.M
	if d7 < 0 {
		goto g
	}
	goto W
T:
	if l2 != 2 {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = by + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto j
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	d1 = m.G1
	d2 = Fn3099(m, l3, bu, b+128, b+96, l2, ai, d1+36191)
	a = m.M
	if d2 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto U
aJ:
	eb = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if eb == 0 {
		goto ax
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if ec == 0 {
		goto ay
	}
	bD = C + 4
	if bD != 2 {
		C = bD
		D = D + 16
		goto aI
	}
	goto j
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bF + 1
aO:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
aP:
	ef = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	E = y
	j = aU
	k = ef
	goto aC
aE:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bI + 1
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	aV = 2
	aW = b + 128
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		z = G
		p = F
		am = aV
		an = aW
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		z = G
		p = F
		am = aV
		an = aW
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = G
	p = F
	am = aV
	an = aW
	goto m
aF:
	q = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	if q != 0 {
		goto aS
	}
	bX = 0
	n = bX
	c = bX
s:
	b0 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[33])))
	aY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	ej = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aY, ej)
	a = m.M
	if O == 0 {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		d = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b1 + 1
	d = O
X:
	if c == d {
		ap = 1
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto u
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ep&64 == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	if -1 < b4 {
		goto Y
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if er&64 == 0 {
		goto Y
	}
	b5 = 1
	if c == d {
		P = b5
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aZ == 0 {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if 1 <= b6 {
		goto aV
	}
	ca = 0
aW:
	ap = ca
t:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if q == 0 {
		goto aa
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eA == n {
		goto aa
	}
	eB = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = q
	if aq == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ba
	if ap != 0 {
		goto aX
	}
	B = 240
b:
	dC = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = E
	if aC == 0 {
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dD {
		goto y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dE
	if dE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		goto z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto A
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aD == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE == 0 {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto C
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aF == 0 {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto D
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	dP = m.G1
	Fn3004(m, dP+36125, B, dP+2604)
	a = m.M
	goto k
aS:
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bY + 1
aY:
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	if I == 0 {
		n = 0
		c = H
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		n = I
		c = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ + 1
	n = I
	c = H
	goto s
aT:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto ab
	}
	ek = m.G17
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, b2, el)
	a = m.M
	if em != 0 {
		goto aZ
	}
	B = 241
	goto b
ab:
	b3 = Fn3007(m, aY)
	a = m.M
	if b3 != 0 {
		d = b3
		goto X
	}
	B = 241
	goto b
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
u:
	ez = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ap = ez
	goto t
Y:
	if b4&67108864 == 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= a3 {
		goto a0
	}
	a9 = 0
ac:
	ap = a9
	goto t
d:
	ca = P
	goto aW
aU:
	a2 = c
a1:
	if a2 == 0 {
		goto a2
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if b9 != d {
		a2 = b9
		goto a1
	}
	P = b5
	goto d
aV:
	a0 = aZ + 16
	a1 = b6 + -1
a3:
	b7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b8 = base.B2i32(b7 == d)
	if b7 == d {
		P = b8
		goto d
	}
	if a1 != 0 {
		a0 = a0 + 4
		a1 = a1 + -1
		goto a3
	}
	P = b8
	goto d
a2:
	es = m.G19
	P = base.B2i32(d == es)
	goto d
a0:
	a4 = d + 16
	cb = a3
a4:
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if c == et {
		goto a5
	}
	cc = cb + -1
	if cc != 0 {
		a4 = a4 + 4
		cb = cc
		goto a4
	}
	a5 = 0
a6:
	J = *(*int32)(unsafe.Add(a, uint32(d+16+a5<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < ev {
		goto e
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if ew&64 == 0 {
		goto e
	}
	ao = 1
	if c == J {
		Q = ao
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto a7
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if cd < 1 {
		goto e
	}
	a7 = a6 + 16
	ce = cd
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ex == J {
		Q = ao
		goto f
	}
	cf = ce + -1
	if cf == 0 {
		goto e
	}
	a7 = a7 + 4
	ce = cf
	goto a8
a5:
	a9 = 1
	goto ac
f:
	a9 = Q
	goto ac
a9:
	Q = 0
	goto f
e:
	ch = a5 + 1
	if ch != a3 {
		a5 = ch
		goto a6
	}
	goto a9
a7:
	a8 = c
ba:
	if a8 == 0 {
		goto bb
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	if cg != J {
		a8 = cg
		goto ba
	}
	Q = ao
	goto f
bb:
	ey = m.G19
	if J == ey {
		Q = ao
		goto f
	}
	goto e
aX:
	cq = m.G1
	Fn3004(m, cq+36125, 240, cq+2604)
	a = m.M
	Fn3108(m, x, b+168, b+164, b+172)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
	if ar == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 2
ad:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	K = m.Env.PyObject_VectorcallMethod(m, eD, b+128, int32(-2147483647), bb)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	bc = 247
	if K == 0 {
		v = bb
		w = bc
		goto a
	}
	as = 0
	r = Fn3094(m, K, as, as)
	a = m.M
	if r == as {
		c4 = K
		c5 = as
		goto af
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto ag
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eE = m.G10
	eF = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[36])))
	if cv == eE {
		goto bc
	}
	eG = m.G38
	if cv != eG {
		goto bd
	}
bc:
	eH = Fn3113(m, r, cw)
	a = m.M
	A = eH
be:
	if A != 0 {
		goto bf
	}
	bd = 0
	cZ = bd
	c0 = r
	c1 = bd
	c2 = bc
	c3 = bd
bg:
	W = 0
	X = cZ
	Y = c0
	Z = c1
	aa = c2
	ab = c3
bh:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if Y == ax {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < da {
		goto G
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = db
	if db != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if ab == 0 {
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dc {
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dd
	if dd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	o = *(*int32)(unsafe.Add(a, uint32(dg)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(dg))) = bq
	if o == bq {
		goto bi
	}
	fC = m.G5
	if o != fC {
		goto bj
	}
bi:
	if o == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	dl = 0
	ae = dl
	af = dl
	dm = bq
bk:
	Fn3108(m, ac, b+124, b+120, b+116)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto ah
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	dp = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dm
	if ay == 0 {
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if af == 0 {
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		goto L
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dt
	if dt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	if ae == 0 {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto M
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == 0 {
		goto ai
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if fD == L {
		goto ai
	}
	fE = m.Env.PyException_SetTraceback(m, aA, L)
	a = m.M
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = aA
	if aB == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
N:
	if az == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if L == 0 {
		B = aa
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		B = aa
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		B = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = aa
	goto b
af:
	bp = 0
	W = c4
	X = bp
	Y = bp
	Z = c5
	aa = bc
	ab = bp
	goto bh
aj:
	cZ = cV
	c0 = 0
	c1 = cW
	c2 = cX
	c3 = cY
	goto bg
P:
	cV = bm
	cW = bn
	cX = bo
	cY = 0
	goto aj
a:
	bm = 0
	bn = v
	bo = w
	goto P
bd:
	eI = m.Env.PyObject_GetItem(m, r, cw)
	a = m.M
	A = eI
	goto be
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	cz = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[36])))
	cA = m.Env.PySequence_Contains(m, A, eK)
	a = m.M
	if cA < cz {
		c4 = A
		c5 = cz
		goto af
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if cA != 1 {
		goto bl
	}
	s = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if s != 0 {
		goto bm
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD + 5520
	eL = m.G14
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cD+50000, b)
	a = m.M
bn:
	v = 0
	w = 249
	goto a
Q:
	t = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if t != 0 {
		goto bo
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG + 49676
	fd = m.G14
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, cG+50000, b+16)
	a = m.M
	bm = g
	bn = f
	bo = 249
	goto P
bl:
	bg = 0
	Fn3041(m, e, bg, bg)
	a = m.M
	v = bg
	w = 251
	goto a
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = m.G25
	if bf != e1 {
		goto bp
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = i
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cF + 1
	g = i
	goto Q
bm:
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eO = m.G25
	if be != eO {
		goto bq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		f = s
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cE + 1
	eP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	R = eP
R:
	if R != 0 {
		f = R
		goto am
	}
	goto bn
bq:
	eQ = m.G24
	if be == eQ {
		eR = m.G24
		eS = *(*int32)(unsafe.Add(a, uint32(eR)+44))
		eT = m.T0[eS].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		R = eT
		goto R
	}
	eU = m.G23
	if be == eU {
		eV = m.G23
		eW = *(*int32)(unsafe.Add(a, uint32(eV)+44))
		eX = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		R = eX
		goto R
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[37])))
	e0 = m.Env.PyObject_Format(m, s, eZ)
	a = m.M
	R = e0
	goto R
bp:
	e2 = m.G24
	if bf != e2 {
		goto br
	}
	e3 = m.G24
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
	e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	at = e5
an:
	if at != 0 {
		g = at
		goto Q
	}
	v = f
	w = 249
	goto a
br:
	e6 = m.G23
	if bf == e6 {
		e7 = m.G23
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)+44))
		e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		at = e9
		goto an
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[37])))
	fc = m.Env.PyObject_Format(m, i, fb)
	a = m.M
	at = fc
	goto an
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fg = m.G25
	if bh != fg {
		goto bs
	}
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		u = t
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cH + 1
	fh = *(*int32)(unsafe.Add(a, uint32(al)+20))
	S = fh
S:
	if S != 0 {
		u = S
		goto ao
	}
	bm = g
	bn = f
	bo = 249
	goto P
ao:
	au = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	cI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	av = 7
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = 25
	bj = 31
	bk = 2
	cK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	T = Fn3122(m, b+128, av, fx+fy+fz+70, cJ<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cJ)>>(uint(bk)%32))&av|(cI<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cI)>>(uint(bk)%32))&av)|(cK<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cK)>>(uint(bk)%32))&av))
	a = m.M
	if T != 0 {
		goto bt
	}
	cV = g
	cW = f
	cX = 249
	cY = u
	goto aj
bs:
	fi = m.G24
	if bh == fi {
		fj = m.G24
		fk = *(*int32)(unsafe.Add(a, uint32(fj)+44))
		fl = m.T0[fk].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		S = fl
		goto S
	}
	fm = m.G23
	if bh == fm {
		fn = m.G23
		fo = *(*int32)(unsafe.Add(a, uint32(fn)+44))
		fp = m.T0[fo].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		S = fp
		goto S
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[37])))
	fs = m.Env.PyObject_Format(m, t, fr)
	a = m.M
	S = fs
	goto S
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto ap
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aq
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto ar
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	fA = m.G13
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	U = Fn2997(m, fB, b+112, -2147483647, bl)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto as
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	aw = 248
	if U == 0 {
		v = bl
		w = aw
		goto a
	}
	V = 0
	Fn3041(m, U, V, V)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		v = V
		w = aw
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		v = V
		w = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	v = V
	w = aw
	goto a
bj:
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dj + 1
bu:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ad != 0 {
		goto bv
	}
	bs = 0
at:
	ae = bs
	af = br
	dm = o
	goto bk
bv:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		bs = ad
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dk + 1
	bs = ad
	goto at
}
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cm, b, cn, c, g, n, aR, co, cp, o, aS, p, q, r, aT int32
	var aU, s, t, aV, cq, aW, aX, cr, cs, u, aY, v, aZ, ct, a0, cu int32
	var cv, cw, w, a1, cx, x, a2, cy, y, a3, cz, z, a4, cA, A, a5 int32
	var cB, B, a6, cC, C, a7, cD, D, a8, cE, E, a9, cF, F, ba, cG int32
	var G, bb, cH, H, bc, cI, I, bd, cJ, J, be, cK, cL, bf, cM, cN int32
	var cO, K, bg, cP, L, bh, cQ, N, bi, cR, O, bj, cS, P, bk, cT int32
	var Q, bl, cU, R, bm, cV, S, bn, cW, T, bo, cX, U, bp, cY, V int32
	var bq, cZ, W, br, c0, X, bs, c1, Y, bt, c2, Z, bu, c3, aa, bv int32
	var c4, ab, bw, c5, ac, bx, c6, ad, by, bz, bA, ae, af, c7, bB, bC int32
	var ag, d, e, c8, c9, da, db, bD, h, bE, dc, ah, bF, dd, ai, bG int32
	var de, aj, bH, df, ak, bI, dg, al, bJ, dh, am, bK, di, an, bL, dj int32
	var ao, bM, dk, ap, bN, dl, aq, bO, dm, ar, bP, dn, as, bQ, do, at int32
	var bR, dp, au, bS, dq, dr, bT, ds, dt, du, av, bU, dv, aw, bV, dw int32
	var ax, bW, dx, ay, bX, dy, az, bY, dz, aA, bZ, dA, aB, b0, dB, aC int32
	var b1, dC, aD, b2, dD, aE, b3, dE, aF, b4, dF, aG, b5, dG, aH, b6 int32
	var dH, aI, b7, dI, aJ, b8, dJ, aK, b9, dK, aL, ca, dL, aM, cb, dM int32
	var aN, cc, i, dN, dO, dP, dQ, cd, dR, aO, j, ce, cf, dS, cg, f int32
	var k, dT, dU, dV, aP, l, ch, ci, cj, ck, cl int32
	_, _ = dP, dV
	aQ = 0
	cm = m.G0
	b = cm - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aQ, int32(140))
	cn = m.G1
	base.MemoryCopy(m, b+64, cn+717584, int32(144))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aQ {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	dN = m.G13
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, i+104387, b)
	a = m.M
c:
	aP = 0
l:
	l = *(*int32)(unsafe.Add(a, uint32(b+208+aP)))
	if l == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	cj = aP + 4
	if cj != 140 {
		aP = cj
		goto l
	}
	ck = m.G1
	Fn5078(m, ck+56303, 1162, ck+1639)
	a = m.M
	cl = 0
m:
	m.G0 = b + 352
	return cl
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	dT = m.G13
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, k+104387, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	dQ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < cd {
		goto p
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = cd + 1
p:
	aO = 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(b+208+aO)))
	if j == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	dS = m.G5
	cg = aO + 4
	if cg != 140 {
		aO = cg
		goto q
	}
	cl = dS
	goto m
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if bE < 1073741824 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bF + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ah
t:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bG {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bG + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ai
u:
	de = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if de != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bH + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aj
w:
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if df != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bI {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bI + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ak
y:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dg != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bJ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bJ + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = al
A:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dh != 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bK {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bK + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = am
C:
	di = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if di != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bL {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bL + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
E:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dj != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ao
G:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dk != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ap
I:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dl != 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bO + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
K:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dm != 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bP {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bP + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ar
M:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dn != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bQ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bQ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = as
O:
	do = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if do != 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bR {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bR + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = at
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dp != 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bS {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bS + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = au
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dq != 0 {
		goto U
	}
	dr = m.G49
	bT = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bT {
		goto V
	}
	ds = m.G49
	*(*int32)(unsafe.Add(a, uint32(ds))) = bT + 1
V:
	dt = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if du != 0 {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = av
W:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dv != 0 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aw
Y:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dw != 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
aa:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dx != 0 {
		goto ac
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bX + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ay
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dy != 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dz != 0 {
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
ag:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dA != 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b0 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aB
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dB != 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aC
ak:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dC != 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
am:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dD != 0 {
		goto ao
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aE
ao:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dE != 0 {
		goto aq
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aF
aq:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dF != 0 {
		goto as
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aG
as:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dG != 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aH
au:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dH != 0 {
		goto aw
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b7 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aI
aw:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dI != 0 {
		goto ay
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aJ
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dJ != 0 {
		goto aA
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aK
aA:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dK != 0 {
		goto aC
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ca {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aL
aC:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dL != 0 {
		goto aE
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aM
aE:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aN
	goto b
g:
	co = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+87)))
	if cp&4 == 0 {
		goto aH
	}
	o = l2 << 2
	aS = l1 + o
	p = b + 64 + o
	q = 0
aI:
	r = q << 2
	aT = *(*int32)(unsafe.Add(a, uint32(l3+16+r)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if aU == 0 {
		goto aJ
	}
	s = b + 208 + o
	t = p + 4
	aV = aU
aK:
	cq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cq == aT {
		goto aL
	}
	aW = 4
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if aX != 0 {
		s = s + aW
		t = t + aW
		aV = aX
		goto aK
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	cr = m.G1
	cs = Fn5205(m, aT, b+64, p, b+348, cr+56344)
	a = m.M
	switch cs + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto aM
	}
i:
	a0 = q + 1
	if a0 != g {
		q = a0
		goto aI
	}
aN:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cw != 0 {
		goto aO
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a1 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
aO:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cx != 0 {
		goto aQ
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cy != 0 {
		goto aS
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = y
aS:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cz != 0 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = z
aU:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cA != 0 {
		goto aW
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cB != 0 {
		goto aY
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
aY:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cC != 0 {
		goto a0
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
a0:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cD != 0 {
		goto a2
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
a2:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cE != 0 {
		goto a4
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
a4:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cF != 0 {
		goto a6
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
a6:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cG != 0 {
		goto a8
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bb + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = G
a8:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cH != 0 {
		goto ba
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = H
ba:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cI != 0 {
		goto bc
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bd + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cJ != 0 {
		goto be
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = J
be:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cK != 0 {
		goto bg
	}
	cL = m.G49
	bf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < bf {
		goto bh
	}
	cM = m.G49
	*(*int32)(unsafe.Add(a, uint32(cM))) = bf + 1
bh:
	cN = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cN
bg:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cO != 0 {
		goto bi
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cP != 0 {
		goto bk
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bh + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
bk:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cQ != 0 {
		goto bm
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bi + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cR != 0 {
		goto bo
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cS != 0 {
		goto bq
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bk + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = P
bq:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cT != 0 {
		goto bs
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Q
bs:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cU != 0 {
		goto bu
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
bu:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cV != 0 {
		goto bw
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bn + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = S
bw:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cW != 0 {
		goto by
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bo {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bo + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = T
by:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cX != 0 {
		goto bA
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bp {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bp + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
bA:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cY != 0 {
		goto bC
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bq + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = V
bC:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cZ != 0 {
		goto bE
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+108))
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = br + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = W
bE:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c0 != 0 {
		goto bG
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = X
bG:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c1 != 0 {
		goto bI
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bt {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y
bI:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if c2 != 0 {
		goto bK
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
bK:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if c3 != 0 {
		goto bM
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aa
bM:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if c4 != 0 {
		goto bO
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ab
bO:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if c5 != 0 {
		goto bQ
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bx {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ac
bQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if c6 != 0 {
		goto bS
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+136))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ad
bS:
	if 0 < l2 {
		goto b
	}
	bz = (1 - l2) & 3
	if bz == 0 {
		ag = l2
		goto bU
	}
	bA = bz
	ae = l2
	af = b + 208 + l2<<2
bV:
	c7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if c7 == 0 {
		f = ae
		goto a
	}
	bB = ae + 1
	bC = bA + -1
	if bC != 0 {
		bA = bC
		ae = bB
		af = af + 4
		goto bV
	}
	ag = bB
bU:
	if uint32(l2+2) < 3 {
		goto b
	}
	d = ag
	e = b + 208 + ag<<2
bW:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c8 == 0 {
		f = d
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if c9 != 0 {
		goto bX
	}
	f = d + 1
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	goto g
aH:
	cu = m.G1
	cv = Fn5207(m, l3, b+64, b+208, l2, g, cu+56344, 1)
	a = m.M
	if cv < 0 {
		goto c
	}
	goto aN
aM:
	v = *(*int32)(unsafe.Add(a, uint32(aS+r)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
bZ:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+ct<<2))) = v
	goto i
aL:
	u = *(*int32)(unsafe.Add(a, uint32(aS+r)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto i
bX:
	da = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if da == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if db == 0 {
		goto o
	}
	bD = d + 4
	if bD != 1 {
		d = bD
		e = e + 16
		goto bW
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	dc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dc != 0 {
		goto t
	}
	goto h
	goto h
}
func Fn5787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, dM, b, bb, ag, bc, aC, bd, aD, be, aE, bf, dN, dO, aF, bg int32
	var aG, bh, aH, bi, ah, dP, dQ, dR, dS, dT, bj, bk, aI, aJ, dU, aK int32
	var aL, H, I, dV, dW, dX, dY, bl, d, e, bm, r, bn, dZ, d0, bo int32
	var d1, d2, d3, i, d4, O, d5, d6, aM, d7, d8, d9, bp, v, ea, eb int32
	var ec, ed, ee, aN, bq, br, bs, ef, P, bt, bu, bv, bw, eg, eh, bx int32
	var by, bz, bA, ei, bB, ej, bC, ek, el, j, em, Q, en, eo, aO, ep int32
	var eq, er, bD, w, es, et, eu, ev, ew, aP, bE, bF, bG, ex, R, bH int32
	var bI, ey, bJ, ez, bK, eA, eB, J, aQ, bL, bM, eC, eD, ai, eE, bN int32
	var eF, eG, u, eH, bO, eI, bP, eJ, eK, S, aj, bQ, eL, bR, eM, eN int32
	var aR, ak, s, eO, eP, eQ, eR, bS, bT, bU, bV, eS, eT, bW, bX, bY int32
	var bZ, b0, aS, b1, K, b2, b3, b4, b5, eU, eV, b6, b7, b8, b9, ca int32
	var cb, c, k, eW, cc, cd, ce, cf, aT, eX, cg, eY, aU, eZ, T, ch int32
	var ci, e0, e1, e2, cj, x, e3, e4, aV, aW, ck, cl, cm, cn, U, co int32
	var L, cp, e5, e6, f, cq, cr, cs, ct, cu, cv, cw, cx, e7, e8, cy int32
	var cz, cA, al, e9, cB, fa, aX, fb, V, cC, cD, fc, fd, fe, cE, y int32
	var ff, fg, aY, aZ, cF, cG, cH, cI, cJ, N, W, cK, am, cL, cM, cN int32
	var cO, cP, cQ, cR, g, a0, an, z, t, fh, fi, cS, fj, a1, cT, a2 int32
	var cU, a3, cV, a4, cW, cX, fk, fl, fm, cY, cZ, ao, h, c0, c1, fn int32
	var fo, c2, fp, a5, X, fq, fr, c3, c4, c5, ap, c6, c7, c8, c9, aq int32
	var ar, as, at, l, A, B, da, db, Y, Z, dc, dd, de, df, dg, dh int32
	var di, a6, a7, a8, a9, C, D, E, F, G, dj, dk, dl, dm, dn, do int32
	var dp, n, o, p, q, dq, aa, au, ab, ac, ad, dr, ds, dt, du, dv int32
	var dw, dx, dy, av, dz, dA, aw, dB, dC, ax, dD, dE, ae, ay, fs, ft int32
	var fu, az, dF, dG, aA, dH, dI, aB, dJ, dK, dL, af int32
	var fv, fw int64
	_, _ = dR, fu
	ba = 0
	dM = m.G0
	b = dM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bb = m.G1
	fv = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fw
	if l3 == ba {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto e
	}
	if ag == 0 {
		goto E
	}
	bc = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 50986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 21106
	dP = m.G13
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ah+104387, b)
	a = m.M
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	dL = m.G1
	Fn5516(m, dL+50946, 1688, dL+2659)
	a = m.M
	af = 0
g:
	m.G0 = b + 96
	return af
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dF {
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dG
	if dG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 50986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 21106
	fs = m.G13
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, ay+104387, b+32)
	a = m.M
	goto e
as:
	ae = I + 2
	goto c
at:
	ae = I + 3
	goto c
au:
	ae = l2 + aJ
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
av:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = m.G10
	d0 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[44])))
	if bn == dZ {
		goto aw
	}
	d1 = m.G38
	if bn != d1 {
		goto ax
	}
aw:
	d2 = Fn5674(m, d, bo)
	a = m.M
	i = d2
ay:
	if i != 0 {
		goto az
	}
	Y = 0
	Z = 1689
i:
	dc = 0
	n = Y
	o = Z
	p = dc
	q = dc
a:
	dq = m.G1
	Fn5516(m, dq+50946, o, dq+2659)
	a = m.M
	aa = n
	au = e
	ab = 0
	ac = p
	ad = q
aA:
	if ac == 0 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto r
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dt {
		goto s
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = du
	if du != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		goto t
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dw
	if dw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dx {
		goto H
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dy
	if dy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		goto u
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dA
	if dA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		af = ab
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dD {
		af = ab
		goto g
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		af = ab
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	af = ab
	goto g
I:
	bj = 3
	bk = l2 & bj
	if bk == bj {
		aL = l2
		goto aB
	}
	aI = b + 80 + l2<<2
	aJ = 0
aC:
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dU == 0 {
		goto au
	}
	aK = aJ + 1
	if bk^aK != 3 {
		aI = aI + 4
		aJ = aK
		goto aC
	}
	aL = l2 + aK
aB:
	if uint32(l2) < 3 {
		goto h
	}
	H = b + 80 + aL<<2
	I = aL
aD:
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if dV == 0 {
		ae = I
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if dW != 0 {
		goto aE
	}
	ae = I + 1
	goto c
ap:
	dS = m.G1
	dT = Fn5653(m, l3, bc, b+64, b+80, l2, ag, dS+50986)
	a = m.M
	if dT < 0 {
		goto e
	}
	goto I
E:
	if l2 != 3 {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bh + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	goto h
F:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bf + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	dN = m.G1
	dO = Fn5653(m, l3, bc, b+64, b+80, l2, ag, dN+50986)
	a = m.M
	if dO < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto I
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	goto F
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	goto G
aE:
	dX = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if dX == 0 {
		goto as
	}
	dY = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if dY == 0 {
		goto at
	}
	bl = I + 4
	if bl != 3 {
		H = H + 16
		I = bl
		goto aD
	}
	goto h
ax:
	d3 = m.Env.PyObject_GetItem(m, d, bo)
	a = m.M
	i = d3
	goto ay
J:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	n = dm
	o = dn
	p = do
	q = dp
	goto a
d:
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dj {
		n = D
		o = E
		p = F
		q = G
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	if dk != 0 {
		n = D
		o = E
		p = F
		q = G
		goto a
	}
	dl = C
	dm = D
	dn = E
	do = F
	dp = G
	goto J
w:
	C = a6
	D = 0
	E = a7
	F = a8
	G = a9
	goto d
K:
	di = 0
	a6 = dg
	a7 = dh
	a8 = di
	a9 = di
	goto w
L:
	a6 = dd
	a7 = de
	a8 = df
	a9 = 0
	goto w
az:
	d4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[45])))
	d5 = m.G5
	if O != d5 {
		goto aL
	}
	d6 = m.G5
	if i != d6 {
		goto j
	}
	P = 1
k:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if P == 0 {
		goto aM
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bw = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bx = 0
	by = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483645), bx)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto N
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if by != 0 {
		b0 = by
		goto O
	}
	Y = bx
	Z = 1690
	goto i
aO:
	ef = m.Env.PyUnicode_Equal(m, i, O)
	a = m.M
	P = base.B2i32(ef != 0)
	goto k
j:
	bp = 1689
	v = m.Env.PyObject_RichCompare(m, i, O, int32(2))
	a = m.M
	if v == 0 {
		dg = i
		dh = bp
		goto K
	}
	ea = m.G12
	if v == ea {
		goto P
	}
	eb = m.G11
	if v == eb {
		goto P
	}
	ec = m.G5
	if v != ec {
		goto aP
	}
P:
	ed = m.G12
	aN = base.B2i32(v == ed)
aQ:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bs = 0
	if bs <= aN {
		P = aN
		goto k
	}
	dd = i
	de = bp
	df = bs
	goto L
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d7 = m.G23
	if aM == d7 {
		goto j
	}
	d8 = m.G24
	if aM != d8 {
		goto aR
	}
	if i != O {
		goto j
	}
	P = 1
	goto k
aR:
	d9 = m.G25
	if aM != d9 {
		goto j
	}
	if i != O {
		goto aO
	}
	P = 1
	goto k
aP:
	ee = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aN = ee
	goto aQ
R:
	Y = 0
	Z = aQ
	goto i
x:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eW)+84))
	if cc&268435456 == 0 {
		goto aS
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
aT:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if ce <= 1073741823 {
		goto aU
	}
	l = c
	A = 0
	B = c
b:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = da + 1
aV:
	aa = A
	au = l
	ab = l
	ac = B
	ad = k
	goto aA
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cb + 1
aX:
	c = e
	k = s
	goto x
S:
	n = ca
	o = 1693
	p = 0
	q = s
	goto a
T:
	if b3 == 0 {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	b5 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b6 = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, eV, b+64, int32(-2147483645), b6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if b7 == 0 {
		ca = b6
		goto S
	}
	c = b7
	k = s
	goto x
aZ:
	Y = bW
	Z = 1695
	goto i
a0:
	aS = 0
	if 1073741823 < aj {
		n = aS
		o = aQ
		p = aS
		q = aS
		goto a
	}
	b1 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	K = 0
	b2 = 1692
	if b1 != 0 {
		n = K
		o = b2
		p = K
		q = K
		goto a
	}
	dl = u
	dm = K
	dn = b2
	do = K
	dp = K
	goto J
O:
	c = b0
	k = 0
	goto x
aM:
	ei = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[49])))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bC == 0 {
		goto a1
	}
	ek = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, r, bB)
	a = m.M
	j = ek
a2:
	if j != 0 {
		goto a3
	}
	Y = 0
	Z = 1691
	goto i
a1:
	el = m.Env.PyObject_GetAttr(m, r, bB)
	a = m.M
	j = el
	goto a2
a3:
	em = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[50])))
	en = m.G5
	if Q != en {
		goto a4
	}
	eo = m.G5
	if j != eo {
		goto l
	}
	R = 1
m:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if R == 0 {
		goto a5
	}
	ey = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[51])))
	ez = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bK == 0 {
		goto a6
	}
	eA = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, r, bJ)
	a = m.M
	J = eA
a7:
	aQ = 1692
	if J == 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if J != eC {
		goto a8
	}
	eE = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[52])))
	if ai == 0 {
		goto a9
	}
	eF = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	u = eF
ba:
	if u == 0 {
		goto R
	}
	eH = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[53])))
	eI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bP == 0 {
		goto bb
	}
	eJ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, u, bO)
	a = m.M
	S = eJ
bc:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if S == 0 {
		goto a0
	}
	if 1073741823 < aj {
		s = S
		goto y
	}
	bQ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		s = S
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	s = S
y:
	eO = m.G12
	if s == eO {
		goto X
	}
	eP = m.G11
	if s == eP {
		goto X
	}
	eQ = m.G5
	if s != eQ {
		goto bd
	}
X:
	eR = m.G12
	b3 = base.B2i32(s == eR)
	goto T
be:
	ex = m.Env.PyUnicode_Equal(m, j, Q)
	a = m.M
	R = base.B2i32(ex != 0)
	goto m
l:
	bD = 1691
	w = m.Env.PyObject_RichCompare(m, j, Q, int32(2))
	a = m.M
	if w == 0 {
		dg = j
		dh = bD
		goto K
	}
	es = m.G12
	if w == es {
		goto Y
	}
	et = m.G11
	if w == et {
		goto Y
	}
	eu = m.G5
	if w != eu {
		goto bf
	}
Y:
	ev = m.G12
	aP = base.B2i32(w == ev)
bg:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto Z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	bG = 0
	if aP < bG {
		dd = j
		de = bD
		df = bG
		goto L
	}
	R = aP
	goto m
a4:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ep = m.G23
	if aO == ep {
		goto l
	}
	eq = m.G24
	if aO != eq {
		goto bh
	}
	if j != Q {
		goto l
	}
	R = 1
	goto m
bh:
	er = m.G25
	if aO != er {
		goto l
	}
	if j != Q {
		goto be
	}
	R = 1
	goto m
bf:
	ew = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aP = ew
	goto bg
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bV = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bW = 0
	bX = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483645), bW)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if bX == 0 {
		goto aZ
	}
	b0 = bX
	goto O
a6:
	eB = m.Env.PyObject_GetAttr(m, r, bJ)
	a = m.M
	J = eB
	goto a7
a8:
	eL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[51])))
	if ai == 0 {
		goto bj
	}
	eM = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, r, bR)
	a = m.M
	aR = eM
bk:
	ak = 0
	if aR == ak {
		n = ak
		o = aQ
		p = ak
		q = ak
		goto a
	}
	s = aR
	goto y
a9:
	eG = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	u = eG
	goto ba
bb:
	eK = m.Env.PyObject_GetAttr(m, u, bO)
	a = m.M
	S = eK
	goto bc
bj:
	eN = m.Env.PyObject_GetAttr(m, r, bR)
	a = m.M
	aR = eN
	goto bk
bd:
	bS = 0
	bT = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bS <= bT {
		b3 = bT
		goto T
	}
	ca = bS
	goto S
ab:
	n = 0
	o = db
	p = c
	q = k
	goto a
ac:
	db = 1699
	goto ab
n:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	l = ar
	A = as
	B = at
	goto b
aS:
	eX = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[55])))
	if cc&33554432 == 0 {
		goto bl
	}
	eY = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[56])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aU, eZ)
	a = m.M
	if T == 0 {
		goto bm
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		x = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ch + 1
	x = T
ad:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e4 = m.G22
	if e3 == e4 {
		goto bn
	}
	U = x
	co = b + 68
	L = 0
	cp = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	f = Fn5509(m, U, co, cp)
	a = m.M
	if L == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto ae
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ae:
	cu = 0
	if f != 0 {
		goto bp
	}
	n = cu
	o = 1699
	p = c
	q = k
	goto a
aU:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	aT = 0
	if cf == aT {
		aq = e
		ar = c
		as = aT
		at = c
		goto n
	}
	l = c
	A = aT
	B = c
	goto b
A:
	z = a0
	t = 0
B:
	if an != 0 {
		goto bq
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = m.G37
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fh != fi {
		goto br
	}
	if cS <= z {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(fj+z<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cT < 1073741824 {
		a3 = a1
		cV = cT
		goto af
	}
	a4 = a1
ag:
	ao = z + 1
	h = a4
bs:
	if t == 0 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	fn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+87)))
	if fo&2 == 0 {
		z = ao
		t = h
		goto B
	}
	c2 = 1701
	fp = m.Env.PyObject_Size(m, h)
	a = m.M
	switch fp + 1 {
	case 0:
		C = g
		D = h
		E = c2
		F = f
		G = k
		goto d
	default:
		z = ao
		t = h
		goto B
	case 2:
		goto bt
	}
bl:
	fa = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[58])))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, cg, aX, fb)
	a = m.M
	if V == 0 {
		goto bu
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		y = V
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cC + 1
	y = V
ah:
	ff = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fg = m.G22
	if ff == fg {
		goto bv
	}
	cJ = b + 68
	N = 0
	W = y
	cK = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	am = Fn5509(m, W, cJ, cK)
	a = m.M
	if N == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cN {
		goto ai
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	if cO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	if am != 0 {
		goto bx
	}
	n = 0
	o = 1707
	p = c
	q = k
	goto a
bm:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto by
	}
	e0 = m.G17
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, ci, e1)
	a = m.M
	if e2 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cj = Fn5519(m, aU)
	a = m.M
	if cj == 0 {
		goto ac
	}
	x = cj
	goto ad
bn:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ck {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ck + 1
bz:
	cl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cl + 1
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cm {
		goto aj
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cn
	if cn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	U = aV
	co = b + 64
	L = aW
	cp = 3
	goto bo
bp:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e7 = m.G37
	if cx == e7 {
		goto bB
	}
	e8 = m.G32
	if cx != e8 {
		goto bC
	}
bB:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		g = f
		a0 = cy
		an = cy
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cz + 1
	cA = 0
	g = f
	a0 = cA
	an = cA
	goto A
bC:
	al = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if al == 0 {
		n = cu
		o = 1700
		p = f
		q = k
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e9)+112))
	if cB != 0 {
		g = al
		a0 = -1
		an = cB
		goto A
	}
	a6 = al
	a7 = 1700
	a8 = f
	a9 = k
	goto w
al:
	db = 1707
	goto ab
bu:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bD
	}
	fc = m.G17
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cD, fd)
	a = m.M
	if fe == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cE = Fn5519(m, aX)
	a = m.M
	if cE == 0 {
		goto al
	}
	y = cE
	goto ah
bv:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cF {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cF + 1
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cG + 1
bF:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		goto am
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	cJ = b + 64
	N = aZ
	W = aY
	cK = 2
	goto bw
bx:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(cP <= 1073741823) {
		l = e
		A = 0
		B = c
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	cR = 0
	if cQ != 0 {
		l = e
		A = cR
		B = c
		goto b
	}
	aq = am
	ar = e
	as = cR
	at = c
	goto n
bG:
	c5 = 0
	ap = Fn5647(m, h, c5, c5)
	a = m.M
	if ap != 0 {
		goto bH
	}
	C = g
	D = h
	E = 1704
	F = f
	G = k
	goto d
o:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if cY <= 1073741823 {
		goto bI
	}
	l = e
	A = t
	B = f
	goto b
bq:
	cW = m.T0[an].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cW != 0 {
		ao = z
		h = cW
		goto bs
	}
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto o
	}
	fk = m.G27
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn5540(m, cX, fl)
	a = m.M
	if fm != 0 {
		goto bJ
	}
	C = g
	D = t
	E = 1700
	F = f
	G = k
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV + 1
	a4 = a3
	goto ag
br:
	if cS <= z {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cU {
		a4 = a2
		goto ag
	}
	a3 = a2
	cV = cU
	goto af
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bI:
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ == 0 {
		aq = g
		ar = e
		as = t
		at = f
		goto n
	}
	l = e
	A = t
	B = f
	goto b
bt:
	a5 = 0
	X = Fn5647(m, h, a5, a5)
	a = m.M
	if X == a5 {
		C = g
		D = h
		E = c2
		F = f
		G = k
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+84))
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if fr&268435456 == 0 {
		z = ao
		t = h
		goto B
	}
	goto bG
bH:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(c8 <= 1073741823) {
		l = ap
		A = h
		B = f
		goto b
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		l = ap
		A = h
		B = f
		goto b
	}
	aq = g
	ar = ap
	as = h
	at = f
	goto n
}
func Fn5792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dC, b, aN, dD, W, aO, au, aP, av, aQ, dE, dF, aw, aR, ax, aS int32
	var X, dG, dH, dI, dJ, dK, aT, ay, az, aU, dL, aV, aW, aA, x, y int32
	var dM, dN, dO, dP, aX, z, c, Y, aY, dQ, aB, dR, I, aZ, a0, dS int32
	var dT, dU, a1, n, a2, dV, dW, a3, dX, dY, dZ, Z, d0, d1, aa, aC int32
	var a4, a5, a6, a7, J, a8, a9, ba, d2, d3, d4, ab, bb, bc, aD, bd int32
	var be, bf, bg, o, d5, bh, d6, bi, d7, d8, p, bj, bk, bl, bm, d9 int32
	var bn, ea, bo, eb, ec, g, h, bp, ed, ee, r, q, bq, aE, br, bs int32
	var bt, bu, ef, bv, bw, s, eg, bx, by, bz, d, eh, bA, bB, t, bC int32
	var bD, bE, ac, ei, u, bF, ej, ad, aF, bG, bH, bI, bJ, K, A, bK int32
	var bL, bM, L, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ae, ek, aG, v int32
	var el, bW, aH, bX, aI, bY, em, w, e, f, bZ, b0, en, eo, b1, ep int32
	var eq, er, B, es, et, C, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, eu, ce, ev, cf, ew, cg, ch, ci, D, E, F, G, ex, cj int32
	var ey, ez, eA, ck, eB, eC, eD, eE, l, cl, cm, cn, co, eF, eG, eH int32
	var eI, eJ, aJ, cp, cq, eK, aK, cr, af, cs, ct, cu, cv, N, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ag, cH, cI, cJ, cK, cL, aL int32
	var cM, cN, aM, eL, eM, cO, eN, eO, eP, eQ, H, cP, cQ, cR, cS, cT int32
	var cU, eR, eS, cV, cW, eT, eU, i, cX, cY, eV, eW, eX, eY, eZ, cZ int32
	var O, c0, c1, c2, c3, c4, j, k, c5, c6, c7, c8, c9, ah, ai, aj int32
	var ak, al, am, da, db, dc, P, dd, de, df, an, dg, dh, di, dj, ao int32
	var dk, dl, dm, Q, R, S, T, dn, do, dp, dq, dr, ds, ap, dt, du int32
	var aq, dv, dw, U, ar, e0, e1, e2, as, dx, dy, at, dz, dA, dB, V int32
	var e3 int64
	_, _, _ = dI, eX, e2
	dC = m.G0
	b = dC - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aN = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dD
	e3 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	if l3 == 0 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto H
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto I
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 21106
	dG = m.G13
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, X+104387, b+16)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		goto i
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	dB = m.G1
	Fn5516(m, dB+66022, 1754, dB+2659)
	a = m.M
	V = 0
f:
	m.G0 = b + 112
	return V
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 21106
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ar+104387, b+48)
	a = m.M
	goto d
am:
	U = x + 2
	goto c
an:
	U = x + 3
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	aY = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[55])))
	aB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
	dR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aB, dR)
	a = m.M
	if I == Y {
		goto ao
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		n = I
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ + 1
	n = I
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = m.G10
	dW = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[61])))
	if a2 == dV {
		goto ap
	}
	dX = m.G38
	if a2 != dX {
		goto aq
	}
ap:
	dY = Fn5674(m, z, a3)
	a = m.M
	Z = dY
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if Z != 0 {
		goto as
	}
	c6 = 0
	c7 = n
	c8 = 1765
at:
	c9 = 0
	ah = c6
	ai = c7
	aj = c9
	ak = c9
	al = c8
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	dc = ak
	P = ai
	dd = aj
	de = ah
	df = al
au:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dh
	if dh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if P == 0 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto m
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dj
	if dj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	if dl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	dm = m.G1
	Fn5516(m, dm+66022, df, dm+2659)
	a = m.M
	Q = dc
	R = 0
	S = dd
	T = de
av:
	if S == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dp {
		goto p
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dq
	if dq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dr {
		goto q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ds
	if ds != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		goto r
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = du
	if du != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		V = R
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dv {
		V = R
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw
	if dw != 0 {
		V = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = R
	goto f
K:
	aT = (2 - l2) & 3
	if aT == 0 {
		aA = l2
		goto aw
	}
	ay = l2
	az = b + 72 + l2<<2
	aU = aT
ax:
	dL = *(*int32)(unsafe.Add(a, uint32(az)))
	if dL == 0 {
		U = ay
		goto c
	}
	aV = ay + 1
	aW = aU + -1
	if aW != 0 {
		ay = aV
		az = az + 4
		aU = aW
		goto ax
	}
	aA = aV
aw:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = aA
	y = b + 72 + aA<<2
ay:
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if dM == 0 {
		U = x
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dN != 0 {
		goto az
	}
	U = x + 1
	goto c
aj:
	dJ = m.G1
	dK = Fn5653(m, l3, aO, b+80, b+72, l2, W, dJ+66062)
	a = m.M
	if dK < 0 {
		goto d
	}
	goto K
H:
	if l2 != 2 {
		goto al
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto g
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	dE = m.G1
	dF = Fn5653(m, l3, aO, b+80, b+72, l2, W, dE+66062)
	a = m.M
	if dF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto K
ak:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto I
az:
	dO = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dO == 0 {
		goto am
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dP == 0 {
		goto an
	}
	aX = x + 4
	if aX != 2 {
		x = aX
		y = y + 16
		goto ay
	}
	goto g
L:
	c5 = 0
	c6 = c5
	c7 = c5
	c8 = 1765
	goto at
ao:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aE
	}
	dS = m.G17
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, a0, dT)
	a = m.M
	if dU == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a1 = Fn5519(m, aB)
	a = m.M
	if a1 == 0 {
		goto L
	}
	n = a1
	goto J
aq:
	dZ = m.Env.PyObject_GetItem(m, z, a3)
	a = m.M
	Z = dZ
	goto ar
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d1 = m.G22
	if d0 == d1 {
		goto aF
	}
	J = n
	a8 = 0
	a9 = b + 84
	ba = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	d4 = Fn5509(m, J, a9, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		goto aH
	}
	bj = 0
	bk = 1765
aI:
	bl = 0
	dc = 0
	P = bl
	dd = bj
	de = bl
	df = bk
	goto au
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a4 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4 + 1
aJ:
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto O
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	J = aC
	a8 = aa
	a9 = b + 80
	ba = 3
	goto aG
aL:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	d9 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[63])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bo == bm {
		goto aM
	}
	eb = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	g = eb
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	h = 1768
	if g != 0 {
		goto aO
	}
	j = 0
	k = h
a:
	ah = 0
	ai = j
	aj = o
	ak = p
	al = k
	goto j
aH:
	d5 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[64])))
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bi == 0 {
		goto aP
	}
	d7 = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, o, bh)
	a = m.M
	p = d7
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto aL
	}
	bj = o
	bk = 1766
	goto aI
aP:
	d8 = m.Env.PyObject_GetAttr(m, o, bh)
	a = m.M
	p = d8
	goto aQ
aM:
	ec = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	g = ec
	goto aN
P:
	Q = p
	R = i
	S = o
	T = i
	goto av
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	r = 0
	q = m.Env.PyObject_VectorcallMethod(m, ee, b+80, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto t
	}
	aE = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		bs = aE
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto t
	}
	bs = br
aS:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if q == bu {
		j = r
		k = h
		goto a
	}
	ef = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[66])))
	s = m.Env.X_PyType_Lookup(m, bv, bw)
	a = m.M
	if s == 0 {
		goto aT
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eg)+136))
	if bx != 0 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		d = s
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = by + 1
	d = s
Q:
	eh = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[67])))
	t = m.Env.X_PyType_Lookup(m, bA, bB)
	a = m.M
	if t == 0 {
		goto aV
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+136))
	if bD != 0 {
		goto aW
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	u = t
	bF = bC
aY:
	ej = m.G22
	if bF == ej {
		goto aZ
	}
	K = u
	A = 0
	bK = b + 84
	bL = -2147483648
a0:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	L = Fn5509(m, K, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	if A == bM {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	if L == bR {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = ek
a1:
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	if v == 0 {
		goto a2
	}
	el = m.G5
	if v != el {
		goto a3
	}
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bW != 0 {
		aG = bW
		goto a1
	}
	aH = 0
	w = aH
	e = aH
	f = aH
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
a5:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	en = m.G10
	eo = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[68])))
	if b0 == en {
		goto a6
	}
	ep = m.G38
	if b0 != ep {
		goto a7
	}
a6:
	eq = Fn5674(m, z, b1)
	a = m.M
	B = eq
a8:
	if B == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	C = m.Env.PyObject_VectorcallMethod(m, et, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	if C == b6 {
		goto h
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	if f == b7 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	eu = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[70])))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if cf != 0 {
		goto ba
	}
	ew = m.Env.PyObject_Call(m, d, ce, int32(0))
	a = m.M
	H = ew
W:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto X
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if H != 0 {
		goto bb
	}
	ah = C
	ai = 0
	aj = o
	ak = p
	al = h
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
bc:
	if i != 0 {
		goto bd
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cY + 64835
	eV = m.G35
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, cY+5851, b)
	a = m.M
	j = 0
	k = 1771
	goto a
aT:
	eT = m.G4
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetObject(m, eU, bw)
	a = m.M
	j = r
	k = h
	goto a
aU:
	bz = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, s, q, bv)
	a = m.M
	if bz == 0 {
		j = r
		k = h
		goto a
	}
	d = bz
	goto Q
v:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		j = r
		k = h
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		j = r
		k = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = r
	k = h
	goto a
aV:
	eR = m.G4
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetObject(m, eS, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto v
aW:
	ac = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, t, q, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	if ac == 0 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	u = ac
	bF = ei
	goto aY
aZ:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bG + 1
be:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto Y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	K = ad
	A = aF
	bK = b + 80
	bL = 1
	goto a0
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bX + 1
bg:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bY {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bY + 1
bh:
	em = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	e = em
	f = aI
	goto a4
a7:
	er = m.Env.PyObject_GetItem(m, z, b1)
	a = m.M
	B = er
	goto a8
Z:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	i = cT
	goto b
ba:
	eL = m.G1
	eM = m.Env.Py_EnterRecursiveCall(m, eL+8445)
	a = m.M
	if eM != 0 {
		goto aa
	}
	cO = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, d, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cO != 0 {
		H = cO
		goto W
	}
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		goto aa
	}
	eO = m.G1
	eP = m.G18
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+40250)
	a = m.M
aa:
	H = 0
	goto W
h:
	ci = m.G1
	Fn5516(m, ci+66022, 1769, ci+2659)
	a = m.M
	Fn5668(m, ae, b+108, b+104, b+100)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	G = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if G == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ex)+64))
	if cj != 0 {
		goto bi
	}
	ey = m.Env.PyObject_Call(m, d, G, int32(0))
	a = m.M
	l = ey
ab:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if l == 0 {
		goto z
	}
	eF = m.G12
	if l == eF {
		goto ae
	}
	eG = m.G11
	if l == eG {
		goto ae
	}
	eH = m.G5
	if l != eH {
		goto bj
	}
ae:
	eI = m.G12
	aJ = base.B2i32(l == eI)
bk:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	if aJ < 0 {
		goto z
	}
	if aJ != 0 {
		goto bl
	}
	eK = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5541(m, eK, D, E, F)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
z:
	cr = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = w
	if af == 0 {
		goto A
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	N = 0
	if e == N {
		j = N
		k = h
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		j = N
		k = h
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		j = N
		k = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = N
	k = h
	goto a
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
bl:
	if D == 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if E == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	if F == cD {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = w
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	if ag == cH {
		goto F
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	if f == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aL = 0
	if e == aL {
		i = aL
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		i = aL
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	aM = 0
	if cN == aM {
		cT = aM
		cU = e
		goto Z
	}
	i = aM
	goto b
bi:
	ez = m.G1
	eA = m.Env.Py_EnterRecursiveCall(m, ez+8445)
	a = m.M
	if eA != 0 {
		goto ag
	}
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, d, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		l = ck
		goto ab
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto ag
	}
	eC = m.G1
	eD = m.G18
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+40250)
	a = m.M
ag:
	l = 0
	goto ab
bj:
	eJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aJ = eJ
	goto bk
bb:
	cR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cR {
		i = C
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cS
	if cS != 0 {
		i = C
		goto b
	}
	cT = C
	cU = H
	goto Z
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cZ = 0
	O = m.Env.PyObject_VectorcallMethod(m, eZ, b+80, int32(-2147483644), cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto ah
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if O == 0 {
		ah = i
		ai = cZ
		aj = o
		ak = p
		al = 1771
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c4 + 1
	goto P
}
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, ea, b, bA, aK, aL, bB, aM, bC, aN, bD, eb, ec, bE, ed, bF int32
	var ee, bG, aO, bH, ef, ab, bI, aP, eg, ac, eh, ei, ej, ad, bJ, bK int32
	var ae, bL, bM, af, bN, aQ, aR, aS, bO, ek, bP, el, bQ, aT, em, ag int32
	var bR, x, d, en, ah, eo, ep, eq, I, er, bS, bT, bU, es, et, eu int32
	var ai, bV, bW, aj, bX, bY, bZ, b0, b1, b2, b3, ev, aU, b4, ew, ex int32
	var aV, ey, aW, b5, ez, eA, aX, b6, aY, b7, eB, aZ, b8, eC, eD, a0 int32
	var eE, a1, b9, eF, eG, a2, ca, a3, cb, cc, cd, ce, cf, cg, eH, f int32
	var e, g, ch, eI, eJ, eK, a4, ci, cj, eL, ck, J, a5, cl, c, cm int32
	var cn, eM, eN, co, eO, eP, eQ, eR, a6, cp, cq, K, cr, p, eS, eT int32
	var a7, cs, eU, ct, a8, q, eV, eW, eX, eY, eZ, ak, cu, cv, e0, e1 int32
	var T, cw, cx, cy, L, cz, cA, e2, e3, e4, e5, U, a9, cB, cC, e6 int32
	var cD, e7, e8, e9, fa, fb, cE, fc, cF, fd, V, al, N, fe, ff, r int32
	var cG, cH, cI, ba, fg, cJ, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, am, an, O, fs, ft, s, cK, cL, bb, fu, cM, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, fF, ao, bc, P, y, cN, cO, fG, fH, fI int32
	var cP, cQ, cR, cS, fJ, fK, bd, Q, cT, R, cU, cV, fL, fM, t, be int32
	var cW, cX, bf, fN, cY, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var ap, bg, u, cZ, c0, fZ, f0, f1, bh, bi, bj, bk, c1, c2, c3, c4 int32
	var c5, c6, c7, bl, bm, v, f2, f3, f4, n, c8, c9, da, f5, f6, f7 int32
	var bn, bo, bp, bq, db, aq, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, w, f8, f9, ga, o, dn, do, dp, gb, gc, gd, br, bs, bt, bu int32
	var dq, ar, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, z, A, B, C, D, E, as, W, at, au, av, aw, ax, dG, dH int32
	var ay, az, aA, aB, aC, aD, dI, dJ, F, aE, aF, G, H, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, bv, bw, bx, by, bz, dU, h, i, j int32
	var k, l, dV, dW, dX, dY, dZ, d0, d1, d2, aG, d3, d4, aH, d5, d6 int32
	var aI, d7, d8, X int32
	var ge, gf int64
	var gg, gh, gi, Y, Z, S, gj, gk, aJ, d9 float64
	_, _, _, _ = ej, er, eu, eR
	aa = 0
	ea = m.G0
	b = ea - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bA = m.G1
	ge = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gf
	if l3 == aa {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto j
	}
	if aK == 0 {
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
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 52772
	er = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto av
	}
	bS = I + 4536
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 1 {
		goto ax
	}
	bT = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	if l2 < 1 {
		goto az
	}
	bU = I + 21106
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	es = m.G13
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, I+104387, b)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	bZ = m.G1
	Fn6406(m, bZ+52748, 2182, bZ+1553)
	a = m.M
	X = 0
e:
	m.G0 = b + 112
	return X
a:
	if h == 0 {
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto m
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dZ {
		goto o
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d0
	if d0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d1 {
		goto p
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d2
	if d2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		X = j
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		X = j
		goto e
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		X = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	X = j
	goto e
s:
	dU = m.G1
	Fn6406(m, dU+52748, bx, dU+1553)
	a = m.M
	h = bv
	i = bw
	j = 0
	k = by
	l = bz
	goto a
H:
	bv = dQ
	bw = 0
	bx = dR
	by = dS
	bz = dT
	goto s
I:
	if b3 == 0 {
		goto aB
	}
	ev = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[74])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b4 {
		aV = aU
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b4 + 1
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[74])))
	aV = ex
aC:
	ey = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[75])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b5 {
		aX = aW
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b5 + 1
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[75])))
	aX = eA
aD:
	b6 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[76])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= b7 {
		f = aV
		e = aX
		g = aY
		goto J
	}
	cc = aV
	cd = b7
	ce = b6 + 851296
	cf = aX
	cg = aY
aE:
	*(*int32)(unsafe.Add(a, uint32(cg))) = cd + 1
	eH = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cc
	e = cf
	g = eH
J:
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eI = m.G23
	if ch != eI {
		goto aF
	}
	gg = *(*float64)(unsafe.Add(a, uint32(ah)+8))
	Y = gg
K:
	if base.F64_ne(Y, float64(-1)) != 0 {
		goto L
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto L
	}
	dQ = f
	dR = 2202
	dS = e
	dT = g
	goto H
aG:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if b0 <= b1 {
		b3 = b1
		goto I
	}
	b2 = 0
	dQ = b0
	dR = 2193
	dS = b2
	dT = b2
	goto H
f:
	en = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == en {
		goto M
	}
	eo = m.G11
	if x == eo {
		goto M
	}
	ep = m.G5
	if x != ep {
		goto aG
	}
M:
	eq = m.G12
	b3 = base.B2i32(x == eq)
	goto I
D:
	switch l2 + -1 {
	case 0:
		aQ = 0
		aR = aa
		goto N
	case 1:
		bM = aa
		goto O
	case 2:
		goto aH
	default:
		goto au
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK
	if bK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto d
E:
	eb = m.G1
	ec = Fn6510(m, l3, l1+l2<<2, b+80, b+96, l2, aK, eb+52772)
	a = m.M
	if ec < 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bE != 0 {
		aO = bE
		goto aI
	}
	ed = m.G11
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bF {
		goto aJ
	}
	ee = m.G11
	*(*int32)(unsafe.Add(a, uint32(ee))) = bF + 1
aJ:
	bG = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	aO = bG
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH != 0 {
		aP = bH
		goto aK
	}
	ef = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[77])))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bI + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	aP = ab
aK:
	if l2 != 0 {
		x = aO
		d = aP
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eg != 0 {
		x = aO
		d = aP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 52772
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 104795
	eh = m.G13
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ac+104387, b+48)
	a = m.M
	goto j
F:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	goto E
G:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	goto F
at:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	goto G
N:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	if aQ != 0 {
		aT = aQ
		goto aQ
	}
	ek = m.G11
	bP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bP {
		goto aR
	}
	el = m.G11
	*(*int32)(unsafe.Add(a, uint32(el))) = bP + 1
aR:
	bQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	aT = bQ
aQ:
	if aR != 0 {
		x = aT
		d = aR
		goto f
	}
	em = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[77])))
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bR + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	x = aT
	d = ag
	goto f
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bN + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	aQ = af
	aR = bM
	goto N
aH:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	bM = ae
	goto O
av:
	bS = I + 5039
	goto aw
ax:
	bT = 1
	goto ay
az:
	bU = I + 104795
	goto aA
aB:
	eB = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[78])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b8 {
		a0 = aZ
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b8 + 1
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[78])))
	a0 = eD
aV:
	eE = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[79])))
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b9 {
		a2 = a1
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b9 + 1
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[79])))
	a2 = eG
aW:
	ca = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[80])))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		f = a0
		e = a2
		g = a3
		goto J
	}
	cc = a0
	cd = cb
	ce = ca + 851300
	cf = a2
	cg = a3
	goto aE
aF:
	eJ = m.G24
	if ch == eJ {
		gh = m.Env.PyLong_AsDouble(m, ah)
		a = m.M
		Y = gh
		goto K
	}
	gi = Fn6617(m, ah)
	a = m.M
	Y = gi
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		cj = a4
		goto aX
	}
	ci = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	cj = ci
aX:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= eL {
		goto aY
	}
	bd = cj
	Q = 0
	d9 = Y
aZ:
	if 1073741823 < bd {
		goto P
	}
	cT = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	R = m.Env.PyFloat_FromDouble(m, d9)
	a = m.M
	if R != 0 {
		goto a0
	}
	bv = f
	bw = Q
	bx = 2211
	by = e
	bz = g
	goto s
g:
	if F == 0 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto u
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	bv = f
	bw = aE
	bx = aF
	by = e
	bz = g
	goto s
Q:
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		F = az
		aE = aA
		aF = aB
		G = aC
		H = aD
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		F = az
		aE = aA
		aF = aB
		G = aC
		H = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	F = az
	aE = aA
	aF = aB
	G = aC
	H = aD
	goto g
w:
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto R
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if as == 0 {
		F = at
		aE = au
		aF = av
		G = aw
		H = ax
		goto g
	}
	ay = as
	az = at
	aA = au
	aB = av
	aC = aw
	aD = ax
	goto Q
b:
	as = z
	W = e
	at = A
	au = B
	av = C
	aw = D
	ax = E
	goto w
S:
	dF = 0
	z = dF
	A = dF
	B = c
	C = dC
	D = dD
	E = dE
	goto b
T:
	dC = dA
	dD = dB
	dE = 0
	goto S
U:
	dA = dz
	dB = 0
	goto T
x:
	f8 = m.G5
	if c != f8 {
		o = c
		goto a1
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[81])))
	o = ga
a1:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dn + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	do = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	dp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	gb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = 25
	bs = 31
	bt = 2
	bu = 7
	dq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ar = Fn6531(m, b+80, 3, gb+gc+gd, dp<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(dp)>>(uint(bt)%32))&bu|(do<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(do)>>(uint(bt)%32))&bu)|(dq<<(uint(br)%32)>>(uint(bs)%32)+int32(uint32(dq)>>(uint(bt)%32))&bu))
	a = m.M
	if ar != 0 {
		goto a3
	}
	z = w
	A = r
	B = c
	C = al
	D = 0
	E = o
	goto b
V:
	dm = 0
	z = dm
	A = dk
	B = c
	C = dl
	D = dm
	E = K
	goto b
y:
	f2 = m.G5
	if c != f2 {
		n = c
		goto a4
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[81])))
	n = f4
a4:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c8 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	da = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	db = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aq = Fn6531(m, b+80, 3, f5+f6+f7, da<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(da)>>(uint(bp)%32))&bq|(c9<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(c9)>>(uint(bp)%32))&bq)|(db<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(db)>>(uint(bp)%32))&bq))
	a = m.M
	if aq != 0 {
		goto a6
	}
	z = n
	A = 0
	B = c
	C = an
	D = v
	E = s
	goto b
z:
	dC = bl
	dD = 0
	dE = bm
	goto S
aY:
	ck = 0
	J = ck
	a5 = e + 16
	Z = Y
	cl = ck
a7:
	c = *(*int32)(unsafe.Add(a, uint32(a5)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a8:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = m.G25
	if cn == eM {
		goto W
	}
	eN = m.G5
	if c == eN {
		goto W
	}
	co = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 21491
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO
	eP = m.G13
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, co+21069, b+32)
	a = m.M
	a6 = 0
	z = c
	A = a6
	B = J
	C = 2203
	D = a6
	E = a6
	goto b
a9:
	fK = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = fK
	Q = c
	d9 = aJ
	goto aZ
W:
	if J == 0 {
		goto A
	}
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	K = 0
	cr = 2204
	p = m.Env.PyFloat_FromDouble(m, base.F64_abs(Z))
	a = m.M
	if p == K {
		dz = cr
		goto U
	}
	eS = m.G5
	if f == eS {
		goto X
	}
	eT = m.G5
	if p == eT {
		goto X
	}
	S = *(*float64)(unsafe.Add(a, uint32(p)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(a7) {
		goto ba
	}
	cs = 1
	eU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_lt(S, base.F64_convert_i32_s(eU*(cs-a7&3))) != 0 {
		L = cs
		goto c
	}
B:
	L = 0
c:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if L == 0 {
		goto bb
	}
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[82])))
	if c == e3 {
		goto bc
	}
	e4 = m.G5
	if c == e4 {
		goto C
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e5 != 1 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = U & 32
	cB = int32(uint32(U)>>2) & 7
	if cB == 1 {
		goto bd
	}
	if cB != 2 {
		goto be
	}
	if a9 == 0 {
		goto bf
	}
	if U&64 != 0 {
		goto bg
	}
	cC = 28
bh:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+cC))))
	V = e6
h:
	if V != 66 {
		goto C
	}
bc:
	al = 2206
	N = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if N == 0 {
		bl = al
		bm = K
		goto z
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[83])))
	r = m.Env.PyObject_Format(m, N, ff)
	a = m.M
	if r != 0 {
		goto bi
	}
	cG = 0
	z = N
	A = cG
	B = c
	C = al
	D = cG
	E = K
	goto b
Z:
	cy = 0
	z = p
	A = cy
	B = c
	C = cr
	D = cx
	E = cy
	goto b
i:
	cw = 0
	if cw <= T {
		L = T
		goto c
	}
	cx = cw
	goto Z
X:
	e0 = m.Env.PyObject_RichCompare(m, p, f, int32(0))
	a = m.M
	e1 = Fn6533(m, e0)
	a = m.M
	T = e1
	goto i
ba:
	if uint64(base.I64_reinterpret_f64(S)<<1) < 18437736874454810624 {
		goto bj
	}
	if base.F64_lt(S, float64(0)) == 0 {
		goto B
	}
	L = 1
	goto c
bj:
	ct = a7 & 3
	if base.F64_ge(S, float64(0)) == 0 {
		goto bk
	}
	if 1 < uint32(ct) {
		goto B
	}
	if base.F64_lt(S, float64(1.073741824e+09)) != 0 {
		L = 1
		goto c
	}
bl:
	a8 = 0
	q = m.Env.PyObject_RichCompare(m, p, f, a8)
	a = m.M
	if q == a8 {
		cx = a8
		goto Z
	}
	eV = m.G12
	if q == eV {
		goto aa
	}
	eW = m.G11
	if q == eW {
		goto aa
	}
	eX = m.G5
	if q != eX {
		goto bm
	}
aa:
	eY = m.G12
	ak = base.B2i32(q == eY)
bn:
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		T = ak
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		T = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = ak
	goto i
bk:
	if ct == 0 {
		L = 1
		goto c
	}
	if base.F64_gt(S, float64(-1.073741824e+09)) != 0 {
		goto B
	}
	goto bl
bm:
	eZ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	ak = eZ
	goto bn
bb:
	bc = 2209
	P = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if P == 0 {
		bl = bc
		bm = K
		goto z
	}
	y = m.Env.PyNumber_InPlaceTrueDivide(m, P, f)
	a = m.M
	if y == 0 {
		dk = P
		dl = bc
		goto V
	}
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	fG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fH = m.G23
	if fG != fH {
		goto bo
	}
	gj = *(*float64)(unsafe.Add(a, uint32(y)+8))
	aJ = gj
bp:
	if base.F64_ne(aJ, float64(-1)) != 0 {
		goto ac
	}
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto ac
	}
	cP = 0
	z = y
	A = cP
	B = c
	C = bc
	D = cP
	E = K
	goto b
C:
	an = 2208
	O = m.Env.PyFloat_FromDouble(m, Z)
	a = m.M
	if O == 0 {
		dz = an
		goto U
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[84])))
	s = m.Env.PyObject_Format(m, O, ft)
	a = m.M
	if s != 0 {
		goto bq
	}
	dA = an
	dB = O
	goto T
be:
	if a9 == 0 {
		goto br
	}
	if U&64 != 0 {
		goto bs
	}
	cE = 28
bt:
	cF = c + cE
bu:
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	V = fd
	goto h
bf:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	V = fb
	goto h
bd:
	if a9 == 0 {
		goto bv
	}
	if U&64 != 0 {
		goto bw
	}
	cD = 28
bx:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+cD))))
	V = e7
	goto h
bg:
	cC = 20
	goto bh
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	V = e9
	goto h
bw:
	cD = 20
	goto bx
br:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cF = fc
	goto bu
bs:
	cE = 20
	goto bt
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G25
	if ba != fg {
		goto by
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		w = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ + 1
	w = d
	goto x
by:
	fh = m.G24
	if ba != fh {
		goto bz
	}
	fi = m.G24
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	am = fk
ae:
	if am != 0 {
		w = am
		goto x
	}
	dk = r
	dl = al
	goto V
bz:
	fl = m.G23
	if ba == fl {
		fm = m.G23
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		am = fo
		goto ae
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[85])))
	fr = m.Env.PyObject_Format(m, d, fq)
	a = m.M
	am = fr
	goto ae
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
af:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = m.G25
	if bb != fu {
		goto bA
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		v = d
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
	v = d
	goto y
bA:
	fv = m.G24
	if bb != fv {
		goto bB
	}
	fw = m.G24
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ao = fy
ag:
	if ao != 0 {
		v = ao
		goto y
	}
	bl = an
	bm = s
	goto z
bB:
	fz = m.G23
	if bb == fz {
		fA = m.G23
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ao = fC
		goto ag
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[85])))
	fF = m.Env.PyObject_Format(m, d, fE)
	a = m.M
	ao = fF
	goto ag
bo:
	gk = m.Env.PyFloat_AsDouble(m, y)
	a = m.M
	aJ = gk
	goto bp
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	cS = cl + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cS < fJ {
		J = c
		a5 = a5 + 4
		Z = aJ
		cl = cS
		goto a7
	}
	goto a9
a0:
	cU = 0
	cV = 2211
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[84])))
	t = m.Env.PyObject_Format(m, R, fM)
	a = m.M
	if t == 0 {
		be = 0
		as = be
		W = R
		at = be
		au = Q
		av = cV
		aw = cU
		ax = be
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G25
	if bf != fN {
		goto bC
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		u = d
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cY + 1
	u = d
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = 25
	bi = 31
	bj = 2
	bk = 7
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c2 = Fn6531(m, b+80, 3, fZ+f0+f1, c0<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c0)>>(uint(bj)%32))&bk|(cZ<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(cZ)>>(uint(bj)%32))&bk)|(c1<<(uint(bh)%32)>>(uint(bi)%32)+int32(uint32(c1)>>(uint(bj)%32))&bk))
	a = m.M
	if c2 != 0 {
		goto bD
	}
	c3 = 0
	as = t
	W = u
	at = c3
	au = Q
	av = cV
	aw = cU
	ax = c3
	goto w
bC:
	fO = m.G24
	if bf != fO {
		goto bE
	}
	fP = m.G24
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
	fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ap = fR
ak:
	if ap != 0 {
		u = ap
		goto aj
	}
	bg = 0
	ay = t
	az = bg
	aA = Q
	aB = 2211
	aC = bg
	aD = bg
	goto Q
bE:
	fS = m.G23
	if bf == fS {
		fT = m.G23
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ap = fV
		goto ak
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[85])))
	fY = m.Env.PyObject_Format(m, d, fX)
	a = m.M
	ap = fY
	goto ak
bD:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto am
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	h = f
	i = Q
	j = c2
	k = e
	l = g
	goto a
a6:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < de {
		goto ao
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = df
	if df != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		goto ap
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dh
	if dh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		h = f
		i = c
		j = aq
		k = e
		l = g
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		h = f
		i = c
		j = aq
		k = e
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	i = c
	j = aq
	k = e
	l = g
	goto a
a3:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		h = f
		i = c
		j = ar
		k = e
		l = g
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		h = f
		i = c
		j = ar
		k = e
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	i = c
	j = ar
	k = e
	l = g
	goto a
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, c6, c, aU, ad, aV, ao, aW, ap, aX, aq, aY, c7, c8, ar, aZ int32
	var as, a0, at, a1, ae, c9, da, db, dc, dd, a2, a3, au, av, de, aw int32
	var ax, J, K, df, dg, dh, di, a4, a5, af, i, B, ay, a6, dj, a7 int32
	var a8, O, dk, dl, a9, dm, ba, dn, bb, bc, bd, f, be, bf, bg, do int32
	var dp, az, aA, C, bh, dq, dr, ds, bi, bj, bk, bl, bm, b, bn, bo int32
	var dt, aB, du, P, bp, bq, dv, dw, dx, br, L, dy, dz, o, bs, bt int32
	var bu, bv, dA, dB, dC, dD, bw, bx, by, bz, aC, dE, dF, n, G, aD int32
	var dG, bA, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Q, bB int32
	var s, aE, dT, bC, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ag int32
	var R, d5, d6, d7, d8, bD, H, bE, t, d9, ea, eb, ec, ed, aF, bF int32
	var bG, bH, bI, S, ee, ef, eg, eh, bJ, u, aG, ei, ej, ek, v, el int32
	var em, en, eo, ep, aH, bK, bL, bM, bN, T, eq, er, es, et, bO, D int32
	var bP, eu, ev, ew, ex, bQ, bR, bS, U, ey, ez, eA, eB, bT, E, bU int32
	var eC, eD, eE, eF, bV, bW, bX, V, eG, eH, eI, eJ, bY, p, aI, eK int32
	var eL, eM, eN, eO, eP, eQ, bZ, b0, b1, W, eR, eS, eT, eU, b2, q int32
	var aJ, eV, eW, eX, eY, eZ, e0, e1, b3, b4, b5, X, e2, e3, e4, e5 int32
	var b6, r, aK, e6, e7, e8, e9, fa, fb, fc, b7, b8, b9, aL, ca, cb int32
	var cc, cd, fd, ce, cf, fe, cg, w, aM, ff, fg, fh, ch, fi, fj, ci int32
	var cj, ck, cl, cm, Y, cn, co, cp, cq, fk, fl, aN, aO, cr, cs, ct int32
	var cu, cv, Z, aP, cw, aa, cx, cy, cz, cA, cB, cC, cD, cE, g, h int32
	var cF, cG, cH, x, y, F, z, A, cI, cJ, cK, cL, cM, cN, aQ, aR int32
	var aS, d, e, cO, j, k, l, cP, cQ, N, I, cR, cS, ah, cT, cU int32
	var ai, cV, cW, aj, cX, cY, ab, ak, fm, fn, fo, al, cZ, c0, am, c1 int32
	var c2, an, c3, c4, c5, ac int32
	var fp, fq int64
	_, _, _ = db, dk, fo
	aT = 0
	c6 = m.G0
	c = c6 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aU = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fq
	if l3 == aT {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto f
	}
	if ad == 0 {
		goto s
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 15666
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 21106
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ae+104387, c)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	c5 = m.G1
	Fn6807(m, c5+15637, 288, c5+839)
	a = m.M
	ac = 0
h:
	m.G0 = c + 112
	return ac
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + 15666
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak + 21106
	fm = m.G13
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, ak+104387, c+32)
	a = m.M
	goto f
ad:
	ab = K + 2
	goto e
ae:
	ab = K + 3
	goto e
af:
	ab = l2 + av
	goto e
i:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[88])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[89])))
	if a6 < 1 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dj != 12 {
		goto v
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[89]))) = a8
	O = *(*int32)(unsafe.Add(a, uint32(a7+855252+a8<<2)+1564))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	dk = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	f = O
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = be + 1
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
ai:
	bg = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[90])))
	az = m.Env.PySequence_Contains(m, i, dp)
	a = m.M
	if bg <= az {
		goto aj
	}
	d = i
	e = 291
a:
	cO = m.G1
	Fn6807(m, cO+15637, e, cO+839)
	a = m.M
	j = d
	k = f
	l = bg
c:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		N = k
		I = l
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		N = k
		I = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	N = k
	I = l
l:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto w
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ah == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ai == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aj == 0 {
		ac = I
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		ac = I
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		ac = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ac = I
	goto h
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		ax = l2
		goto ak
	}
	au = c + 56 + l2<<2
	av = 0
al:
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if de == 0 {
		goto af
	}
	aw = av + 1
	if a3^aw != 3 {
		au = au + 4
		av = aw
		goto al
	}
	ax = l2 + aw
ak:
	if uint32(l2) < 3 {
		goto i
	}
	J = c + 56 + ax<<2
	K = ax
am:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if df == 0 {
		ab = K
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dg != 0 {
		goto an
	}
	ab = K + 1
	goto e
aa:
	dc = m.G1
	dd = Fn6927(m, l3, aV, c+80, c+56, l2, ad, dc+15666)
	a = m.M
	if dd < 0 {
		goto f
	}
	goto x
s:
	if l2 != 3 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	goto i
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	c7 = m.G1
	c8 = Fn6927(m, l3, aV, c+80, c+56, l2, ad, c7+15666)
	a = m.M
	if c8 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto x
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	goto t
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	goto u
an:
	dh = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if dh == 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if di == 0 {
		goto ae
	}
	a4 = K + 4
	if a4 != 3 {
		J = J + 16
		K = a4
		goto am
	}
	goto i
v:
	dl = *(*int32)(unsafe.Add(a, uint32(af)+152))
	a9 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if a9 != 0 {
		f = a9
		goto ag
	}
	dm = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ba {
		goto au
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba + 1
au:
	bb = m.G1
	Fn6807(m, bb+15637, 288, bb+839)
	a = m.M
	bc = 0
	bd = m.G5
	if i != 0 {
		j = i
		k = bd
		l = bc
		goto c
	}
	N = bd
	I = bc
	goto l
aj:
	if az != 1 {
		b = i
		goto y
	}
	aA = 0
	C = m.Env.PySet_New(m, aA)
	a = m.M
	if C != 0 {
		goto av
	}
	d = i
	e = 293
	goto a
o:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	e = aS
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if z == 0 {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if y == 0 {
		d = x
		e = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		d = x
		e = A
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		d = x
		e = A
		goto a
	}
	aQ = x
	aR = y
	aS = A
	goto o
y:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aw:
	bo = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[91])))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[92])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if P == 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		L = P
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bp + 1
	L = P
A:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	o = m.Env.PyObject_VectorcallMethod(m, dz, c+80, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if o != 0 {
		goto ay
	}
	d = b
	e = 295
	goto a
av:
	bh = 293
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[90])))
	ds = m.Env.PySet_Add(m, C, dr)
	a = m.M
	if !(0 <= ds) {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bi = m.Env.PyNumber_InPlaceSubtract(m, i, C)
	a = m.M
	if bi == 0 {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	b = bi
	goto y
F:
	cH = 0
	x = b
	y = cH
	F = b
	z = cH
	A = 295
	goto d
ax:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto az
	}
	dv = m.G17
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bq, dw)
	a = m.M
	if dx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	br = Fn6810(m, aB)
	a = m.M
	if br == 0 {
		goto F
	}
	L = br
	goto A
ay:
	dA = m.G12
	if o == dA {
		goto G
	}
	dB = m.G11
	if o == dB {
		goto G
	}
	dC = m.G5
	if o != dC {
		goto aA
	}
G:
	dD = m.G12
	bx = base.B2i32(o == dD)
aB:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bx != 0 {
		goto aC
	}
	aC = 296
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[94])))
	n = Fn6800(m, dF)
	a = m.M
	if n == 0 {
		d = b
		e = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dG = m.G25
	if aD != dG {
		goto aD
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		s = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = dH
q:
	if Q != 0 {
		s = Q
		goto I
	}
	bB = 0
	x = b
	y = bB
	F = n
	z = bB
	A = 297
	goto d
b:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		d = b
		e = h
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		d = b
		e = h
		goto a
	}
	aQ = b
	aR = g
	aS = h
	goto o
aA:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aB
	}
	g = o
	h = 295
	goto b
r:
	aM = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	fi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	Y = Fn6946(m, c+80, 5, fi+fj+132, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	if Y != 0 {
		goto aE
	}
	x = b
	y = w
	F = n
	z = s
	A = 297
	goto d
aC:
	if az != 1 {
		goto aF
	}
	R = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[98])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[100])))
	bD = Fn6802(m, R+744888, d5, f, d6, d7, d8)
	a = m.M
	if bD == 0 {
		goto aG
	}
	j = b
	k = f
	l = bD
	goto c
I:
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dT = m.G25
	if aE != dT {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		w = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bC + 1
	w = B
	goto r
aD:
	dI = m.G24
	if aD == dI {
		dJ = m.G24
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dL
		goto q
	}
	dM = m.G23
	if aD == dM {
		dN = m.G23
		dO = *(*int32)(unsafe.Add(a, uint32(dN)+44))
		dP = m.T0[dO].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dP
		goto q
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[101])))
	dS = m.Env.PyObject_Format(m, G, dR)
	a = m.M
	Q = dS
	goto q
aH:
	dU = m.G24
	if aE != dU {
		goto aI
	}
	dV = m.G24
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ag = dX
J:
	if ag != 0 {
		w = ag
		goto r
	}
	x = b
	y = 0
	F = n
	z = s
	A = 297
	goto d
aI:
	dY = m.G23
	if aE == dY {
		dZ = m.G23
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
		d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ag = d1
		goto J
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[101])))
	d4 = m.Env.PyObject_Format(m, B, d3)
	a = m.M
	ag = d4
	goto J
aF:
	H = m.Env.PySet_New(m, int32(0))
	a = m.M
	if H != 0 {
		goto aJ
	}
	d = b
	e = 303
	goto a
aG:
	d = b
	e = 302
	goto a
aJ:
	bE = 303
	t = m.Env.PyObject_RichCompare(m, b, H, int32(2))
	a = m.M
	if t == 0 {
		g = H
		h = bE
		goto b
	}
	d9 = m.G12
	if t == d9 {
		goto K
	}
	ea = m.G11
	if t == ea {
		goto K
	}
	eb = m.G5
	if t != eb {
		goto aK
	}
K:
	ec = m.G12
	aF = base.B2i32(t == ec)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if aF < 0 {
		g = H
		h = bE
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if aF == 0 {
		goto aM
	}
	S = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[98])))
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[91])))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102])))
	bJ = Fn6802(m, S+744904, ee, f, ef, eg, eh)
	a = m.M
	if bJ == 0 {
		goto aN
	}
	j = b
	k = f
	l = bJ
	goto c
aK:
	ed = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aF = ed
	goto aL
aM:
	u = m.Env.PySet_New(m, int32(0))
	a = m.M
	if u != 0 {
		goto aO
	}
	d = b
	e = 305
	goto a
aN:
	d = b
	e = 304
	goto a
aO:
	aG = 305
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[103])))
	ek = m.Env.PySet_Add(m, u, ej)
	a = m.M
	if ek < 0 {
		g = u
		h = aG
		goto b
	}
	v = m.Env.PyObject_RichCompare(m, b, u, int32(2))
	a = m.M
	if v == 0 {
		g = u
		h = aG
		goto b
	}
	el = m.G12
	if v == el {
		goto N
	}
	em = m.G11
	if v == em {
		goto N
	}
	en = m.G5
	if v != en {
		goto aP
	}
N:
	eo = m.G12
	aH = base.B2i32(v == eo)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if aH < 0 {
		g = u
		h = aG
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if aH == 0 {
		goto aR
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[104])))
	bO = Fn6802(m, T+744920, eq, f, er, es, et)
	a = m.M
	if bO == 0 {
		goto aS
	}
	j = b
	k = f
	l = bO
	goto c
aP:
	ep = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aH = ep
	goto aQ
aR:
	D = m.Env.PySet_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto aT
	}
	d = b
	e = 307
	goto a
aS:
	d = b
	e = 306
	goto a
aT:
	bP = 307
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[105])))
	ew = m.Env.PySet_Add(m, D, ev)
	a = m.M
	if ew < 0 {
		g = D
		h = bP
		goto b
	}
	ex = m.Env.PyObject_RichCompare(m, b, D, int32(2))
	a = m.M
	bQ = Fn6954(m, ex)
	a = m.M
	if bQ < 0 {
		g = D
		h = bP
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if bQ == 0 {
		goto aU
	}
	U = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[91])))
	eB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	bT = Fn6802(m, U+744936, ey, f, ez, eA, eB)
	a = m.M
	if bT == 0 {
		goto aV
	}
	j = b
	k = f
	l = bT
	goto c
aU:
	E = m.Env.PySet_New(m, int32(0))
	a = m.M
	if E != 0 {
		goto aW
	}
	d = b
	e = 309
	goto a
aV:
	d = b
	e = 308
	goto a
aW:
	bU = 309
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[107])))
	eE = m.Env.PySet_Add(m, E, eD)
	a = m.M
	if eE < 0 {
		g = E
		h = bU
		goto b
	}
	eF = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	bV = Fn6954(m, eF)
	a = m.M
	if bV < 0 {
		g = E
		h = bU
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if bV == 0 {
		goto aX
	}
	V = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[98])))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	bY = Fn6802(m, V+744952, eG, f, eH, eI, eJ)
	a = m.M
	if bY == 0 {
		goto aY
	}
	j = b
	k = f
	l = bY
	goto c
aX:
	p = m.Env.PySet_New(m, int32(0))
	a = m.M
	if p != 0 {
		goto aZ
	}
	d = b
	e = 311
	goto a
aY:
	d = b
	e = 310
	goto a
aZ:
	aI = 311
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[103])))
	eM = m.Env.PySet_Add(m, p, eL)
	a = m.M
	if eM < 0 {
		g = p
		h = aI
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[105])))
	eP = m.Env.PySet_Add(m, p, eO)
	a = m.M
	if eP < 0 {
		g = p
		h = aI
		goto b
	}
	eQ = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	bZ = Fn6954(m, eQ)
	a = m.M
	if bZ < 0 {
		g = p
		h = aI
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bZ == 0 {
		goto a0
	}
	W = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[98])))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	eT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	eU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[109])))
	b2 = Fn6802(m, W+744968, eR, f, eS, eT, eU)
	a = m.M
	if b2 == 0 {
		goto a1
	}
	j = b
	k = f
	l = b2
	goto c
a0:
	q = m.Env.PySet_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a2
	}
	d = b
	e = 313
	goto a
a1:
	d = b
	e = 312
	goto a
a2:
	aJ = 313
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[103])))
	eX = m.Env.PySet_Add(m, q, eW)
	a = m.M
	if eX < 0 {
		g = q
		h = aJ
		goto b
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[107])))
	e0 = m.Env.PySet_Add(m, q, eZ)
	a = m.M
	if e0 < 0 {
		g = q
		h = aJ
		goto b
	}
	e1 = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	b3 = Fn6954(m, e1)
	a = m.M
	if b3 < 0 {
		g = q
		h = aJ
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if b3 == 0 {
		goto a3
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[110])))
	b6 = Fn6802(m, X+744984, e2, f, e3, e4, e5)
	a = m.M
	if b6 == 0 {
		goto a4
	}
	j = b
	k = f
	l = b6
	goto c
a3:
	r = m.Env.PySet_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto a5
	}
	d = b
	e = 315
	goto a
a4:
	d = b
	e = 314
	goto a
a5:
	aK = 315
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[105])))
	e8 = m.Env.PySet_Add(m, r, e7)
	a = m.M
	if e8 < 0 {
		g = r
		h = aK
		goto b
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[107])))
	fb = m.Env.PySet_Add(m, r, fa)
	a = m.M
	if fb < 0 {
		g = r
		h = aK
		goto b
	}
	fc = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	b7 = Fn6954(m, fc)
	a = m.M
	if b7 < 0 {
		g = r
		h = aK
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	aL = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[91])))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[99])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[98])))
	if b7 == 0 {
		goto a6
	}
	cd = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[111])))
	ce = Fn6802(m, cd+745000, cc, f, cb, ca, fd)
	a = m.M
	if ce == 0 {
		goto a7
	}
	j = b
	k = f
	l = ce
	goto c
a6:
	cf = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[112])))
	cg = Fn6802(m, cf+745016, cc, f, cb, ca, fe)
	a = m.M
	if cg == 0 {
		goto a8
	}
	j = b
	k = f
	l = cg
	goto c
a7:
	d = b
	e = 316
	goto a
a8:
	d = b
	e = 319
	goto a
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G22
	if fk == fl {
		goto a9
	}
	cv = c + 76
	Z = n
	aP = 0
	cw = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	aa = Fn6806(m, Z, cv, cw)
	a = m.M
	Fn6783(m, aP)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if aa == 0 {
		d = b
		e = aC
		goto a
	}
	cB = 0
	Fn6842(m, aa, cB, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		d = b
		e = aC
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	cE = 296
	if cD == 0 {
		aQ = b
		aR = aa
		aS = cE
		goto o
	}
	d = b
	e = cE
	goto a
a9:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cv = c + 72
	Z = aN
	aP = aO
	cw = 2
	goto ba
}
func Fn6981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, c6, c, aU, ad, aV, ao, aW, ap, aX, aq, aY, c7, c8, ar, aZ int32
	var as, a0, at, a1, ae, c9, da, db, dc, dd, a2, a3, au, av, de, aw int32
	var ax, J, K, df, dg, dh, di, a4, a5, af, i, B, ay, a6, dj, a7 int32
	var a8, O, dk, dl, a9, dm, ba, dn, bb, bc, bd, f, be, bf, bg, do int32
	var dp, az, aA, C, bh, dq, dr, ds, bi, bj, bk, bl, bm, b, bn, bo int32
	var dt, aB, du, P, bp, bq, dv, dw, dx, br, L, dy, dz, o, bs, bt int32
	var bu, bv, dA, dB, dC, dD, bw, bx, by, bz, aC, dE, dF, n, G, aD int32
	var dG, bA, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, Q, bB int32
	var s, aE, dT, bC, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ag int32
	var R, d5, d6, d7, d8, bD, H, bE, t, d9, ea, eb, ec, ed, aF, bF int32
	var bG, bH, bI, S, ee, ef, eg, eh, bJ, u, aG, ei, ej, ek, v, el int32
	var em, en, eo, ep, aH, bK, bL, bM, bN, T, eq, er, es, et, bO, D int32
	var bP, eu, ev, ew, ex, bQ, bR, bS, U, ey, ez, eA, eB, bT, E, bU int32
	var eC, eD, eE, eF, bV, bW, bX, V, eG, eH, eI, eJ, bY, p, aI, eK int32
	var eL, eM, eN, eO, eP, eQ, bZ, b0, b1, W, eR, eS, eT, eU, b2, q int32
	var aJ, eV, eW, eX, eY, eZ, e0, e1, b3, b4, b5, X, e2, e3, e4, e5 int32
	var b6, r, aK, e6, e7, e8, e9, fa, fb, fc, b7, b8, b9, aL, ca, cb int32
	var cc, cd, fd, ce, cf, fe, cg, w, aM, ff, fg, fh, ch, fi, fj, ci int32
	var cj, ck, cl, cm, Y, cn, co, cp, cq, fk, fl, aN, aO, cr, cs, ct int32
	var cu, cv, Z, aP, cw, aa, cx, cy, cz, cA, cB, cC, cD, cE, g, h int32
	var cF, cG, cH, x, y, F, z, A, cI, cJ, cK, cL, cM, cN, aQ, aR int32
	var aS, d, e, cO, j, k, l, cP, cQ, N, I, cR, cS, ah, cT, cU int32
	var ai, cV, cW, aj, cX, cY, ab, ak, fm, fn, fo, al, cZ, c0, am, c1 int32
	var c2, an, c3, c4, c5, ac int32
	var fp, fq int64
	_, _, _ = db, dk, fo
	aT = 0
	c6 = m.G0
	c = c6 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aU = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fq
	if l3 == aT {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto f
	}
	if ad == 0 {
		goto s
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 58299
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 21106
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ae+104387, c)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	c5 = m.G1
	Fn6807(m, c5+58270, 322, c5+839)
	a = m.M
	ac = 0
h:
	m.G0 = c + 112
	return ac
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + 58299
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak + 21106
	fm = m.G13
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, ak+104387, c+32)
	a = m.M
	goto f
ad:
	ab = K + 2
	goto e
ae:
	ab = K + 3
	goto e
af:
	ab = l2 + av
	goto e
i:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[113])))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[114])))
	if a6 < 1 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dj != 12 {
		goto v
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[114]))) = a8
	O = *(*int32)(unsafe.Add(a, uint32(a7+855252+a8<<2)+1600))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	dk = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	f = O
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = be + 1
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
ai:
	bg = 0
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[90])))
	az = m.Env.PySequence_Contains(m, i, dp)
	a = m.M
	if bg <= az {
		goto aj
	}
	d = i
	e = 324
a:
	cO = m.G1
	Fn6807(m, cO+58270, e, cO+839)
	a = m.M
	j = d
	k = f
	l = bg
c:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		N = k
		I = l
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		N = k
		I = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	N = k
	I = l
l:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto w
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ah == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ai == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aj == 0 {
		ac = I
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		ac = I
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		ac = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ac = I
	goto h
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		ax = l2
		goto ak
	}
	au = c + 56 + l2<<2
	av = 0
al:
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if de == 0 {
		goto af
	}
	aw = av + 1
	if a3^aw != 3 {
		au = au + 4
		av = aw
		goto al
	}
	ax = l2 + aw
ak:
	if uint32(l2) < 3 {
		goto i
	}
	J = c + 56 + ax<<2
	K = ax
am:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if df == 0 {
		ab = K
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dg != 0 {
		goto an
	}
	ab = K + 1
	goto e
aa:
	dc = m.G1
	dd = Fn6927(m, l3, aV, c+80, c+56, l2, ad, dc+58299)
	a = m.M
	if dd < 0 {
		goto f
	}
	goto x
s:
	if l2 != 3 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	goto i
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	c7 = m.G1
	c8 = Fn6927(m, l3, aV, c+80, c+56, l2, ad, c7+58299)
	a = m.M
	if c8 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto x
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	goto t
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	goto u
an:
	dh = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if dh == 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if di == 0 {
		goto ae
	}
	a4 = K + 4
	if a4 != 3 {
		J = J + 16
		K = a4
		goto am
	}
	goto i
v:
	dl = *(*int32)(unsafe.Add(a, uint32(af)+152))
	a9 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if a9 != 0 {
		f = a9
		goto ag
	}
	dm = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ba {
		goto au
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba + 1
au:
	bb = m.G1
	Fn6807(m, bb+58270, 322, bb+839)
	a = m.M
	bc = 0
	bd = m.G5
	if i != 0 {
		j = i
		k = bd
		l = bc
		goto c
	}
	N = bd
	I = bc
	goto l
aj:
	if az != 1 {
		b = i
		goto y
	}
	aA = 0
	C = m.Env.PySet_New(m, aA)
	a = m.M
	if C != 0 {
		goto av
	}
	d = i
	e = 326
	goto a
o:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	e = aS
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if z == 0 {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if y == 0 {
		d = x
		e = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		d = x
		e = A
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		d = x
		e = A
		goto a
	}
	aQ = x
	aR = y
	aS = A
	goto o
y:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
aw:
	bo = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[91])))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[92])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if P == 0 {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		L = P
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bp + 1
	L = P
A:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	o = m.Env.PyObject_VectorcallMethod(m, dz, c+80, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if o != 0 {
		goto ay
	}
	d = b
	e = 328
	goto a
av:
	bh = 326
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[90])))
	ds = m.Env.PySet_Add(m, C, dr)
	a = m.M
	if !(0 <= ds) {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bi = m.Env.PyNumber_InPlaceSubtract(m, i, C)
	a = m.M
	if bi == 0 {
		x = i
		y = aA
		F = C
		z = 0
		A = bh
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	b = bi
	goto y
F:
	cH = 0
	x = b
	y = cH
	F = b
	z = cH
	A = 328
	goto d
ax:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto az
	}
	dv = m.G17
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bq, dw)
	a = m.M
	if dx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	br = Fn6810(m, aB)
	a = m.M
	if br == 0 {
		goto F
	}
	L = br
	goto A
ay:
	dA = m.G12
	if o == dA {
		goto G
	}
	dB = m.G11
	if o == dB {
		goto G
	}
	dC = m.G5
	if o != dC {
		goto aA
	}
G:
	dD = m.G12
	bx = base.B2i32(o == dD)
aB:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bx != 0 {
		goto aC
	}
	aC = 329
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[94])))
	n = Fn6800(m, dF)
	a = m.M
	if n == 0 {
		d = b
		e = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dG = m.G25
	if aD != dG {
		goto aD
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		s = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = dH
q:
	if Q != 0 {
		s = Q
		goto I
	}
	bB = 0
	x = b
	y = bB
	F = n
	z = bB
	A = 330
	goto d
b:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		d = b
		e = h
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		d = b
		e = h
		goto a
	}
	aQ = b
	aR = g
	aS = h
	goto o
aA:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aB
	}
	g = o
	h = 328
	goto b
r:
	aM = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	fi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	Y = Fn6946(m, c+80, 5, fi+fj+127, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	if Y != 0 {
		goto aE
	}
	x = b
	y = w
	F = n
	z = s
	A = 330
	goto d
aC:
	if az != 1 {
		goto aF
	}
	R = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[116])))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[117])))
	bD = Fn6802(m, R+745056, d5, f, d6, d7, d8)
	a = m.M
	if bD == 0 {
		goto aG
	}
	j = b
	k = f
	l = bD
	goto c
I:
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dT = m.G25
	if aE != dT {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		w = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bC + 1
	w = B
	goto r
aD:
	dI = m.G24
	if aD == dI {
		dJ = m.G24
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)+44))
		dL = m.T0[dK].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dL
		goto q
	}
	dM = m.G23
	if aD == dM {
		dN = m.G23
		dO = *(*int32)(unsafe.Add(a, uint32(dN)+44))
		dP = m.T0[dO].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		Q = dP
		goto q
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[101])))
	dS = m.Env.PyObject_Format(m, G, dR)
	a = m.M
	Q = dS
	goto q
aH:
	dU = m.G24
	if aE != dU {
		goto aI
	}
	dV = m.G24
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ag = dX
J:
	if ag != 0 {
		w = ag
		goto r
	}
	x = b
	y = 0
	F = n
	z = s
	A = 330
	goto d
aI:
	dY = m.G23
	if aE == dY {
		dZ = m.G23
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
		d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ag = d1
		goto J
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[101])))
	d4 = m.Env.PyObject_Format(m, B, d3)
	a = m.M
	ag = d4
	goto J
aF:
	H = m.Env.PySet_New(m, int32(0))
	a = m.M
	if H != 0 {
		goto aJ
	}
	d = b
	e = 336
	goto a
aG:
	d = b
	e = 335
	goto a
aJ:
	bE = 336
	t = m.Env.PyObject_RichCompare(m, b, H, int32(2))
	a = m.M
	if t == 0 {
		g = H
		h = bE
		goto b
	}
	d9 = m.G12
	if t == d9 {
		goto K
	}
	ea = m.G11
	if t == ea {
		goto K
	}
	eb = m.G5
	if t != eb {
		goto aK
	}
K:
	ec = m.G12
	aF = base.B2i32(t == ec)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if aF < 0 {
		g = H
		h = bE
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if aF == 0 {
		goto aM
	}
	S = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[91])))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[118])))
	bJ = Fn6802(m, S+745072, ee, f, ef, eg, eh)
	a = m.M
	if bJ == 0 {
		goto aN
	}
	j = b
	k = f
	l = bJ
	goto c
aK:
	ed = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aF = ed
	goto aL
aM:
	u = m.Env.PySet_New(m, int32(0))
	a = m.M
	if u != 0 {
		goto aO
	}
	d = b
	e = 338
	goto a
aN:
	d = b
	e = 337
	goto a
aO:
	aG = 338
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[103])))
	ek = m.Env.PySet_Add(m, u, ej)
	a = m.M
	if ek < 0 {
		g = u
		h = aG
		goto b
	}
	v = m.Env.PyObject_RichCompare(m, b, u, int32(2))
	a = m.M
	if v == 0 {
		g = u
		h = aG
		goto b
	}
	el = m.G12
	if v == el {
		goto N
	}
	em = m.G11
	if v == em {
		goto N
	}
	en = m.G5
	if v != en {
		goto aP
	}
N:
	eo = m.G12
	aH = base.B2i32(v == eo)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if aH < 0 {
		g = u
		h = aG
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if aH == 0 {
		goto aR
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[116])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[119])))
	bO = Fn6802(m, T+745088, eq, f, er, es, et)
	a = m.M
	if bO == 0 {
		goto aS
	}
	j = b
	k = f
	l = bO
	goto c
aP:
	ep = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aH = ep
	goto aQ
aR:
	D = m.Env.PySet_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto aT
	}
	d = b
	e = 340
	goto a
aS:
	d = b
	e = 339
	goto a
aT:
	bP = 340
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[105])))
	ew = m.Env.PySet_Add(m, D, ev)
	a = m.M
	if ew < 0 {
		g = D
		h = bP
		goto b
	}
	ex = m.Env.PyObject_RichCompare(m, b, D, int32(2))
	a = m.M
	bQ = Fn6954(m, ex)
	a = m.M
	if bQ < 0 {
		g = D
		h = bP
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if bQ == 0 {
		goto aU
	}
	U = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[116])))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	eA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[91])))
	eB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[120])))
	bT = Fn6802(m, U+745104, ey, f, ez, eA, eB)
	a = m.M
	if bT == 0 {
		goto aV
	}
	j = b
	k = f
	l = bT
	goto c
aU:
	E = m.Env.PySet_New(m, int32(0))
	a = m.M
	if E != 0 {
		goto aW
	}
	d = b
	e = 342
	goto a
aV:
	d = b
	e = 341
	goto a
aW:
	bU = 342
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[107])))
	eE = m.Env.PySet_Add(m, E, eD)
	a = m.M
	if eE < 0 {
		g = E
		h = bU
		goto b
	}
	eF = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	bV = Fn6954(m, eF)
	a = m.M
	if bV < 0 {
		g = E
		h = bU
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if bV == 0 {
		goto aX
	}
	V = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121])))
	bY = Fn6802(m, V+745120, eG, f, eH, eI, eJ)
	a = m.M
	if bY == 0 {
		goto aY
	}
	j = b
	k = f
	l = bY
	goto c
aX:
	p = m.Env.PySet_New(m, int32(0))
	a = m.M
	if p != 0 {
		goto aZ
	}
	d = b
	e = 344
	goto a
aY:
	d = b
	e = 343
	goto a
aZ:
	aI = 344
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[103])))
	eM = m.Env.PySet_Add(m, p, eL)
	a = m.M
	if eM < 0 {
		g = p
		h = aI
		goto b
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[105])))
	eP = m.Env.PySet_Add(m, p, eO)
	a = m.M
	if eP < 0 {
		g = p
		h = aI
		goto b
	}
	eQ = m.Env.PyObject_RichCompare(m, b, p, int32(2))
	a = m.M
	bZ = Fn6954(m, eQ)
	a = m.M
	if bZ < 0 {
		g = p
		h = aI
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bZ == 0 {
		goto a0
	}
	W = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[116])))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	eT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	eU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[122])))
	b2 = Fn6802(m, W+745136, eR, f, eS, eT, eU)
	a = m.M
	if b2 == 0 {
		goto a1
	}
	j = b
	k = f
	l = b2
	goto c
a0:
	q = m.Env.PySet_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a2
	}
	d = b
	e = 346
	goto a
a1:
	d = b
	e = 345
	goto a
a2:
	aJ = 346
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[103])))
	eX = m.Env.PySet_Add(m, q, eW)
	a = m.M
	if eX < 0 {
		g = q
		h = aJ
		goto b
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[107])))
	e0 = m.Env.PySet_Add(m, q, eZ)
	a = m.M
	if e0 < 0 {
		g = q
		h = aJ
		goto b
	}
	e1 = m.Env.PyObject_RichCompare(m, b, q, int32(2))
	a = m.M
	b3 = Fn6954(m, e1)
	a = m.M
	if b3 < 0 {
		g = q
		h = aJ
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if b3 == 0 {
		goto a3
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[116])))
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	b6 = Fn6802(m, X+745152, e2, f, e3, e4, e5)
	a = m.M
	if b6 == 0 {
		goto a4
	}
	j = b
	k = f
	l = b6
	goto c
a3:
	r = m.Env.PySet_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto a5
	}
	d = b
	e = 348
	goto a
a4:
	d = b
	e = 347
	goto a
a5:
	aK = 348
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[105])))
	e8 = m.Env.PySet_Add(m, r, e7)
	a = m.M
	if e8 < 0 {
		g = r
		h = aK
		goto b
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[107])))
	fb = m.Env.PySet_Add(m, r, fa)
	a = m.M
	if fb < 0 {
		g = r
		h = aK
		goto b
	}
	fc = m.Env.PyObject_RichCompare(m, b, r, int32(2))
	a = m.M
	b7 = Fn6954(m, fc)
	a = m.M
	if b7 < 0 {
		g = r
		h = aK
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	aL = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[91])))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[99])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	if b7 == 0 {
		goto a6
	}
	cd = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[124])))
	ce = Fn6802(m, cd+745168, cc, f, cb, ca, fd)
	a = m.M
	if ce == 0 {
		goto a7
	}
	j = b
	k = f
	l = ce
	goto c
a6:
	cf = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[125])))
	cg = Fn6802(m, cf+745184, cc, f, cb, ca, fe)
	a = m.M
	if cg == 0 {
		goto a8
	}
	j = b
	k = f
	l = cg
	goto c
a7:
	d = b
	e = 349
	goto a
a8:
	d = b
	e = 352
	goto a
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G22
	if fk == fl {
		goto a9
	}
	cv = c + 76
	Z = n
	aP = 0
	cw = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	aa = Fn6806(m, Z, cv, cw)
	a = m.M
	Fn6783(m, aP)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if aa == 0 {
		d = b
		e = aC
		goto a
	}
	cB = 0
	Fn6842(m, aa, cB, cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		d = b
		e = aC
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	cE = 329
	if cD == 0 {
		aQ = b
		aR = aa
		aS = cE
		goto o
	}
	d = b
	e = cE
	goto a
a9:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cv = c + 72
	Z = aN
	aP = aO
	cw = 2
	goto ba
}
func Fn7602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, d2, c, d3, a3, a4, by, d4, d5, x, aA, d6, d7, d8, aB, bz int32
	var b, bA, bB, d9, a5, ea, O, bC, aC, eb, ec, ed, bD, bE, bF, ee int32
	var ef, eg, bG, bH, y, aD, bI, bJ, bK, eh, bL, ei, a6, ej, P, bM int32
	var bN, ek, el, em, bO, en, a7, eo, Q, bP, bQ, ep, eq, er, bR, z int32
	var e, bS, bT, R, es, bU, et, eu, a8, bV, ev, bW, bX, a9, n, ew int32
	var ex, ey, ez, eA, aE, bY, bZ, eB, b0, eC, S, ba, b1, bb, b2, b3 int32
	var b4, b5, T, bc, b6, bd, be, bf, eD, eE, bg, b7, eF, bh, b8, eG int32
	var b9, ca, eH, eI, eJ, cb, eK, eL, cc, eM, eN, eO, eP, eQ, cd, eR int32
	var eS, eT, eU, bi, o, eV, eW, eX, eY, eZ, aF, ce, cf, e0, e1, bj int32
	var p, e2, e3, e4, e5, e6, aG, cg, ch, bk, bl, v, ci, U, cj, aH int32
	var f, ck, cl, d, e7, e8, e9, cm, fa, fb, bm, w, cn, fc, bn, fd int32
	var V, co, cp, fe, ff, fg, cq, A, cr, cs, ct, cu, cv, cw, cx, fh int32
	var fi, cy, cz, cA, cB, fj, fk, fl, fm, fn, fo, fp, fq, B, cC, cD int32
	var cE, fr, bo, fs, W, cF, cG, ft, fu, fv, cH, q, cI, fw, bp, fx int32
	var X, cJ, cK, fy, fz, fA, cL, r, fB, fC, bq, br, cM, cN, cO, cP int32
	var cQ, C, cR, J, fD, D, cS, K, cT, cU, cV, cW, cX, cY, bs, cZ int32
	var c0, h, c1, c2, c3, c4, c5, c6, fE, bt, fF, Y, c7, c8, fG, fH int32
	var fI, c9, s, fJ, da, fK, db, fL, fM, E, dc, dd, fN, F, de, fO int32
	var fP, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bu, dq, fQ, bv int32
	var fR, Z, dr, ds, fS, fT, fU, dt, t, fV, du, fW, dv, fX, fY, aa int32
	var dw, dx, aI, dy, dz, dA, aJ, u, fZ, dB, f0, dC, f1, f2, ab, dD int32
	var dE, k, l, dF, ac, ad, ae, dG, dH, dI, dJ, dK, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, dL, dM, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, dN, dO, av, aw, ax int32
	var G, H, aX, I, dP, dQ, dR, dS, dT, dU, dV, bw, aY, aZ, a0, a1 int32
	var dW, dX, i, j, g, dY, dZ, a2, d0, d1, ay, az int32
	var f3 int64
	var f4, f5, L, N, f6 float64
	_, _ = d8, ed
	bx = 0
	d2 = m.G0
	c = d2 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	d3 = m.G1
	f3 = *(*int64)(unsafe.Add(a, uint32(d3)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f3
	if l3 == bx {
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto f
	}
	if a3 == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 19832
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC + 104795
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, aC+104387, c)
	a = m.M
f:
	bH = m.G1
	Fn7535(m, bH+19805, 77, bH+2342)
	a = m.M
	ay = 0
	az = c
i:
	m.G0 = az + 64
	return ay
c:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a2 == 0 {
		ay = i
		az = g
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d0 {
		ay = i
		az = g
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d1
	if d1 != 0 {
		ay = i
		az = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ay = i
	az = g
	goto i
C:
	dW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dW {
		i = aY
		j = aZ
		g = a0
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dX
	if dX != 0 {
		i = aY
		j = aZ
		g = a0
		goto c
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	i = aY
	j = aZ
	g = a0
	goto c
j:
	if G == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if H == 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	dV = m.G1
	Fn7535(m, dV+19805, aX, dV+2342)
	a = m.M
	bw = 0
	if ax == bw {
		i = bw
		j = av
		g = aw
		goto c
	}
	aY = bw
	aZ = av
	a0 = aw
	a1 = ax
	goto C
r:
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		av = ao
		aw = ap
		ax = aq
		G = ar
		H = as
		aX = at
		I = au
		goto j
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dO
	if dO != 0 {
		av = ao
		aw = ap
		ax = aq
		G = ar
		H = as
		aX = at
		I = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	av = ao
	aw = ap
	ax = aq
	G = ar
	H = as
	aX = at
	I = au
	goto j
k:
	if af == 0 {
		av = ag
		aw = ah
		ax = ai
		G = aj
		H = ak
		aX = al
		I = am
		goto j
	}
	an = af
	ao = ag
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	au = am
	goto r
D:
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		af = aQ
		ag = aS
		ah = c
		ai = aT
		aj = aU
		ak = aD
		al = aV
		am = aW
		goto k
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		af = aQ
		ag = aS
		ah = c
		ai = aT
		aj = aU
		ak = aD
		al = aV
		am = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	af = aQ
	ag = aS
	ah = c
	ai = aT
	aj = aU
	ak = aD
	al = aV
	am = aW
	goto k
l:
	aQ = aK
	aR = aL
	aS = aM
	aT = 0
	aU = aN
	aV = aO
	aW = aP
	goto D
E:
	dK = 0
	aK = dK
	aL = dG
	aM = dH
	aN = dI
	aO = dJ
	aP = dK
	goto l
h:
	dG = ac
	dH = ad
	dI = 0
	dJ = ae
	goto E
d:
	dF = m.G1
	Fn7535(m, dF+19805, k, dF+2342)
	a = m.M
	i = 0
	j = l
	g = c
	goto c
s:
	aD = 0
	bI = Fn7603(m, b, y)
	a = m.M
	if aD <= bI {
		goto aq
	}
	ac = y
	ad = b
	ae = 78
	goto h
ar:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto as
	}
	ee = m.G17
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bF, ef)
	a = m.M
	if eg == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bG = Fn7537(m, a5)
	a = m.M
	if bG != 0 {
		y = bG
		goto s
	}
at:
	k = 78
	l = b
	goto d
au:
	if x == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
t:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
av:
	bB = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[127])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[128])))
	ea = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d9, a5, ea)
	a = m.M
	if O == 0 {
		goto ar
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		y = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bC + 1
	y = O
	goto s
z:
	if l2 != 1 {
		goto ap
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	b = aB
	goto t
A:
	d4 = m.G1
	d5 = Fn7582(m, l3, l1+l2<<2, c+56, c+52, l2, a3, d4+19832)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d5 < 0 {
		goto au
	}
	if l2 != 0 {
		b = x
		goto t
	}
	if x != 0 {
		b = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA + 19832
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA + 104795
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aA+104387, c+32)
	a = m.M
	goto f
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = by + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	goto A
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	eh = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[127])))
	if bI == 0 {
		goto ay
	}
	ei = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[129])))
	ej = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, bL, a6, ej)
	a = m.M
	if P == 0 {
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		u = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bM + 1
	u = P
G:
	fZ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[130])))
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dC == 0 {
		goto aA
	}
	f1 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, u, dB)
	a = m.M
	ab = f1
aB:
	if ab != 0 {
		goto aC
	}
	ac = u
	ad = b
	ae = 79
	goto h
ay:
	en = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[128])))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, bL, a7, eo)
	a = m.M
	if Q == 0 {
		goto aD
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		z = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP + 1
	z = Q
H:
	e = m.Env.PyNumber_Negative(m, z)
	a = m.M
	if e != 0 {
		goto aE
	}
	dy = z
	dz = b
	dA = 80
aF:
	aJ = 0
	an = dy
	ao = dz
	ap = c
	aq = aJ
	ar = aJ
	as = aJ
	at = dA
	au = aJ
	goto r
az:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto I
	}
	ek = m.G17
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bN, el)
	a = m.M
	if em != 0 {
		goto aG
	}
	k = 79
	l = b
	goto d
I:
	bO = Fn7537(m, a6)
	a = m.M
	if bO != 0 {
		u = bO
		goto G
	}
	k = 79
	l = b
	goto d
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aD:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto J
	}
	ep = m.G17
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bQ, eq)
	a = m.M
	if er != 0 {
		goto aH
	}
	k = 80
	l = b
	goto d
J:
	bR = Fn7537(m, a7)
	a = m.M
	if bR != 0 {
		z = bR
		goto H
	}
	k = 80
	l = b
	goto d
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	es = m.G23
	if R != es {
		goto aI
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G23
	if bU != et {
		goto aJ
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	f5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_lt(f4, f5) == 0 {
		goto b
	}
	f = 1
a:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if f != 0 {
		goto aK
	}
	d = b
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e8 = m.G24
	if e7 != e8 {
		goto aL
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e9&2 != 0 {
		goto aM
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		w = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	w = d
M:
	cn = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[127])))
	bn = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[131])))
	fd = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bn, fd)
	a = m.M
	if V == 0 {
		goto aN
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		A = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = co + 1
	A = V
N:
	cr = 0
	cs = Fn7603(m, w, A)
	a = m.M
	if cr <= cs {
		goto aO
	}
	aK = w
	aL = A
	aM = d
	aN = cr
	aO = 83
	aP = 0
	goto l
m:
	dG = e
	dH = b
	dI = aI
	dJ = 80
	goto E
n:
	f = int32(uint32(aH) >> 31)
	goto a
v:
	if U == 0 {
		f = bc
		goto a
	}
	if S&2 != 0 {
		goto aP
	}
	cj = U
aQ:
	aH = cj
	goto n
b:
	f = 0
	goto a
e:
	ci = 0
	if v < ci {
		aI = ci
		goto m
	}
	f = v
	goto a
w:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	v = bl
	goto e
O:
	bj = 0
	p = m.Env.PyObject_RichCompare(m, b, e, bj)
	a = m.M
	if p == bj {
		aI = bj
		goto m
	}
	e2 = m.G12
	if p == e2 {
		goto P
	}
	e3 = m.G11
	if p == e3 {
		goto P
	}
	e4 = m.G5
	if p != e4 {
		goto aR
	}
P:
	e5 = m.G12
	aG = base.B2i32(p == e5)
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		v = aG
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch != 0 {
		v = aG
		goto e
	}
	bk = p
	bl = aG
	goto w
aT:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = e0 - e1
	goto v
Q:
	f = int32(uint32(cb) >> 31)
	goto a
g:
	bi = 0
	o = m.Env.PyObject_RichCompare(m, b, e, bi)
	a = m.M
	if o == bi {
		aI = bi
		goto m
	}
	eV = m.G12
	if o == eV {
		goto R
	}
	eW = m.G11
	if o == eW {
		goto R
	}
	eX = m.G5
	if o != eX {
		goto aU
	}
R:
	eY = m.G12
	aF = base.B2i32(o == eY)
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		v = aF
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	if cf != 0 {
		v = aF
		goto e
	}
	bk = o
	bl = aF
	goto w
aI:
	eB = m.G24
	if R != eB {
		goto aW
	}
	if b == e {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G24
	if b0 != eC {
		goto aX
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != ba {
		goto aY
	}
	T = int32(uint32(S) >> 3)
aZ:
	bc = 0
	if T == bc {
		f = bc
		goto a
	}
	if T == 1 {
		goto aT
	}
	b6 = T<<2 + 8
	bd = T
	be = b + b6
	bf = e + b6
a0:
	eD = *(*int32)(unsafe.Add(a, uint32(be)))
	eE = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = eD - eE
	if uint32(bd) < 2 {
		U = bg
		goto v
	}
	b7 = -4
	if bg == 0 {
		bd = bd + -1
		be = be + b7
		bf = bf + b7
		goto a0
	}
	U = bg
	goto v
aJ:
	eu = m.G24
	if bU != eu {
		goto g
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(a8) {
		goto a1
	}
	bV = 1
	ev = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(L, base.F64_convert_i32_s(ev*(bV-a8&3))) == 0 {
		goto b
	}
	f = bV
	goto a
a1:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto a2
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto b
	}
	f = 1
	goto a
a2:
	bW = a8 & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto a3
	}
	bX = 1
	if uint32(bX) < uint32(bW) {
		goto b
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		f = bX
		goto a
	}
a4:
	a9 = 0
	n = m.Env.PyObject_RichCompare(m, b, e, a9)
	a = m.M
	if n == a9 {
		aI = a9
		goto m
	}
	ew = m.G12
	if n == ew {
		goto S
	}
	ex = m.G11
	if n == ex {
		goto S
	}
	ey = m.G5
	if n != ey {
		goto a5
	}
S:
	ez = m.G12
	aE = base.B2i32(n == ez)
a6:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		v = aE
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ == 0 {
		bk = n
		bl = aE
		goto w
	}
	v = aE
	goto e
a3:
	if bW == 0 {
		f = 1
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto a4
a5:
	eA = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aE = eA
	goto a6
aW:
	eH = m.G25
	if R != eH {
		goto a7
	}
	if b == e {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eJ = m.G25
	if eI != eJ {
		goto g
	}
	cb = m.Env.PyUnicode_Compare(m, b, e)
	a = m.M
	if cb != -1 {
		goto Q
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto Q
	}
	ac = e
	ad = b
	ae = 80
	goto h
aX:
	eF = m.G23
	if b0 != eF {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bh) {
		goto a8
	}
	b8 = 1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_gt(N, base.F64_convert_i32_s(eG*(b8-bh&3))) != 0 {
		f = b8
		goto a
	}
	goto b
aY:
	b1 = 3
	bb = S & b1
	b2 = ba & b1
	if !(uint32(bb) <= uint32(b2)) {
		aH = -1
		goto n
	}
	if !(uint32(b2) <= uint32(bb)) {
		aH = 1
		goto n
	}
	b3 = 3
	b4 = int32(uint32(S) >> (uint(b3) % 32))
	b5 = (b4 - int32(uint32(ba)>>(uint(b3)%32))) * (1 - bb)
	if b5 != 0 {
		aH = b5
		goto n
	}
	T = b4
	goto aZ
a8:
	if uint64(base.I64_reinterpret_f64(N)<<1) < 18437736874454810624 {
		goto a9
	}
	if base.F64_gt(N, float64(0)) == 0 {
		goto b
	}
	f = 1
	goto a
a9:
	b9 = bh & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto ba
	}
	ca = 1
	if uint32(ca) < uint32(b9) {
		f = ca
		goto a
	}
	if base.F64_lt(N, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto O
ba:
	if b9 == 0 {
		goto b
	}
	if base.F64_gt(N, float64(-1.073741824e+09)) == 0 {
		goto O
	}
	f = 1
	goto a
a7:
	eL = m.G39
	if R != eL {
		goto bb
	}
	if b == e {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G39
	if cc != eM {
		goto bc
	}
	eN = Fn7604(m, b, e)
	a = m.M
	f = eN
	goto a
bb:
	eQ = m.G40
	if R != eQ {
		goto g
	}
	if b == e {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eR = m.G40
	if cd != eR {
		goto bd
	}
	eS = Fn7606(m, b, e)
	a = m.M
	f = eS
	goto a
bc:
	eO = m.G40
	if cc != eO {
		goto g
	}
	eP = Fn7605(m, b, e)
	a = m.M
	f = eP
	goto a
bd:
	eT = m.G39
	if cd != eT {
		goto g
	}
	eU = Fn7607(m, b, e)
	a = m.M
	f = eU
	goto a
aU:
	eZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aF = eZ
	goto aV
aR:
	e6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aG = e6
	goto aS
aP:
	cj = 0 - U
	goto aQ
aK:
	dq = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[127])))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[129])))
	fR = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bv, fR)
	a = m.M
	if Z == 0 {
		goto be
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		t = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr + 1
	t = Z
T:
	fV = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[132])))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dv == 0 {
		goto bf
	}
	fX = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, t, du)
	a = m.M
	aa = fX
bg:
	if aa != 0 {
		goto bh
	}
	ac = t
	ad = b
	ae = 81
	goto h
U:
	dy = w
	dz = d
	dA = 83
	goto aF
bi:
	cE = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[127])))
	bo = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[133])))
	fs = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fr, bo, fs)
	a = m.M
	if W == 0 {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		q = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cF + 1
	q = W
V:
	cI = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[127])))
	bp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[134])))
	fx = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fw, bp, fx)
	a = m.M
	if X == 0 {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		r = X
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ + 1
	r = X
W:
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = m.G22
	if fB == fC {
		goto bl
	}
	cQ = -2147483648
	C = 0
	cR = c + 60
	J = r
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	fD = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[135])))
	if D == 0 {
		cZ = C
		c0 = J
		goto bn
	}
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cS + 1
bo:
	K = m.Env.PyObject_Vectorcall(m, J, cR, cQ, D)
	a = m.M
	if C == 0 {
		goto x
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	bs = 0
	if K != 0 {
		goto bp
	}
	cZ = bs
	c0 = 0
bn:
	aK = 0
	aL = q
	aM = d
	aN = cZ
	aO = 85
	aP = c0
	goto l
Z:
	if bm != 0 {
		w = bm
		goto M
	}
	k = 83
	l = d
	goto d
aL:
	fb = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	bm = fb
	goto Z
aM:
	fa = Fn7608(m, d)
	a = m.M
	bm = fa
	goto Z
aN:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bq
	}
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cp, ff)
	a = m.M
	if fg == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cq = Fn7537(m, bn)
	a = m.M
	if cq == 0 {
		goto U
	}
	A = cq
	goto N
aO:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	if cs == 0 {
		goto bi
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = m.G24
	fi = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[136])))
	if cx != fh {
		goto br
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cz&-8 != 8 {
		goto bs
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cz&3 != 0 {
		goto bt
	}
	cB = cA
bu:
	fj = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(cB), float64(1000)))
	a = m.M
	B = fj
y:
	if B != 0 {
		goto bv
	}
	k = 84
	l = d
	goto d
br:
	fo = m.G23
	if cx != fo {
		goto bw
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fp = m.Env.PyFloat_FromDouble(m, base.F64_div(f6, float64(1000)))
	a = m.M
	B = fp
	goto y
bs:
	fk = m.G24
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+48))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+120))
	fn = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	B = fn
	goto y
bt:
	cB = 0 - cA
	goto bu
bw:
	fq = m.Env.PyNumber_InPlaceTrueDivide(m, d, cy)
	a = m.M
	B = fq
	goto y
bv:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		d = B
		goto u
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		d = B
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = B
	goto u
bj:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ac
	}
	ft = m.G17
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, cG, fu)
	a = m.M
	if fv != 0 {
		goto bx
	}
	k = 85
	l = d
	goto d
ac:
	cH = Fn7537(m, bo)
	a = m.M
	if cH != 0 {
		q = cH
		goto V
	}
	k = 85
	l = d
	goto d
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
ad:
	ac = q
	ad = d
	ae = 85
	goto h
bk:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto by
	}
	fy = m.G17
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cK, fz)
	a = m.M
	if fA == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cL = Fn7537(m, bp)
	a = m.M
	if cL == 0 {
		goto ad
	}
	r = cL
	goto W
bl:
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cM + 1
bz:
	cN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cN {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cN + 1
bA:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto ae
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	cQ = 1
	C = br
	cR = c + 56
	J = bq
	goto bm
bp:
	h = Fn7609(m, q, K)
	a = m.M
	if h == 0 {
		aK = K
		aL = q
		aM = d
		aN = bs
		aO = 85
		aP = 0
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto af
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c5 + 1
bB:
	c6 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[127])))
	bt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[137])))
	fF = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fE, bt, fF)
	a = m.M
	if Y == 0 {
		goto bC
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c7 {
		s = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7 + 1
	s = Y
ah:
	fJ = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[138])))
	fK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if db == 0 {
		goto bD
	}
	fL = m.T0[db].(func(*base.Module, int32, int32) int32)(m, s, da)
	a = m.M
	E = fL
bE:
	if E != 0 {
		goto bF
	}
	aQ = h
	aR = s
	aS = d
	aT = h
	aU = bs
	aV = 86
	aW = 0
	goto D
ai:
	bu = 0
	an = h
	ao = d
	ap = c
	aq = h
	ar = bu
	as = bu
	at = 86
	au = bu
	goto r
bC:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bG
	}
	fG = m.G17
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, c8, fH)
	a = m.M
	if fI == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn7537(m, bt)
	a = m.M
	if c9 == 0 {
		goto ai
	}
	s = c9
	goto ah
bD:
	fM = m.Env.PyObject_GetAttr(m, s, da)
	a = m.M
	E = fM
	goto bE
bF:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	fN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[139])))
	if F != 0 {
		goto bH
	}
	dn = h
	do = E
bI:
	dp = 0
	af = dn
	ag = d
	ah = c
	ai = h
	aj = dp
	ak = do
	al = 86
	am = dp
	goto k
bH:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = de + 1
bJ:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[140])))
	df = m.Env.PyObject_VectorcallMethod(m, fP, c+56, int32(-2147483647), F)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto al
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	if df != 0 {
		aY = df
		aZ = d
		a0 = c
		a1 = h
		goto C
	}
	dm = 0
	dn = dm
	do = dm
	goto bI
be:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto an
	}
	fS = m.G17
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, ds, fT)
	a = m.M
	if fU != 0 {
		goto bK
	}
	k = 81
	l = b
	goto d
an:
	dt = Fn7537(m, bv)
	a = m.M
	if dt != 0 {
		t = dt
		goto T
	}
	k = 81
	l = b
	goto d
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bf:
	fY = m.Env.PyObject_GetAttr(m, t, du)
	a = m.M
	aa = fY
	goto bg
bh:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		i = aa
		j = b
		g = c
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		i = aa
		j = b
		g = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = aa
	j = b
	g = c
	goto c
aA:
	f2 = m.Env.PyObject_GetAttr(m, u, dB)
	a = m.M
	ab = f2
	goto aB
aC:
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dD {
		i = ab
		j = b
		g = c
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		i = ab
		j = b
		g = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = ab
	j = b
	g = c
	goto c
}
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, dC, b, g, Q, aQ, aR, a4, dD, dE, a5, dF, a6, dG, a7, n int32
	var a8, dH, a9, dI, ba, o, bb, dJ, bc, dK, bd, r, be, dL, bf, dM int32
	var bg, t, bh, dN, bi, dO, bj, u, bk, dP, bl, dQ, bm, v, dR, aS int32
	var aT, aU, dS, dT, dU, dV, ae, dW, dX, dY, af, dZ, d0, d1, bn, s int32
	var d2, aV, d3, R, bo, bp, d4, d5, d6, bq, w, br, e, bs, bt, d7 int32
	var d8, d9, bu, ea, eb, ec, bv, ed, ee, ef, bw, eg, eh, ei, bx, ej int32
	var ek, el, by, em, en, eo, bz, ep, eq, er, bA, es, et, eu, aW, ev int32
	var ew, ex, ey, ez, eA, bB, aX, eB, eC, p, bC, bD, bE, bF, eD, eE int32
	var x, eF, eG, eH, bG, eI, bH, bI, bJ, ag, bK, bL, h, eJ, eK, eL int32
	var bM, eM, bN, bO, eN, eO, K, ah, bP, bQ, bR, bS, i, eP, bT, bU int32
	var eQ, bV, bW, eR, eS, ai, bX, bY, y, f, bZ, b0, eT, eU, eV, eW int32
	var b1, b2, eX, b3, eY, b4, eZ, e0, A, aY, e1, e2, b5, b6, b7, b8 int32
	var e3, e4, q, b9, ca, cb, cc, cd, e5, e6, L, ce, aZ, cf, cg, ch int32
	var ci, cj, ck, e7, e8, N, aj, cl, cm, cn, co, j, e9, fa, fb, fc int32
	var cp, cq, ak, cr, cs, k, fd, fe, ff, fg, ct, cu, fh, fi, O, al int32
	var cv, cw, cx, cy, cz, l, fj, fk, fl, fm, cA, cB, fn, fo, P, am int32
	var cC, cD, cE, cF, B, cG, c, d, cH, a0, a1, a2, cI, z, cJ, an int32
	var ao, S, ap, aq, ar, cK, cL, C, D, E, F, G, cM, cN, T, U int32
	var V, W, as, at, au, av, cO, cP, X, aw, Y, cQ, a3, Z, aa, ab int32
	var cR, cS, H, I, cT, cU, J, ax, cV, cW, ay, cX, cY, az, cZ, c0 int32
	var aA, c1, c2, aB, c3, c4, aC, c5, c6, aD, c7, c8, aE, c9, da, aF int32
	var db, dc, dd, de, df, dg, fp, fq, fr, fs, ft, aG, dh, di, aH, dj int32
	var dk, aI, dl, dm, aJ, dn, do, aK, dp, dq, aL, dr, ds, aM, dt, du int32
	var aN, dv, dw, aO, dx, dy, dz, dA, dB, ac int32
	var aP, fu, fv, fw, fx, fy int64
	_, _, _, _ = dV, dY, d1, ft
	ad = 0
	dC = m.G0
	b = dC - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == ad {
		ac = ad
		goto d
	}
	Q = m.G1
	fu = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fy
	if l3 == 0 {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto c
	}
	if aQ == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae + 104795
	dW = m.G13
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, ae+104387, b+16)
	a = m.M
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aH == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aI == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aK == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aL == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aM == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dt {
		goto n
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = du
	if du != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aN == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
o:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aO == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	dB = m.G1
	Fn8910(m, dB+55518, 214, dB+1306)
	a = m.M
	ac = ad
d:
	m.G0 = b + 192
	return ac
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dh {
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = di
	if di != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto e
M:
	dg = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(df)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	fr = m.G13
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, dg+91793, b+80)
	a = m.M
	goto c
an:
	bn = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[147])))
	aV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[148])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aV, d3)
	a = m.M
	if R == 0 {
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		w = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bo + 1
	w = R
N:
	br = 229
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ap
	}
	bs = 0
	a0 = bs
	a1 = br
	a2 = bs
O:
	cI = 0
	an = a0
	ao = cI
	S = w
	ap = a1
	aq = a2
	ar = cI
P:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto Q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	if aq == 0 {
		T = an
		U = ao
		V = ap
		W = ar
		goto q
	}
	C = an
	D = ao
	E = ap
	F = aq
	G = ar
f:
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		T = C
		U = D
		V = E
		W = G
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cN
	if cN != 0 {
		T = C
		U = D
		V = E
		W = G
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	T = C
	U = D
	V = E
	W = G
q:
	if T == 0 {
		X = U
		aw = V
		Y = W
		goto r
	}
	as = T
	at = U
	au = V
	av = W
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		X = at
		aw = au
		Y = av
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		X = at
		aw = au
		Y = av
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = at
	aw = au
	Y = av
r:
	cQ = m.G1
	Fn8910(m, cQ+55518, aw, cQ+1306)
	a = m.M
	a3 = 0
	if Y == a3 {
		H = X
		I = a3
		goto s
	}
	Z = X
	aa = a3
	ab = Y
R:
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		H = Z
		I = aa
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cS
	if cS != 0 {
		H = Z
		I = aa
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	H = Z
	I = aa
s:
	if H == 0 {
		J = I
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		J = I
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		J = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = I
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		goto y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c6
	if c6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aD == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c7 {
		goto z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c8
	if c8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aE == 0 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aF == 0 {
		goto B
	}
	db = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dd {
		ac = J
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		ac = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ac = J
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 55621
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 104795
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, af+104387, b+48)
	a = m.M
	goto c
J:
	if l2 != 1 {
		goto am
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 55621
	dS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	dT = m.G13
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, aU+91793, b)
	a = m.M
	goto c
K:
	dD = m.G1
	dE = Fn9038(m, l3, l1+l2<<2, b+96, g, b+144, l2, aQ, dD+55621, 1)
	a = m.M
	if dE < 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a5 != 0 {
		n = a5
		goto as
	}
	dF = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < a6 {
		goto at
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a7
	n = a7
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a8 != 0 {
		o = a8
		goto au
	}
	dH = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < a9 {
		goto av
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = a9 + 1
av:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	o = ba
au:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bb != 0 {
		r = bb
		goto aw
	}
	dJ = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bc {
		goto ax
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = bc + 1
ax:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	r = bd
aw:
	be = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if be != 0 {
		t = be
		goto ay
	}
	dL = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bf {
		goto az
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bf + 1
az:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	t = bg
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bh != 0 {
		u = bh
		goto aA
	}
	dN = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < bi {
		goto aB
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = bi + 1
aB:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	u = bj
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bk != 0 {
		v = bk
		goto aC
	}
	dP = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bl {
		goto aD
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bl + 1
aD:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	v = bm
aC:
	if l2 != 0 {
		goto aE
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dR == 0 {
		goto ar
	}
aE:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aS != 0 {
		goto aF
	}
	df = b + 96 | 4
	goto M
al:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	goto K
aF:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aT != 0 {
		goto an
	}
	df = b + 96 | 8
	goto M
b:
	cJ = 0
	an = e
	ao = z
	S = w
	ap = br
	aq = cJ
	ar = cJ
	goto P
a:
	cH = m.G1
	Fn8910(m, cH+55518, d, cH+1306)
	a = m.M
	Z = c
	aa = 0
	ab = p
	goto R
S:
	if bJ != 0 {
		goto aH
	}
	h = x
C:
	eJ = m.G5
	eK = m.G11
	eL = m.G12
	bM = base.B2i32(o == eL) | (base.B2i32(o == eK) | base.B2i32(o == eJ))
	if bM != 1 {
		goto aI
	}
	eM = m.G12
	bO = base.B2i32(o == eM)
aJ:
	if bO != 0 {
		goto aK
	}
	i = h
D:
	if bG == 0 {
		goto aL
	}
	eP = m.G12
	bU = base.B2i32(n == eP)
aM:
	if bU != 0 {
		goto T
	}
	if bM == 0 {
		goto aN
	}
	eQ = m.G12
	bW = base.B2i32(o == eQ)
aO:
	if bW != 0 {
		goto T
	}
	y = i
E:
	f = Fn9048(m, y, aT, 1)
	a = m.M
	if f != 0 {
		goto aP
	}
	c = y
	d = 247
	goto a
U:
	bI = m.G1
	Fn8910(m, bI+55518, 228, bI+1306)
	a = m.M
	J = 0
	goto g
ao:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aQ
	}
	d4 = m.G17
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bp, d5)
	a = m.M
	if d6 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bq = Fn8913(m, aV)
	a = m.M
	if bq == 0 {
		goto U
	}
	w = bq
	goto N
ap:
	bt = 0
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[146])))
	d9 = m.Env.PyDict_SetItem(m, e, d8, aS)
	a = m.M
	if d9 < bt {
		z = bt
		goto b
	}
	bu = 0
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[149])))
	ec = m.Env.PyDict_SetItem(m, e, eb, n)
	a = m.M
	if ec < bu {
		z = bu
		goto b
	}
	bv = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[150])))
	ef = m.Env.PyDict_SetItem(m, e, ee, o)
	a = m.M
	if ef < bv {
		z = bv
		goto b
	}
	bw = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[151])))
	ei = m.Env.PyDict_SetItem(m, e, eh, aT)
	a = m.M
	if ei < bw {
		z = bw
		goto b
	}
	bx = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[152])))
	el = m.Env.PyDict_SetItem(m, e, ek, r)
	a = m.M
	if el < bx {
		z = bx
		goto b
	}
	by = 0
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[153])))
	eo = m.Env.PyDict_SetItem(m, e, en, t)
	a = m.M
	if eo < by {
		z = by
		goto b
	}
	bz = 0
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[154])))
	er = m.Env.PyDict_SetItem(m, e, eq, u)
	a = m.M
	if er < bz {
		z = bz
		goto b
	}
	bA = 0
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[155])))
	eu = m.Env.PyDict_SetItem(m, e, et, v)
	a = m.M
	if eu < bA {
		z = bA
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	ew = m.G38
	if aW == ew {
		goto V
	}
	if ev&536870912 != 0 {
		goto V
	}
	ex = m.G38
	ey = m.Env.PyType_IsSubtype(m, aW, ex)
	a = m.M
	if ey == 0 {
		goto aR
	}
V:
	ez = Fn9046(m, e, g)
	a = m.M
	bB = ez
aS:
	aX = 0
	if aX <= bB {
		goto aT
	}
	a0 = aX
	a1 = 237
	a2 = e
	goto O
aR:
	eA = Fn9047(m, e, g)
	a = m.M
	bB = eA
	goto aS
aT:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[156])))
	p = Fn8946(m, w, eC, e)
	a = m.M
	if p == 0 {
		a0 = aX
		a1 = 228
		a2 = e
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[157])))
	x = m.Env.PyNumber_Add(m, aS, eE)
	a = m.M
	if x == 0 {
		c = 0
		d = 240
		goto a
	}
	eF = m.G5
	eG = m.G11
	eH = m.G12
	bG = base.B2i32(n == eH) | (base.B2i32(n == eG) | base.B2i32(n == eF))
	if bG == 1 {
		eI = m.G12
		bJ = base.B2i32(n == eI)
		goto S
	}
	bH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bH {
		bJ = bH
		goto S
	}
	c = x
	d = 241
	goto a
aH:
	ag = Fn9048(m, x, n, 1)
	a = m.M
	if ag == 0 {
		c = x
		d = 242
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		h = ag
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		h = ag
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = ag
	goto C
aI:
	bN = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto aJ
	}
	c = h
	d = 243
	goto a
aK:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[158])))
	K = m.Env.PyNumber_Add(m, eO, o)
	a = m.M
	if K == 0 {
		c = h
		d = 244
		goto a
	}
	ah = Fn9048(m, h, K, 1)
	a = m.M
	if ah == 0 {
		as = K
		at = h
		au = 244
		av = p
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto Y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		i = ah
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		i = ah
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = ah
	goto D
aL:
	bT = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bT {
		bU = bT
		goto aM
	}
	c = i
	d = 245
	goto a
T:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[159])))
	ai = m.Env.PyNumber_InPlaceAdd(m, i, eS)
	a = m.M
	if ai != 0 {
		goto aU
	}
	c = i
	d = 246
	goto a
aN:
	bV = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aO
	}
	c = i
	d = 245
	goto a
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		y = ai
		goto E
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		y = ai
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = ai
	goto E
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	eT = m.G12
	if r == eT {
		goto aa
	}
	eU = m.G11
	if r == eU {
		goto aa
	}
	eV = m.G5
	if r != eV {
		goto aV
	}
aa:
	eW = m.G12
	b2 = base.B2i32(r == eW)
aW:
	if b2 != 0 {
		goto aX
	}
	j = f
h:
	e9 = m.G12
	if t == e9 {
		goto ab
	}
	fa = m.G11
	if t == fa {
		goto ab
	}
	fb = m.G5
	if t != fb {
		goto aY
	}
ab:
	fc = m.G12
	cq = base.B2i32(t == fc)
aZ:
	if cq != 0 {
		goto a0
	}
	k = j
F:
	fd = m.G12
	if u == fd {
		goto ac
	}
	fe = m.G11
	if u == fe {
		goto ac
	}
	ff = m.G5
	if u != ff {
		goto a1
	}
ac:
	fg = m.G12
	cu = base.B2i32(u == fg)
a2:
	if cu != 0 {
		goto a3
	}
	l = k
G:
	fj = m.G12
	if v == fj {
		goto ad
	}
	fk = m.G11
	if v == fk {
		goto ad
	}
	fl = m.G5
	if v != fl {
		goto a4
	}
ad:
	fm = m.G12
	cB = base.B2i32(v == fm)
a5:
	if cB != 0 {
		goto a6
	}
	B = l
H:
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cG + 1
a7:
	Z = B
	aa = B
	ab = p
	goto R
aV:
	b1 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= b1 {
		b2 = b1
		goto aW
	}
	c = f
	d = 248
	goto a
aX:
	eX = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[160])))
	eY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if b4 == 0 {
		goto a8
	}
	eZ = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	A = eZ
a9:
	if A != 0 {
		goto ba
	}
	c = f
	d = 248
	goto a
a8:
	e0 = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	A = e0
	goto a9
ba:
	aY = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[152])))
	b5 = m.Env.PySequence_Contains(m, A, e2)
	a = m.M
	if !(aY <= b5) {
		C = aY
		D = f
		E = 248
		F = A
		G = p
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if b5 == 0 {
		goto af
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	q = m.Env.PyObject_VectorcallMethod(m, e4, b+96, int32(-2147483646), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	cb = 248
	if q == 0 {
		c = f
		d = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cc + 1
bc:
	cd = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	L = m.Env.PyObject_VectorcallMethod(m, e6, b+96, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto I
	}
	aZ = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		cg = aZ
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf
bd:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if L == 0 {
		c = f
		d = cb
		goto a
	}
	ci = Fn9049(m, L, r)
	a = m.M
	if 0 <= ci {
		goto be
	}
	C = 0
	D = f
	E = 248
	F = L
	G = p
	goto f
af:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[158])))
	N = m.Env.PyNumber_Add(m, e8, r)
	a = m.M
	if N != 0 {
		goto bf
	}
	c = f
	d = 249
	goto a
be:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto ah
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	if ci != 0 {
		goto af
	}
	j = f
	goto h
bf:
	aj = Fn9048(m, f, N, 1)
	a = m.M
	if aj == 0 {
		C = aY
		D = f
		E = 249
		F = N
		G = p
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		j = aj
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		j = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = aj
	goto h
aY:
	cp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cp {
		cq = cp
		goto aZ
	}
	c = j
	d = 250
	goto a
a0:
	ak = Fn9048(m, j, t, 1)
	a = m.M
	if ak == 0 {
		c = j
		d = 251
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		k = ak
		goto F
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		k = ak
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = ak
	goto F
a1:
	ct = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a2
	}
	c = k
	d = 252
	goto a
a3:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[163])))
	O = m.Env.PyNumber_Add(m, fi, u)
	a = m.M
	if O == 0 {
		c = k
		d = 253
		goto a
	}
	al = Fn9048(m, k, O, 1)
	a = m.M
	if al == 0 {
		cv = 0
		an = cv
		ao = k
		S = O
		ap = 253
		aq = cv
		ar = p
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto aj
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cx
	if cx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		l = al
		goto G
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		l = al
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = al
	goto G
a4:
	cA = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cA {
		cB = cA
		goto a5
	}
	c = l
	d = 254
	goto a
a6:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[164])))
	P = m.Env.PyNumber_Add(m, fo, v)
	a = m.M
	if P == 0 {
		c = l
		d = 255
		goto a
	}
	am = Fn9048(m, l, P, 1)
	a = m.M
	if am == 0 {
		C = 0
		D = l
		E = 255
		F = P
		G = p
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		B = am
		goto H
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		B = am
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	B = am
	goto H
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e0, b, bn, e1, aJ, b2, bo, b3, bp, b4, bq, b5, br, b6, bs, e2 int32
	var e3, bt, b7, bu, b8, bv, b9, bw, ca, aK, e4, e5, e6, bx, e7, e8 int32
	var cb, cc, by, cd, bz, e9, ce, cf, bA, O, P, fa, fb, fc, fd, cg int32
	var ch, c, e, ci, bB, fe, ff, d, cj, ck, cl, fg, fh, cm, cn, aL int32
	var co, fi, bC, aM, cp, fj, bD, aN, cq, fk, cr, bE, cs, ct, ah, fl int32
	var fm, fn, fo, cu, cv, fp, fq, fr, aO, cw, aP, cx, aQ, cy, bF, cz int32
	var bG, cA, cB, cC, cD, ai, aj, ak, al, cE, cF, f, cG, cH, fs, ft int32
	var am, Q, bH, fu, cI, x, fv, R, fw, an, cJ, fx, fy, s, cK, cL int32
	var cM, cN, cO, cP, cQ, g, j, k, l, cR, fz, fA, fB, fC, cS, cT int32
	var S, cU, bI, cV, cW, cX, bJ, q, cY, fD, fE, cZ, fF, fG, fH, t int32
	var y, c0, fI, fJ, c1, fK, fL, fM, h, c2, fN, fO, c3, fP, fQ, fR int32
	var i, c4, c5, c6, fS, fT, c7, fU, fV, fW, n, c8, fX, fY, c9, fZ int32
	var f0, f1, r, da, f2, f3, db, f4, f5, f6, u, dc, f7, f8, dd, f9 int32
	var ga, gb, z, gc, gd, bK, bL, de, df, dg, dh, di, T, dj, A, ge int32
	var B, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, o, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, aR, aS, aT, aU, ea, eb, gf, gg, gh, gi int32
	var gj, p, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var ec, ed, U, V, v, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ee, ef, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, eg int32
	var eh, aD, C, D, E, a8, F, G, H, aE, aF, aG, I, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, b1, a9, ba, bb int32
	var bc, bd, ex, ey, J, K, L, N, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, w, be, eI, eJ, bf, eK, eL, bg, eM, eN, bh, eO, eP, aH, bi int32
	var gk, gl, gm, bj, eQ, eR, bk, eS, eT, bl, eU, eV, bm, eW, eX, eY int32
	var aI int32
	var eZ, gn, gp int64
	_, _, _, _, _ = e6, fo, fr, gj, gm
	e0 = m.G0
	b = e0 - 176
	m.G0 = b
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	bn = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e1
	gn = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gp
	if l3 == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto b
	}
	if aJ == 0 {
		goto F
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 40138
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 21106
	e4 = m.G13
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aK+104387, b+48)
	a = m.M
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm == 0 {
		goto n
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eW {
		goto n
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eX
	if eX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
n:
	eY = m.G1
	Fn8910(m, eY+40110, 288, eY+1306)
	a = m.M
	aI = 0
d:
	m.G0 = b + 176
	return aI
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bj == 0 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eQ {
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eR
	if eR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 40138
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi + 21106
	gk = m.G13
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, bi+104387, b+80)
	a = m.M
	goto b
aj:
	aH = P + 2
	goto a
ak:
	aH = P + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
al:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ff, b+128, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if d == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G32
	if cl == fg {
		goto am
	}
	fh = m.G37
	if cl != fh {
		goto an
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 4 {
		ah = cm
		goto K
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < co {
		bC = cn
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = co + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = fi
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cp {
		bD = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cp + 1
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = fj
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		cr = bD
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = fk
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cs <= 1073741823 {
		bG = bE
		cA = cs
		cB = aL
		cC = aM
		cD = aN
		goto L
	}
	ai = bE
	aj = aL
	ak = aM
	al = aN
M:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		g = ai
		j = aj
		k = ak
		l = al
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cM = ai
		cN = d
		cO = aj
		cP = ak
		cQ = al
		goto N
	}
	g = ai
	j = aj
	k = ak
	l = al
g:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
ar:
	fz = m.G12
	if g == fz {
		goto O
	}
	fA = m.G11
	if g == fA {
		goto O
	}
	fB = m.G5
	if g != fB {
		goto as
	}
O:
	fC = m.G12
	cU = base.B2i32(g == fC)
at:
	if cU == 0 {
		goto au
	}
	bI = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if cV < 1073741824 {
		cX = cV
		bJ = bI
		goto P
	}
	q = bI
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G10
	fE = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[146])))
	if cY == fD {
		goto av
	}
	fF = m.G38
	if cY != fF {
		goto aw
	}
av:
	fG = Fn9076(m, c, cZ)
	a = m.M
	t = fG
ax:
	if t != 0 {
		goto ay
	}
	y = 0
	U = k
	V = e
	v = q
	W = y
	X = y
	Y = y
	Z = 298
	aa = y
	ab = y
	ac = y
	ad = g
	ae = l
	af = j
	ag = y
h:
	if v == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if V == 0 {
		aD = U
		C = W
		D = X
		E = Y
		a8 = Z
		F = aa
		G = ab
		H = ac
		aE = ad
		aF = ae
		aG = af
		I = ag
		goto p
	}
	aV = U
	aW = V
	aX = W
	aY = X
	aZ = Y
	a0 = Z
	a1 = aa
	a2 = ab
	a3 = ac
	a4 = ad
	a5 = ae
	a6 = af
	a7 = ag
az:
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		aD = aV
		C = aX
		D = aY
		E = aZ
		a8 = a0
		F = a1
		G = a2
		H = a3
		aE = a4
		aF = a5
		aG = a6
		I = a7
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		aD = aV
		C = aX
		D = aY
		E = aZ
		a8 = a0
		F = a1
		G = a2
		H = a3
		aE = a4
		aF = a5
		aG = a6
		I = a7
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aD = aV
	C = aX
	D = aY
	E = aZ
	a8 = a0
	F = a1
	G = a2
	H = a3
	aE = a4
	aF = a5
	aG = a6
	I = a7
p:
	if I == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if D == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto u
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < es {
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = et
	if et != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	ew = m.G1
	Fn8910(m, ew+40110, a8, ew+1306)
	a = m.M
	b1 = 0
	if aG == b1 {
		J = aD
		K = b1
		L = aE
		N = aF
		goto x
	}
	a9 = aD
	ba = b1
	bb = aE
	bc = aF
	bd = aG
aA:
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		J = a9
		K = ba
		L = bb
		N = bc
		goto x
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		J = a9
		K = ba
		L = bb
		N = bc
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	J = a9
	K = ba
	L = bb
	N = bc
x:
	if J == 0 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ez {
		goto y
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eA
	if eA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	eB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eB {
		goto z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eC
	if eC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if L == 0 {
		w = K
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eD {
		w = K
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eE
	if eE != 0 {
		w = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	w = K
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eI {
		goto A
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
A:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		goto C
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eN
	if eN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bh == 0 {
		aI = w
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eO {
		aI = w
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eP
	if eP != 0 {
		aI = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aI = w
	goto d
R:
	cb = 0
	cc = (cb - l2) & 3
	if cc == cb {
		bA = l2
		goto aB
	}
	by = b + 112 + l2<<2
	cd = cc
	bz = l2
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if e9 == 0 {
		aH = bz
		goto a
	}
	ce = bz + 1
	cf = cd + -1
	if cf != 0 {
		by = by + 4
		cd = cf
		bz = ce
		goto aC
	}
	bA = ce
aB:
	if uint32(l2+-1) < 3 {
		goto e
	}
	O = b + 112 + bA<<2
	P = bA
aD:
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if fa == 0 {
		aH = P
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fb != 0 {
		goto aE
	}
	aH = P + 1
	goto a
ag:
	bx = 0
	e7 = m.G1
	e8 = Fn9038(m, l3, b2, b+128, bx, b+112, l2, aJ, e7+40138, bx)
	a = m.M
	if e8 < bx {
		goto b
	}
	goto R
F:
	if l2 != 4 {
		goto ai
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b7 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < b8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = b8 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ca {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ca + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	goto e
G:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	bs = 0
	e2 = m.G1
	e3 = Fn9038(m, l3, b2, b+128, bs, b+112, l2, aJ, e2+40138, bs)
	a = m.M
	if e3 < bs {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto R
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b5 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	goto G
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	goto H
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b3 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	goto I
aE:
	fc = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fc == 0 {
		goto aj
	}
	fd = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fd == 0 {
		goto ak
	}
	cg = 4
	ch = P + cg
	if ch != cg {
		O = O + 16
		P = ch
		goto aD
	}
	goto e
f:
	eH = m.G1
	Fn8910(m, eH+40110, 294, eH+1306)
	a = m.M
	w = 0
	goto i
j:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto f
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
D:
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ec {
		U = ao
		V = ap
		v = aq
		W = ar
		X = as
		Y = at
		Z = au
		aa = av
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		goto h
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ed
	if ed != 0 {
		U = ao
		V = ap
		v = aq
		W = ar
		X = as
		Y = at
		Z = au
		aa = av
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	U = ao
	V = ap
	v = aq
	W = ar
	X = as
	Y = at
	Z = au
	aa = av
	ab = aw
	ac = ax
	ad = ay
	ae = az
	af = aA
	ag = aB
	goto h
S:
	if b0 == 0 {
		U = bM
		V = bN
		v = bO
		W = bP
		X = bQ
		Y = bR
		Z = bS
		aa = bT
		ab = bU
		ac = bV
		ad = bW
		ae = bX
		af = bY
		ag = bZ
		goto h
	}
	ao = bM
	ap = bN
	aq = bO
	ar = bP
	as = bQ
	at = bR
	au = bS
	av = bT
	aw = bU
	ax = bV
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	goto D
k:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	gf = Fn9056(m)
	a = m.M
	if gf != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	gg = m.G1
	gh = m.G26
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+41674, b+32)
	a = m.M
aN:
	p = 0
	bM = p
	bN = aS
	bO = aU
	bP = p
	bQ = p
	bR = p
	bS = 294
	bT = p
	bU = p
	bV = p
	bW = p
	bX = p
	bY = p
	bZ = 0
	b0 = Q
	goto S
N:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	g = cM
	j = cO
	k = cP
	l = cQ
	goto g
an:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f == 0 {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	Q = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if Q != 0 {
		goto aO
	}
	bH = 0
	aR = bH
	aS = bH
	aT = fs + 21106
	aU = bH
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cA + 1
	ai = bG
	aj = cB
	ak = cC
	al = cD
	goto M
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cw + 1
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cx + 1
aR:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cy {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cy + 1
aS:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741824 <= cz {
		ai = bF
		aj = aO
		ak = aP
		al = aQ
		goto M
	}
	bG = bF
	cA = cz
	cB = aO
	cC = aP
	cD = aQ
	goto L
K:
	if ah < 5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	fl = m.G1
	fm = m.G26
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+104471, b)
	a = m.M
	goto j
am:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ct == 4 {
		goto aP
	}
	ah = ct
	goto K
aT:
	if ah < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	cu = m.G1
	if ah == 1 {
		goto aU
	}
	cv = 21106
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu + cv
	fp = m.G26
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, cu+41674, b+16)
	a = m.M
	goto j
aU:
	cv = 104795
	goto aV
aO:
	fu = m.G1
	cI = 0
	x = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		aR = 1
		aS = cI
		aT = fu + 104795
		aU = 0
		goto k
	}
	fv = m.G1
	R = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if R == 0 {
		aR = 2
		aS = cI
		aT = fv + 21106
		aU = x
		goto k
	}
	fw = m.G1
	an = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if an == 0 {
		aR = 3
		aS = R
		aT = fw + 21106
		aU = x
		goto k
	}
	cJ = 0
	fx = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	fy = Fn9059(m, fx, 4)
	a = m.M
	if !(cJ <= fy) {
		s = 0
		ao = s
		ap = R
		aq = x
		ar = f
		as = cJ
		at = s
		au = 294
		av = s
		aw = s
		ax = s
		ay = s
		az = s
		aA = s
		aB = an
		aC = Q
		goto D
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		g = an
		j = Q
		k = x
		l = R
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		g = an
		j = Q
		k = x
		l = R
		goto g
	}
	cM = an
	cN = f
	cO = Q
	cP = x
	cQ = R
	goto N
as:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cS <= cT {
		cU = cT
		goto at
	}
	S = 0
	aV = k
	aW = e
	aX = cS
	aY = S
	aZ = S
	a0 = 297
	a1 = S
	a2 = S
	a3 = S
	a4 = g
	a5 = l
	a6 = j
	a7 = S
	goto az
P:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cX + 1
	q = bJ
	goto Q
au:
	cW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cW {
		q = bB
		goto Q
	}
	cX = cW
	bJ = bB
	goto P
aw:
	fH = m.Env.PyObject_GetItem(m, c, cZ)
	a = m.M
	t = fH
	goto ax
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = m.G10
	fJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[149])))
	if c0 == fI {
		goto aW
	}
	fK = m.G38
	if c0 != fK {
		goto aX
	}
aW:
	fL = Fn9076(m, c, c1)
	a = m.M
	h = fL
aY:
	if h != 0 {
		goto aZ
	}
	c4 = 0
	c5 = 299
a0:
	dS = c4
	dT = 0
	dU = c5
a1:
	dV = dS
	dW = dT
	dX = 0
	dY = dU
a2:
	dZ = dV
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = 0
a3:
	d4 = dZ
	d5 = d0
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = 0
a4:
	ao = k
	ap = e
	aq = q
	ar = d4
	as = d5
	at = d6
	au = d7
	av = d8
	aw = d9
	ax = 0
	ay = g
	az = l
	aA = j
	aB = 0
	aC = t
	goto D
aX:
	fM = m.Env.PyObject_GetItem(m, c, c1)
	a = m.M
	h = fM
	goto aY
a5:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G10
	fT = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[152])))
	if c6 == fS {
		goto a6
	}
	fU = m.G38
	if c6 != fU {
		goto a7
	}
a6:
	fV = Fn9076(m, c, c7)
	a = m.M
	n = fV
a8:
	if n != 0 {
		goto a9
	}
	dS = h
	dT = i
	dU = 304
	goto a1
aZ:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = m.G10
	fO = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[150])))
	if c2 == fN {
		goto ba
	}
	fP = m.G38
	if c2 != fP {
		goto bb
	}
ba:
	fQ = Fn9076(m, c, c3)
	a = m.M
	i = fQ
bc:
	if i != 0 {
		goto a5
	}
	c4 = h
	c5 = 300
	goto a0
bb:
	fR = m.Env.PyObject_GetItem(m, c, c3)
	a = m.M
	i = fR
	goto bc
a7:
	fW = m.Env.PyObject_GetItem(m, c, c7)
	a = m.M
	n = fW
	goto a8
a9:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G10
	fY = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[153])))
	if c8 == fX {
		goto bd
	}
	fZ = m.G38
	if c8 != fZ {
		goto be
	}
bd:
	f0 = Fn9076(m, c, c9)
	a = m.M
	r = f0
bf:
	if r != 0 {
		goto bg
	}
	dV = h
	dW = i
	dX = n
	dY = 305
	goto a2
be:
	f1 = m.Env.PyObject_GetItem(m, c, c9)
	a = m.M
	r = f1
	goto bf
bg:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = m.G10
	f3 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[154])))
	if da == f2 {
		goto bh
	}
	f4 = m.G38
	if da != f4 {
		goto bi
	}
bh:
	f5 = Fn9076(m, c, db)
	a = m.M
	u = f5
bj:
	if u != 0 {
		goto bk
	}
	dZ = h
	d0 = i
	d1 = n
	d2 = 306
	d3 = r
	goto a3
bi:
	f6 = m.Env.PyObject_GetItem(m, c, db)
	a = m.M
	u = f6
	goto bj
bk:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = m.G10
	f8 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[155])))
	if dc == f7 {
		goto bl
	}
	f9 = m.G38
	if dc != f9 {
		goto bm
	}
bl:
	ga = Fn9076(m, c, dd)
	a = m.M
	z = ga
bn:
	if z != 0 {
		goto bo
	}
	d4 = h
	d5 = i
	d6 = n
	d7 = 307
	d8 = r
	d9 = u
	goto a4
bm:
	gb = m.Env.PyObject_GetItem(m, c, dd)
	a = m.M
	z = gb
	goto bn
bo:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G22
	if gc == gd {
		goto bp
	}
	di = b + 128 | 4
	T = e
	dj = -2147483647
	A = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	ge = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[169])))
	if B != 0 {
		goto br
	}
	dI = T
	dJ = q
	dK = h
	dL = i
	dM = n
	dN = r
	dO = u
	dP = z
	dQ = A
	dR = t
bs:
	bM = k
	bN = dI
	bO = dJ
	bP = dK
	bQ = dL
	bR = dM
	bS = 296
	bT = dN
	bU = dO
	bV = dP
	bW = g
	bX = l
	bY = j
	bZ = dQ
	b0 = dR
	goto S
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < de {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = de + 1
bt:
	df = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < df {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = df + 1
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto V
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	di = b + 128
	T = bK
	dj = 2
	A = bL
	goto bq
bv:
	a9 = k
	ba = dl
	bb = g
	bc = l
	bd = j
	goto aA
br:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dk + 1
bw:
	dl = m.Env.PyObject_Vectorcall(m, T, di, dj, B)
	a = m.M
	if A == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto W
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto Y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	dA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	if dl != 0 {
		goto bv
	}
	o = 0
	dI = o
	dJ = o
	dK = o
	dL = o
	dM = o
	dN = o
	dO = o
	dP = o
	dQ = o
	dR = o
	goto bs
}
