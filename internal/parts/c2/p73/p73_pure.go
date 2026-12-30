//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p72"
	"unsafe"
)

func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fR, b, cf, fS, aV, cg, bu, ch, bv, ci, bw, fT, fU, bx, cj, by int32
	var ck, aW, fV, fW, fX, bz, fY, fZ, cl, bA, bB, cm, f0, cn, co, bC int32
	var ab, ac, f1, f2, f3, f4, cp, h, cq, I, f5, f6, f7, f8, cr, cs int32
	var ct, cu, cv, bD, cw, as, bE, f9, bF, cx, ga, gb, cy, gc, bG, cz int32
	var gd, ge, cA, gf, cB, gg, cC, gh, gi, J, bH, gj, cD, gk, cE, gl int32
	var gm, d, K, cF, cG, gn, cH, gp, cI, gq, gr, L, cJ, gs, cK, gt int32
	var cL, gu, gv, f, cM, cN, cO, cP, cQ, cR, W, cS, cT, gw, gx, gy int32
	var gz, cU, cV, cW, cX, gA, gB, cY, cZ, c0, c1, c2, c3, j, gC, c4 int32
	var gD, c5, gE, gF, t, c6, c7, gG, gH, c8, k, c9, bI, da, db, dc int32
	var N, O, P, Q, R, bJ, dd, gI, gJ, de, df, aX, dg, gK, bK, aY int32
	var dh, gL, di, bL, dj, dk, at, gM, gN, gO, gP, bM, dl, dm, dn, gQ int32
	var gR, gS, aZ, do, a0, dp, bN, dq, dr, ds, dt, bO, au, av, aw, du int32
	var dv, o, dw, dx, gT, gU, a1, X, dy, gV, ad, gW, ax, dz, gX, gY int32
	var a2, dA, dB, dC, dD, dE, dF, c, g, i, gZ, g0, g1, g2, dG, dH int32
	var dI, dJ, g3, g4, dK, v, dL, dM, dN, g5, g6, g7, g8, dO, dP, dQ int32
	var dR, dS, dT, g9, ha, dU, w, dV, dW, hb, hc, hd, he, dX, dY, dZ int32
	var d0, d1, d2, hf, hg, x, d3, d4, d5, hh, d6, Y, hi, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, hj, eg, eh, ei, p, y, u, ej, hk, hl int32
	var bP, q, ek, el, em, en, hm, hn, eo, ep, eq, a3, ho, er, hp, bQ int32
	var a4, a5, a6, es, r, a7, ay, l, s, hq, hr, et, hs, bR, eu, bS int32
	var ev, bT, ew, bU, ex, ey, ht, hu, hv, ez, eA, eB, eC, az, eD, eE int32
	var e, Z, eF, eG, hw, hx, hy, hz, eH, eI, hA, eJ, hB, hC, hD, hE int32
	var aA, bV, eK, eL, hF, eM, hG, hH, hI, hJ, hK, eN, hL, eO, hM, aB int32
	var hN, eP, hO, bW, eQ, hP, hQ, a8, a9, bX, bY, eR, eS, ba, bb, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, bZ, b0, bc, fg, fh, hR, hS, hT, hU, hV int32
	var fi, n, bd, be, bf, bg, bh, bi, bj, ae, bk, bl, bm, bn, bo, fj int32
	var fk, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, fl, fm, aC, aD int32
	var S, T, aE, U, aF, aG, aH, aI, aJ, fn, fo, fp, fq, fr, fs, z int32
	var A, B, C, D, E, F, G, ft, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, V, H, aa, fG int32
	var fH, bp, fI, fJ, bq, fK, fL, aS, br, hW, hX, hY, bs, fM, fN, bt int32
	var fO, fP, fQ, aT, aU int32
	var hZ int64
	_, _, _, _, _ = fX, gP, gS, hV, hY
	fR = m.G0
	b = fR - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cf = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fS
	hZ = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hZ
	if l3 == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto g
	}
	if aV == 0 {
		goto K
	}
	cg = l1 + l2<<2
	switch l2 {
	case 0:
		goto aB
	case 1:
		goto L
	case 2:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 53556
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 27635
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aW+124861, b+48)
	a = m.M
h:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bt == 0 {
		goto s
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fO {
		goto s
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fP
	if fP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
s:
	fQ = m.G1
	Fn3457(m, fQ+53539, 284, fQ+4472)
	a = m.M
	aT = 0
	aU = b
i:
	m.G0 = aU + 128
	return aT
g:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bs == 0 {
		goto h
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fM {
		goto h
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fN
	if fN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 53556
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br + 27635
	hW = m.G15
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, br+124861, b+80)
	a = m.M
	goto g
aE:
	aS = ab + 2
	goto d
aF:
	aS = ab + 3
	goto d
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cq + 1
aG:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f5 = m.G18
	if h == f5 {
		goto M
	}
	f6 = m.G17
	if h == f6 {
		goto M
	}
	f7 = m.G5
	if h != f7 {
		goto aH
	}
M:
	f8 = m.G18
	cu = base.B2i32(h == f8)
aI:
	if cu != 0 {
		goto aJ
	}
	cv = 0
	bD = m.Env.PyList_New(m, cv)
	a = m.M
	if bD != 0 {
		goto aK
	}
	cw = 0
	N = 287
	O = h
	P = cv
	Q = cw
	R = cw
b:
	bJ = 0
	z = N
	A = O
	B = P
	C = Q
	D = R
	E = bJ
	F = bJ
	G = bJ
a:
	ft = m.G1
	Fn3457(m, ft+53539, z, ft+4472)
	a = m.M
	aK = 0
	aL = A
	aM = B
	aN = C
	aO = D
	aP = E
	aQ = F
	aR = G
aL:
	if aM == 0 {
		goto t
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fu {
		goto t
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fv
	if fv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
t:
	if aN == 0 {
		goto u
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fw {
		goto u
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fx
	if fx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if aO == 0 {
		goto v
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto v
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
v:
	if aP == 0 {
		goto w
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fA {
		goto w
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fB
	if fB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
w:
	if aR == 0 {
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fC {
		goto x
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fD
	if fD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	if aQ == 0 {
		V = aK
		H = b
		aa = aL
		goto k
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fE {
		V = aK
		H = b
		aa = aL
		goto k
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fF
	if fF != 0 {
		V = aK
		H = b
		aa = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	V = aK
	H = b
	aa = aL
k:
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto N
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(H)+104))
	if bp == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(H)+108))
	if bq == 0 {
		aT = V
		aU = H
		goto i
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fK {
		aT = V
		aU = H
		goto i
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL
	if fL != 0 {
		aT = V
		aU = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aT = V
	aU = H
	goto i
O:
	cl = (2 - l2) & 3
	if cl == 0 {
		bC = l2
		goto aM
	}
	bA = l2
	bB = b + 104 + l2<<2
	cm = cl
aN:
	f0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if f0 == 0 {
		aS = bA
		goto d
	}
	cn = bA + 1
	co = cm + -1
	if co != 0 {
		bA = cn
		bB = bB + 4
		cm = co
		goto aN
	}
	bC = cn
aM:
	if uint32(l2+1) < 3 {
		goto j
	}
	ab = bC
	ac = b + 104 + bC<<2
aO:
	f1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if f1 == 0 {
		aS = ab
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if f2 != 0 {
		goto aP
	}
	aS = ab + 1
	goto d
aB:
	bz = 0
	fY = m.G1
	fZ = Fn3584(m, l3, cg, b+112, bz, b+104, l2, aV, fY+53556, bz)
	a = m.M
	if fZ < bz {
		goto g
	}
	goto O
K:
	if l2 != 2 {
		goto aD
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cj + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ck {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ck + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	goto j
L:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ci {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ci + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = 0
	fT = m.G1
	fU = Fn3584(m, l3, cg, b+112, bw, b+104, l2, aV, fT+53556, bw)
	a = m.M
	if fU < bw {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto O
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ch {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ch + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	goto L
aP:
	f3 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if f3 == 0 {
		goto aE
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if f4 == 0 {
		goto aF
	}
	cp = ab + 4
	if cp != 2 {
		ab = cp
		ac = ac + 16
		goto aO
	}
	goto j
e:
	if T == 0 {
		goto z
	}
	fn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fn {
		goto z
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fo
	if fo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if U == 0 {
		goto A
	}
	fp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fp {
		goto A
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fq
	if fq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if S == 0 {
		goto B
	}
	fr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fr {
		goto B
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fs
	if fs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	z = aC
	A = aE
	B = aF
	C = aG
	D = aH
	E = aJ
	F = aI
	G = aD
	goto a
l:
	fl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fl {
		aC = ag
		aD = ah
		S = ai
		T = aj
		aE = al
		U = am
		aF = an
		aG = ao
		aH = ap
		aI = aq
		aJ = ar
		goto e
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fm
	if fm != 0 {
		aC = ag
		aD = ah
		S = ai
		T = aj
		aE = al
		U = am
		aF = an
		aG = ao
		aH = ap
		aI = aq
		aJ = ar
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aC = ag
	aD = ah
	S = ai
	T = aj
	aE = al
	U = am
	aF = an
	aG = ao
	aH = ap
	aI = aq
	aJ = ar
	goto e
C:
	af = 0
	ag = cd
	ah = af
	ai = af
	aj = ce
	ak = k
	al = j
	am = af
	an = d
	ao = f
	ap = af
	aq = af
	ar = af
	goto l
P:
	if b5 == 0 {
		aC = b1
		aD = b2
		S = b3
		T = b4
		aE = b6
		U = b7
		aF = b8
		aG = b9
		aH = ca
		aI = cb
		aJ = cc
		goto e
	}
	ag = b1
	ah = b2
	ai = b3
	aj = b4
	ak = b5
	al = b6
	am = b7
	an = b8
	ao = b9
	ap = ca
	aq = cb
	ar = cc
	goto l
m:
	fj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fj {
		goto Q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fk
	if fk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	b1 = bd
	b2 = bl
	b3 = bn
	b4 = be
	b5 = bf
	b6 = bg
	b7 = bo
	b8 = bi
	b9 = bj
	ca = bh
	cb = bm
	cc = bk
	goto P
aU:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gI = m.G13
	if dd == gI {
		goto aV
	}
	gJ = m.G14
	if dd != gJ {
		goto aW
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if de != 3 {
		at = de
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dg {
		bK = df
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dg + 1
	gK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bK = gK
aX:
	aY = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dh {
		di = bK
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dh + 1
	gL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	di = gL
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(di)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if dj <= 1073741823 {
		dr = dj
		ds = aX
		dt = aY
		bO = bL
		goto S
	}
	au = aX
	av = aY
	aw = bL
T:
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < du {
		c = au
		g = av
		i = aw
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dv
	if dv == 0 {
		dC = k
		dD = au
		dE = av
		dF = aw
		goto U
	}
	c = au
	g = av
	i = aw
n:
	gZ = m.G18
	if g == gZ {
		goto V
	}
	g0 = m.G17
	if g == g0 {
		goto V
	}
	g1 = m.G5
	if g != g1 {
		goto aZ
	}
V:
	g2 = m.G18
	dI = base.B2i32(g == g2)
a0:
	if dI == 0 {
		goto a1
	}
	p = g
	y = 0
o:
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u != 0 {
		goto a2
	}
	z = 301
	A = j
	B = d
	C = f
	D = c
	E = p
	F = y
	G = i
	goto a
aH:
	cr = 0
	cs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cr <= cs {
		cu = cs
		goto aI
	}
	ct = 0
	N = 286
	O = h
	P = cr
	Q = ct
	R = ct
	goto b
a3:
	cS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cS {
		goto W
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cT
	if cT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	gw = m.G18
	if f == gw {
		goto X
	}
	gx = m.G17
	if f == gx {
		goto X
	}
	gy = m.G5
	if f != gy {
		goto a4
	}
X:
	gz = m.G18
	cW = base.B2i32(f == gz)
a5:
	if cW == 0 {
		j = h
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cX + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	cY = 0
	cZ = m.Env.PyObject_VectorcallMethod(m, gB, b+112, int32(-2147483645), cY)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto Z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	if cZ != 0 {
		goto a7
	}
	N = 291
	O = h
	P = d
	Q = f
	R = cY
	goto b
aa:
	W = 0
	bd = cN
	be = W
	bf = W
	bg = h
	bh = cO
	bi = cP
	bj = cQ
	ae = cR
	bk = W
	bl = W
	bm = W
	bn = W
	bo = W
	goto m
aJ:
	gf = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[3])))
	gg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if cC == 0 {
		goto a8
	}
	gh = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, I, cB)
	a = m.M
	J = gh
a9:
	if J != 0 {
		goto ba
	}
	bH = 0
	N = 288
	O = h
	P = bH
	Q = bH
	R = bH
	goto b
aK:
	as = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if as == 0 {
		bE = 0
		cN = 287
		cO = bE
		cP = bE
		cQ = bE
		cR = bD
		goto aa
	}
	f9 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[4])))
	cx = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cx {
		cy = bF
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cx + 1
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[4])))
	cy = gb
bb:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = cy
	gc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[4])))
	cz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cz {
		cA = bG
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cz + 1
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[4])))
	cA = ge
bc:
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = cA
	V = as
	H = b
	aa = h
	goto k
a8:
	gi = m.Env.PyObject_GetAttr(m, I, cB)
	a = m.M
	J = gi
	goto a9
ba:
	gj = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[5])))
	gk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cE == 0 {
		goto bd
	}
	gl = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, J, cD)
	a = m.M
	d = gl
be:
	if d != 0 {
		goto bf
	}
	K = 0
	ag = 288
	ah = K
	ai = K
	aj = K
	ak = J
	al = h
	am = K
	an = K
	ao = K
	ap = K
	aq = K
	ar = K
	goto l
bd:
	gm = m.Env.PyObject_GetAttr(m, J, cD)
	a = m.M
	d = gm
	goto be
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	gn = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[3])))
	gp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cI == 0 {
		goto bg
	}
	gq = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, I, cH)
	a = m.M
	L = gq
bh:
	if L != 0 {
		goto bi
	}
	cJ = 0
	N = 289
	O = h
	P = d
	Q = cJ
	R = cJ
	goto b
bg:
	gr = m.Env.PyObject_GetAttr(m, I, cH)
	a = m.M
	L = gr
	goto bh
bi:
	gs = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[6])))
	gt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if cL == 0 {
		goto bj
	}
	gu = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, L, cK)
	a = m.M
	f = gu
bk:
	if f != 0 {
		goto a3
	}
	cM = 0
	cN = 289
	cO = cM
	cP = d
	cQ = cM
	cR = L
	goto aa
bj:
	gv = m.Env.PyObject_GetAttr(m, L, cK)
	a = m.M
	f = gv
	goto bk
a4:
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cU <= cV {
		cW = cV
		goto a5
	}
	N = 290
	O = h
	P = d
	Q = f
	R = cU
	goto b
Y:
	gC = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[3])))
	gD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if c5 == 0 {
		goto bl
	}
	gE = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, I, c4)
	a = m.M
	t = gE
bm:
	c6 = 292
	if t != 0 {
		goto bn
	}
	N = c6
	O = j
	P = d
	Q = f
	R = 0
	goto b
a7:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	j = cZ
	goto Y
bl:
	gF = m.Env.PyObject_GetAttr(m, I, c4)
	a = m.M
	t = gF
	goto bm
bn:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c7 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	c8 = 0
	k = m.Env.PyObject_VectorcallMethod(m, gH, b+112, int32(-2147483646), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto D
	}
	bI = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		db = bI
		goto bp
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < da {
		goto D
	}
	db = da
bp:
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if k != 0 {
		goto aU
	}
	N = c6
	O = j
	P = d
	Q = f
	R = c8
	goto b
E:
	fg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fg {
		goto ad
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fh
	if fh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	hR = Fn3653(m)
	a = m.M
	if hR != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	hS = m.G1
	hT = m.G9
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+53039, b+32)
	a = m.M
bq:
	fi = 292
	n = 0
	if bc == n {
		aC = fi
		aD = n
		S = n
		T = X
		aE = j
		U = n
		aF = d
		aG = f
		aH = n
		aI = n
		aJ = n
		goto e
	}
	bd = fi
	be = X
	bf = n
	bg = j
	bh = n
	bi = d
	bj = f
	ae = bc
	bk = n
	bl = n
	bm = n
	bn = n
	bo = n
	goto m
U:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	c = dD
	g = dE
	i = dF
	goto n
br:
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dw {
		goto ae
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dx
	if dx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(gU)+112))
	X = m.T0[a1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if X != 0 {
		goto bs
	}
	dy = 0
	bZ = gT + 27635
	b0 = dy
	bc = dy
	goto E
af:
	cd = 292
	ce = 0
	goto C
aW:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o != 0 {
		goto br
	}
	goto af
S:
	*(*int32)(unsafe.Add(a, uint32(bO))) = dr + 1
	au = ds
	av = dt
	aw = bO
	goto T
bt:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	do = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < do {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = do + 1
bu:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dp {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dp + 1
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741824 <= dq {
		au = aZ
		av = a0
		aw = bN
		goto T
	}
	dr = dq
	ds = aZ
	dt = a0
	bO = bN
	goto S
R:
	if at < 4 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gM = m.G1
	gN = m.G9
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, gM+124945, b)
	a = m.M
	goto af
aV:
	dk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dk == 3 {
		goto bt
	}
	at = dk
	goto R
bw:
	bM = 0
	dl = 292
	if at < bM {
		cd = dl
		ce = bM
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	dm = m.G1
	if at == 1 {
		goto bx
	}
	dn = 27635
by:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm + dn
	gQ = m.G9
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, dm+53039, b+16)
	a = m.M
	cd = dl
	ce = bM
	goto C
bx:
	dn = 125320
	goto by
bs:
	gV = m.G1
	ad = m.T0[a1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ad == 0 {
		bZ = gV + 125320
		b0 = 1
		bc = 0
		goto E
	}
	gW = m.G1
	ax = m.T0[a1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ax == 0 {
		bZ = gW + 27635
		b0 = 2
		bc = ad
		goto E
	}
	dz = 0
	gX = m.T0[a1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gY = Fn3652(m, gX, 3)
	a = m.M
	if !(dz <= gY) {
		a2 = 0
		bd = 292
		be = X
		bf = a2
		bg = j
		bh = dz
		bi = d
		bj = f
		ae = ad
		bk = a2
		bl = a2
		bm = a2
		bn = o
		bo = ax
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(dA <= 1073741823) {
		c = X
		g = ad
		i = ax
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	if dB != 0 {
		c = X
		g = ad
		i = ax
		goto n
	}
	dC = o
	dD = X
	dE = ad
	dF = ax
	goto U
aZ:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dG <= dH {
		dI = dH
		goto a0
	}
	z = 293
	A = j
	B = d
	C = f
	D = c
	E = g
	F = dG
	G = i
	goto a
ag:
	ff = 0
	b1 = fa
	b2 = i
	b3 = fb
	b4 = ff
	b5 = fc
	b6 = j
	b7 = ff
	b8 = d
	b9 = f
	ca = c
	cb = fd
	cc = fe
	goto P
ah:
	fa = 293
	fb = 0
	fc = e8
	fd = e9
	fe = g
	goto ag
ai:
	ag = e2
	ah = i
	ai = 0
	aj = e3
	ak = e4
	al = j
	am = e5
	an = d
	ao = f
	ap = c
	aq = e7
	ar = e6
	goto l
aj:
	e2 = eX
	e3 = eY
	e4 = eZ
	e5 = 0
	e6 = e0
	e7 = e1
	goto ai
ak:
	bd = eT
	be = 0
	bf = u
	bg = j
	bh = c
	bi = d
	bj = f
	ae = eU
	bk = p
	bl = i
	bm = y
	bn = eV
	bo = eW
	goto m
p:
	eT = ba
	eU = r
	eV = bb
	eW = 0
	goto ak
al:
	bX = 0
	bY = 301
	eR = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eR {
		ba = bY
		bb = bX
		goto p
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eS
	if eS != 0 {
		ba = bY
		bb = bX
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ba = bY
	bb = bX
	goto p
F:
	if a8 != 0 {
		a9 = a8
		goto al
	}
	ba = 301
	bb = 0
	goto p
bz:
	eX = 295
	eY = d8
	eZ = Y
	e0 = g
	e1 = x
	goto aj
a1:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dK = 0
	v = m.Env.PyObject_VectorcallMethod(m, g4, b+112, int32(-2147483646), dK)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto am
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dN = 293
	if v == 0 {
		z = dN
		A = j
		B = d
		C = f
		D = c
		E = g
		F = dK
		G = i
		goto a
	}
	g5 = m.G18
	if v == g5 {
		goto an
	}
	g6 = m.G17
	if v == g6 {
		goto an
	}
	g7 = m.G5
	if v != g7 {
		goto bB
	}
an:
	g8 = m.G18
	dQ = base.B2i32(v == g8)
bC:
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto ao
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dS
	if dS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	if dQ != 0 {
		goto bD
	}
	p = g
	y = 0
	goto o
bB:
	dO = 0
	dP = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dP < dO {
		e8 = v
		e9 = dO
		goto ah
	}
	dQ = dP
	goto bC
bD:
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dT + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dU = 0
	w = m.Env.PyObject_VectorcallMethod(m, ha, b+112, int32(-2147483646), dU)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto ap
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if w == 0 {
		z = dN
		A = j
		B = d
		C = f
		D = c
		E = g
		F = dU
		G = i
		goto a
	}
	hb = m.G18
	if w == hb {
		goto aq
	}
	hc = m.G17
	if w == hc {
		goto aq
	}
	hd = m.G5
	if w != hd {
		goto bF
	}
aq:
	he = m.G18
	dZ = base.B2i32(w == he)
bG:
	d0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d0 {
		goto ar
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	if dZ == 0 {
		goto bH
	}
	p = g
	y = 0
	goto o
bF:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dY < dX {
		e8 = w
		e9 = dX
		goto ah
	}
	dZ = dY
	goto bG
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d2 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	x = m.Env.PyObject_VectorcallMethod(m, hg, b+112, int32(-2147483646), int32(0))
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if x == 0 {
		z = 294
		A = j
		B = d
		C = f
		D = c
		E = g
		F = 0
		G = i
		goto a
	}
	d5 = 295
	hh = m.Env.PyObject_Size(m, x)
	a = m.M
	switch hh + 1 {
	case 0:
		z = d5
		A = j
		B = d
		C = f
		D = c
		E = g
		F = x
		G = i
		goto a
	default:
	case 5:
		goto bJ
	}
bK:
	hj = m.Env.PyObject_Size(m, x)
	a = m.M
	switch hj + 1 {
	case 0:
		z = 298
		A = j
		B = d
		C = f
		D = c
		E = g
		F = x
		G = i
		goto a
	default:
		p = g
		y = x
		goto o
	case 7:
		goto bL
	}
f:
	p = d
	y = x
	goto o
at:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto f
bJ:
	d6 = 0
	Y = Fn3601(m, x, 2, d6)
	a = m.M
	if Y == d6 {
		z = d5
		A = j
		B = d
		C = f
		D = c
		E = g
		F = x
		G = i
		goto a
	}
	hi = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[11])))
	if Y != d7 {
		goto bM
	}
	ea = 1
bN:
	eb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eb {
		goto au
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ec
	if ec != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	if ea != 0 {
		goto bK
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ed + 1
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ee {
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ef
	if ef == 0 {
		goto at
	}
	goto f
bM:
	d8 = 0
	d9 = m.Env.PyUnicode_Contains(m, d7, Y)
	a = m.M
	if d9 < d8 {
		goto bz
	}
	ea = base.B2i32(d9 != 0)
	goto bN
bL:
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eg + 1
bP:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eh {
		goto f
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ei
	if ei != 0 {
		goto f
	}
	goto at
a2:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ej + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	bP = 0
	q = m.Env.PyObject_VectorcallMethod(m, hl, b+112, int32(-2147483646), bP)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ek {
		goto av
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	if el != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	em = 301
	if q == 0 {
		eX = em
		eY = bP
		eZ = u
		e0 = p
		e1 = y
		goto aj
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G14
	if en == hm {
		goto bR
	}
	hn = m.G13
	if en != hn {
		goto bS
	}
bR:
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if eo <= 1073741823 {
		goto bT
	}
	r = q
	a7 = 0
	ay = 0
G:
	l = 0
	s = a7
c:
	if ay != 0 {
		goto bU
	}
	hq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hr = m.G14
	et = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hq != hr {
		goto bV
	}
	if et <= s {
		goto q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(hs+s<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if eu < 1073741824 {
		bT = bR
		ew = eu
		goto aw
	}
	bU = bR
ax:
	e = bU
	Z = s + 1
bW:
	if l == 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eF {
		goto H
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eG
	if eG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	hw = m.G18
	if e == hw {
		goto ay
	}
	hx = m.G17
	if e == hx {
		goto ay
	}
	hy = m.G5
	if e != hy {
		goto bX
	}
ay:
	hz = m.G18
	eI = base.B2i32(e == hz)
bY:
	if eI == 0 {
		l = e
		s = Z
		goto c
	}
	hA = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[12])))
	if e == eJ {
		l = e
		s = Z
		goto c
	}
	hB = m.G5
	if e == hB {
		goto I
	}
	hC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hD = m.G27
	if hC != hD {
		goto bZ
	}
	hE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hE != 1 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = aA & 32
	eK = int32(uint32(aA)>>2) & 7
	if eK == 1 {
		goto b0
	}
	if eK != 2 {
		goto b1
	}
	if bV == 0 {
		goto b2
	}
	if aA&64 != 0 {
		goto b3
	}
	eL = 28
b4:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(e+eL))))
	aB = hF
r:
	if aB == 46 {
		l = e
		s = Z
		goto c
	}
I:
	hO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hO <= bW {
		goto b5
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bW + 1
	hP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(hP+bW<<2))) = e
	l = e
	s = Z
	goto c
az:
	if 1073741823 < bQ {
		r = a4
		a7 = a5
		ay = a6
		goto G
	}
	es = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = es
	if es != 0 {
		r = a4
		a7 = a5
		ay = a6
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = a4
	a7 = a5
	ay = a6
	goto G
bS:
	a3 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if a3 != 0 {
		goto b7
	}
	e2 = em
	e3 = bP
	e4 = u
	e5 = q
	e6 = p
	e7 = y
	goto ai
bT:
	ep = eo + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	eq = 0
	bQ = ep
	a4 = q
	a5 = eq
	a6 = eq
	goto az
b7:
	ho = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ho)+112))
	if er == 0 {
		eT = 301
		eU = a3
		eV = 0
		eW = q
		goto ak
	}
	hp = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = hp
	a4 = a3
	a5 = -1
	a6 = er
	goto az
q:
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ez {
		goto aA
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eA
	if eA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	if l == 0 {
		goto J
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto J
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	az = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if az != 0 {
		goto b8
	}
	fa = 301
	fb = 0
	fc = u
	fd = y
	fe = p
	goto ag
bU:
	ex = m.T0[ay].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ex != 0 {
		e = ex
		Z = s
		goto bW
	}
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto q
	}
	ht = m.G25
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = Fn3495(m, ey, hu)
	a = m.M
	if hv != 0 {
		goto b9
	}
	a8 = l
	goto F
aw:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ew + 1
	bU = bT
	goto ax
bV:
	if et <= s {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(r+16+s<<2)))
	ev = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ev {
		bU = bS
		goto ax
	}
	bT = bS
	ew = ev
	goto aw
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b8:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = c
	eE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eE {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eE + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = p
	aK = az
	aL = j
	aM = d
	aN = f
	aO = c
	aP = p
	aQ = y
	aR = i
	goto aL
bX:
	eH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eH < 0 {
		a8 = e
		goto F
	}
	eI = eH
	goto bY
bZ:
	hN = m.Env.PyObject_RichCompare(m, e, eJ, int32(3))
	a = m.M
	eP = Fn3592(m, hN)
	a = m.M
	if eP < 0 {
		a8 = e
		goto F
	}
	if eP == 0 {
		l = e
		s = Z
		goto c
	}
	goto I
b1:
	if bV == 0 {
		goto cc
	}
	if aA&64 != 0 {
		goto cd
	}
	eN = 28
ce:
	eO = e + eN
cf:
	hM = *(*int32)(unsafe.Add(a, uint32(eO)))
	aB = hM
	goto r
b2:
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	aB = hK
	goto r
b0:
	if bV == 0 {
		goto cg
	}
	if aA&64 != 0 {
		goto ch
	}
	eM = 28
ci:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(e+eM))))
	aB = hG
	goto r
b3:
	eL = 20
	goto b4
cg:
	hH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	aB = hI
	goto r
ch:
	eM = 20
	goto ci
cc:
	hL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eO = hL
	goto cf
cd:
	eN = 20
	goto ce
b5:
	hQ = m.Env.PyList_Append(m, u, e)
	a = m.M
	if hQ == 0 {
		l = e
		s = Z
		goto c
	}
	a9 = e
	goto al
}
func Fn3915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fb, b, bJ, fc, aw, bK, a2, bL, a3, bM, fd, fe, a4, bN, a5, bO int32
	var ax, ff, fg, fh, fi, fj, bP, a6, a7, bQ, fk, bR, bS, a8, Y, Z int32
	var fl, fm, fn, fo, bT, ah, ai, a9, ay, aa, fp, ba, L, fq, bU, bb int32
	var bV, bc, bW, fr, B, p, q, fs, bX, ft, bY, fu, fv, v, fw, bZ int32
	var fx, b0, fy, fz, c, b1, b2, b3, b4, fA, b5, fB, b6, fC, fD, w int32
	var b7, b8, fE, b9, fF, ca, fG, fH, d, cb, cc, N, fI, bd, O, fJ int32
	var cd, be, ce, bf, cf, fK, C, f, g, cg, fL, fM, ab, aj, ch, ci int32
	var bg, bh, cj, ck, P, D, az, aA, cl, x, cm, cn, co, cp, cq, cr int32
	var fN, fO, ac, ak, cs, ct, bi, bj, cu, cv, Q, E, aB, aC, cw, ad int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, fP, cI, fQ, cJ, aD int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, aE, c2, c3, c4, c5, bk, aF, c6, c7, c8, c9, fR, o, fS int32
	var R, fT, u, fU, fV, fW, al, bl, bm, da, db, bn, bo, dc, bp, fX int32
	var bq, dd, fY, de, br, df, bs, bt, dg, dh, bu, di, fZ, r, aG, f0 int32
	var f1, dj, aH, dk, dl, dm, f2, dn, f3, do, aI, dp, dq, dr, ds, dt int32
	var du, dv, aJ, dw, dx, dy, dz, aK, dA, dB, ae, bv, bw, aL, f4, f5 int32
	var f6, dC, dD, dE, f7, dF, f8, bx, dG, dH, by, dI, dJ, bz, dK, dL int32
	var dM, s, t, dN, aM, dO, dP, dQ, dR, am, f9, dS, ga, dT, gb, gc int32
	var gd, ge, gf, dU, h, i, dV, dW, gg, bA, gh, an, dX, dY, gi, gj int32
	var gk, dZ, bB, ao, d0, gl, d1, gm, gn, aN, bC, gp, gq, d2, d3, gr int32
	var gs, e, d4, d5, bD, d6, gt, bE, gu, ap, d7, d8, gv, gw, gx, bF int32
	var F, gy, gz, aO, aP, d9, ea, eb, ec, aq, af, ed, ee, S, ef, eg int32
	var eh, ei, gA, ej, gB, ek, gC, gD, el, em, en, bG, eo, gE, bH, gF int32
	var ar, ep, eq, gG, gH, gI, bI, G, gJ, gK, aQ, aR, er, es, et, eu int32
	var as, ag, ev, ew, T, ex, ey, ez, eA, eB, eC, gL, eD, gM, eE, gN int32
	var gO, eF, eG, eH, aS, y, z, A, eI, aT, eJ, eK, eL, eM, at, eN int32
	var eO, j, k, l, n, aU, eP, eQ, U, V, W, X, aV, eR, eS, aW int32
	var eT, eU, eV, H, I, J, K, eW, eX, eY, eZ, e0, e1, aX, e2, e3 int32
	var aY, e4, e5, au, aZ, gP, gQ, gR, a0, e6, e7, a1, e8, e9, fa, av int32
	var gS int64
	_, _ = fh, gR
	fb = m.G0
	b = fb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bJ = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fc
	gS = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gS
	if l3 == 0 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto h
	}
	if aw == 0 {
		goto U
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto V
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 25155
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27635
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, ax+124861, b)
	a = m.M
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 == 0 {
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto n
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e9
	if e9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
n:
	fa = m.G1
	Fn3790(m, fa+25143, 284, fa+1905)
	a = m.M
	av = 0
j:
	m.G0 = b + 96
	return av
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a0 == 0 {
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e6 {
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e7
	if e7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 25155
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 27635
	gP = m.G15
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, aZ+124861, b+32)
	a = m.M
	goto h
ax:
	au = Y + 2
	goto e
ay:
	au = Y + 3
	goto e
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	ay = b + 76
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	ba = fp
az:
	L = *(*int32)(unsafe.Add(a, uint32(ba)))
	if L == 0 {
		goto aA
	}
	fq = m.G5
	if L != fq {
		goto aB
	}
aA:
	bU = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bU != 0 {
		ba = bU
		goto az
	}
	bb = 0
	B = bb
	p = bb
	q = bb
aC:
	fs = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[15])))
	ft = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if bY == 0 {
		goto aD
	}
	fu = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, ai, bX)
	a = m.M
	v = fu
aE:
	if v != 0 {
		goto aF
	}
	b1 = 0
aG:
	b2 = 0
	ae = b2
	bv = b1
	bw = b2
	aL = 289
W:
	Fn3777(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Fn3777(m, bw)
	a = m.M
	f4 = m.G4
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = Fn3789(m, aa, f5)
	a = m.M
	if f6 != 0 {
		goto aH
	}
	y = ae
	z = 0
	A = aL
f:
	eI = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = B
	if aT == 0 {
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eJ {
		goto o
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eK
	if eK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eL {
		goto p
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eM
	if eM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	at = 0
	if q == at {
		j = y
		k = at
		l = z
		n = A
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		j = y
		k = at
		l = z
		n = A
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		j = y
		k = at
		l = z
		n = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = y
	k = at
	l = z
	n = A
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aU == 0 {
		U = j
		V = k
		W = l
		X = n
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eP {
		U = j
		V = k
		W = l
		X = n
		goto d
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eQ
	if eQ != 0 {
		U = j
		V = k
		W = l
		X = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	U = j
	V = k
	W = l
	X = n
d:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	eV = m.G1
	Fn3790(m, eV+25143, X, eV+1905)
	a = m.M
	H = 0
	I = U
	J = V
	K = W
l:
	if I == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX == 0 {
		goto v
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		goto v
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e3
	if e3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aY == 0 {
		av = H
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e4 {
		av = H
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e5
	if e5 != 0 {
		av = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	av = H
	goto j
X:
	bP = (2 - l2) & 3
	if bP == 0 {
		a8 = l2
		goto aI
	}
	a6 = l2
	a7 = b + 64 + l2<<2
	bQ = bP
aJ:
	fk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fk == 0 {
		au = a6
		goto e
	}
	bR = a6 + 1
	bS = bQ + -1
	if bS != 0 {
		a6 = bR
		a7 = a7 + 4
		bQ = bS
		goto aJ
	}
	a8 = bR
aI:
	if uint32(l2+1) < 3 {
		goto k
	}
	Y = a8
	Z = b + 64 + a8<<2
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fl == 0 {
		au = Y
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if fm != 0 {
		goto aL
	}
	au = Y + 1
	goto e
au:
	fi = m.G1
	fj = Fn3872(m, l3, bK, b+72, b+64, l2, aw, fi+25155)
	a = m.M
	if fj < 0 {
		goto h
	}
	goto X
U:
	if l2 != 2 {
		goto aw
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	goto k
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	fd = m.G1
	fe = Fn3872(m, l3, bK, b+72, b+64, l2, aw, fd+25155)
	a = m.M
	if fe < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto X
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bL + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	goto V
aL:
	fn = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if fn == 0 {
		goto ax
	}
	fo = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if fo == 0 {
		goto ay
	}
	bT = Y + 4
	if bT != 2 {
		Y = bT
		Z = Z + 16
		goto aK
	}
	goto k
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bV + 1
aQ:
	bc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bW + 1
aR:
	fr = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	B = L
	p = bc
	q = fr
	goto aC
aD:
	fv = m.Env.PyObject_GetAttr(m, ai, bX)
	a = m.M
	v = fv
	goto aE
g:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dV
	dW = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[16])))
	bA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[17])))
	gh = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bA, gh)
	a = m.M
	if an == dV {
		goto aS
	}
	dX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = an
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d0 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gl
	d1 = b + 76
	gm = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[19])))
	gn = m.G42
	aN = *(*int32)(unsafe.Add(a, uint32(gn)))
	bC = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if gm != bC {
		goto aV
	}
	d2 = 24
aW:
	d3 = *(*int32)(unsafe.Add(a, uint32(aN+d2)))
	if d3 == 0 {
		goto Y
	}
	gr = m.T0[d3].(func(*base.Module, int32, int32, int32, int32) int32)(m, aN, d1, -2147483646, 0)
	a = m.M
	e = gr
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	d4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d4 {
		goto Z
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d5
	if d5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if e != 0 {
		goto aY
	}
	j = h
	k = 0
	l = i
	n = 300
	goto a
aZ:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3777(m, gd)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3777(m, ge)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3777(m, gf)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	Fn3792(m, aa, p, B, q)
	a = m.M
	h = ae
	i = dU
	goto g
c:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = B
	if aM == 0 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto w
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dQ {
		goto x
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dR
	if dR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	am = 0
	f9 = m.G5
	if q == am {
		H = f9
		I = s
		J = am
		K = t
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	ga = m.G5
	if 1073741823 < dS {
		H = ga
		I = s
		J = am
		K = t
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	gb = m.G5
	if dT != 0 {
		H = gb
		I = s
		J = am
		K = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	gc = m.G5
	H = gc
	I = s
	J = am
	K = t
	goto l
a0:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	fA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[15])))
	fB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if b6 == 0 {
		goto a1
	}
	fC = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, ah, b5)
	a = m.M
	w = fC
a2:
	b7 = 290
	if w != 0 {
		goto a3
	}
	b8 = 0
	ae = c
	bv = b8
	bw = b8
	aL = b7
	goto W
aF:
	fw = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[20])))
	fx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if b0 == 0 {
		goto a4
	}
	fy = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, v, bZ)
	a = m.M
	c = fy
a5:
	if c != 0 {
		goto a0
	}
	b1 = v
	goto aG
a4:
	fz = m.Env.PyObject_GetAttr(m, v, bZ)
	a = m.M
	c = fz
	goto a5
a1:
	fD = m.Env.PyObject_GetAttr(m, ah, b5)
	a = m.M
	w = fD
	goto a2
a3:
	fE = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[20])))
	fF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if ca == 0 {
		goto a6
	}
	fG = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, w, b9)
	a = m.M
	d = fG
a7:
	if d != 0 {
		goto a8
	}
	ae = c
	bv = 0
	bw = w
	aL = b7
	goto W
a6:
	fH = m.Env.PyObject_GetAttr(m, w, b9)
	a = m.M
	d = fH
	goto a7
a8:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto ab
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bd = fI
a9:
	O = *(*int32)(unsafe.Add(a, uint32(bd)))
	if O == 0 {
		goto ba
	}
	fJ = m.G5
	if O != fJ {
		goto bb
	}
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if cd != 0 {
		bd = cd
		goto a9
	}
	be = 0
	C = be
	f = be
	g = be
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = m.G12
	if fL == fM {
		goto be
	}
	P = c
	D = 0
	az = ay
	aA = -2147483648
y:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	x = Fn3820(m, P, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if D == cl {
		goto z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	co = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	if x == cq {
		goto bf
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	fN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = m.G12
	if fN == fO {
		goto bh
	}
	Q = d
	E = 0
	aB = ay
	aC = -2147483648
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	ad = Fn3820(m, Q, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	if E == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	if ad == cB {
		goto ae
	}
	cC = Fn3892(m, x, ad)
	a = m.M
	if cC < 0 {
		goto ae
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto ag
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if cC == cH {
		goto bi
	}
	fP = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cI {
		goto bj
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cI + 1
bj:
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = C
	if aD == 0 {
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if g == 0 {
		s = c
		t = d
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		s = c
		t = d
		goto c
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		s = c
		t = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = c
	t = d
	goto c
bb:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ce + 1
bk:
	bf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cf + 1
bl:
	fK = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	C = O
	f = bf
	g = fK
	goto bc
be:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ch + 1
bm:
	ci = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ci {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	bg = 1
	bh = b + 72
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		P = ab
		D = aj
		az = bh
		aA = bg
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		P = ab
		D = aj
		az = bh
		aA = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = ab
	D = aj
	az = bh
	aA = bg
	goto y
m:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == bk {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if c9 == c8 {
		o = bk
		goto bo
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	o = fR
bo:
	fS = m.G42
	R = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = m.G9
	if o == R {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(fT)))
	if o == u {
		goto F
	}
	fU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+84))
	if -1 < fV {
		goto ah
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if fW&64 == 0 {
		goto ah
	}
	if R == 0 {
		goto bp
	}
	al = 1
	if o == R {
		r = al
		goto b
	}
	if o == u {
		r = al
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bl != 0 {
		goto bq
	}
	bm = o
br:
	if bm == 0 {
		goto bs
	}
	da = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if da != R {
		bm = da
		goto br
	}
	r = al
b:
	aG = r
G:
	dj = aG
bt:
	if dj == 0 {
		goto bu
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(N)+88))
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = dk
	if aH == dk {
		goto H
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dl {
		goto H
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dm
	if dm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	f2 = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dn {
		goto bv
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = dn + 1
bv:
	do = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = C
	if aI == 0 {
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dp {
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if g == 0 {
		s = c
		t = d
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		s = c
		t = d
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		s = c
		t = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = c
	t = d
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	if c5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto m
bf:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == 0 {
		goto K
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c2 {
		goto K
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c3
	if c3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto m
bh:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cs + 1
bw:
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	bi = 1
	bj = b + 72
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		Q = ac
		E = ak
		aB = bj
		aC = bi
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		Q = ac
		E = ak
		aB = bj
		aC = bi
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = ac
	E = ak
	aB = bj
	aC = bi
	goto A
bi:
	if f == 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if C == 0 {
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cS {
		goto M
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cT
	if cT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto N
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if p == 0 {
		goto O
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto O
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if B == 0 {
		goto P
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		goto P
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if q == 0 {
		h = c
		i = d
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c0 {
		h = c
		i = d
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c1
	if c1 != 0 {
		h = c
		i = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = c
	i = d
	goto g
bu:
	dv = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = C
	if aJ == 0 {
		goto Q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dw {
		goto Q
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dx
	if dx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	if f == 0 {
		goto R
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dy {
		goto R
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	aK = 296
	if g == 0 {
		y = c
		z = d
		A = aK
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dA {
		y = c
		z = d
		A = aK
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dB
	if dB != 0 {
		y = c
		z = d
		A = aK
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	y = c
	z = d
	A = aK
	goto f
ah:
	f0 = m.Env.PyErr_GivenExceptionMatches(m, o, R)
	a = m.M
	if f0 != 0 {
		goto F
	}
	f1 = m.Env.PyErr_GivenExceptionMatches(m, o, u)
	a = m.M
	dj = f1
	goto bt
bp:
	de = 1
	if o == u {
		r = de
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if br == 0 {
		goto by
	}
	df = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if 1 <= df {
		goto bz
	}
	aG = 0
	goto G
bs:
	fX = m.G24
	if R == fX {
		r = al
		goto b
	}
	bq = o
bA:
	if bq == 0 {
		goto bB
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+128))
	if dd != u {
		bq = dd
		goto bA
	}
	r = al
	goto b
bq:
	db = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if !(1 <= db) {
		aG = 0
		goto G
	}
	bn = bl + 16
	bo = db + -1
bC:
	dc = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = base.B2i32(dc == R) | base.B2i32(dc == u)
	if bp != 0 {
		r = bp
		goto b
	}
	if bo != 0 {
		bn = bn + 4
		bo = bo + -1
		goto bC
	}
	r = bp
	goto b
bB:
	fY = m.G24
	aG = base.B2i32(u == fY)
	goto G
by:
	bu = o
bD:
	if bu == 0 {
		goto bE
	}
	di = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if di != u {
		bu = di
		goto bD
	}
	r = de
	goto b
bz:
	bs = br + 16
	bt = df + -1
bF:
	dg = *(*int32)(unsafe.Add(a, uint32(bs)))
	dh = base.B2i32(dg == u)
	if dg == u {
		r = dh
		goto b
	}
	if bt != 0 {
		bs = bs + 4
		bt = bt + -1
		goto bF
	}
	r = dh
	goto b
bE:
	fZ = m.G24
	r = base.B2i32(u == fZ)
	goto b
aH:
	dC = m.G1
	Fn3790(m, dC+25143, aL, dC+1905)
	a = m.M
	Fn3791(m, aa, b+88, b+92, b+84)
	a = m.M
	dD = 0
	dE = Fn3892(m, ai, ah)
	a = m.M
	if !(dD <= dE) {
		y = ae
		z = dD
		A = 292
		goto f
	}
	if dE == 0 {
		goto aZ
	}
	f7 = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < dF {
		goto bG
	}
	f8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f8))) = dF + 1
bG:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dI {
		goto aj
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dJ
	if dJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dK {
		goto ak
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dL
	if dL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ak:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
	s = ae
	t = dM
	goto c
aS:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto al
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, dY, gj)
	a = m.M
	if gk != 0 {
		goto bH
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dZ
	j = h
	k = dZ
	l = i
	n = 300
	goto a
al:
	bB = Fn3802(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	if bB != 0 {
		ao = bB
		goto aU
	}
	j = h
	k = 0
	l = i
	n = 300
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
Y:
	gs = m.Env.PyObject_VectorcallDict(m, aN, d1, int32(-2147483646), int32(0))
	a = m.M
	e = gs
	goto aX
aV:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+85)))
	if gp&8 == 0 {
		goto Y
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	d2 = gq
	goto aW
aY:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	d6 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[16])))
	bE = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[21])))
	gu = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bE, gu)
	a = m.M
	if ap == bD {
		goto bI
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d7 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d7 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	F = ap
bK:
	gy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gz = m.G12
	if gy == gz {
		goto bL
	}
	aq = F
	af = 0
	ed = -2147483647
	ee = ay
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	S = Fn3820(m, aq, ee, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	if af == 0 {
		goto S
	}
	ef = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eh {
		goto am
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei
	if ei != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if S != 0 {
		goto bN
	}
	U = h
	V = e
	W = i
	X = 301
	goto d
bI:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto an
	}
	gv = m.G22
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, d8, gw)
	a = m.M
	if gx != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	U = h
	V = e
	W = i
	X = 301
	goto d
an:
	bF = Fn3802(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	if bF != 0 {
		F = bF
		goto bK
	}
	U = h
	V = e
	W = i
	X = 301
	goto d
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bL:
	aO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d9 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d9 + 1
bP:
	ea = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ea {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto ao
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ec
	if ec != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	aq = aP
	af = aO
	ed = 2
	ee = b + 72
	goto bM
bN:
	gA = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[22])))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(gB)+76))
	if ek == 0 {
		goto bR
	}
	gC = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, e, ej, S)
	a = m.M
	el = gC
bS:
	if 0 <= el {
		goto bT
	}
	j = h
	k = e
	l = i
	n = 301
	goto a
bR:
	gD = m.Env.PyObject_SetAttr(m, e, ej, S)
	a = m.M
	el = gD
	goto bS
bT:
	em = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < em {
		goto ap
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = en
	if en != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	eo = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[16])))
	bH = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[21])))
	gF = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bH, gF)
	a = m.M
	if ar == bG {
		goto bU
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ep {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ep + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	G = ar
bW:
	gJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gK = m.G12
	if gJ == gK {
		goto bX
	}
	as = G
	ag = 0
	ev = -2147483647
	ew = ay
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	T = Fn3820(m, as, ew, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if ag == 0 {
		goto T
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ez {
		goto aq
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eA
	if eA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aq:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eB
	eC = 302
	if T == eB {
		j = h
		k = e
		l = i
		n = eC
		goto a
	}
	gL = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[23])))
	gM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(gM)+76))
	if eE == 0 {
		goto bZ
	}
	gN = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, e, eD, T)
	a = m.M
	eF = gN
b0:
	if eF < 0 {
		j = h
		k = e
		l = i
		n = eC
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto ar
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eH
	if eH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	Fn3828(m, e, aS, aS, aS)
	a = m.M
	j = h
	k = e
	l = i
	n = 303
	goto a
bU:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto as
	}
	gG = m.G22
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, eq, gH)
	a = m.M
	if gI != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = h
	k = e
	l = i
	n = 302
	goto a
as:
	bI = Fn3802(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	if bI != 0 {
		G = bI
		goto bW
	}
	j = h
	k = e
	l = i
	n = 302
	goto a
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bX:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < er {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = er + 1
b2:
	es = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < es {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = es + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		goto at
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eu
	if eu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	as = aR
	ag = aQ
	ev = 2
	ew = b + 72
	goto bY
bZ:
	gO = m.Env.PyObject_SetAttr(m, e, eD, T)
	a = m.M
	eF = gO
	goto b0
}
func Fn5166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, eG, b, bm, ak, bn, aI, bo, eH, eI, aJ, eJ, eK, eL, eM, al int32
	var eN, eO, eP, eQ, eR, eS, am, eT, eU, eV, d, u, v, bp, U, eW int32
	var aK, K, eX, bq, aL, br, aM, bs, eY, L, i, j, bt, eZ, aN, e0 int32
	var aa, bu, bv, e1, e2, e3, bw, w, e4, e5, aO, aP, bx, by, bz, bA int32
	var bB, ab, V, bC, k, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var e6, aQ, e7, ac, bO, bP, e8, e, e9, N, fa, r, fb, fc, fd, ad int32
	var aR, aS, bQ, bR, aT, aU, bS, aV, fe, aW, bT, ff, bU, aX, bV, aY int32
	var aZ, bW, bX, a0, bY, fg, l, an, fh, fi, bZ, ao, b0, b1, b2, fj int32
	var b3, fk, b4, ap, b5, b6, b7, b8, fl, b9, fm, ca, fn, fo, cb, aq int32
	var cc, cd, ce, cf, cg, ch, ci, cj, fp, fq, fr, ck, x, fs, ft, a1 int32
	var a2, cl, cm, cn, co, ae, cp, W, cq, c, cr, cs, ct, cu, fu, af int32
	var fv, fw, a3, fx, fy, fz, fA, cv, y, fB, fC, fD, fE, fF, a4, cw int32
	var cx, cy, fG, cz, cA, fH, fI, fJ, fK, fL, cB, fM, fN, cC, cD, a5 int32
	var fO, fP, cE, cF, fQ, fR, cG, a6, fS, fT, cH, cI, cJ, fU, cK, ar int32
	var fV, fW, fX, cL, A, cM, fY, fZ, f0, cN, ag, cO, cP, f1, f2, a7 int32
	var cQ, cR, cS, cT, f3, cU, cV, f4, f5, f6, f7, f8, cW, a8, cX, cY int32
	var cZ, f9, c0, c1, ga, gb, gc, gd, ge, c2, a9, c3, c4, c5, ba, c6 int32
	var c7, c8, gf, c9, da, gg, gh, gi, gj, gk, db, bb, dc, dd, de, df int32
	var gl, bc, gm, ah, dg, dh, gn, gp, gq, di, f, bd, gr, dj, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, as, dk, n, be, gD, dl, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, at, au, s, bf, gP, dm int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, av, bg, t, bh, g1 int32
	var dn, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, aw, do, z, ax int32
	var hd, he, hf, hg, dp, hh, hi, hj, hk, dq, ay, az, aA, aB, dr, ds int32
	var O, dt, du, dv, dw, dx, dy, dz, dA, hl, hm, bi, bj, dB, dC, dD int32
	var dE, P, dF, B, dG, dH, hn, Q, dI, ai, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, X, Y, R, Z, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, bk, S, C, D, E, F, G, H, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, I, J, eg, eh, ei, ej, T, ek, g int32
	var h, el, em, o, p, en, eo, ep, eq, q, aC, er, es, aD, et, eu int32
	var aE, ev, ew, ex, ey, ho, hp, hq, hr, hs, aF, ez, eA, aG, eB, eC int32
	var aH, eD, eE, eF, aj int32
	var ht, hu int64
	var hv, hw, hx, hy float64
	_, _, _, _ = eM, eP, eV, hs
	bl = 0
	eG = m.G0
	b = eG - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bm = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hu
	if l3 == bl {
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto f
	}
	if ak == 0 {
		goto M
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 37163
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 125320
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, al+124861, b+16)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aG == 0 {
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto o
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aH == 0 {
		goto p
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eD {
		goto p
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eE
	if eE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
p:
	eF = m.G1
	Fn5020(m, eF+37132, 583, eF+1555)
	a = m.M
	aj = 0
l:
	m.G0 = b + 144
	return aj
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == 0 {
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto k
N:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto aJ
	}
	ex = b + 112 | 4
aK:
	ey = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ex)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ey + 37163
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hp
	hq = m.G15
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, ey+109862, b+48)
	a = m.M
	goto f
aG:
	eQ = m.G1
	eR = Fn5123(m, l3, bn, b+112, b+88, l2, ak, eQ+37163)
	a = m.M
	if eR < 0 {
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eS != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am + 37163
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am + 125320
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, am+124861, b+64)
	a = m.M
	goto f
M:
	if l2 != 1 {
		goto aI
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 37163
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eJ
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, aJ+109862, b)
	a = m.M
	goto f
aH:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	eH = m.G1
	eI = Fn5123(m, l3, bn, b+112, b+88, l2, ak, eH+37163)
	a = m.M
	if eI < 0 {
		goto f
	}
	goto N
aJ:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		ex = b + 112 | 8
		goto aK
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bp = b + 116
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aK = eW
aM:
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	if K == 0 {
		goto aN
	}
	eX = m.G5
	if K != eX {
		goto aO
	}
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bq != 0 {
		aK = bq
		goto aM
	}
	aL = 0
	L = aL
	i = aL
	j = aL
aP:
	bt = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[27])))
	aN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[28])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, aN, e0)
	a = m.M
	if aa == 0 {
		goto aQ
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		w = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bu + 1
	w = aa
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e5 = m.G12
	if e4 == e5 {
		goto aR
	}
	bB = bp
	ab = w
	V = 0
	bC = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	k = Fn5014(m, ab, bB, bC)
	a = m.M
	if V == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	if k == 0 {
		goto r
	}
	if i == 0 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if L == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bN = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[27])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[29])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aQ, e7)
	a = m.M
	if ac == 0 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bO {
		x = ac
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO + 1
	x = ac
Q:
	fs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ft = m.G12
	if fs == ft {
		goto aU
	}
	ae = x
	cp = -2147483647
	W = 0
	cq = bp
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	c = Fn5014(m, ae, cq, cp)
	a = m.M
	if W == 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto v
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	if c == 0 {
		goto w
	}
	fu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[30])))
	fv = m.G5
	if af != fv {
		goto aW
	}
	fw = m.G5
	if d != fw {
		goto m
	}
x:
	fG = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[31])))
	if c == cz {
		goto aX
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = m.G26
	if cA != fH {
		goto aY
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fI&-6 != 8 {
		goto S
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = base.B2i32(fJ == 3)
T:
	if ba == 0 {
		goto S
	}
aX:
	c6 = m.G18
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		o = c6
		p = c
		goto c
	}
	c8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	o = c8
	p = c
c:
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto U
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eo
	if eo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	if p == 0 {
		q = o
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		q = o
		goto d
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		q = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto y
	}
	er = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < er {
		goto y
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = es
	if es != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < et {
		goto z
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eu
	if eu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aE == 0 {
		aj = q
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ev {
		aj = q
		goto l
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ew
	if ew != 0 {
		aj = q
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aj = q
	goto l
aO:
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = br + 1
aZ:
	aM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bs {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs + 1
a0:
	eY = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	i = aM
	j = eY
	goto aP
V:
	o = 0
	p = em
	goto c
a:
	el = m.G1
	Fn5020(m, el+37132, h, el+1555)
	a = m.M
	em = g
	goto V
w:
	g = 0
	h = 604
	goto a
aT:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a1
	}
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cj, fq)
	a = m.M
	if fr == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	ck = Fn5023(m, aQ)
	a = m.M
	if ck == 0 {
		goto w
	}
	x = ck
	goto Q
r:
	bP = *(*int32)(unsafe.Add(a, uint32(U)+88))
	if bP != 0 {
		goto a2
	}
	e = 0
a3:
	e9 = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = m.G15
	if e == N {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(fa)))
	if e == r {
		goto A
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+84))
	if -1 < fc {
		goto W
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fd&64 == 0 {
		goto W
	}
	if N == 0 {
		goto a4
	}
	ad = 1
	if e == N {
		l = ad
		goto b
	}
	if e == r {
		l = ad
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aR != 0 {
		goto a5
	}
	aS = e
a6:
	if aS == 0 {
		goto a7
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if bQ != N {
		aS = bQ
		goto a6
	}
	l = ad
b:
	an = l
B:
	bZ = an
a8:
	if bZ == 0 {
		goto a9
	}
A:
	ao = *(*int32)(unsafe.Add(a, uint32(U)+88))
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = b0
	if ao == b0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b1 {
		goto C
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	fj = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < b3 {
		goto ba
	}
	fk = m.G17
	*(*int32)(unsafe.Add(a, uint32(fk))) = b3 + 1
ba:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = L
	if ap == 0 {
		goto D
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b5 {
		goto D
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b6
	if b6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	fl = m.G17
	if j == 0 {
		q = fl
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	fm = m.G17
	if 1073741823 < b9 {
		q = fm
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	fn = m.G17
	if ca != 0 {
		q = fn
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	fo = m.G17
	q = fo
	goto d
aQ:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto bb
	}
	e1 = m.G22
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, bv, e2)
	a = m.M
	if e3 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	bw = Fn5023(m, aN)
	a = m.M
	if bw == 0 {
		goto r
	}
	w = bw
	goto O
aR:
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bx {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bx + 1
bc:
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < by {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = by + 1
bd:
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto X
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	bB = b + 112
	ab = aO
	V = aP
	bC = 2
	goto aS
a2:
	e8 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	e = e8
	goto a3
a9:
	cb = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = L
	if aq == 0 {
		goto F
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto G
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto H
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	ci = m.G1
	Fn5020(m, ci+37132, 599, ci+1555)
	a = m.M
	q = 0
	goto d
W:
	fh = m.Env.PyErr_GivenExceptionMatches(m, e, N)
	a = m.M
	if fh != 0 {
		goto A
	}
	fi = m.Env.PyErr_GivenExceptionMatches(m, e, r)
	a = m.M
	bZ = fi
	goto a8
a4:
	bU = 1
	if e == r {
		l = bU
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX == 0 {
		goto be
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if 1 <= bV {
		goto bf
	}
	an = 0
	goto B
a7:
	fe = m.G24
	if N == fe {
		l = ad
		goto b
	}
	aW = e
bg:
	if aW == 0 {
		goto bh
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if bT != r {
		aW = bT
		goto bg
	}
	l = ad
	goto b
a5:
	bR = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if !(1 <= bR) {
		an = 0
		goto B
	}
	aT = aR + 16
	aU = bR + -1
bi:
	bS = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = base.B2i32(bS == N) | base.B2i32(bS == r)
	if aV != 0 {
		l = aV
		goto b
	}
	if aU != 0 {
		aT = aT + 4
		aU = aU + -1
		goto bi
	}
	l = aV
	goto b
bh:
	ff = m.G24
	an = base.B2i32(r == ff)
	goto B
be:
	a0 = e
bj:
	if a0 == 0 {
		goto bk
	}
	bY = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if bY != r {
		a0 = bY
		goto bj
	}
	l = bU
	goto b
bf:
	aY = aX + 16
	aZ = bV + -1
bl:
	bW = *(*int32)(unsafe.Add(a, uint32(aY)))
	bX = base.B2i32(bW == r)
	if bW == r {
		l = bX
		goto b
	}
	if aZ != 0 {
		aY = aY + 4
		aZ = aZ + -1
		goto bl
	}
	l = bX
	goto b
bk:
	fg = m.G24
	l = base.B2i32(r == fg)
	goto b
aU:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cl {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cl + 1
bm:
	cm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cm {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cm + 1
bn:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ae = a1
	cp = 2
	W = a2
	cq = b + 112
	goto aV
e:
	ek = m.G1
	Fn5020(m, ek+37132, T, ek+1555)
	a = m.M
	em = c
	goto V
Z:
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	T = ej
	goto e
g:
	if I == 0 {
		T = J
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		T = J
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		T = J
		goto e
	}
	ei = I
	ej = J
	goto Z
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aa
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	if F == 0 {
		goto I
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d8 {
		goto I
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d9
	if d9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if G == 0 {
		goto J
	}
	ea = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ea {
		goto J
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eb
	if eb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	if E == 0 {
		goto K
	}
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		goto K
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if C == 0 {
		I = D
		J = H
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ee {
		I = D
		J = H
		goto g
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ef
	if ef != 0 {
		I = D
		J = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	I = D
	J = H
	goto g
ab:
	bk = 0
	S = d2
	C = d3
	D = d4
	E = bk
	F = bk
	G = bk
	H = d5
	goto h
ac:
	d2 = dZ
	d3 = 0
	d4 = d0
	d5 = d1
	goto ab
i:
	dX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	if X == 0 {
		I = Y
		J = Z
		goto g
	}
	dZ = X
	d0 = Y
	d1 = Z
	goto ac
n:
	df = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[27])))
	bc = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[32])))
	gm = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bc, gm)
	a = m.M
	if ah == 0 {
		goto bo
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dg {
		f = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg + 1
	f = ah
ae:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gr = m.G27
	if bd != gr {
		goto bp
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dj {
		n = u
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dj + 1
	n = u
af:
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gD = m.G27
	if be != gD {
		goto bq
	}
	dl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dl {
		s = v
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dl + 1
	s = v
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = m.G27
	if bf != gP {
		goto br
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		t = d
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
	t = d
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g1 = m.G27
	if bh != g1 {
		goto bs
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		z = k
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dn + 1
	z = k
ai:
	ax = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	dp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	hh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ay = 25
	az = 31
	aA = 2
	aB = 7
	dr = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+16))
	O = Fn5148(m, b+112, 8, hh+hi+hj+hk+62, dq<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(dq)>>(uint(aA)%32))&aB|(dp<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(dp)>>(uint(aA)%32))&aB)|(dr<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(dr)>>(uint(aA)%32))&aB)|(ds<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(ds)>>(uint(aA)%32))&aB))
	a = m.M
	if O != 0 {
		goto bt
	}
	S = f
	C = z
	D = 0
	E = t
	F = n
	G = s
	H = 618
	goto h
S:
	gf = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[37])))
	if c == c9 {
		goto bu
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G26
	if da != gg {
		goto bv
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gh&-6 != 8 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = base.B2i32(gi == 2)
aj:
	if bb == 0 {
		goto n
	}
bu:
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		o = dc
		p = c
		goto c
	}
	de = m.G17
	*(*int32)(unsafe.Add(a, uint32(de))) = dd + 1
	o = de
	p = c
	goto c
bw:
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[38])))
	if fN == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cC + 1
bx:
	cD = 0
	a5 = 611
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[39])))
	cE = Fn5167(m, d, fP)
	a = m.M
	if cD <= cE {
		goto by
	}
	X = cD
	Y = 0
	R = d
	Z = a5
	goto i
ak:
	if cy == 0 {
		goto bw
	}
	goto x
m:
	cv = 605
	y = m.Env.PyObject_RichCompare(m, d, af, int32(2))
	a = m.M
	if y == 0 {
		g = c
		h = cv
		goto a
	}
	fB = m.G18
	if y == fB {
		goto al
	}
	fC = m.G17
	if y == fC {
		goto al
	}
	fD = m.G5
	if y != fD {
		goto bz
	}
al:
	fE = m.G18
	a4 = base.B2i32(y == fE)
bA:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto am
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	if a4 < 0 {
		g = c
		h = cv
		goto a
	}
	cy = a4
	goto ak
aW:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = m.G10
	if a3 == fx {
		goto m
	}
	fy = m.G26
	if a3 != fy {
		goto bB
	}
	if d == af {
		goto x
	}
	goto m
bB:
	fz = m.G27
	if a3 != fz {
		goto m
	}
	if d == af {
		goto x
	}
	fA = m.Env.PyUnicode_Equal(m, d, af)
	a = m.M
	cy = base.B2i32(fA != 0)
	goto ak
bz:
	fF = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	a4 = fF
	goto bA
aY:
	fK = m.G10
	if cA == fK {
		hv = *(*float64)(unsafe.Add(a, uint32(c)+8))
		ba = base.F64_eq(hv, float64(3))
		goto T
	}
	fL = m.Env.PyObject_RichCompare(m, c, cz, int32(2))
	a = m.M
	cB = Fn5146(m, fL)
	a = m.M
	if 0 <= cB {
		ba = cB
		goto T
	}
	g = c
	h = 606
	goto a
j:
	f3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[37])))
	if c == cU {
		goto bC
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f4 = m.G26
	if cV != f4 {
		goto bD
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f5&-6 != 8 {
		goto an
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = base.B2i32(f6 == 2)
ao:
	if a8 == 0 {
		goto an
	}
bC:
	cX = m.G18
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		o = cX
		p = c
		goto c
	}
	cZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	o = cZ
	p = c
	goto c
by:
	if cE != 0 {
		goto ap
	}
	cF = 0
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[40])))
	cG = Fn5167(m, d, fR)
	a = m.M
	if cF <= cG {
		goto bE
	}
	X = cF
	Y = 0
	R = d
	Z = a5
	goto i
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto j
bE:
	if cG != 0 {
		goto ap
	}
	a6 = 0
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[41])))
	cH = Fn5167(m, d, fT)
	a = m.M
	if !(a6 <= cH) {
		X = a6
		Y = 0
		R = d
		Z = a5
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto aq
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	if cJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	if cH != 0 {
		goto j
	}
	fU = m.G1
	cK = 611
	ar = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ar == 0 {
		g = c
		h = cK
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[42])))
	fW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fX = m.G27
	if fW == fX {
		A = ar
		goto bF
	}
	cL = Fn5162(m, ar, fV)
	a = m.M
	if cL == 0 {
		g = c
		h = cK
		goto a
	}
	A = cL
bF:
	cM = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ag = Fn5148(m, b+112, 3, f0+52, cN<<25>>31+int32(uint32(cN)>>2)&7)
	a = m.M
	if ag == 0 {
		X = a6
		Y = 0
		R = A
		Z = 611
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto ar
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	f1 = m.G57
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	Fn5055(m, f2, ag, 0)
	a = m.M
	a7 = 611
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		g = c
		h = a7
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		g = c
		h = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = c
	h = a7
	goto a
an:
	f9 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[45])))
	if c == c0 {
		goto bG
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G26
	if c1 != ga {
		goto bH
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gb&-6 != 8 {
		goto n
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = base.B2i32(gc == 1)
as:
	if a9 == 0 {
		goto n
	}
bG:
	c3 = m.G17
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		o = c3
		p = c
		goto c
	}
	c5 = m.G17
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	o = c5
	p = c
	goto c
bD:
	f7 = m.G10
	if cV == f7 {
		hw = *(*float64)(unsafe.Add(a, uint32(c)+8))
		a8 = base.F64_eq(hw, float64(2))
		goto ao
	}
	f8 = m.Env.PyObject_RichCompare(m, c, cU, int32(2))
	a = m.M
	cW = Fn5146(m, f8)
	a = m.M
	if 0 <= cW {
		a8 = cW
		goto ao
	}
	g = c
	h = 612
	goto a
bH:
	gd = m.G10
	if c1 == gd {
		hx = *(*float64)(unsafe.Add(a, uint32(c)+8))
		a9 = base.F64_eq(hx, float64(1))
		goto as
	}
	ge = m.Env.PyObject_RichCompare(m, c, c0, int32(2))
	a = m.M
	c2 = Fn5146(m, ge)
	a = m.M
	if 0 <= c2 {
		a9 = c2
		goto as
	}
	g = c
	h = 614
	goto a
bv:
	gj = m.G10
	if da == gj {
		hy = *(*float64)(unsafe.Add(a, uint32(c)+8))
		bb = base.F64_eq(hy, float64(2))
		goto aj
	}
	gk = m.Env.PyObject_RichCompare(m, c, c9, int32(2))
	a = m.M
	db = Fn5146(m, gk)
	a = m.M
	if 0 <= db {
		bb = db
		goto aj
	}
	g = c
	h = 608
	goto a
bo:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto at
	}
	gn = m.G22
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, dh, gp)
	a = m.M
	if gq != 0 {
		goto bI
	}
	g = c
	h = 617
	goto a
at:
	di = Fn5023(m, bc)
	a = m.M
	if di != 0 {
		f = di
		goto ae
	}
	g = c
	h = 617
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bp:
	gs = m.G26
	if bd != gs {
		goto bJ
	}
	gt = m.G26
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
	gv = m.T0[gu].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	as = gv
au:
	if as != 0 {
		n = as
		goto af
	}
	dk = 0
	d2 = f
	d3 = dk
	d4 = dk
	d5 = 618
	goto ab
bJ:
	gw = m.G10
	if bd == gw {
		gx = m.G10
		gy = *(*int32)(unsafe.Add(a, uint32(gx)+44))
		gz = m.T0[gy].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		as = gz
		goto au
	}
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[42])))
	gC = m.Env.PyObject_Format(m, u, gB)
	a = m.M
	as = gC
	goto au
bq:
	gE = m.G26
	if be != gE {
		goto bK
	}
	gF = m.G26
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
	gH = m.T0[gG].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	at = gH
av:
	if at != 0 {
		s = at
		goto ag
	}
	au = 0
	S = f
	C = au
	D = au
	E = au
	F = n
	G = au
	H = 618
	goto h
bK:
	gI = m.G10
	if be == gI {
		gJ = m.G10
		gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
		gL = m.T0[gK].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		at = gL
		goto av
	}
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[42])))
	gO = m.Env.PyObject_Format(m, v, gN)
	a = m.M
	at = gO
	goto av
br:
	gQ = m.G26
	if bf != gQ {
		goto bL
	}
	gR = m.G26
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+44))
	gT = m.T0[gS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	av = gT
aw:
	if av != 0 {
		t = av
		goto ah
	}
	bg = 0
	S = f
	C = bg
	D = bg
	E = bg
	F = n
	G = s
	H = 618
	goto h
bL:
	gU = m.G10
	if bf == gU {
		gV = m.G10
		gW = *(*int32)(unsafe.Add(a, uint32(gV)+44))
		gX = m.T0[gW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		av = gX
		goto aw
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[42])))
	g0 = m.Env.PyObject_Format(m, d, gZ)
	a = m.M
	av = g0
	goto aw
bs:
	g2 = m.G26
	if bh != g2 {
		goto bM
	}
	g3 = m.G26
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+44))
	g5 = m.T0[g4].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aw = g5
ax:
	if aw != 0 {
		z = aw
		goto ai
	}
	do = 0
	S = f
	C = do
	D = do
	E = t
	F = n
	G = s
	H = 618
	goto h
bM:
	g6 = m.G10
	if bh == g6 {
		g7 = m.G10
		g8 = *(*int32)(unsafe.Add(a, uint32(g7)+44))
		g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aw = g9
		goto ax
	}
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[42])))
	hc = m.Env.PyObject_Format(m, k, hb)
	a = m.M
	aw = hc
	goto ax
bt:
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto ay
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto az
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dx {
		goto aA
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dy
	if dy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		goto aB
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	hl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hm = m.G12
	if hl == hm {
		goto bN
	}
	P = f
	dF = -2147483647
	B = 0
	dG = b + 104
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	dH = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hn
	Q = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[47])))
	if Q == 0 {
		goto bP
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dI {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dI + 1
bQ:
	ai = m.Env.PyObject_Vectorcall(m, P, dG, dF, Q)
	a = m.M
	if B == 0 {
		goto L
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto L
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	dL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dL {
		goto aC
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dM
	if dM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		goto aD
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto aE
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	dR = 617
	if ai == 0 {
		T = dR
		goto e
	}
	dS = 0
	Fn5055(m, ai, dS, dS)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dT {
		T = dR
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dU
	dV = 617
	if dU == 0 {
		ei = ai
		ej = dV
		goto Z
	}
	T = dV
	goto e
bN:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dB + 1
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dC {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dC + 1
bS:
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		goto aF
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	if dE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	P = bi
	dF = 2
	B = bj
	dG = b + 100
	goto bO
bP:
	dW = 617
	if B == 0 {
		dZ = P
		d0 = O
		d1 = dW
		goto ac
	}
	X = P
	Y = O
	R = B
	Z = dW
	goto i
}
func Fn6371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, e1, b, e2, bj, bk, bP, e3, e4, S, aI, e5, e6, e7, aJ, bQ int32
	var u, bR, bS, e8, bl, e9, at, bT, aK, fa, fb, fc, bU, bV, bW, fd int32
	var fe, ff, bX, bm, bY, A, fg, fh, aL, bn, bZ, b0, b1, b2, aj, au int32
	var b3, b4, b5, o, b6, b7, b8, b9, bo, bp, ak, ca, cb, e, al, bq int32
	var l, av, cc, fi, fj, cd, ce, aM, aN, fk, cf, aw, j, br, cg, aO int32
	var f, g, h, i, fl, fm, ch, am, fn, bs, ci, bt, cj, ck, bu, fo int32
	var bv, aP, bw, cl, fp, fq, fr, cm, cn, B, co, cp, cq, fs, cr, v int32
	var w, ft, bx, cs, fu, ax, by, ct, fv, bz, cu, cv, fw, an, cw, cx int32
	var fx, fy, fz, cy, cz, fA, fB, fC, ay, az, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, aQ, cN, cO, c, cP, cQ, cR, fD, bA int32
	var fE, aA, cS, cT, fF, fG, fH, cU, bB, aB, bC, cV, cW, cX, cY, fI int32
	var cZ, fJ, c0, fK, fL, T, fM, aR, c1, c2, c3, c4, bD, c5, fN, k int32
	var c6, c7, c8, c9, fO, bE, fP, aC, da, db, fQ, fR, fS, dc, x, fT int32
	var fU, aS, bF, dd, de, df, dg, dh, aD, di, dj, bG, d, aT, dk, dl int32
	var dm, dn, do, dp, dq, dr, bH, fV, ds, dt, du, dv, dw, dx, dy, fW int32
	var fX, fY, fZ, p, dz, dA, dB, f0, f1, f2, dC, f3, f4, U, dD, dE int32
	var f5, dF, dG, f6, f7, dH, f8, bI, f9, aE, dI, dJ, ga, gb, gc, dK int32
	var V, dL, dM, dN, W, q, C, gd, ge, n, gf, dO, gg, gh, gi, dP int32
	var gj, gk, dQ, gl, dR, dS, dT, X, dU, dV, gm, gn, bJ, bK, dW, dX int32
	var gp, aU, aV, aF, bL, bM, dY, aW, dZ, gq, gr, ao, d0, d1, d2, d3 int32
	var aX, y, z, gs, r, d4, d5, ap, d6, d7, d8, d9, gt, gu, s, ea int32
	var eb, ec, gv, gw, gx, gy, ed, ee, ef, eg, gz, eh, ei, gA, aY, aq int32
	var aZ, ej, ek, aG, el, em, en, eo, ep, eq, Y, Z, aa, er, es, et int32
	var eu, a0, a1, ev, ew, ex, ey, ez, D, E, F, G, H, I, J, ab int32
	var a2, a3, a4, a5, a6, a7, ar, eA, eB, eC, eD, t, ac, K, L, N int32
	var O, P, Q, R, a8, eE, eF, eG, eH, a9, eI, eJ, eK, bN, ba, bb int32
	var bc, bd, be, bf, bg, bh, eL, eM, ad, as, ae, af, ag, ah, ai, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bi, eZ, e0, aH int32
	var gB int64
	_, _, _ = e7, fc, gi
	bO = 0
	e1 = m.G0
	b = e1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	e2 = m.G1
	gB = *(*int64)(unsafe.Add(a, uint32(e2)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gB
	if l3 == bO {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 74460
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK + 125320
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, aK+124861, b+16)
	a = m.M
e:
	bY = m.G1
	Fn6245(m, bY+74415, 351, bY+3732)
	a = m.M
	aH = 0
f:
	m.G0 = b + 112
	return aH
g:
	if ai == 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eN {
		goto l
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eO
	if eO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	if ah == 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	if ag == 0 {
		goto n
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	if af == 0 {
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eT {
		goto o
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eU
	if eU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eV {
		goto p
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eW
	if eW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		aH = ad
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eZ {
		aH = ad
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e0
	if e0 != 0 {
		aH = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aH = ad
	goto f
O:
	eL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eL {
		ad = ba
		as = bb
		ae = bc
		af = bd
		ag = be
		ah = bf
		ai = bg
		goto g
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eM
	if eM != 0 {
		ad = ba
		as = bb
		ae = bc
		af = bd
		ag = be
		ah = bf
		ai = bg
		goto g
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	ad = ba
	as = bb
	ae = bc
	af = bd
	ag = be
	ah = bf
	ai = bg
	goto g
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a9 == 0 {
		goto s
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eI {
		goto s
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eJ
	if eJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	eK = m.G1
	Fn6245(m, eK+74415, ac, eK+3732)
	a = m.M
	bN = 0
	if R == bN {
		ad = bN
		as = K
		ae = L
		af = N
		ag = O
		ah = P
		ai = Q
		goto g
	}
	ba = bN
	bb = K
	bc = L
	bd = N
	be = O
	bf = P
	bg = Q
	bh = R
	goto O
aJ:
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aK
	}
	al = 0
	t = bo
	ac = 372
	K = o
	L = al
	N = al
	O = al
	P = al
	Q = al
	R = al
	goto b
t:
	ak = 0
	t = bp
	ac = 370
	K = u
	L = ak
	N = ak
	O = ak
	P = ak
	Q = ak
	R = ak
	goto b
Q:
	fg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fh = m.G12
	if fg == fh {
		goto aL
	}
	aj = 0
	au = A
	b3 = b + 84
	b4 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	b5 = 0
	o = Fn6238(m, au, b3, b4, b5)
	a = m.M
	if aj == b5 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	if o != 0 {
		goto aJ
	}
	bp = bo
	goto t
aN:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto S
	}
	fd = m.G22
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, bW, fe)
	a = m.M
	if ff != 0 {
		goto aO
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	bp = bX
	goto t
aP:
	if S == 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bR + 1
aQ:
	bS = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[49])))
	bl = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[50])))
	e9 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, e8, bl, e9)
	a = m.M
	if at == 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	A = at
	goto Q
L:
	if l2 != 1 {
		goto aI
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bQ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	u = aJ
	goto v
M:
	e3 = m.G1
	e4 = Fn6341(m, l3, l1+l2<<2, b+80, b+76, l2, bj, e3+74460)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e4 < 0 {
		goto aP
	}
	if l2 != 0 {
		u = S
		goto v
	}
	if S != 0 {
		u = S
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 74460
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 125320
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aI+124861, b+48)
	a = m.M
	goto e
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bP + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto M
S:
	bm = Fn6248(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	if bm != 0 {
		A = bm
		goto Q
	}
	bp = 0
	goto t
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aL:
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b0 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	aj = bn
	au = aL
	b3 = b + 80
	b4 = 2
	goto aM
aK:
	bq = 0
	l = m.Env.PyList_New(m, bq)
	a = m.M
	if l == 0 {
		av = 0
		t = bq
		ac = 373
		K = o
		L = av
		N = av
		O = av
		P = av
		Q = av
		R = e
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fi = m.G14
	if cc == fi {
		goto aW
	}
	fj = m.G13
	if cc != fj {
		goto aX
	}
aW:
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cd + 1
aY:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	j = o
	br = ce
aZ:
	cg = b + 84
	aO = 0
	f = aO
	g = aO
	h = aO
	i = aO
a:
	if br != 0 {
		goto a0
	}
	fl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fm = m.G14
	ch = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fl != fm {
		goto a1
	}
	if ch <= am {
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(fn+am<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ci < 1073741824 {
		ck = ci
		bu = bs
		goto U
	}
	bv = am
	aP = bs
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv + 1
	c = aP
a2:
	if i == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cR = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[49])))
	bA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[51])))
	fE = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bA, fE)
	a = m.M
	if aA == 0 {
		goto a3
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = aA
a5:
	bC = 0
	cV = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	if cV != -1 {
		goto a6
	}
	D = bC
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
c:
	ab = D
	a2 = 0
	a3 = E
	a4 = F
	a5 = G
	a6 = H
	a7 = I
	ar = J
x:
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
W:
	if ab == 0 {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	t = a2
	ac = a3
	K = o
	L = a4
	N = a5
	O = a6
	P = a7
	Q = l
	R = e
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	aM = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aM == 0 {
		aN = 0
		t = bq
		ac = 375
		K = o
		L = aN
		N = aN
		O = aN
		P = aN
		Q = l
		R = e
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fk)+112))
	if cf != 0 {
		j = aM
		br = cf
		goto aZ
	}
	aw = 0
	D = aw
	E = 375
	F = aw
	G = aw
	H = aw
	I = aw
	J = aM
	goto c
X:
	D = bC
	E = 378
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
Y:
	D = ey
	E = ez
	F = f
	G = k
	H = h
	I = c
	J = j
	goto c
Z:
	ey = bC
	ez = 380
	goto Y
aa:
	D = ev
	E = ew
	F = d
	G = k
	H = ex
	I = c
	J = j
	goto c
i:
	ev = a0
	ew = a1
	ex = h
	goto aa
ab:
	a0 = 0
	a1 = 383
	goto i
ac:
	ab = er
	a2 = es
	a3 = et
	a4 = d
	a5 = k
	a6 = eu
	a7 = c
	ar = j
	goto x
d:
	er = Y
	es = Z
	et = aa
	eu = h
	goto ac
a7:
	ab = q
	a2 = ao
	a3 = W
	a4 = d
	a5 = k
	a6 = h
	a7 = c
	ar = j
	goto x
h:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto a8
	}
	t = 0
	ac = 392
	K = o
	L = f
	N = g
	O = h
	P = i
	Q = l
	R = e
	goto b
a0:
	bw = m.T0[br].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	if bw != 0 {
		c = bw
		goto a2
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto h
	}
	fp = m.G25
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = Fn6240(m, cl, fq)
	a = m.M
	if fr != 0 {
		goto a9
	}
	D = 0
	E = 375
	F = f
	G = g
	H = h
	I = i
	J = j
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bv = fo
	aP = bu
	goto V
a1:
	if ch <= am {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+16+am<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cj {
		bv = am
		aP = bt
		goto V
	}
	ck = cj
	bu = bt
	goto U
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a8:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = m.Env.PyDict_Size(m, e)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
ba:
	fs = m.Env.PyDict_Size(m, e)
	a = m.M
	if cp != fs {
		cy = 0
		cz = co
		goto bb
	}
	cr = 0
	v = cr
	w = cr
bc:
	ft = m.Env.PyDict_Next(m, e, b+100, b+80, b+108)
	a = m.M
	if ft == 0 {
		goto bd
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cs = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cs {
		ax = bx
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cs + 1
	fu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ax = fu
be:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		bz = by
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
	fv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = fv
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if v == 0 {
		an = bz
		goto bg
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = fw
bg:
	if w == 0 {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fx = m.G5
	if an == fx {
		goto bh
	}
	fy = m.Env.PyDict_SetItem(m, B, ax, an)
	a = m.M
	if fy != 0 {
		ay = ax
		az = an
		goto bi
	}
bh:
	fz = m.Env.PyDict_Size(m, e)
	a = m.M
	if cp == fz {
		v = ax
		w = an
		goto bc
	}
	cy = ax
	cz = an
bb:
	fA = m.G1
	fB = m.G6
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+48711)
	a = m.M
	ay = cy
	az = cz
bi:
	if ay == 0 {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	cC = 0
	if az == cC {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	ab = cC
	a2 = e
	a3 = 392
	a4 = f
	a5 = g
	a6 = h
	a7 = i
	ar = B
	goto x
bd:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if v == 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto C
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	aQ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aQ == 0 {
		t = 0
		ac = 393
		K = o
		L = f
		N = g
		O = h
		P = i
		Q = l
		R = B
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cN {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cN + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = B
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = l
	ba = aQ
	bb = o
	bc = f
	bd = g
	be = h
	bf = i
	bg = l
	bh = B
	goto O
a3:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto ah
	}
	fF = m.G22
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cT, fG)
	a = m.M
	if fH != 0 {
		goto bl
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	D = cU
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
ah:
	bB = Fn6248(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	if bB != 0 {
		aB = bB
		goto a5
	}
	D = 0
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ai:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	if cV == cY {
		goto bm
	}
	fI = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[52])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if c0 == 0 {
		goto bn
	}
	fK = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	T = fK
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if T == 0 {
		goto X
	}
	fM = m.G1
	aR = Fn6249(m, fM+1008492, e, T)
	a = m.M
	if aR == 0 {
		goto X
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c3 {
		i = c
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = c4
	if c4 != 0 {
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	i = c
	goto a
bm:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c5 {
		k = bD
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = c5 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = fN
bp:
	if g == 0 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[49])))
	bE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[53])))
	fP = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, fO, bE, fP)
	a = m.M
	if aC == c8 {
		goto bq
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		x = aC
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = da + 1
	x = aC
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fU = m.G12
	if fT == fU {
		goto br
	}
	dh = 0
	aD = x
	di = -2147483648
	dj = cg
bs:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	d = Fn6238(m, aD, dj, di, bG)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == bG {
		goto F
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	do = 380
	if d != 0 {
		goto bt
	}
	ey = 0
	ez = do
	goto Y
bn:
	fL = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	T = fL
	goto bo
bq:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bu
	}
	fQ = m.G22
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, db, fR)
	a = m.M
	if fS == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dc = Fn6248(m, bE)
	a = m.M
	if dc == 0 {
		goto Z
	}
	x = dc
	goto ak
br:
	aS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	bF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dd + 1
bv:
	de = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < de {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = de + 1
bw:
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	dh = aS
	aD = bF
	di = 1
	dj = b + 80
	goto bs
bt:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bx:
	if f == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bH = 0
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.Env.PySequence_Contains(m, d, fV)
	a = m.M
	if !(bH <= ds) {
		Y = d
		Z = bH
		aa = do
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if ds != 1 {
		goto by
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto ao
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto ao
	}
	fW = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	p = fW
ap:
	dz = 0
	if p != 0 {
		goto bz
	}
	a0 = dz
	a1 = 381
	goto i
by:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+84))
	if -1 < f7 {
		goto aq
	}
	dH = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[49])))
	bI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[51])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bI, f9)
	a = m.M
	if aE == 0 {
		goto bA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		V = aE
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI + 1
	V = aE
ar:
	dL = m.Env.PyObject_IsSubclass(m, c, V)
	a = m.M
	if dL != -1 {
		goto bB
	}
	Y = V
	Z = bH
	aa = 383
	goto d
ao:
	if dw == 0 {
		goto bC
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if fX != 0 {
		fY = Fn6252(m, d, k)
		a = m.M
		p = fY
		goto ap
	}
bC:
	fZ = Fn6253(m, d, k)
	a = m.M
	p = fZ
	goto ap
bz:
	if h == 0 {
		goto H
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+87)))
	if f1&16 == 0 {
		goto as
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dC == 0 {
		goto as
	}
	f3 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	U = f3
bD:
	dD = 382
	if U != 0 {
		goto bE
	}
	ev = dz
	ew = dD
	ex = p
	goto aa
as:
	f4 = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	U = f4
	goto bD
bE:
	dE = 0
	f5 = m.Env.PyDict_SetItem(m, e, p, U)
	a = m.M
	if !(dE <= f5) {
		er = U
		es = dE
		et = dD
		eu = p
		goto ac
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dF {
		f = d
		g = k
		h = p
		i = c
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dG
	if dG != 0 {
		f = d
		g = k
		h = p
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = d
	g = k
	h = p
	i = c
	goto a
j:
	goto a7
at:
	f = d
	g = k
	i = c
	goto a
au:
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	y = aX
	z = aX
aw:
	gs = Fn6357(m, ao, d0, b+96, b+92, b+104, d1)
	a = m.M
	switch gs + 1 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto J
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d8 + 1
bH:
	d9 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = m.Env.PyObject_VectorcallMethod(m, gu, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	ea = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ea {
		goto ax
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eb
	if eb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	if s == ec {
		aq = r
		aZ = ap
		goto K
	}
	gv = m.G18
	if s == gv {
		goto ay
	}
	gw = m.G17
	if s == gw {
		goto ay
	}
	gx = m.G5
	if s != gx {
		goto bI
	}
ay:
	gy = m.G18
	ee = base.B2i32(s == gy)
bJ:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ee != 0 {
		y = r
		z = ap
		goto aw
	}
	gz = m.Env.PyDict_SetItem(m, q, r, ap)
	a = m.M
	if gz == 0 {
		y = r
		z = ap
		goto aw
	}
	aq = r
	aZ = ap
K:
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aA:
	aG = aZ
bK:
	if aG == 0 {
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < el {
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = em
	if em != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto j
aB:
	ao = X
	d0 = 0
	d1 = 0
	goto au
aq:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dY <= aW {
		goto aC
	}
	if aW <= dY>>1 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aW + 1
	gq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(gq+aW<<2))) = c
	goto at
bA:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bM
	}
	ga = m.G22
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dJ, gb)
	a = m.M
	if gc == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dK = Fn6248(m, bI)
	a = m.M
	if dK == 0 {
		goto ab
	}
	V = dK
	goto ar
bB:
	dM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dM {
		goto aD
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dN
	if dN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	if dL == 0 {
		goto aq
	}
	W = 386
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		a0 = 0
		a1 = W
		goto i
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[56])))
	n = Fn6238(m, ge, cg, -2147483647, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if n == C {
		Y = q
		Z = C
		aa = W
		goto d
	}
	gf = m.G5
	if n == gf {
		dO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dO + 20102
		gg = m.G4
		gh = *(*int32)(unsafe.Add(a, uint32(gg)))
		gi = m.Env.PyErr_Format(m, gh, dO+125025, b)
		a = m.M
		Y = q
		Z = C
		aa = W
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gj = m.G16
	gk = m.G1
	if dP == gj {
		goto bN
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[57])))
	gl = m.G35
	if dP != gl {
		goto bO
	}
bN:
	dR = m.Env.PyDict_Size(m, n)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if dS <= 1073741823 {
		goto bP
	}
	aF = n
	bL = dR
	bM = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if aF == 0 {
		Y = q
		Z = C
		aa = W
		goto d
	}
	ao = aF
	d0 = bL
	d1 = bM
	goto au
bO:
	if dQ == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	X = m.Env.PyObject_VectorcallMethod(m, dQ, b+80, int32(-2147483647), int32(0))
	a = m.M
	if X != 0 {
		goto bR
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	Y = q
	Z = dU
	aa = W
	goto d
bP:
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS + dT
	aF = n
	bL = dR
	bM = dT
	goto aE
k:
	aF = aU
	bL = aV
	bM = 0
	goto aE
bQ:
	gp = m.Env.PyObject_GetIter(m, n)
	a = m.M
	aU = gp
	aV = 0
	goto k
bR:
	dV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gm = m.G13
	if dV == gm {
		goto aB
	}
	gn = m.G14
	if dV == gn {
		goto aB
	}
	bJ = m.Env.PyObject_GetIter(m, X)
	a = m.M
	bK = 0
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		aU = bJ
		aV = bK
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		aU = bJ
		aV = bK
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aU = bJ
	aV = bK
	goto k
aC:
	gr = m.Env.PyList_Append(m, l, c)
	a = m.M
	if gr != -1 {
		f = d
		g = k
		i = c
		goto a
	}
	a0 = 0
	a1 = 388
	goto i
bS:
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto aF
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ep {
		f = d
		g = k
		i = c
		goto a
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eq
	if eq != 0 {
		f = d
		g = k
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto at
bF:
	if y == 0 {
		aG = z
		goto bK
	}
	aq = y
	aZ = z
	goto K
bG:
	eh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	Fn6225(m, y)
	a = m.M
	Fn6225(m, z)
	a = m.M
	gA = m.G1
	aY = Fn6249(m, gA+1008492, e, q)
	a = m.M
	if aY != 0 {
		goto bS
	}
	Y = q
	Z = 0
	aa = W
	goto d
bI:
	ed = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ed < 0 {
		aq = r
		aZ = ap
		goto K
	}
	ee = ed
	goto bJ
}
func Fn7447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f0, b, bF, f1, bG, bH, cA, bI, cB, bJ, cC, bK, cD, bL, f2, f3 int32
	var cE, f4, cF, f5, cG, ak, f6, bM, f7, bN, f8, aM, cH, bO, bP, cI int32
	var bQ, cJ, bR, cK, f9, cL, ga, cM, al, gb, cN, cO, gc, gd, ge, p int32
	var R, K, cP, e, cQ, cR, gf, gg, c, cS, cT, cU, cV, cW, gh, gi int32
	var d, cX, cY, cZ, c0, gj, c1, gk, c2, gl, c3, gm, gn, A, c4, c5 int32
	var gp, gq, gr, gs, c6, c7, c8, c9, da, gt, db, dc, gu, gv, B, dd int32
	var de, gw, gx, gy, gz, df, dg, dh, di, dj, gA, gB, gC, dk, gD, dl int32
	var gE, dm, dn, D, aN, g, do, gF, gG, dp, dq, dr, aO, gH, ds, u int32
	var af, aP, h, dt, du, dv, dw, dx, gI, gJ, dy, dz, dA, aQ, gK, dB int32
	var q, bS, aR, E, F, gL, gM, dC, gN, bT, dD, bU, dE, bV, dF, bW int32
	var dG, dH, gO, gP, gQ, dI, dJ, aS, ag, dK, dL, dM, dN, v, aT, dO int32
	var dP, dQ, gR, bX, dR, gS, gT, r, aU, bY, G, H, gU, gV, dS, gW int32
	var bZ, dT, b0, dU, b1, dV, b2, dW, dX, gX, gY, gZ, dY, dZ, am, i int32
	var d0, g0, g1, d1, d2, d3, aV, g2, d4, s, b3, aW, I, J, g3, g4 int32
	var d5, g5, b4, d6, b5, d7, b6, d8, b7, d9, ea, g6, g7, g8, eb, ec int32
	var aX, aY, ed, ee, ef, eg, w, aZ, eh, ei, ej, g9, b8, ek, ha, hb int32
	var x, a0, el, em, b9, en, hc, ca, eo, hd, he, ep, eq, f, C, er int32
	var a1, cb, es, et, hf, eu, a2, an, cc, L, ev, hg, y, ew, ex, ey int32
	var ez, eA, hh, hi, S, eB, eC, cd, ce, eD, hj, hk, ah, eE, eF, hl int32
	var T, eG, hm, hn, ai, eH, eI, eJ, eK, eL, eM, eN, eO, cf, eP, eQ int32
	var eR, eS, eT, ho, eU, hp, eV, hq, hr, eW, cg, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, ch, ci int32
	var fg, fh, j, k, l, n, o, a3, a4, a5, a6, t, a7, aj, a8, a9 int32
	var ba, bb, bc, bd, be, bf, fi, fj, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, bg, bh, bi, bj, bk, bl, bm, bn, bo, fk, fl, ao, ap, aq, ar int32
	var as, U, bp, at, au, V, W, fm, fn, fo, fp, fq, fr, fs, cs, av int32
	var aw, ax, ay, az, aA, aB, aC, ft, fu, X, Y, Z, aa, ab, ac, ad int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, N, O, P, Q, hs, aD, ct int32
	var cu, cv, fE, cw, cx, bq, cy, ht, br, aE, aF, bs, aG, fF, aH, aI int32
	var aJ, bt, bu, bv, fG, fH, z, ae, bw, fI, fJ, bx, fK, fL, by, fM int32
	var fN, bz, fO, fP, cz, bA, hu, hv, hw, bB, fQ, fR, bC, fS, fT, bD int32
	var fU, fV, bE, fW, fX, fY, aK, aL int32
	var fZ, hx, hy int64
	_, _, _ = gb, ge, hw
	f0 = m.G0
	b = f0 - 112
	m.G0 = b
	fZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fZ
	bF = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	hx = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hy
	if l3 == 0 {
		goto O
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto n
	}
	if bG == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 66591
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27635
	gb = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aL
	}
	cN = al + 6745
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	if l2 < 3 {
		goto aN
	}
	cO = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, al+124861, b)
	a = m.M
e:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bC == 0 {
		goto o
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fS {
		goto o
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fT
	if fT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD == 0 {
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fV
	if fV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bE == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
q:
	fY = m.G1
	Fn7353(m, fY+66554, 242, fY+2057)
	a = m.M
	aK = b
	aL = 0
f:
	m.G0 = aK + 112
	return aL
n:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fQ {
		goto e
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fR
	if fR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA + 66591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA + 27635
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, bA+124861, b+32)
	a = m.M
	goto n
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cP + 1
aP:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ + 1
aQ:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, gg, b+64, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto T
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if c != 0 {
		goto aS
	}
	ct = 257
	cu = R
	cv = K
U:
	fE = m.G1
	Fn7353(m, fE+66554, ct, fE+2057)
	a = m.M
	cw = cu
	cx = b
	bq = cv
	cy = 0
aT:
	if bq == 0 {
		aH = cw
		aI = cx
		aJ = cy
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = ht
	aE = cw
	aF = cx
	bs = bq
	aG = cy
V:
	if 1073741823 < br {
		aH = aE
		aI = aF
		aJ = aG
		goto s
	}
	fF = br + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fF
	if fF != 0 {
		aH = aE
		aI = aF
		aJ = aG
		goto s
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aH = aE
	aI = aF
	aJ = aG
s:
	if aH == 0 {
		z = aI
		ae = aJ
		goto t
	}
	bt = aH
	bu = aI
	bv = aJ
aU:
	fG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fG {
		z = bu
		ae = bv
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fH
	if fH != 0 {
		z = bu
		ae = bv
		goto t
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	z = bu
	ae = bv
t:
	bw = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if bw == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
u:
	bx = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if bx == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if by == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
w:
	bz = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if bz == 0 {
		aK = z
		aL = ae
		goto f
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fO {
		aK = z
		aL = ae
		goto f
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fP
	if fP != 0 {
		aK = z
		aL = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aK = z
	aL = ae
	goto f
O:
	switch l2 + -3 {
	case 0:
		bO = 0
		goto W
	case 1:
		goto aV
	default:
		goto aK
	}
P:
	bL = 0
	f2 = m.G1
	f3 = Fn7404(m, l3, l1+l2<<2, b+64, bL, b+96, l2, bG, f2+66591, bL)
	a = m.M
	if f3 < bL {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cE != 0 {
		ak = cE
		goto aW
	}
	f4 = m.G17
	cF = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cF {
		goto aX
	}
	f5 = m.G17
	*(*int32)(unsafe.Add(a, uint32(f5))) = cF + 1
aX:
	cG = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	ak = cG
aW:
	if 2 < uint32(l2) {
		p = ak
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if f6 != 0 {
		goto aY
	}
	cz = l2
	goto r
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cD {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	goto P
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	goto Q
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cB + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	goto R
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto S
aY:
	bM = l2 + 1
	if bM == 3 {
		p = ak
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b+96+bM<<2)))
	if f7 == 0 {
		cz = bM
		goto r
	}
	bN = l2 + 2
	if bN == 3 {
		p = ak
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b+96+bN<<2)))
	if f8 == 0 {
		cz = bN
		goto r
	}
	p = ak
	goto c
W:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cI + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cJ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cK + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	if bO != 0 {
		p = bO
		goto c
	}
	f9 = m.G17
	cL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < cL {
		goto a6
	}
	ga = m.G17
	*(*int32)(unsafe.Add(a, uint32(ga))) = cL + 1
a6:
	cM = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	p = cM
	goto c
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cH + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	bO = aM
	goto W
aL:
	cN = al + 7219
	goto aM
aN:
	cO = 3
	goto aO
aS:
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cW + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, gi, b+64, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if d == 0 {
		ct = 258
		cu = c
		cv = K
		goto U
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	gj = m.G5
	if c != gj {
		goto a9
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	gk = m.G5
	if c1 <= 1073741823 {
		goto ba
	}
	bt = gk
	bu = b
	bv = d
	goto aU
a9:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c3 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, gn, b+64, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if A != 0 {
		goto bc
	}
	aD = 261
g:
	ct = aD
	cu = c
	cv = d
	goto U
ba:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	gl = m.G5
	br = c2
	aE = gl
	aF = b
	bs = d
	aG = d
	goto V
bc:
	gp = m.G18
	if A == gp {
		goto ab
	}
	gq = m.G17
	if A == gq {
		goto ab
	}
	gr = m.G5
	if A != gr {
		goto bd
	}
ab:
	gs = m.G18
	c8 = base.B2i32(A == gs)
be:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	if c8 != 0 {
		goto bf
	}
	gt = m.G5
	if d != gt {
		goto bg
	}
bf:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bh:
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	br = hs
	aE = c
	aF = b
	bs = d
	aG = c
	goto V
b:
	cw = N
	cx = O
	bq = P
	cy = Q
	goto aT
ad:
	if fB == 0 {
		goto bi
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if fC <= 1073741823 {
		goto bj
	}
	N = c
	O = b
	P = d
	Q = d
	goto b
h:
	if X == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fx {
		goto y
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fy
	if fy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if ad == 0 {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	N = Y
	O = Z
	P = ab
	Q = ac
	goto b
z:
	ft = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ft {
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = aA
		ad = aB
		goto h
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fu
	if fu != 0 {
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = aA
		ad = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	X = av
	Y = aw
	Z = ax
	aa = ay
	ab = az
	ac = aA
	ad = aB
	goto h
i:
	if U == 0 {
		goto A
	}
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto A
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	fo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fo {
		goto B
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fp
	if fp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fq {
		goto C
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fr
	if fr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	fs = m.G1
	Fn7353(m, fs+66554, bp, fs+2057)
	a = m.M
	cs = 0
	if au == cs {
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		ac = cs
		ad = at
		goto h
	}
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = cs
	aB = at
	aC = au
	goto z
ae:
	fk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fk {
		ao = bg
		ap = c
		aq = b
		ar = bh
		as = d
		U = bi
		bp = bj
		at = bl
		au = bm
		V = bn
		W = bo
		goto i
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fl
	if fl != 0 {
		ao = bg
		ap = c
		aq = b
		ar = bh
		as = d
		U = bi
		bp = bj
		at = bl
		au = bm
		V = bn
		W = bo
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	ao = bg
	ap = c
	aq = b
	ar = bh
	as = d
	U = bi
	bp = bj
	at = bl
	au = bm
	V = bn
	W = bo
	goto i
af:
	if cn == 0 {
		ao = cj
		ap = c
		aq = b
		ar = ck
		as = d
		U = cl
		bp = cm
		at = co
		au = cp
		V = cq
		W = cr
		goto i
	}
	bg = cj
	bh = ck
	bi = cl
	bj = cm
	bk = cn
	bl = co
	bm = cp
	bn = cq
	bo = cr
	goto ae
j:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	cj = a8
	ck = a7
	cl = a9
	cm = ba
	cn = bb
	co = bd
	cp = be
	cq = bc
	cr = bf
	goto af
D:
	t = 0
	if a3 == t {
		cj = t
		ck = t
		cl = a4
		cm = a5
		cn = a6
		co = t
		cp = t
		cq = t
		cr = t
		goto af
	}
	a7 = t
	aj = a3
	a8 = t
	a9 = a4
	ba = a5
	bb = a6
	bc = t
	bd = t
	be = t
	bf = t
	goto j
bd:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto be
	}
	a3 = A
	a4 = c6
	a5 = 261
	a6 = 0
	goto D
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dc + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483646), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if B == 0 {
		aD = 263
		goto g
	}
	gw = m.G18
	if B == gw {
		goto ai
	}
	gx = m.G17
	if B == gx {
		goto ai
	}
	gy = m.G5
	if B != gy {
		goto bl
	}
ai:
	gz = m.G18
	dh = base.B2i32(B == gz)
bm:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	gA = m.G5
	gB = m.G17
	gC = m.G18
	dk = base.B2i32(p == gC) | (base.B2i32(p == gB) | base.B2i32(p == gA))
	if dh == 0 {
		goto bn
	}
	if dk == 0 {
		goto bo
	}
	gD = m.G18
	fB = base.B2i32(p == gD)
	goto ad
bl:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if df <= dg {
		dh = dg
		goto bm
	}
	a3 = B
	a4 = df
	a5 = 263
	a6 = 0
	goto D
bn:
	if dk == 0 {
		goto bp
	}
	gE = m.G18
	dn = base.B2i32(p == gE)
bq:
	if dn == 0 {
		goto br
	}
	D = 268
	aN = 0
	g = m.Env.PyList_New(m, aN)
	a = m.M
	if g != 0 {
		goto bs
	}
	dt = aN
	du = 0
	dv = D
bt:
	dw = 0
	j = dt
	k = dw
	l = du
	n = dv
	o = dw
a:
	Fn7332(m, j)
	a = m.M
	a3 = k
	a4 = l
	a5 = n
	a6 = o
	goto D
bo:
	dl = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dl {
		fB = dl
		goto ad
	}
	aD = 264
	goto g
bp:
	dm = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dm {
		dn = dm
		goto bq
	}
	aD = 267
	goto g
ak:
	fh = 0
	j = fg
	k = g
	l = fh
	n = D
	o = fh
	goto a
E:
	j = ch
	k = g
	l = 0
	n = D
	o = ci
	goto a
al:
	ff = 0
	a7 = e7
	aj = e8
	a8 = e9
	a9 = fa
	ba = fb
	bb = fc
	bc = ff
	bd = fd
	be = fe
	bf = ff
	goto j
am:
	e7 = e0
	e8 = e1
	e9 = e2
	fa = 0
	fb = e3
	fc = e4
	fd = e5
	fe = e6
	goto al
d:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bu
	}
	er = m.G1
	Fn7353(m, er+66554, 272, er+2057)
	a = m.M
	a1 = 0
	av = a1
	aw = c
	ax = b
	ay = a1
	az = d
	aA = a1
	aB = a1
	aC = f
	goto z
an:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	f = eq
	goto d
F:
	G = 0
	H = bY
G:
	if aU != 0 {
		goto bv
	}
	gU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gV = m.G14
	dS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gU != gV {
		goto bw
	}
	if dS <= H {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(gW+H<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if dT < 1073741824 {
		b1 = bZ
		dV = dT
		goto ao
	}
	b2 = bZ
ap:
	x = b2
	a0 = H + 1
bx:
	if G == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	b9 = 0
	en = m.Env.PySequence_Contains(m, c, x)
	a = m.M
	if b9 <= en {
		goto by
	}
	j = x
	k = g
	l = b9
	n = D
	o = r
	goto a
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = m.G14
	if dx == gI {
		goto bA
	}
	gJ = m.G13
	if dx != gJ {
		goto bB
	}
bA:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		q = c
		bS = dy
		aR = dy
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
	dA = 0
	q = c
	bS = dA
	aR = dA
aq:
	E = 0
	F = bS
I:
	if aR != 0 {
		goto bC
	}
	gL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gM = m.G14
	dC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gL != gM {
		goto bD
	}
	if dC <= F {
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(gN+F<<2)))
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dD < 1073741824 {
		bV = bT
		dF = dD
		goto ar
	}
	bW = bT
as:
	v = bW
	aT = F + 1
bE:
	if E == 0 {
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	dQ = m.Env.PySequence_Contains(m, d, v)
	a = m.M
	if 0 <= dQ {
		goto bF
	}
	j = v
	k = q
	l = u
	n = af
	o = h
	goto a
br:
	u = m.Env.PySequence_List(m, d)
	a = m.M
	if u != 0 {
		goto bG
	}
	aD = 270
	goto g
bs:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = m.G14
	if do == gF {
		goto bH
	}
	gG = m.G13
	if do != gG {
		goto bI
	}
bH:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		r = d
		aU = dp
		bY = dp
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dq + 1
	dr = 0
	r = d
	aU = dr
	bY = dr
	goto F
bI:
	aO = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aO == 0 {
		fg = aN
		goto ak
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	if ds != 0 {
		r = aO
		aU = ds
		bY = -1
		goto F
	}
	ch = aN
	ci = aO
	goto E
bG:
	af = 270
	aP = 0
	h = m.Env.PyList_New(m, aP)
	a = m.M
	if h != 0 {
		goto bz
	}
	dt = aP
	du = u
	dv = af
	goto bt
bB:
	aQ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aQ == 0 {
		j = aP
		k = 0
		l = u
		n = af
		o = h
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gK)+112))
	if dB == 0 {
		j = aP
		k = aQ
		l = u
		n = af
		o = h
		goto a
	}
	q = aQ
	bS = -1
	aR = dB
	goto aq
bJ:
	j = v
	k = q
	l = u
	n = af
	o = h
	goto a
l:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	Fn7332(m, E)
	a = m.M
	aS = m.Env.PyNumber_Add(m, u, h)
	a = m.M
	if aS != 0 {
		goto bK
	}
	ag = 0
	bg = ag
	bh = ag
	bi = u
	bj = 270
	bk = h
	bl = ag
	bm = ag
	bn = ag
	bo = ag
	goto ae
bC:
	dG = m.T0[aR].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dG != 0 {
		v = dG
		aT = F
		goto bE
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto l
	}
	gO = m.G25
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn7424(m, dH, gP)
	a = m.M
	if gQ == 0 {
		j = E
		k = q
		l = u
		n = af
		o = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ar:
	*(*int32)(unsafe.Add(a, uint32(bV))) = dF + 1
	bW = bV
	goto as
bD:
	if dC <= F {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+16+F<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dE {
		bW = bU
		goto as
	}
	bV = bU
	dF = dE
	goto ar
bK:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		f = aS
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		f = aS
		goto d
	}
	ep = h
	eq = aS
	goto an
bF:
	if dQ != 0 {
		E = v
		F = aT
		goto I
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gR <= bX {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dR + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bX + 1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(gS+bX<<2))) = v
	E = v
	F = aT
	goto I
bL:
	gT = m.Env.PyList_Append(m, h, v)
	a = m.M
	if gT == 0 {
		E = v
		F = aT
		goto I
	}
	goto bJ
bN:
	j = x
	k = g
	l = b9
	n = D
	o = r
	goto a
k:
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	Fn7332(m, G)
	a = m.M
	am = 0
	i = m.Env.PyList_New(m, am)
	a = m.M
	if i == am {
		fg = am
		goto ak
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = m.G14
	if d0 == g0 {
		goto bO
	}
	g1 = m.G13
	if d0 != g1 {
		goto bP
	}
bO:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		s = c
		b3 = d1
		aW = d1
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d2 + 1
	d3 = 0
	s = c
	b3 = d3
	aW = d3
aw:
	I = 0
	J = b3
K:
	if aW != 0 {
		goto bQ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g4 = m.G14
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if g3 != g4 {
		goto bR
	}
	if d5 <= J {
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(g5+J<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if d6 < 1073741824 {
		b6 = b4
		d8 = d6
		goto ax
	}
	b7 = b4
ay:
	w = b7
	aZ = J + 1
bS:
	if I == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	ej = m.Env.PySequence_Contains(m, d, w)
	a = m.M
	if 0 <= ej {
		goto bT
	}
	j = w
	k = g
	l = s
	n = D
	o = i
	goto a
bv:
	dW = m.T0[aU].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if dW != 0 {
		x = dW
		a0 = H
		goto bx
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto k
	}
	gX = m.G25
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = Fn7424(m, dX, gY)
	a = m.M
	if gZ == 0 {
		ch = G
		ci = r
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(b1))) = dV + 1
	b2 = b1
	goto ap
bw:
	if dS <= H {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r+16+H<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dU {
		b2 = b0
		goto ap
	}
	b1 = b0
	dV = dU
	goto ao
bP:
	aV = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aV == 0 {
		ch = am
		ci = i
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	if d4 == 0 {
		j = am
		k = g
		l = aV
		n = D
		o = i
		goto a
	}
	s = aV
	b3 = -1
	aW = d4
	goto aw
bU:
	j = w
	k = g
	l = s
	n = D
	o = i
	goto a
m:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	Fn7332(m, I)
	a = m.M
	aX = m.Env.PyNumber_Add(m, g, i)
	a = m.M
	if aX != 0 {
		goto bV
	}
	aY = 0
	e0 = aY
	e1 = g
	e2 = aY
	e3 = 268
	e4 = i
	e5 = aY
	e6 = aY
	goto am
bQ:
	d9 = m.T0[aW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if d9 != 0 {
		w = d9
		aZ = J
		goto bS
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto m
	}
	g6 = m.G25
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = Fn7424(m, ea, g7)
	a = m.M
	if g8 == 0 {
		j = I
		k = g
		l = s
		n = D
		o = i
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ax:
	*(*int32)(unsafe.Add(a, uint32(b6))) = d8 + 1
	b7 = b6
	goto ay
bR:
	if d5 <= J {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s+16+J<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < d7 {
		b7 = b5
		goto ay
	}
	b6 = b5
	d8 = d7
	goto ax
bV:
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		f = aX
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	if eg == 0 {
		ep = i
		eq = aX
		goto an
	}
	f = aX
	goto d
bT:
	if ej != 1 {
		I = w
		J = aZ
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g9 <= b8 {
		goto bW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ek + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b8 + 1
	ha = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+b8<<2))) = w
	I = w
	J = aZ
	goto K
bW:
	hb = m.Env.PyList_Append(m, i, w)
	a = m.M
	if hb == 0 {
		I = w
		J = aZ
		goto K
	}
	goto bU
by:
	if en != 1 {
		G = x
		H = a0
		goto G
	}
	hc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hc <= ca {
		goto bY
	}
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eo + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ca + 1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hd+ca<<2))) = x
	G = x
	H = a0
	goto G
bY:
	he = m.Env.PyList_Append(m, g, x)
	a = m.M
	if he == 0 {
		G = x
		H = a0
		goto G
	}
	goto bN
bu:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		et = cb
		goto b0
	}
	es = cb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	et = es
b0:
	hf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= hf {
		goto b1
	}
	eu = 0
	eW = eu
	cg = et
	eX = eu
b2:
	if 1073741823 < cg {
		goto aB
	}
	eY = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eY
	if eY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ + 1
b3:
	av = C
	aw = c
	ax = b
	ay = eW
	az = d
	aA = C
	aB = eX
	aC = f
	goto z
b1:
	a2 = 0
	an = a2
	cc = a2
	L = a2
	ev = a2
b4:
	hg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(hg+cc)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ew + 1
b5:
	if an == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ez + 1
b6:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eA + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, hi, b+64, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	cd = 274
	ce = 0
	if S != 0 {
		goto b8
	}
	e7 = y
	e8 = f
	e9 = C
	fa = e
	fb = cd
	fc = ce
	fd = L
	fe = f
	goto al
b9:
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	eW = y
	cg = hr
	eX = ai
	goto b2
b8:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if ah == 0 {
		a7 = y
		aj = f
		a8 = C
		a9 = e
		ba = cd
		bb = ce
		bc = 0
		bd = L
		be = f
		bf = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	hl = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[64])))
	if T != 0 {
		goto cb
	}
	eP = e
	eQ = ah
	eR = S
cc:
	a7 = y
	aj = f
	a8 = C
	a9 = eP
	ba = cd
	bb = ce
	bc = eQ
	bd = L
	be = f
	bf = eR
	goto j
cd:
	if L == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	ho = m.G5
	if ai == ho {
		goto aE
	}
	eU = 0
	hp = m.Env.PyDict_SetItem(m, C, y, ai)
	a = m.M
	if eU <= hp {
		goto aE
	}
	e0 = y
	e1 = f
	e2 = C
	e3 = 276
	e4 = eU
	e5 = ai
	e6 = f
	goto am
cb:
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eG + 1
ce:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[65])))
	ai = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483645), T)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aF:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	if ai != 0 {
		goto cd
	}
	cf = 0
	eP = cf
	eQ = cf
	eR = cf
	goto cc
aE:
	eV = ev + 1
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eV < hq {
		an = y
		cc = cc + 4
		L = ai
		ev = eV
		goto b4
	}
	goto b9
bi:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if fD <= 1073741823 {
		goto cf
	}
	N = c
	O = b
	P = d
	Q = c
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(d))) = fC + 1
	N = c
	O = b
	P = d
	Q = d
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
	N = c
	O = b
	P = d
	Q = c
	goto b
}
func Fn8729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, eU, b, by, aw, bz, aY, bA, aZ, bB, a0, bC, eV, eW, a1, bD int32
	var a2, bE, a3, bF, ax, eX, eY, eZ, e0, e1, bG, bH, a4, a5, e2, a6 int32
	var a7, J, K, e3, e4, e5, e6, bI, c, e7, L, u, bJ, e8, bK, e9 int32
	var N, O, fa, fb, d, v, ab, bL, bM, bN, bO, fc, bP, fd, bQ, fe int32
	var ff, P, bR, fg, fh, Q, ac, bS, bT, a8, a9, bU, bV, q, ay, w int32
	var az, x, bW, bX, bY, bZ, b0, b1, ba, b2, b3, fi, bb, fj, ad, b4 int32
	var b5, fk, fl, fm, b6, i, fn, b7, fo, b8, fp, fq, g, b9, ca, cb int32
	var fr, cc, fs, cd, ft, fu, y, fv, fw, aA, bc, ce, cf, cg, ch, z int32
	var ae, ci, cj, fx, r, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, bd, A, af, fy, be, B, fz, cy, bf, cz, bg, cA, fA int32
	var C, f, e, cB, fB, fC, aB, aC, cC, cD, cE, cF, R, ag, cG, cH int32
	var ah, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, s, aD, cT, D int32
	var fD, cU, fE, fF, fG, fH, fI, bh, cV, bi, cW, fJ, cX, bj, cY, fK int32
	var fL, bk, aE, fM, bl, fN, ai, cZ, c0, fO, fP, fQ, c1, j, fR, c2 int32
	var fS, c3, fT, fU, k, c4, c5, c6, fV, fW, aj, ak, c7, c8, bm, bn int32
	var c9, da, t, aF, E, aG, db, al, dc, dd, de, df, aH, dg, dh, aI int32
	var di, dj, aJ, dk, dl, dm, aK, dn, do, dp, dq, dr, ds, dt, F, G int32
	var du, aL, dv, dw, dx, dy, dz, dA, dB, dC, dD, l, dE, dF, fX, bo int32
	var fY, am, dG, dH, fZ, f0, f1, bp, bq, dI, H, f2, dJ, f3, dK, f4 int32
	var f5, h, br, dL, dM, dN, bs, an, f6, f7, f8, f9, bt, ga, gb, aM int32
	var bu, dO, dP, dQ, dR, S, dS, dT, dU, gc, I, dV, gd, aN, dW, dX int32
	var bv, dY, dZ, d0, d1, d2, d3, ao, d4, d5, ge, gf, gg, d6, d7, d8 int32
	var T, U, V, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var bw, n, o, W, X, Y, p, Z, aa, aO, em, en, aP, eo, ep, eq int32
	var er, es, et, aQ, eu, ev, ew, ex, ey, ap, aq, ar, as, at, ez, eA int32
	var eB, eC, eD, eE, eF, eG, aR, eH, eI, aS, eJ, eK, aT, eL, eM, au int32
	var aU, gh, gi, gj, aV, eN, eO, aW, eP, eQ, aX, eR, eS, eT, av int32
	var gk, gl int64
	_, _ = eZ, gj
	bx = 0
	eU = m.G0
	b = eU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	by = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gl
	if l3 == bx {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto f
	}
	if aw == 0 {
		goto R
	}
	bz = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27635
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ax+124861, b)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aW == 0 {
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eP {
		goto k
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eQ
	if eQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto l
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eR {
		goto l
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eS
	if eS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
l:
	eT = m.G1
	Fn8573(m, eT+107991, 899, eT+1635)
	a = m.M
	av = 0
h:
	m.G0 = b + 112
	return av
f:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto g
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU + 27635
	gh = m.G15
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aU+124861, b+32)
	a = m.M
	goto f
ax:
	au = K + 2
	goto c
ay:
	au = K + 3
	goto c
az:
	au = l2 + a5
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	bJ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e8
	bK = 901
	e9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[69])))
	N = Fn8558(m, e9, b+64, 1, u, u)
	a = m.M
	if N != 0 {
		goto aA
	}
	O = 0
	n = O
	o = O
	W = O
	X = O
	Y = O
	p = u
	Z = bK
	aa = O
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < em {
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = en
	if en != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eo {
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ep
	if ep != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eq {
		goto o
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = er
	if er != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aQ == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto r
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	ey = m.G1
	Fn8573(m, ey+107991, Z, ey+1635)
	a = m.M
	ap = 0
	aq = W
	ar = X
	as = Y
	at = aa
aB:
	if at == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	if aq == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if ar == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aR == 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto w
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		goto x
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK
	if eK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aT == 0 {
		av = ap
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		av = ap
		goto h
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM
	if eM != 0 {
		av = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	av = ap
	goto h
U:
	bG = 3
	bH = l2 & bG
	if bH == bG {
		a7 = l2
		goto aC
	}
	a4 = b + 88 + l2<<2
	a5 = 0
aD:
	e2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if e2 == 0 {
		goto az
	}
	a6 = a5 + 1
	if bH^a6 != 3 {
		a4 = a4 + 4
		a5 = a6
		goto aD
	}
	a7 = l2 + a6
aC:
	if uint32(l2) < 3 {
		goto i
	}
	J = b + 88 + a7<<2
	K = a7
aE:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e3 == 0 {
		au = K
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if e4 != 0 {
		goto aF
	}
	au = K + 1
	goto c
au:
	e0 = m.G1
	e1 = Fn8678(m, l3, bz, b+64, b+88, l2, aw, e0+109833)
	a = m.M
	if e1 < 0 {
		goto f
	}
	goto U
R:
	if l2 != 3 {
		goto aw
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bD + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	goto i
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bC + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	eV = m.G1
	eW = Fn8678(m, l3, bz, b+64, b+88, l2, aw, eV+109833)
	a = m.M
	if eW < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto U
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	goto S
av:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	goto T
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if e5 == 0 {
		goto ax
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if e6 == 0 {
		goto ay
	}
	bI = K + 4
	if bI != 3 {
		J = J + 16
		K = bI
		goto aE
	}
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[68])))
	d = Fn8559(m, N, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	v = 0
	if d == v {
		n = v
		o = v
		W = v
		X = v
		Y = v
		p = u
		Z = bK
		aa = v
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	if ab == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aM:
	fc = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[70])))
	fd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bQ == 0 {
		goto aN
	}
	fe = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, L, bP)
	a = m.M
	P = fe
aO:
	if P != 0 {
		goto aP
	}
	bR = 0
	ej = bR
	ek = c
	el = bR
aQ:
	bw = 0
	n = ej
	o = ek
	W = bw
	X = bw
	Y = bw
	p = el
	Z = 903
	aa = d
	goto d
aN:
	ff = m.Env.PyObject_GetAttr(m, L, bP)
	a = m.M
	P = ff
	goto aO
aP:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G12
	if fg == fh {
		goto aR
	}
	q = 0
	ay = b + 68
	w = c
	az = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	x = Fn8566(m, w, ay, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if q == 0 {
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if x != 0 {
		goto aS
	}
	ba = 0
	ej = ba
	ek = ba
	el = ba
	goto aQ
aR:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS + 1
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT + 1
aU:
	a8 = 2
	a9 = b + 64
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		q = Q
		ay = a9
		w = ac
		az = a8
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		q = Q
		ay = a9
		w = ac
		az = a8
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = Q
	ay = a9
	w = ac
	az = a8
	goto z
aS:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[71])))
	bb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[72])))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fi, bb, fj)
	a = m.M
	if ad == b2 {
		goto aV
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		i = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b4 + 1
	i = ad
Y:
	fn = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[73])))
	fo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if b8 == 0 {
		goto aW
	}
	fp = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, i, b7)
	a = m.M
	g = fp
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	b9 = 904
	if g != 0 {
		goto aY
	}
	eb = i
	ec = 0
	ed = b9
aZ:
	ee = eb
	ef = 0
	eg = ec
	eh = ed
a0:
	ei = 0
	n = ee
	o = ef
	W = x
	X = ei
	Y = ei
	p = eg
	Z = eh
	aa = d
	goto d
Z:
	eb = 0
	ec = d9
	ed = ea
	goto aZ
aa:
	d9 = 0
	ea = 904
	goto Z
aV:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a1
	}
	fk = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, b5, fl)
	a = m.M
	if fm == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	b6 = Fn8576(m, bb)
	a = m.M
	if b6 == 0 {
		goto aa
	}
	i = b6
	goto Y
aW:
	fq = m.Env.PyObject_GetAttr(m, i, b7)
	a = m.M
	g = fq
	goto aX
aY:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	fr = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[74])))
	fs = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cd == 0 {
		goto a2
	}
	ft = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, L, cc)
	a = m.M
	y = ft
a3:
	if y != 0 {
		goto a4
	}
	d9 = 0
	ea = 905
	goto Z
a2:
	fu = m.Env.PyObject_GetAttr(m, L, cc)
	a = m.M
	y = fu
	goto a3
a4:
	fv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fw = m.G12
	if fv == fw {
		goto a5
	}
	z = 0
	ae = g
	ci = -2147483647
	cj = b + 68
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	fx = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == 0 {
		cw = y
		cx = z
		goto a7
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ck + 1
a8:
	cl = m.Env.PyObject_Vectorcall(m, ae, cj, ci, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	if z == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto ae
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	if cl != 0 {
		goto a9
	}
	cw = cs
	cx = cv
a7:
	ee = cw
	ef = cx
	eg = 0
	eh = b9
	goto a0
a5:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ce {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ce + 1
ba:
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cf {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cf + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto af
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	z = bc
	ae = aA
	ci = 2
	cj = b + 64
	goto a6
a9:
	bd = b + 68
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(af)+92))
	be = fy
bc:
	B = *(*int32)(unsafe.Add(a, uint32(be)))
	if B == 0 {
		goto bd
	}
	fz = m.G5
	if B != fz {
		goto be
	}
bd:
	cy = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cy != 0 {
		be = cy
		goto bc
	}
	bf = 0
	C = bf
	f = bf
	e = bf
bf:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bg:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fC = m.G12
	if fB == fC {
		goto bh
	}
	R = 0
	ag = c
	cG = bd
	cH = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	ah = Fn8566(m, ag, cG, cH)
	a = m.M
	if R == 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	if ah == cM {
		goto bj
	}
	if e == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if f == 0 {
		l = ah
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		l = ah
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		l = ah
		goto a
	}
	dD = ah
bk:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = dD
a:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	dF = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[71])))
	bo = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[72])))
	fY = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bo, fY)
	a = m.M
	if am == dE {
		goto bl
	}
	dG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dG + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	H = am
bn:
	f2 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[76])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if dK == 0 {
		goto bo
	}
	f4 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, H, dJ)
	a = m.M
	h = f4
bp:
	br = 917
	if h != 0 {
		goto bq
	}
	dL = 0
	T = dL
	U = dL
	V = br
e:
	n = T
	o = 0
	W = x
	X = A
	Y = l
	p = U
	Z = V
	aa = d
	goto d
be:
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cz + 1
br:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cA {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cA + 1
bs:
	fA = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	f = fA
	e = bg
	goto bf
bh:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cC {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cC + 1
bt:
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	R = aB
	ag = aC
	cG = b + 64
	cH = 2
	goto bi
bj:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	aD = 909
	cT = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if cT == s {
		F = s
		G = aD
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if D == d {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if cU&67108864 == 0 {
		goto bv
	}
	fE = Fn8687(m, D, d)
	a = m.M
	bk = fE
ai:
	if bk == 0 {
		F = s
		G = aD
		goto b
	}
F:
	aE = m.G1
	Fn8573(m, aE+107991, 909, aE+1635)
	a = m.M
	Fn8707(m, af, b+108, b+100, b+104)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[71])))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[72])))
	fN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bl, fN)
	a = m.M
	if ai == 0 {
		goto bw
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		j = ai
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ + 1
	j = ai
aj:
	fR = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[77])))
	fS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if c3 == 0 {
		goto bx
	}
	fT = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, j, c2)
	a = m.M
	k = fT
by:
	c4 = 911
	if k != 0 {
		goto bz
	}
	F = j
	G = c4
b:
	du = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = C
	if aL == 0 {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto H
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	dz = 0
	if f == dz {
		goto I
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto I
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	if dB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dC = 0
	n = dz
	o = dC
	W = x
	X = A
	Y = dC
	p = F
	Z = G
	aa = d
	goto d
bv:
	fF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+84))
	if -1 < fG {
		goto j
	}
	if -1 < cU {
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if fH&1073741824 == 0 {
		goto j
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fI&64 == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bh == 0 {
		goto bA
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if cV < 1 {
		F = s
		G = aD
		goto b
	}
	bi = bh + 16
	cW = cV
bB:
	fJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fJ == d {
		goto F
	}
	cX = cW + -1
	if cX == 0 {
		F = s
		G = aD
		goto b
	}
	bi = bi + 4
	cW = cX
	goto bB
j:
	fL = m.Env.PyErr_GivenExceptionMatches(m, D, d)
	a = m.M
	bk = fL
	goto ai
bA:
	bj = D
bC:
	if bj == 0 {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cY != d {
		bj = cY
		goto bC
	}
	goto F
bD:
	fK = m.G24
	bk = base.B2i32(d == fK)
	goto ai
ak:
	F = s
	G = 911
	goto b
bw:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bE
	}
	fO = m.G22
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, c0, fP)
	a = m.M
	if fQ == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	c1 = Fn8576(m, bl)
	a = m.M
	if c1 == 0 {
		goto ak
	}
	j = c1
	goto aj
bx:
	fU = m.Env.PyObject_GetAttr(m, j, c2)
	a = m.M
	k = fU
	goto by
bz:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fW = m.G12
	if fV == fW {
		goto bF
	}
	t = 0
	aF = -2147483648
	E = k
	aG = bd
J:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	al = Fn8566(m, E, aG, aF)
	a = m.M
	if t == db {
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto am
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	if al != 0 {
		goto bG
	}
	F = 0
	G = c4
	goto b
bF:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7 + 1
bH:
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c8 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8 + 1
bI:
	bm = 1
	bn = b + 64
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		t = ak
		aF = bm
		E = aj
		aG = bn
		goto J
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		t = ak
		aF = bm
		E = aj
		aG = bn
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = ak
	aF = bm
	E = aj
	aG = bn
	goto J
bG:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		goto L
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dg {
		goto L
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aI == 0 {
		goto M
	}
	di = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < di {
		goto M
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ == 0 {
		goto N
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	dm = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = C
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dn
	if aK == dn {
		goto O
	}
	do = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	if e == 0 {
		goto P
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if f == 0 {
		l = al
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		l = al
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt == 0 {
		dD = al
		goto bk
	}
	l = al
	goto a
bl:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto an
	}
	fZ = m.G22
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dH, f0)
	a = m.M
	if f1 != 0 {
		goto bJ
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	T = bp
	U = bp
	V = 917
	goto e
an:
	bq = Fn8576(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	if bq != 0 {
		H = bq
		goto bn
	}
	dI = 0
	T = dI
	U = dI
	V = 917
	goto e
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bo:
	f5 = m.Env.PyObject_GetAttr(m, H, dJ)
	a = m.M
	h = f5
	goto bp
bq:
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	bs = 0
	an = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[78])))
	f7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[79])))
	f8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[71])))
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[80])))
	bt = Fn8563(m, an+897248, bs, f6, bs, f7, f8, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	if bt == 0 {
		T = h
		U = bs
		V = 918
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gb = m.G12
	if ga == gb {
		goto bK
	}
	S = h
	dS = 0
	dT = -2147483648
	dU = bd
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	gc = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[81])))
	if I == 0 {
		d4 = S
		goto bM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dV + 1
bN:
	gd = m.Env.PyObject_Vectorcall(m, S, dU, dT, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gd
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN == 0 {
		goto Q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dW {
		goto Q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dX
	if dX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d0 {
		goto aq
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d1
	if d1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != 0 {
		goto bO
	}
	d4 = 0
bM:
	T = d4
	U = 0
	V = br
	goto e
bK:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dO + 1
bP:
	dP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dP {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dP + 1
bQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	S = bu
	dS = aM
	dT = 1
	dU = b + 64
	goto bL
bO:
	d5 = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[82])))
	gg = m.Env.PyObject_SetItem(m, A, gf, ao)
	a = m.M
	if !(d5 <= gg) {
		T = 0
		U = d5
		V = br
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d8 + 1
bR:
	ap = A
	aq = x
	ar = A
	as = l
	at = d
	goto aB
}
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fW, b, b4, fX, az, b5, bj, b6, bk, b7, fY, fZ, bl, b8, bm, b9 int32
	var aA, f0, f1, f2, f3, f4, ca, bn, bo, cb, f5, cc, cd, bp, U, V int32
	var f6, f7, f8, f9, ce, h, d, e, cf, cg, ch, ga, gb, gc, ci, bq int32
	var gd, ge, cj, ck, gf, gg, cl, gh, gi, gj, c, br, gk, gl, cm, gm int32
	var gn, gp, g, cn, gq, gr, co, gs, gt, gu, u, W, D, cp, bs, gv int32
	var cq, ae, gw, q, cr, cs, ct, cu, cv, gx, gy, cw, cx, cy, aB, gz int32
	var cz, gA, aC, aD, bt, aE, cA, j, aF, af, E, s, gB, gC, cB, gD int32
	var bu, cC, bv, cD, bw, cE, bx, cF, cG, gE, gF, gG, cH, cI, cJ, cK int32
	var cL, gH, gI, gJ, cM, cN, cO, cP, cQ, aG, cR, cS, cT, gK, gL, F int32
	var cU, cV, gM, by, gN, bz, cW, cX, aH, gO, gP, gQ, gR, gS, cY, f int32
	var cZ, gT, gU, c0, gV, gW, gX, p, c1, gY, gZ, c2, c3, c4, aI, c5 int32
	var g0, c6, g1, aJ, aK, bA, aL, c7, k, aM, ag, G, t, g2, g3, c8 int32
	var g4, bB, c9, bC, da, bD, db, bE, dc, dd, g5, g6, g7, de, df, dg int32
	var dh, bF, g8, bG, g9, ha, hb, di, dj, dk, X, dl, hc, hd, he, dm int32
	var dn, do, dp, dq, Y, dr, hf, hg, hh, ds, dt, du, dv, dw, dx, dy int32
	var dz, ah, dA, dB, dC, hi, hj, H, dD, dE, hk, bH, hl, bI, dF, dG int32
	var aN, ai, aj, bJ, bK, dH, dI, dJ, dK, dL, dM, dN, dO, aO, aP, aQ int32
	var aR, dP, dQ, dR, dS, dT, dU, dV, dW, hm, hn, Z, bL, dX, dY, dZ int32
	var ho, hp, hq, hr, hs, ht, hu, hv, d0, d1, hw, aa, i, d2, hx, hy int32
	var d3, hz, hA, hB, I, aS, ab, d4, d5, d6, r, hC, hD, d7, hE, hF int32
	var hG, aT, bM, d8, d9, ea, eb, ec, ak, ed, bN, bO, bP, hH, hI, ee int32
	var ef, hJ, hK, bQ, eg, hL, hM, A, eh, ei, ej, ek, el, em, hN, hO int32
	var en, hP, hQ, hR, v, eo, ep, eq, er, es, hS, hT, hU, hV, J, et int32
	var eu, hW, hX, ac, ev, ew, ex, ey, ez, hY, hZ, h0, eA, eB, eC, eD int32
	var eE, eF, eG, bR, eH, h1, h2, h3, h4, eI, eJ, eK, w, x, eL, h5 int32
	var eM, h6, eN, h7, h8, z, eO, eP, h9, eQ, ia, eR, ib, ic, ad, eS int32
	var eT, id, ie, aU, eU, eV, eW, eX, eY, eZ, e0, e1, l, n, o, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, aV, aW, aX, bS, fa, fb, aY, aZ, a0 int32
	var a1, fc, fd, fe, ff, fg, bT, bU, bV, bW, a2, a3, a4, fh, fi, fj int32
	var a5, a6, a7, a8, a9, fk, B, K, L, N, O, P, Q, R, fl, fm int32
	var al, am, an, ao, ap, aq, ar, fn, fo, S, T, ba, bb, bc, bd, fp int32
	var fq, fr, fs, bX, bY, bZ, b0, ft, fu, fv, b1, fw, fx, ig, b2, fy int32
	var fz, b3, fA, fB, fC, fD, fE, fF, fG, as, at, au, av, fH, fI, fJ int32
	var fK, C, y, be, fL, fM, bf, fN, fO, aw, bg, ih, ii, ij, bh, fP int32
	var fQ, bi, fR, fS, fT, ax, ay int32
	var ik, il, im, fU, fV int64
	var in float64
	_, _, _ = f2, gS, ij
	fW = m.G0
	b = fW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	b4 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fX
	ik = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ik
	if l3 == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto g
	}
	if az == 0 {
		goto H
	}
	b5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto I
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 83731
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 27635
	f0 = m.G15
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aA+124861, b+16)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
t:
	fT = m.G1
	Fn8765(m, fT+83691, 1092, fT+3787)
	a = m.M
	ax = 0
	ay = b
i:
	m.G0 = ay + 96
	return ax
g:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bh == 0 {
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fP {
		goto h
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fQ
	if fQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg + 83731
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg + 27635
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, bg+124861, b+48)
	a = m.M
	goto g
aC:
	aw = U + 2
	goto d
aD:
	aw = U + 3
	goto d
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aE
	}
	cf = m.G1
	Fn8765(m, cf+83691, 1102, cf+3787)
	a = m.M
	C = 0
	y = b
k:
	be = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if be == 0 {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fL {
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fM
	if fM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(y)+76))
	if bf == 0 {
		ax = C
		ay = y
		goto i
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fN {
		ax = C
		ay = y
		goto i
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fO
	if fO != 0 {
		ax = C
		ay = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	ax = C
	ay = y
	goto i
J:
	ca = (2 - l2) & 3
	if ca == 0 {
		bp = l2
		goto aF
	}
	bn = l2
	bo = b + 72 + l2<<2
	cb = ca
aG:
	f5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if f5 == 0 {
		aw = bn
		goto d
	}
	cc = bn + 1
	cd = cb + -1
	if cd != 0 {
		bn = cc
		bo = bo + 4
		cb = cd
		goto aG
	}
	bp = cc
aF:
	if uint32(l2+1) < 3 {
		goto j
	}
	U = bp
	V = b + 72 + bp<<2
aH:
	f6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f6 == 0 {
		aw = U
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if f7 != 0 {
		goto aI
	}
	aw = U + 1
	goto d
az:
	f3 = m.G1
	f4 = Fn8903(m, l3, b5, b+80, b+72, l2, az, f3+83731)
	a = m.M
	if f4 < 0 {
		goto g
	}
	goto J
H:
	if l2 != 2 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b8 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b9 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	goto j
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b7 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b7 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	fY = m.G1
	fZ = Fn8903(m, l3, b5, b+80, b+72, l2, az, fY+83731)
	a = m.M
	if fZ < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	goto I
aI:
	f8 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if f8 == 0 {
		goto aC
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if f9 == 0 {
		goto aD
	}
	ce = U + 4
	if ce != 2 {
		U = ce
		V = V + 16
		goto aH
	}
	goto j
aE:
	cg = 0
	ch = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[85])))
	gb = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[86])))
	gc = m.Env.PyDict_SetItem(m, e, ga, gb)
	a = m.M
	if cg <= gc {
		goto aN
	}
	ci = 0
	dJ = e
	dK = ci
	dL = cg
	dM = 1102
	dN = ci
aO:
	dO = 0
	dP = dJ
	dQ = dK
	dR = dO
	dS = dO
	dT = dL
	dU = dM
	dV = dN
aP:
	B = dP
	K = dQ
	L = dR
	N = dS
	O = dT
	P = dU
	Q = dV
	R = 0
e:
	fl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fl {
		goto K
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fm
	if fm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if K == 0 {
		S = L
		T = N
		ba = O
		bb = P
		bc = Q
		bd = R
		goto v
	}
	al = K
	am = L
	an = N
	ao = O
	ap = P
	aq = Q
	ar = R
L:
	fn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fn {
		S = am
		T = an
		ba = ao
		bb = ap
		bc = aq
		bd = ar
		goto v
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fo
	if fo != 0 {
		S = am
		T = an
		ba = ao
		bb = ap
		bc = aq
		bd = ar
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	S = am
	T = an
	ba = ao
	bb = ap
	bc = aq
	bd = ar
v:
	if T == 0 {
		goto w
	}
	fp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fp {
		goto w
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fq
	if fq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if S == 0 {
		goto x
	}
	fr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fr {
		goto x
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fs
	if fs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	bX = bd
	bY = b
	bZ = bc
	b0 = ba
	ft = bb
aQ:
	fu = m.G1
	Fn8765(m, fu+83691, ft, fu+3787)
	a = m.M
	if b0 == 0 {
		goto aR
	}
	fv = bY
	b1 = b0
	fw = bZ
	fx = bX
aS:
	ig = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = ig
	fy = 0
	fz = fv
	b3 = b1
	fA = fw
	fB = fx
aT:
	if 1073741823 < b2 {
		goto M
	}
	fC = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fC
	if fC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
M:
	fD = fy
	fE = fz
	fF = fA
	fG = fB
aU:
	as = fG
	at = fD
	au = fE
	av = fF
aV:
	if as == 0 {
		goto y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fH {
		goto y
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fI
	if fI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
y:
	if av == 0 {
		C = at
		y = au
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fJ {
		C = at
		y = au
		goto k
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fK
	if fK != 0 {
		C = at
		y = au
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	C = at
	y = au
	goto k
l:
	fk = 0
	B = a5
	K = a6
	L = fk
	N = fk
	O = e
	P = a7
	Q = a8
	R = a9
	goto e
N:
	a5 = fh
	a6 = 0
	a7 = fi
	a8 = fj
	a9 = c
	goto l
m:
	fh = a2
	fi = a3
	fj = a4
	goto N
z:
	a5 = bT
	a6 = bU
	a7 = bV
	a8 = bW
	a9 = c
	goto l
O:
	fg = 0
	B = fc
	K = fg
	L = fg
	N = fd
	O = e
	P = fe
	Q = ff
	R = c
	goto e
n:
	B = g
	K = aY
	L = 0
	N = aZ
	O = e
	P = a0
	Q = a1
	R = c
	goto e
P:
	bS = 0
	fa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fa {
		aY = j
		aZ = aV
		a0 = aX
		a1 = bS
		goto n
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fb
	if fb != 0 {
		aY = j
		aZ = aV
		a0 = aX
		a1 = bS
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aY = j
	aZ = aV
	a0 = aX
	a1 = bS
	goto n
Q:
	aV = e8
	aW = aG
	aX = e9
	goto P
R:
	e7 = 0
	B = e3
	K = e4
	L = e7
	N = e5
	O = e
	P = e6
	Q = e7
	R = c
	goto e
a:
	e2 = m.G1
	Fn8765(m, e2+83691, l, e2+3787)
	a = m.M
	fv = b
	b1 = e
	fw = n
	fx = o
	goto aS
aW:
	l = 1117
	n = eH
	o = c
	goto a
c:
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
aX:
	h5 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[87])))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if eN == 0 {
		goto aY
	}
	h7 = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, d, eM)
	a = m.M
	z = h7
aZ:
	eO = 1124
	eP = 0
	if z != 0 {
		goto a0
	}
	a5 = d
	a6 = eP
	a7 = eO
	a8 = w
	a9 = x
	goto l
S:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	w = eJ
	x = eK
	goto c
a1:
	eH = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[88])))
	h3 = m.G18
	h4 = m.Env.PyDict_SetItem(m, e, h2, h3)
	a = m.M
	if h4 < eH {
		goto aW
	}
	w = 0
	x = c
	goto c
a2:
	eF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eF <= 1073741823 {
		goto a3
	}
	w = 0
	x = c
	goto c
T:
	al = eA
	am = eB
	an = eC
	ao = e
	ap = eD
	aq = 0
	ar = eE
	goto L
o:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = m.G26
	hn = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[89])))
	if dW != hm {
		goto a4
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bL&1 == 0 {
		goto a5
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		i = Z
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dX + 1
	i = Z
U:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hx = m.G16
	hy = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[90])))
	if d2 == hx {
		goto a6
	}
	hz = m.G35
	if d2 != hz {
		goto a7
	}
a6:
	hA = Fn8924(m, h, d3)
	a = m.M
	I = hA
a8:
	aS = 1110
	ab = 0
	if I == ab {
		a2 = i
		a3 = aS
		a4 = ab
		goto m
	}
	d4 = m.Env.PyObject_Size(m, I)
	a = m.M
	if d4 == -1 {
		bT = i
		bU = I
		bV = aS
		bW = ab
		goto z
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d5 {
		goto V
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	r = m.Env.PyLong_FromSsize_t(m, d4)
	a = m.M
	if r == 0 {
		a2 = i
		a3 = aS
		a4 = ab
		goto m
	}
	hC = m.G5
	if r != hC {
		goto a9
	}
	hD = m.G5
	if i != hD {
		goto W
	}
	A = 1
b:
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto Y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if A == 0 {
		goto a1
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = el + 1
ba:
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hN = m.G16
	hO = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[90])))
	if em == hN {
		goto bb
	}
	hP = m.G35
	if em != hP {
		goto bc
	}
bb:
	hQ = Fn8924(m, h, en)
	a = m.M
	v = hQ
bd:
	eo = 1112
	if v != 0 {
		goto be
	}
	fh = d
	fi = eo
	fj = ab
	goto N
p:
	dP = aO
	dQ = f
	dR = aP
	dS = 0
	dT = e
	dU = aQ
	dV = aR
	goto aP
aN:
	bq = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[91])))
	cj = m.Env.PySequence_Contains(m, h, ge)
	a = m.M
	if !(bq <= cj) {
		l = 1103
		n = bq
		o = 0
		goto a
	}
	if cj != 1 {
		goto bf
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gf = m.G16
	gg = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[91])))
	if ck == gf {
		goto bg
	}
	gh = m.G35
	if ck != gh {
		goto bh
	}
bg:
	gi = Fn8924(m, h, cl)
	a = m.M
	c = gi
bi:
	if c != 0 {
		goto bj
	}
	l = 1104
	n = bq
	o = 0
	goto a
bf:
	cY = 0
	f = m.Env.PyList_New(m, cY)
	a = m.M
	if f != 0 {
		goto bk
	}
	l = 1119
	n = cY
	o = 0
	goto a
bh:
	gj = m.Env.PyObject_GetItem(m, h, cl)
	a = m.M
	c = gj
	goto bi
bj:
	br = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[92])))
	cm = Fn9001(m, c, gl)
	a = m.M
	if !(br <= cm) {
		l = 1105
		n = br
		o = c
		goto a
	}
	if cm == 0 {
		goto o
	}
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[93])))
	gp = m.Env.PyDict_SetItem(m, e, gn, c)
	a = m.M
	if !(0 <= gp) {
		l = 1106
		n = 0
		o = c
		goto a
	}
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		l = 1107
		n = 0
		o = c
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gq = m.G16
	gr = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[90])))
	if cn == gq {
		goto bl
	}
	gs = m.G35
	if cn != gs {
		goto bm
	}
bl:
	gt = Fn8924(m, h, co)
	a = m.M
	u = gt
bn:
	W = 1108
	D = 0
	if u == D {
		a2 = g
		a3 = W
		a4 = D
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if bs == 0 {
		goto Z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if gv == 0 {
		goto Z
	}
	cq = m.G5
	ae = m.Env.PySlice_New(m, cq, c, cq)
	a = m.M
	if ae == 0 {
		bT = g
		bU = u
		bV = W
		bW = D
		goto z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	q = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, u, ae)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	if q == 0 {
		bT = g
		bU = u
		bV = W
		bW = D
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto ab
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gx = m.G14
	if cv == gx {
		goto bo
	}
	gy = m.G13
	if cv != gy {
		goto bp
	}
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if cw <= 1073741823 {
		goto bq
	}
	j = q
	aF = 0
	af = 0
A:
	E = aF
	s = 0
br:
	if af != 0 {
		goto bs
	}
	gB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gC = m.G14
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gB != gC {
		goto bt
	}
	if cB <= E {
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(gD+E<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cC < 1073741824 {
		bw = bu
		cE = cC
		goto ac
	}
	bx = bu
ad:
	cQ = E + 1
	aG = bx
bu:
	if s == 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	F = m.Env.PyObject_VectorcallMethod(m, gL, b+80, int32(-2147483646), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto ae
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	if F != 0 {
		goto bw
	}
	e8 = 0
	e9 = 1108
	goto Q
bm:
	gu = m.Env.PyObject_GetItem(m, h, co)
	a = m.M
	u = gu
	goto bn
Z:
	gO = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gO
	gP = m.G1
	gQ = m.G15
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+65850, b)
	a = m.M
	a5 = g
	a6 = u
	a7 = W
	a8 = D
	a9 = c
	goto l
af:
	if 1073741823 < bt {
		j = aC
		aF = aD
		af = aE
		goto A
	}
	cA = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		j = aC
		aF = aD
		af = aE
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = aC
	aF = aD
	af = aE
	goto A
bp:
	aB = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aB != 0 {
		goto bx
	}
	fc = g
	fd = q
	fe = W
	ff = D
	goto O
bq:
	cx = cw + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	cy = 0
	aC = q
	aD = cy
	bt = cx
	aE = cy
	goto af
bx:
	gz = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gz)+112))
	if cz == 0 {
		aY = aB
		aZ = q
		a0 = W
		a1 = D
		goto n
	}
	gA = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = aB
	aD = -1
	bt = gA
	aE = cz
	goto af
by:
	e8 = F
	e9 = 1107
	goto Q
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto o
bA:
	cM = 1108
	cN = 0
	if s != 0 {
		aV = cN
		aW = s
		aX = cM
		goto P
	}
	e3 = g
	e4 = j
	e5 = cN
	e6 = cM
	goto R
q:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto ag
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if s == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cL = 0
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[95])))
	gJ = m.Env.PyDict_SetItem(m, e, gI, g)
	a = m.M
	if cL <= gJ {
		goto bz
	}
	a2 = g
	a3 = 1107
	a4 = cL
	goto m
bs:
	cF = m.T0[af].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cF != 0 {
		cQ = E
		aG = cF
		goto bu
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto q
	}
	gE = m.G25
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = Fn8789(m, cG, gF)
	a = m.M
	if gG == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ac:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cE + 1
	bx = bw
	goto ad
bt:
	if cB <= E {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j+16+E<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cD {
		bx = bv
		goto ad
	}
	bw = bv
	cE = cD
	goto ac
bw:
	gM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gM <= by {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = by + 1
	gN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gN+by<<2))) = F
	aH = 0
D:
	if aH == 0 {
		E = cQ
		s = aG
		goto br
	}
	goto by
bB:
	bz = m.Env.PyList_Append(m, g, F)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		aH = bz
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		aH = bz
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aH = bz
	goto D
bk:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gT = m.G16
	gU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[90])))
	if cZ == gT {
		goto bC
	}
	gV = m.G35
	if cZ != gV {
		goto bD
	}
bC:
	gW = Fn8924(m, h, c0)
	a = m.M
	p = gW
bE:
	if p != 0 {
		goto bF
	}
	c5 = 0
bG:
	eA = f
	eB = c5
	eC = 0
	eD = 1119
	eE = 0
	goto T
bD:
	gX = m.Env.PyObject_GetItem(m, h, c0)
	a = m.M
	p = gX
	goto bE
r:
	G = aM
	t = 0
bH:
	if ag != 0 {
		goto bI
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g3 = m.G14
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g2 != g3 {
		goto bJ
	}
	if c8 <= G {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(g4+G<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c9 < 1073741824 {
		bD = bB
		db = c9
		goto ah
	}
	bE = bB
ai:
	dz = G + 1
	ah = bE
bK:
	if t == 0 {
		goto E
	}
	dA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dB
	if dB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dC + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	H = m.Env.PyObject_VectorcallMethod(m, hj, b+80, int32(-2147483646), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if H != 0 {
		goto bM
	}
	ai = 0
	aj = ah
ak:
	bJ = 1119
	bK = 0
	dH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dH {
		aO = k
		aP = ai
		aQ = bJ
		aR = bK
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dI
	if dI != 0 {
		aO = k
		aP = ai
		aQ = bJ
		aR = bK
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aO = k
	aP = ai
	aQ = bJ
	aR = bK
	goto p
al:
	if 1073741823 < bA {
		k = aJ
		aM = aK
		ag = aL
		goto r
	}
	c7 = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		k = aJ
		aM = aK
		ag = aL
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = aJ
	aM = aK
	ag = aL
	goto r
bN:
	g0 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(g0)+112))
	if c6 != 0 {
		goto bO
	}
	aO = aI
	aP = p
	aQ = 1119
	aR = 0
	goto p
bF:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gY = m.G14
	if c1 == gY {
		goto bP
	}
	gZ = m.G13
	if c1 != gZ {
		goto bQ
	}
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c2 <= 1073741823 {
		goto bR
	}
	k = p
	aM = 0
	ag = 0
	goto r
bQ:
	aI = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aI != 0 {
		goto bN
	}
	c5 = p
	goto bG
bR:
	c3 = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	c4 = 0
	aJ = p
	aK = c4
	bA = c3
	aL = c4
	goto al
bO:
	g1 = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = aI
	aK = -1
	bA = g1
	aL = c6
	goto al
bS:
	ai = H
	aj = ah
	goto ak
am:
	X = m.Env.PyLong_FromSsize_t(m, dk)
	a = m.M
	if X != 0 {
		goto bT
	}
	bX = bF
	bY = b
	bZ = f
	b0 = e
	ft = 1122
	goto aQ
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dj != -1 {
		dk = dj
		goto am
	}
	l = 1122
	n = f
	o = bG
	goto a
bV:
	di = 0
	if t == di {
		goto bW
	}
	ai = 0
	aj = t
	goto ak
s:
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	if t == 0 {
		goto F
	}
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto F
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	bF = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g8 == bF {
		dk = bF
		goto am
	}
	bG = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[95])))
	hb = m.Env.PyDict_SetItem(m, e, ha, f)
	a = m.M
	if bG <= hb {
		goto bU
	}
	l = 1121
	n = f
	o = bG
	goto a
bI:
	dc = m.T0[ag].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if dc != 0 {
		dz = G
		ah = dc
		goto bK
	}
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto s
	}
	g5 = m.G25
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = Fn8789(m, dd, g6)
	a = m.M
	if g7 == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
ah:
	*(*int32)(unsafe.Add(a, uint32(bD))) = db + 1
	bE = bD
	goto ai
bJ:
	if c8 <= G {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k+16+G<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < da {
		bE = bC
		goto ai
	}
	bD = bC
	db = da
	goto ah
bW:
	dJ = k
	dK = f
	dL = e
	dM = 1119
	dN = di
	goto aO
bT:
	dl = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[93])))
	he = m.Env.PyDict_SetItem(m, e, hd, X)
	a = m.M
	if dl <= he {
		goto bX
	}
	dv = X
	dw = 1122
	dx = dl
bY:
	dy = 0
	al = dv
	am = dy
	an = dy
	ao = e
	ap = dw
	aq = f
	ar = dx
	goto L
bX:
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	do = 0
	dp = 1123
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dq == -1 {
		l = dp
		n = f
		o = do
		goto a
	}
	Y = m.Env.PyLong_FromSsize_t(m, dq)
	a = m.M
	if Y == 0 {
		l = dp
		n = f
		o = do
		goto a
	}
	dr = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[96])))
	hh = m.Env.PyDict_SetItem(m, e, hg, Y)
	a = m.M
	if !(dr <= hh) {
		dv = Y
		dw = 1123
		dx = dr
		goto bY
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	if !(ds <= 1073741823) {
		w = f
		x = 0
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dt
	du = 0
	if dt != 0 {
		w = f
		x = du
		goto c
	}
	eI = Y
	eJ = f
	eK = du
	goto S
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hk <= bH {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bH + 1
	hl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(hl+bH<<2))) = H
	aN = 0
G:
	if aN == 0 {
		G = dz
		t = ah
		goto bH
	}
	goto bS
bZ:
	bI = m.Env.PyList_Append(m, f, H)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dF {
		aN = bI
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dG
	if dG != 0 {
		aN = bI
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aN = bI
	goto G
f:
	if aa != 0 {
		i = aa
		goto U
	}
	l = 1110
	n = br
	o = c
	goto a
b0:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dY != 0 {
		goto b1
	}
	d1 = d0
b2:
	hw = m.Env.PyLong_FromLong(m, d1+1)
	a = m.M
	aa = hw
	goto f
a4:
	ht = m.G10
	if dW != ht {
		goto b3
	}
	in = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hu = m.Env.PyFloat_FromDouble(m, base.F64_add(in, float64(1)))
	a = m.M
	aa = hu
	goto f
a5:
	dY = bL & 2
	dZ = int32(uint32(bL) >> 3)
	if dZ == 1 {
		goto b0
	}
	if dZ != 2 {
		goto b4
	}
	il = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	im = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fU = il<<30 | im
	if dY != 0 {
		goto b5
	}
	fV = fU
b6:
	ho = m.Env.PyLong_FromLongLong(m, fV+1)
	a = m.M
	aa = ho
	goto f
b4:
	hp = m.G26
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+48))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	aa = hs
	goto f
b5:
	fV = 0 - fU
	goto b6
b3:
	hv = m.Env.PyNumber_Add(m, c, Z)
	a = m.M
	aa = hv
	goto f
b1:
	d1 = 0 - d0
	goto b2
a7:
	hB = m.Env.PyObject_GetItem(m, h, d3)
	a = m.M
	I = hB
	goto a8
b7:
	hL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	A = base.B2i32(hL-hM == 0)
	goto b
ap:
	eg = 0
	if bQ < eg {
		e3 = i
		e4 = r
		e5 = eg
		e6 = aS
		goto R
	}
	A = bQ
	goto b
W:
	hJ = m.Env.PyObject_RichCompare(m, i, r, int32(2))
	a = m.M
	hK = Fn8919(m, hJ)
	a = m.M
	bQ = hK
	goto ap
a9:
	if i == r {
		A = 1
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hE = m.G10
	if d7 == hE {
		hF = Fn8912(m, i, r)
		a = m.M
		bQ = hF
		goto ap
	}
	hG = m.G26
	if d7 != hG {
		goto W
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aT != bM {
		goto b8
	}
	ak = int32(uint32(aT) >> 3)
b9:
	if ak == 0 {
		A = 1
		goto b
	}
	if ak == 1 {
		goto b7
	}
	ed = ak<<2 + 8
	bN = ak
	bO = i + ed
	bP = r + ed
ca:
	hH = *(*int32)(unsafe.Add(a, uint32(bO)))
	hI = *(*int32)(unsafe.Add(a, uint32(bP)))
	ee = hH - hI
	if uint32(bN) < 2 {
		goto cb
	}
	ef = -4
	if ee == 0 {
		bN = bN + -1
		bO = bO + ef
		bP = bP + ef
		goto ca
	}
cb:
	A = base.B2i32(ee == 0)
	goto b
b8:
	d8 = 3
	d9 = aT & d8
	if d9 != bM&d8 {
		A = 0
		goto b
	}
	ea = 0
	eb = 3
	ec = int32(uint32(aT) >> (uint(eb) % 32))
	if base.B2i32(ec-int32(uint32(bM)>>(uint(eb)%32)) != ea)&base.B2i32(d9 != 1) != 0 {
		A = ea
		goto b
	}
	ak = ec
	goto b9
bc:
	hR = m.Env.PyObject_GetItem(m, h, en)
	a = m.M
	v = hR
	goto bd
be:
	ep = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+52))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+56))
	if er == 0 {
		goto aq
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto aq
	}
	hS = m.T0[es].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	J = hS
ar:
	if J != 0 {
		goto cc
	}
	fc = d
	fd = v
	fe = eo
	ff = ab
	goto O
aq:
	if eq == 0 {
		goto cd
	}
	hT = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	if hT != 0 {
		hU = Fn8769(m, v, c)
		a = m.M
		J = hU
		goto ar
	}
cd:
	hV = Fn8770(m, v, c)
	a = m.M
	J = hV
	goto ar
cc:
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto as
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, hX, b+80, int32(-2147483646), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ev {
		goto at
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ew
	if ew != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	ex = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ex {
		goto au
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ey
	if ey != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	if ac == 0 {
		l = 1112
		n = 0
		o = c
		goto a
	}
	ez = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[88])))
	h0 = m.Env.PyDict_SetItem(m, e, hZ, ac)
	a = m.M
	if ez <= h0 {
		goto a2
	}
	eA = ac
	eB = ez
	eC = 0
	eD = 1112
	eE = c
	goto T
a3:
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eG
	bR = 0
	if eG == bR {
		eI = ac
		eJ = bR
		eK = c
		goto S
	}
	w = bR
	x = c
	goto c
aY:
	h8 = m.Env.PyObject_GetAttr(m, d, eM)
	a = m.M
	z = h8
	goto aZ
a0:
	h9 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[86])))
	ia = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if eR == 0 {
		goto ce
	}
	ib = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, z, eQ)
	a = m.M
	ad = ib
cf:
	if ad != 0 {
		goto cg
	}
	B = d
	K = eP
	L = z
	N = 0
	O = e
	P = eO
	Q = w
	R = x
	goto e
ce:
	ic = m.Env.PyObject_GetAttr(m, z, eQ)
	a = m.M
	ad = ic
	goto cf
cg:
	eS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aU = m.Env.PyObject_VectorcallMethod(m, ie, b+80, int32(-2147483644), int32(0))
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	eW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eW {
		goto ax
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eX
	if eX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ax:
	if aU == 0 {
		l = 1124
		n = w
		o = x
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto ay
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ay:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(e0 <= 1073741823) {
		fD = e
		fE = b
		fF = w
		fG = x
		goto aU
	}
	e1 = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e1
	b2 = e1
	fy = e
	fz = b
	b3 = e
	fA = w
	fB = x
	goto aT
aR:
	as = bX
	at = 0
	au = bY
	av = bZ
	goto aV
}
func Fn9780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dK, b, be, ap, bf, aM, bg, aN, bh, aO, bi, dL, dM, aP, bj int32
	var aQ, bk, aR, bl, aq, dN, dO, dP, dQ, dR, bm, bn, aS, aT, dS, aU int32
	var aV, y, z, dT, dU, dV, dW, bo, bp, h, bq, ar, dX, aW, dY, T int32
	var br, bs, dZ, d0, d1, bt, i, d2, bu, d3, bv, d4, d5, f, aX, bw int32
	var bx, d6, by, d7, bz, d8, d9, q, bA, ea, eb, aY, aZ, bB, bC, bD int32
	var bE, A, r, bF, bG, bH, ec, s, bI, c, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, a0, bR, bS, bT, bU, bV, ed, as, ee, g, bW, bX, ef, eg int32
	var eh, bY, j, ei, bZ, ej, b0, ek, el, e, b1, b2, b3, em, a1, en int32
	var U, b4, b5, eo, ep, eq, b6, k, er, b7, es, b8, et, eu, t, b9 int32
	var ca, ev, ew, a2, a3, cb, cc, cd, ce, u, B, cf, cg, ex, v, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, a4, cr, cs, ct, cu, cv, ey int32
	var ez, eA, cw, cx, l, eB, cy, eC, cz, eD, eE, d, cA, cB, cC, eF int32
	var a5, eG, V, cD, cE, eH, eI, eJ, cF, n, eK, cG, eL, cH, eM, eN int32
	var o, cI, cJ, cK, cL, cM, eO, eP, a6, a7, cN, cO, cP, cQ, cR, C int32
	var W, cS, D, cT, cU, cV, cW, cX, eQ, eR, a8, a9, cY, cZ, c0, c1 int32
	var w, E, c2, c3, eS, x, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, at, dg, dh, di, dj, au, av, aw, ax, ay, az, ba, F, G int32
	var H, I, J, K, dk, dl, X, Y, Z, aa, ab, dm, L, N, O, P int32
	var Q, dn, do, ac, ad, ae, af, aA, aB, aC, aD, dp, dq, ag, ah, ai int32
	var aj, ak, al, dr, ds, am, aE, dt, bb, bc, du, R, S, dv, dw, p int32
	var aF, dx, dy, aG, dz, dA, aH, dB, dC, an, aI, eT, eU, eV, aJ, dD int32
	var dE, aK, dF, dG, aL, dH, dI, dJ, ao int32
	var eW, eX int64
	_, _ = dP, eV
	bd = 0
	dK = m.G0
	b = dK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	if l3 == bd {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto b
	}
	if ap == 0 {
		goto y
	}
	bf = l1 + l2<<2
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
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 27635
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, aq+124861, b)
	a = m.M
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dF {
		goto i
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dG
	if dG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dH {
		goto j
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dI
	if dI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
j:
	dJ = m.G1
	Fn9657(m, dJ+109120, 1010, dJ+2429)
	a = m.M
	ao = 0
d:
	m.G0 = b + 96
	return ao
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dD {
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE
	if dE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 27635
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, aI+124861, b+32)
	a = m.M
	goto b
aj:
	an = z + 2
	goto a
ak:
	an = z + 3
	goto a
al:
	an = l2 + aT
	goto a
e:
	bp = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[100])))
	aW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[101])))
	dY = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aW, dY)
	a = m.M
	if T == 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		i = T
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = br + 1
	i = T
B:
	d2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[102])))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bv == 0 {
		goto an
	}
	d4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	f = d4
ao:
	if f != 0 {
		goto ap
	}
	aX = 0
	L = aX
	N = aX
	O = i
	P = aX
	Q = 1014
k:
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		ac = L
		ad = N
		ae = P
		af = Q
		goto l
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		ac = L
		ad = N
		ae = P
		af = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ac = L
	ad = N
	ae = P
	af = Q
l:
	if ad == 0 {
		ag = ac
		ah = ae
		ai = af
		goto m
	}
	aA = ac
	aB = ad
	aC = ae
	aD = af
aq:
	dp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dp {
		ag = aA
		ah = aC
		ai = aD
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dq
	if dq != 0 {
		ag = aA
		ah = aC
		ai = aD
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ag = aA
	ah = aC
	ai = aD
m:
	if ag == 0 {
		am = ah
		aE = ai
		goto n
	}
	aj = ag
	ak = ah
	al = ai
C:
	dr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dr {
		am = ak
		aE = al
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ds
	if ds != 0 {
		am = ak
		aE = al
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	am = ak
	aE = al
n:
	dt = m.G1
	Fn9657(m, dt+109120, aE, dt+2429)
	a = m.M
	bb = 0
	if am == bb {
		p = bb
		goto f
	}
	R = am
	S = bb
o:
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		p = S
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = S
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		ao = p
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dB {
		ao = p
		goto d
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dC
	if dC != 0 {
		ao = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ao = p
	goto d
D:
	bm = 3
	bn = l2 & bm
	if bn == bm {
		aV = l2
		goto ar
	}
	aS = b + 64 + l2<<2
	aT = 0
as:
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dS == 0 {
		goto al
	}
	aU = aT + 1
	if bn^aU != 3 {
		aS = aS + 4
		aT = aU
		goto as
	}
	aV = l2 + aU
ar:
	if uint32(l2) < 3 {
		goto e
	}
	y = b + 64 + aV<<2
	z = aV
at:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if dT == 0 {
		an = z
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dU != 0 {
		goto au
	}
	an = z + 1
	goto a
ag:
	dQ = m.G1
	dR = Fn9762(m, l3, bf, b+80, b+64, l2, ap, dQ+109833)
	a = m.M
	if dR < 0 {
		goto b
	}
	goto D
y:
	if l2 != 3 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	goto e
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	dL = m.G1
	dM = Fn9762(m, l3, bf, b+80, b+64, l2, ap, dL+109833)
	a = m.M
	if dM < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto D
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto z
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto A
au:
	dV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dV == 0 {
		goto aj
	}
	dW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dW == 0 {
		goto ak
	}
	bo = z + 4
	if bo != 3 {
		y = y + 16
		z = bo
		goto at
	}
	goto e
r:
	du = m.G1
	Fn9657(m, du+109120, bc, du+2429)
	a = m.M
	R = c
	S = 0
	goto o
E:
	bc = 1017
	goto r
F:
	dm = 0
	L = dm
	N = dm
	O = e
	P = c
	Q = 1018
	goto k
g:
	if Z == 0 {
		ac = X
		ad = Y
		ae = aa
		af = ab
		goto l
	}
	L = X
	N = Y
	O = Z
	P = aa
	Q = ab
	goto k
h:
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dk {
		X = F
		Y = G
		Z = H
		aa = J
		ab = K
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dl
	if dl != 0 {
		X = F
		Y = G
		Z = H
		aa = J
		ab = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	X = F
	Y = G
	Z = H
	aa = J
	ab = K
	goto g
G:
	ba = 0
	F = ba
	G = ba
	H = ba
	I = d
	J = c
	K = 1022
	goto h
s:
	if ax == 0 {
		X = au
		Y = av
		Z = aw
		aa = ay
		ab = az
		goto g
	}
	F = au
	G = av
	H = aw
	I = ax
	J = ay
	K = az
	goto h
t:
	eB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[103])))
	eC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cz == 0 {
		goto aB
	}
	eD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, l, cy)
	a = m.M
	d = eD
aC:
	if d != 0 {
		goto aD
	}
	aj = l
	ak = c
	al = 1021
	goto C
H:
	cx = m.G1
	Fn9657(m, cx+109120, 1014, cx+2429)
	a = m.M
	p = 0
	goto f
am:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aE
	}
	dZ = m.G22
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bs, d0)
	a = m.M
	if d1 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bt = Fn9660(m, aW)
	a = m.M
	if bt == 0 {
		goto H
	}
	i = bt
	goto B
an:
	d5 = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	f = d5
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d6 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[104])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bz == 0 {
		goto aF
	}
	d8 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ar, by)
	a = m.M
	q = d8
aG:
	if q != 0 {
		goto aH
	}
	bA = 0
	aA = bA
	aB = f
	aC = bA
	aD = 1014
	goto aq
aF:
	d9 = m.Env.PyObject_GetAttr(m, ar, by)
	a = m.M
	q = d9
	goto aG
aH:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G12
	if ea == eb {
		goto aI
	}
	A = f
	r = 0
	bF = b + 84
	bG = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	s = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[106])))
	if s == 0 {
		bR = A
		bS = q
		bT = r
		goto aK
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bI + 1
aL:
	c = m.Env.PyObject_Vectorcall(m, A, bF, bG, s)
	a = m.M
	if r == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if c != 0 {
		goto aM
	}
	a0 = 0
	bR = a0
	bS = a0
	bT = a0
aK:
	bU = 0
	au = bU
	av = bR
	aw = bS
	ax = bT
	ay = bU
	az = 1014
	goto s
aI:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aN:
	bC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bC {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bC + 1
aO:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	A = aY
	r = aZ
	bF = b + 80
	bG = 2
	goto aJ
aM:
	bV = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[100])))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[101])))
	ee = *(*int32)(unsafe.Add(a, uint32(as)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ed, as, ee)
	a = m.M
	if ar != bq {
		goto aP
	}
	if g == 0 {
		goto aQ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		j = g
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bW + 1
	j = g
N:
	ei = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[107])))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if b0 == 0 {
		goto aR
	}
	ek = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	e = ek
aS:
	if e != 0 {
		goto aT
	}
	aj = j
	ak = c
	al = 1017
	goto C
aP:
	if g == 0 {
		goto aU
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		l = g
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
	l = g
	goto t
aQ:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aV
	}
	ef = m.G22
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bX, eg)
	a = m.M
	if eh == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bY = Fn9660(m, as)
	a = m.M
	if bY == 0 {
		goto E
	}
	j = bY
	goto N
aR:
	el = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	e = el
	goto aS
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	b3 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[100])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[108])))
	en = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, em, a1, en)
	a = m.M
	if U == 0 {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		k = U
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	k = U
P:
	er = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[109])))
	es = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b8 == 0 {
		goto aX
	}
	et = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, k, b7)
	a = m.M
	t = et
aY:
	if t != 0 {
		goto aZ
	}
	L = k
	N = 0
	O = e
	P = c
	Q = 1018
	goto k
aW:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a0
	}
	eo = m.G22
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b5, ep)
	a = m.M
	if eq == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b6 = Fn9660(m, a1)
	a = m.M
	if b6 == 0 {
		goto F
	}
	k = b6
	goto P
aX:
	eu = m.Env.PyObject_GetAttr(m, k, b7)
	a = m.M
	t = eu
	goto aY
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = m.G12
	if ev == ew {
		goto a1
	}
	u = 0
	B = e
	cf = b + 84
	cg = -2147483648
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	ex = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[110])))
	if v == 0 {
		cr = u
		cs = B
		ct = t
		goto a3
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
a4:
	ci = m.Env.PyObject_Vectorcall(m, B, cf, cg, v)
	a = m.M
	if u == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto R
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if ci != 0 {
		R = c
		S = ci
		goto o
	}
	a4 = 0
	cr = a4
	cs = a4
	ct = a4
a3:
	au = 0
	av = cr
	aw = cs
	ax = ct
	ay = c
	az = 1017
	goto s
a1:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cb + 1
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cc {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cc + 1
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	u = a3
	B = a2
	cf = b + 80
	cg = 1
	goto a2
aU:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto V
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cv, ez)
	a = m.M
	if eA != 0 {
		goto a7
	}
	bc = 1021
	goto r
V:
	cw = Fn9660(m, as)
	a = m.M
	if cw != 0 {
		l = cw
		goto t
	}
	bc = 1021
	goto r
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aB:
	eE = m.Env.PyObject_GetAttr(m, l, cy)
	a = m.M
	d = eE
	goto aC
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cC = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[100])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[108])))
	eG = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eF, a5, eG)
	a = m.M
	if V == 0 {
		goto a8
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		n = V
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cD + 1
	n = V
X:
	eK = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[109])))
	eL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cH == 0 {
		goto a9
	}
	eM = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, n, cG)
	a = m.M
	o = eM
ba:
	cI = 1022
	if o != 0 {
		goto bb
	}
	cJ = 0
	F = n
	G = cJ
	H = cJ
	I = d
	J = c
	K = cI
	goto h
a8:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bc
	}
	eH = m.G22
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cE, eI)
	a = m.M
	if eJ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cF = Fn9660(m, a5)
	a = m.M
	if cF == 0 {
		goto G
	}
	n = cF
	goto X
a9:
	eN = m.Env.PyObject_GetAttr(m, n, cG)
	a = m.M
	o = eN
	goto ba
bb:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto Y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cM + 1
bd:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eP = m.G12
	if eO == eP {
		goto be
	}
	cR = b + 84
	C = 0
	W = h
	cS = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = Fn9643(m, W, cR, cS)
	a = m.M
	if C == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto Z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if D != 0 {
		goto bg
	}
	cX = 0
	F = cX
	G = o
	H = cX
	I = d
	J = c
	K = cI
	goto h
be:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cN + 1
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cR = b + 80
	C = a7
	W = a6
	cS = 2
	goto bf
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G12
	if eQ == eR {
		goto bj
	}
	w = 0
	E = d
	c2 = b + 80 | 4
	c3 = -2147483648
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	eS = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[111])))
	if x == 0 {
		dg = D
		dh = o
		di = w
		dj = E
		goto bl
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c4 + 1
bm:
	c5 = m.Env.PyObject_Vectorcall(m, E, c2, c3, x)
	a = m.M
	if w == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto ad
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if c5 != 0 {
		R = c
		S = c5
		goto o
	}
	at = 0
	dg = at
	dh = at
	di = at
	dj = at
bl:
	au = dg
	av = dh
	aw = di
	ax = dj
	ay = c
	az = 1021
	goto s
bj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cZ + 1
bo:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	w = a9
	E = a8
	c2 = b + 80
	c3 = 1
	goto bk
}
func Fn10872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eE, b, br, eF, an, bs, aO, bt, aP, bu, eG, eH, aQ, bv, aR, bw int32
	var ao, eI, eJ, eK, eL, eM, bx, aS, aT, by, eN, bz, bA, aU, J, K int32
	var eO, eP, eQ, eR, bB, t, i, aV, eS, bC, eT, eU, eV, eW, R, aW int32
	var bD, bE, eX, bF, eY, eZ, e0, e1, e2, bG, e3, bH, e4, S, bI, e5 int32
	var bJ, bK, e6, aX, e7, T, bL, bM, e8, e9, fa, bN, aY, bO, bP, bQ int32
	var bR, C, fb, bS, fc, bT, fd, fe, U, bU, bV, V, bW, bX, bY, bZ int32
	var b0, ff, fg, fh, fi, fj, b1, fk, fl, n, b2, fm, fn, b3, b4, aZ int32
	var fo, a0, ap, b5, aq, b6, fp, a1, b7, fq, fr, c, b8, b9, ca, fs int32
	var ft, fu, fv, fw, W, fx, fy, o, fz, fA, a2, cb, cc, a3, fB, k int32
	var a4, cd, ce, fC, fD, cf, a5, cg, ch, ci, cj, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, X, fM, ar, a6, ck, d, fN, fO, cl, fP, cm, cn, co int32
	var fQ, cp, cq, fR, fS, cr, fT, cs, ct, fU, fV, cu, cv, fW, cw, fX int32
	var cx, fY, cy, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cz, f8, f9, p int32
	var cA, cB, u, a7, j, cC, ga, cD, a8, gb, gc, gd, ge, Y, a9, cE int32
	var cF, gf, cG, gg, gh, gi, gj, gk, cH, gl, cI, gm, Z, cJ, gn, cK int32
	var aa, cL, cM, cN, as, cO, gp, gq, cP, gr, gs, cQ, cR, cS, q, ba int32
	var ab, gt, bb, D, gu, cT, bc, cU, bd, cV, gv, be, v, w, cW, gw int32
	var bf, gx, at, cX, cY, gy, gz, gA, cZ, c0, gB, bg, gC, ac, c1, c2 int32
	var gD, gE, gF, c3, s, gG, gH, au, E, c4, c5, c6, c7, gI, c8, bh int32
	var gJ, c9, F, ad, ae, da, db, dc, gK, dd, de, df, dg, dh, di, af int32
	var G, gL, gM, av, bi, dj, dk, dl, dm, L, dn, ag, do, N, dp, dq int32
	var dr, ds, dt, du, dv, dw, aw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var ax, dG, dH, ay, dI, dJ, dK, az, dL, dM, dN, aA, dO, dP, dQ, dR int32
	var gN, aB, H, x, gO, dS, gP, gQ, gR, gS, gT, bj, dT, dU, bk, gU int32
	var dV, bl, dW, gV, gW, bm, dX, dY, gX, gY, ah, ai, dZ, d0, bn, bo int32
	var d1, d2, I, y, aC, aD, d3, aj, d4, d5, d6, d7, aE, d8, d9, r int32
	var ea, aF, eb, ec, ed, ee, ak, ef, eg, bp, bq, eh, e, f, g, h int32
	var aG, ei, ej, ek, el, O, P, Q, aH, em, en, aI, eo, ep, eq, z int32
	var A, B, er, es, et, eu, l, aJ, ev, ew, aK, ex, ey, al, aL, gZ int32
	var g0, g1, aM, ez, eA, aN, eB, eC, eD, am int32
	var g2 int64
	var g3 float64
	_, _, _, _, _ = eK, fj, fw, f7, g1
	eE = m.G0
	b = eE - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	br = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	g2 = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g2
	if l3 == 0 {
		goto Q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto i
	}
	if an == 0 {
		goto Q
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto R
	case 2:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 62799
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 27635
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ao+124861, b+48)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	eD = m.G1
	Fn10791(m, eD+62772, 89, eD+3429)
	a = m.M
	am = 0
k:
	m.G0 = b + 144
	return am
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == 0 {
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ez {
		goto j
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eA
	if eA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 62799
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL + 27635
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, aL+124861, b+80)
	a = m.M
	goto i
at:
	al = J + 2
	goto g
au:
	al = J + 3
	goto g
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	eS = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[114])))
	if i == bC {
		goto u
	}
	eT = m.G5
	if i == eT {
		goto av
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eV = m.G27
	if eU != eV {
		goto aw
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eW != 1 {
		goto S
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = R & 32
	bD = int32(uint32(R)>>2) & 7
	if bD == 1 {
		goto ax
	}
	if bD != 2 {
		goto ay
	}
	if aW == 0 {
		goto az
	}
	if R&64 != 0 {
		goto aA
	}
	bE = 28
aB:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(i+bE))))
	S = eX
m:
	if S == 90 {
		goto u
	}
S:
	V = 0
	bW = m.Env.PyObject_Size(m, i)
	a = m.M
	if bW != -1 {
		goto aC
	}
	bX = 0
	e = bX
	f = bX
	g = V
	h = 93
a:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aG == 0 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ei {
		goto v
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	if ej != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if e == 0 {
		O = f
		P = g
		Q = h
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ek {
		O = f
		P = g
		Q = h
		goto h
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = el
	if el != 0 {
		O = f
		P = g
		Q = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	O = f
	P = g
	Q = h
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aH == 0 {
		goto w
	}
	em = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < em {
		goto w
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = en
	if en != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aI == 0 {
		goto x
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		goto x
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	if ep != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	eq = m.G1
	Fn10791(m, eq+62772, Q, eq+3429)
	a = m.M
	z = 0
	A = O
	B = P
n:
	if A == 0 {
		goto y
	}
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		goto y
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if B == 0 {
		l = z
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < et {
		l = z
		goto c
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eu
	if eu != 0 {
		l = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = z
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ == 0 {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aK == 0 {
		am = l
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ex {
		am = l
		goto k
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ey
	if ey != 0 {
		am = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	am = l
	goto k
T:
	bx = (2 - l2) & 3
	if bx == 0 {
		aU = l2
		goto aD
	}
	aS = l2
	aT = b + 120 + l2<<2
	by = bx
aE:
	eN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if eN == 0 {
		al = aS
		goto g
	}
	bz = aS + 1
	bA = by + -1
	if bA != 0 {
		aS = bz
		aT = aT + 4
		by = bA
		goto aE
	}
	aU = bz
aD:
	if uint32(l2+1) < 3 {
		goto l
	}
	J = aU
	K = b + 120 + aU<<2
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if eO == 0 {
		al = J
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eP != 0 {
		goto aG
	}
	al = J + 1
	goto g
aq:
	eL = m.G1
	eM = Fn10838(m, l3, bs, b+104, b+120, l2, an, eL+62799)
	a = m.M
	if eM < 0 {
		goto i
	}
	goto T
Q:
	if l2 != 2 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bw + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	goto l
R:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	eG = m.G1
	eH = Fn10838(m, l3, bs, b+104, b+120, l2, an, eG+62799)
	a = m.M
	if eH < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto T
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	goto R
aG:
	eQ = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if eQ == 0 {
		goto at
	}
	eR = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eR == 0 {
		goto au
	}
	bB = J + 4
	if bB != 2 {
		J = bB
		K = K + 16
		goto aF
	}
	goto l
A:
	eh = 0
	e = bp
	f = eh
	g = eh
	h = bq
	goto a
U:
	fb = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[115])))
	fc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bT == 0 {
		goto aL
	}
	fd = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, C, bS)
	a = m.M
	U = fd
aM:
	if U != 0 {
		goto aN
	}
	bp = 0
	bq = 91
	goto A
av:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		l = bP
		goto c
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	l = bR
	goto c
u:
	bK = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[116])))
	aX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[117])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aX, e7)
	a = m.M
	if T == 0 {
		goto aO
	}
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	C = T
	goto U
aw:
	bI = 0
	e5 = m.Env.PyObject_RichCompare(m, i, bC, int32(2))
	a = m.M
	bJ = Fn10870(m, e5)
	a = m.M
	if bI <= bJ {
		goto aQ
	}
	bp = bI
	bq = 90
	goto A
ay:
	if aW == 0 {
		goto aR
	}
	if R&64 != 0 {
		goto aS
	}
	bG = 28
aT:
	bH = i + bG
aU:
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	S = e4
	goto m
az:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	S = e2
	goto m
ax:
	if aW == 0 {
		goto aV
	}
	if R&64 != 0 {
		goto aW
	}
	bF = 28
aX:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(i+bF))))
	S = eY
	goto m
aA:
	bE = 20
	goto aB
aV:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	S = e0
	goto m
aW:
	bF = 20
	goto aX
aR:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bH = e3
	goto aU
aS:
	bG = 20
	goto aT
aQ:
	if bJ == 0 {
		goto S
	}
	goto u
aO:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto V
	}
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bM, e9)
	a = m.M
	if fa != 0 {
		goto aY
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	bO = bN
aZ:
	O = 0
	P = bO
	Q = 91
	goto h
V:
	aY = Fn10793(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	if aY != 0 {
		C = aY
		goto U
	}
	bO = 0
	goto aZ
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aL:
	fe = m.Env.PyObject_GetAttr(m, C, bS)
	a = m.M
	U = fe
	goto aM
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		l = U
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		l = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = U
	goto c
aC:
	if bW < 4 {
		goto a0
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+56))
	if bZ == 0 {
		goto a1
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 != 0 {
		goto a2
	}
a1:
	ff = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ff
	fg = m.G1
	fh = m.G15
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, fg+65850, b)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	b2 = b1
a3:
	O = 0
	P = b2
	Q = 93
	goto h
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+56))
	if b9 == 0 {
		goto a4
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if ca != 0 {
		goto a5
	}
a4:
	fs = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs
	ft = m.G1
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ft+65850, b+16)
	a = m.M
	e = 0
	f = c
	g = V
	h = 94
	goto a
a0:
	fp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[118])))
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b7 {
		c = a1
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b7 + 1
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[118])))
	c = fr
	goto B
a6:
	fm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fn = m.G26
	if fm != fn {
		goto a7
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b3 <= 1073741823 {
		goto a8
	}
	aq = n
C:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b6
	c = aq
	goto B
a2:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[119])))
	n = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, i, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a6
	}
	b2 = 0
	goto a3
W:
	if 1073741823 < a0 {
		aq = ap
		goto C
	}
	b5 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		aq = ap
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aq = ap
	goto C
a7:
	aZ = m.Env.PyNumber_Long(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	if aZ != 0 {
		goto a9
	}
	bp = 0
	bq = 93
	goto A
a8:
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	a0 = b4
	ap = n
	goto W
a9:
	fo = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = fo
	ap = aZ
	goto W
a5:
	W = 94
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[120])))
	o = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, i, fy)
	a = m.M
	if o == 0 {
		e = 0
		f = c
		g = V
		h = W
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fA = m.G26
	if fz != fA {
		goto ba
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		cc = a2
		goto bb
	}
	cb = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	cc = cb
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	k = o
	a4 = cc
bc:
	if 1073741823 < a4 {
		goto X
	}
	cd = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	ce = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fC = m.G26
	fD = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[121])))
	if ce != fC {
		goto bd
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a5&1 == 0 {
		goto be
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if cg <= 1073741823 {
		goto bf
	}
	d = k
D:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fN = m.G5
	if d == fN {
		goto bg
	}
	fO = m.G5
	if c == fO {
		goto E
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cl) {
		goto bh
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = fP * (1 - cl&3)
	if cm != 0 {
		goto bi
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
	p = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	if p != 0 {
		goto bj
	}
	e = d
	f = c
	g = 0
	h = W
	goto a
ba:
	a3 = m.Env.PyNumber_Long(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	if a3 == 0 {
		e = o
		f = c
		g = V
		h = W
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	k = a3
	a4 = fB
	goto bc
Y:
	if 1073741823 < a6 {
		d = ar
		goto D
	}
	ck = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		d = ar
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = ar
	goto D
o:
	if X != 0 {
		goto bk
	}
	e = 0
	f = c
	g = V
	h = W
	goto a
bd:
	fJ = m.G10
	if ce != fJ {
		goto bl
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	fK = m.Env.PyFloat_FromDouble(m, base.F64_mul(g3, float64(60)))
	a = m.M
	X = fK
	goto o
be:
	if a5&-8 != 8 {
		goto bm
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a5&2 != 0 {
		goto bn
	}
	cj = ci
bo:
	fE = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cj)*60)
	a = m.M
	X = fE
	goto o
bf:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	ar = k
	a6 = ch
	goto Y
bm:
	fF = m.G26
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+48))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	fI = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, cf, k)
	a = m.M
	X = fI
	goto o
bn:
	cj = 0 - ci
	goto bo
bl:
	fL = m.Env.PyNumber_Multiply(m, cf, k)
	a = m.M
	X = fL
	goto o
bk:
	fM = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = X
	a6 = fM
	goto Y
bg:
	f8 = m.G5
	f9 = m.Env.PyNumber_Add(m, f8, c)
	a = m.M
	p = f9
	goto b
E:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fV)+48))
	if cu == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv == 0 {
		goto p
	}
	fW = m.G33
	cw = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if fW != cw {
		p = cw
		goto b
	}
	fX = m.G33
	cx = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < cx {
		goto p
	}
	fY = m.G33
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = cy
	if cy != 0 {
		goto p
	}
	fZ = m.G33
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 43
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f1
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 104
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, f4+125165, b+32)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cz
	e = d
	f = c
	g = cz
	h = W
	goto a
Z:
	fT = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	if cs == 0 {
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct == 0 {
		goto E
	}
	fU = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	p = fU
	goto b
bh:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fS&1 == 0 {
		goto Z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
	p = d
	goto b
bi:
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(co) {
		goto Z
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = fQ * (1 - co&3)
	if cp != 0 {
		goto bp
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
	p = d
	goto b
bp:
	fR = m.Env.PyLong_FromSsize_t(m, cp+cm)
	a = m.M
	p = fR
	goto b
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto aa
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a7 = 0
	j = Fn10833(m, i, a7, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	cC = 95
	if j == 0 {
		e = a7
		f = c
		g = u
		h = cC
		goto a
	}
	ga = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[122])))
	if j == cD {
		goto ab
	}
	a8 = 0
	gb = m.G5
	if j == gb {
		aa = a8
		goto q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gd = m.G27
	if gc != gd {
		goto bq
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ge != 1 {
		aa = a8
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a9 = Y & 32
	cE = int32(uint32(Y)>>2) & 7
	if cE == 1 {
		goto br
	}
	if cE != 2 {
		goto bs
	}
	if a9 == 0 {
		goto bt
	}
	if Y&64 != 0 {
		goto bu
	}
	cF = 28
bv:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(j+cF))))
	Z = gf
r:
	if Z == 45 {
		goto ab
	}
	aa = a8
q:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cN
	if aa != 0 {
		goto bw
	}
	q = u
bx:
	ba = b + 108
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bb = gt
by:
	D = *(*int32)(unsafe.Add(a, uint32(bb)))
	if D == 0 {
		goto bz
	}
	gu = m.G5
	if D != gu {
		goto bA
	}
bz:
	cT = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cT != 0 {
		bb = cT
		goto by
	}
	bc = 0
	be = bc
	v = bc
	w = bc
bB:
	cW = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[116])))
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[117])))
	gx = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bf, gx)
	a = m.M
	if at == 0 {
		goto bC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cX + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = at
bE:
	c0 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[116])))
	bg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[123])))
	gC = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bg, gC)
	a = m.M
	if ac == 0 {
		goto bF
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		s = ac
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c1 + 1
	s = ac
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gH = m.G12
	if gG != gH {
		goto bG
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)+8))
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c4 + 1
bH:
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c5 + 1
bI:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	gI = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[124])))
	if c8 == 0 {
		goto bJ
	}
	F = c8
	ad = au
	ae = E
	da = b + 104
	db = 1
bK:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dc {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dc + 1
bL:
	gK = m.Env.PyObject_Vectorcall(m, ad, da, db, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gK
	if ae == 0 {
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		goto F
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	dh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if af == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gM = m.G12
	if gL == gM {
		goto bM
	}
	L = 0
	dn = -2147483647
	ag = G
	do = ba
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = Fn10786(m, ag, do, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	if L == 0 {
		goto G
	}
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dp {
		goto G
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dq
	if dq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dt {
		goto ai
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = du
	if du != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	if N == dv {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = be
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dx
	if aw == dx {
		goto H
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto H
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dA {
		goto I
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dB
	if dB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if w == 0 {
		z = N
		A = c
		B = q
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dC {
		z = N
		A = c
		B = q
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dD
	if dD != 0 {
		z = N
		A = c
		B = q
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	z = N
	A = c
	B = q
	goto n
ab:
	aa = 1
	goto q
bq:
	cJ = 0
	gn = m.Env.PyObject_RichCompare(m, j, cD, int32(2))
	a = m.M
	cK = Fn10870(m, gn)
	a = m.M
	if cJ <= cK {
		aa = cK
		goto q
	}
	e = cJ
	f = c
	g = u
	h = cC
	goto a
bs:
	if a9 == 0 {
		goto bO
	}
	if Y&64 != 0 {
		goto bP
	}
	cH = 28
bQ:
	cI = j + cH
bR:
	gm = *(*int32)(unsafe.Add(a, uint32(cI)))
	Z = gm
	goto r
bt:
	gj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(gj))))
	Z = gk
	goto r
br:
	if a9 == 0 {
		goto bS
	}
	if Y&64 != 0 {
		goto bT
	}
	cG = 28
bU:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(j+cG))))
	Z = gg
	goto r
bu:
	cF = 20
	goto bv
bS:
	gh = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	Z = gi
	goto r
bT:
	cG = 20
	goto bU
bO:
	gl = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cI = gl
	goto bR
bP:
	cH = 20
	goto bQ
bw:
	as = m.Env.PyNumber_Negative(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	cO = 96
	if as == 0 {
		e = cN
		f = c
		g = u
		h = cO
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gq = m.G26
	if gp == gq {
		cQ = as
		goto aj
	}
	cP = 0
	gr = Fn10873(m, b+136)
	a = m.M
	if cP <= gr {
		goto bV
	}
	e = cP
	f = c
	g = u
	h = cO
	goto a
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	q = cQ
	goto bx
bV:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cQ = gs
	goto aj
bA:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cU + 1
bW:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cV {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cV + 1
bX:
	gv = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	be = D
	v = bd
	w = gv
	goto bB
d:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dK
	az = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if az == dK {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aA == dN {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	gN = m.G9
	aB = 98
	if dR == dQ {
		r = aB
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gN)))
	if H == x {
		goto L
	}
	gO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(gO)+84))
	if dS&67108864 == 0 {
		goto bY
	}
	gP = Fn10841(m, H, x)
	a = m.M
	bm = gP
al:
	if bm == 0 {
		r = aB
		goto e
	}
L:
	dX = m.G1
	Fn10791(m, dX+62772, 98, dX+3429)
	a = m.M
	Fn10843(m, ab, b+136, b+140, b+132)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dY + 1
bZ:
	gX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gY = m.G12
	if gX == gY {
		goto b0
	}
	I = t
	y = 0
	aC = -2147483648
	aD = ba
M:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	aj = Fn10786(m, I, aD, aC)
	a = m.M
	if y == d3 {
		goto N
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto N
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto am
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	aE = 100
	if aj == 0 {
		r = aE
		goto e
	}
	Fn10844(m, aj)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d8 {
		r = aE
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d9
	if d9 != 0 {
		r = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	r = aE
e:
	ea = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = be
	if aF == 0 {
		goto O
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
O:
	if v == 0 {
		goto P
	}
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	ak = 0
	if w == ak {
		e = ak
		f = c
		g = q
		h = r
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		e = ak
		f = c
		g = q
		h = r
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	if eg != 0 {
		e = ak
		f = c
		g = q
		h = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = ak
	f = c
	g = q
	h = r
	goto a
bC:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto b1
	}
	gy = m.G22
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, cY, gz)
	a = m.M
	if gA == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	cZ = Fn10793(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	if cZ == 0 {
		goto d
	}
	goto bE
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay == 0 {
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
bF:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto b2
	}
	gD = m.G22
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c2, gE)
	a = m.M
	if gF == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	c3 = Fn10793(m, bg)
	a = m.M
	if c3 == 0 {
		goto f
	}
	s = c3
	goto ad
an:
	dG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dG {
		goto f
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dH
	if dH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto f
bJ:
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	ax = au
	goto an
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	gJ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[124])))
	if c9 == bh {
		ax = s
		goto an
	}
	F = c9
	ad = s
	ae = bh
	da = ba
	db = -2147483648
	goto bK
bM:
	av = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dj {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dj + 1
b3:
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	dl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dl {
		goto ap
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dm
	if dm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	L = bi
	dn = 2
	ag = av
	do = b + 104
	goto bN
bY:
	gQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+84))
	if -1 < gR {
		goto s
	}
	if -1 < dS {
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if gS&1073741824 == 0 {
		goto s
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gT&64 == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bj == 0 {
		goto b5
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if dT < 1 {
		r = aB
		goto e
	}
	dU = dT
	bk = bj + 16
b6:
	gU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gU == x {
		goto L
	}
	dV = dU + -1
	if dV == 0 {
		r = aB
		goto e
	}
	dU = dV
	bk = bk + 4
	goto b6
s:
	gW = m.Env.PyErr_GivenExceptionMatches(m, H, x)
	a = m.M
	bm = gW
	goto al
b5:
	bl = H
b7:
	if bl == 0 {
		goto b8
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dW != x {
		bl = dW
		goto b7
	}
	goto L
b8:
	gV = m.G24
	bm = base.B2i32(x == gV)
	goto al
b0:
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ + 1
b9:
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0 + 1
ca:
	bn = 1
	bo = b + 104
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		I = ah
		y = ai
		aC = bn
		aD = bo
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		I = ah
		y = ai
		aC = bn
		aD = bo
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = ah
	y = ai
	aC = bn
	aD = bo
	goto M
}
func Fn11679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, do, c, d, ag, dp, ah, Z, aa, ai, ab, aj, dq, dr, ak, Q int32
	var al, ac, ds, R, dt, du, dv, S, am, an, T, ao, ad, ae, ap, U int32
	var aq, K, dw, ar, b, dx, as, dy, I, dz, at, au, av, dA, dB, dC int32
	var dD, aw, ax, dE, dF, dG, dH, ay, dI, dJ, az, i, dK, aA, dL, aB int32
	var dM, dN, aC, aD, aE, dO, dP, dQ, dR, aF, dS, dT, aG, j, dU, aH int32
	var dV, aI, dW, dX, aJ, aK, aL, dY, aM, dZ, aN, d0, d1, J, aO, aP int32
	var aQ, d2, d3, af, aR, d4, d5, aS, aT, aU, h, d6, aV, d7, aW, aX int32
	var k, aY, aZ, d8, a0, d9, a1, ea, eb, a2, a3, a4, ec, ed, ee, ef int32
	var a5, eg, eh, a6, a7, L, N, a8, a9, ei, ej, l, ek, ba, el, bb int32
	var em, en, bc, bd, be, eo, ep, eq, er, bf, es, et, bg, n, eu, bh int32
	var ev, bi, ew, ex, bj, bk, bl, ey, ez, eA, eB, bm, eC, eD, bn, o int32
	var eE, bo, eF, bp, eG, eH, bq, br, bs, eI, eJ, eK, eL, bt, eM, eN int32
	var bu, p, eO, bv, eP, bw, eQ, eR, bx, by, bz, eS, eT, eU, eV, bA int32
	var eW, eX, bB, q, eY, bC, eZ, bD, e0, e1, bE, bF, bG, e2, e3, e4 int32
	var r, e5, bH, e6, bI, e7, e8, bJ, bK, bL, e9, fa, fb, s, fc, bM int32
	var fd, bN, fe, ff, bO, bP, bQ, fg, fh, fi, t, fj, bR, fk, bS, fl int32
	var fm, bT, bU, bV, fn, fo, fp, u, fq, bW, fr, bX, fs, ft, bY, bZ int32
	var b0, fu, fv, fw, v, fx, b1, fy, b2, fz, fA, b3, b4, b5, fB, fC int32
	var fD, w, fE, b6, fF, b7, fG, fH, b8, b9, ca, fI, fJ, fK, x, fL int32
	var cb, fM, cc, fN, fO, cd, ce, cf, fP, fQ, fR, y, fS, cg, fT, ch int32
	var fU, fV, ci, cj, ck, fW, fX, fY, z, fZ, cl, f0, cm, f1, f2, cn int32
	var co, cp, f3, f4, f5, A, f6, cq, f7, cr, f8, f9, cs, ct, cu, ga int32
	var gb, gc, B, gd, cv, ge, cw, gf, gg, cx, cy, cz, gh, gi, gj, C int32
	var gk, cA, gl, cB, gm, gn, cC, cD, cE, gp, gq, gr, D, gs, cF, gt int32
	var cG, gu, gv, cH, cI, cJ, gw, gx, gy, E, gz, cK, gA, cL, gB, gC int32
	var cM, cN, cO, gD, gE, gF, F, gG, cP, gH, cQ, gI, gJ, cR, cS, cT int32
	var gK, gL, gM, G, gN, cU, gO, cV, gP, gQ, cW, cX, cY, gR, gS, gT int32
	var H, gU, cZ, gV, c0, gW, gX, c1, c2, c3, gY, c4, gZ, c5, g0, g1 int32
	var c6, c7, c8, c9, f, g, da, db, e, dc, O, V, dd, de, W, df int32
	var dg, dh, di, X, dj, dk, dl, dm, dn, P int32
	var g2 int64
	_, _, _ = dv, dz, dC
	Y = 0
	do = m.G0
	c = do - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == Y {
		P = Y
		goto c
	}
	ag = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dp
	g2 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 94045
	dz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	at = I + 6745
X:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	if l2 < 1 {
		goto Y
	}
	au = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	if l2 < 1 {
		goto aa
	}
	av = I + 27635
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, I+124861, c)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if X == 0 {
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto g
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dl {
		goto n
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	dn = m.G1
	Fn11546(m, dn+91931, 151, dn+2541)
	a = m.M
	P = Y
c:
	m.G0 = c + 80
	return P
o:
	ax = 0
	if ax <= aw {
		goto ac
	}
	e = 152
a:
	dc = m.G1
	Fn11546(m, dc+91931, e, dc+2541)
	a = m.M
	O = ax
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if V == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W == 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dh {
		P = O
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		P = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	P = O
	goto c
ad:
	dD = m.Env.PyObject_SetAttr(m, b, ar, K)
	a = m.M
	aw = dD
	goto o
e:
	dw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[127])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if as == 0 {
		goto ad
	}
	dy = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, b, ar, K)
	a = m.M
	aw = dy
	goto o
k:
	switch l2 + -1 {
	case 0:
		ad = 0
		goto q
	case 1:
		goto ae
	default:
		goto V
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if S == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
l:
	dq = m.G1
	dr = Fn11665(m, l3, l1+l2<<2, c+56, d, c+72, l2, Z, dq+94045, 1)
	a = m.M
	if dr < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ak != 0 {
		ac = ak
		goto af
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	ac = Q
af:
	if l2 != 0 {
		K = ac
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ds != 0 {
		K = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 94045
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R + 7219
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R + 125320
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, R+124861, c+32)
	a = m.M
	goto f
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	goto l
U:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ai + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto m
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ae
	if ad != 0 {
		K = ad
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	K = U
	goto e
ae:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	ad = T
	goto q
W:
	at = I + 7219
	goto X
Y:
	au = 1
	goto Z
aa:
	av = I + 125320
	goto ab
ac:
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[128])))
	dG = m.Env.PyDict_Pop(m, d, dF, c+56)
	a = m.M
	if dG != 0 {
		goto am
	}
	dH = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ay {
		goto an
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = ay + 1
an:
	dJ = m.G5
	i = dJ
ao:
	dK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[128])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if aB == 0 {
		goto ap
	}
	dM = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, b, aA, i)
	a = m.M
	aC = dM
aq:
	if 0 <= aC {
		goto ar
	}
	L = 153
	N = i
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		e = L
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = L
	goto a
am:
	az = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if az != 0 {
		i = az
		goto ao
	}
	e = 153
	goto a
ap:
	dN = m.Env.PyObject_SetAttr(m, b, aA, i)
	a = m.M
	aC = dN
	goto aq
b:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		e = g
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = g
	goto a
s:
	ek = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[132])))
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(el)+76))
	if bb == 0 {
		goto as
	}
	em = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, b, ba, l)
	a = m.M
	bc = em
at:
	if 0 <= bc {
		goto au
	}
	f = l
	g = 156
	goto b
av:
	ei = m.G36
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.Env.PyErr_SetObject(m, ej, aV)
	a = m.M
	e = aO
	goto a
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[129])))
	dQ = m.Env.PyDict_Pop(m, d, dP, c+56)
	a = m.M
	if dQ != 0 {
		goto aw
	}
	dR = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aF {
		goto ax
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF + 1
ax:
	dT = m.G5
	j = dT
ay:
	dU = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[129])))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if aI == 0 {
		goto az
	}
	dW = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, b, aH, j)
	a = m.M
	aJ = dW
aA:
	if 0 <= aJ {
		goto aB
	}
	L = 154
	N = j
	goto r
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aG != 0 {
		j = aG
		goto ay
	}
	e = 154
	goto a
az:
	dX = m.Env.PyObject_SetAttr(m, b, aH, j)
	a = m.M
	aJ = dX
	goto aA
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	dY = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[129])))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if aN == 0 {
		goto aC
	}
	d0 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	J = d0
aD:
	aO = 155
	if J == 0 {
		e = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	d2 = m.G5
	if J == d2 {
		goto aE
	}
	d3 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[130])))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		h = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[130])))
	h = d5
j:
	d6 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[131])))
	d7 = m.Env.PyDict_Pop(m, d, aV, c+56)
	a = m.M
	if d7 != 0 {
		goto aF
	}
	if h == 0 {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aW + 1
aG:
	k = h
aH:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	d8 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[131])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if a1 == 0 {
		goto aI
	}
	ea = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, b, a0, k)
	a = m.M
	a2 = ea
aJ:
	if 0 <= a2 {
		goto aK
	}
	f = k
	g = 155
	goto b
aC:
	d1 = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	J = d1
	goto aD
aE:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		h = aS
		goto j
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	h = aU
	goto j
aL:
	a7 = 155
	if h == 0 {
		e = a7
		goto a
	}
	L = a7
	N = h
	goto r
aF:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aX == 0 {
		goto aL
	}
	k = aX
	goto aH
aI:
	eb = m.Env.PyObject_SetAttr(m, b, a0, k)
	a = m.M
	a2 = eb
	goto aJ
aK:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[132])))
	ee = m.Env.PyDict_Pop(m, d, ed, c+56)
	a = m.M
	if ee != 0 {
		goto aM
	}
	ef = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < a5 {
		goto aN
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = a5 + 1
aN:
	eh = m.G5
	l = eh
	goto s
aM:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a6 != 0 {
		l = a6
		goto s
	}
	e = 156
	goto a
as:
	en = m.Env.PyObject_SetAttr(m, b, ba, l)
	a = m.M
	bc = en
	goto at
au:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[133])))
	eq = m.Env.PyDict_Pop(m, d, ep, c+56)
	a = m.M
	if eq != 0 {
		goto aO
	}
	er = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bf {
		goto aP
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = bf + 1
aP:
	et = m.G5
	n = et
aQ:
	eu = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[133])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if bi == 0 {
		goto aR
	}
	ew = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, b, bh, n)
	a = m.M
	bj = ew
aS:
	if 0 <= bj {
		goto aT
	}
	f = n
	g = 157
	goto b
aO:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bg != 0 {
		n = bg
		goto aQ
	}
	e = 157
	goto a
aR:
	ex = m.Env.PyObject_SetAttr(m, b, bh, n)
	a = m.M
	bj = ex
	goto aS
aT:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[134])))
	eA = m.Env.PyDict_Pop(m, d, ez, c+56)
	a = m.M
	if eA != 0 {
		goto aU
	}
	eB = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bm {
		goto aV
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = bm + 1
aV:
	eD = m.G5
	o = eD
aW:
	eE = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[134])))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eF)+76))
	if bp == 0 {
		goto aX
	}
	eG = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, b, bo, o)
	a = m.M
	bq = eG
aY:
	if 0 <= bq {
		goto aZ
	}
	f = o
	g = 158
	goto b
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bn != 0 {
		o = bn
		goto aW
	}
	e = 158
	goto a
aX:
	eH = m.Env.PyObject_SetAttr(m, b, bo, o)
	a = m.M
	bq = eH
	goto aY
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto A
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[135])))
	eK = m.Env.PyDict_Pop(m, d, eJ, c+56)
	a = m.M
	if eK != 0 {
		goto a0
	}
	eL = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bt {
		goto a1
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bt + 1
a1:
	eN = m.G5
	p = eN
a2:
	eO = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[135])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if bw == 0 {
		goto a3
	}
	eQ = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, b, bv, p)
	a = m.M
	bx = eQ
a4:
	if 0 <= bx {
		goto a5
	}
	f = p
	g = 159
	goto b
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bu != 0 {
		p = bu
		goto a2
	}
	e = 159
	goto a
a3:
	eR = m.Env.PyObject_SetAttr(m, b, bv, p)
	a = m.M
	bx = eR
	goto a4
a5:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[136])))
	eU = m.Env.PyDict_Pop(m, d, eT, c+56)
	a = m.M
	if eU != 0 {
		goto a6
	}
	eV = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bA {
		goto a7
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bA + 1
a7:
	eX = m.G5
	q = eX
a8:
	eY = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[136])))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if bD == 0 {
		goto a9
	}
	e0 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, b, bC, q)
	a = m.M
	bE = e0
ba:
	if 0 <= bE {
		goto bb
	}
	f = q
	g = 160
	goto b
a6:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bB != 0 {
		q = bB
		goto a8
	}
	e = 160
	goto a
a9:
	e1 = m.Env.PyObject_SetAttr(m, b, bC, q)
	a = m.M
	bE = e1
	goto ba
bb:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[137])))
	e4 = m.G5
	r = Fn11680(m, d, e3, e4)
	a = m.M
	if r == 0 {
		e = 161
		goto a
	}
	e5 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[137])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if bI == 0 {
		goto bc
	}
	e7 = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, b, bH, r)
	a = m.M
	bJ = e7
bd:
	if 0 <= bJ {
		goto be
	}
	f = r
	g = 161
	goto b
bc:
	e8 = m.Env.PyObject_SetAttr(m, b, bH, r)
	a = m.M
	bJ = e8
	goto bd
be:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[138])))
	fb = m.G5
	s = Fn11680(m, d, fa, fb)
	a = m.M
	if s == 0 {
		e = 162
		goto a
	}
	fc = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[138])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if bN == 0 {
		goto bf
	}
	fe = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, b, bM, s)
	a = m.M
	bO = fe
bg:
	if 0 <= bO {
		goto bh
	}
	f = s
	g = 162
	goto b
bf:
	ff = m.Env.PyObject_SetAttr(m, b, bM, s)
	a = m.M
	bO = ff
	goto bg
bh:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[139])))
	fi = m.G5
	t = Fn11680(m, d, fh, fi)
	a = m.M
	if t == 0 {
		e = 163
		goto a
	}
	fj = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[139])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if bS == 0 {
		goto bi
	}
	fl = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, b, bR, t)
	a = m.M
	bT = fl
bj:
	if 0 <= bT {
		goto bk
	}
	f = t
	g = 163
	goto b
bi:
	fm = m.Env.PyObject_SetAttr(m, b, bR, t)
	a = m.M
	bT = fm
	goto bj
bk:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto F
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[140])))
	fp = m.G5
	u = Fn11680(m, d, fo, fp)
	a = m.M
	if u == 0 {
		e = 164
		goto a
	}
	fq = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[140])))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if bX == 0 {
		goto bl
	}
	fs = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, u)
	a = m.M
	bY = fs
bm:
	if 0 <= bY {
		goto bn
	}
	f = u
	g = 164
	goto b
bl:
	ft = m.Env.PyObject_SetAttr(m, b, bW, u)
	a = m.M
	bY = ft
	goto bm
bn:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto G
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[141])))
	fw = m.G5
	v = Fn11680(m, d, fv, fw)
	a = m.M
	if v == 0 {
		e = 165
		goto a
	}
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[141])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if b2 == 0 {
		goto bo
	}
	fz = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, b, b1, v)
	a = m.M
	b3 = fz
bp:
	if 0 <= b3 {
		goto bq
	}
	f = v
	g = 165
	goto b
bo:
	fA = m.Env.PyObject_SetAttr(m, b, b1, v)
	a = m.M
	b3 = fA
	goto bp
bq:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto H
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[142])))
	fD = m.G5
	w = Fn11680(m, d, fC, fD)
	a = m.M
	if w == 0 {
		e = 166
		goto a
	}
	fE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[142])))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fF)+76))
	if b7 == 0 {
		goto br
	}
	fG = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b, b6, w)
	a = m.M
	b8 = fG
bs:
	if 0 <= b8 {
		goto bt
	}
	f = w
	g = 166
	goto b
br:
	fH = m.Env.PyObject_SetAttr(m, b, b6, w)
	a = m.M
	b8 = fH
	goto bs
bt:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[143])))
	fK = m.G5
	x = Fn11680(m, d, fJ, fK)
	a = m.M
	if x == 0 {
		e = 167
		goto a
	}
	fL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[143])))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fM)+76))
	if cc == 0 {
		goto bu
	}
	fN = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, b, cb, x)
	a = m.M
	cd = fN
bv:
	if 0 <= cd {
		goto bw
	}
	f = x
	g = 167
	goto b
bu:
	fO = m.Env.PyObject_SetAttr(m, b, cb, x)
	a = m.M
	cd = fO
	goto bv
bw:
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto J
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[144])))
	fR = m.G5
	y = Fn11680(m, d, fQ, fR)
	a = m.M
	if y == 0 {
		e = 168
		goto a
	}
	fS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[144])))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fT)+76))
	if ch == 0 {
		goto bx
	}
	fU = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, y)
	a = m.M
	ci = fU
by:
	if 0 <= ci {
		goto bz
	}
	f = y
	g = 168
	goto b
bx:
	fV = m.Env.PyObject_SetAttr(m, b, cg, y)
	a = m.M
	ci = fV
	goto by
bz:
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cj {
		goto K
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[145])))
	fY = m.G5
	z = Fn11680(m, d, fX, fY)
	a = m.M
	if z == 0 {
		e = 169
		goto a
	}
	fZ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[145])))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f0)+76))
	if cm == 0 {
		goto bA
	}
	f1 = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, b, cl, z)
	a = m.M
	cn = f1
bB:
	if 0 <= cn {
		goto bC
	}
	f = z
	g = 169
	goto b
bA:
	f2 = m.Env.PyObject_SetAttr(m, b, cl, z)
	a = m.M
	cn = f2
	goto bB
bC:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto L
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[146])))
	f5 = m.G5
	A = Fn11680(m, d, f4, f5)
	a = m.M
	if A == 0 {
		e = 170
		goto a
	}
	f6 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[146])))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if cr == 0 {
		goto bD
	}
	f8 = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, b, cq, A)
	a = m.M
	cs = f8
bE:
	if 0 <= cs {
		goto bF
	}
	f = A
	g = 170
	goto b
bD:
	f9 = m.Env.PyObject_SetAttr(m, b, cq, A)
	a = m.M
	cs = f9
	goto bE
bF:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[147])))
	gc = m.G5
	B = Fn11680(m, d, gb, gc)
	a = m.M
	if B == 0 {
		e = 171
		goto a
	}
	gd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[147])))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ge)+76))
	if cw == 0 {
		goto bG
	}
	gf = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, b, cv, B)
	a = m.M
	cx = gf
bH:
	if 0 <= cx {
		goto bI
	}
	f = B
	g = 171
	goto b
bG:
	gg = m.Env.PyObject_SetAttr(m, b, cv, B)
	a = m.M
	cx = gg
	goto bH
bI:
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[148])))
	gj = m.G5
	C = Fn11680(m, d, gi, gj)
	a = m.M
	if C == 0 {
		e = 172
		goto a
	}
	gk = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[148])))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gl)+76))
	if cB == 0 {
		goto bJ
	}
	gm = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, b, cA, C)
	a = m.M
	cC = gm
bK:
	if 0 <= cC {
		goto bL
	}
	f = C
	g = 172
	goto b
bJ:
	gn = m.Env.PyObject_SetAttr(m, b, cA, C)
	a = m.M
	cC = gn
	goto bK
bL:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto O
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[149])))
	gr = m.G5
	D = Fn11680(m, d, gq, gr)
	a = m.M
	if D == 0 {
		e = 173
		goto a
	}
	gs = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[149])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if cG == 0 {
		goto bM
	}
	gu = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, b, cF, D)
	a = m.M
	cH = gu
bN:
	if 0 <= cH {
		goto bO
	}
	f = D
	g = 173
	goto b
bM:
	gv = m.Env.PyObject_SetAttr(m, b, cF, D)
	a = m.M
	cH = gv
	goto bN
bO:
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto P
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[150])))
	gy = m.G18
	E = Fn11680(m, d, gx, gy)
	a = m.M
	if E == 0 {
		e = 174
		goto a
	}
	gz = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[150])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	if cL == 0 {
		goto bP
	}
	gB = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, b, cK, E)
	a = m.M
	cM = gB
bQ:
	if 0 <= cM {
		goto bR
	}
	f = E
	g = 174
	goto b
bP:
	gC = m.Env.PyObject_SetAttr(m, b, cK, E)
	a = m.M
	cM = gC
	goto bQ
bR:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[151])))
	gF = m.G5
	F = Fn11680(m, d, gE, gF)
	a = m.M
	if F == 0 {
		e = 175
		goto a
	}
	gG = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[151])))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gH)+76))
	if cQ == 0 {
		goto bS
	}
	gI = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, b, cP, F)
	a = m.M
	cR = gI
bT:
	if 0 <= cR {
		goto bU
	}
	f = F
	g = 175
	goto b
bS:
	gJ = m.Env.PyObject_SetAttr(m, b, cP, F)
	a = m.M
	cR = gJ
	goto bT
bU:
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto R
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[152])))
	gM = m.G5
	G = Fn11680(m, d, gL, gM)
	a = m.M
	if G == 0 {
		e = 176
		goto a
	}
	gN = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[152])))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if cV == 0 {
		goto bV
	}
	gP = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, b, cU, G)
	a = m.M
	cW = gP
bW:
	if 0 <= cW {
		goto bX
	}
	f = G
	g = 176
	goto b
bV:
	gQ = m.Env.PyObject_SetAttr(m, b, cU, G)
	a = m.M
	cW = gQ
	goto bW
bX:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[153])))
	gT = m.G18
	H = Fn11680(m, d, gS, gT)
	a = m.M
	if H == 0 {
		e = 177
		goto a
	}
	gU = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[153])))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gV)+76))
	if c0 == 0 {
		goto bY
	}
	gW = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, b, cZ, H)
	a = m.M
	c1 = gW
bZ:
	if 0 <= c1 {
		goto b0
	}
	f = H
	g = 177
	goto b
bY:
	gX = m.Env.PyObject_SetAttr(m, b, cZ, H)
	a = m.M
	c1 = gX
	goto bZ
b0:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	gY = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[154])))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if c5 == 0 {
		goto b1
	}
	g0 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, b, c4, d)
	a = m.M
	c6 = g0
b2:
	if 0 <= c6 {
		goto b3
	}
	e = 178
	goto a
b1:
	g1 = m.Env.PyObject_SetAttr(m, b, c4, d)
	a = m.M
	c6 = g1
	goto b2
b3:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		O = c7
		goto p
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	O = c9
	goto p
}
