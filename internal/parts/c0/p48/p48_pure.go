//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p47"
	"unsafe"
)

func Fn2388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, hq, b, aW, aX, c2, bW, c3, bX, c4, bY, c5, bZ, c6, b0, c7 int32
	var b1, c8, b2, c9, b3, hr, hs, b4, da, b5, db, b6, dc, b7, dd, b8 int32
	var de, b9, df, ca, dg, aY, ht, hu, hv, cb, hw, hx, dh, di, cc, cd int32
	var hy, ce, cf, aa, ab, hz, hA, hB, hC, dj, N, O, P, Q, dk, h int32
	var s, cg, hD, dl, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, aZ int32
	var dm, t, hP, dn, a0, hQ, hR, hS, do, I, hT, hU, dp, hV, hW, dq int32
	var dr, ds, dt, du, ch, dv, dw, dx, dy, c, hX, hY, hZ, h0, h1, dz int32
	var dA, dB, h2, ci, dC, a1, h3, h4, h5, dD, ac, h6, h7, n, dE, dF int32
	var h8, h9, dG, a2, dH, ia, dI, ib, ic, id, cj, a3, dJ, dK, dL, dM int32
	var ie, ig, ih, ii, dN, dO, dP, ij, ck, dQ, a4, ik, il, im, dR, ad int32
	var in, io, o, dS, dT, ip, iq, dU, a5, dV, ir, dW, is, it, iu, cl int32
	var a6, dX, dY, dZ, d0, iv, iw, ix, iy, d1, d2, d3, iz, cm, d4, a7 int32
	var iA, iB, iC, d5, ae, iD, iE, p, d6, d7, iF, iG, d8, a8, d9, iH int32
	var ea, iI, iJ, iK, cn, a9, eb, ec, ed, ee, iL, iM, iN, iO, ef, eg int32
	var eh, iP, co, ei, ba, iQ, iR, iS, ej, af, iT, iU, q, ek, el, iV int32
	var iW, em, bb, en, iX, eo, iY, iZ, i0, cp, bc, ep, eq, er, es, cq int32
	var i1, i2, g, et, eu, ev, i3, cr, i4, aA, ew, ex, i5, i6, i7, ey int32
	var u, i8, ez, i9, eA, ja, jb, v, aB, eB, eC, jc, jd, cs, ct, eD int32
	var eE, eF, eG, aC, eH, eI, ag, je, jf, eJ, bd, eK, eL, eM, eN, eO int32
	var eP, eQ, aD, jg, jh, f, eR, eS, eT, ji, cu, jj, aE, eU, eV, jk int32
	var jl, jm, eW, w, jn, eX, jo, eY, jp, jq, x, eZ, e0, jr, js, cv int32
	var cw, e1, e2, e3, e4, aF, e5, e6, ah, e7, d, e8, e9, fa, fb, fc int32
	var cx, jt, ju, ai, fd, fe, e, ff, fg, fh, cy, jv, fi, jw, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, be, j, fj, jH, jI, bf, jJ, jK int32
	var jL, jM, jN, jO, y, aG, cz, jP, jQ, r, fk, fl, jR, bg, jS, jT int32
	var jU, fm, J, cA, jV, jW, jX, fn, jY, jZ, j0, bh, cB, cC, cD, fo int32
	var fp, i, fq, fr, fs, ft, fu, fv, fw, fx, j1, fy, j2, fz, j3, j4 int32
	var R, fA, fB, fC, fD, j5, bi, j6, z, fE, fF, j7, j8, j9, fG, fH int32
	var fI, ka, kb, kc, fJ, K, kd, fK, ke, fL, kf, kg, A, fM, fN, kh int32
	var ki, cE, cF, fO, fP, fQ, fR, aj, aH, fS, fT, fU, bj, fV, fW, fX int32
	var fY, fZ, f0, B, kj, f1, kk, f2, kl, km, C, f3, f4, kn, ko, cG int32
	var cH, f5, f6, f7, f8, aI, ak, f9, ga, gb, bk, gc, gd, ge, gf, gg int32
	var gh, gi, gj, cI, al, am, an, ao, ap, aq, ar, cJ, gk, gl, gm, bl int32
	var bm, bn, bo, gn, gp, gq, cK, cL, cM, gr, gs, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, gt, gu, k, l, gv, D, E, F, G, H int32
	var gw, gx, gy, cN, cO, cP, cQ, gz, gA, gB, cR, cS, cT, bA, cU, cV int32
	var cW, cX, cY, gC, gD, as, at, au, av, aw, ax, ay, gE, gF, aJ, aK int32
	var aL, aM, aN, aO, bB, bC, bD, bE, bF, bG, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, S, T, U, az, V, gO, cZ, aP, aQ, aR, aS, aT, gP, gQ int32
	var W, X, Y, Z, gR, gS, gT, gU, gV, gW, L, bH, gX, gY, bI, gZ int32
	var g0, bJ, g1, g2, bK, g3, g4, bL, g5, g6, bM, g7, g8, bN, g9, ha int32
	var aU, bO, kp, kq, kr, bP, hb, hc, bQ, hd, he, bR, hf, hg, bS, hh int32
	var hi, bT, hj, hk, bU, hl, hm, bV, hn, ho, hp, aV int32
	var c0, ks, kt, ku, kv int64
	var kw, kx float64
	_, _ = hv, kr
	c1 = 0
	hq = m.G0
	b = hq - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	aW = m.G1
	ks = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kv
	if l3 == c1 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto g
	}
	if aX == 0 {
		goto U
	}
	c2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a7
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 51037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 24710
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, aY+98279, b)
	a = m.M
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ == 0 {
		goto u
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hd {
		goto u
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = he
	if he != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
u:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bR == 0 {
		goto v
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hf {
		goto v
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hg
	if hg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
v:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bS == 0 {
		goto w
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hh {
		goto w
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hi
	if hi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
w:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bT == 0 {
		goto x
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hj {
		goto x
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hk
	if hk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
x:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bU == 0 {
		goto y
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hl {
		goto y
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hm
	if hm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
y:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bV == 0 {
		goto z
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hn {
		goto z
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ho
	if ho != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
z:
	hp = m.G1
	Fn1958(m, hp+51003, 910, hp+1003)
	a = m.M
	aV = 0
i:
	m.G0 = b + 144
	return aV
g:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bP == 0 {
		goto h
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hb {
		goto h
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hc
	if hc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO + 51037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bO + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO + 24710
	kp = m.G10
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, bO+98279, b+32)
	a = m.M
	goto g
ba:
	aU = ab + 2
	goto c
bb:
	aU = ab + 3
	goto c
bc:
	aU = l2 + cd
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hD = m.G17
	if cg != hD {
		goto bd
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		t = s
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dl + 1
	t = s
ab:
	hP = m.G1
	dn = 0
	a0 = m.Env.PyObject_Repr(m, dk)
	a = m.M
	if a0 == dn {
		goto ac
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[4])))
	hR = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	hS = m.G17
	if hR == hS {
		I = a0
		goto be
	}
	do = Fn2310(m, a0, hQ)
	a = m.M
	if do == 0 {
		goto ac
	}
	I = do
be:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	dp = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	hV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dr = 25
	ds = 31
	dt = 2
	du = 7
	ch = Fn2311(m, b+132, 3, hV+hW+1, dq<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dq)>>(uint(dt)%32))&du|(dp<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dp)>>(uint(dt)%32))&du))
	a = m.M
	if ch != 0 {
		goto bf
	}
	gA = I
	gB = 0
bg:
	cR = 0
	cS = gA
	cT = cR
	bA = t
	cU = gB
	cV = dn
	cW = cR
	cX = 911
	cY = cR
bh:
	gC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gC {
		goto ad
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gD
	if gD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ad:
	if cS == 0 {
		aJ = cT
		aK = cU
		aL = cV
		aM = cW
		aN = cX
		aO = cY
		goto A
	}
	as = cS
	at = cT
	au = cU
	av = cV
	aw = cW
	ax = cX
	ay = cY
B:
	gE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gE {
		aJ = at
		aK = au
		aL = av
		aM = aw
		aN = ax
		aO = ay
		goto A
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gF
	if gF != 0 {
		aJ = at
		aK = au
		aL = av
		aM = aw
		aN = ax
		aO = ay
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aJ = at
	aK = au
	aL = av
	aM = aw
	aN = ax
	aO = ay
A:
	if aK == 0 {
		S = aJ
		T = aL
		U = aM
		az = aN
		V = aO
		goto d
	}
	bB = aJ
	bC = aK
	bD = aL
	bE = aM
	bF = aN
	bG = aO
bi:
	gG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gG {
		S = bB
		T = bD
		U = bE
		az = bF
		V = bG
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gH
	if gH != 0 {
		S = bB
		T = bD
		U = bE
		az = bF
		V = bG
		goto d
	}
	gI = bB
	gJ = bC
	gK = bD
	gL = bE
	gM = bF
	gN = bG
bj:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	S = gI
	T = gK
	U = gL
	az = gM
	V = gN
d:
	gO = m.G1
	Fn1958(m, gO+51003, az, gO+1003)
	a = m.M
	cZ = 0
	if S == cZ {
		W = cZ
		X = T
		Y = U
		Z = V
		goto C
	}
	aP = cZ
	aQ = S
	aR = T
	aS = U
	aT = V
ae:
	gP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gP {
		W = aP
		X = aR
		Y = aS
		Z = aT
		goto C
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gQ
	if gQ != 0 {
		W = aP
		X = aR
		Y = aS
		Z = aT
		goto C
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	W = aP
	X = aR
	Y = aS
	Z = aT
C:
	if Z == 0 {
		goto D
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gR {
		goto D
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gS
	if gS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if Y == 0 {
		goto E
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gT {
		goto E
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gU
	if gU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if X == 0 {
		L = W
		goto k
	}
	gV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gV {
		L = W
		goto k
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gW
	if gW != 0 {
		L = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = W
k:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bH == 0 {
		goto F
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gX {
		goto F
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gY
	if gY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
F:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bI == 0 {
		goto G
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gZ {
		goto G
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g0
	if g0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bJ == 0 {
		goto H
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g1 {
		goto H
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g2
	if g2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bK == 0 {
		goto I
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto I
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL == 0 {
		goto J
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g5 {
		goto J
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g6
	if g6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == 0 {
		goto K
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g7 {
		goto K
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g8
	if g8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
K:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bN == 0 {
		aV = L
		goto i
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g9 {
		aV = L
		goto i
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ha
	if ha != 0 {
		aV = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	aV = L
	goto i
af:
	dh = 3
	di = l2 & dh
	if di == dh {
		cf = l2
		goto bk
	}
	cc = b + 96 + l2<<2
	cd = 0
bl:
	hy = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hy == 0 {
		goto bc
	}
	ce = cd + 1
	if di^ce != 3 {
		cc = cc + 4
		cd = ce
		goto bl
	}
	cf = l2 + ce
bk:
	if uint32(l2+-4) < 3 {
		goto j
	}
	aa = b + 96 + cf<<2
	ab = cf
bm:
	hz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hz == 0 {
		aU = ab
		goto c
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if hA != 0 {
		goto bn
	}
	aU = ab + 1
	goto c
a7:
	cb = 0
	hw = m.G1
	hx = Fn2256(m, l3, c2, b+64, cb, b+96, l2, aX, hw+51037, cb)
	a = m.M
	if hx < cb {
		goto g
	}
	goto af
U:
	if l2 != 7 {
		goto a9
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = da + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < db {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = db + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dc {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dc + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dd {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dd + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	de = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = de + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < df {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = df + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	goto j
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c9 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = 0
	hr = m.G1
	hs = Fn2256(m, l3, c2, b+64, b3, b+96, l2, aX, hr+51037, b3)
	a = m.M
	if hs < b3 {
		goto g
	}
	if 6 < uint32(l2) {
		goto j
	}
	goto af
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c8 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	goto V
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	goto W
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c6 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	goto X
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c5 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	goto Y
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c4 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	goto Z
a8:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c3 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	goto aa
bn:
	hB = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if hB == 0 {
		goto ba
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if hC == 0 {
		goto bb
	}
	dj = ab + 4
	if dj != 7 {
		aa = aa + 16
		ab = dj
		goto bm
	}
	goto j
bd:
	hE = m.G36
	if cg != hE {
		goto bC
	}
	hF = m.G36
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aZ = hH
ag:
	if aZ != 0 {
		t = aZ
		goto ab
	}
	dm = m.G1
	Fn1958(m, dm+51003, 911, dm+1003)
	a = m.M
	L = 0
	goto k
bC:
	hI = m.G35
	if cg == hI {
		hJ = m.G35
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)+44))
		hL = m.T0[hK].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		aZ = hL
		goto ag
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[4])))
	hO = m.Env.PyObject_Format(m, s, hN)
	a = m.M
	aZ = hO
	goto ag
ac:
	gz = 0
	gA = gz
	gB = gz
	goto bg
bf:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto bD
	}
	cK = 0
	cL = ch
	cM = 911
aj:
	gr = 0
	bp = cK
	bq = cL
	br = gr
	bs = cM
	bt = gr
L:
	bu = bp
	bv = bq
	bw = 0
	bx = br
	by = bs
	bz = bt
bE:
	gt = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gt {
		S = bu
		T = bw
		U = bx
		az = by
		V = bz
		goto d
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gu
	if gu != 0 {
		S = bu
		T = bw
		U = bx
		az = by
		V = bz
		goto d
	}
	gI = bu
	gJ = bv
	gK = bw
	gL = bx
	gM = by
	gN = bz
	goto bj
M:
	cQ = 0
	as = cN
	at = c
	au = cO
	av = cQ
	aw = cQ
	ax = cP
	ay = cQ
	goto B
ak:
	cN = gx
	cO = 0
	cP = gy
	goto M
b:
	gw = m.G1
	Fn1958(m, gw+51003, E, gw+1003)
	a = m.M
	aP = 0
	aQ = D
	aR = F
	aS = G
	aT = H
	goto ae
a:
	gv = 0
	D = c
	E = k
	F = l
	G = gv
	H = gv
	goto b
al:
	bp = c
	bq = n
	br = 0
	bs = 913
	bt = gs
	goto L
bD:
	hX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hX))) = ch
	hY = m.G31
	if Q == hY {
		goto am
	}
	hZ = m.G30
	if Q == hZ {
		goto am
	}
	h0 = m.G5
	if Q != h0 {
		goto bF
	}
am:
	h1 = m.G31
	dB = base.B2i32(Q == h1)
bG:
	if dB == 0 {
		goto l
	}
	h2 = m.G1
	ci = 0
	dC = 913
	a1 = m.Env.PyObject_Repr(m, Q)
	a = m.M
	if a1 == ci {
		k = dC
		l = ci
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[4])))
	h4 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	h5 = m.G17
	if h4 == h5 {
		ac = a1
		goto bH
	}
	dD = Fn2310(m, a1, h3)
	a = m.M
	if dD == 0 {
		k = dC
		l = ci
		goto a
	}
	ac = dD
bH:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[6])))
	n = m.Env.PyUnicode_Concat(m, h7, ac)
	a = m.M
	if n != 0 {
		goto bI
	}
	gx = ac
	gy = 913
	goto ak
bF:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bG
	}
	k = 912
	l = dz
	goto a
l:
	ie = m.G31
	if P == ie {
		goto an
	}
	ig = m.G30
	if P == ig {
		goto an
	}
	ih = m.G5
	if P != ih {
		goto bJ
	}
an:
	ii = m.G31
	dP = base.B2i32(P == ii)
bK:
	if dP == 0 {
		goto m
	}
	ij = m.G1
	ck = 0
	dQ = 915
	a4 = m.Env.PyObject_Repr(m, P)
	a = m.M
	if a4 == ck {
		k = dQ
		l = ck
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[4])))
	il = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	im = m.G17
	if il == im {
		ad = a4
		goto bL
	}
	dR = Fn2310(m, a4, ik)
	a = m.M
	if dR == 0 {
		k = dQ
		l = ck
		goto a
	}
	ad = dR
bL:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[7])))
	o = m.Env.PyUnicode_Concat(m, io, ad)
	a = m.M
	if o != 0 {
		goto bM
	}
	cK = c
	cL = ad
	cM = 915
	goto aj
bI:
	dE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = m.G20
	if h8 != h9 {
		goto bN
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dG <= a2 {
		goto ap
	}
	if a2 <= dG>>1 {
		goto ap
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dH + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ia+a2<<2))) = n
n:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto l
bN:
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cj = 0
	a3 = m.Env.PyObject_VectorcallMethod(m, id, b+64, int32(-2147483646), cj)
	a = m.M
	if a3 == cj {
		gs = cj
		goto al
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto n
ap:
	dI = 0
	ib = m.Env.PyList_Append(m, c, n)
	a = m.M
	if dI <= ib {
		goto n
	}
	gs = dI
	goto al
bJ:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if dN <= dO {
		dP = dO
		goto bK
	}
	k = 914
	l = dN
	goto a
aq:
	cN = o
	cO = gq
	cP = 915
	goto M
m:
	iv = m.G31
	if O == iv {
		goto ar
	}
	iw = m.G30
	if O == iw {
		goto ar
	}
	ix = m.G5
	if O != ix {
		goto bP
	}
ar:
	iy = m.G31
	d3 = base.B2i32(O == iy)
bQ:
	if d3 == 0 {
		goto o
	}
	iz = m.G1
	cm = 0
	d4 = 917
	a7 = m.Env.PyObject_Repr(m, O)
	a = m.M
	if a7 == cm {
		k = d4
		l = cm
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[4])))
	iB = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iC = m.G17
	if iB == iC {
		ae = a7
		goto bR
	}
	d5 = Fn2310(m, a7, iA)
	a = m.M
	if d5 == 0 {
		k = d4
		l = cm
		goto a
	}
	ae = d5
bR:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[9])))
	p = m.Env.PyUnicode_Concat(m, iE, ae)
	a = m.M
	if p != 0 {
		goto bS
	}
	gx = ae
	gy = 917
	goto ak
bM:
	dS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
as:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iq = m.G20
	if ip != iq {
		goto bT
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dU <= a5 {
		goto at
	}
	if a5 <= dU>>1 {
		goto at
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dV {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dV + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5 + 1
	ir = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ir+a5<<2))) = o
p:
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto m
bT:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cl = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, iu, b+64, int32(-2147483646), cl)
	a = m.M
	if a6 == cl {
		gq = cl
		goto aq
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dX {
		goto p
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dY
	if dY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto p
at:
	dW = 0
	is = m.Env.PyList_Append(m, c, o)
	a = m.M
	if dW <= is {
		goto p
	}
	gq = dW
	goto aq
bP:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if d1 <= d2 {
		d3 = d2
		goto bQ
	}
	k = 916
	l = d1
	goto a
au:
	bp = c
	bq = p
	br = 0
	bs = 917
	bt = gp
	goto L
o:
	iL = m.G31
	if N == iL {
		goto av
	}
	iM = m.G30
	if N == iM {
		goto av
	}
	iN = m.G5
	if N != iN {
		goto bV
	}
av:
	iO = m.G31
	eh = base.B2i32(N == iO)
bW:
	if eh == 0 {
		goto q
	}
	iP = m.G1
	co = 0
	ei = 919
	ba = m.Env.PyObject_Repr(m, N)
	a = m.M
	if ba == co {
		k = ei
		l = co
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[4])))
	iR = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	iS = m.G17
	if iR == iS {
		af = ba
		goto bX
	}
	ej = Fn2310(m, ba, iQ)
	a = m.M
	if ej == 0 {
		k = ei
		l = co
		goto a
	}
	af = ej
bX:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[10])))
	q = m.Env.PyUnicode_Concat(m, iU, af)
	a = m.M
	if q != 0 {
		goto bY
	}
	cK = c
	cL = af
	cM = 919
	goto aj
bS:
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aw:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = m.G20
	if iF != iG {
		goto bZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d8 <= a8 {
		goto ax
	}
	if a8 <= d8>>1 {
		goto ax
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d9 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8 + 1
	iH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iH+a8<<2))) = p
r:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto o
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto o
bZ:
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cn = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, iK, b+64, int32(-2147483646), cn)
	a = m.M
	if a9 == cn {
		gp = cn
		goto au
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eb {
		goto r
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ec
	if ec != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto r
ax:
	ea = 0
	iI = m.Env.PyList_Append(m, c, p)
	a = m.M
	if ea <= iI {
		goto r
	}
	gp = ea
	goto au
bV:
	ef = 0
	eg = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if ef <= eg {
		eh = eg
		goto bW
	}
	k = 918
	l = ef
	goto a
ay:
	cN = q
	cO = gn
	cP = 919
	goto M
q:
	cq = 0
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[11])))
	g = m.Env.PyUnicode_Join(m, i2, c)
	a = m.M
	if g != 0 {
		goto b1
	}
	k = 920
	l = cq
	goto a
bY:
	ek = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ek {
		goto az
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = el
	if el != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iW = m.G20
	if iV != iW {
		goto b2
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if em <= bb {
		goto aA
	}
	if bb <= em>>1 {
		goto aA
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = en + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb + 1
	iX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iX+bb<<2))) = q
s:
	er = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < er {
		goto q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = es
	if es != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto q
b2:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cp = 0
	bc = m.Env.PyObject_VectorcallMethod(m, i0, b+64, int32(-2147483646), cp)
	a = m.M
	if bc == cp {
		gn = cp
		goto ay
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto s
aA:
	eo = 0
	iY = m.Env.PyList_Append(m, c, q)
	a = m.M
	if eo <= iY {
		goto s
	}
	gn = eo
	goto ay
b1:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	ev = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[12])))
	cr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[13])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i3, cr, i4)
	a = m.M
	if aA == 0 {
		goto b4
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ew {
		u = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ew + 1
	u = aA
aC:
	i8 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[14])))
	i9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if eA == 0 {
		goto b5
	}
	ja = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, u, ez)
	a = m.M
	v = ja
b6:
	if v != 0 {
		goto b7
	}
	aB = 0
	al = aB
	am = u
	an = aB
	ao = aB
	ap = aB
	aq = 921
	ar = aB
e:
	cS = al
	cT = g
	bA = am
	cU = an
	cV = ao
	cW = ap
	cX = aq
	cY = ar
	goto bh
t:
	D = g
	E = bl
	F = bm
	G = bn
	H = bo
	goto b
aD:
	gm = 0
	bl = gk
	bm = gl
	bn = gm
	bo = gm
	goto t
N:
	gk = 921
	gl = cJ
	goto aD
b4:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto b8
	}
	i5 = m.G11
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, ex, i6)
	a = m.M
	if i7 == 0 {
		cJ = cq
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	ey = Fn1978(m, cr)
	a = m.M
	if ey == 0 {
		cJ = cq
		goto N
	}
	u = ey
	goto aC
b5:
	jb = m.Env.PyObject_GetAttr(m, u, ez)
	a = m.M
	v = jb
	goto b6
b7:
	eB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eB {
		goto aE
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eC
	if eC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	jc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jd = m.G43
	if jc == jd {
		goto b9
	}
	aC = v
	eH = b + 68
	eI = -2147483646
	ag = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jf
	eJ = 0
	bd = Fn1968(m, aC, eH, eI, eJ)
	a = m.M
	if ag == eJ {
		goto O
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eK {
		goto O
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eL
	if eL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	eM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eM {
		goto aF
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eN
	if eN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	if bd != 0 {
		goto cb
	}
	cJ = 0
	goto N
b9:
	cs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eD {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eD + 1
cc:
	eE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eE {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eE + 1
cd:
	eF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	aC = cs
	eH = b + 64
	eI = 3
	ag = ct
	goto ca
cb:
	eO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aH:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eQ + 1
ce:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	f = m.Env.PyObject_VectorcallMethod(m, jh, b+64, int32(-2147483647), aD)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eR {
		goto aI
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eS
	if eS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aI:
	if f == 0 {
		gk = 923
		gl = aD
		goto aD
	}
	eT = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[12])))
	cu = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[17])))
	jj = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cu, jj)
	a = m.M
	if aE == 0 {
		goto cf
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eU {
		w = aE
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eU + 1
	w = aE
aJ:
	jn = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[18])))
	jo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if eY == 0 {
		goto cg
	}
	jp = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, w, eX)
	a = m.M
	x = jp
ch:
	if x != 0 {
		goto ci
	}
	bp = g
	bq = w
	br = 0
	bs = 924
	bt = f
	goto L
P:
	bl = 924
	bm = cI
	bn = 0
	bo = f
	goto t
cf:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto cj
	}
	jk = m.G11
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, eV, jl)
	a = m.M
	if jm == 0 {
		cI = aD
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	eW = Fn1978(m, cu)
	a = m.M
	if eW == 0 {
		cI = aD
		goto P
	}
	w = eW
	goto aJ
cg:
	jq = m.Env.PyObject_GetAttr(m, w, eX)
	a = m.M
	x = jq
	goto ch
ci:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto aK
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aK:
	jr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	js = m.G43
	if jr == js {
		goto ck
	}
	aF = x
	e5 = b + 64 | 4
	e6 = -2147483642
	ah = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	e7 = 0
	d = Fn1968(m, aF, e5, e6, e7)
	a = m.M
	if ah == e7 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	fa = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fa {
		goto aL
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fb
	if fb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aL:
	if d != 0 {
		goto cm
	}
	cI = 0
	goto P
ck:
	cv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e1 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e1 + 1
cn:
	e2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e2 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e2 + 1
co:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		goto aM
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	if e4 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	aF = cv
	e5 = b + 64
	e6 = 7
	ah = cw
	goto cl
cm:
	fc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fc {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fc + 1
cp:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ai = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483647), cx)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto aN
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	if ai == 0 {
		bl = 925
		bm = cx
		bn = d
		bo = f
		goto t
	}
	e = Fn2389(m, ai, f)
	a = m.M
	if e == 0 {
		ff = 0
		as = ai
		at = g
		au = ff
		av = ff
		aw = d
		ax = 925
		ay = f
		goto B
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fg {
		goto aO
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jv = m.G17
	if cy != jv {
		goto cq
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fi {
		j = g
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fi + 1
	j = g
aP:
	fj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jH = m.G35
	jI = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[19])))
	if fj != jH {
		goto cr
	}
	jJ = m.G5
	if bf == jJ {
		goto cs
	}
	kw = *(*float64)(unsafe.Add(a, uint32(bf)+8))
	kx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jK = m.Env.PyFloat_FromDouble(m, base.F64_mul(kw, kx))
	a = m.M
	y = jK
R:
	aG = 927
	cz = 0
	if y != 0 {
		goto ct
	}
	al = cz
	am = j
	an = 0
	ao = e
	ap = d
	aq = aG
	ar = f
	goto e
cq:
	jw = m.G36
	if cy != jw {
		goto cu
	}
	jx = m.G36
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+44))
	jz = m.T0[jy].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	be = jz
aQ:
	if be != 0 {
		j = be
		goto aP
	}
	bl = 927
	bm = e
	bn = d
	bo = f
	goto t
cu:
	jA = m.G35
	if cy == jA {
		jB = m.G35
		jC = *(*int32)(unsafe.Add(a, uint32(jB)+44))
		jD = m.T0[jC].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		be = jD
		goto aQ
	}
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[4])))
	jG = m.Env.PyObject_Format(m, g, jF)
	a = m.M
	be = jG
	goto aQ
cr:
	jM = m.G36
	if fj != jM {
		goto cv
	}
	jN = Fn2391(m, e, bf)
	a = m.M
	y = jN
	goto R
cs:
	jL = Fn2390(m, e)
	a = m.M
	y = jL
	goto R
cv:
	jO = m.Env.PyNumber_Multiply(m, e, bf)
	a = m.M
	y = jO
	goto R
ct:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[20])))
	r = m.Env.PyObject_Format(m, y, jQ)
	a = m.M
	if r == 0 {
		al = y
		am = j
		an = 0
		ao = e
		ap = d
		aq = aG
		ar = f
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fk {
		goto aR
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fl
	if fl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	jR = m.G1
	bg = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bg == 0 {
		al = cz
		am = j
		an = r
		ao = e
		ap = d
		aq = aG
		ar = f
		goto e
	}
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[4])))
	jT = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	jU = m.G17
	if jT == jU {
		J = bg
		goto cw
	}
	fm = Fn2310(m, bg, jS)
	a = m.M
	if fm == 0 {
		al = cz
		am = j
		an = r
		ao = e
		ap = d
		aq = aG
		ar = f
		goto e
	}
	J = fm
cw:
	cA = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	fn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	jY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bh = 31
	cB = 25
	cC = 2
	cD = 7
	fo = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+16))
	i = Fn2311(m, b+64, 6, jY+jZ+j0+bh, fn<<(uint(cB)%32)>>(uint(bh)%32)+int32(uint32(fn)>>(uint(cC)%32))&cD|(fo<<(uint(cB)%32)>>(uint(bh)%32)+int32(uint32(fo)>>(uint(cC)%32))&cD)|(fp<<(uint(cB)%32)>>(uint(bh)%32)+int32(uint32(fp)>>(uint(cC)%32))&cD))
	a = m.M
	if i == 0 {
		al = J
		am = j
		an = r
		ao = e
		ap = d
		aq = aG
		ar = f
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fq {
		goto aS
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fr
	if fr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	fs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fs {
		goto aT
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ft
	if ft != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aT:
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto aU
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		goto aV
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	if fx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	j1 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[24])))
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(j2)+72))
	if fz == 0 {
		goto cx
	}
	j3 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, h, fy)
	a = m.M
	R = j3
cy:
	if R != 0 {
		goto cz
	}
	D = i
	E = 928
	F = e
	G = d
	H = f
	goto b
cx:
	j4 = m.Env.PyObject_GetAttr(m, h, fy)
	a = m.M
	R = j4
	goto cy
cz:
	fA = Fn2392(m, e, R)
	a = m.M
	if !(0 <= fA) {
		bu = i
		bv = R
		bw = e
		bx = d
		by = 928
		bz = f
		goto bE
	}
	fB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fB {
		goto aW
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fC
	if fC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aW:
	fD = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[12])))
	bi = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[13])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, j5, bi, j6)
	a = m.M
	if fA == 0 {
		goto cA
	}
	if z == 0 {
		goto cB
	}
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fE {
		B = z
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fE + 1
	B = z
aX:
	kj = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[25])))
	kk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if f2 == 0 {
		goto cC
	}
	kl = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, B, f1)
	a = m.M
	C = kl
cD:
	if C != 0 {
		goto cE
	}
	bB = i
	bC = B
	bD = e
	bE = d
	bF = 929
	bG = f
	goto bi
f:
	gj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gj {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gj + 1
cF:
	aP = d
	aQ = i
	aR = e
	aS = d
	aT = f
	goto ae
aY:
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	goto f
cA:
	if z == 0 {
		goto cG
	}
	fH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fH {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fH + 1
cH:
	K = z
cI:
	kd = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[14])))
	ke = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fL == 0 {
		goto cJ
	}
	kf = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, K, fK)
	a = m.M
	A = kf
cK:
	if A != 0 {
		goto cL
	}
	as = K
	at = i
	au = 0
	av = e
	aw = d
	ax = 931
	ay = f
	goto B
cB:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto aZ
	}
	j7 = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, fF, j8)
	a = m.M
	if j9 != 0 {
		goto cM
	}
	D = i
	E = 929
	F = e
	G = d
	H = f
	goto b
aZ:
	fG = Fn1978(m, bi)
	a = m.M
	if fG != 0 {
		B = fG
		goto aX
	}
	D = i
	E = 929
	F = e
	G = d
	H = f
	goto b
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cG:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto a0
	}
	ka = m.G11
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fI, kb)
	a = m.M
	if kc != 0 {
		goto cN
	}
	D = i
	E = 931
	F = e
	G = d
	H = f
	goto b
a0:
	fJ = Fn1978(m, bi)
	a = m.M
	if fJ != 0 {
		K = fJ
		goto cI
	}
	D = i
	E = 931
	F = e
	G = d
	H = f
	goto b
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cJ:
	kg = m.Env.PyObject_GetAttr(m, K, fK)
	a = m.M
	A = kg
	goto cK
cL:
	fM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fM {
		goto a1
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fN
	if fN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a1:
	kh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ki = m.G43
	if kh == ki {
		goto cO
	}
	aj = 0
	aH = A
	fS = b + 128
	fT = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	fU = 0
	bj = Fn1968(m, aH, fS, fT, fU)
	a = m.M
	if aj == fU {
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fV {
		goto S
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fW
	if fW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	fX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fX {
		goto a2
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fY
	if fY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a2:
	if bj != 0 {
		goto cQ
	}
	D = i
	E = 931
	F = e
	G = d
	H = f
	goto b
cO:
	cE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fO + 1
cR:
	fP = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fP {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fP + 1
cS:
	fQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fQ {
		goto a3
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fR
	if fR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	aj = cF
	aH = cE
	fS = b + 124
	fT = 2
	goto cP
cQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fZ {
		goto f
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f0
	if f0 != 0 {
		goto f
	}
	gi = bj
	goto aY
cC:
	km = m.Env.PyObject_GetAttr(m, B, f1)
	a = m.M
	C = km
	goto cD
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f3 {
		goto a4
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f4
	if f4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	kn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ko = m.G43
	if kn == ko {
		goto cT
	}
	aI = C
	ak = 0
	f9 = b + 128
	ga = -2147483647
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	gb = 0
	bk = Fn1968(m, aI, f9, ga, gb)
	a = m.M
	if ak == gb {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	ge = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ge {
		goto a5
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gf
	if gf != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a5:
	if bk != 0 {
		goto cV
	}
	D = i
	E = 929
	F = e
	G = d
	H = f
	goto b
cT:
	cG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f5 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = f5 + 1
cW:
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f6 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = f6 + 1
cX:
	f7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f7 {
		goto a6
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f8
	if f8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	aI = cG
	ak = cH
	f9 = b + 124
	ga = 2
	goto cU
cV:
	gg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gg {
		goto f
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gh
	if gh != 0 {
		goto f
	}
	gi = bk
	goto aY
}
func Fn3373(m *base.Module, l0 int32) int32 {
	a := m.M
	var fD, o, fE, bB, fF, fG, fH, bC, bD, aO, a3, bE, bF, bG, bH, bI int32
	var bJ, a4, fI, fJ, fK, fL, a5, bK, a6, bL, fM, bM, a7, fN, bN, fO int32
	var bO, bP, bQ, bR, bS, bT, bU, a8, F, ao, bV, bW, a9, fP, fQ, ai int32
	var aP, ab, fR, fS, bX, bY, fT, bZ, b0, ba, ap, fU, fV, bb, aQ, bc int32
	var bd, aR, aS, be, aT, bf, bg, fW, fX, b1, b2, aU, fY, aV, b3, b4 int32
	var fZ, b5, b6, f0, b7, b8, f1, b9, ca, cb, bh, f2, f3, f4, cc, f5 int32
	var cd, aq, ce, cf, cg, ch, f6, f7, ci, f8, f9, ga, gb, bi, gc, gd int32
	var ge, gf, bj, gg, gh, cj, gi, gj, K, bk, gk, gl, L, gm, bl, gn int32
	var gp, gq, gr, aW, gs, ck, gt, gu, i, gv, gw, cl, cm, cn, gx, gy int32
	var co, bm, cp, ar, gz, gA, gB, gC, N, gD, gE, gF, gG, cq, gH, gI int32
	var cr, cs, ct, cu, cv, as, gJ, gK, gL, gM, O, gN, gO, gP, gQ, cw int32
	var gR, gS, cx, cy, cz, cA, cB, at, gT, gU, gV, gW, P, gX, gY, gZ int32
	var g0, cC, g1, g2, cD, cE, cF, cG, cH, au, g3, g4, g5, g6, Q, g7 int32
	var g8, g9, ha, cI, hb, hc, cJ, cK, cL, cM, cN, hd, he, cO, hf, ac int32
	var hg, cP, cQ, hh, hi, hj, cR, cS, cT, cU, hk, hl, aj, cV, bn, t int32
	var cW, cX, cY, r, cZ, c0, z, aX, bo, c1, hm, hn, l, ho, hp, c2 int32
	var c3, hq, hr, c4, c5, c6, hs, ht, c7, bp, av, hu, hv, hw, hx, R int32
	var hy, hz, hA, hB, c8, hC, hD, c9, da, db, aw, hE, hF, hG, hH, S int32
	var hI, hJ, hK, hL, dc, hM, hN, dd, de, df, hO, hP, ad, hQ, dg, hR int32
	var hS, hT, dh, di, dj, dk, dl, dm, dn, do, hU, hV, ak, u, dp, dq int32
	var dr, aY, p, ds, dt, v, bq, du, hW, hX, j, hY, hZ, dv, dw, h0 int32
	var h1, dx, dy, dz, h2, h3, dA, ax, h4, h5, h6, h7, T, h8, h9, ia int32
	var ib, dB, ic, id, dC, dD, dE, ay, ie, ig, ih, ii, U, ij, ik, il int32
	var im, dF, in, io, dG, dH, dI, az, ip, iq, ir, is, V, it, iu, iv int32
	var iw, dJ, ix, iy, dK, dL, dM, iz, iA, ae, iB, dN, iC, iD, iE, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, iF, iG, al, w, dW, dX, dY, s, dZ int32
	var d0, d1, A, br, d2, iH, iI, n, iJ, iK, d3, d4, iL, iM, d5, d6 int32
	var d7, iN, iO, d8, bs, d9, aA, iP, iQ, iR, iS, W, iT, iU, iV, iW int32
	var ea, iX, iY, eb, ec, ed, ee, aB, iZ, i0, i1, i2, X, i3, i4, i5 int32
	var i6, ef, i7, i8, eg, eh, ei, ej, i9, ja, af, jb, ek, jc, jd, je int32
	var el, em, en, eo, ep, eq, er, es, jf, jg, am, et, eu, y, ev, ew int32
	var ex, q, ey, ez, x, bt, eA, jh, ji, k, eB, jj, jk, eC, eD, jl int32
	var jm, eE, eF, eG, jn, jo, eH, bu, eI, aC, jp, jq, jr, js, Y, jt int32
	var ju, jv, jw, eJ, jx, jy, eK, eL, eM, eN, aD, jz, jA, jB, jC, Z int32
	var jD, jE, jF, jG, eO, jH, jI, eP, eQ, eR, eS, aE, jJ, jK, jL, jM int32
	var aa, jN, jO, jP, jQ, eT, jR, jS, eU, eV, eW, jT, jU, ag, jV, eX int32
	var jW, jX, jY, eY, eZ, e0, e1, e2, e3, e4, e5, aF, jZ, j0, j1, j2 int32
	var ah, j3, e6, e7, j4, j5, j6, e8, e9, an, fa, fb, j7, j8, j9, fc int32
	var fd, fe, ff, fg, fh, aZ, fi, B, C, D, E, c, b, d, e, f int32
	var fj, fk, G, H, I, J, fl, fm, aG, aH, aI, aJ, aK, aL, fn, fo int32
	var aM, aN, a0, a1, fp, fq, fr, bv, bw, fs, ft, ka, kb, kc, bx, by int32
	var fu, fv, fw, fx, g, h, kd, fy, ke, kf, bz, fz, a2, kg, fA, fB int32
	var kh, ki, kj, kk, kl, km, fC, bA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fM, gD, gN, gX, g7, hg, hy, hI, hQ, h8, ij, it, iB, iT, i3, jb
	_, _, _, _, _ = jt, jD, jN, jV, j3
	fD = m.G0
	o = fD - 256
	m.G0 = o
	fE = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[26])))
	if bB == 0 {
		goto ao
	}
	if bB != l0 {
		goto ap
	}
	bA = 0
k:
	m.G0 = o + 256
	return bA
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC + 1
aq:
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[26]))) = l0
	aO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[27]))) = aO
	a3 = 0
	if aO != 0 {
		goto ar
	}
	g = a3
	h = 1
b:
	kd = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[26])))
	if fy == 0 {
		goto as
	}
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[27])))
	if g^1|base.B2i32(kf == 0) != 0 {
		a2 = fy
		goto at
	}
	bz = m.G1
	Fn3384(m, bz+21274, h, bz+1368)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[26])))
	if fz == 0 {
		goto e
	}
	a2 = fz
at:
	kg = m.G1
	*(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[26]))) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fA {
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fB
	if fB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
e:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[26])))
	if km != 0 {
		goto au
	}
	fC = -1
av:
	bA = fC
	goto k
ap:
	fF = m.G1
	fG = m.G6
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	m.Env.PyErr_SetString(m, fH, fF+95033)
	a = m.M
	bA = -1
	goto k
ar:
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
aw:
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[28]))) = bG
	if bG == 0 {
		g = a3
		h = 1
		goto b
	}
	bH = m.G1
	bI = m.Env.PyImport_AddModuleRef(m, bH+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[29]))) = bI
	if bI == 0 {
		g = a3
		h = 1
		goto b
	}
	bJ = 0
	a4 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[28])))
	fK = m.Env.PyObject_SetAttrString(m, fI, a4+83040, fJ)
	a = m.M
	if !(bJ <= fK) {
		g = bJ
		h = 1
		goto b
	}
	fL = m.G7
	a5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if a5&-65536 == 51314688 {
		goto ax
	}
	bK = 16
	*(*int32)(unsafe.Add(a, uint32(o+32))) = int32(uint32(a5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(o+36))) = int32(uint32(a5)>>(uint(bK)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 64424509443
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a6 + 21279
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = a6 + 50801
	bL = o + 48
	fM = m.Env.PyOS_snprintf(m, bL, int32(200), a6+74492, o+bK)
	a = m.M
	bM = 1
	a7 = 0
	fN = m.Env.PyErr_WarnEx(m, a7, bL, bM)
	a = m.M
	if fN < a7 {
		g = a7
		h = bM
		goto b
	}
ax:
	bN = 0
	fO = m.G1
	bO = m.Env.PyTuple_New(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[30]))) = bO
	if bO == 0 {
		g = bN
		h = 1
		goto b
	}
	bP = 0
	bQ = m.G1
	bR = m.Env.PyBytes_FromStringAndSize(m, bQ+98896, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[31]))) = bR
	if bR == 0 {
		g = bP
		h = 1
		goto b
	}
	bS = 0
	bT = m.G1
	bU = m.Env.PyUnicode_FromStringAndSize(m, bT+98896, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[32]))) = bU
	if bU == 0 {
		g = bS
		h = 1
		goto b
	}
	a8 = 0
	F = m.Env.PyBytes_FromStringAndSize(m, a8, int32(3237))
	a = m.M
	if F == a8 {
		g = a8
		h = 1
		goto b
	}
	ao = F + 16
	bV = 0
	bW = bV
	a9 = bV
ay:
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+312688+a9))))
	ai = bW
	aP = fQ | 65280
	ab = a9 + 1
az:
	if aP&1 == 0 {
		goto aA
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+312688+ab))))
	*(*uint8)(unsafe.Add(a, uint32(ao+ai))) = uint8(fS)
	bX = 1
	aR = ai + bX
	aS = ab + bX
aB:
	if 3237 <= uint32(aR) {
		goto aC
	}
	if aP&512 == 0 {
		bW = aR
		a9 = aS
		goto ay
	}
	ai = aR
	aP = int32(uint32(aP) >> 1)
	ab = aS
	goto az
aC:
	if aS != 1839 {
		goto aD
	}
	be = 0
	aT = be
	bf = be
	bg = be
aE:
	fW = m.G1
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(fW+312384+aT))))
	b1 = fX & 1023
	b2 = 0
	aU = m.Env.PyUnicode_DecodeUTF8(m, ao+bf, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = aU
	if aU == b2 {
		aV = aU
		goto l
	}
	if uint32(bg) < 8 {
		aV = aU
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, o+48)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(o)+48))
	aV = fY
l:
	if aV != 0 {
		goto aF
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	g = 0
	h = 1
	goto b
aA:
	bY = ab + 2
	fT = m.G1
	bZ = fT + 312688 + ab
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	ba = b0 & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+1))))
	if b0 <= -1 {
		goto aG
	}
	bb = bY
	aQ = ap
	bc = ba
m:
	bd = aQ + 3
	if bd == 0 {
		goto aH
	}
	base.MemoryCopy(m, ao+ai, ao+(ai-(bc+aQ))+-3, bd)
aH:
	aR = bd + ai
	aS = bb
	goto aB
aG:
	if !(base.I32_extend8_s(ap) < 0) {
		bb = bY
		aQ = ap & 31
		bc = ap<<2&384 + ba
		goto m
	}
	fU = m.G1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+312688+ab+2))))
	bb = ab + 3
	aQ = fV
	bc = ap<<7&16256 + ba
	goto m
n:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	g = fw
	h = fx
	goto b
aD:
	ka = m.G1
	kb = m.G6
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	m.Env.PyErr_SetString(m, kc, ka+73750)
	a = m.M
	bx = 0
	by = 1
	fu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fu {
		g = bx
		h = by
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fv
	if fv != 0 {
		g = bx
		h = by
		goto b
	}
	fw = bx
	fx = by
	goto n
aI:
	f0 = m.G1
	b7 = ao + b5
	b8 = m.Env.PyBytes_FromStringAndSize(m, b7, int32(122))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[33]))) = b8
	if b8 == 0 {
		goto o
	}
	f1 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, b7+122, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[34]))) = b9
	if b9 == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	bh = 148
aJ:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+799908+bh)))
	f4 = m.Env.PyObject_Hash(m, f3)
	a = m.M
	if f4 == -1 {
		goto h
	}
	cc = bh + 4
	if cc != 456 {
		bh = cc
		goto aJ
	}
	f5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	cd = 1
	aq = m.Env.PyTuple_Pack(m, cd, o)
	a = m.M
	if aq == 0 {
		goto aK
	}
	ce = m.G1
	cf = Fn3374(m, 0, ce+666528, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[35]))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cg {
		ci = cf
		goto aL
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ch
	if ch != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[35])))
	ci = f7
aL:
	if ci != 0 {
		goto q
	}
aK:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto q
	}
	g = 1
	h = cd
	goto b
aF:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ+799908+aT+148))) = aV
	b5 = bf + b1
	b6 = bg + 1
	if b6 != 75 {
		aT = aT + 4
		bf = b5
		bg = b6
		goto aE
	}
	goto aI
o:
	bv = 0
	bw = 1
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fs {
		g = bv
		h = bw
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ft
	if ft == 0 {
		fw = bv
		fx = bw
		goto n
	}
	g = bv
	h = bw
	goto b
q:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto f
	}
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[36])))
	if gb == 0 {
		goto aN
	}
	bi = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[26])))
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[38])))
	gf = m.Env.PyObject_SetAttr(m, gc, gd, ge)
	a = m.M
	if gf < 0 {
		goto f
	}
aN:
	bj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bj == 0 {
		goto f
	}
	gg = m.G1
	gh = m.Env.PyDict_GetItemString(m, bj, gg+21279)
	a = m.M
	if gh != 0 {
		goto aO
	}
	cj = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[26])))
	gj = m.Env.PyDict_SetItemString(m, bj, cj+21279, gi)
	a = m.M
	if gj < 0 {
		goto f
	}
aO:
	K = m.G1
	bk = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[39]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41]))) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[42]))) = K + 800352
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43]))) = K + 800320
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44]))) = K + 800300
	gk = Fn3375(m)
	a = m.M
	if gk < 0 {
		goto f
	}
	gl = Fn3376(m)
	a = m.M
	if gl < 0 {
		goto f
	}
	L = 1
	gm = Fn3377(m)
	a = m.M
	if 0 <= gm {
		goto aP
	}
	g = L
	h = 1
	goto b
f:
	fr = 1
	g = fr
	h = fr
	goto b
aP:
	bl = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[27])))
	gp = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[45])))
	gq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[46])))
	gr = m.Env.PyDict_SetItem(m, gn, gp, gq)
	a = m.M
	if !(0 <= gr) {
		g = L
		h = 3
		goto b
	}
	aW = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[30])))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[47])))
	gt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[48])))
	gu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	i = Fn3378(m, 0, gs, ck, ck, gt, gu)
	a = m.M
	if i == 0 {
		g = L
		h = 9
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gw = m.G9
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[30])))
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[50])))
	if gv != gw {
		goto aQ
	}
	gx = m.Env.PyDict_SetItem(m, i, cn, cm)
	a = m.M
	co = gx
aR:
	bm = 0
	if bm <= co {
		goto aS
	}
	B = 19
	C = i
	D = 0
	E = bm
c:
	c = B
	b = C
	d = D
	e = E
	f = 0
a:
	fj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fj {
		goto r
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	if fk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if e == 0 {
		aG = c
		aH = d
		aI = f
		goto i
	}
	G = c
	H = d
	I = e
	J = f
d:
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fl {
		aG = G
		aH = H
		aI = J
		goto i
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fm
	if fm != 0 {
		aG = G
		aH = H
		aI = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aG = G
	aH = H
	aI = J
i:
	if aH == 0 {
		aM = aG
		aN = aI
		goto j
	}
	aJ = aG
	aK = aH
	aL = aI
s:
	fn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fn {
		aM = aJ
		aN = aL
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fo
	if fo != 0 {
		aM = aJ
		aN = aL
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aM = aJ
	aN = aL
j:
	if aN == 0 {
		g = L
		h = aM
		goto b
	}
	a0 = aM
	a1 = aN
aT:
	fp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fp {
		g = L
		h = a0
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fq
	if fq != 0 {
		g = L
		h = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	g = L
	h = a0
	goto b
aQ:
	gy = m.Env.PyObject_SetItem(m, i, cn, cm)
	a = m.M
	co = gy
	goto aR
aS:
	cp = 21
	ar = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	gA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[48])))
	gB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	gC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[52])))
	N = Fn3379(m, ar+666288, gz, gA, gB, gC)
	a = m.M
	if N == 0 {
		B = cp
		C = i
		D = 0
		E = bm
		goto c
	}
	gD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gF = m.G9
	gG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[53])))
	if gE != gF {
		goto aU
	}
	gH = m.Env.PyDict_SetItem(m, i, cq, N)
	a = m.M
	cr = gH
aV:
	cs = 0
	if cs <= cr {
		goto aW
	}
	B = cp
	C = i
	D = cs
	E = N
	goto c
aU:
	gI = m.Env.PyObject_SetItem(m, i, cq, N)
	a = m.M
	cr = gI
	goto aV
aW:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto t
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	cv = 29
	as = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	gK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[48])))
	gL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[27])))
	gM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[55])))
	O = Fn3379(m, as+666304, gJ, gK, gL, gM)
	a = m.M
	if O == 0 {
		aZ = cv
		goto g
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gP = m.G9
	gQ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[56])))
	if gO != gP {
		goto aX
	}
	gR = m.Env.PyDict_SetItem(m, i, cw, O)
	a = m.M
	cx = gR
aY:
	cy = 0
	if cx < cy {
		B = cv
		C = i
		D = cy
		E = O
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	cB = 37
	at = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[57])))
	gU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[48])))
	gV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27])))
	gW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	P = Fn3379(m, at+666320, gT, gU, gV, gW)
	a = m.M
	if P == 0 {
		aZ = cB
		goto g
	}
	gX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gZ = m.G9
	g0 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[59])))
	if gY != gZ {
		goto aZ
	}
	g1 = m.Env.PyDict_SetItem(m, i, cC, P)
	a = m.M
	cD = g1
a0:
	cE = 0
	if cD < cE {
		B = cB
		C = i
		D = cE
		E = P
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cG
	if cG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	cH = 59
	au = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[60])))
	g4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[48])))
	g5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[27])))
	g6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[61])))
	Q = Fn3379(m, au+666336, g3, g4, g5, g6)
	a = m.M
	if Q == 0 {
		aZ = cH
		goto g
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g9 = m.G9
	ha = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[62])))
	if g8 != g9 {
		goto a1
	}
	hb = m.Env.PyDict_SetItem(m, i, cI, Q)
	a = m.M
	cJ = hb
a2:
	cK = 0
	if cJ < cK {
		B = cH
		C = i
		D = cK
		E = Q
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cL {
		goto w
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	if cM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cN = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[30])))
	he = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[47])))
	cO = 9
	hf = m.G8
	ac = Fn3380(m, hf, he, hd, i)
	a = m.M
	if ac == 0 {
		aZ = cO
		goto g
	}
	hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	cP = 0
	cQ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[27])))
	hi = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[47])))
	hj = m.Env.PyDict_SetItem(m, hh, hi, ac)
	a = m.M
	if hj < cP {
		B = cO
		C = i
		D = cP
		E = ac
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto x
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[47])))
	aj = Fn3381(m, hl)
	a = m.M
	if aj != 0 {
		goto a3
	}
	g = L
	h = 66
	goto b
g:
	fi = 0
	B = aZ
	C = i
	D = fi
	E = fi
	goto c
aX:
	gS = m.Env.PyObject_SetItem(m, i, cw, O)
	a = m.M
	cx = gS
	goto aY
aZ:
	g2 = m.Env.PyObject_SetItem(m, i, cC, P)
	a = m.M
	cD = g2
	goto a0
a1:
	hc = m.Env.PyObject_SetItem(m, i, cI, Q)
	a = m.M
	cJ = hc
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = aj
	cV = 66
	bn = 0
	t = m.Env.PyTuple_FromArray(m, o+48, int32(1))
	a = m.M
	if t == bn {
		fe = cV
		ff = aj
		fg = bn
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cY + 1
a4:
	r = Fn3382(m, t)
	a = m.M
	if r != 0 {
		goto a5
	}
	c = cV
	b = t
	d = 0
	e = t
	f = bn
	goto a
z:
	fh = 0
	c = fe
	b = ff
	d = fh
	e = fh
	f = fg
	goto a
a5:
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	z = Fn3383(m, r)
	a = m.M
	if z == 0 {
		G = 66
		H = r
		I = t
		J = 0
		goto d
	}
	aX = 66
	bo = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[63])))
	hm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[48])))
	hn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[64])))
	l = Fn3378(m, z, r, c1, c1, hm, hn)
	a = m.M
	if l == 0 {
		B = aX
		C = z
		D = r
		E = t
		goto c
	}
	if r == t {
		goto a6
	}
	ho = m.G1
	hp = m.Env.PyDict_SetItemString(m, l, ho+83216, t)
	a = m.M
	if hp < 0 {
		c = aX
		b = z
		d = r
		e = t
		f = l
		goto a
	}
a6:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	hq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hr = m.G9
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[30])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[50])))
	if hq != hr {
		goto a7
	}
	hs = m.Env.PyDict_SetItem(m, l, c6, c5)
	a = m.M
	c7 = hs
a8:
	bp = 0
	if bp <= c7 {
		goto a9
	}
	c = 92
	b = z
	d = r
	e = bp
	f = l
	goto a
a7:
	ht = m.Env.PyObject_SetItem(m, l, c6, c5)
	a = m.M
	c7 = ht
	goto a8
a9:
	av = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[65])))
	hv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[48])))
	hw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[27])))
	hx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
	R = Fn3379(m, av+666352, hu, hv, hw, hx)
	a = m.M
	if R == 0 {
		c = 94
		b = z
		d = r
		e = bp
		f = l
		goto a
	}
	hy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hA = m.G9
	hB = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[67])))
	if hz != hA {
		goto ba
	}
	hC = m.Env.PyDict_SetItem(m, l, c8, R)
	a = m.M
	c9 = hC
bb:
	if 0 <= c9 {
		goto bc
	}
	c = 94
	b = z
	d = r
	e = R
	f = l
	goto a
ba:
	hD = m.Env.PyObject_SetItem(m, l, c8, R)
	a = m.M
	c9 = hD
	goto bb
bc:
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		goto D
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = db
	if db != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	aw = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[68])))
	hF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	hG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	hH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[69])))
	S = Fn3379(m, aw+666368, hE, hF, hG, hH)
	a = m.M
	if S == 0 {
		c = 100
		b = z
		d = r
		e = 0
		f = l
		goto a
	}
	hI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hK = m.G9
	hL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[70])))
	if hJ != hK {
		goto bd
	}
	hM = m.Env.PyDict_SetItem(m, l, dc, S)
	a = m.M
	dd = hM
be:
	if 0 <= dd {
		goto bf
	}
	c = 100
	b = z
	d = r
	e = S
	f = l
	goto a
bd:
	hN = m.Env.PyObject_SetItem(m, l, dc, S)
	a = m.M
	dd = hN
	goto be
bf:
	de = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = df
	if df != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[63])))
	ad = Fn3380(m, z, hP, r, l)
	a = m.M
	if ad == 0 {
		c = aX
		b = z
		d = r
		e = 0
		f = l
		goto a
	}
	hQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	dg = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[27])))
	hS = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[63])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, ad)
	a = m.M
	if hT < 0 {
		c = aX
		b = z
		d = r
		e = ad
		f = l
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dh {
		goto F
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto G
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto H
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		goto I
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[47])))
	ak = Fn3381(m, hV)
	a = m.M
	if ak == 0 {
		g = 1
		h = 109
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ak
	u = m.Env.PyTuple_FromArray(m, o+48, int32(1))
	a = m.M
	if u == 0 {
		aJ = 109
		aK = ak
		aL = 0
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dr + 1
bg:
	aY = 109
	p = Fn3382(m, u)
	a = m.M
	if p == 0 {
		B = aY
		C = u
		D = u
		E = 0
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto K
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	v = Fn3383(m, p)
	a = m.M
	if v == 0 {
		fe = aY
		ff = u
		fg = p
		goto z
	}
	bq = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[71])))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[48])))
	hX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	j = Fn3378(m, v, p, du, du, hW, hX)
	a = m.M
	if j == 0 {
		c = aY
		b = u
		d = v
		e = 0
		f = p
		goto a
	}
	if p == u {
		goto bh
	}
	hY = m.G1
	hZ = m.Env.PyDict_SetItemString(m, j, hY+83216, u)
	a = m.M
	if hZ < 0 {
		c = aY
		b = u
		d = v
		e = j
		f = p
		goto a
	}
bh:
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		goto L
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h1 = m.G9
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[30])))
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[50])))
	if h0 != h1 {
		goto bi
	}
	h2 = m.Env.PyDict_SetItem(m, j, dz, dy)
	a = m.M
	dA = h2
bj:
	if 0 <= dA {
		goto bk
	}
	G = 133
	H = v
	I = j
	J = p
	goto d
bi:
	h3 = m.Env.PyObject_SetItem(m, j, dz, dy)
	a = m.M
	dA = h3
	goto bj
bk:
	ax = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[73])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[27])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[74])))
	T = Fn3379(m, ax+666384, h4, h5, h6, h7)
	a = m.M
	if T == 0 {
		G = 135
		H = v
		I = j
		J = p
		goto d
	}
	h8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ia = m.G9
	ib = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[75])))
	if h9 != ia {
		goto bl
	}
	ic = m.Env.PyDict_SetItem(m, j, dB, T)
	a = m.M
	dC = ic
bm:
	if 0 <= dC {
		goto bn
	}
	c = 135
	b = T
	d = v
	e = j
	f = p
	goto a
bl:
	id = m.Env.PyObject_SetItem(m, j, dB, T)
	a = m.M
	dC = id
	goto bm
bn:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	ay = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[76])))
	ig = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[48])))
	ih = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[27])))
	ii = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[77])))
	U = Fn3379(m, ay+666400, ie, ig, ih, ii)
	a = m.M
	if U == 0 {
		G = 146
		H = v
		I = j
		J = p
		goto d
	}
	ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(j)+4))
	il = m.G9
	im = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[78])))
	if ik != il {
		goto bo
	}
	in = m.Env.PyDict_SetItem(m, j, dF, U)
	a = m.M
	dG = in
bp:
	if 0 <= dG {
		goto bq
	}
	c = 146
	b = U
	d = v
	e = j
	f = p
	goto a
bo:
	io = m.Env.PyObject_SetItem(m, j, dF, U)
	a = m.M
	dG = io
	goto bp
bq:
	dH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	az = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
	iq = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[48])))
	ir = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[27])))
	is = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[80])))
	V = Fn3379(m, az+666416, ip, iq, ir, is)
	a = m.M
	if V == 0 {
		G = 153
		H = v
		I = j
		J = p
		goto d
	}
	it = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iv = m.G9
	iw = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[70])))
	if iu != iv {
		goto br
	}
	ix = m.Env.PyDict_SetItem(m, j, dJ, V)
	a = m.M
	dK = ix
bs:
	if 0 <= dK {
		goto bt
	}
	c = 153
	b = V
	d = v
	e = j
	f = p
	goto a
br:
	iy = m.Env.PyObject_SetItem(m, j, dJ, V)
	a = m.M
	dK = iy
	goto bs
bt:
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dL {
		goto O
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dM
	if dM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[71])))
	ae = Fn3380(m, v, iA, p, j)
	a = m.M
	if ae == 0 {
		G = 109
		H = v
		I = j
		J = p
		goto d
	}
	iB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	dN = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[27])))
	iD = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[71])))
	iE = m.Env.PyDict_SetItem(m, iC, iD, ae)
	a = m.M
	if !(0 <= iE) {
		c = 109
		b = ae
		d = v
		e = j
		f = p
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto R
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dT
	if dT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[47])))
	al = Fn3381(m, iG)
	a = m.M
	if al == 0 {
		g = 1
		h = 162
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = al
	w = m.Env.PyTuple_FromArray(m, o+48, int32(1))
	a = m.M
	if w == 0 {
		a0 = 162
		a1 = al
		goto aT
	}
	dW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dW {
		goto T
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dX
	if dX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dY + 1
bu:
	s = Fn3382(m, w)
	a = m.M
	if s == 0 {
		aJ = 162
		aK = w
		aL = w
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto U
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	d1 = 162
	A = Fn3383(m, s)
	a = m.M
	if A == 0 {
		G = d1
		H = w
		I = s
		J = 0
		goto d
	}
	br = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[81])))
	iH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[48])))
	iI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[82])))
	n = Fn3378(m, A, s, d2, d2, iH, iI)
	a = m.M
	if n == 0 {
		G = d1
		H = w
		I = s
		J = A
		goto d
	}
	if s == w {
		goto bv
	}
	iJ = m.G1
	iK = m.Env.PyDict_SetItemString(m, n, iJ+83216, w)
	a = m.M
	if !(0 <= iK) {
		c = 162
		b = n
		d = w
		e = s
		f = A
		goto a
	}
bv:
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto V
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	iL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iM = m.G9
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[30])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[50])))
	if iL != iM {
		goto bw
	}
	iN = m.Env.PyDict_SetItem(m, n, d7, d6)
	a = m.M
	d8 = iN
bx:
	bs = 0
	if bs <= d8 {
		goto by
	}
	c = 165
	b = n
	d = bs
	e = s
	f = A
	goto a
bw:
	iO = m.Env.PyObject_SetItem(m, n, d7, d6)
	a = m.M
	d8 = iO
	goto bx
by:
	d9 = 167
	aA = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[83])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[48])))
	iR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[27])))
	iS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[84])))
	W = Fn3379(m, aA+666432, iP, iQ, iR, iS)
	a = m.M
	if W == 0 {
		c = d9
		b = n
		d = bs
		e = s
		f = A
		goto a
	}
	iT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iV = m.G9
	iW = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[85])))
	if iU != iV {
		goto bz
	}
	iX = m.Env.PyDict_SetItem(m, n, ea, W)
	a = m.M
	eb = iX
bA:
	if 0 <= eb {
		goto bB
	}
	c = d9
	b = n
	d = W
	e = s
	f = A
	goto a
bz:
	iY = m.Env.PyObject_SetItem(m, n, ea, W)
	a = m.M
	eb = iY
	goto bA
bB:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	ee = 170
	aB = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[86])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[48])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[27])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[87])))
	X = Fn3379(m, aB+666448, iZ, i0, i1, i2)
	a = m.M
	if X == 0 {
		c = ee
		b = n
		d = 0
		e = s
		f = A
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i5 = m.G9
	i6 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[88])))
	if i4 != i5 {
		goto bC
	}
	i7 = m.Env.PyDict_SetItem(m, n, ef, X)
	a = m.M
	eg = i7
bD:
	if eg < 0 {
		c = ee
		b = n
		d = X
		e = s
		f = A
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	ej = 162
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[81])))
	af = Fn3380(m, A, ja, s, n)
	a = m.M
	if af != 0 {
		goto bE
	}
	c = ej
	b = n
	d = 0
	e = s
	f = A
	goto a
bC:
	i8 = m.Env.PyObject_SetItem(m, n, ef, X)
	a = m.M
	eg = i8
	goto bD
bE:
	jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ek = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[27])))
	jd = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[81])))
	je = m.Env.PyDict_SetItem(m, jc, jd, af)
	a = m.M
	if je < 0 {
		c = ej
		b = n
		d = af
		e = s
		f = A
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto Y
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto aa
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto ab
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	if es != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[47])))
	am = Fn3381(m, jg)
	a = m.M
	if am == 0 {
		g = 1
		h = 177
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = am
	et = 177
	eu = 0
	y = m.Env.PyTuple_FromArray(m, o+48, int32(1))
	a = m.M
	if y == 0 {
		G = et
		H = eu
		I = am
		J = 0
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ev {
		goto ac
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ew
	if ew != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	ex = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ex {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ex + 1
bF:
	q = Fn3382(m, y)
	a = m.M
	if q == 0 {
		G = et
		H = eu
		I = y
		J = y
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto ad
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	x = Fn3383(m, q)
	a = m.M
	if x != 0 {
		goto bG
	}
	eB = 0
bH:
	c = 177
	b = q
	d = 0
	e = eB
	f = y
	goto a
bI:
	if q == y {
		goto ae
	}
	jj = m.G1
	jk = m.Env.PyDict_SetItemString(m, k, jj+83216, y)
	a = m.M
	if 0 <= jk {
		goto ae
	}
	c = 177
	b = q
	d = k
	e = x
	f = y
	goto a
bG:
	bt = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89])))
	jh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[48])))
	ji = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[90])))
	k = Fn3378(m, x, q, eA, eA, jh, ji)
	a = m.M
	if k != 0 {
		goto bI
	}
	eB = x
	goto bH
ae:
	eC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eC {
		goto af
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eD
	if eD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	jl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jm = m.G9
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[30])))
	eG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[50])))
	if jl != jm {
		goto bJ
	}
	jn = m.Env.PyDict_SetItem(m, k, eG, eF)
	a = m.M
	eH = jn
bK:
	bu = 0
	if bu <= eH {
		goto bL
	}
	c = 180
	b = q
	d = k
	e = x
	f = bu
	goto a
bJ:
	jo = m.Env.PyObject_SetItem(m, k, eG, eF)
	a = m.M
	eH = jo
	goto bK
bL:
	eI = 182
	aC = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[91])))
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[48])))
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[27])))
	js = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[92])))
	Y = Fn3379(m, aC+666464, jp, jq, jr, js)
	a = m.M
	if Y == 0 {
		c = eI
		b = q
		d = k
		e = x
		f = bu
		goto a
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jv = m.G9
	jw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[93])))
	if ju != jv {
		goto bM
	}
	jx = m.Env.PyDict_SetItem(m, k, eJ, Y)
	a = m.M
	eK = jx
bN:
	if 0 <= eK {
		goto bO
	}
	c = eI
	b = q
	d = k
	e = x
	f = Y
	goto a
bM:
	jy = m.Env.PyObject_SetItem(m, k, eJ, Y)
	a = m.M
	eK = jy
	goto bN
bO:
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		goto ag
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eM
	if eM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	eN = 189
	aD = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	jA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[48])))
	jB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[27])))
	jC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[95])))
	Z = Fn3379(m, aD+666480, jz, jA, jB, jC)
	a = m.M
	if Z == 0 {
		B = eN
		C = q
		D = k
		E = x
		goto c
	}
	jD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jF = m.G9
	jG = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[96])))
	if jE != jF {
		goto bP
	}
	jH = m.Env.PyDict_SetItem(m, k, eO, Z)
	a = m.M
	eP = jH
bQ:
	if eP < 0 {
		c = eN
		b = q
		d = k
		e = x
		f = Z
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	eS = 196
	aE = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[97])))
	jK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[48])))
	jL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[27])))
	jM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[98])))
	aa = Fn3379(m, aE+666496, jJ, jK, jL, jM)
	a = m.M
	if aa == 0 {
		B = eS
		C = q
		D = k
		E = x
		goto c
	}
	jN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jP = m.G9
	jQ = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[99])))
	if jO != jP {
		goto bR
	}
	jR = m.Env.PyDict_SetItem(m, k, eT, aa)
	a = m.M
	eU = jR
bS:
	if eU < 0 {
		c = eS
		b = q
		d = k
		e = x
		f = aa
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eV {
		goto ai
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eW
	if eW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[89])))
	ag = Fn3380(m, x, jU, q, k)
	a = m.M
	if ag != 0 {
		goto bT
	}
	c = 177
	b = q
	d = k
	e = x
	f = 0
	goto a
bP:
	jI = m.Env.PyObject_SetItem(m, k, eO, Z)
	a = m.M
	eP = jI
	goto bQ
bR:
	jS = m.Env.PyObject_SetItem(m, k, eT, aa)
	a = m.M
	eU = jS
	goto bS
bT:
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	eX = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[27])))
	jX = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[89])))
	jY = m.Env.PyDict_SetItem(m, jW, jX, ag)
	a = m.M
	if !(0 <= jY) {
		c = 177
		b = q
		d = k
		e = x
		f = ag
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	aF = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[100])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[48])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[27])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[101])))
	ah = Fn3379(m, aF+666512, jZ, j0, j1, j2)
	a = m.M
	if ah == 0 {
		g = 1
		h = 200
		goto b
	}
	j3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	e6 = 0
	e7 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[27])))
	j5 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[100])))
	j6 = m.Env.PyDict_SetItem(m, j4, j5, ah)
	a = m.M
	if !(e6 <= j6) {
		B = 200
		C = ah
		D = 0
		E = e6
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto an
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
an:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto f
	}
	fa = 0
	fb = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[27])))
	j8 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[102])))
	j9 = m.Env.PyDict_SetItem(m, j7, j8, an)
	a = m.M
	if !(fa <= j9) {
		B = 1
		C = an
		D = 0
		E = fa
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fc {
		goto e
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fd
	if fd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto e
as:
	kh = m.Env.PyErr_Occurred(m)
	a = m.M
	if kh != 0 {
		goto e
	}
	ki = m.G1
	kj = m.G3
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	m.Env.PyErr_SetString(m, kk, ki+21274)
	a = m.M
	goto e
au:
	fC = 0
	goto av
}
func Fn5602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gC, b, ci, gD, aS, cj, bu, ck, bv, cl, bw, gE, gF, bx, cm, by int32
	var cn, aT, gG, gH, gI, bz, gJ, gK, co, bA, bB, cp, gL, cq, cr, bC int32
	var ae, af, gM, gN, gO, gP, cs, g, f, r, ct, gQ, gR, aA, cu, cv int32
	var cw, cx, cy, bD, ag, gS, bE, N, gT, cz, bF, cA, bG, cB, gU, O int32
	var P, Q, gV, cC, gW, cD, gX, gY, R, gZ, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, g0, bH, g1, aB, cN, aU, g2, g3, g4, aV, cO, cP, cQ int32
	var g5, cR, g6, g7, cS, g8, g9, ha, cT, bI, S, hb, cU, hc, cV, hd int32
	var he, T, cW, cX, bJ, cY, cZ, c0, c1, c2, hf, aW, hg, l, c3, c4 int32
	var hh, hi, hj, c5, bK, c6, c7, hk, hl, hm, c8, bL, U, hn, c9, ho int32
	var da, hp, hq, ah, db, dc, V, hr, dd, hs, de, ht, hu, ai, df, dg int32
	var dh, di, e, aX, hv, bM, W, hw, dj, bN, dk, bO, dl, hx, aj, s int32
	var t, dm, dn, hy, bP, hz, aC, do, dp, hA, hB, hC, dq, u, hD, dr int32
	var hE, ds, hF, hG, n, dt, du, hH, hI, ak, al, dv, dw, bQ, bR, dx int32
	var dy, C, X, aY, aZ, dz, aD, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, hJ, dO, hK, dP, hL, aE, a0, dQ, dR, o, bS int32
	var a1, dS, dT, dU, dV, dW, dX, hM, a2, Y, D, hN, dY, hO, hP, hQ int32
	var hR, hS, bT, dZ, bU, d0, hT, d1, bV, d2, hU, hV, bW, d3, h, d4 int32
	var hW, d5, hX, d6, hY, hZ, p, aF, d7, h0, bX, h1, aG, d8, d9, h2 int32
	var h3, h4, ea, h5, i, h6, h7, h8, h9, eb, ec, ed, ee, am, ia, bY int32
	var Z, ib, ef, bZ, eg, b0, eh, ic, E, F, G, ei, ej, id, b1, ie int32
	var aH, ek, el, ig, ih, ii, em, b2, H, ij, en, ik, eo, il, im, q int32
	var b3, ep, eq, er, in, io, an, ao, es, et, b4, b5, eu, ev, I, aa int32
	var a3, a4, ip, iq, ew, aI, ex, ey, ez, eA, ir, is, it, eB, eC, eD int32
	var ap, iu, eE, iv, eF, iw, ix, iy, iz, iA, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, v, eQ, eR, iB, iC, J, iD, eS, iE, eT, iF, iG int32
	var w, eU, eV, iH, iI, aJ, aK, eW, eX, b6, b7, eY, eZ, ab, aL, a5 int32
	var a6, iJ, iK, e0, e1, e2, iL, aM, b8, a7, e3, e4, e5, iM, iN, iO int32
	var iP, iQ, iR, aq, e6, e7, e8, e9, iS, b9, iT, iU, fa, fb, fc, x int32
	var iV, fd, iW, fe, iX, iY, ac, ff, fg, fh, fi, fj, fk, fl, fm, ca int32
	var iZ, fn, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, a8, fo, a9 int32
	var jb, ar, jc, ba, fp, fq, fr, fs, ft, fu, fv, y, fw, jd, je, fx int32
	var jf, fy, aN, fz, fA, cb, jg, jh, as, fB, fC, fD, cc, cd, ce, fE int32
	var fF, bb, bc, fG, bd, be, z, A, at, aO, ad, fH, fI, bf, fJ, fK int32
	var fL, fM, fN, fO, B, ji, jj, fP, fQ, fR, cf, fS, aP, fT, cg, fU int32
	var au, av, ch, fV, fW, fX, bg, fY, fZ, f0, f1, f2, f3, aw, bh, bi int32
	var jk, jl, bj, f4, f5, f6, f7, f8, f9, ax, K, ga, bk, gb, gc, gd int32
	var ge, gf, gg, c, d, bl, gh, gi, j, k, bm, gj, gk, bn, gl, gm int32
	var bo, gn, gp, gq, ay, az, gr, gs, L, bp, gt, gu, bq, gv, gw, aQ int32
	var br, jm, jn, jo, bs, gx, gy, bt, gz, gA, gB, aR int32
	var jp int64
	_, _, _, _ = gI, jc, jl, jo
	gC = m.G0
	b = gC - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ci = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gD
	jp = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jp
	if l3 == 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto i
	}
	if aS == 0 {
		goto ac
	}
	cj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto ad
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 34140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT + 24710
	gG = m.G10
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, aT+98279, b)
	a = m.M
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bt == 0 {
		goto p
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gz {
		goto p
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gA
	if gA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	gB = m.G1
	Fn5456(m, gB+34097, 146, gB+939)
	a = m.M
	aR = 0
k:
	m.G0 = b + 128
	return aR
i:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bs == 0 {
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gx {
		goto j
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gy
	if gy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br + 34140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br + 24710
	jm = m.G10
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, br+98279, b+32)
	a = m.M
	goto i
aW:
	aQ = ae + 2
	goto f
aX:
	aQ = ae + 3
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ct + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aA = m.Env.PyObject_VectorcallMethod(m, gR, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cw
	if aA != 0 {
		goto aZ
	}
	c = cw
	d = 151
a:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bl == 0 {
		j = c
		k = d
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gh {
		j = c
		k = d
		goto b
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gi
	if gi != 0 {
		j = c
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	j = c
	k = d
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto q
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gj {
		goto q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gk
	if gk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bn == 0 {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gl {
		goto r
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gm
	if gm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo == 0 {
		goto s
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto s
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	gq = m.G1
	Fn5456(m, gq+34097, k, gq+939)
	a = m.M
	ay = j
	az = 0
af:
	if ay == 0 {
		L = az
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gr {
		L = az
		goto m
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gs
	if gs != 0 {
		L = az
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	L = az
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bp == 0 {
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gu
	if gu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq == 0 {
		aR = L
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gv {
		aR = L
		goto k
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gw
	if gw != 0 {
		aR = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aR = L
	goto k
ag:
	co = (2 - l2) & 3
	if co == 0 {
		bC = l2
		goto a0
	}
	bA = l2
	bB = b + 56 + l2<<2
	cp = co
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gL == 0 {
		aQ = bA
		goto f
	}
	cq = bA + 1
	cr = cp + -1
	if cr != 0 {
		bA = cq
		bB = bB + 4
		cp = cr
		goto a1
	}
	bC = cq
a0:
	if uint32(l2+1) < 3 {
		goto l
	}
	ae = bC
	af = b + 56 + bC<<2
a2:
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if gM == 0 {
		aQ = ae
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if gN != 0 {
		goto a3
	}
	aQ = ae + 1
	goto f
aT:
	bz = 0
	gJ = m.G1
	gK = Fn5575(m, l3, cj, b+96, bz, b+56, l2, aS, gJ+34140, bz)
	a = m.M
	if gK < bz {
		goto i
	}
	goto ag
ac:
	if l2 != 2 {
		goto aV
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cm + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	goto l
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = 0
	gE = m.G1
	gF = Fn5575(m, l3, cj, b+96, bw, b+56, l2, aS, gE+34140, bw)
	a = m.M
	if gF < bw {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ck {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	goto ad
a3:
	gO = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if gO == 0 {
		goto aW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if gP == 0 {
		goto aX
	}
	cs = ae + 4
	if cs != 2 {
		ae = cs
		af = af + 16
		goto a2
	}
	goto l
aZ:
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	bD = b + 100
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bE = gS
a8:
	N = *(*int32)(unsafe.Add(a, uint32(bE)))
	if N == 0 {
		goto a9
	}
	gT = m.G5
	if N != gT {
		goto ba
	}
a9:
	cz = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if cz != 0 {
		bE = cz
		goto a8
	}
	bF = 0
	O = bF
	P = bF
	Q = bF
bb:
	gV = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[106])))
	gW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cD == 0 {
		goto bc
	}
	gX = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, f, cC)
	a = m.M
	R = gX
bd:
	if R == 0 {
		goto ai
	}
	gZ = m.Env.PyObject_DelItem(m, R, g)
	a = m.M
	if gZ < 0 {
		goto ai
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto aj
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	if P == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if O == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cM = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[107])))
	bH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[108])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bH, g1)
	a = m.M
	if aB == 0 {
		goto be
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cN {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	S = aB
bg:
	hb = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[109])))
	hc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cV == 0 {
		goto bh
	}
	hd = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, S, cU)
	a = m.M
	T = hd
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if T != 0 {
		goto bj
	}
	c = 0
	d = 157
	goto a
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cA {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cA + 1
bk:
	bG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cB {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cB + 1
bl:
	gU = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	P = bG
	Q = gU
	goto bb
bc:
	gY = m.Env.PyObject_GetAttr(m, f, cC)
	a = m.M
	R = gY
	goto bd
bm:
	Fn5585(m, ag, P, O, Q)
	a = m.M
	c = aU
	d = 153
	goto a
be:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	g8 = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, cS, g9)
	a = m.M
	if ha != 0 {
		goto bn
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cT
	j = cT
	k = 157
	goto b
ai:
	Fn5428(m, R)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	g2 = m.G54
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn5584(m, ag, g3)
	a = m.M
	if g4 == aU {
		goto bm
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = cO
	if aV == cO {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	g5 = m.G30
	cR = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < cR {
		goto bo
	}
	g6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(g6))) = cR + 1
bo:
	Fn5585(m, ag, P, O, Q)
	a = m.M
	g7 = m.G30
	L = g7
	goto m
ak:
	bI = Fn5459(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	if bI != 0 {
		S = bI
		goto bg
	}
	j = 0
	k = 157
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bh:
	he = m.Env.PyObject_GetAttr(m, S, cU)
	a = m.M
	T = he
	goto bi
bj:
	cW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	cY = Fn5595(m, g, T)
	a = m.M
	if !(bJ <= cY) {
		j = bJ
		k = 157
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[107])))
	aW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[108])))
	hg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, hf, aW, hg)
	a = m.M
	if cY == c1 {
		goto bp
	}
	if l == 0 {
		goto bq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	V = l
bs:
	hr = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[110])))
	hs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if de == 0 {
		goto bt
	}
	ht = m.T0[de].(func(*base.Module, int32, int32) int32)(m, V, dd)
	a = m.M
	ai = ht
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai != 0 {
		goto bv
	}
	j = 0
	k = 158
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bM = hv
bw:
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	if W == 0 {
		goto bx
	}
	hw = m.G5
	if W != hw {
		goto by
	}
bx:
	dj = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if dj != 0 {
		bM = dj
		goto bw
	}
	bN = 0
	aj = bN
	s = bN
	t = bN
bz:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	dn = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[107])))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[108])))
	hz = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bP, hz)
	a = m.M
	if aC == dm {
		goto bA
	}
	do = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < do {
		u = aC
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = do + 1
	u = aC
an:
	hD = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[108])))
	hE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if ds == 0 {
		goto bB
	}
	hF = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, u, dr)
	a = m.M
	n = hF
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if n == 0 {
		o = u
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto ao
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hI = m.G43
	if hH == hI {
		goto bD
	}
	C = 0
	X = n
	aY = bD
	aZ = -2147483646
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	dz = 0
	aD = Fn5445(m, X, aY, aZ, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	if C == dz {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dE
	if aD == dE {
		goto bE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aq:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dH
	if s == dH {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dK {
		goto B
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dL
	if dL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	hJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[106])))
	hK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dP == 0 {
		goto bF
	}
	hL = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, f, dO)
	a = m.M
	i = hL
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto bH
	}
	j = e
	k = 170
	goto b
ar:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	e = dh
	goto g
bp:
	if l == 0 {
		goto bI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c6 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	U = l
bK:
	hn = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[111])))
	ho = *(*int32)(unsafe.Add(a, uint32(U)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if da == 0 {
		goto bL
	}
	hp = m.T0[da].(func(*base.Module, int32, int32) int32)(m, U, c9)
	a = m.M
	ah = hp
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah != 0 {
		goto bN
	}
	c = 0
	d = 160
	goto a
bq:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto as
	}
	hh = m.G11
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, c4, hi)
	a = m.M
	if hj != 0 {
		goto bO
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	c = c5
	d = 158
	goto a
as:
	bK = Fn5459(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	if bK != 0 {
		V = bK
		goto bs
	}
	c = 0
	d = 158
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bI:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto at
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, c7, hl)
	a = m.M
	if hm != 0 {
		goto bP
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8
	j = c8
	k = 160
	goto b
at:
	bL = Fn5459(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	if bL != 0 {
		U = bL
		goto bK
	}
	j = 0
	k = 160
	goto b
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bL:
	hq = m.Env.PyObject_GetAttr(m, U, c9)
	a = m.M
	ah = hq
	goto bM
bN:
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		e = ah
		goto g
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		e = ah
		goto g
	}
	dh = ah
	di = U
	goto ar
bt:
	hu = m.Env.PyObject_GetAttr(m, V, dd)
	a = m.M
	ai = hu
	goto bu
bv:
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		e = ai
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		e = ai
		goto g
	}
	dh = ai
	di = V
	goto ar
by:
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dk {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dk + 1
bQ:
	bO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dl {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dl + 1
bR:
	hx = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	aj = W
	s = bO
	t = hx
	goto bz
h:
	ga = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aj
	if bk == 0 {
		goto D
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gb {
		goto D
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gc
	if gc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto E
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if t == 0 {
		c = e
		d = K
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gf {
		c = e
		d = K
		goto a
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gg
	if gg != 0 {
		c = e
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = e
	d = K
	goto a
d:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if A == ad {
		goto F
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto F
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf == 0 {
		goto G
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fJ {
		goto G
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fK
	if fK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	if z == fL {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	fO = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fO)))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ji
	if B == 0 {
		goto bS
	}
	jj = m.G5
	if B != jj {
		goto bT
	}
bS:
	fP = 0
	if B == fP {
		goto I
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto I
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	fU = 0
	au = fU
	av = fU
	ch = fP
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	Fn5593(m, aO, b+92, b+88, b+84)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fV {
		goto au
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fW
	if fW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = ch
	if bg == 0 {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	if av == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	if au == 0 {
		goto L
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto L
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto av
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if jk == aw {
		goto av
	}
	jl = m.Env.PyException_SetTraceback(m, bi, aw)
	a = m.M
av:
	bj = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	*(*int32)(unsafe.Add(a, uint32(aO)+88)) = bi
	if bj == 0 {
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	if aw == 0 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	K = at
	goto h
n:
	z = 0
	A = bd
	at = be
	goto d
P:
	iV = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[112])))
	iW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fe == 0 {
		goto bV
	}
	iX = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, x, fd)
	a = m.M
	ac = iX
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	if ac != 0 {
		goto bX
	}
	z = p
	A = x
	at = aF
	goto d
bF:
	h5 = m.Env.PyObject_GetAttr(m, f, dO)
	a = m.M
	i = h5
	goto bG
c:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == bS {
		goto Q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	if o == dU {
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dV {
		goto R
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dW
	if dW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	dX = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	hM = m.G63
	a2 = 163
	if dX == 0 {
		K = a2
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	D = *(*int32)(unsafe.Add(a, uint32(hM)))
	if Y == D {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if dY&67108864 == 0 {
		goto bY
	}
	hO = Fn5582(m, Y, D)
	a = m.M
	bW = hO
aw:
	if bW == 0 {
		K = a2
		goto h
	}
S:
	d3 = m.G1
	Fn5456(m, d3+34097, 163, d3+939)
	a = m.M
	Fn5593(m, aX, b+120, b+116, b+124)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d4 + 1
bZ:
	hW = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[113])))
	hX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d6 == 0 {
		goto b0
	}
	hY = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, h, d5)
	a = m.M
	p = hY
b1:
	aF = 165
	if p != 0 {
		goto b2
	}
	bd = 0
	be = aF
	goto n
bA:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ax
	}
	hA = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dp, hB)
	a = m.M
	if hC != 0 {
		goto b3
	}
	o = 0
	goto c
ax:
	dq = Fn5459(m, bP)
	a = m.M
	if dq != 0 {
		u = dq
		goto an
	}
	o = 0
	goto c
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bB:
	hG = m.Env.PyObject_GetAttr(m, u, dr)
	a = m.M
	n = hG
	goto bC
bD:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dv + 1
b4:
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dw + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	bQ = 3
	bR = b + 96
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		C = ak
		X = al
		aY = bR
		aZ = bQ
		goto y
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		C = ak
		X = al
		aY = bR
		aZ = bQ
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	C = ak
	X = al
	aY = bR
	aZ = bQ
	goto y
bE:
	aE = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == aE {
		o = aE
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dQ {
		o = aE
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dR
	if dR != 0 {
		o = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	o = aE
	goto c
bY:
	hP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+84))
	if -1 < hQ {
		goto o
	}
	if -1 < dY {
		goto o
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if hR&1073741824 == 0 {
		goto o
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if hS&64 == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bT == 0 {
		goto b6
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if dZ < 1 {
		K = a2
		goto h
	}
	bU = bT + 16
	d0 = dZ
b7:
	hT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if hT == D {
		goto S
	}
	d1 = d0 + -1
	if d1 == 0 {
		K = a2
		goto h
	}
	bU = bU + 4
	d0 = d1
	goto b7
o:
	hV = m.Env.PyErr_GivenExceptionMatches(m, Y, D)
	a = m.M
	bW = hV
	goto aw
b6:
	bV = Y
b8:
	if bV == 0 {
		goto b9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if d2 != D {
		bV = d2
		goto b8
	}
	goto S
b9:
	hU = m.G14
	bW = base.B2i32(D == hU)
	goto aw
b0:
	hZ = m.Env.PyObject_GetAttr(m, h, d5)
	a = m.M
	p = hZ
	goto b1
b2:
	d7 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[107])))
	bX = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[113])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bX, h1)
	a = m.M
	if aG == 0 {
		goto ca
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		x = aG
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8 + 1
	x = aG
	goto P
ca:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ay
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, d9, h3)
	a = m.M
	if h4 != 0 {
		goto cb
	}
	z = p
	A = 0
	at = aF
	goto d
ay:
	ea = Fn5459(m, bX)
	a = m.M
	if ea != 0 {
		x = ea
		goto P
	}
	z = p
	A = 0
	at = aF
	goto d
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bH:
	h6 = m.G31
	if i == h6 {
		goto az
	}
	h7 = m.G30
	if i == h7 {
		goto az
	}
	h8 = m.G5
	if i != h8 {
		goto cc
	}
az:
	h9 = m.G31
	ec = base.B2i32(i == h9)
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if ec != 0 {
		goto e
	}
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bY = ia
ce:
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	if Z == 0 {
		goto cf
	}
	ib = m.G5
	if Z != ib {
		goto cg
	}
cf:
	ef = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if ef != 0 {
		bY = ef
		goto ce
	}
	bZ = 0
	E = bZ
	F = bZ
	G = bZ
ch:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ei
	ej = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[107])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[108])))
	ie = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, id, b1, ie)
	a = m.M
	if aH == ei {
		goto ci
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ek {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ek + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	H = aH
ck:
	ij = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[114])))
	ik = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if eo == 0 {
		goto cl
	}
	il = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, H, en)
	a = m.M
	q = il
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	if q != 0 {
		goto cn
	}
	b3 = H
aB:
	ep = 0
	eB = b3
	eC = ep
	eD = ep
co:
	Fn5428(m, eC)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	Fn5428(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	iu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5428(m, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn5428(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	eE = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if eE == ap {
		eF = ap
		goto cp
	}
	iv = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	eF = iv
cp:
	iw = m.G63
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.G25
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = Fn5492(m, eF, iz, ix)
	a = m.M
	if iA != 0 {
		goto cq
	}
	Fn5585(m, am, F, E, G)
	a = m.M
	c = e
	d = 172
	goto a
cc:
	eb = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= eb {
		ec = eb
		goto cd
	}
	c = e
	d = 170
	goto a
e:
	fa = m.G31
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		ay = e
		az = fa
		goto af
	}
	fc = m.G31
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	ay = e
	az = fc
	goto af
cg:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eg {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg + 1
cr:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eh {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eh + 1
cs:
	ic = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	E = Z
	F = b0
	G = ic
	goto ch
cq:
	eP = m.G1
	Fn5456(m, eP+34097, 172, eP+939)
	a = m.M
	Fn5593(m, am, b+124, b+112, b+116)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
ct:
	eR = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[115])))
	J = Fn5443(m, iC)
	a = m.M
	if J == eR {
		b8 = eR
		goto aC
	}
	iD = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[116])))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if eT == 0 {
		goto cu
	}
	iF = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, J, eS)
	a = m.M
	w = iF
cv:
	if w != 0 {
		goto cw
	}
	b8 = J
aC:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	Fn5428(m, b8)
	a = m.M
	Fn5594(m, a7, b+84, b+88, b+92)
	a = m.M
	Fn5593(m, a7, b+72, b+76, b+80)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e4 {
		goto aD
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e5
	if e5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5585(m, a7, iM, iN, iO)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5484(m, a7, iP, iQ, iR)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	Fn5585(m, am, F, E, G)
	a = m.M
	c = e
	d = 174
	goto a
cx:
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eI
	if F == eI {
		goto T
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if E == 0 {
		goto U
	}
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	if G == 0 {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto e
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
cn:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(q)+4))
	io = m.G43
	if in == io {
		goto cy
	}
	I = 0
	aa = q
	a3 = -2147483647
	a4 = bD
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iq
	ew = 0
	aI = Fn5445(m, aa, a4, a3, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	if I == ew {
		goto W
	}
	ex = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ez {
		goto aG
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA
	if eA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if aI != 0 {
		goto cx
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+120))
	is = *(*int32)(unsafe.Add(a, uint32(b)+116))
	it = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eB = ir
	eC = it
	eD = is
	goto co
ci:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aH
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, el, ih)
	a = m.M
	if ii != 0 {
		goto cz
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = em
	b3 = em
	goto aB
aH:
	b2 = Fn5459(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	if b2 != 0 {
		H = b2
		goto ck
	}
	b3 = 0
	goto aB
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cl:
	im = m.Env.PyObject_GetAttr(m, H, en)
	a = m.M
	q = im
	goto cm
cy:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	es = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < es {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = es + 1
cA:
	et = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < et {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = et + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	b4 = 2
	b5 = b + 96
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		I = an
		aa = ao
		a3 = b4
		a4 = b5
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		I = an
		aa = ao
		a3 = b4
		a4 = b5
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = an
	aa = ao
	a3 = b4
	a4 = b5
	goto V
cC:
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5428(m, iS)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	iT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5428(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	iU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5428(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	Fn5585(m, am, F, E, G)
	a = m.M
	goto e
cu:
	iG = m.Env.PyObject_GetAttr(m, J, eS)
	a = m.M
	w = iG
	goto cv
cw:
	eU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eU {
		goto aK
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eV
	if eV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	iH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iI = m.G43
	if iH == iI {
		goto cD
	}
	ab = w
	aL = 0
	a5 = -2147483646
	a6 = bD
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iK
	e0 = Fn5445(m, ab, a6, a5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e0
	Fn5428(m, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e1 {
		aM = e0
		goto cE
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2
	if e2 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cF:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aM = iL
cE:
	if aM != 0 {
		goto cC
	}
	b8 = 0
	goto aC
cD:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW + 1
cG:
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eX + 1
cH:
	b6 = 3
	b7 = b + 96
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eY {
		ab = aJ
		aL = aK
		a5 = b6
		a6 = b7
		goto X
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eZ
	if eZ != 0 {
		ab = aJ
		aL = aK
		a5 = b6
		a6 = b7
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ab = aJ
	aL = aK
	a5 = b6
	a6 = b7
	goto X
bV:
	iY = m.Env.PyObject_GetAttr(m, x, fd)
	a = m.M
	ac = iY
	goto bW
bX:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aL
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	fh = Fn5595(m, p, ac)
	a = m.M
	if !(0 <= fh) {
		z = p
		A = 0
		at = aF
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aM:
	fk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fk {
		goto aN
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fl
	if fl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fm
	if fh == fm {
		goto cI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iZ = m.G17
	if ca != iZ {
		goto cJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fn {
		y = g
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fn + 1
	y = g
aO:
	fw = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = je
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	fx = 166
	jf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aN = Fn5589(m, b+96, jf+21, fy<<25>>31+int32(uint32(fy)>>2)&7)
	a = m.M
	if aN == 0 {
		bd = y
		be = fx
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	jg = m.G6
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	as = Fn5445(m, jh, b+68, -2147483647, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	fB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fB {
		goto aQ
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fC
	if fC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	fD = 0
	if as == fD {
		z = fD
		A = cb
		at = fx
		goto d
	}
	cc = 0
	Fn5446(m, as, cc, cc, cc)
	a = m.M
	cd = 166
	ce = b + 112
	fE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fE {
		bb = ce
		bc = cd
		goto Y
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fF
	if fF != 0 {
		bb = ce
		bc = cd
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bb = ce
	bc = cd
Y:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	bd = fG
	be = bc
	goto n
cI:
	fo = m.Env.PyThreadState_Get(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if jb == ar {
		goto cK
	}
	jc = m.Env.PyException_SetTraceback(m, h, ar)
	a = m.M
cK:
	ba = *(*int32)(unsafe.Add(a, uint32(fo)+88))
	*(*int32)(unsafe.Add(a, uint32(fo)+88)) = h
	if ba == 0 {
		goto Z
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fp {
		goto Z
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq
	if fq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	if a9 == 0 {
		goto aa
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		goto aa
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fs
	if fs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	if ar == 0 {
		goto ab
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fv
	bb = b + 124
	bc = 168
	goto Y
cJ:
	i0 = m.G36
	if ca != i0 {
		goto cL
	}
	i1 = m.G36
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+44))
	i3 = m.T0[i2].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a8 = i3
aR:
	if a8 != 0 {
		y = a8
		goto aO
	}
	bd = 0
	be = 166
	goto n
cL:
	i4 = m.G35
	if ca == i4 {
		i5 = m.G35
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)+44))
		i7 = m.T0[i6].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		a8 = i7
		goto aR
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[121])))
	ja = m.Env.PyObject_Format(m, g, i9)
	a = m.M
	a8 = ja
	goto aR
bT:
	cf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fS {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fS + 1
cM:
	aP = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aP != 0 {
		goto cN
	}
	cg = 0
aS:
	au = cg
	av = cf
	ch = B
	goto bU
cN:
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		cg = aP
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fT + 1
	cg = aP
	goto aS
}
func Fn5653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gy, b, aG, gz, bf, bg, bY, bh, bZ, bi, b0, bj, b1, bk, b2, bl int32
	var b3, bm, gA, gB, b4, gC, b5, gD, b6, V, b7, gE, b8, gF, b9, W int32
	var gG, bn, gH, bo, gI, bp, gJ, bq, aH, ca, cb, aI, cc, br, bs, bt int32
	var cd, bu, ce, bv, cf, bw, cg, gK, ch, gL, ci, bx, gM, cj, gN, ck int32
	var aj, gO, cl, cm, gP, gQ, gR, L, v, N, gS, gT, gU, c, cn, co int32
	var q, cp, cq, cr, aJ, by, gV, gW, gX, cs, ct, gY, gZ, j, cu, cv int32
	var cw, cx, g0, g1, aK, cy, bz, cz, cA, cB, cC, cD, g2, cE, g3, cF int32
	var g4, g5, O, cG, g6, g7, g8, cH, cI, g9, cJ, ha, cK, hb, hc, cL int32
	var hd, cM, he, cN, hf, hg, cO, cP, cQ, hh, hi, P, cR, cS, hj, cT int32
	var hk, cU, hl, hm, cV, cW, cX, cY, hn, cZ, ho, c0, hp, hq, c1, hr int32
	var c2, hs, c3, ht, hu, hv, hw, c4, hx, c5, hy, c6, hz, hA, hB, hC int32
	var c7, hD, hE, w, hF, c8, hG, c9, hH, hI, k, aL, da, db, hJ, dc int32
	var hK, dd, hL, hM, X, hN, hO, bA, bB, de, df, dg, dh, di, ak, bC int32
	var dj, x, dk, dl, dm, dn, hP, do, hQ, dp, hR, hS, e, dq, dr, hT int32
	var hU, y, hV, ds, hW, dt, hX, hY, r, du, dv, hZ, h0, bD, bE, dw int32
	var dx, dy, dz, al, dA, bF, dB, l, dC, dD, h1, h2, h3, h4, dE, dF int32
	var dG, dH, h5, h6, z, h7, dI, h8, dJ, h9, ia, s, bG, dK, dL, ib int32
	var ic, bH, bI, dM, dN, dO, dP, bJ, dQ, am, dR, n, dS, dT, id, ie int32
	var ig, ih, dU, dV, dW, dX, ii, ij, A, ik, dY, il, dZ, im, in, t int32
	var d0, d1, io, ip, bK, bL, d2, d3, d4, d5, an, d6, bM, d7, o, d8 int32
	var d9, iq, ir, is, it, ea, eb, ec, ed, iu, iv, B, iw, ee, ix, ef int32
	var iy, iz, iA, iB, eg, iC, eh, iD, ei, iE, iF, iG, iH, ej, iI, ek int32
	var iJ, el, iK, iL, iM, iN, em, bN, iO, iP, aM, iQ, iR, ao, bO, en int32
	var eo, iS, ep, iT, eq, iU, iV, p, er, es, iW, et, iX, eu, iY, iZ int32
	var Y, i0, i1, bP, bQ, ev, ew, ex, ey, ez, bR, ap, eA, i2, aN, eB int32
	var eC, eD, eE, eF, eG, i3, eH, i4, eI, i5, i6, g, eJ, i7, eK, i8 int32
	var eL, i9, ja, u, eM, jb, eN, jc, eO, jd, je, Z, eP, eQ, eR, jf int32
	var jg, aO, eS, eT, eU, eV, eW, eX, eY, eZ, jh, e0, ji, e1, jj, jk int32
	var f, e2, jl, e3, jm, e4, jn, jo, C, e5, jp, e6, jq, e7, jr, js int32
	var Q, jt, e8, ju, e9, jv, jw, aa, jx, jy, aP, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, jz, jA, fm, jB, fn, jC, jD, h, fo int32
	var jE, jF, D, jG, fp, jH, fq, jI, jJ, ab, fr, fs, jK, jL, jM, aQ int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, d, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, bS, ac, ad, ae, fP, fQ, bT, bU, bV int32
	var aR, af, aq, ar, as, at, au, av, fR, fS, E, F, G, H, I, J int32
	var fT, fU, aw, ax, ay, az, aA, aS, aT, aU, aV, aW, fV, fW, aB, aC int32
	var aD, aE, aX, aY, aZ, a0, fX, fY, R, S, T, fZ, f0, f1, f2, f3 int32
	var ag, U, f4, bW, ah, ai, f5, f6, i, f7, K, a1, f8, f9, a2, ga int32
	var gb, a3, gc, gd, a4, ge, gf, a5, gg, gh, a6, gi, gj, a7, a8, jN int32
	var jO, jP, a9, gk, gl, ba, gm, gn, bb, gp, gq, bc, gr, gs, bd, gt int32
	var gu, be, gv, gw, gx, aF int32
	var bX, jQ, jR, jS int64
	_, _, _ = gO, gR, jP
	gy = m.G0
	b = gy - 128
	m.G0 = b
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	aG = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gz
	jQ = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jS
	if l3 == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto k
	}
	if bf == 0 {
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
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 24710
	gO = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aN
	}
	cl = aj + 5792
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	if l2 < 4 {
		goto aP
	}
	cm = 6
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	gP = m.G10
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, aj+98279, b)
	a = m.M
f:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto l
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto l
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb == 0 {
		goto m
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gp {
		goto m
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gq
	if gq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc == 0 {
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gr {
		goto n
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gs
	if gs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto o
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gt {
		goto o
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gu
	if gu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be == 0 {
		goto p
	}
	gv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gv {
		goto p
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gw
	if gw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
p:
	gx = m.G1
	Fn5456(m, gx+79134, 489, gx+939)
	a = m.M
	aF = 0
g:
	m.G0 = b + 128
	return aF
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 == 0 {
		goto f
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gk {
		goto f
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gl
	if gl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 24710
	jN = m.G10
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, a8+98279, b+32)
	a = m.M
	goto k
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto aR
	}
	gS = m.G1
	gT = m.G6
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+46286)
	a = m.M
	i = 490
b:
	f7 = m.G1
	Fn5456(m, f7+79134, i, f7+939)
	a = m.M
	K = 0
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a2 == 0 {
		goto r
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ga {
		goto r
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gb
	if gb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto s
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gc {
		goto s
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gd
	if gd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto t
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ge {
		goto t
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gf
	if gf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		goto u
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gg {
		goto u
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gh
	if gh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		aF = K
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gi {
		aF = K
		goto g
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gj
	if gj != 0 {
		aF = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aF = K
	goto g
D:
	bq = 0
	switch l2 + -4 {
	case 0:
		br = bq
		bs = bq
		goto K
	case 1:
		cb = bq
		goto L
	case 2:
		goto aS
	default:
		goto aM
	}
E:
	bm = 0
	gA = m.G1
	gB = Fn5575(m, l3, l1+l2<<2, b+64, bm, b+96, l2, bf, gA+81865, bm)
	a = m.M
	if gB < bm {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b4 != 0 {
		V = b4
		goto aT
	}
	gC = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < b5 {
		goto aU
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = b5 + 1
aU:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	V = b6
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b7 != 0 {
		W = b7
		goto aV
	}
	gE = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < b8 {
		goto aW
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = b8 + 1
aW:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	W = b9
aV:
	if 3 < uint32(l2) {
		L = W
		v = V
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gG != 0 {
		goto aX
	}
	a7 = l2
	goto h
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	goto E
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto F
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	goto G
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bZ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	goto I
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bY + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	goto J
aX:
	bn = l2 + 1
	if bn == 4 {
		L = W
		v = V
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+96+bn<<2)))
	if gH == 0 {
		a7 = bn
		goto h
	}
	bo = l2 + 2
	if bo == 4 {
		L = W
		v = V
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+96+bo<<2)))
	if gI == 0 {
		a7 = bo
		goto h
	}
	bp = l2 + 3
	if bp == 4 {
		L = W
		v = V
		goto c
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b+96+bp<<2)))
	if gJ == 0 {
		a7 = bp
		goto h
	}
	L = W
	v = V
	goto c
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ce + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cf {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cf + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cg + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bs != 0 {
		bx = bs
		goto a8
	}
	gK = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ch {
		goto a9
	}
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(gL))) = ch + 1
a9:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	bx = ci
a8:
	if br != 0 {
		L = br
		v = bx
		goto c
	}
	gM = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cj {
		goto ba
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cj + 1
ba:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	L = ck
	v = bx
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	br = cb
	bs = aI
	goto K
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cb = aH
	goto L
aN:
	cl = aj + 6863
	goto aO
aP:
	cm = 4
	goto aQ
aR:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cn + 1
bd:
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cq = b + 68
	cr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[126])))
	by = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[127])))
	if by != gV {
		goto be
	}
	cs = 24
bf:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ+cs)))
	if ct == 0 {
		goto M
	}
	gY = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, cq, -2147483646, 0)
	a = m.M
	j = gY
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		goto N
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cv
	if cv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	cw = 490
	if j == 0 {
		i = cw
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cx + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aK = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto v
	}
	bz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		cA = bz
		goto bi
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto v
	}
	cA = cz
bi:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aK == 0 {
		i = cw
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cC {
		goto O
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cD
	if cD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	g2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[129])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cF == 0 {
		goto bj
	}
	g4 = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	O = g4
bk:
	if O != 0 {
		goto bl
	}
	i = 491
	goto b
M:
	gZ = m.Env.PyObject_VectorcallDict(m, aJ, cq, int32(-2147483646), int32(0))
	a = m.M
	j = gZ
	goto bg
be:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(by)+85)))
	if gW&8 == 0 {
		goto M
	}
	gX = *(*int32)(unsafe.Add(a, uint32(by)+28))
	cs = gX
	goto bf
bj:
	g5 = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	O = g5
	goto bk
bl:
	cG = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[130])))
	g8 = m.Env.PyObject_SetItem(m, O, g7, q)
	a = m.M
	if cG <= g8 {
		goto bm
	}
	bT = O
	bU = cG
	bV = 491
P:
	aR = 0
	af = bT
	aq = bU
	ar = aR
	as = bV
	at = aR
	au = aR
	av = aR
w:
	fR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fR {
		goto Q
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fS
	if fS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	if ar == 0 {
		aw = aq
		ax = as
		ay = at
		az = au
		aA = av
		goto x
	}
	E = aq
	F = ar
	G = as
	H = at
	I = au
	J = av
d:
	fT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fT {
		aw = E
		ax = G
		ay = H
		az = I
		aA = J
		goto x
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fU
	if fU != 0 {
		aw = E
		ax = G
		ay = H
		az = I
		aA = J
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aw = E
	ax = G
	ay = H
	az = I
	aA = J
x:
	if ay == 0 {
		aB = aw
		aC = ax
		aD = az
		aE = aA
		goto y
	}
	aS = aw
	aT = ax
	aU = ay
	aV = az
	aW = aA
bn:
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		aB = aS
		aC = aT
		aD = aV
		aE = aW
		goto y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		aB = aS
		aC = aT
		aD = aV
		aE = aW
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aB = aS
	aC = aT
	aD = aV
	aE = aW
y:
	if aE == 0 {
		R = aB
		S = aC
		T = aD
		goto z
	}
	aX = aB
	aY = aC
	aZ = aD
	a0 = aE
bo:
	fX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fX {
		R = aX
		S = aY
		T = aZ
		goto z
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fY
	if fY != 0 {
		R = aX
		S = aY
		T = aZ
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	R = aX
	S = aY
	T = aZ
z:
	if R == 0 {
		ag = S
		U = T
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fZ {
		ag = S
		U = T
		goto e
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f0
	if f0 != 0 {
		ag = S
		U = T
		goto e
	}
	f1 = R
	f2 = S
	f3 = T
bp:
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	ag = f2
	U = f3
e:
	f4 = m.G1
	Fn5456(m, f4+79134, ag, f4+939)
	a = m.M
	bW = 0
	if U == bW {
		K = bW
		goto i
	}
	ah = bW
	ai = U
A:
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f5 {
		K = ah
		goto i
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f6
	if f6 != 0 {
		K = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	K = ah
	goto i
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto R
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	g9 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[131])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if cK == 0 {
		goto bq
	}
	hb = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, c, cJ, cp)
	a = m.M
	cL = hb
br:
	if 0 <= cL {
		goto bs
	}
	i = 492
	goto b
bq:
	hc = m.Env.PyObject_SetAttr(m, c, cJ, cp)
	a = m.M
	cL = hc
	goto br
bs:
	hd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[132])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if cN == 0 {
		goto bt
	}
	hf = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c, cM, q)
	a = m.M
	cO = hf
bu:
	if 0 <= cO {
		goto bv
	}
	i = 493
	goto b
bt:
	hg = m.Env.PyObject_SetAttr(m, c, cM, q)
	a = m.M
	cO = hg
	goto bu
bv:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cP + 1
bw:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	P = m.Env.PyObject_VectorcallMethod(m, hi, b+64, int32(-2147483647), cQ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto S
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if P == 0 {
		i = 494
		goto b
	}
	hj = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[134])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(hk)+76))
	if cU == 0 {
		goto bx
	}
	hl = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, P)
	a = m.M
	cV = hl
by:
	cW = 0
	if cW <= cV {
		goto bz
	}
	bT = P
	bU = cW
	bV = 494
	goto P
bx:
	hm = m.Env.PyObject_SetAttr(m, c, cT, P)
	a = m.M
	cV = hm
	goto by
bz:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	hn = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[135])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if c0 == 0 {
		goto bA
	}
	hp = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, cZ, co)
	a = m.M
	c1 = hp
bB:
	if 0 <= c1 {
		goto bC
	}
	i = 495
	goto b
bA:
	hq = m.Env.PyObject_SetAttr(m, c, cZ, co)
	a = m.M
	c1 = hq
	goto bB
bC:
	hr = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[136])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hs)+76))
	if c3 == 0 {
		goto bD
	}
	ht = m.G30
	hu = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, ht)
	a = m.M
	c4 = hu
bE:
	if 0 <= c4 {
		goto bF
	}
	i = 496
	goto b
bD:
	hv = m.G30
	hw = m.Env.PyObject_SetAttr(m, c, c2, hv)
	a = m.M
	c4 = hw
	goto bE
bF:
	hx = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[137])))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hy)+76))
	if c6 == 0 {
		goto bG
	}
	hz = m.G30
	hA = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, hz)
	a = m.M
	c7 = hA
bH:
	if 0 <= c7 {
		goto bI
	}
	i = 497
	goto b
bG:
	hB = m.G30
	hC = m.Env.PyObject_SetAttr(m, c, c5, hB)
	a = m.M
	c7 = hC
	goto bH
bI:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[138])))
	w = Fn5443(m, hE)
	a = m.M
	if w == 0 {
		i = 499
		goto b
	}
	hF = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[139])))
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if c9 == 0 {
		goto bJ
	}
	hH = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, w, c8)
	a = m.M
	k = hH
bK:
	if k != 0 {
		goto bL
	}
	aL = 0
	E = aL
	F = w
	G = 499
	H = aL
	I = aL
	J = aL
	goto d
bJ:
	hI = m.Env.PyObject_GetAttr(m, w, c8)
	a = m.M
	k = hI
	goto bK
bL:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto U
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	hJ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[134])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dd == 0 {
		goto bM
	}
	hL = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	X = hL
bN:
	if X != 0 {
		goto bO
	}
	ac = k
	ad = 499
	ae = 0
B:
	fP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fP {
		ag = ad
		U = ae
		goto e
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fQ
	if fQ != 0 {
		ag = ad
		U = ae
		goto e
	}
	f1 = ac
	f2 = ad
	f3 = ae
	goto bp
bM:
	hM = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	X = hM
	goto bN
bO:
	hN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hO = m.G43
	if hN == hO {
		goto bP
	}
	di = b + 68
	ak = k
	bC = 0
	dj = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	x = Fn5445(m, ak, di, dj, 0)
	a = m.M
	Fn5428(m, bC)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dk {
		goto V
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dl
	if dl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto W
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	if x != 0 {
		goto bR
	}
	i = 499
	goto b
bP:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < de {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = de + 1
bS:
	df = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < df {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = df + 1
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto X
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	di = b + 64
	ak = bA
	bC = bB
	dj = 2
	goto bQ
bR:
	hP = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[140])))
	hQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dp == 0 {
		goto bU
	}
	hR = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, x, do)
	a = m.M
	e = hR
bV:
	if e != 0 {
		goto bW
	}
	bT = x
	bU = 0
	bV = 499
	goto P
bU:
	hS = m.Env.PyObject_GetAttr(m, x, do)
	a = m.M
	e = hS
	goto bV
bW:
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[141])))
	y = Fn5443(m, hU)
	a = m.M
	if y != 0 {
		goto bX
	}
	d = 500
a:
	fE = m.G1
	Fn5456(m, fE+79134, d, fE+939)
	a = m.M
	ah = 0
	ai = e
	goto A
Z:
	bS = 0
	E = bS
	F = fN
	G = fO
	H = bS
	I = e
	J = bS
	goto d
aa:
	af = fI
	aq = fJ
	ar = 0
	as = fK
	at = fL
	au = e
	av = fM
	goto w
ab:
	fH = 0
	aS = fH
	aT = fF
	aU = fG
	aV = e
	aW = fH
	goto bn
bX:
	hV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[142])))
	hW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dt == 0 {
		goto bY
	}
	hX = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, y, ds)
	a = m.M
	r = hX
bZ:
	if r != 0 {
		goto b0
	}
	fN = y
	fO = 500
	goto Z
bY:
	hY = m.Env.PyObject_GetAttr(m, y, ds)
	a = m.M
	r = hY
	goto bZ
b0:
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	hZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = m.G43
	if hZ == h0 {
		goto b1
	}
	al = r
	dA = b + 68
	bF = 0
	dB = -2147483647
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	l = Fn5445(m, al, dA, dB, 0)
	a = m.M
	Fn5428(m, bF)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	if l != 0 {
		goto b3
	}
	d = 500
	goto a
b1:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dw {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dw + 1
b4:
	dx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dx {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dx + 1
b5:
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ae
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	al = bD
	dA = b + 64
	bF = bE
	dB = 2
	goto b2
b3:
	h1 = m.G31
	if l == h1 {
		goto af
	}
	h2 = m.G30
	if l == h2 {
		goto af
	}
	h3 = m.G5
	if l != h3 {
		goto b6
	}
af:
	h4 = m.G31
	dF = base.B2i32(l == h4)
b7:
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if dF != 0 {
		goto C
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[141])))
	z = Fn5443(m, h6)
	a = m.M
	if z != 0 {
		goto b8
	}
	d = 501
	goto a
b6:
	dE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dE {
		dF = dE
		goto b7
	}
	ac = l
	ad = 500
	ae = e
	goto B
b9:
	iS = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[143])))
	iT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eq == 0 {
		goto ca
	}
	iU = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, B, ep)
	a = m.M
	p = iU
cb:
	if p != 0 {
		goto cc
	}
	fN = B
	fO = 508
	goto Z
cd:
	iw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[132])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ix)+76))
	if ef == 0 {
		goto ce
	}
	iy = m.G5
	iz = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, iy)
	a = m.M
	eg = iz
cf:
	if 0 <= eg {
		goto cg
	}
	d = 503
	goto a
C:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[138])))
	B = Fn5443(m, iv)
	a = m.M
	if B != 0 {
		goto b9
	}
	d = 508
	goto a
b8:
	h7 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[144])))
	h8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if dJ == 0 {
		goto ch
	}
	h9 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, z, dI)
	a = m.M
	s = h9
ci:
	if s != 0 {
		goto cj
	}
	bG = 0
	fI = z
	fJ = bG
	fK = 501
	fL = bG
	fM = bG
	goto aa
ch:
	ia = m.Env.PyObject_GetAttr(m, z, dI)
	a = m.M
	s = ia
	goto ci
cj:
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto ah
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	ib = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ic = m.G43
	if ib == ic {
		goto ck
	}
	bJ = 0
	dQ = b + 68
	am = s
	dR = -2147483647
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	n = Fn5445(m, am, dQ, dR, 0)
	a = m.M
	Fn5428(m, bJ)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dS {
		goto ai
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dT
	if dT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	if n != 0 {
		goto cm
	}
	d = 501
	goto a
ck:
	bH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dM {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dM + 1
cn:
	dN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dN {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dN + 1
co:
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto aj
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bJ = bI
	dQ = b + 64
	am = bH
	dR = 2
	goto cl
cm:
	id = m.G31
	if n == id {
		goto ak
	}
	ie = m.G30
	if n == ie {
		goto ak
	}
	ig = m.G5
	if n != ig {
		goto cp
	}
ak:
	ih = m.G31
	dV = base.B2i32(n == ih)
cq:
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dW {
		goto al
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	if dX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	if dV != 0 {
		goto C
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[141])))
	A = Fn5443(m, ij)
	a = m.M
	if A != 0 {
		goto cr
	}
	d = 502
	goto a
cp:
	dU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dU {
		dV = dU
		goto cq
	}
	ac = n
	ad = 501
	ae = e
	goto B
cr:
	ik = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[145])))
	il = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dZ == 0 {
		goto cs
	}
	im = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, A, dY)
	a = m.M
	t = im
ct:
	if t != 0 {
		goto cu
	}
	fF = 502
	fG = A
	goto ab
cs:
	in = m.Env.PyObject_GetAttr(m, A, dY)
	a = m.M
	t = in
	goto ct
cu:
	d0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d0 {
		goto am
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	if d1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	io = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ip = m.G43
	if io == ip {
		goto cv
	}
	an = t
	d6 = b + 68
	bM = 0
	d7 = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	o = Fn5445(m, an, d6, d7, 0)
	a = m.M
	Fn5428(m, bM)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	if o != 0 {
		goto cx
	}
	d = 502
	goto a
cv:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < d2 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = d2 + 1
cy:
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3 + 1
cz:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	an = bK
	d6 = b + 64
	bM = bL
	d7 = 2
	goto cw
cx:
	iq = m.G31
	if o == iq {
		goto ap
	}
	ir = m.G30
	if o == ir {
		goto ap
	}
	is = m.G5
	if o != is {
		goto cA
	}
ap:
	it = m.G31
	eb = base.B2i32(o == it)
cB:
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	if eb == 0 {
		goto cd
	}
	goto C
cA:
	ea = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= ea {
		eb = ea
		goto cB
	}
	ac = o
	ad = 502
	ae = e
	goto B
ce:
	iA = m.G5
	iB = m.Env.PyObject_SetAttr(m, c, ee, iA)
	a = m.M
	eg = iB
	goto cf
cg:
	iC = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[134])))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(iD)+76))
	if ei == 0 {
		goto cC
	}
	iE = m.G5
	iF = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, c, eh, iE)
	a = m.M
	ej = iF
cD:
	if 0 <= ej {
		goto cE
	}
	d = 504
	goto a
cC:
	iG = m.G5
	iH = m.Env.PyObject_SetAttr(m, c, eh, iG)
	a = m.M
	ej = iH
	goto cD
cE:
	iI = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[135])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if el == 0 {
		goto cF
	}
	iK = m.G5
	iL = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, c, ek, iK)
	a = m.M
	em = iL
cG:
	if 0 <= em {
		goto cH
	}
	d = 505
	goto a
cF:
	iM = m.G5
	iN = m.Env.PyObject_SetAttr(m, c, ek, iM)
	a = m.M
	em = iN
	goto cG
cH:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iP
	aM = 506
	iQ = m.G25
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ao = Fn5445(m, iR, b+68, -2147483647, bN)
	a = m.M
	if ao == bN {
		d = aM
		goto a
	}
	bO = 0
	Fn5446(m, ao, bO, bO, bO)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < en {
		d = aM
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo
	if eo != 0 {
		d = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = aM
	goto a
ca:
	iV = m.Env.PyObject_GetAttr(m, B, ep)
	a = m.M
	p = iV
	goto cb
cc:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	iW = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[134])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if eu == 0 {
		goto cI
	}
	iY = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	Y = iY
cJ:
	if Y != 0 {
		goto cK
	}
	fF = 508
	fG = p
	goto ab
cI:
	iZ = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	Y = iZ
	goto cJ
cK:
	i0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i1 = m.G43
	if i0 == i1 {
		goto cL
	}
	ez = b + 68
	bR = 0
	ap = p
	eA = -2147483646
cM:
	i2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = Fn5445(m, ap, ez, eA, 0)
	a = m.M
	Fn5428(m, bR)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
at:
	if aN != 0 {
		goto cN
	}
	d = 508
	goto a
cL:
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ev {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ev + 1
cO:
	ew = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ew {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ew + 1
cP:
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		goto au
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ey
	if ey != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	ez = b + 64
	bR = bQ
	ap = bP
	eA = 3
	goto cM
cN:
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
av:
	i3 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[131])))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eI == 0 {
		goto cQ
	}
	i5 = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	g = i5
cR:
	if g != 0 {
		goto cS
	}
	d = 510
	goto a
cQ:
	i6 = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	g = i6
	goto cR
cS:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ + 1
cT:
	i7 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[135])))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eL == 0 {
		goto cU
	}
	i9 = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, c, eK)
	a = m.M
	u = i9
cV:
	if u != 0 {
		goto cW
	}
	eM = 0
	E = eM
	F = g
	G = 510
	H = g
	I = e
	J = eM
	goto d
cU:
	ja = m.Env.PyObject_GetAttr(m, c, eK)
	a = m.M
	u = ja
	goto cV
cW:
	jb = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[147])))
	jc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eO == 0 {
		goto cX
	}
	jd = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, u, eN)
	a = m.M
	Z = jd
cY:
	if Z != 0 {
		goto cZ
	}
	eP = 0
	af = u
	aq = eP
	ar = g
	as = 510
	at = g
	au = e
	av = eP
	goto w
cX:
	je = m.Env.PyObject_GetAttr(m, u, eN)
	a = m.M
	Z = je
	goto cY
cZ:
	eQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eQ {
		goto aw
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eR
	if eR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aO = m.Env.PyObject_VectorcallMethod(m, jg, b+64, int32(-2147483645), int32(0))
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eS {
		goto ax
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eT
	if eT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eW {
		goto az
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eX
	if eX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	if aO == 0 {
		d = 510
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	jh = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[131])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e1 == 0 {
		goto c0
	}
	jj = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	f = jj
c1:
	if f != 0 {
		goto c2
	}
	d = 512
	goto a
c0:
	jk = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	f = jk
	goto c1
c2:
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e2 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e2 + 1
c3:
	jl = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[149])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if e4 == 0 {
		goto c4
	}
	jn = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	C = jn
c5:
	e5 = 0
	if C != 0 {
		goto c6
	}
	E = e5
	F = f
	G = 512
	H = 0
	I = e
	J = f
	goto d
c4:
	jo = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	C = jo
	goto c5
c6:
	jp = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[134])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if e7 == 0 {
		goto c7
	}
	jr = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	Q = jr
c8:
	if Q != 0 {
		goto c9
	}
	E = e5
	F = f
	G = 513
	H = C
	I = e
	J = f
	goto d
c7:
	js = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	Q = js
	goto c8
c9:
	jt = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[150])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if e9 == 0 {
		goto da
	}
	jv = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	aa = jv
db:
	if aa != 0 {
		goto dc
	}
	af = Q
	aq = 0
	ar = f
	as = 513
	at = C
	au = e
	av = f
	goto w
da:
	jw = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	aa = jw
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aP = m.Env.PyObject_VectorcallMethod(m, jy, b+64, int32(-2147483644), int32(0))
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		goto aB
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto aD
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aE:
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	if aP == 0 {
		d = 512
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aG:
	jz = m.G5
	if v == jz {
		goto j
	}
	jA = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[131])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fn == 0 {
		goto dd
	}
	jC = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	h = jC
de:
	if h != 0 {
		goto df
	}
	d = 516
	goto a
j:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		ah = fB
		ai = e
		goto A
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	ah = fD
	ai = e
	goto A
dd:
	jD = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	h = jD
	goto de
df:
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fo + 1
dg:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[151])))
	D = Fn5443(m, jF)
	a = m.M
	if D == 0 {
		aX = h
		aY = 516
		aZ = e
		a0 = h
		goto bo
	}
	jG = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[152])))
	jH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if fq == 0 {
		goto dh
	}
	jI = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, D, fp)
	a = m.M
	ab = jI
di:
	if ab != 0 {
		goto dj
	}
	fI = D
	fJ = h
	fK = 516
	fL = 0
	fM = h
	goto aa
dh:
	jJ = m.Env.PyObject_GetAttr(m, D, fp)
	a = m.M
	ab = jJ
	goto di
dj:
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aH:
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aQ = m.Env.PyObject_VectorcallMethod(m, jM, b+64, int32(-2147483644), int32(0))
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aI:
	fv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fv {
		goto aJ
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fw
	if fw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	fx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fx {
		goto aK
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fy
	if fy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aK:
	if aQ == 0 {
		d = 516
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fz {
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fA
	if fA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto j
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hR, b, aK, hS, cI, bK, bL, cJ, bM, cK, bN, cL, bO, cM, hT, hU int32
	var cN, hV, cO, hW, cP, aL, cQ, hX, cR, hY, cS, aM, cT, hZ, cU, h0 int32
	var cV, aN, cW, aO, cX, aP, h1, bP, h2, bQ, aQ, cY, cZ, aR, c0, bR int32
	var bS, bT, c1, bU, c2, h3, c3, h4, c4, c5, h5, c6, h6, c7, c8, h7 int32
	var c9, h8, h9, aS, da, ia, an, ib, db, dc, ic, id, ie, T, x, c int32
	var aT, dd, l, bV, de, ig, ih, ii, ij, df, dg, dh, di, ik, y, dj int32
	var il, im, dk, dl, dm, dn, do, in, io, bW, dp, ip, iq, dq, dr, ir int32
	var bX, is, ao, ds, dt, it, iu, iv, du, bY, z, iw, ix, aU, aV, dv int32
	var dw, dx, dy, dz, U, dA, ap, g, dB, dC, dD, dE, dF, bZ, b0, dG int32
	var iy, iz, dH, iA, b1, dI, dJ, b2, iB, iC, iD, iE, dK, dL, dM, dN int32
	var iF, iG, iH, b3, dO, dP, b4, aq, dQ, dR, k, dS, dT, iI, dU, b5 int32
	var dV, iJ, iK, dW, dX, aW, f, dY, iL, iM, dZ, d0, d1, b6, d2, iN int32
	var d3, d4, iO, iP, iQ, d5, d6, iR, aX, b7, d7, h, d8, iS, iT, d9 int32
	var b8, iU, iV, iW, iX, ar, ea, aY, b9, eb, ec, ed, ee, iY, ca, iZ int32
	var as, ef, eg, i0, i1, i2, eh, cb, O, i3, ei, i4, ej, i5, i6, n int32
	var ek, el, em, en, i7, i8, aZ, a0, eo, ep, eq, er, es, at, et, V int32
	var eu, W, ev, ew, ex, ey, ez, eA, cc, eB, eC, X, P, eD, p, i9 int32
	var cd, Q, ja, eE, ce, eF, cf, eG, jb, a1, i, j, eH, jc, cg, jd int32
	var au, eI, eJ, je, jf, jg, ch, A, jh, eK, ji, eL, jj, jk, o, eM int32
	var eN, jl, eO, jm, eP, jn, jo, R, jp, jq, a2, ci, eQ, eR, eS, eT int32
	var Y, av, eU, eV, aw, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, a3 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, a4, fh, fi, a5, fj int32
	var fk, a6, fl, fm, B, cj, fn, Z, fo, aa, fp, q, d, fq, jr, ck int32
	var js, ax, fr, fs, jt, ju, jv, ft, e, jw, jx, jy, jz, fu, jA, fv int32
	var cl, fw, fx, cm, fy, jB, fz, cn, fA, jC, ay, fB, co, cp, fC, jD int32
	var fD, cq, ab, jE, jF, jG, a7, cr, fE, cs, fF, jH, fG, ct, fH, jI int32
	var fI, az, cu, jJ, a8, fJ, fK, jK, jL, a9, fL, fM, fN, fO, fP, fQ int32
	var aA, fR, jM, fS, jN, cv, jO, aB, fT, fU, jP, jQ, jR, fV, r, jS int32
	var fW, jT, fX, jU, jV, s, cw, fY, fZ, jW, jX, cx, cy, f0, f1, f2 int32
	var f3, f4, ac, aC, f5, f6, ad, f7, f8, f9, ga, cz, gb, jY, jZ, j0 int32
	var gc, gd, ge, gf, gg, j1, j2, j3, j4, ba, gh, j5, cA, j6, aD, gi int32
	var gj, j7, j8, j9, gk, t, ka, gl, kb, gm, kc, kd, u, gn, gp, gq int32
	var ke, kf, cB, cC, gr, gs, gt, gu, gv, aE, ae, gw, bb, gx, gy, gz int32
	var gA, gB, gC, bc, gD, gE, gF, bd, gG, gH, gI, be, gJ, gK, gL, bf int32
	var gM, gN, gO, gP, gQ, gR, gS, bg, bh, bi, bj, gT, aF, aG, aH, aI int32
	var gU, bk, gV, gW, gX, gY, gZ, g0, cD, cE, cF, cG, g1, g2, g3, g4 int32
	var g5, g6, bl, bm, bn, bo, bp, bq, br, g7, g8, bs, bt, C, D, E int32
	var F, g9, G, H, I, J, K, L, bu, ha, hb, v, w, af, ag, ah int32
	var ai, bv, hc, hd, bw, he, hf, hg, hh, hi, hj, hk, aj, ak, al, am int32
	var hl, hm, hn, ho, N, S, hp, hq, bx, hr, hs, by, ht, hu, bz, hv int32
	var hw, bA, hx, hy, bB, hz, hA, bC, hB, hC, hD, bD, kg, kh, ki, bE int32
	var hE, hF, bF, hG, hH, bG, hI, hJ, bH, hK, hL, bI, hM, hN, bJ, hO int32
	var hP, hQ, aJ int32
	var cH, kj, kk, kl int64
	_, _, _, _, _, _, _, _ = ib, ie, iE, iH, iQ, jL, j0, ki
	hR = m.G0
	b = hR - 208
	m.G0 = b
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	aK = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hS
	kj = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kl
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto q
	}
	if bK == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 24710
	ib = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bi
	}
	db = an + 5792
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	if l2 < 2 {
		goto bk
	}
	dc = 4
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, an+98279, b)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bF == 0 {
		goto r
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hG {
		goto r
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hH
	if hH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
r:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bG == 0 {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hI {
		goto s
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hJ
	if hJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
s:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bH == 0 {
		goto t
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hK {
		goto t
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hL
	if hL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bI == 0 {
		goto u
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hM {
		goto u
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hN
	if hN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ == 0 {
		goto v
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hO {
		goto v
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hP
	if hP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
v:
	hQ = m.G1
	Fn6668(m, hQ+5387, 173, hQ+1487)
	a = m.M
	aJ = 0
h:
	m.G0 = b + 208
	return aJ
q:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bE == 0 {
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hE {
		goto g
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hF
	if hF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD + 24710
	kg = m.G10
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, bD+98279, b+96)
	a = m.M
	goto q
i:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bV
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
bm:
	ig = m.G31
	if x == ig {
		goto ao
	}
	ih = m.G30
	if x == ih {
		goto ao
	}
	ii = m.G5
	if x != ii {
		goto bn
	}
ao:
	ij = m.G31
	dh = base.B2i32(x == ij)
bo:
	if dh != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = di + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	ik = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	if y == 0 {
		goto br
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dj + 1
bs:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[158])))
	dk = m.Env.PyObject_VectorcallMethod(m, im, b+128, int32(-2147483646), y)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto ap
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if dk != 0 {
		N = dk
		S = c
		goto j
	}
br:
	bs = 0
	bt = 214
w:
	C = c
	D = bs
	E = bt
	F = 0
a:
	g9 = 0
	G = g9
	H = g9
	I = C
	J = D
	K = E
	L = F
k:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bu == 0 {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ha {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hb
	if hb != 0 {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	v = G
	w = H
	af = I
	ag = J
	ah = K
	ai = L
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bv == 0 {
		goto x
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hc {
		goto x
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hd
	if hd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
x:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bw == 0 {
		goto y
	}
	he = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < he {
		goto y
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf
	if hf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hg {
		goto z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hh
	if hh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if v == 0 {
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hi {
		goto A
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hj
	if hj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	hk = m.G1
	Fn6668(m, hk+5387, ah, hk+1487)
	a = m.M
	aj = 0
	ak = af
	al = ag
	am = ai
ar:
	if al == 0 {
		goto B
	}
	hl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hl {
		goto B
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hm
	if hm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if am == 0 {
		N = aj
		S = ak
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hn {
		N = aj
		S = ak
		goto j
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ho
	if ho != 0 {
		N = aj
		S = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	N = aj
	S = ak
j:
	hp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hp {
		goto as
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hq
	if hq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bx == 0 {
		goto C
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hr {
		goto C
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hs
	if hs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if by == 0 {
		goto D
	}
	ht = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ht {
		goto D
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hu
	if hu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
D:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bz == 0 {
		goto E
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hv {
		goto E
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hw
	if hw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
E:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bA == 0 {
		goto F
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hx {
		goto F
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hy
	if hy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
F:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bB == 0 {
		goto G
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hz {
		goto G
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hA
	if hA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
G:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bC == 0 {
		aJ = N
		goto h
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hB {
		aJ = N
		goto h
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hC
	if hC != 0 {
		aJ = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	aJ = N
	goto h
ai:
	bQ = 0
	switch l2 + -2 {
	case 0:
		bR = bQ
		bS = bQ
		goto at
	case 1:
		cZ = bQ
		goto au
	case 2:
		goto bt
	default:
		goto bh
	}
aj:
	hT = m.G1
	hU = Fn6714(m, l3, l1+l2<<2, b+128, b+160, l2, bK, hT+5450)
	a = m.M
	if hU < 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cN != 0 {
		aL = cN
		goto bu
	}
	hV = m.G31
	cO = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < cO {
		goto bv
	}
	hW = m.G31
	*(*int32)(unsafe.Add(a, uint32(hW))) = cO + 1
bv:
	cP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cP
	aL = cP
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cQ != 0 {
		aM = cQ
		goto bw
	}
	hX = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < cR {
		goto bx
	}
	hY = m.G5
	*(*int32)(unsafe.Add(a, uint32(hY))) = cR + 1
bx:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	aM = cS
bw:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cT != 0 {
		aN = cT
		goto by
	}
	hZ = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < cU {
		goto bz
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = cU + 1
bz:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cV
	aN = cV
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cW != 0 {
		aP = cW
		goto bA
	}
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cX {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cX + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	aP = aO
bA:
	if 1 < uint32(l2) {
		T = aN
		x = aL
		c = aM
		aT = aP
		goto i
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if h1 == 0 {
		hD = l2
		goto an
	}
	bP = l2 + 1
	if bP == 2 {
		T = aN
		x = aL
		c = aM
		aT = aP
		goto i
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b+160+bP<<2)))
	if h2 == 0 {
		hD = bP
		goto an
	}
	T = aN
	x = aL
	c = aM
	aT = aP
	goto i
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cM {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cM + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	goto aj
al:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cL {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cL + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	goto ak
am:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cK + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	goto al
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cJ + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	goto am
at:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c1 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c1 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c2 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c2 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	if bR != 0 {
		c5 = bR
		goto bI
	}
	h3 = m.G31
	c3 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < c3 {
		goto bJ
	}
	h4 = m.G31
	*(*int32)(unsafe.Add(a, uint32(h4))) = c3 + 1
bJ:
	c4 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = c4
bI:
	if bS != 0 {
		c8 = bS
		goto bK
	}
	h5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < c6 {
		goto bL
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = c6 + 1
bL:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	c8 = c7
bK:
	h7 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < c9 {
		goto bM
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = c9 + 1
bM:
	h9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h9
	aS = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < da {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = da + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	ia = m.G5
	T = ia
	x = c5
	c = c8
	aT = aS
	goto i
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	bR = aR
	bS = cZ
	goto at
bt:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cY {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cY + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	cZ = aQ
	goto au
bi:
	db = an + 6863
	goto bj
bk:
	dc = 2
	goto bl
bn:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if df <= dg {
		dh = dg
		goto bo
	}
	bs = df
	bt = 213
	goto w
bp:
	in = m.G5
	if T != in {
		goto bQ
	}
	io = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[159])))
	dp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dp {
		f = bW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dp + 1
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[159])))
	f = iq
av:
	dY = m.G5
	if c == dY {
		X = dY
		P = 0
		goto aw
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iM = m.G36
	if iL != iM {
		goto bR
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ <= 1073741823 {
		goto bS
	}
	h = c
H:
	d8 = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[160])))
	d9 = Fn6760(m, h, iT)
	a = m.M
	if d8 <= d9 {
		goto bT
	}
	C = h
	D = f
	E = 221
	F = d8
	goto a
ax:
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		G = bl
		H = bm
		I = bo
		J = bp
		K = bq
		L = br
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		G = bl
		H = bm
		I = bo
		J = bp
		K = bq
		L = br
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	G = bl
	H = bm
	I = bo
	J = bp
	K = bq
	L = br
	goto k
ay:
	g6 = 0
	bl = g6
	bm = g6
	bn = g1
	bo = g2
	bp = g3
	bq = g4
	br = g5
	goto ax
I:
	g1 = g
	g2 = c
	g3 = cF
	g4 = cG
	g5 = 0
	goto ay
J:
	C = h
	D = f
	E = cD
	F = cE
	goto a
aw:
	eD = b + 132
l:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	cd = i9
bU:
	Q = *(*int32)(unsafe.Add(a, uint32(cd)))
	if Q == 0 {
		goto bV
	}
	ja = m.G5
	if Q != ja {
		goto bW
	}
bV:
	eE = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if eE != 0 {
		cd = eE
		goto bU
	}
	ce = 0
	a1 = ce
	i = ce
	j = ce
bX:
	eH = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[161])))
	cg = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[162])))
	jd = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cg, jd)
	a = m.M
	if au == 0 {
		goto bY
	}
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eI + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = au
	A = au
b0:
	jh = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[163])))
	ji = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if eL == 0 {
		goto b1
	}
	jj = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, A, eK)
	a = m.M
	o = jj
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	if o == 0 {
		a4 = A
		goto az
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto aA
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eN
	if eN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	jl = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[164])))
	jm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eP == 0 {
		goto b3
	}
	jn = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, l, eO)
	a = m.M
	R = jn
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R
	if R == 0 {
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jq = m.G43
	if jp == jq {
		goto b5
	}
	Y = 0
	av = o
	eU = -2147483645
	eV = b + 128 | 4
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	aw = Fn6663(m, av, eV, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aw
	if Y == 0 {
		goto K
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eW {
		goto K
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eX
	if eX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	eY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eY {
		goto aB
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eZ
	if eZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto aC
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aC:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e2
	if aw == e2 {
		goto b7
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	e5 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = a1
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	if a3 == e6 {
		goto L
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e7 {
		goto L
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e8
	if e8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto M
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if j == 0 {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < fe {
		aj = fd
		ak = X
		al = f
		am = P
		goto ar
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = fe + 1
	aj = ff
	ak = X
	al = f
	am = P
	goto ar
aE:
	if 1073741823 < b7 {
		h = aX
		goto H
	}
	d7 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		h = aX
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = aX
	goto H
bR:
	d6 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if d6 != 0 {
		goto b8
	}
	bs = f
	bt = 220
	goto w
bS:
	d5 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	aX = c
	b7 = d5
	goto aE
b9:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto aF
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d1
	if d1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b6
	d2 = 218
	iN = Fn6722(m)
	a = m.M
	if iN == b6 {
		goto ca
	}
	C = c
	D = 0
	E = d2
	F = b6
	goto a
bQ:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
	dr = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[161])))
	bX = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[165])))
	is = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ir, bX, is)
	a = m.M
	if ao == dq {
		goto cb
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ao
	z = ao
cd:
	iw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ix = m.G43
	if iw == ix {
		goto ce
	}
	dz = -2147483647
	U = 0
	dA = b + 132
	ap = z
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	g = Fn6663(m, ap, dA, dz)
	a = m.M
	if U == 0 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dB {
		goto O
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	if dC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dE {
		goto aG
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dF
	if dF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if g != 0 {
		goto cg
	}
	bZ = dD
aH:
	b0 = 0
	v = bZ
	w = b0
	af = c
	ag = b0
	ah = 218
	ai = b0
	goto c
cg:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iy = m.G21
	if dG == iy {
		goto ch
	}
	iz = m.G20
	if dG != iz {
		goto ci
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dH != 1 {
		b2 = dH
		goto aI
	}
	iA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(iA)))
	dI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dI <= 1073741823 {
		dP = dI
		b4 = b1
		goto aJ
	}
	aq = b1
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		aW = aq
		goto P
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dR
	if dR != 0 {
		aW = aq
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aW = aq
P:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	f = aW
	goto av
cb:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto aL
	}
	it = m.G11
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dt, iu)
	a = m.M
	if iv != 0 {
		goto cj
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	bZ = du
	goto aH
aL:
	bY = Fn6670(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	if bY != 0 {
		z = bY
		goto cd
	}
	bZ = 0
	goto aH
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
ce:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dv {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dv + 1
ck:
	dw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dw {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dw + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aV
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto aM
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	dz = 2
	U = aU
	dA = b + 128
	ap = aV
	goto cf
cm:
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dS {
		goto aN
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	if dT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	iI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iI)+112))
	b5 = m.T0[dU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b5
	if b5 == 0 {
		goto b9
	}
	dV = 0
	iJ = m.T0[dU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	iK = Fn6721(m, iJ, 1)
	a = m.M
	if dV <= iK {
		goto cn
	}
	C = c
	D = 0
	E = 218
	F = dV
	goto a
aO:
	cF = 0
	cG = 218
	goto I
ci:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	if k != 0 {
		goto cm
	}
	goto aO
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = dP + 1
	aq = b4
	goto aK
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= dO {
		aq = b3
		goto aK
	}
	dP = dO
	b4 = b3
	goto aJ
aI:
	if b2 < 2 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	iB = m.G1
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+98363, b+48)
	a = m.M
	goto aO
ch:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dJ == 1 {
		goto co
	}
	b2 = dJ
	goto aI
cp:
	dK = 0
	dL = 218
	if b2 < dK {
		cF = dK
		cG = dL
		goto I
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dM
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + 24710
	iF = m.G25
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dN+49421, b+64)
	a = m.M
	cF = dM
	cG = dL
	goto I
cn:
	dW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dW {
		goto aP
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dX
	if dX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aW = b5
	goto P
ca:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + 24710
	iO = m.G25
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, d4+49421, b+80)
	a = m.M
	bs = d3
	bt = d2
	goto w
b8:
	iR = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = d6
	b7 = iR
	goto aE
bT:
	if d9 == 0 {
		goto cq
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iV
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	ar = Fn6663(m, iX, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	if ar != 0 {
		goto cr
	}
	ea = 0
	v = b8
	w = ea
	af = h
	ag = f
	ah = 222
	ai = ea
	goto c
cq:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ed
	ee = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[161])))
	ca = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[167])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, iY, ca, iZ)
	a = m.M
	if as == ed {
		goto cs
	}
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ef + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = as
	O = as
cu:
	i3 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[168])))
	i4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if ej == 0 {
		goto cv
	}
	i5 = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, O, ei)
	a = m.M
	n = i5
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	ek = 223
	if n != 0 {
		goto cx
	}
	el = ek
cy:
	C = h
	D = f
	E = el
	F = 0
	goto a
cr:
	aY = 0
	Fn6730(m, ar, aY)
	a = m.M
	b9 = 222
	eb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eb {
		cD = b9
		cE = aY
		goto J
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ec
	if ec != 0 {
		cD = b9
		cE = aY
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	C = h
	D = f
	E = b9
	F = aY
	goto a
cx:
	em = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < em {
		goto aQ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = en
	if en != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i8 = m.G43
	if i7 == i8 {
		goto cz
	}
	es = -2147483648
	at = n
	et = b + 132
	V = 0
cA:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	W = Fn6663(m, at, et, es)
	a = m.M
	if V == eu {
		goto Q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto Q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ey {
		goto aR
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ez
	if ez != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	if W == eA {
		cD = ek
		cE = ex
		goto J
	}
	cc = Fn6761(m, W, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	if cc != 0 {
		goto cB
	}
	g1 = W
	g2 = h
	g3 = f
	g4 = 223
	g5 = 0
	goto ay
cs:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto aS
	}
	i0 = m.G11
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, eg, i1)
	a = m.M
	if i2 != 0 {
		goto cC
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	C = h
	D = f
	E = 223
	F = eh
	goto a
aS:
	cb = Fn6670(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cb
	if cb != 0 {
		O = cb
		goto cu
	}
	el = 223
	goto cy
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cv:
	i6 = m.Env.PyObject_GetAttr(m, O, ei)
	a = m.M
	n = i6
	goto cw
cz:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eo {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eo + 1
cD:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ep {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto aT
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	es = 1
	at = a0
	et = b + 128
	V = aZ
	goto cA
cB:
	eB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eB {
		goto aU
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eC
	if eC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	X = h
	P = cc
	goto aw
m:
	gU = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = a1
	if bk == 0 {
		goto R
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gV {
		goto R
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gW
	if gW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
R:
	if i == 0 {
		goto S
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		goto S
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if j == 0 {
		goto T
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gZ {
		goto T
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	if g0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if aH == 0 {
		G = aF
		H = aG
		I = X
		J = f
		K = aI
		L = P
		goto k
	}
	bl = aF
	bm = aG
	bn = aH
	bo = X
	bp = f
	bq = aI
	br = P
	goto ax
n:
	gT = 0
	aF = bi
	aG = gT
	aH = gT
	aI = bj
	goto m
aV:
	bi = 0
	bj = 227
	goto n
o:
	aF = bg
	aG = 0
	aH = aA
	aI = bh
	goto m
aW:
	bg = 0
	bh = 228
	goto o
cF:
	bg = 0
	bh = 230
	goto o
bW:
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eF {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF + 1
cG:
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eG {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eG + 1
cH:
	jb = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	a1 = Q
	i = cf
	j = jb
	goto bX
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a5 == 0 {
		goto U
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fj {
		goto U
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fk
	if fk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if a6 == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	B = *(*int32)(unsafe.Add(a, uint32(p)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	if B != 0 {
		goto cI
	}
	fn = 0
	q = fn
	d = fn
W:
	fq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[161])))
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[169])))
	js = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jr, ck, js)
	a = m.M
	if ax == 0 {
		goto cJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fr {
		e = ax
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fr + 1
	e = ax
aX:
	if d == e {
		a8 = 1
		goto p
	}
	jw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+84))
	if -1 < jx {
		goto X
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jy&64 == 0 {
		goto X
	}
	jz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jz)+84))
	if -1 < fu {
		goto aY
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jA&64 == 0 {
		goto aY
	}
	fv = 1
	if d == e {
		ay = fv
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cl == 0 {
		goto cK
	}
	fw = 0
	fx = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if fx < 1 {
		ay = fw
		goto d
	}
	cm = cl + 16
	fy = fx
cL:
	jB = *(*int32)(unsafe.Add(a, uint32(cm)))
	if jB == e {
		goto cM
	}
	fz = fy + -1
	if fz == 0 {
		ay = fw
		goto d
	}
	cm = cm + 4
	fy = fz
	goto cL
bY:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cN
	}
	je = m.G11
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eJ, jf)
	a = m.M
	if jg == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	ch = Fn6670(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ch
	if ch == 0 {
		goto b
	}
	A = ch
	goto b0
b1:
	jk = m.Env.PyObject_GetAttr(m, A, eK)
	a = m.M
	o = jk
	goto b2
az:
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto b
b3:
	jo = m.Env.PyObject_GetAttr(m, l, eO)
	a = m.M
	R = jo
	goto b4
b5:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eQ + 1
cO:
	eR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eR {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eR + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a2
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto aZ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	if eT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aZ:
	Y = ci
	av = a2
	eU = 4
	eV = b + 128
	goto b6
b7:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fg == 0 {
		goto b
	}
	a4 = fg
	goto az
cI:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Z
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fo + 1
cQ:
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aa
	if aa == 0 {
		q = 0
		d = Z
		goto W
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		q = aa
		d = Z
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fp + 1
	q = aa
	d = Z
	goto W
cJ:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto cR
	}
	jt = m.G11
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, fs, ju)
	a = m.M
	if jv == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	ft = Fn6670(m, ck)
	a = m.M
	if ft == 0 {
		goto aV
	}
	e = ft
	goto aX
p:
	fJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fJ {
		goto a0
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fK
	if fK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	if B == 0 {
		goto a1
	}
	jK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if jK == q {
		goto a1
	}
	jL = m.Env.PyException_SetTraceback(m, B, q)
	a = m.M
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = B
	if a9 == 0 {
		goto Y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	if d == 0 {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if q == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	if a8 != 0 {
		goto cS
	}
	bg = 0
	bh = 226
	goto o
X:
	jJ = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	a8 = jJ
	goto p
aY:
	if fu&67108864 == 0 {
		goto X
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= co {
		goto cT
	}
	cu = 0
a2:
	a8 = cu
	goto p
a3:
	a8 = fB
	goto p
d:
	fB = ay
	goto a3
cK:
	cn = d
cU:
	if cn == 0 {
		goto cV
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if fA != e {
		cn = fA
		goto cU
	}
	ay = fv
	goto d
cM:
	fB = 1
	goto a3
cV:
	jC = m.G14
	ay = base.B2i32(e == jC)
	goto d
cT:
	cp = e + 16
	fC = co
cW:
	jD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if d == jD {
		goto cX
	}
	fD = fC + -1
	if fD != 0 {
		cp = cp + 4
		fC = fD
		goto cW
	}
	cq = 0
cY:
	ab = *(*int32)(unsafe.Add(a, uint32(e+16+cq<<2)))
	jE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto e
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if jG&64 == 0 {
		goto e
	}
	a7 = 1
	if d == ab {
		az = a7
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cr == 0 {
		goto cZ
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if fE < 1 {
		goto e
	}
	cs = cr + 16
	fF = fE
c0:
	jH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if jH == ab {
		az = a7
		goto f
	}
	fG = fF + -1
	if fG == 0 {
		goto e
	}
	cs = cs + 4
	fF = fG
	goto c0
cX:
	cu = 1
	goto a2
f:
	cu = az
	goto a2
c1:
	az = 0
	goto f
e:
	fI = cq + 1
	if fI != co {
		cq = fI
		goto cY
	}
	goto c1
cZ:
	ct = d
c2:
	if ct == 0 {
		goto c3
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if fH != ab {
		ct = fH
		goto c2
	}
	az = a7
	goto f
c3:
	jI = m.G14
	if ab == jI {
		az = a7
		goto f
	}
	goto e
cS:
	fR = m.G1
	Fn6668(m, fR+5387, 226, fR+1487)
	a = m.M
	Fn6744(m, p, b+204, b+200, b+196)
	a = m.M
	jM = m.G5
	if X == jM {
		goto a4
	}
	fS = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[161])))
	cv = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[167])))
	jO = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cv, jO)
	a = m.M
	if aB == 0 {
		goto c4
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fT {
		r = aB
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fT + 1
	r = aB
a5:
	jS = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[168])))
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fX == 0 {
		goto c5
	}
	jU = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, r, fW)
	a = m.M
	s = jU
c6:
	cw = 228
	if s == 0 {
		bg = r
		bh = cw
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fY {
		goto a6
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fZ
	if fZ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a6:
	jW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jX = m.G43
	if jW == jX {
		goto c7
	}
	f4 = -2147483648
	ac = 0
	aC = s
	f5 = eD
c8:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = Fn6663(m, aC, f5, f4)
	a = m.M
	if ac == f6 {
		goto ab
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto ab
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	f9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	cz = 0
	if ad == cz {
		bi = cz
		bj = cw
		goto n
	}
	if P != 0 {
		goto c9
	}
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gb + 70640
	jY = m.G27
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, gb+11032, b+32)
	a = m.M
	ge = cz
da:
	aF = ge
	aG = 0
	aH = ad
	aI = cw
	goto m
a4:
	gh = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[161])))
	cA = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[167])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cA, j6)
	a = m.M
	if aD == 0 {
		goto db
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gi {
		t = aD
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gi + 1
	t = aD
a8:
	ka = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[170])))
	kb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if gm == 0 {
		goto dc
	}
	kc = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, t, gl)
	a = m.M
	u = kc
dd:
	gn = 230
	if u != 0 {
		goto de
	}
	aF = 0
	aG = t
	aH = aA
	aI = gn
	goto m
c4:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto df
	}
	jP = m.G11
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fU, jQ)
	a = m.M
	if jR == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fV = Fn6670(m, cv)
	a = m.M
	if fV == 0 {
		goto aW
	}
	r = fV
	goto a5
c5:
	jV = m.Env.PyObject_GetAttr(m, r, fW)
	a = m.M
	s = jV
	goto c6
c7:
	cx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = f0 + 1
dg:
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f1 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f1 + 1
dh:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto a9
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a9:
	f4 = 1
	ac = cy
	aC = cx
	f5 = b + 128
	goto c8
di:
	gf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gf {
		goto ba
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gg
	if gg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	if gd == 0 {
		goto a4
	}
	j1 = m.Env.PyThreadState_Get(m)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn6726(m, j1, j2, j3, j4)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	bi = ba
	bj = 229
	goto n
c9:
	gc = 0
	gd = Fn6762(m, ad, P)
	a = m.M
	if gc <= gd {
		goto di
	}
	ge = gc
	goto da
bb:
	goto cF
db:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto dj
	}
	j7 = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, gj, j8)
	a = m.M
	if j9 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	gk = Fn6670(m, cA)
	a = m.M
	if gk == 0 {
		goto bb
	}
	t = gk
	goto a8
dc:
	kd = m.Env.PyObject_GetAttr(m, t, gl)
	a = m.M
	u = kd
	goto dd
de:
	gp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gp {
		goto bc
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gq
	if gq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bc:
	ke = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kf = m.G43
	if ke == kf {
		goto dk
	}
	gv = -2147483647
	aE = u
	ae = 0
	gw = eD
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	bb = Fn6663(m, aE, gw, gv)
	a = m.M
	if ae == 0 {
		goto ac
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto ac
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ac:
	gz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gz {
		goto bd
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gA
	if gA != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	if bb != 0 {
		goto dm
	}
	bi = 0
	bj = gn
	goto n
dk:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gr {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gr + 1
dn:
	gs = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gs {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gs + 1
do:
	gt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gt {
		goto be
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gu
	if gu != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
be:
	gv = 2
	aE = cB
	ae = cC
	gw = b + 128
	goto dl
dm:
	gB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gB {
		goto bf
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gC
	if gC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bf:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bc == 0 {
		goto ad
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gD {
		goto ad
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	if gE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gF
	bd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bd == gF {
		goto ae
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gG {
		goto ae
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gH
	if gH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ae:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gI
	be = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if be == gI {
		goto af
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gJ {
		goto af
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gK
	if gK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
af:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = a1
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gM
	if bf == gM {
		goto ag
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gN {
		goto ag
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gO
	if gO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if i == 0 {
		goto ah
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto ah
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gQ
	if gQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	if j == 0 {
		goto l
	}
	gR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gR {
		goto l
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gS
	if gS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
}
func Fn7378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hr, b, cX, hs, aY, cY, b2, cZ, b3, c0, ht, hu, b4, c1, b5, c2 int32
	var aZ, hv, hw, hx, hy, hz, c3, b6, b7, c4, hA, c5, c6, b8, ag, ah int32
	var hB, hC, hD, hE, c7, D, o, U, hF, hG, c8, hH, hI, c9, da, hJ int32
	var hK, hL, db, hM, dc, hN, hO, c, hP, dd, hQ, de, hR, hS, p, a0 int32
	var a1, b9, df, hT, hU, dg, dh, di, a2, dj, hV, dk, hW, a3, ca, a4 int32
	var a5, dl, a6, a7, aI, dm, dn, s, V, E, j, hX, hY, do, hZ, cb int32
	var dp, cc, dq, cd, dr, ce, ds, dt, h0, h1, h2, aJ, du, dv, h3, ai int32
	var dw, dx, dy, dz, g, dA, dB, cf, q, h4, h5, h6, h7, dC, h8, dD int32
	var h9, ia, k, dE, ib, cg, ic, aK, dF, dG, id, ie, ig, ch, h, ih int32
	var ii, dH, ij, dI, ik, dJ, dK, dL, il, dM, dN, im, dO, in, dP, dQ int32
	var io, dR, dS, ip, dT, iq, dU, ir, dV, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, dW, dX, iB, iC, aj, aL, ci, a8, t, dY, dZ, d0, d1, iD int32
	var iE, iF, iG, d2, d3, d4, d5, d6, d7, iH, d8, iI, d9, iJ, iK, u int32
	var ea, eb, ec, iL, cj, iM, aM, ed, ee, iN, iO, iP, ef, ck, eg, aN int32
	var eh, ei, ej, ek, el, iQ, em, iR, en, iS, iT, W, eo, ep, eq, cl int32
	var er, es, d, e, iU, iV, et, eu, ev, ew, iW, ex, iX, ey, iY, iZ int32
	var X, cm, a9, i0, ba, i1, i2, i3, ez, J, eA, eB, eC, i4, i5, i6 int32
	var eD, ak, eE, eF, cn, i7, i8, al, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var i9, ja, co, cp, eO, eP, cq, cr, eQ, eR, bb, bc, aO, bd, cs, eS int32
	var eT, eU, eV, eW, n, be, bf, ct, eX, eY, jb, l, eZ, aP, jc, cu int32
	var Y, jd, e0, cv, e1, cw, e2, je, Z, v, w, jf, e3, jg, e4, jh int32
	var ji, f, K, jj, jk, jl, jm, jn, jo, e5, cx, jp, e6, jq, jr, aa int32
	var e7, cy, e8, e9, cz, js, fa, jt, ju, ab, cA, fb, fc, fd, fe, jv int32
	var jw, jx, jy, ff, jz, fg, r, fh, fi, cB, jA, jB, bg, fj, aQ, ac int32
	var fk, fl, cC, cD, jC, jD, jE, jF, am, fm, fn, fo, fp, fq, fr, jG int32
	var jH, an, ao, fs, ft, cE, cF, fu, fv, L, ad, bh, bi, fw, ap, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, cG, fJ, jI, x, jJ int32
	var jK, jL, jM, fK, fL, fM, fN, fO, jN, fP, jO, fQ, jP, jQ, N, O int32
	var jR, bj, jS, jT, jU, fR, F, fS, fT, cH, jV, fU, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, bk, aq, j7, fV, j8, fW, j9, ka, cI int32
	var kb, kc, kd, bl, fX, fY, fZ, ke, f0, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, cJ, ko, kp, f1, kq, cK, kr, ks, i, kt, ku, kv, kw, f2 int32
	var f3, f4, f5, kx, bm, ky, y, f6, f7, kz, kA, kB, f8, cL, f9, ga int32
	var kC, kD, kE, gb, cM, gc, aR, gd, ge, cN, gf, aS, gg, gh, kF, cO int32
	var gi, G, gj, kG, kH, gk, kI, kJ, gl, gm, gn, gp, gq, aT, gr, gs int32
	var gt, gu, aU, kK, kL, aV, gv, gw, kM, gx, gy, bn, gz, H, I, gA int32
	var z, A, B, C, gB, bo, gC, gD, gE, gF, gG, gH, cP, cQ, kN, P int32
	var Q, R, S, T, cR, cS, cT, cU, cV, cW, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, ar, as, at, au, av, aw, ax, ay, az, gQ, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, gR, gS, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ae, af, bU int32
	var gT, gU, bV, gV, gW, bW, gX, gY, gZ, g0, g1, g2, g3, aA, aB, aC int32
	var aD, aE, aF, aG, aH, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, bX, hi, hj, bY, hk, hl, aW, bZ, kO, kP, kQ, b0, hm int32
	var hn, b1, ho, hp, hq, aX int32
	var kR int64
	_, _, _ = hx, iA, kQ
	hr = m.G0
	b = hr - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cX = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hs
	kR = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kR
	if l3 == 0 {
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto h
	}
	if aY == 0 {
		goto aa
	}
	cY = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto ab
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + 3706
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 24710
	hv = m.G10
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, aZ+98279, b+16)
	a = m.M
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b1 == 0 {
		goto r
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ho {
		goto r
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hp
	if hp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
r:
	hq = m.G1
	Fn7320(m, hq+3698, 60, hq+2004)
	a = m.M
	aX = 0
j:
	m.G0 = b + 144
	return aX
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b0 == 0 {
		goto i
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hm {
		goto i
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hn
	if hn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ + 3706
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ + 24710
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, bZ+98279, b+48)
	a = m.M
	goto h
a3:
	aW = ag + 2
	goto d
a4:
	aW = ag + 3
	goto d
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[173])))
	if hG == U {
		goto ac
	}
	c8 = 61
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[174])))
	c9 = Fn7379(m, D, hI)
	a = m.M
	if 0 <= c9 {
		goto a5
	}
	a0 = c8
	a1 = 0
s:
	b9 = 0
	P = b9
	Q = b9
	R = a0
	S = a1
	T = b9
c:
	cR = P
	cS = 0
	cT = Q
	cU = R
	cV = S
	cW = T
ad:
	gI = 0
	gJ = cR
	gK = cS
	gL = cT
	gM = cU
	gN = cV
	gO = cW
a6:
	gP = 0
	ar = gI
	as = gJ
	at = gK
	au = gL
	av = gM
	aw = gN
	ax = gO
	ay = gP
	az = gP
e:
	bM = ar
	bN = as
	bO = at
	bP = au
	bQ = av
	bR = aw
	bS = ax
	bT = ay
	ae = az
	af = 0
t:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bU == 0 {
		goto u
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gT {
		goto u
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gU
	if gU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
u:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bV == 0 {
		goto v
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gV {
		goto v
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gW
	if gW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
v:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW == 0 {
		goto w
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gX {
		goto w
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY
	if gY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gZ {
		goto x
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g0
	if g0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g1 {
		goto y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g2
	if g2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	g3 = m.G1
	Fn7320(m, g3+3698, bQ, g3+2004)
	a = m.M
	aA = bM
	aB = 0
	aC = bN
	aD = bO
	aE = bP
	aF = bR
	aG = bS
	aH = bT
ae:
	if aF == 0 {
		goto z
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g4 {
		goto z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g5
	if g5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g6 {
		goto A
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g7
	if g7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aE == 0 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g8 {
		goto B
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g9
	if g9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if aG == 0 {
		goto C
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ha {
		goto C
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hb
	if hb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hc {
		goto D
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hd
	if hd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	if aA == 0 {
		goto E
	}
	he = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < he {
		goto E
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hf
	if hf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hg {
		goto F
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hh
	if hh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
F:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bX == 0 {
		goto G
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hi {
		goto G
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hj
	if hj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
G:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bY == 0 {
		aX = aB
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hk {
		aX = aB
		goto j
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hl
	if hl != 0 {
		aX = aB
		goto j
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	aX = aB
	goto j
af:
	c3 = (2 - l2) & 3
	if c3 == 0 {
		b8 = l2
		goto a7
	}
	b6 = l2
	b7 = b + 80 + l2<<2
	c4 = c3
a8:
	hA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if hA == 0 {
		aW = b6
		goto d
	}
	c5 = b6 + 1
	c6 = c4 + -1
	if c6 != 0 {
		b6 = c5
		b7 = b7 + 4
		c4 = c6
		goto a8
	}
	b8 = c5
a7:
	if uint32(l2+1) < 3 {
		goto k
	}
	ag = b8
	ah = b + 80 + b8<<2
a9:
	hB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hB == 0 {
		aW = ag
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hC != 0 {
		goto ba
	}
	aW = ag + 1
	goto d
a0:
	hy = m.G1
	hz = Fn7360(m, l3, cY, b+112, b+80, l2, aY, hy+3706)
	a = m.M
	if hz < 0 {
		goto h
	}
	goto af
aa:
	if l2 != 2 {
		goto a2
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c1 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c2 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c2 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	goto k
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c0 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	ht = m.G1
	hu = Fn7360(m, l3, cY, b+112, b+80, l2, aY, ht+3706)
	a = m.M
	if hu < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto af
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cZ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cZ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	goto ab
ba:
	hD = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if hD == 0 {
		goto a3
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if hE == 0 {
		goto a4
	}
	c7 = ag + 4
	if c7 != 2 {
		ag = c7
		ah = ah + 16
		goto a9
	}
	goto k
l:
	bM = bE
	bN = bF
	bO = bG
	bP = bH
	bQ = bI
	bR = c
	bS = bJ
	bT = 0
	ae = bL
	af = bK
	goto t
ag:
	gR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gR {
		bE = bv
		bF = bw
		bG = bx
		bH = by
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto l
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gS
	if gS != 0 {
		bE = bv
		bF = bw
		bG = bx
		bH = by
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto l
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	goto l
m:
	bu = 0
	bv = bu
	bw = bp
	bx = bu
	by = bq
	bz = br
	bA = bs
	bB = bt
	bC = bu
	bD = bu
	goto ag
ah:
	gQ = 0
	bp = dj
	bq = gQ
	br = p
	bs = 63
	bt = gQ
	goto m
bf:
	df = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hT = m.G20
	if df == hT {
		goto bg
	}
	hU = m.G21
	if df != hU {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if dg <= 1073741823 {
		goto bi
	}
	a6 = 0
	a7 = p
	aI = 0
H:
	dm = b + 116
	dn = 0
	s = dn
	V = a6
	E = a7
	j = dn
bj:
	if aI != 0 {
		goto bk
	}
	hX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hY = m.G20
	do = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if hX != hY {
		goto bl
	}
	if do <= V {
		goto n
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hZ+V<<2)))
	dp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dp < 1073741824 {
		cd = cb
		dr = dp
		goto ai
	}
	ce = cb
aj:
	dz = V + 1
	g = ce
bm:
	if s == 0 {
		goto I
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto I
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	cf = 64
	q = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[175])))
	h6 = m.Env.PyObject_HasAttrWithError(m, g, h5)
	a = m.M
	switch h6 + 1 {
	case 0:
		bM = q
		bN = g
		bO = q
		bP = j
		bQ = cf
		bR = c
		bS = q
		bT = q
		ae = q
		af = q
		goto t
	case 1:
		goto bn
	default:
	}
	h7 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[175])))
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if dD == 0 {
		goto bo
	}
	h9 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, g, dC)
	a = m.M
	k = h9
bp:
	if k == 0 {
		P = g
		Q = j
		R = cf
		S = c
		T = q
		goto c
	}
	dE = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[176])))
	cg = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[177])))
	ic = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, ib, cg, ic)
	a = m.M
	if aK == 0 {
		goto bq
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	h = aK
bs:
	ih = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ii = m.G36
	if ih != ii {
		goto bt
	}
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ij = m.G36
	if dH != ij {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(dI) {
		goto bu
	}
	ik = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dJ = ik * (1 - dI&3)
	if dJ != 0 {
		goto bv
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if dK < 1073741824 {
		aL = k
		ci = dK
		goto K
	}
	a8 = k
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	t = a8
al:
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto am
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ
	if dZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iD = m.G31
	if t == iD {
		goto ao
	}
	iE = m.G30
	if t == iE {
		goto ao
	}
	iF = m.G5
	if t != iF {
		goto bw
	}
ao:
	iG = m.G31
	d4 = base.B2i32(t == iG)
bx:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		goto ap
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	if d4 == d7 {
		eq = j
		goto aq
	}
bn:
	iH = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[178])))
	iI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if d9 == 0 {
		goto by
	}
	iJ = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, g, d8)
	a = m.M
	u = iJ
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u != 0 {
		goto bA
	}
	P = g
	Q = j
	R = 66
	S = c
	T = q
	goto c
ac:
	hL = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[179])))
	hM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dc == 0 {
		goto bB
	}
	hN = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, o, db)
	a = m.M
	c = hN
bC:
	if c != 0 {
		goto bD
	}
	a0 = 62
	a1 = 0
	goto s
a5:
	if c9 != 0 {
		goto ac
	}
	da = 0
	hJ = m.G23
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	Fn7361(m, hK, da)
	a = m.M
	a0 = c8
	a1 = da
	goto s
bB:
	hO = m.Env.PyObject_GetAttr(m, o, db)
	a = m.M
	c = hO
	goto bC
bD:
	hP = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[180])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if de == 0 {
		goto bE
	}
	hR = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	p = hR
bF:
	if p != 0 {
		goto bf
	}
	a0 = 63
	a1 = c
	goto s
bE:
	hS = m.Env.PyObject_GetAttr(m, c, dd)
	a = m.M
	p = hS
	goto bF
ar:
	if 1073741823 < ca {
		a6 = a3
		a7 = a4
		aI = a5
		goto H
	}
	dl = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		a6 = a3
		a7 = a4
		aI = a5
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	a6 = a3
	a7 = a4
	aI = a5
	goto H
bh:
	a2 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
	dj = 0
	if a2 == dj {
		goto ah
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hV)+112))
	if dk == 0 {
		goto ah
	}
	hW = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = -1
	ca = hW
	a4 = a2
	a5 = dk
	goto ar
bi:
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	di = 0
	a3 = di
	ca = dh
	a4 = p
	a5 = di
	goto ar
as:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	s = g
	V = dz
	E = kN
	j = u
	goto bj
L:
	P = g
	Q = u
	R = cP
	S = c
	T = cQ
	goto c
f:
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[181])))
	if d != iV {
		goto bG
	}
	et = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < eu {
		n = et
		goto at
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu + 1
	n = ev
at:
	be = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	bf = 0
	if be != 0 {
		goto bH
	}
	ct = 0
	ar = ct
	as = d
	at = ct
	au = e
	av = 77
	aw = c
	ax = n
	ay = ct
	az = bf
	goto e
n:
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		goto au
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h3 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[181])))
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw + 1
bI:
	if s == 0 {
		d = ai
		e = j
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dx {
		d = ai
		e = j
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dy
	if dy != 0 {
		d = ai
		e = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = ai
	e = j
	goto f
bk:
	ds = m.T0[aI].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ds != 0 {
		dz = V
		g = ds
		goto bm
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto n
	}
	h0 = m.G22
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = Fn7380(m, dt, h1)
	a = m.M
	if h2 != 0 {
		goto bJ
	}
	aJ = 0
	ar = aJ
	as = s
	at = aJ
	au = j
	av = 63
	aw = c
	ax = aJ
	ay = aJ
	az = aJ
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(cd))) = dr + 1
	ce = cd
	goto aj
bl:
	if do <= V {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E+V<<2+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		ce = cc
		goto aj
	}
	cd = cc
	dr = dq
	goto ai
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	er = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < er {
		goto av
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = es
	if es != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d = g
	e = eq
	goto f
bo:
	ia = m.Env.PyObject_GetAttr(m, g, dC)
	a = m.M
	k = ia
	goto bp
aw:
	bp = g
	bq = j
	br = k
	bs = 64
	bt = 0
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(aL))) = ci + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	t = aL
	goto al
o:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	if aj == 0 {
		goto aw
	}
	t = aj
	goto al
bK:
	iC = m.Env.PyLong_FromSsize_t(m, dM&dJ)
	a = m.M
	aj = iC
	goto o
bt:
	iB = m.Env.PyNumber_And(m, k, h)
	a = m.M
	aj = iB
	goto o
ax:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	bp = g
	bq = j
	br = k
	bs = 64
	bt = dX
	goto m
bq:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ay
	}
	id = m.G11
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dG, ie)
	a = m.M
	if ig != 0 {
		goto bL
	}
	dW = b + 136
	goto ax
ay:
	ch = Fn7326(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ch
	if ch == 0 {
		goto aw
	}
	h = ch
	goto bs
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
J:
	dR = *(*int32)(unsafe.Add(a, uint32(dH)+48))
	if dR == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+52))
	if dS == 0 {
		goto p
	}
	ip = m.G41
	dT = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, k, h)
	a = m.M
	if ip != dT {
		aj = dT
		goto o
	}
	iq = m.G41
	dU = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < dU {
		goto p
	}
	ir = m.G41
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = dV
	if dV != 0 {
		goto p
	}
	is = m.G41
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 38
	it = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	iy = m.G10
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, ix+98679, b)
	a = m.M
	dW = b + 132
	goto ax
az:
	in = m.G36
	dP = *(*int32)(unsafe.Add(a, uint32(in)+48))
	if dP == 0 {
		goto J
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+52))
	if dQ == 0 {
		goto J
	}
	io = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, k, h)
	a = m.M
	aj = io
	goto o
bu:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if im&1 == 0 {
		goto az
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= dO {
		a8 = h
		goto ak
	}
	aL = h
	ci = dO
	goto K
bv:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(dL) {
		goto az
	}
	il = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dM = il * (1 - dL&3)
	if dM != 0 {
		goto bK
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= dN {
		a8 = h
		goto ak
	}
	aL = h
	ci = dN
	goto K
bw:
	d2 = 0
	d3 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if d2 <= d3 {
		d4 = d3
		goto bx
	}
	cR = g
	cS = d2
	cT = j
	cU = cf
	cV = c
	cW = 0
	goto ad
by:
	iK = m.Env.PyObject_GetAttr(m, g, d8)
	a = m.M
	u = iK
	goto bz
bA:
	if j == 0 {
		goto M
	}
	ea = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ea {
		goto M
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eb
	if eb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	ec = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[176])))
	cj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[182])))
	iM = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iL, cj, iM)
	a = m.M
	if aM == 0 {
		goto bM
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ed + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	aN = aM
bO:
	eh = 67
	ei = m.Env.PyObject_IsInstance(m, u, aN)
	a = m.M
	if ei == -1 {
		cP = eh
		cQ = q
		goto L
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aA:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	if ei == el {
		goto as
	}
	iQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[183])))
	iR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if en == 0 {
		goto bP
	}
	iS = m.T0[en].(func(*base.Module, int32, int32) int32)(m, u, em)
	a = m.M
	W = iS
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	if W == 0 {
		cP = eh
		cQ = q
		goto L
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if W != g {
		goto as
	}
	eq = u
	goto aq
bM:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aC
	}
	iN = m.G11
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, ee, iO)
	a = m.M
	if iP != 0 {
		goto bR
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	eg = ef
bS:
	cP = 67
	cQ = eg
	goto L
aC:
	ck = Fn7326(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	if ck != 0 {
		aN = ck
		goto bO
	}
	eg = q
	goto bS
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bP:
	iT = m.Env.PyObject_GetAttr(m, u, em)
	a = m.M
	W = iT
	goto bQ
bG:
	if d != c {
		goto bT
	}
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ew
	iW = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[184])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ey == ew {
		goto bU
	}
	iY = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, c, ex)
	a = m.M
	X = iY
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	cm = 75
	a9 = 0
	if X == a9 {
		P = d
		Q = e
		R = cm
		S = c
		T = a9
		goto c
	}
	i0 = m.G1
	ba = m.Env.PyObject_Repr(m, X)
	a = m.M
	if ba == 0 {
		P = d
		Q = e
		R = cm
		S = c
		T = a9
		goto c
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[185])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	i3 = m.G17
	if i2 == i3 {
		J = ba
		goto bW
	}
	ez = Fn7381(m, ba, i1)
	a = m.M
	if ez == 0 {
		P = d
		Q = e
		R = cm
		S = c
		T = a9
		goto c
	}
	J = ez
bW:
	eA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eA {
		goto aD
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eB
	if eB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	eC = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ak = Fn7382(m, b+112, 3, i6+21, eD<<25>>31+int32(uint32(eD)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	if ak != 0 {
		goto bX
	}
	bp = d
	bq = e
	br = J
	bs = 75
	bt = 0
	goto m
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eN + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ja = m.G43
	if i9 != ja {
		bb = -2147483647
		bc = dm
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eO + 1
bZ:
	eP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eP {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eP + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
	cq = 2
	cr = b + 112
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		bb = cq
		bc = cr
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		bb = cq
		bc = cr
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bb = cq
	bc = cr
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cs = Fn7319(m, bd, bc, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	if aO == 0 {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eS {
		goto O
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eT
	if eT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if cs != 0 {
		n = cs
		goto at
	}
	cR = d
	cS = eU
	cT = e
	cU = 76
	cV = c
	cW = 0
	goto ad
bU:
	iZ = m.Env.PyObject_GetAttr(m, c, ex)
	a = m.M
	X = iZ
	goto bV
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	i7 = m.G10
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	al = Fn7319(m, i8, b+96, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	eG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eI = 75
	if al == 0 {
		eJ = 0
		gI = cn
		gJ = d
		gK = eJ
		gL = e
		gM = eI
		gN = c
		gO = eJ
		goto a6
	}
	eK = 0
	Fn7361(m, al, eK)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	P = d
	Q = e
	R = eI
	S = c
	T = eK
	goto c
bH:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = c
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		l = be
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eY + 1
	jb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = jb
b2:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = n
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	cu = jc
b4:
	Y = *(*int32)(unsafe.Add(a, uint32(cu)))
	if Y == 0 {
		goto b5
	}
	jd = m.G5
	if Y != jd {
		goto b6
	}
b5:
	e0 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if e0 != 0 {
		cu = e0
		goto b4
	}
	cv = 0
	Z = cv
	v = cv
	w = cv
b7:
	jf = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[188])))
	jg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if e4 == 0 {
		goto b8
	}
	jh = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, o, e3)
	a = m.M
	f = jh
b9:
	if f != 0 {
		goto ca
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	jj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn7310(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	jk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn7310(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	jl = m.G4
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = Fn7383(m, aP, jm)
	a = m.M
	if jn != 0 {
		goto cb
	}
	bn = 79
P:
	gz = 0
	z = K
	A = bn
	B = gz
	C = gz
b:
	gB = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = Z
	if bo == 0 {
		goto Q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gC {
		goto Q
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gD
	if gD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Q:
	if v == 0 {
		goto R
	}
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		goto R
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	if gF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if w == 0 {
		goto S
	}
	gG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gG {
		goto S
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gH
	if gH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if z == 0 {
		bE = f
		bF = d
		bG = l
		bH = e
		bI = A
		bJ = n
		bK = B
		bL = C
		goto l
	}
	bv = f
	bw = d
	bx = l
	by = e
	bz = z
	bA = A
	bB = n
	bC = B
	bD = C
	goto ag
b6:
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e1 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = e1 + 1
cc:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e2 + 1
cd:
	je = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	v = cw
	w = je
	goto b7
b8:
	ji = m.Env.PyObject_GetAttr(m, o, e3)
	a = m.M
	f = ji
	goto b9
a:
	gA = 0
	z = gA
	A = H
	B = I
	C = gA
	goto b
T:
	gj = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	gk = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	kI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gm = 25
	gn = 31
	gp = 2
	gq = 7
	aT = Fn7382(m, b+112, 4, kI+kJ+116, gl<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gl)>>(uint(gp)%32))&gq|(gk<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gk)>>(uint(gp)%32))&gq))
	a = m.M
	if aT != 0 {
		goto ce
	}
	z = K
	A = O
	B = G
	C = F
	goto b
g:
	kt = m.G31
	if i == kt {
		goto aI
	}
	ku = m.G30
	if i == ku {
		goto aI
	}
	kv = m.G5
	if i != kv {
		goto cf
	}
aI:
	kw = m.G31
	f4 = base.B2i32(i == kw)
cg:
	f5 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[176])))
	bm = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[190])))
	ky = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, kx, bm, ky)
	a = m.M
	if f4 == 0 {
		goto ch
	}
	if y == 0 {
		goto ci
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f6 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f6 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	gf = y
ck:
	aS = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	if aS == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gg + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = l
	gh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gh {
		cO = aS
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gh + 1
	kF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cO = kF
cm:
	*(*int32)(unsafe.Add(a, uint32(cO)+24)) = i
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gi
	aA = f
	aB = cO
	aC = d
	aD = l
	aE = e
	aF = c
	aG = n
	aH = i
	goto ae
cb:
	cG = m.G1
	Fn7320(m, cG+3698, 79, cG+2004)
	a = m.M
	Fn7384(m, aP, b+132, b+136, b+140)
	a = m.M
	fJ = 81
	jI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[191])))
	x = Fn7385(m, o, jI)
	a = m.M
	if x == 0 {
		bn = fJ
		goto P
	}
	jJ = m.G31
	if x == jJ {
		goto aK
	}
	jK = m.G30
	if x == jK {
		goto aK
	}
	jL = m.G5
	if x != jL {
		goto cn
	}
aK:
	jM = m.G31
	fM = base.B2i32(x == jM)
co:
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto aL
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	if fM == 0 {
		goto cp
	}
	jN = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[184])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if fQ == 0 {
		goto cq
	}
	jP = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	N = jP
cr:
	O = 82
	if N == 0 {
		bn = O
		goto P
	}
	jR = m.G1
	bj = m.Env.PyObject_Repr(m, N)
	a = m.M
	if bj != 0 {
		goto cs
	}
	z = K
	A = O
	B = N
	C = 0
	goto b
ca:
	jo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[188])))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if e6 == 0 {
		goto ct
	}
	jq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, cx, e5)
	a = m.M
	aa = jq
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	e7 = 91
	cy = 0
	if aa == cy {
		H = e7
		I = cy
		goto a
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[188])))
	cz = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[181])))
	js = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fa == 0 {
		goto cv
	}
	jt = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, cz, e9)
	a = m.M
	ab = jt
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	cA = 0
	if ab == cA {
		z = cA
		A = e7
		B = cy
		C = cA
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fb {
		goto aM
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fc
	if fc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		goto aN
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aa != ab {
		goto aO
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[191])))
	jx = m.Env.PyObject_GetOptionalAttr(m, o, jw, b+112)
	a = m.M
	if jx != 0 {
		goto cx
	}
	jy = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ff {
		goto cy
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = ff + 1
cy:
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fg
	aQ = 0
	ac = fg
q:
	fk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fk {
		goto aP
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fl
	if fl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cC
	if aQ == cC {
		goto aO
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cD
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jD
	jE = m.G10
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	am = Fn7319(m, jF, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	fm = 93
	if am == cD {
		H = fm
		I = cC
		goto a
	}
	fn = 0
	Fn7361(m, am, fn)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fo {
		goto aQ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fp
	if fp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	H = fm
	I = fn
	goto a
ct:
	jr = m.Env.PyObject_GetAttr(m, cx, e5)
	a = m.M
	aa = jr
	goto cu
cv:
	ju = m.Env.PyObject_GetAttr(m, cz, e9)
	a = m.M
	ab = ju
	goto cw
aO:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fr {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fr + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	jG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jH = m.G43
	if jG == jH {
		goto cA
	}
	L = fq
	ad = f
	bh = dm
	bi = -2147483648
U:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ap = Fn7319(m, ad, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	if L == fw {
		goto V
	}
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto V
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		goto aR
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fB
	if ap != 0 {
		goto cB
	}
	H = 95
	I = fB
	goto a
cx:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fh = 92
	if r == 0 {
		H = fh
		I = 0
		goto a
	}
	fi = m.G31
	cB = base.B2i32(r == fi)
	if r == fi {
		aQ = cB
		ac = r
		goto q
	}
	jA = m.G30
	if r == jA {
		aQ = cB
		ac = r
		goto q
	}
	jB = m.G5
	if r == jB {
		aQ = cB
		ac = r
		goto q
	}
	bg = 0
	fj = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fj < bg {
		z = bg
		A = fh
		B = bg
		C = bg
		goto b
	}
	aQ = fj
	ac = r
	goto q
cA:
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fs {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fs + 1
cC:
	ft = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ft {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ft + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	cE = 1
	cF = b + 112
	fu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fu {
		L = an
		ad = ao
		bh = cF
		bi = cE
		goto U
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fv
	if fv != 0 {
		L = an
		ad = ao
		bh = cF
		bi = cE
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = an
	ad = ao
	bh = cF
	bi = cE
	goto U
cB:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fC
	if v == fC {
		goto W
	}
	fD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fD {
		goto W
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fE
	if fE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	if Z == 0 {
		goto X
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fF {
		goto X
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fG
	if fG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	if w == 0 {
		i = ap
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fH {
		i = ap
		goto g
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fI
	if fI != 0 {
		i = ap
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = ap
	goto g
cn:
	fK = 0
	fL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fK <= fL {
		fM = fL
		goto co
	}
	z = x
	A = fJ
	B = fK
	C = 0
	goto b
cp:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7386(m, aq, b+108, b+104, b+100)
	a = m.M
	j7 = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[193])))
	j8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if fW == 0 {
		goto cE
	}
	j9 = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, o, fV)
	a = m.M
	cI = j9
cF:
	if cI != 0 {
		goto cG
	}
	kb = m.G4
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = Fn7383(m, aq, kc)
	a = m.M
	if kd == 0 {
		goto cH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = fX
	if bl == fX {
		goto Y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fY {
		goto Y
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fZ
	if fZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	ke = m.G5
	f0 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < f0 {
		goto cI
	}
	kf = m.G5
	*(*int32)(unsafe.Add(a, uint32(kf))) = f0 + 1
cI:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7387(m, aq, kg, kh, ki)
	a = m.M
	kj = m.G5
	f1 = kj
cJ:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn7310(m, kq)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	kr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn7310(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	ks = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn7310(m, ks)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	Fn7387(m, aP, v, Z, w)
	a = m.M
	i = f1
	goto g
cq:
	jQ = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	N = jQ
	goto cr
cs:
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[185])))
	jT = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	jU = m.G17
	if jT == jU {
		F = bj
		goto aS
	}
	fR = Fn7381(m, bj, jS)
	a = m.M
	if fR != 0 {
		F = fR
		goto aS
	}
	z = K
	A = O
	B = N
	C = 0
	goto b
aS:
	fS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	cH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jV = m.G17
	if cH != jV {
		goto cK
	}
	fU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fU {
		G = D
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fU + 1
	G = D
	goto T
cK:
	jW = m.G36
	if cH != jW {
		goto cL
	}
	jX = m.G36
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+44))
	jZ = m.T0[jY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	bk = jZ
aU:
	if bk != 0 {
		G = bk
		goto T
	}
	z = K
	A = 85
	B = 0
	C = F
	goto b
cL:
	j0 = m.G35
	if cH == j0 {
		j1 = m.G35
		j2 = *(*int32)(unsafe.Add(a, uint32(j1)+44))
		j3 = m.T0[j2].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		bk = j3
		goto aU
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[185])))
	j6 = m.Env.PyObject_Format(m, D, j5)
	a = m.M
	bk = j6
	goto aU
cE:
	ka = m.Env.PyObject_GetAttr(m, o, fV)
	a = m.M
	cI = ka
	goto cF
cG:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn7310(m, kn)
	a = m.M
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	ko = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7310(m, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	kp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7310(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	f1 = cI
	goto cJ
cH:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	km = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7387(m, aq, kk, kl, km)
	a = m.M
	bn = 87
	goto P
cf:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto cg
	}
	bM = f
	bN = d
	bO = l
	bP = e
	bQ = 96
	bR = c
	bS = n
	bT = i
	ae = 0
	af = f2
	goto t
aJ:
	ar = f
	as = d
	at = l
	au = e
	av = 97
	aw = c
	ax = n
	ay = i
	az = bf
	goto e
ch:
	if y == 0 {
		goto cM
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f9 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f9 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	gc = y
cO:
	aR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	if aR == 0 {
		cN = bf
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gd {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gd + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = l
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ge
	aA = f
	aB = aR
	aC = d
	aD = l
	aE = e
	aF = c
	aG = n
	aH = i
	goto ae
ci:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto aV
	}
	kz = m.G11
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, f7, kA)
	a = m.M
	if kB != 0 {
		goto cQ
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f8
	ar = f
	as = d
	at = l
	au = e
	av = 97
	aw = c
	ax = n
	ay = i
	az = f8
	goto e
aV:
	cL = Fn7326(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	if cL != 0 {
		gf = cL
		goto ck
	}
	goto aJ
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
Z:
	ar = f
	as = d
	at = l
	au = e
	av = 99
	aw = c
	ax = n
	ay = i
	az = cN
	goto e
cM:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto aW
	}
	kC = m.G11
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, ga, kD)
	a = m.M
	if kE != 0 {
		goto cR
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gb
	cN = gb
	goto Z
aW:
	cM = Fn7326(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cM
	if cM == 0 {
		cN = bf
		goto Z
	}
	gc = cM
	goto cO
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto aX
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gs
	if gs != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	gt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gt {
		goto aY
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gu
	if gu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	kK = m.G10
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	aV = Fn7319(m, kL, b+96, -2147483647)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	if aV == 0 {
		H = O
		I = aU
		goto a
	}
	kM = m.G5
	Fn7361(m, aV, kM)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gx {
		H = O
		I = aU
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gy
	if gy != 0 {
		H = O
		I = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	H = O
	I = aU
	goto a
}
func Fn7703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cp, gJ, b, c, gK, gL, bl, cq, gM, gN, gO, gP, bm, cr, gQ, gR int32
	var cs, gS, bn, ct, gT, gU, cu, gV, bo, cv, gW, gX, cw, cx, ab, gY int32
	var cy, ac, bp, gZ, g0, cz, g1, g2, bq, g3, g4, cA, g5, cB, g6, g7 int32
	var g8, g9, K, cC, cD, aS, aT, ha, cE, cF, cG, cH, br, hb, aU, bs int32
	var hc, bt, bu, cI, hd, he, cJ, bv, cK, cL, d, L, cM, ad, cN, hf int32
	var hg, hh, cO, hi, hj, cP, hk, hl, bw, aV, cQ, cR, ae, hm, hn, ho int32
	var hp, cS, cT, cU, cV, cW, cX, cY, cZ, C, c0, hq, hr, c1, bx, hs int32
	var c2, c3, ht, hu, hv, hw, hx, hy, hz, hA, by, aW, c4, c5, c6, c7 int32
	var hB, hC, hD, hE, af, aX, c8, c9, da, db, hF, bz, hG, ag, dc, dd int32
	var hH, hI, hJ, de, y, hK, hL, ah, ai, df, dg, bA, bB, dh, di, N int32
	var D, aY, aZ, hM, dj, hN, dk, dl, dm, dn, do, a0, dp, dq, dr, ds int32
	var hO, bC, hP, aj, dt, du, hQ, hR, hS, dv, v, dw, hT, bD, hU, ak int32
	var dx, dy, hV, hW, hX, dz, x, bE, dA, dB, dC, dD, hY, hZ, h0, h1 int32
	var O, dE, dF, h2, h3, al, am, dG, dH, bF, bG, dI, dJ, E, P, a1 int32
	var a2, dK, h4, dL, dM, dN, dO, dP, dQ, dR, dS, bH, dT, dU, dV, h5 int32
	var bI, h6, an, dW, dX, h7, h8, h9, dY, bJ, dZ, d0, ia, ao, bK, ib int32
	var d1, d2, d3, F, d4, ic, id, V, bL, d5, d6, d7, ie, ig, ih, ii int32
	var ij, ik, il, im, d8, d9, in, Q, io, ea, ip, a3, iq, eb, ec, ir int32
	var bM, ed, is, it, ee, bN, ef, eg, R, a4, eh, ei, ej, ek, iu, iv int32
	var iw, ix, G, el, em, en, iy, bO, eo, ep, a5, eq, er, es, et, iz int32
	var bP, iA, ap, eu, ev, iB, iC, iD, ew, S, ex, ey, iE, ez, eA, eB int32
	var w, iF, iG, iH, eC, bQ, eD, eE, eF, iI, iJ, iK, iL, eG, aq, iM int32
	var bR, eH, iN, iO, iP, iQ, iR, ar, as, bS, eI, eJ, eK, iS, bT, iT int32
	var at, eL, eM, iU, iV, iW, eN, bU, e, p, au, iX, eO, iY, iZ, i0 int32
	var i1, a6, eP, i2, av, bV, eQ, bW, eR, eS, eT, eU, aw, eV, bX, bY int32
	var bZ, i3, i4, b0, eW, i5, b1, eX, i6, eY, eZ, z, i7, i8, i9, ja int32
	var jb, a7, e0, e1, jc, jd, je, e2, jf, jg, e3, jh, ji, jj, jk, jl int32
	var e4, jm, jn, jo, jp, A, jq, jr, js, jt, ju, a8, e5, e6, H, e7 int32
	var jv, jw, ax, e8, a9, q, e9, fa, fb, jx, b2, jy, ay, fc, fd, jz int32
	var jA, jB, fe, b3, s, ff, jC, jD, fg, b4, fh, fi, fj, fk, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, az, jM, b5, ba, fl, I, fm, jN, fn, fo int32
	var fp, b6, jO, fq, fr, fs, ft, jP, b7, jQ, aA, fu, fv, jR, jS, jT int32
	var fw, b8, aB, bb, jU, fx, fy, fz, r, bc, jV, jW, W, b9, fA, fB int32
	var fC, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, fD, ca, fE, fF, fG int32
	var j7, j8, j9, ka, kb, kc, kd, ke, X, fH, fI, kf, u, t, kg, kh int32
	var fJ, fK, ki, fL, fM, kj, kk, kl, fN, km, fO, fP, kn, ko, fQ, fR int32
	var kp, fS, kq, fT, kr, fU, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, B, fV, fW, bd, cb, fX, fY, Y, cc, fZ, kD, f0, cd, f1, kE int32
	var f2, ce, f3, kF, f4, cf, f5, kG, f6, be, f7, f8, T, cg, ch, f9 int32
	var ga, U, ci, gb, kH, gc, cj, gd, kI, ge, ck, gf, kJ, gg, cl, gh int32
	var kK, gi, bf, gj, gk, J, cm, gl, gm, gn, gp, aC, aD, j, k, l int32
	var aE, aF, Z, aG, aH, aI, aJ, bg, gq, gr, aK, aL, aM, aN, aO, aP int32
	var aQ, gs, gt, h, n, i, f, o, g, gu, gv, gw, gx, cn, kL, gy int32
	var aR, bh, bi, bj, bk int32
	var kM, kN, gz, gA, kO, kP, gB, gC, kQ, kR, gD, gE, co, kS, kT, gF int64
	var gG int64
	var kU, kV, kW, kX, aa, gH, kY, gI float64
	_ = kA
	cp = 0
	gJ = m.G0
	b = gJ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gK {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
		bj = b
		bk = cp
	}
v:
	m.G0 = bj + 48
	return bk
n:
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = -1
	Fn7482(m, aR)
	a = m.M
	bj = bh
	bk = bi
	goto v
a:
	if g == 0 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gu {
		goto w
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gv
	if gv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gw {
		goto x
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gx
	if gx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cn = 0
	kL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if kL == cn {
		aR = h
		bh = i
		bi = cn
		goto n
	}
	gy = m.G1
	Fn7662(m)
	a = m.M
	Fn7465(m, gy+22006, o, gy+1473)
	a = m.M
	aR = h
	bh = i
	bi = cn
	goto n
y:
	gs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gs {
		h = aK
		n = aL
		i = aM
		f = aO
		o = aP
		g = aQ
		goto a
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gt
	if gt != 0 {
		h = aK
		n = aL
		i = aM
		f = aO
		o = aP
		g = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	h = aK
	n = aL
	i = aM
	f = aO
	o = aP
	g = aQ
	goto a
o:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	if bg == 0 {
		goto z
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gq {
		goto z
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gr
	if gr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	if aG == 0 {
		h = aE
		n = aF
		i = Z
		f = aH
		o = aI
		g = aJ
		goto a
	}
	aK = aE
	aL = aF
	aM = Z
	aN = aG
	aO = aH
	aP = aI
	aQ = aJ
	goto y
b:
	aE = l0
	aF = l1
	Z = b
	aG = 0
	aH = j
	aI = k
	aJ = l
	goto o
h:
	j = aC
	k = aD
	l = 0
	goto b
S:
	j = gn
	k = 974
	l = gp
	goto b
i:
	cM = b + 20
aU:
	ad = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if ad != 0 {
		goto aV
	}
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto T
	}
	hf = m.G22
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn7464(m, cN, hg)
	a = m.M
	if hh != 0 {
		goto aW
	}
	j = 0
	k = 950
	l = d
	goto b
aX:
	j = br
	k = 971
	l = cH
	goto b
aT:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bs
	if l2 == bs {
		gn = bs
		gp = aU
		goto S
	}
	hc = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[194])))
	cI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cI {
		cJ = bu
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cI + 1
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[194])))
	cJ = he
aY:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cK {
		d = aU
		L = bt
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cL
	if cL != 0 {
		d = aU
		L = bt
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	d = aU
	L = bt
	goto i
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = br
	if l2 == br {
		goto aX
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d = cH
	L = hb
	goto i
aR:
	gL = m.G5
	if l2 == gL {
		goto aZ
	}
	bl = 0
	cq = 946
	if l2 == bl {
		aC = bl
		aD = cq
		goto h
	}
	gM = m.G1
	gN = m.G10
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetString(m, gO, gM+30419)
	a = m.M
	j = bl
	k = cq
	l = 0
	goto b
aZ:
	gP = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[194])))
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		cs = bm
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[194])))
	cs = gR
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	gS = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[194])))
	ct = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ct {
		cu = bn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ct + 1
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[194])))
	cu = gU
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cu
	gV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[194])))
	cv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cv {
		cw = bo
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cv + 1
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[194])))
	cw = gX
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	cx = 0
	ab = 950
	gY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = m.Env.PyObject_Size(m, gY)
	a = m.M
	if cy == -1 {
		aC = cx
		aD = ab
		goto h
	}
	ac = m.Env.PyLong_FromSsize_t(m, cy)
	a = m.M
	if ac == 0 {
		aC = cx
		aD = ab
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	bp = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g0
	cz = b + 16 | 4
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[196])))
	g2 = m.G53
	bq = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g1 != bq {
		goto a3
	}
	cA = 24
a4:
	g5 = m.G53
	cB = *(*int32)(unsafe.Add(a, uint32(g5+cA)))
	if cB == 0 {
		goto U
	}
	g6 = m.G53
	g7 = m.T0[cB].(func(*base.Module, int32, int32, int32, int32) int32)(m, g6, cz, -2147483645, 0)
	a = m.M
	K = g7
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto V
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	aS = 0
	if K == aS {
		aC = aS
		aD = ab
		goto h
	}
	aT = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if aT == 0 {
		aC = aS
		aD = ab
		goto h
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	if cE == 0 {
		j = aS
		k = ab
		l = aT
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = aT
	L = cE
	goto i
U:
	g8 = m.G53
	g9 = m.Env.PyObject_VectorcallDict(m, g8, cz, int32(-2147483645), int32(0))
	a = m.M
	K = g9
	goto a5
a3:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+85)))
	if g3&8 == 0 {
		goto U
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	cA = g4
	goto a4
X:
	if cZ == 0 {
		goto a6
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hq = m.G36
	hr = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[197])))
	if c0 != hq {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bx&1 == 0 {
		goto a8
	}
	hs = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	J = hs
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	if J != 0 {
		goto a9
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 953
	g = d
	goto a
T:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto Y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cW = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		aR = l0
		bh = b
		bi = cW
		goto n
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX + 1
	aR = l0
	bh = b
	bi = cY
	goto n
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aV:
	cO = m.G5
	if ad == cO {
		bw = cO
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hj = m.G36
	if hi == hj {
		bw = ad
		goto A
	}
	cP = 0
	hk = Fn7626(m, b+44)
	a = m.M
	if cP <= hk {
		goto ba
	}
	j = cP
	k = 950
	l = d
	goto b
A:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw
	if aV == 0 {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hm = m.G31
	if ae == hm {
		goto Z
	}
	hn = m.G30
	if ae == hn {
		goto Z
	}
	ho = m.G5
	if ae != ho {
		goto bb
	}
Z:
	hp = m.G31
	cZ = base.B2i32(ae == hp)
	goto X
ba:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = hl
	goto A
bb:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if cS <= cT {
		cZ = cT
		goto X
	}
	j = cS
	k = 952
	l = d
	goto b
aa:
	j = 0
	k = 956
	l = d
	goto b
ab:
	j = 0
	k = 957
	l = d
	goto b
ac:
	aE = l0
	aF = l1
	Z = b
	aG = v
	aH = 0
	aI = 957
	aJ = d
	goto o
ad:
	bK = 0
	ib = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = m.Env.PySequence_Contains(m, ao, ib)
	a = m.M
	if bK <= d1 {
		goto bc
	}
	j = bK
	k = 958
	l = d
	goto b
bd:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if c2 != 0 {
		goto be
	}
	d0 = dZ
bf:
	ia = m.Env.PyLong_FromLong(m, d0+-1)
	a = m.M
	J = ia
	goto j
a6:
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(c4)+56))
	if c6 == 0 {
		goto ae
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if c7 == 0 {
		goto ae
	}
	hB = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, aW, by)
	a = m.M
	af = hB
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	if af != 0 {
		goto bg
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 955
	g = d
	goto a
a7:
	hy = m.G35
	if c0 != hy {
		goto bh
	}
	kU = *(*float64)(unsafe.Add(a, uint32(C)+8))
	hz = m.Env.PyFloat_FromDouble(m, base.F64_add(kU, float64(-1)))
	a = m.M
	J = hz
	goto j
a8:
	c2 = bx & 2
	c3 = int32(uint32(bx) >> 3)
	if c3 == 1 {
		goto bd
	}
	if c3 != 2 {
		goto bi
	}
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(C)+16)))
	kN = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	gz = kM<<30 | kN
	if c2 != 0 {
		goto bj
	}
	gA = gz
bk:
	ht = m.Env.PyLong_FromLongLong(m, gA+-1)
	a = m.M
	J = ht
	goto j
bi:
	hu = m.G36
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+48))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	hx = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, C, c1)
	a = m.M
	J = hx
	goto j
bj:
	gA = 0 - gz
	goto bk
bh:
	hA = m.Env.PyNumber_InPlaceSubtract(m, C, c1)
	a = m.M
	J = hA
	goto j
ae:
	if c5 == 0 {
		goto bl
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if hC != 0 {
		hD = Fn7617(m, aW, by)
		a = m.M
		af = hD
		goto af
	}
bl:
	hE = Fn7618(m, aW, by)
	a = m.M
	af = hE
	goto af
bg:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	if aX == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
C:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	db = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[198])))
	bz = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[199])))
	hG = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bz, hG)
	a = m.M
	if ag == da {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dc {
		y = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc + 1
	y = ag
ag:
	hK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hL = m.G43
	if hK == hL {
		goto bn
	}
	N = y
	D = 0
	aY = -2147483647
	aZ = cM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	hM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hM
	dj = 0
	hN = Fn7449(m, N, aZ, aY, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hN
	if D == dj {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if do != 0 {
		goto bo
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 956
	g = d
	goto a
bm:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bp
	}
	hH = m.G11
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dd, hI)
	a = m.M
	if hJ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	de = Fn7466(m, bz)
	a = m.M
	if de == 0 {
		goto aa
	}
	y = de
	goto ag
bn:
	ah = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg + 1
br:
	bA = 2
	bB = b + 16
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		N = ah
		D = ai
		aY = bA
		aZ = bB
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		N = ah
		D = ai
		aY = bA
		aZ = bB
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = ah
	D = ai
	aY = bA
	aZ = bB
	goto D
bo:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = do
	if a0 == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dr
	ds = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[198])))
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[200])))
	hP = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bC, hP)
	a = m.M
	if aj == dr {
		goto bs
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		v = aj
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt + 1
	v = aj
ai:
	dw = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[198])))
	bD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[201])))
	hU = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bD, hU)
	a = m.M
	if ak == 0 {
		goto bt
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		x = ak
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx + 1
	x = ak
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto ak
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto ak
	}
	hY = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, x, bE)
	a = m.M
	O = hY
al:
	if O != 0 {
		goto bu
	}
	aE = l0
	aF = l1
	Z = b
	aG = v
	aH = x
	aI = 957
	aJ = d
	goto o
bs:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bv
	}
	hQ = m.G11
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, du, hR)
	a = m.M
	if hS == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	dv = Fn7466(m, bC)
	a = m.M
	if dv == 0 {
		goto ab
	}
	v = dv
	goto ai
bt:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bw
	}
	hV = m.G11
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dy, hW)
	a = m.M
	if hX == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dz = Fn7466(m, bD)
	a = m.M
	if dz == 0 {
		goto ac
	}
	x = dz
	goto aj
ak:
	if dB == 0 {
		goto bx
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if hZ != 0 {
		h0 = Fn7617(m, x, bE)
		a = m.M
		O = h0
		goto al
	}
bx:
	h1 = Fn7618(m, x, bE)
	a = m.M
	O = h1
	goto al
bu:
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h3 = m.G43
	if h2 == h3 {
		goto by
	}
	E = 0
	P = v
	a1 = -2147483647
	a2 = cM
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	dK = 0
	h4 = Fn7449(m, P, a2, a1, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h4
	if E == dK {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dS != 0 {
		goto bz
	}
	h = l0
	n = l1
	i = b
	f = dR
	o = 957
	g = d
	goto a
by:
	al = *(*int32)(unsafe.Add(a, uint32(v)+8))
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dG + 1
bA:
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dH + 1
bB:
	bF = 2
	bG = b + 16
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		E = am
		P = al
		a1 = bF
		a2 = bG
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		E = am
		P = al
		a1 = bF
		a2 = bG
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	E = am
	P = al
	a1 = bF
	a2 = bG
	goto G
bz:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	dV = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[198])))
	bI = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[202])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bI, h6)
	a = m.M
	if an == 0 {
		goto bC
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dW + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	ao = an
	goto ad
bC:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aq
	}
	h7 = m.G11
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dX, h8)
	a = m.M
	if h9 != 0 {
		goto bE
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dY
	h = l0
	n = l1
	i = b
	f = dY
	o = 958
	g = d
	goto a
aq:
	bJ = Fn7466(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	if bJ != 0 {
		ao = bJ
		goto ad
	}
	h = l0
	n = l1
	i = b
	f = dR
	o = 958
	g = d
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
be:
	d0 = 0 - dZ
	goto bf
bc:
	d2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	if d1 != 1 {
		goto bF
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ic = m.G36
	id = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[197])))
	if d4 != ic {
		goto bG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bL&1 == 0 {
		goto bH
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d5 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	R = V
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+52))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	if ej == 0 {
		goto as
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if ek == 0 {
		goto as
	}
	iu = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, a4, R)
	a = m.M
	G = iu
at:
	if G != 0 {
		goto bK
	}
	j = bK
	k = 959
	l = d
	goto b
au:
	j = 0
	k = 960
	l = d
	goto b
f:
	ft = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[198])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[203])))
	jQ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jP, b7, jQ)
	a = m.M
	if aA == 0 {
		goto bL
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fu + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = aA
bN:
	bb = 0
	jU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fx = Fn7627(m, jU, aB)
	a = m.M
	if bb <= fx {
		goto bO
	}
	j = bb
	k = 969
	l = d
	goto b
av:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	goto f
bF:
	io = m.G5
	ea = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < ea {
		goto bP
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = ea + 1
bP:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iq
	if a3 == 0 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eb {
		goto I
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ec
	if ec != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
I:
	ir = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[194])))
	ed = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ed {
		ee = bM
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ed + 1
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[194])))
	ee = it
bQ:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ef {
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg
	if eg != 0 {
		goto f
	}
	fs = bN
	goto av
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	if Q != 0 {
		R = Q
		goto bJ
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 959
	g = d
	goto a
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if d6 != 0 {
		goto bS
	}
	d9 = d8
bT:
	in = m.Env.PyLong_FromLong(m, d9+1)
	a = m.M
	Q = in
	goto k
bG:
	ik = m.G35
	if d4 != ik {
		goto bU
	}
	kV = *(*float64)(unsafe.Add(a, uint32(F)+8))
	il = m.Env.PyFloat_FromDouble(m, base.F64_add(kV, float64(1)))
	a = m.M
	Q = il
	goto k
bH:
	d6 = bL & 2
	d7 = int32(uint32(bL) >> 3)
	if d7 == 1 {
		goto bR
	}
	if d7 != 2 {
		goto bV
	}
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	kP = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	gB = kO<<30 | kP
	if d6 != 0 {
		goto bW
	}
	gC = gB
bX:
	ie = m.Env.PyLong_FromLongLong(m, gC+1)
	a = m.M
	Q = ie
	goto k
bV:
	ig = m.G36
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+48))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, F, V)
	a = m.M
	Q = ij
	goto k
bW:
	gC = 0 - gB
	goto bX
bU:
	im = m.Env.PyNumber_Add(m, F, V)
	a = m.M
	Q = im
	goto k
bS:
	d9 = 0 - d8
	goto bT
as:
	if ei == 0 {
		goto bY
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if iv != 0 {
		iw = Fn7617(m, a4, R)
		a = m.M
		G = iw
		goto at
	}
bY:
	ix = Fn7618(m, a4, R)
	a = m.M
	G = ix
	goto at
bK:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	en = 0
	iy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bO = Fn7681(m, G, iy, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	if bO == 0 {
		aK = l0
		aL = l1
		aM = b
		aN = G
		aO = en
		aP = 959
		aQ = d
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO
	if a5 == 0 {
		goto J
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eq {
		goto J
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = er
	if er != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
J:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = es
	et = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[198])))
	bP = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[203])))
	iA = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bP, iA)
	a = m.M
	if ap == es {
		goto bZ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eu {
		S = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eu + 1
	S = ap
ay:
	ex = 0
	ey = 960
	iE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ez = Fn7627(m, iE, S)
	a = m.M
	if ez < ex {
		aE = l0
		aF = l1
		Z = b
		aG = S
		aH = ex
		aI = ey
		aJ = d
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eA {
		goto az
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eB
	if eB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	if ez == 0 {
		goto b0
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iG = m.G36
	iH = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[204])))
	if iF != iG {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bQ&1 == 0 {
		goto b1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		as = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eD + 1
	as = w
p:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	eI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eI {
		goto aA
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aA:
	eK = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[198])))
	bT = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[205])))
	iT = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iS, bT, iT)
	a = m.M
	if at == 0 {
		goto b2
	}
	eL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eL {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eL + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	e = at
b4:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iX = m.G35
	if au != iX {
		goto b5
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iY = m.G35
	if eO != iY {
		goto b6
	}
	kW = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(kW, kX) == 0 {
		goto l
	}
	q = 1
c:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	if q == 0 {
		goto f
	}
	fb = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[198])))
	b2 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[205])))
	jy = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, jx, b2, jy)
	a = m.M
	if ay == 0 {
		goto b7
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fc {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fc + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	s = ay
b9:
	ff = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jC = m.G36
	jD = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[195])))
	if ff != jC {
		goto ca
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if b4&1 == 0 {
		goto cb
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if fh <= 1073741823 {
		goto cc
	}
	I = s
L:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fm
	jN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fn = Fn7659(m, jN, I, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fn
	if fn != 0 {
		goto cd
	}
	aK = l0
	aL = l1
	aM = b
	aN = I
	aO = fm
	aP = 965
	aQ = d
	goto y
bZ:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto ce
	}
	iB = m.G11
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ev, iC)
	a = m.M
	if iD == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ew = Fn7466(m, bP)
	a = m.M
	if ew == 0 {
		goto au
	}
	S = ew
	goto ay
q:
	if ar != 0 {
		as = ar
		goto p
	}
	j = 0
	k = ey
	l = d
	goto b
cf:
	iR = m.Env.PyLong_FromLong(m, aq<<8)
	a = m.M
	ar = iR
	goto q
K:
	iQ = m.Env.PyNumber_Lshift(m, w, eC)
	a = m.M
	ar = iQ
	goto q
aC:
	if 72057594037927935 < uint64(co+36028797018963968) {
		goto K
	}
	iP = m.Env.PyLong_FromLongLong(m, co<<8)
	a = m.M
	ar = iP
	goto q
cg:
	if uint32(aq) < 8388608 {
		goto cf
	}
	co = base.I64_extend_i32_u(aq)
	goto aC
b0:
	iM = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[194])))
	eH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eH {
		as = bR
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eH + 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[194])))
	as = iO
	goto p
b1:
	eE = bQ & 2
	eF = int32(uint32(bQ) >> 3)
	if eF == 1 {
		goto ch
	}
	if eF != 2 {
		goto ci
	}
	kQ = int64(*(*uint32)(unsafe.Add(a, uint32(w)+16)))
	kR = int64(*(*uint32)(unsafe.Add(a, uint32(w)+12)))
	gD = kQ<<30 | kR
	if eE != 0 {
		goto cj
	}
	gE = gD
ck:
	co = gE
	goto aC
ch:
	eG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if eE != 0 {
		goto cl
	}
	aq = eG
cm:
	if 0 <= aq {
		goto cg
	}
	goto K
ci:
	iI = m.G36
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+48))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+44))
	iL = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, w, eC)
	a = m.M
	ar = iL
	goto q
cj:
	gE = 0 - gD
	goto ck
cl:
	aq = 0 - eG
	goto cm
b2:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto aD
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eM, iV)
	a = m.M
	if iW != 0 {
		goto cn
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eN
	h = l0
	n = l1
	i = b
	f = eN
	o = 964
	g = d
	goto a
aD:
	bU = Fn7466(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	if bU != 0 {
		e = bU
		goto b4
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 964
	g = d
	goto a
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
r:
	q = int32(uint32(a9^-1) >> 31)
	goto c
M:
	if ax != 0 {
		goto co
	}
	q = 1
	goto c
l:
	q = 0
	goto c
N:
	j = 0
	k = 964
	l = d
	goto b
cp:
	jv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = jv - jw
	goto M
d:
	e7 = 0
	if e7 <= H {
		q = H
		goto c
	}
	j = e7
	k = 964
	l = d
	goto b
g:
	A = m.Env.PyObject_RichCompare(m, p, e, int32(5))
	a = m.M
	if A == 0 {
		goto N
	}
	jq = m.G31
	if A == jq {
		goto aE
	}
	jr = m.G30
	if A == jr {
		goto aE
	}
	js = m.G5
	if A != js {
		goto cq
	}
aE:
	jt = m.G31
	a8 = base.B2i32(A == jt)
cr:
	e5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e5 {
		H = a8
		goto d
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e6
	if e6 != 0 {
		H = a8
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	H = a8
	goto d
b5:
	i1 = m.G36
	if au != i1 {
		goto cs
	}
	a6 = 1
	if p == e {
		q = a6
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i2 = m.G36
	if eP != i2 {
		goto ct
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av != bV {
		goto cu
	}
	aw = int32(uint32(av) >> 3)
cv:
	if aw == 0 {
		q = a6
		goto c
	}
	if aw == 1 {
		goto cp
	}
	eV = aw<<2 + 8
	bX = p + eV
	bY = aw
	bZ = e + eV
cw:
	i3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = i3 - i4
	if uint32(bY) < 2 {
		ax = b0
		goto M
	}
	eW = -4
	if b0 == 0 {
		bX = bX + eW
		bY = bY + -1
		bZ = bZ + eW
		goto cw
	}
	ax = b0
	goto M
b6:
	iZ = m.G36
	if eO != iZ {
		goto g
	}
	i0 = Fn7704(m, p, e)
	a = m.M
	H = i0
	goto d
cs:
	jc = m.G17
	if au != jc {
		goto cx
	}
	if p != e {
		goto cy
	}
	q = 1
	goto c
ct:
	i5 = m.G35
	if eP != i5 {
		goto g
	}
	aa = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(b1) {
		goto cz
	}
	eX = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.F64_le(aa, base.F64_convert_i32_s(i6*(eX-b1&3))) != 0 {
		q = eX
		goto c
	}
	goto l
cu:
	eQ = 3
	bW = av & eQ
	eR = bV & eQ
	if !(uint32(bW) <= uint32(eR)) {
		a9 = -1
		goto r
	}
	if !(uint32(eR) <= uint32(bW)) {
		a9 = 1
		goto r
	}
	eS = 3
	eT = int32(uint32(av) >> (uint(eS) % 32))
	eU = (eT - int32(uint32(bV)>>(uint(eS)%32))) * (1 - bW)
	if eU != 0 {
		a9 = eU
		goto r
	}
	aw = eT
	goto cv
cz:
	if uint64(base.I64_reinterpret_f64(aa)<<1) < 18437736874454810624 {
		goto cA
	}
	if base.F64_le(aa, float64(0)) == 0 {
		goto l
	}
	q = a6
	goto c
cA:
	eY = b1 & 3
	if base.F64_ge(aa, float64(0)) == 0 {
		goto cB
	}
	eZ = 1
	if uint32(eZ) < uint32(eY) {
		goto l
	}
	if base.F64_lt(aa, float64(1.073741824e+09)) != 0 {
		q = eZ
		goto c
	}
cC:
	z = m.Env.PyObject_RichCompare(m, p, e, int32(5))
	a = m.M
	if z == 0 {
		goto N
	}
	i7 = m.G31
	if z == i7 {
		goto aF
	}
	i8 = m.G30
	if z == i8 {
		goto aF
	}
	i9 = m.G5
	if z != i9 {
		goto cD
	}
aF:
	ja = m.G31
	a7 = base.B2i32(z == ja)
cE:
	e0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e0 {
		H = a7
		goto d
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e1
	if e1 != 0 {
		H = a7
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	H = a7
	goto d
cB:
	if eY == 0 {
		q = a6
		goto c
	}
	if base.F64_gt(aa, float64(-1.073741824e+09)) != 0 {
		goto l
	}
	goto cC
cD:
	jb = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	a7 = jb
	goto cE
cx:
	jg = m.G37
	if au != jg {
		goto cF
	}
	if p != e {
		goto cG
	}
	q = 1
	goto c
cy:
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	je = m.G17
	if jd != je {
		goto g
	}
	e2 = m.Env.PyUnicode_Compare(m, p, e)
	a = m.M
	if e2 != -1 {
		goto cH
	}
	jf = m.Env.PyErr_Occurred(m)
	a = m.M
	if jf != 0 {
		goto N
	}
cH:
	q = int32(uint32(e2^-1) >> 31)
	goto c
cF:
	jl = m.G38
	if au != jl {
		goto g
	}
	if p != e {
		goto cI
	}
	q = 1
	goto c
cG:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jh = m.G37
	if e3 == jh {
		ji = Fn7705(m, p, e)
		a = m.M
		q = ji
		goto c
	}
	jj = m.G38
	if e3 != jj {
		goto g
	}
	jk = Fn7706(m, p, e)
	a = m.M
	q = jk
	goto c
cI:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jm = m.G38
	if e4 == jm {
		jn = Fn7707(m, p, e)
		a = m.M
		q = jn
		goto c
	}
	jo = m.G37
	if e4 != jo {
		goto g
	}
	jp = Fn7708(m, p, e)
	a = m.M
	q = jp
	goto c
cq:
	ju = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	a8 = ju
	goto cr
co:
	if av&2 != 0 {
		goto cJ
	}
	e8 = ax
cK:
	a9 = e8
	goto r
cJ:
	e8 = 0 - ax
	goto cK
b7:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto aG
	}
	jz = m.G11
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, fd, jA)
	a = m.M
	if jB != 0 {
		goto cL
	}
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fe
	h = l0
	n = l1
	i = b
	f = fe
	o = 965
	g = d
	goto a
aG:
	b3 = Fn7466(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	if b3 != 0 {
		s = b3
		goto b9
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 965
	g = d
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	if 1073741823 < b5 {
		I = ba
		goto L
	}
	fl = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fl
	if fl != 0 {
		I = ba
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	I = ba
	goto L
s:
	if az != 0 {
		goto cM
	}
	j = 0
	k = 965
	l = d
	goto b
ca:
	jJ = m.G35
	if ff != jJ {
		goto cN
	}
	gH = *(*float64)(unsafe.Add(a, uint32(s)+8))
	jK = m.Env.PyFloat_FromDouble(m, base.F64_add(gH, gH))
	a = m.M
	az = jK
	goto s
cb:
	if b4&-8 != 8 {
		goto cO
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b4&2 != 0 {
		goto cP
	}
	fk = fj
cQ:
	jE = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fk)<<1)
	a = m.M
	az = jE
	goto s
cc:
	fi = fh + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	b5 = fi
	ba = s
	goto aH
cO:
	jF = m.G36
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+48))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	jI = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, fg, s)
	a = m.M
	az = jI
	goto s
cP:
	fk = 0 - fj
	goto cQ
cN:
	jL = m.Env.PyNumber_Multiply(m, fg, s)
	a = m.M
	az = jL
	goto s
cM:
	jM = *(*int32)(unsafe.Add(a, uint32(s)))
	b5 = jM
	ba = az
	goto aH
cd:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jO
	fq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fq {
		goto f
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fr
	if fr != 0 {
		goto f
	}
	fs = b6
	goto av
bL:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto aJ
	}
	jR = m.G11
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_GivenExceptionMatches(m, fv, jS)
	a = m.M
	if jT != 0 {
		goto cR
	}
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fw
	h = l0
	n = l1
	i = b
	f = fw
	o = 969
	g = d
	goto a
aJ:
	b8 = Fn7466(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8
	if b8 != 0 {
		aB = b8
		goto bN
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 969
	g = d
	goto a
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bO:
	fy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aK:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fx == 0 {
		goto cS
	}
	jV = m.G36
	jW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[197])))
	if bc != jV {
		goto cT
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b9&1 == 0 {
		goto cU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		cg = W
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fA + 1
	cg = W
aL:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cg
	f9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f9 {
		goto aM
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ga
	if ga != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aM:
	U = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	if U != 0 {
		goto cV
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 971
	g = d
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	if T != 0 {
		cg = T
		goto aL
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 970
	g = d
	goto a
aN:
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kg = m.G5
	if t == kg {
		goto cW
	}
	kh = m.G5
	if u == kh {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(fJ) {
		goto cX
	}
	fK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(fK) {
		goto aO
	}
	ki = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fL = ki * (1 - fK&3)
	if fL != 0 {
		goto cY
	}
	fM = *(*int32)(unsafe.Add(a, uint32(t)))
	if fM <= 1073741823 {
		goto cZ
	}
	B = t
e:
	if B != 0 {
		goto c0
	}
	j = bb
	k = 973
	l = d
	goto b
c1:
	fH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if fB != 0 {
		goto c2
	}
	fI = fH
c3:
	kf = m.Env.PyLong_FromLong(m, fI+1)
	a = m.M
	T = kf
	goto m
cS:
	j5 = m.G36
	j6 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[195])))
	if bc != j5 {
		goto c4
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ca&1 == 0 {
		goto c5
	}
	fE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fE {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fE + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	u = r
	goto aN
cT:
	j2 = m.G35
	if bc != j2 {
		goto c7
	}
	kY = *(*float64)(unsafe.Add(a, uint32(r)+8))
	j3 = m.Env.PyFloat_FromDouble(m, base.F64_add(kY, float64(1)))
	a = m.M
	T = j3
	goto m
cU:
	fB = b9 & 2
	fC = int32(uint32(b9) >> 3)
	if fC == 1 {
		goto c1
	}
	if fC != 2 {
		goto c8
	}
	kS = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	kT = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	gF = kS<<30 | kT
	if fB != 0 {
		goto c9
	}
	gG = gF
da:
	jX = m.Env.PyLong_FromLongLong(m, gG+1)
	a = m.M
	T = jX
	goto m
c8:
	jY = m.G36
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+48))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, r, W)
	a = m.M
	T = j1
	goto m
c9:
	gG = 0 - gF
	goto da
c7:
	j4 = m.Env.PyNumber_InPlaceAdd(m, r, W)
	a = m.M
	T = j4
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	if X != 0 {
		u = X
		goto aN
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 973
	g = d
	goto a
db:
	kb = m.G36
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+48))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+8))
	ke = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, r, fD)
	a = m.M
	X = ke
	goto t
c4:
	j8 = m.G35
	if bc != j8 {
		goto dc
	}
	gI = *(*float64)(unsafe.Add(a, uint32(r)+8))
	j9 = m.Env.PyFloat_FromDouble(m, base.F64_add(gI, gI))
	a = m.M
	X = j9
	goto t
c5:
	if ca&-8 != 8 {
		goto db
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ca&2 != 0 {
		goto dd
	}
	fG = fF
de:
	j7 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fG)<<1)
	a = m.M
	X = j7
	goto t
dd:
	fG = 0 - fF
	goto de
dc:
	ka = m.Env.PyNumber_Multiply(m, r, fD)
	a = m.M
	X = ka
	goto t
c2:
	fI = 0 - fH
	goto c3
cW:
	kB = m.G5
	kC = m.Env.PyNumber_Subtract(m, kB, u)
	a = m.M
	B = kC
	goto e
O:
	ko = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ko)+48))
	if fQ == 0 {
		goto u
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if fR == 0 {
		goto u
	}
	kp = m.G41
	fS = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	if kp != fS {
		B = fS
		goto e
	}
	kq = m.G41
	fT = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < fT {
		goto u
	}
	kr = m.G41
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = fU
	if fU != 0 {
		goto u
	}
	ks = m.G41
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45
	kt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ku
	kx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	ky = m.G10
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_Format(m, kz, kx+98679, b)
	a = m.M
	j = bb
	k = 973
	l = d
	goto b
aO:
	km = m.G36
	fO = *(*int32)(unsafe.Add(a, uint32(km)+48))
	if fO == 0 {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if fP == 0 {
		goto O
	}
	kn = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	B = kn
	goto e
cX:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if kl&1 == 0 {
		goto aO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(t)))
	if fN <= 1073741823 {
		goto df
	}
	B = t
	goto e
cY:
	kj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kk = m.Env.PyLong_FromSsize_t(m, kj*(1-fJ&3)-fL)
	a = m.M
	B = kk
	goto e
cZ:
	*(*int32)(unsafe.Add(a, uint32(t))) = fM + 1
	B = t
	goto e
df:
	*(*int32)(unsafe.Add(a, uint32(t))) = fN + 1
	B = t
	goto e
c0:
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto aP
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	if bd == cb {
		goto P
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fX {
		goto P
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fY
	if fY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
P:
	Y = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if Y == 0 {
		gn = cb
		gp = d
		goto S
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fZ {
		f0 = cc
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fZ + 1
	kD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f0 = kD
dg:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = f0
	cd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < f1 {
		f2 = cd
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = f1 + 1
	kE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f2 = kE
dh:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = f2
	ce = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f3 {
		f4 = ce
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = f3 + 1
	kF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f4 = kF
di:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = f4
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f5 {
		f6 = cf
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f5 + 1
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f6 = kG
dj:
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = f6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bj = b
	bk = Y
	goto v
cV:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gb {
		gc = ci
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gb + 1
	kH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gc = kH
dk:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = gc
	cj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gd {
		ge = cj
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gd + 1
	kI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ge = kI
dl:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = ge
	ck = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gf = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gf {
		gg = ck
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gf + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gg = kJ
dm:
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = gg
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gh {
		gi = cl
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gh + 1
	kK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gi = kK
dn:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = gi
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bf == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gj {
		goto R
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gk
	if gk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bj = b
	bk = U
	goto v
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	gl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gl {
		goto aQ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gm
	if gm != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto aU
}
