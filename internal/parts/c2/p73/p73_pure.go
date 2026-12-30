//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p72"
	"unsafe"
)

func Fn229(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 940000+a, int32(0), int32(121844))
	return
}
func Fn3638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 53329
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 27538
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aW+124398, b+48)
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
	Fn3445(m, fQ+53312, 284, fQ+4445)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 53329
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br + 27538
	hW = m.G15
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, br+124398, b+80)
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
	Fn3445(m, ft+53312, z, ft+4445)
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
	fZ = Fn3571(m, l3, cg, b+112, bz, b+104, l2, aV, fY+53329, bz)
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
	fU = Fn3571(m, l3, cg, b+112, bw, b+104, l2, aV, fT+53329, bw)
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
	hR = Fn3640(m)
	a = m.M
	if hR != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	hS = m.G1
	hT = m.G9
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+52812, b+32)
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
	bZ = gT + 27538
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
	gP = m.Env.PyErr_Format(m, gO, gM+124482, b)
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
	dn = 27538
by:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm + dn
	gQ = m.G9
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, dm+52812, b+16)
	a = m.M
	cd = dl
	ce = bM
	goto C
bx:
	dn = 124857
	goto by
bs:
	gV = m.G1
	ad = m.T0[a1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ad == 0 {
		bZ = gV + 124857
		b0 = 1
		bc = 0
		goto E
	}
	gW = m.G1
	ax = m.T0[a1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ax == 0 {
		bZ = gW + 27538
		b0 = 2
		bc = ad
		goto E
	}
	dz = 0
	gX = m.T0[a1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gY = Fn3639(m, gX, 3)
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
	Y = Fn3588(m, x, 2, d6)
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
	hv = Fn3483(m, ey, hu)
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
	eP = Fn3579(m, hN)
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
func Fn4086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, eK, b, aO, aP, aQ, bn, aR, bo, aS, bp, aT, bq, aU, br, aV int32
	var eL, eM, bs, eN, bt, eO, bu, ag, bv, eP, bw, eQ, bx, ah, by, eR int32
	var bz, eS, bA, ai, eT, aW, eU, aX, aj, bB, bC, ak, bD, bE, bF, al int32
	var bG, aY, aZ, a0, a1, bH, a2, bI, eV, bJ, eW, bK, a3, eX, bL, eY int32
	var bM, a4, eZ, bN, e0, bO, U, e1, bP, bQ, e2, e3, e4, V, l, W int32
	var am, e5, bR, bS, bT, e6, a5, e7, X, bU, bV, e8, e9, fa, bW, a6 int32
	var q, fb, fc, an, ao, bX, bY, bZ, b0, Y, F, b1, b2, b3, d, b4 int32
	var b5, b6, b7, b8, a7, b9, ca, cb, fd, cc, fe, cd, ce, ff, fg, o int32
	var a8, cf, fh, cg, fi, ch, fj, fk, p, ci, cj, fl, a9, fm, ck, fn int32
	var fo, fp, fq, w, cl, cm, cn, ap, fr, fs, G, co, cp, cq, ba, cr int32
	var cs, ct, cu, cv, ft, bb, fu, Z, cw, cx, fv, fw, fx, cy, bc, r int32
	var fy, fz, aq, ar, cz, cA, cB, cC, H, aa, cD, cE, cF, fA, x, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, fB, y, cP, cQ, z, fC, cR, cS int32
	var fD, fE, cT, e, fF, cU, cV, A, cW, cX, cY, as, fG, cZ, B, fH int32
	var at, bd, c0, c1, c2, c3, I, ab, c4, c5, be, c, c6, c7, c8, c9 int32
	var da, db, dc, ac, fI, bf, C, fJ, dd, bg, de, bh, df, fK, au, f int32
	var g, dg, fL, fM, av, dh, di, dj, dk, aw, dl, dm, dn, do, dp, dq int32
	var dr, fN, ds, fO, dt, fP, du, J, K, L, N, fQ, dv, fR, fS, fT int32
	var dw, fU, fV, fW, fX, n, dx, dy, dz, dA, fY, fZ, f0, f1, f2, bi int32
	var dB, dC, f3, bj, dD, ax, dE, dF, dG, dH, ad, ay, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, az, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, f4, f5, d3, f6, f7, f8, f9, O, d4, d5, d6, d7, ga, gb int32
	var bk, bl, d8, d9, P, Q, h, i, j, k, aA, ea, eb, ae, R, S int32
	var s, aB, ec, ed, aC, ee, ef, eg, eh, ei, bm, t, u, v, ej, ek int32
	var D, E, el, em, aD, en, eo, aE, ep, eq, aF, er, es, aG, et, eu int32
	var aH, ev, ew, ex, aI, gc, gd, ge, aJ, ey, ez, aK, eA, eB, aL, eC int32
	var eD, aM, eE, eF, aN, eG, eH, eI, af int32
	var eJ, gf, gg, gh int64
	_, _, _ = e1, e4, ge
	T = 0
	eK = m.G0
	b = eK - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	aO = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gh
	if l3 == T {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto i
	}
	if aP == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 6534
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27538
	e1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aA
	}
	bP = U + 6718
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	if l2 < 2 {
		goto aC
	}
	bQ = 5
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, U+124398, b)
	a = m.M
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto j
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB
	if eB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto k
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto l
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	eI = m.G1
	Fn3922(m, eI+6482, 440, eI+2454)
	a = m.M
	af = 0
g:
	m.G0 = b + 144
	return af
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto f
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 6534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 27538
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, aI+124398, b+32)
	a = m.M
	goto i
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
aE:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[16])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a5, e7)
	a = m.M
	if X == bS {
		goto aF
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	q = X
aH:
	fb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G12
	if fb == fc {
		goto aI
	}
	Y = q
	F = 0
	b1 = b + 100
	b2 = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	b3 = 0
	d = Fn3921(m, Y, b1, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	if F == b3 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if d != 0 {
		goto aK
	}
	a7 = b6
U:
	h = 446
	i = 0
	j = l
	k = a7
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA == 0 {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ea {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eb
	if eb != 0 {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ae = h
	R = i
	S = j
	s = k
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB == 0 {
		goto o
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ec {
		goto o
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ed
	if ed != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC == 0 {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		goto p
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ef
	if ef != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ei = m.G1
	Fn3922(m, ei+6482, ae, ei+2454)
	a = m.M
	bm = 0
	if R == bm {
		D = S
		E = bm
		goto r
	}
	t = R
	u = S
	v = bm
d:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		D = u
		E = v
		goto r
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		D = u
		E = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	D = u
	E = v
r:
	if D == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < et {
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eu
	if eu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		af = E
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		af = E
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		af = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	af = E
	goto g
M:
	aX = 0
	switch l2 + -2 {
	case 0:
		aY = T
		aZ = aX
		a0 = aX
		goto V
	case 1:
		bE = aX
		bF = T
		goto W
	case 2:
		bC = T
		goto X
	case 3:
		goto aL
	default:
		goto az
	}
N:
	aV = 0
	eL = m.G1
	eM = Fn4005(m, l3, l1+l2<<2, b+96, aV, b+64, l2, aP, eL+6534, aV)
	a = m.M
	if eM < aV {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bs != 0 {
		ag = bs
		goto aM
	}
	eN = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bt {
		goto aN
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = bt + 1
aN:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ag = bu
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv != 0 {
		ah = bv
		goto aO
	}
	eP = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < bw {
		goto aP
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bw + 1
aP:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	ah = bx
aO:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		ai = by
		goto aQ
	}
	eR = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < bz {
		goto aR
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = bz + 1
aR:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	ai = bA
aQ:
	if 1 < uint32(l2) {
		V = ai
		l = ag
		W = ah
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if eT == 0 {
		ex = l2
		goto S
	}
	aW = l2 + 1
	if aW == 2 {
		V = ai
		l = ag
		W = ah
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+64+aW<<2)))
	if eU == 0 {
		ex = aW
		goto S
	}
	V = ai
	l = ag
	W = ah
	goto c
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < br {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = br + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto O
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto P
R:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bo {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bo + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto Q
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bn + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto R
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bH + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	if aZ != 0 {
		a3 = aZ
		goto aZ
	}
	eV = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bJ {
		goto a0
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bJ + 1
a0:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	a3 = bK
aZ:
	if a0 != 0 {
		a4 = a0
		goto a1
	}
	eX = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < bL {
		goto a2
	}
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(eY))) = bL + 1
a2:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	a4 = bM
a1:
	if aY != 0 {
		V = aY
		l = a3
		W = a4
		goto c
	}
	eZ = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < bN {
		goto a3
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = bN + 1
a3:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	V = bO
	l = a3
	W = a4
	goto c
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bG + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aY = bF
	aZ = al
	a0 = bE
	goto V
X:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bD {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bD + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	bE = ak
	bF = bC
	goto W
aL:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	bC = aj
	goto X
aA:
	bP = U + 7192
	goto aB
aC:
	bQ = 2
	goto aD
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if fd&16 != 0 {
		goto a7
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	fe = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[18])))
	ce = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ce == cc {
		goto a8
	}
	ff = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, am, cd)
	a = m.M
	o = ff
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	a8 = 0
	cf = 449
	if o != 0 {
		goto ba
	}
	h = cf
	i = a8
	j = d
	k = 0
	goto a
aF:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto Z
	}
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bV, e9)
	a = m.M
	if fa != 0 {
		goto bb
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	a7 = bW
	goto U
Z:
	a6 = Fn3929(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	if a6 != 0 {
		q = a6
		goto aH
	}
	a7 = 0
	goto U
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aI:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	Y = ao
	F = an
	b1 = b + 96
	b2 = 2
	goto aJ
b:
	h = P
	i = 0
	j = d
	k = Q
	goto a
a7:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16])))
	bb = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[19])))
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bb, fu)
	a = m.M
	if Z == cu {
		goto be
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	r = Z
bg:
	fy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fz = m.G12
	if fy == fz {
		goto bh
	}
	H = 0
	aa = r
	cD = b + 96 | 4
	cE = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cF = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fA
	x = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[21])))
	if x == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
bj:
	cH = m.Env.PyObject_Vectorcall(m, aa, cD, cE, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	if H == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cM {
		goto ac
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cN
	if cN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	if cH == cO {
		goto e
	}
	fB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[22])))
	z = m.Env.X_PyType_Lookup(m, cP, cQ)
	a = m.M
	if z == 0 {
		goto bk
	}
	fC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fC)+136))
	if cR != 0 {
		goto bl
	}
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		e = z
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cS + 1
	e = z
ad:
	fF = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[23])))
	A = m.Env.X_PyType_Lookup(m, cU, cV)
	a = m.M
	if A == 0 {
		goto bm
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+136))
	if cX != 0 {
		goto bn
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cY + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	cZ = cW
	B = A
bp:
	fH = m.G12
	if cZ == fH {
		goto bq
	}
	I = 0
	ab = B
	c4 = -2147483648
	c5 = b + 100
br:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	c = Fn3921(m, ab, c5, c4, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	if I == be {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	if c == da {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bf = fI
bs:
	C = *(*int32)(unsafe.Add(a, uint32(bf)))
	if C == 0 {
		goto bt
	}
	fJ = m.G5
	if C != fJ {
		goto bu
	}
bt:
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if dd != 0 {
		bf = dd
		goto bs
	}
	bg = 0
	au = bg
	f = bg
	g = bg
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, fM, b+96, int32(-2147483646), int32(0))
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	if av == dj {
		goto bx
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = au
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	if aw == dl {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	fN = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[25])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if dt != 0 {
		goto by
	}
	fP = m.Env.PyObject_Call(m, e, ds, int32(0))
	a = m.M
	O = fP
ah:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	if O != 0 {
		goto bz
	}
	h = 450
	i = c
	j = d
	k = 0
	goto a
a8:
	fg = m.Env.PyObject_GetAttr(m, am, cd)
	a = m.M
	o = fg
	goto a9
ba:
	fh = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[26])))
	fi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if ch == 0 {
		goto bA
	}
	fj = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, o, cg)
	a = m.M
	p = fj
bB:
	if p != 0 {
		goto bC
	}
	h = cf
	i = a8
	j = d
	k = 0
	goto a
bA:
	fk = m.Env.PyObject_GetAttr(m, o, cg)
	a = m.M
	p = fk
	goto bB
bC:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto aj
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	fl = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[27])))
	fm = m.G5
	if a9 == fm {
		goto bD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	fo = m.G27
	if ck == fo {
		goto ak
	}
	if fn&268435456 == 0 {
		goto ak
	}
bD:
	fp = m.Env.PyNumber_Remainder(m, a9, p)
	a = m.M
	w = fp
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	cl = 448
	if w == 0 {
		h = cl
		i = a8
		j = d
		k = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	G = Fn3921(m, fs, b+100, -2147483647, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto am
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cq
	if G == cq {
		P = cl
		Q = ap
		goto b
	}
	ba = 0
	Fn3955(m, G, ba, ba)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		goto an
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	ae = 448
	R = ba
	S = d
	s = ct
	goto h
ak:
	fq = m.Env.PyUnicode_Format(m, a9, p)
	a = m.M
	w = fq
	goto bE
e:
	P = 450
	Q = 0
	goto b
be:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto ao
	}
	fv = m.G22
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cx, fw)
	a = m.M
	if fx != 0 {
		goto bF
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	P = 450
	Q = cy
	goto b
ao:
	bc = Fn3929(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	if bc == 0 {
		goto e
	}
	r = bc
	goto bg
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bh:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz + 1
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto ap
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	H = aq
	aa = ar
	cD = b + 96
	cE = 2
	goto bi
bl:
	cT = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, z, y, cP)
	a = m.M
	if cT == 0 {
		goto e
	}
	e = cT
	goto ad
bk:
	fD = m.G4
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetObject(m, fE, cQ)
	a = m.M
	goto e
z:
	bk = 0
	bl = 450
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		P = bl
		Q = bk
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		P = bl
		Q = bk
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	P = bl
	Q = bk
	goto b
bm:
	ga = m.G4
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetObject(m, gb, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto z
bn:
	as = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, A, y, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	if as == 0 {
		goto z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cZ = fG
	B = as
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c0 + 1
bI:
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto aq
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	I = bd
	ab = at
	c4 = 1
	c5 = b + 96
	goto br
bu:
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = de + 1
bK:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
bL:
	fK = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	au = C
	f = bh
	g = fK
	goto bv
by:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+12755)
	a = m.M
	if f5 != 0 {
		goto ar
	}
	d3 = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, e, ds, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d3 != 0 {
		O = d3
		goto ah
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto ar
	}
	f7 = m.G1
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+51292)
	a = m.M
ar:
	O = 0
	goto ah
bx:
	du = m.G1
	Fn3922(m, du+6482, 451, du+2454)
	a = m.M
	Fn4030(m, ac, b+136, b+140, b+132)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if N == 0 {
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if dv != 0 {
		goto bM
	}
	fR = m.Env.PyObject_Call(m, e, N, int32(0))
	a = m.M
	n = fR
as:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	if n == 0 {
		goto D
	}
	fY = m.G18
	if n == fY {
		goto av
	}
	fZ = m.G17
	if n == fZ {
		goto av
	}
	f0 = m.G5
	if n != f0 {
		goto bN
	}
av:
	f1 = m.G18
	bi = base.B2i32(n == f1)
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aw:
	if bi < 0 {
		goto D
	}
	if bi != 0 {
		goto bP
	}
	f3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3945(m, f3, J, K, L)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
D:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = au
	if ax == 0 {
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	ad = 0
	ay = 450
	if g == ad {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ay
	i = c
	j = d
	k = ad
	goto a
bP:
	if J == 0 {
		goto G
	}
	dK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dK {
		goto G
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dL
	if dL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dM
	if K == dM {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	if L == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = au
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dT
	if az == dT {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if f == 0 {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if g == 0 {
		goto L
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	d0 = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		t = c
		u = d
		v = d0
		goto d
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 + 1
	t = c
	u = d
	v = d2
	goto d
bM:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+12755)
	a = m.M
	if fT != 0 {
		goto ax
	}
	dw = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, e, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		n = dw
		goto as
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto ax
	}
	fV = m.G1
	fW = m.G20
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+51292)
	a = m.M
ax:
	n = 0
	goto as
bN:
	f2 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bi = f2
	goto bO
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		t = c
		u = d
		v = av
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		t = c
		u = d
		v = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	t = c
	u = d
	v = av
	goto d
}
func Fn5147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ht = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 37066
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 124857
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, al+124398, b+16)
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
	Fn5002(m, eF+37035, 583, eF+1555)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ey + 37066
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hp
	hq = m.G15
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, ey+109593, b+48)
	a = m.M
	goto f
aG:
	eQ = m.G1
	eR = Fn5104(m, l3, bn, b+112, b+88, l2, ak, eQ+37066)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am + 37066
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am + 124857
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, am+124398, b+64)
	a = m.M
	goto f
M:
	if l2 != 1 {
		goto aI
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 37066
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eJ
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, aJ+109593, b)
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
	eI = Fn5104(m, l3, bn, b+112, b+88, l2, ak, eH+37066)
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
	eZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[31])))
	aN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[32])))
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
	k = Fn4996(m, ab, bB, bC)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[31])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33])))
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
	c = Fn4996(m, ae, cq, cp)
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
	af = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[34])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[35])))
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
	Fn5002(m, el+37035, h, el+1555)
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
	ck = Fn5005(m, aQ)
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
	bw = Fn5005(m, aN)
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
	Fn5002(m, ci+37035, 599, ci+1555)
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
	Fn5002(m, ek+37035, T, ek+1555)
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
	gl = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[31])))
	bc = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[36])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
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
	O = Fn5129(m, b+112, 8, hh+hi+hj+hk+62, dq<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(dq)>>(uint(aA)%32))&aB|(dp<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(dp)>>(uint(aA)%32))&aB)|(dr<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(dr)>>(uint(aA)%32))&aB)|(ds<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(ds)>>(uint(aA)%32))&aB))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[41])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[42])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[43])))
	cE = Fn5148(m, d, fP)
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
	cB = Fn5127(m, fL)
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
	cU = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[41])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[44])))
	cG = Fn5148(m, d, fR)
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
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[45])))
	cH = Fn5148(m, d, fT)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[46])))
	fW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fX = m.G27
	if fW == fX {
		A = ar
		goto bF
	}
	cL = Fn5143(m, ar, fV)
	a = m.M
	if cL == 0 {
		g = c
		h = cK
		goto a
	}
	A = cL
bF:
	cM = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ag = Fn5129(m, b+112, 3, f0+52, cN<<25>>31+int32(uint32(cN)>>2)&7)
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
	Fn5037(m, f2, ag, 0)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[49])))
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
	cW = Fn5127(m, f8)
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
	c2 = Fn5127(m, ge)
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
	db = Fn5127(m, gk)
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
	di = Fn5005(m, bc)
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[46])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[46])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[46])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[46])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hn
	Q = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[51])))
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
	Fn5037(m, ai, dS, dS)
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
func Fn6349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gB = *(*int64)(unsafe.Add(a, uint32(e2)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 74215
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK + 124857
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, aK+124398, b+16)
	a = m.M
e:
	bY = m.G1
	Fn6224(m, bY+74170, 351, bY+3705)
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
	Fn6224(m, eK+74170, ac, eK+3705)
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
	o = Fn6217(m, au, b3, b4, b5)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[53])))
	bl = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[54])))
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
	e4 = Fn6319(m, l3, l1+l2<<2, b+80, b+76, l2, bj, e3+74215)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 74215
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 124857
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aI+124398, b+48)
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
	bm = Fn6227(m, bl)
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
	fD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	bA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[55])))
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
	fr = Fn6219(m, cl, fq)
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
	m.Env.PyErr_SetString(m, fC, fA+48484)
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
	bB = Fn6227(m, bA)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[56])))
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
	aR = Fn6228(m, fM+1003852, e, T)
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
	fO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[53])))
	bE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[57])))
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
	d = Fn6217(m, aD, dj, di, bG)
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
	dc = Fn6227(m, bE)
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
	f8 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[53])))
	bI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[55])))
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
		fY = Fn6231(m, d, k)
		a = m.M
		p = fY
		goto ap
	}
bC:
	fZ = Fn6232(m, d, k)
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
	gs = Fn6335(m, ao, d0, b+96, b+92, b+104, d1)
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
	gt = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[59])))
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
	dK = Fn6227(m, bI)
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[60])))
	n = Fn6217(m, ge, cg, -2147483647, C)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = dO + 20011
		gg = m.G4
		gh = *(*int32)(unsafe.Add(a, uint32(gg)))
		gi = m.Env.PyErr_Format(m, gh, dO+124562, b)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[61])))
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
	Fn6204(m, y)
	a = m.M
	Fn6204(m, z)
	a = m.M
	gA = m.G1
	aY = Fn6228(m, gA+1003852, e, q)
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
func Fn7422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	hx = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 66346
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27538
	gb = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aL
	}
	cN = al + 6718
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
	ge = m.Env.PyErr_Format(m, gd, al+124398, b)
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
	Fn7328(m, fY+66309, 242, fY+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA + 66346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA + 27538
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, bA+124398, b+32)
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
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[65])))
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
	Fn7328(m, fE+66309, ct, fE+2057)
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
	f3 = Fn7379(m, l3, l1+l2<<2, b+64, bL, b+96, l2, bG, f2+66346, bL)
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
	cN = al + 7192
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[65])))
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
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[66])))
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
	Fn7328(m, fs+66309, bp, fs+2057)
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[66])))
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
	Fn7307(m, j)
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
	Fn7328(m, er+66309, 272, er+2057)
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
	Fn7307(m, E)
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
	gQ = Fn7399(m, dH, gP)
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
	Fn7307(m, G)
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
	gZ = Fn7399(m, dX, gY)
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
	Fn7307(m, I)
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
	g8 = Fn7399(m, ea, g7)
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
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[67])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[67])))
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
	T = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[68])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[69])))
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
func Fn7603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, a4, c5, W, a5, au, a6, av, a7, c6, c7, aw, a8, ax, a9 int32
	var X, c8, c9, da, db, dc, ba, ay, az, bb, dd, bc, bd, aA, z, A int32
	var de, df, dg, dh, be, d, c, aB, bf, H, di, aC, u, dj, bg, aD int32
	var bh, aE, bi, dk, aF, j, k, I, dl, bj, dm, dn, aG, do, bk, l int32
	var dp, dq, dr, ds, dt, Y, bl, bm, du, bn, dv, J, aH, bo, aI, bp int32
	var bq, br, bs, K, bt, aJ, aK, aL, dw, dx, aM, bu, dy, aN, dz, bv int32
	var n, dA, dB, dC, dD, dE, Z, bw, bx, dF, dG, dH, by, dI, dJ, bz int32
	var dK, aa, aO, ab, dL, dM, aP, bA, dN, ac, bB, dO, dP, dQ, bC, dR int32
	var dS, dT, dU, o, dV, dW, dX, dY, dZ, ad, bD, bE, aQ, aR, r, d0 int32
	var d1, L, bF, ae, B, bG, d2, aS, d3, N, bH, bI, d4, d5, d6, bJ int32
	var f, h, bK, d7, aT, d8, O, bL, bM, d9, ea, eb, bN, p, ec, ed int32
	var aU, aV, bO, bP, bQ, bR, P, bS, C, bT, v, bU, bV, bW, bX, ee int32
	var ef, eg, af, bY, eh, ei, ag, aW, bZ, b0, b1, b2, b3, aX, b4, Q int32
	var ej, ek, D, b5, b6, b7, b8, ah, aY, b9, ca, g, cb, cc, cd, ce int32
	var cf, ai, cg, ch, q, w, ci, el, x, s, em, cj, en, eo, ep, eq int32
	var er, aZ, ck, a0, cl, es, cm, a1, cn, et, eu, a2, co, a3, ev, cp int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aj, y, R, eH, eI int32
	var S, cq, cr, cs, eJ, eK, T, ct, cu, E, cv, cw, e, i, cx, ak int32
	var cy, cz, cA, cB, cC, cD, al, cE, cF, am, cG, cH, an, cI, cJ, cK int32
	var cL, cM, cN, cO, ao, cP, cQ, cR, cS, cT, cU, t, ap, cV, cW, aq int32
	var cX, cY, U, ar, eL, eM, eN, as, cZ, c0, at, c1, c2, c3, V int32
	var eO int64
	var eP, eQ, F, G float64
	_, _ = da, eN
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	eO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	if l3 == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto j
	}
	if W == 0 {
		goto G
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto H
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 37877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27538
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, X+124398, b)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	c3 = m.G1
	Fn7462(m, c3+37846, 294, c3+1676)
	a = m.M
	V = 0
l:
	m.G0 = b + 96
	return V
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 37877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27538
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, ar+124398, b+32)
	a = m.M
	goto j
ag:
	U = z + 2
	goto i
ah:
	U = z + 3
	goto i
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	bf = b + 76
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aC = di
ai:
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	if u == 0 {
		goto aj
	}
	dj = m.G5
	if u != dj {
		goto ak
	}
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bg != 0 {
		aC = bg
		goto ai
	}
	aD = 0
	aF = aD
	j = aD
	k = aD
al:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = m.G10
	if I != dl {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G10
	if bj != dm {
		goto an
	}
	eP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_le(eP, eQ) != 0 {
		goto a
	}
b:
	bG = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[72])))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[73])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aS, d3)
	a = m.M
	if N == 0 {
		goto ao
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		f = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bH + 1
	f = N
I:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto e
	}
	bK = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[72])))
	aT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[74])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aT, d8)
	a = m.M
	if O == 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		p = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
	p = O
J:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ed = m.G12
	if ec == ed {
		goto aq
	}
	P = p
	bS = bf
	C = 0
	bT = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	v = Fn7459(m, P, bS, bT)
	a = m.M
	if C == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if v == 0 {
		goto e
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[75])))
	eg = m.Env.PyDict_SetItem(m, h, ef, v)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if eg < 0 {
		goto as
	}
	if 1073741823 < af {
		goto L
	}
	bY = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ei = m.G12
	if eh == ei {
		goto at
	}
	b3 = -2147483646
	aX = 0
	b4 = bf
	Q = f
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	D = Fn7459(m, Q, b4, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	Fn7445(m, aX)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	ah = 297
	if D == 0 {
		g = ah
		goto c
	}
	aY = 0
	Fn7495(m, D, aY, aY, aY)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		g = ah
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		g = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = ah
c:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cb
	q = g
n:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ci = *(*int32)(unsafe.Add(a, uint32(H)+88))
	el = m.G15
	if ci == w {
		e = w
		i = q
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	if x == s {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(em)+84))
	if cj&67108864 == 0 {
		goto av
	}
	en = Fn7559(m, x, s)
	a = m.M
	a2 = en
O:
	if a2 == 0 {
		e = w
		i = q
		goto d
	}
t:
	co = m.G1
	Fn7462(m, co+37846, q, co+1676)
	a = m.M
	Fn7560(m, H, b+92, b+88, b+84)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = m.G27
	if a3 != ev {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		y = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
	y = c
P:
	R = 300
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[77])))
	S = m.Env.PyUnicode_Concat(m, eI, y)
	a = m.M
	if S != 0 {
		goto ax
	}
	e = y
	i = R
d:
	cx = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aF
	if ak == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cM = m.G1
	Fn7462(m, cM+37846, i, cM+1676)
	a = m.M
	t = 0
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		V = t
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		V = t
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		V = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = t
	goto l
Q:
	ba = (2 - l2) & 3
	if ba == 0 {
		aA = l2
		goto ay
	}
	ay = l2
	az = b + 64 + l2<<2
	bb = ba
az:
	dd = *(*int32)(unsafe.Add(a, uint32(az)))
	if dd == 0 {
		U = ay
		goto i
	}
	bc = ay + 1
	bd = bb + -1
	if bd != 0 {
		ay = bc
		az = az + 4
		bb = bd
		goto az
	}
	aA = bc
ay:
	if uint32(l2+1) < 3 {
		goto m
	}
	z = aA
	A = b + 64 + aA<<2
aA:
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if de == 0 {
		U = z
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if df != 0 {
		goto aB
	}
	U = z + 1
	goto i
ad:
	db = m.G1
	dc = Fn7553(m, l3, a5, b+72, b+64, l2, W, db+37877)
	a = m.M
	if dc < 0 {
		goto j
	}
	goto Q
G:
	if l2 != 2 {
		goto af
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a9 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto m
H:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	c6 = m.G1
	c7 = Fn7553(m, l3, a5, b+72, b+64, l2, W, c6+37877)
	a = m.M
	if c7 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto Q
ae:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	goto H
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dg == 0 {
		goto ag
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dh == 0 {
		goto ah
	}
	be = z + 4
	if be != 2 {
		z = be
		A = A + 16
		goto aA
	}
	goto m
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aG:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bi + 1
aH:
	dk = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aF = u
	j = aE
	k = dk
	goto al
a:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aF
	if ao == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		t = c
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		t = c
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		t = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = c
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	ai = 297
	if h == cf {
		q = ai
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		q = ai
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		q = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = ai
	goto n
as:
	if 1073741823 < af {
		goto e
	}
	cc = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	if B != 0 {
		goto a
	}
	goto b
p:
	B = base.B2i32(ae < 1)
	goto g
E:
	if L == 0 {
		goto a
	}
	if J&2 != 0 {
		goto aJ
	}
	bF = L
aK:
	ae = bF
	goto p
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = d0 - d1
	goto E
S:
	B = base.B2i32(by < 1)
	goto g
f:
	if 0 <= r {
		B = r
		goto g
	}
	g = 296
	goto c
F:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	r = aR
	goto f
h:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if o != 0 {
		goto aM
	}
	g = 296
	goto c
am:
	du = m.G26
	if I != du {
		goto aN
	}
	if c == d {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G26
	if bn != dv {
		goto aO
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != aH {
		goto aP
	}
	K = int32(uint32(J) >> 3)
aQ:
	if K == 0 {
		goto a
	}
	if K == 1 {
		goto aL
	}
	bt = K<<2 + 8
	aJ = K
	aK = c + bt
	aL = d + bt
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = dw - dx
	if uint32(aJ) < 2 {
		L = aM
		goto E
	}
	bu = -4
	if aM == 0 {
		aJ = aJ + -1
		aK = aK + bu
		aL = aL + bu
		goto aR
	}
	L = aM
	goto E
an:
	dn = m.G26
	if bj != dn {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aG) {
		goto aS
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(F, base.F64_convert_i32_s(do*(1-aG&3))) != 0 {
		goto a
	}
	goto b
aS:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aT
	}
	if base.F64_le(F, float64(0)) != 0 {
		goto a
	}
	goto b
aT:
	bk = aG & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aU
	}
	if 1 < uint32(bk) {
		goto b
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aV:
	l = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if l != 0 {
		goto aW
	}
	g = 296
	goto c
aU:
	if bk == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aV
aW:
	dp = m.G18
	if l == dp {
		goto T
	}
	dq = m.G17
	if l == dq {
		goto T
	}
	dr = m.G5
	if l != dr {
		goto aX
	}
T:
	ds = m.G18
	Y = base.B2i32(l == ds)
aY:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		r = Y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm == 0 {
		aQ = l
		aR = Y
		goto F
	}
	r = Y
	goto f
aX:
	dt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Y = dt
	goto aY
aN:
	dF = m.G27
	if I != dF {
		goto aZ
	}
	if c == d {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G27
	if dG != dH {
		goto h
	}
	by = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if by != -1 {
		goto S
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto S
	}
	g = 296
	goto c
aO:
	dy = m.G10
	if bn != dy {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aN) {
		goto a0
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ge(G, base.F64_convert_i32_s(dz*(1-aN&3))) != 0 {
		goto a
	}
	goto b
aP:
	bo = 3
	aI = J & bo
	bp = aH & bo
	if !(uint32(aI) <= uint32(bp)) {
		ae = -1
		goto p
	}
	if !(uint32(bp) <= uint32(aI)) {
		ae = 1
		goto p
	}
	bq = 3
	br = int32(uint32(J) >> (uint(bq) % 32))
	bs = (br - int32(uint32(aH)>>(uint(bq)%32))) * (1 - aI)
	if bs != 0 {
		ae = bs
		goto p
	}
	K = br
	goto aQ
a0:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto a1
	}
	if base.F64_ge(G, float64(0)) != 0 {
		goto a
	}
	goto b
a1:
	bv = aN & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto a2
	}
	if 1 < uint32(bv) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto b
	}
a3:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if n != 0 {
		goto a4
	}
	g = 296
	goto c
a2:
	if bv == 0 {
		goto b
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto a3
a4:
	dA = m.G18
	if n == dA {
		goto U
	}
	dB = m.G17
	if n == dB {
		goto U
	}
	dC = m.G5
	if n != dC {
		goto a5
	}
U:
	dD = m.G18
	Z = base.B2i32(n == dD)
a6:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		r = Z
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx == 0 {
		aQ = n
		aR = Z
		goto F
	}
	r = Z
	goto f
a5:
	dE = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	Z = dE
	goto a6
aZ:
	dJ = m.G31
	if I != dJ {
		goto a7
	}
	if c == d {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G31
	if bz != dK {
		goto a8
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa < aO {
		goto a9
	}
	ab = aO
ba:
	if ab != 0 {
		goto bb
	}
	if aa == 0 {
		goto a
	}
	goto b
a7:
	dQ = m.G32
	if I != dQ {
		goto h
	}
	if c == d {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = m.G32
	if bC != dR {
		goto bc
	}
	dS = Fn7605(m, c, d)
	a = m.M
	B = dS
	goto g
a8:
	dO = m.G32
	if bz != dO {
		goto h
	}
	dP = Fn7604(m, c, d)
	a = m.M
	B = dP
	goto g
bb:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aP = dL - dM
	if ab < 2 {
		ac = aP
		goto V
	}
	if aP != 0 {
		ac = aP
		goto V
	}
	bA = 16
	dN = m.Env.Memcmp(m, c+bA, d+bA, ab)
	a = m.M
	ac = dN
V:
	if ac != 0 {
		goto bd
	}
	bB = aa - aO
be:
	if 1 <= bB {
		goto b
	}
	goto a
a9:
	ab = aa
	goto ba
bd:
	bB = ac
	goto be
bc:
	dT = m.G31
	if bC != dT {
		goto h
	}
	dU = Fn7606(m, c, d)
	a = m.M
	B = dU
	goto g
aM:
	dV = m.G18
	if o == dV {
		goto W
	}
	dW = m.G17
	if o == dW {
		goto W
	}
	dX = m.G5
	if o != dX {
		goto bf
	}
W:
	dY = m.G18
	ad = base.B2i32(o == dY)
bg:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = ad
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = ad
		goto f
	}
	aQ = o
	aR = ad
	goto F
bf:
	dZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ad = dZ
	goto bg
aJ:
	bF = 0 - L
	goto aK
ao:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto X
	}
	d4 = m.G22
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bI, d5)
	a = m.M
	if d6 != 0 {
		goto bh
	}
	g = 297
	goto c
X:
	bJ = Fn7469(m, aS)
	a = m.M
	if bJ != 0 {
		f = bJ
		goto I
	}
	g = 297
	goto c
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ap:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto bi
	}
	d9 = m.G22
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bM, ea)
	a = m.M
	if eb == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	bN = Fn7469(m, aT)
	a = m.M
	if bN == 0 {
		goto e
	}
	p = bN
	goto J
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
bj:
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	P = aU
	bS = b + 72
	C = aV
	bT = 2
	goto ar
at:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ + 1
bl:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	b3 = 3
	aX = aW
	b4 = b + 72
	Q = ag
	goto au
av:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+84))
	if -1 < ep {
		goto q
	}
	if -1 < cj {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if eq&1073741824 == 0 {
		goto q
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if er&64 == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aZ == 0 {
		goto bn
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ck < 1 {
		e = w
		i = q
		goto d
	}
	a0 = aZ + 16
	cl = ck
bo:
	es = *(*int32)(unsafe.Add(a, uint32(a0)))
	if es == s {
		goto t
	}
	cm = cl + -1
	if cm == 0 {
		e = w
		i = q
		goto d
	}
	a0 = a0 + 4
	cl = cm
	goto bo
q:
	eu = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	a2 = eu
	goto O
bn:
	a1 = x
bp:
	if a1 == 0 {
		goto bq
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cn != s {
		a1 = cn
		goto bp
	}
	goto t
bq:
	et = m.G24
	a2 = base.B2i32(s == et)
	goto O
aw:
	ew = m.G26
	if a3 != ew {
		goto br
	}
	ex = m.G26
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+44))
	ez = m.T0[ey].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = ez
aa:
	if aj == 0 {
		e = w
		i = 300
		goto d
	}
	y = aj
	goto P
br:
	eA = m.G10
	if a3 == eA {
		eB = m.G10
		eC = *(*int32)(unsafe.Add(a, uint32(eB)+44))
		eD = m.T0[eC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aj = eD
		goto aa
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[78])))
	eG = m.Env.PyObject_Format(m, c, eF)
	a = m.M
	aj = eG
	goto aa
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	T = Fn7459(m, eK, b+76, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if T == 0 {
		e = cs
		i = R
		goto d
	}
	E = 0
	Fn7495(m, T, E, E, E)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		e = E
		i = R
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		e = E
		i = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = E
	i = R
	goto d
}
func Fn7616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e1, b, bL, e2, aA, bM, aV, bN, aW, bO, e3, e4, aX, bP, aY, bQ int32
	var aB, e5, e6, e7, e8, e9, bR, aZ, a0, bS, fa, bT, bU, a1, S, T int32
	var fb, fc, fd, fe, bV, a2, i, bW, bX, ad, ff, a3, F, fg, bY, a4 int32
	var bZ, a5, b0, fh, a6, z, A, b1, fi, a7, fj, ae, b2, b3, fk, fl int32
	var fm, a8, a9, b4, C, fn, fo, aC, ba, b5, b6, b7, b8, b9, af, U int32
	var ca, h, cb, cc, cd, ce, ag, d, cf, fp, fq, cg, ch, ah, ci, fr int32
	var cj, bb, ck, cl, ai, fs, ft, fu, fv, bc, cm, cn, fw, fx, fy, aj int32
	var co, bd, cp, be, cq, cr, ak, al, cs, q, ct, cu, bf, fz, bg, V int32
	var am, cv, cw, cx, bh, fA, cy, cz, fB, fC, fD, cA, fE, fF, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, c, f, an, cK, fG, fH, cL, cM, bi int32
	var cN, fI, cO, bj, cP, cQ, ao, fJ, fK, fL, fM, bk, cR, cS, fN, fO int32
	var fP, bl, cT, bm, cU, cV, bn, bo, cW, cX, fQ, r, ap, cY, cZ, bp int32
	var fR, bq, aD, br, c0, c1, c2, c3, fS, c4, c5, fT, fU, fV, c6, fW int32
	var fX, c7, c8, w, e, c9, fY, fZ, da, db, bs, dc, f0, dd, bt, de int32
	var df, aq, f1, f2, f3, f4, bu, dg, dh, f5, f6, f7, aE, di, bv, dj int32
	var ar, dk, dl, s, dm, dn, f8, bw, D, do, dp, f9, ga, dq, dr, ds int32
	var dt, o, du, dv, x, bx, dw, dx, aF, dy, gb, gc, B, dz, G, dA int32
	var gd, ge, gf, gg, gh, aG, by, dB, dC, dD, dE, bz, as, dF, dG, gi int32
	var gj, W, dH, dI, dJ, dK, dL, bA, dM, dN, dO, dP, aH, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, gk, d0, d1, gl, gm, gn, bB, X, Y int32
	var Z, at, aa, d2, d3, au, d4, d5, t, u, v, d6, j, g, k, l int32
	var n, aI, d7, d8, d9, ea, eb, bC, bD, ab, bE, aJ, ec, ed, H, aK int32
	var ee, ef, eg, eh, gp, I, E, gq, ei, gr, gs, gt, gu, gv, bF, ej int32
	var ek, bG, gw, el, bH, em, gx, gy, bI, en, bJ, gz, eo, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, aL, J, av, gL, gM, aw, ep, eq int32
	var er, gN, gO, ax, es, et, ac, eu, ev, p, y, ew, aM, ex, ey, ez int32
	var eA, eB, eC, aN, eD, eE, aO, eF, eG, aP, eH, eI, eJ, eK, eL, bK int32
	var K, L, N, O, eM, eN, P, Q, R, eO, eP, eQ, eR, aQ, eS, eT int32
	var aR, eU, eV, ay, aS, gP, gQ, gR, aT, eW, eX, aU, eY, eZ, e0, az int32
	var gS int64
	_, _, _, _, _, _, _, _, _, _, _ = e7, fv, fy, fD, fM, fP, fV, f4, f7, gn, gR
	e1 = m.G0
	b = e1 - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	bL = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e2
	gS = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gS
	if l3 == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto I
	}
	bM = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto J
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB + 37115
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB + 27538
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aB+124398, b+144)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aU == 0 {
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto n
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	e0 = m.G1
	Fn7462(m, e0+37084, 388, e0+1676)
	a = m.M
	az = 0
h:
	m.G0 = b + 240
	return az
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aT == 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eW {
		goto g
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eX
	if eX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS + 37115
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aS + 27538
	gP = m.G15
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, aS+124398, b+176)
	a = m.M
	goto f
ax:
	ay = S + 2
	goto d
ay:
	ay = S + 3
	goto d
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	i = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bW
	bX = b + 220
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	a3 = ff
az:
	F = *(*int32)(unsafe.Add(a, uint32(a3)))
	if F == 0 {
		goto aA
	}
	fg = m.G5
	if F != fg {
		goto aB
	}
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bY != 0 {
		a3 = bY
		goto az
	}
	a4 = 0
	a6 = a4
	z = a4
	A = a4
aC:
	b1 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[72])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[81])))
	fj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fi, a7, fj)
	a = m.M
	if ae == 0 {
		goto aD
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	C = ae
aF:
	fn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fo = m.G12
	if fn == fo {
		goto aG
	}
	b9 = -2147483647
	af = C
	U = 0
	ca = bX
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	h = Fn7459(m, af, ca, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	if U == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
	d = 390
	if h == ag {
		ap = ag
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fp = m.G13
	if cf == fp {
		goto aI
	}
	fq = m.G14
	if cf != fq {
		goto aJ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cg != 2 {
		ai = cg
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		cj = ch
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ci + 1
	fr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = fr
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	bb = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ck <= 1073741823 {
		be = bb
		cq = ah
		cr = ck
		goto M
	}
	ak = bb
	al = ah
N:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if cs <= 1073741823 {
		goto aL
	}
	c = ak
	f = al
	an = b + 236
j:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fG = m.G13
	if cK == fG {
		goto aM
	}
	fH = m.G14
	if cK != fH {
		goto aN
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cL != 2 {
		ao = cL
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cN {
		cO = cM
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cN + 1
	fI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = fI
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cP <= 1073741823 {
		cV = cP
		bn = bj
		goto P
	}
	bo = bj
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto R
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	w = fQ
	e = bo
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G13
	if c9 == fY {
		goto aQ
	}
	fZ = m.G14
	if c9 != fZ {
		goto aR
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if da != 2 {
		aq = da
		goto S
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dc {
		dd = db
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dc + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = f0
aS:
	bt = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < de {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = de + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	ar = bs
T:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		o = ar
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl == 0 {
		ds = c
		dt = ar
		goto U
	}
	o = ar
k:
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < du {
		goto V
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dv
	if dv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	x = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	dw = 391
	dx = Fn7587(m, e, a2)
	a = m.M
	if bx <= dx {
		goto aU
	}
	j = o
	g = bx
	k = e
	l = x
	n = dw
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aI == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d9
	if g == d9 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bC = k
	bD = l
	ab = n
	bE = j
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aJ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	aK = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aK == H {
		goto s
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto s
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	gp = m.G15
	if eh == eg {
		p = H
		y = ab
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	E = *(*int32)(unsafe.Add(a, uint32(gp)))
	if I == E {
		goto t
	}
	gq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(gq)+84))
	if ei&67108864 == 0 {
		goto aW
	}
	gr = Fn7559(m, I, E)
	a = m.M
	bI = gr
W:
	if bI == 0 {
		p = H
		y = ab
		goto c
	}
t:
	en = m.G1
	Fn7462(m, en+37084, ab, en+1676)
	a = m.M
	Fn7560(m, ad, b+236, b+232, b+228)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gz = m.G27
	if bJ != gz {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		J = i
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eo + 1
	J = i
X:
	av = 398
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[82])))
	aw = m.Env.PyUnicode_Concat(m, gM, J)
	a = m.M
	if aw != 0 {
		goto aY
	}
	p = J
	y = av
c:
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = a6
	if aM == 0 {
		goto u
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ex {
		goto u
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ey
	if ey != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto v
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eA
	if eA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aN == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aO == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aP == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eH {
		goto z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eI
	if eI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if p == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto A
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eK
	if eK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	eL = m.G1
	Fn7462(m, eL+37084, y, eL+1676)
	a = m.M
	bK = 0
	if bE == bK {
		P = bK
		Q = bC
		R = bD
		goto B
	}
	K = bK
	L = bC
	N = bD
	O = bE
l:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		P = K
		Q = L
		R = N
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		P = K
		Q = L
		R = N
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = K
	Q = L
	R = N
B:
	if Q == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eO {
		goto C
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eP
	if eP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aQ == 0 {
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto E
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	if eT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aR == 0 {
		az = P
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		az = P
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		az = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	az = P
	goto h
Y:
	bR = (2 - l2) & 3
	if bR == 0 {
		a1 = l2
		goto aZ
	}
	aZ = l2
	a0 = b + 208 + l2<<2
	bS = bR
a0:
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fa == 0 {
		ay = aZ
		goto d
	}
	bT = aZ + 1
	bU = bS + -1
	if bU != 0 {
		aZ = bT
		a0 = a0 + 4
		bS = bU
		goto a0
	}
	a1 = bT
aZ:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = a1
	T = b + 208 + a1<<2
a1:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if fb == 0 {
		ay = S
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fc != 0 {
		goto a2
	}
	ay = S + 1
	goto d
au:
	e8 = m.G1
	e9 = Fn7553(m, l3, bM, b+216, b+208, l2, aA, e8+37115)
	a = m.M
	if e9 < 0 {
		goto f
	}
	goto Y
I:
	if l2 != 2 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	goto i
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aW
	e3 = m.G1
	e4 = Fn7553(m, l3, bM, b+216, b+208, l2, aA, e3+37115)
	a = m.M
	if e4 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto Y
av:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aV
	goto J
a2:
	fd = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fd == 0 {
		goto ax
	}
	fe = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fe == 0 {
		goto ay
	}
	bV = S + 4
	if bV != 2 {
		S = bV
		T = T + 16
		goto a1
	}
	goto i
aB:
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ + 1
a7:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b0 + 1
a8:
	fh = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	a6 = F
	z = a5
	A = fh
	goto aC
b:
	d6 = 0
	j = d6
	g = t
	k = d6
	l = u
	n = v
	goto a
aD:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto Z
	}
	fk = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, b3, fl)
	a = m.M
	if fm != 0 {
		goto a9
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a8
	t = a8
	u = a8
	v = 390
	goto b
Z:
	a9 = Fn7469(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a9
	if a9 != 0 {
		C = a9
		goto aF
	}
	b4 = 0
	t = b4
	u = b4
	v = 390
	goto b
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b5 + 1
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b6 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aC
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	b9 = 2
	af = aC
	U = ba
	ca = b + 216
	goto aH
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto ab
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	au = 0
	if aa == au {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d4 {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d5
	if d5 != 0 {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	j = X
	g = Y
	k = Z
	l = au
	n = d
	goto a
bc:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bp
	fR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	aD = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aD
	if aD == bp {
		c0 = bp
		goto bd
	}
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if br != 0 {
		goto be
	}
	c0 = 1
bd:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		goto ad
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	c3 = 0
	fS = Fn7570(m)
	a = m.M
	if fS != 0 {
		t = c
		u = c3
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	c4 = m.G1
	if aD != 0 {
		goto bf
	}
	c5 = 27538
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c4 + c5
	fT = m.G9
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, c4+52812, b+80)
	a = m.M
	t = c
	u = c3
	v = d
	goto b
e:
	t = ap
	u = 0
	v = d
	goto b
ae:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	c = cH
	f = cI
	an = cJ
	goto j
aL:
	cE = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	cF = b + 236
	if cE != 0 {
		c = ak
		f = al
		an = cF
		goto j
	}
	cG = h
	cH = ak
	cI = al
	cJ = cF
	goto ae
aJ:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	if q == 0 {
		ap = ag
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	fz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	V = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	if V == bf {
		cv = bf
		goto bh
	}
	am = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if am != 0 {
		goto bi
	}
	cv = 1
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bh
	fA = Fn7570(m)
	a = m.M
	if fA != 0 {
		ap = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cy = m.G1
	if V != 0 {
		goto bj
	}
	cz = 27538
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy + cz
	fB = m.G9
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, cy+52812, b+128)
	a = m.M
	t = bh
	u = 0
	v = d
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
	ak = be
	al = cq
	goto N
bl:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = co + 1
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cp {
		ak = bd
		al = aj
		goto N
	}
	be = bd
	cq = aj
	cr = cp
	goto M
L:
	if ai < 3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	fs = m.G1
	ft = m.G9
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+124482, b+96)
	a = m.M
	t = ag
	u = 0
	v = d
	goto b
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cl == 2 {
		goto bl
	}
	ai = cl
	goto L
bn:
	bc = 0
	if ai < bc {
		ap = bc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	cm = m.G1
	if ai != 0 {
		goto bo
	}
	cn = 27538
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm + cn
	fw = m.G9
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cm+52812, b+112)
	a = m.M
	t = bc
	u = 0
	v = d
	goto b
bo:
	cn = 124857
	goto bp
bi:
	cA = 0
	fE = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	fF = Fn7568(m, fE)
	a = m.M
	if fF < cA {
		t = am
		u = cA
		v = d
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if cB <= 1073741823 {
		goto bq
	}
	c = am
	f = V
	an = b + 228
	goto j
bj:
	cz = 124857
	goto bk
bq:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	cD = b + 228
	if cC == 0 {
		cG = q
		cH = am
		cI = V
		cJ = cD
		goto ae
	}
	c = am
	f = V
	an = cD
	goto j
aN:
	r = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if r != 0 {
		goto bc
	}
	ap = c
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cV + 1
	bo = bn
	goto Q
br:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bl
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cT {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cT + 1
bs:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cU {
		bo = bm
		goto Q
	}
	cV = cU
	bn = bm
	goto P
O:
	if ao < 3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fJ = m.G1
	fK = m.G9
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+124482, b+48)
	a = m.M
	t = c
	u = 0
	v = d
	goto b
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ == 2 {
		goto br
	}
	ao = cQ
	goto O
bt:
	bk = 0
	if ao < bk {
		t = c
		u = bk
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cR = m.G1
	if ao != 0 {
		goto bu
	}
	cS = 27538
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR + cS
	fN = m.G9
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, cR+52812, b+64)
	a = m.M
	t = c
	u = bk
	v = d
	goto b
bu:
	cS = 124857
	goto bv
be:
	c6 = 0
	fW = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	fX = Fn7568(m, fW)
	a = m.M
	if c6 <= fX {
		goto bw
	}
	X = 0
	Y = c
	Z = c6
	at = br
	aa = r
	goto F
bf:
	c5 = 124857
	goto bg
bw:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	w = aD
	e = br
	goto aP
ai:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto aj
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	gk = Fn7570(m)
	a = m.M
	if gk != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dX
	d0 = m.G1
	if D != 0 {
		goto by
	}
	d1 = 27538
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0 + d1
	gl = m.G9
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, d0+52812, b+32)
	a = m.M
bx:
	bB = 0
	if D != 0 {
		X = w
		Y = bB
		Z = e
		at = D
		aa = bB
		goto F
	}
	j = w
	g = bB
	k = e
	l = 0
	n = d
	goto a
U:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	o = dt
	goto k
aR:
	s = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if s != 0 {
		goto bA
	}
	j = w
	g = c
	k = e
	l = 0
	n = d
	goto a
bB:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = di + 1
bC:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bv
	dj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dj {
		ar = aE
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dj + 1
	ar = aE
	goto T
S:
	if aq < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f1 = m.G1
	f2 = m.G9
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, f1+124482, b)
	a = m.M
	j = w
	g = c
	k = e
	l = 0
	n = d
	goto a
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if df == 2 {
		goto bB
	}
	aq = df
	goto S
bD:
	bu = 0
	if aq < bu {
		j = w
		g = c
		k = e
		l = bu
		n = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	dg = m.G1
	if aq != 0 {
		goto bE
	}
	dh = 27538
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg + dh
	f5 = m.G9
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, dg+52812, b+16)
	a = m.M
	j = w
	g = c
	k = e
	l = bu
	n = d
	goto a
bE:
	dh = 124857
	goto bF
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(f8)+112))
	D = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if D == 0 {
		dX = 0
		goto ai
	}
	do = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = do
	if do == 0 {
		dX = 1
		goto ai
	}
	dp = 0
	f9 = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ga = Fn7568(m, f9)
	a = m.M
	if ga < dp {
		X = w
		Y = dp
		Z = e
		at = D
		aa = s
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dq {
		o = D
		goto k
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dr
	if dr != 0 {
		o = D
		goto k
	}
	ds = s
	dt = D
	goto U
aU:
	if dx == 0 {
		goto al
	}
	aF = 0
	dy = Fn7587(m, x, a2)
	a = m.M
	if aF <= dy {
		goto bG
	}
	j = o
	g = aF
	k = e
	l = x
	n = dw
	goto a
am:
	j = o
	g = dW
	k = e
	l = x
	n = 394
	goto a
al:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dO + 1
bH:
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a6
	if aH == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	if z == 0 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if A == 0 {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	K = i
	L = e
	N = x
	O = o
	goto l
bG:
	if dy == 0 {
		goto al
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[73])))
	B = Fn7458(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
	dz = 392
	if B == 0 {
		j = o
		g = aF
		k = e
		l = x
		n = dz
		goto a
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = G
	if G == 0 {
		dW = aF
		goto am
	}
	dA = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[83])))
	gf = m.Env.PyDict_SetItem(m, G, ge, a2)
	a = m.M
	if gf < dA {
		dW = dA
		goto am
	}
	gg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gh = m.G12
	if gg == gh {
		goto bI
	}
	bz = 0
	as = B
	dF = -2147483646
	dG = bX
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = G
	W = Fn7459(m, as, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	Fn7445(m, bz)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if W != 0 {
		goto bK
	}
	j = o
	g = dJ
	k = e
	l = x
	n = dz
	goto a
bI:
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aG
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	bz = by
	as = aG
	dF = 3
	dG = b + 216
	goto bJ
bK:
	bA = 0
	Fn7495(m, W, bA, bA, bA)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	bC = e
	bD = x
	ab = 392
	bE = o
	goto aV
by:
	d1 = 124857
	goto bz
aW:
	gs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+84))
	if -1 < gt {
		goto m
	}
	if -1 < ei {
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gu&1073741824 == 0 {
		goto m
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if gv&64 == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bF == 0 {
		goto bN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if ej < 1 {
		p = H
		y = ab
		goto c
	}
	ek = ej
	bG = bF + 16
bO:
	gw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gw == E {
		goto t
	}
	el = ek + -1
	if el == 0 {
		p = H
		y = ab
		goto c
	}
	ek = el
	bG = bG + 4
	goto bO
m:
	gy = m.Env.PyErr_GivenExceptionMatches(m, I, E)
	a = m.M
	bI = gy
	goto W
bN:
	bH = I
bP:
	if bH == 0 {
		goto bQ
	}
	em = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if em != E {
		bH = em
		goto bP
	}
	goto t
bQ:
	gx = m.G24
	bI = base.B2i32(E == gx)
	goto W
aX:
	gA = m.G26
	if bJ != gA {
		goto bR
	}
	gB = m.G26
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
	gD = m.T0[gC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aL = gD
ar:
	if aL == 0 {
		p = H
		y = 398
		goto c
	}
	J = aL
	goto X
bR:
	gE = m.G10
	if bJ == gE {
		gF = m.G10
		gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
		gH = m.T0[gG].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aL = gH
		goto ar
	}
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[78])))
	gK = m.Env.PyObject_Format(m, i, gJ)
	a = m.M
	aL = gK
	goto ar
aY:
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto as
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aw
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ax = Fn7459(m, gO, b+220, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < es {
		goto at
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = et
	if et != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	if ax == 0 {
		p = er
		y = av
		goto c
	}
	ac = 0
	Fn7495(m, ax, ac, ac, ac)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eu {
		p = ac
		y = av
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ev
	if ev != 0 {
		p = ac
		y = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	p = ac
	y = av
	goto c
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gk = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27538
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ax+124398, b)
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
	Fn8545(m, eT+107722, 899, eT+1635)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU + 27538
	gh = m.G15
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aU+124398, b+32)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e8
	bK = 901
	e9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[88])))
	N = Fn8530(m, e9, b+64, 1, u, u)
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
	Fn8545(m, ey+107722, Z, ey+1635)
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
	e1 = Fn8649(m, l3, bz, b+64, b+88, l2, aw, e0+109564)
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
	eW = Fn8649(m, l3, bz, b+64, b+88, l2, aw, eV+109564)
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[87])))
	d = Fn8531(m, N, fb)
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
	bP = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[89])))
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
	x = Fn8538(m, w, ay, az)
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
	fi = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[90])))
	bb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[91])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[92])))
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
	b6 = Fn8548(m, bb)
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
	cc = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[93])))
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
	r = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[94])))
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
	ah = Fn8538(m, ag, cG, cH)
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
	fX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[90])))
	bo = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[91])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[95])))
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
	fE = Fn8658(m, D, d)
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
	Fn8545(m, aE+107722, 909, aE+1635)
	a = m.M
	Fn8678(m, af, b+108, b+100, b+104)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[90])))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[91])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[96])))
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
	c1 = Fn8548(m, bl)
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
	al = Fn8538(m, E, aG, aF)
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
	bq = Fn8548(m, bo)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	f7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[98])))
	f8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[90])))
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	bt = Fn8535(m, an+893792, bs, f6, bs, f7, f8, f9)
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
	I = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[100])))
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
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[101])))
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
func Fn10836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eF = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	g2 = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 62554
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 27538
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ao+124398, b+48)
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
	Fn10755(m, eD+62527, 89, eD+3402)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 62554
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL + 27538
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, aL+124398, b+80)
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
	bC = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[104])))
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
	Fn10755(m, eq+62527, Q, eq+3402)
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
	eM = Fn10802(m, l3, bs, b+104, b+120, l2, an, eL+62554)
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
	eH = Fn10802(m, l3, bs, b+104, b+120, l2, an, eG+62554)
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
	bS = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[105])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[106])))
	aX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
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
	bJ = Fn10834(m, e5)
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
	aY = Fn10757(m, aX)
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
	fj = m.Env.PyErr_Format(m, fi, fg+65605, b)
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
	fw = m.Env.PyErr_Format(m, fv, ft+65605, b+16)
	a = m.M
	e = 0
	f = c
	g = V
	h = 94
	goto a
a0:
	fp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[108])))
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b7 {
		c = a1
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b7 + 1
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[108])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[109])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[110])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[111])))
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
	f7 = m.Env.PyErr_Format(m, f6, f4+124702, b+32)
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
	j = Fn10797(m, i, a7, a7)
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
	cD = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[112])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[106])))
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[107])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[106])))
	bg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[113])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[114])))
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
	N = Fn10750(m, ag, do, dn)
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
	cK = Fn10834(m, gn)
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
	gr = Fn10837(m, b+136)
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
	gP = Fn10805(m, H, x)
	a = m.M
	bm = gP
al:
	if bm == 0 {
		r = aB
		goto e
	}
L:
	dX = m.G1
	Fn10755(m, dX+62527, 98, dX+3402)
	a = m.M
	Fn10807(m, ab, b+136, b+140, b+132)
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
	aj = Fn10750(m, I, aD, aC)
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
	Fn10808(m, aj)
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
	cZ = Fn10757(m, bf)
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
	c3 = Fn10757(m, bg)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[114])))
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
func Fn11639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dp
	g2 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 93776
	dz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	at = I + 6718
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
	av = I + 27538
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, I+124398, c)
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
	Fn11507(m, dn+91662, 151, dn+2541)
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
	Fn11507(m, dc+91662, e, dc+2541)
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
	ar = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[117])))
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
	dr = Fn11625(m, l3, l1+l2<<2, c+56, d, c+72, l2, Z, dq+93776, 1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 93776
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R + 7192
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R + 124857
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, R+124398, c+32)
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
	at = I + 7192
	goto X
Y:
	au = 1
	goto Z
aa:
	av = I + 124857
	goto ab
ac:
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[118])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[118])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[122])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[119])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[119])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[119])))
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
	af = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[120])))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		h = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[120])))
	h = d5
j:
	d6 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[121])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[121])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[122])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[123])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[123])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[124])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[124])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[125])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[125])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[126])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[126])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[127])))
	e4 = m.G5
	r = Fn11640(m, d, e3, e4)
	a = m.M
	if r == 0 {
		e = 161
		goto a
	}
	e5 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[127])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[128])))
	fb = m.G5
	s = Fn11640(m, d, fa, fb)
	a = m.M
	if s == 0 {
		e = 162
		goto a
	}
	fc = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[128])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[129])))
	fi = m.G5
	t = Fn11640(m, d, fh, fi)
	a = m.M
	if t == 0 {
		e = 163
		goto a
	}
	fj = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[129])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[130])))
	fp = m.G5
	u = Fn11640(m, d, fo, fp)
	a = m.M
	if u == 0 {
		e = 164
		goto a
	}
	fq = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[130])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[131])))
	fw = m.G5
	v = Fn11640(m, d, fv, fw)
	a = m.M
	if v == 0 {
		e = 165
		goto a
	}
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[131])))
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[132])))
	fD = m.G5
	w = Fn11640(m, d, fC, fD)
	a = m.M
	if w == 0 {
		e = 166
		goto a
	}
	fE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[132])))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[133])))
	fK = m.G5
	x = Fn11640(m, d, fJ, fK)
	a = m.M
	if x == 0 {
		e = 167
		goto a
	}
	fL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[133])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[134])))
	fR = m.G5
	y = Fn11640(m, d, fQ, fR)
	a = m.M
	if y == 0 {
		e = 168
		goto a
	}
	fS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[134])))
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
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[135])))
	fY = m.G5
	z = Fn11640(m, d, fX, fY)
	a = m.M
	if z == 0 {
		e = 169
		goto a
	}
	fZ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[135])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[136])))
	f5 = m.G5
	A = Fn11640(m, d, f4, f5)
	a = m.M
	if A == 0 {
		e = 170
		goto a
	}
	f6 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[136])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[137])))
	gc = m.G5
	B = Fn11640(m, d, gb, gc)
	a = m.M
	if B == 0 {
		e = 171
		goto a
	}
	gd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[137])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[138])))
	gj = m.G5
	C = Fn11640(m, d, gi, gj)
	a = m.M
	if C == 0 {
		e = 172
		goto a
	}
	gk = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[138])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[139])))
	gr = m.G5
	D = Fn11640(m, d, gq, gr)
	a = m.M
	if D == 0 {
		e = 173
		goto a
	}
	gs = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[139])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[140])))
	gy = m.G18
	E = Fn11640(m, d, gx, gy)
	a = m.M
	if E == 0 {
		e = 174
		goto a
	}
	gz = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[140])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[141])))
	gF = m.G5
	F = Fn11640(m, d, gE, gF)
	a = m.M
	if F == 0 {
		e = 175
		goto a
	}
	gG = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[141])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[142])))
	gM = m.G5
	G = Fn11640(m, d, gL, gM)
	a = m.M
	if G == 0 {
		e = 176
		goto a
	}
	gN = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[142])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[143])))
	gT = m.G18
	H = Fn11640(m, d, gS, gT)
	a = m.M
	if H == 0 {
		e = 177
		goto a
	}
	gU = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[143])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[144])))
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
