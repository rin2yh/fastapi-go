//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p65"
	"unsafe"
)

func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gz, b, co, gA, aW, cp, bv, cq, bw, cr, gB, gC, bx, cs, by, ct int32
	var aX, gD, gE, gF, gG, gH, cu, bz, bA, cv, gI, cw, cx, bB, aa, ab int32
	var gJ, gK, gL, gM, cy, c, ax, cz, cA, gN, bC, gO, ay, cB, cC, gP int32
	var gQ, gR, cD, bD, cE, cF, cG, az, cH, bE, cI, cJ, cK, cL, cM, aY int32
	var I, gS, bF, J, gT, cN, bG, cO, bH, cP, gU, ac, o, p, cQ, cR int32
	var gV, bI, gW, aA, cS, cT, gX, gY, gZ, bJ, z, g0, g1, ad, ae, cU int32
	var cV, bK, bL, cW, cX, A, K, aZ, a0, cY, g, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, aB, g2, bM, L, g3, dc, bN, a1 int32
	var dd, de, a2, df, dg, B, bO, dh, af, di, ag, dj, q, d, dk, g4 int32
	var bP, g5, aC, dl, dm, g6, g7, g8, dn, r, g9, do, ha, dp, hb, hc int32
	var e, dq, dr, ds, hd, he, hf, hg, dt, hh, du, bQ, dv, bR, bS, dw int32
	var dx, bT, dy, hi, aD, dz, bU, bV, dA, hj, dB, bW, ah, hk, hl, hm int32
	var a3, bX, dC, bY, dD, hn, dE, bZ, dF, ho, dG, aE, b0, hp, a4, dH int32
	var dI, hq, hr, a5, dJ, dK, dL, dM, dN, dO, ai, a6, hs, b1, ht, aF int32
	var dP, dQ, hu, hv, hw, dR, s, hx, dS, hy, dT, hz, hA, t, aj, dU int32
	var dV, hB, hC, b2, b3, dW, dX, dY, dZ, N, d0, ak, d1, d2, hD, O int32
	var d3, aG, d4, d5, d6, d7, d8, d9, a7, ea, eb, ec, ed, ee, b4, ef int32
	var hE, b5, u, v, eg, eh, hF, b6, hG, aH, ei, ej, hH, hI, hJ, b7 int32
	var C, hK, hL, al, am, ek, el, b8, b9, em, en, D, P, a8, a9, eo int32
	var an, ep, eq, er, es, et, eu, ba, ev, ew, ex, ey, ez, eA, eB, bb int32
	var eC, eD, ca, bc, eE, eF, eG, eH, hM, bd, Q, E, hN, eI, hO, hP int32
	var hQ, hR, hS, cb, eJ, cc, eK, hT, eL, cd, eM, hU, hV, ce, eN, f int32
	var eO, eP, hW, cf, hX, aI, eQ, eR, hY, hZ, h0, eS, w, h1, eT, h2 int32
	var eU, h3, h4, h, eV, eW, h5, h6, eX, eY, eZ, R, h7, h8, cg, ch int32
	var e0, e1, e2, e3, ao, e4, e5, S, h9, T, e6, aJ, e7, e8, e9, fa int32
	var fb, fc, fd, fe, aK, ff, fg, fh, aL, fi, fj, ap, aq, ar, aM, be int32
	var fk, fl, fm, fn, fo, fp, fq, x, ci, ia, fr, fs, cj, ft, aN, fu int32
	var ck, fv, aO, fw, aP, fx, fy, fz, bf, fA, fB, fC, fD, fE, fF, as int32
	var bg, bh, ib, ic, bi, fG, fH, fI, fJ, fK, fL, cl, U, fM, bj, fN int32
	var fO, fP, fQ, fR, fS, fT, at, fU, au, av, fV, fW, fX, V, W, X int32
	var Y, fY, bk, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, i int32
	var j, k, l, n, bl, gb, gc, F, aQ, G, H, aR, bm, gd, ge, bn int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, aS, aw, id, cm, bo, bp, cn int32
	var gp, Z, y, bq, gq, gr, br, gs, gt, aT, bs, ie, ig, ih, bt, gu int32
	var gv, bu, gw, gx, gy, aU, aV int32
	var ii int64
	_, _, _, _ = gF, hr, ic, ih
	gz = m.G0
	b = gz - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	co = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	ii = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ii
	if l3 == 0 {
		goto ai
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto j
	}
	if aW == 0 {
		goto ai
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto aj
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 21920
	gD = m.G12
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, aX+104287, b)
	a = m.M
k:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bu == 0 {
		goto s
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gw {
		goto s
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gx
	if gx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	gy = m.G1
	Fn1222(m, gy+52280, 656, gy+1806)
	a = m.M
	aU = 0
	aV = b
l:
	m.G0 = aV + 112
	return aU
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bt == 0 {
		goto k
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gu {
		goto k
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gv
	if gv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs + 21920
	ie = m.G12
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, bs+104287, b+32)
	a = m.M
	goto j
aW:
	aT = aa + 2
	goto e
aX:
	aT = aa + 3
	goto e
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
aY:
	cA = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
	bC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	gO = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gN, bC, gO)
	a = m.M
	if ay == 0 {
		goto aZ
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cB {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	az = ay
a1:
	cH = m.Env.PyObject_IsInstance(m, c, az)
	a = m.M
	if cH != -1 {
		goto a2
	}
	bE = 0
	i = bE
	j = c
	k = bE
	l = bE
	n = 658
a:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bl == 0 {
		F = i
		aQ = j
		G = k
		H = l
		aR = n
		goto n
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gb {
		F = i
		aQ = j
		G = k
		H = l
		aR = n
		goto n
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gc
	if gc != 0 {
		F = i
		aQ = j
		G = k
		H = l
		aR = n
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	F = i
	aQ = j
	G = k
	H = l
	aR = n
n:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm == 0 {
		goto t
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gd {
		goto t
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ge
	if ge != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
t:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bn == 0 {
		goto u
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gf {
		goto u
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gg
	if gg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if F == 0 {
		goto v
	}
	gh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gh {
		goto v
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gi
	if gi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto w
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	gl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gl {
		goto x
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gm
	if gm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	gn = m.G1
	Fn1222(m, gn+52280, aR, gn+1806)
	a = m.M
	aS = 0
	aw = aQ
o:
	id = *(*int32)(unsafe.Add(a, uint32(aw)))
	cm = id
	bo = aS
	bp = b
	cn = aw
a3:
	if 1073741823 < cm {
		Z = bo
		y = bp
		goto y
	}
	gp = cm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gp
	if gp != 0 {
		Z = bo
		y = bp
		goto y
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	Z = bo
	y = bp
y:
	bq = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if bq == 0 {
		goto z
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gq {
		goto z
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gr
	if gr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if br == 0 {
		aU = Z
		aV = y
		goto l
	}
	gs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gs {
		aU = Z
		aV = y
		goto l
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gt
	if gt != 0 {
		aU = Z
		aV = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = Z
	aV = y
	goto l
ak:
	cu = (2 - l2) & 3
	if cu == 0 {
		bB = l2
		goto a4
	}
	bz = l2
	bA = b + 80 + l2<<2
	cv = cu
a5:
	gI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if gI == 0 {
		aT = bz
		goto e
	}
	cw = bz + 1
	cx = cv + -1
	if cx != 0 {
		bz = cw
		bA = bA + 4
		cv = cx
		goto a5
	}
	bB = cw
a4:
	if uint32(l2+1) < 3 {
		goto m
	}
	aa = bB
	ab = b + 80 + bB<<2
a6:
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gJ == 0 {
		aT = aa
		goto e
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gK != 0 {
		goto a7
	}
	aT = aa + 1
	goto e
aT:
	gG = m.G1
	gH = Fn1434(m, l3, cp, b+64, b+80, l2, aW, gG+52982)
	a = m.M
	if gH < 0 {
		goto j
	}
	goto ak
ai:
	if l2 != 2 {
		goto aV
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	goto m
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cr {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cr + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	gB = m.G1
	gC = Fn1434(m, l3, cp, b+64, b+80, l2, aW, gB+52982)
	a = m.M
	if gC < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto ak
aU:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	goto aj
a7:
	gL = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gL == 0 {
		goto aW
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gM == 0 {
		goto aX
	}
	cy = aa + 4
	if cy != 2 {
		aa = cy
		ab = ab + 16
		goto a6
	}
	goto m
aZ:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto al
	}
	gP = m.G16
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, cC, gQ)
	a = m.M
	if gR != 0 {
		goto bc
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = cD
	cF = 658
bd:
	cG = 0
	F = cE
	aQ = c
	G = cG
	H = cG
	aR = cF
	goto n
al:
	bD = Fn1225(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	if bD != 0 {
		az = bD
		goto a1
	}
	cE = 0
	cF = 658
	goto bd
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
a2:
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
am:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	if cH == cK {
		goto be
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL <= 1073741823 {
		goto bf
	}
	Z = c
	y = b
	goto y
be:
	aY = b + 68
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bF = gS
bg:
	J = *(*int32)(unsafe.Add(a, uint32(bF)))
	if J == 0 {
		goto bh
	}
	gT = m.G5
	if J != gT {
		goto bi
	}
bh:
	cN = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if cN != 0 {
		bF = cN
		goto bg
	}
	bG = 0
	ac = bG
	o = bG
	p = bG
bj:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[2])))
	bI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[4])))
	gW = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bI, gW)
	a = m.M
	if aA == cQ {
		goto bk
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	z = aA
bm:
	g0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g1 = m.G21
	if g0 == g1 {
		goto bn
	}
	A = 0
	K = z
	aZ = -2147483647
	a0 = aY
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	cY = 0
	g = Fn1211(m, K, a0, aZ, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if A == cY {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c1 {
		goto an
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c2
	if c2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	if g == 0 {
		goto bo
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	if p == c5 {
		goto C
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto C
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if ac == 0 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c8 {
		goto D
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9
	if c9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	if o == 0 {
		goto E
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bM = g2
bp:
	L = *(*int32)(unsafe.Add(a, uint32(bM)))
	if L == 0 {
		goto bq
	}
	g3 = m.G5
	if L != g3 {
		goto br
	}
bq:
	dc = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if dc != 0 {
		bM = dc
		goto bp
	}
	bN = 0
	b5 = bN
	u = bN
	v = bN
bs:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eg
	eh = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[2])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[5])))
	hG = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hF, b6, hG)
	a = m.M
	if aH == eg {
		goto bt
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ei {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	C = aH
bv:
	hK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hL = m.G21
	if hK == hL {
		goto bw
	}
	D = 0
	P = C
	a8 = aY
	a9 = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	eo = 0
	an = Fn1211(m, P, a8, a9, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	if D == eo {
		goto G
	}
	ep = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ep {
		goto G
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < er {
		goto ap
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = es
	if es != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ap:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	if an == et {
		goto bx
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = b5
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ev
	if ba == ev {
		goto H
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ew {
		goto H
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ex
	if ex != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if u != 0 {
		goto by
	}
	aS = an
	aw = g
	goto o
bf:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	cm = cM
	bo = c
	bp = b
	cn = c
	goto a3
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cO {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cO + 1
bz:
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cP + 1
bA:
	gU = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ac = J
	o = gU
	p = bH
	goto bj
aq:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	i = f6
	j = f7
	k = f8
	l = f9
	n = ga
	goto a
p:
	fY = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ac
	if bk == 0 {
		goto J
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fZ {
		goto J
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f0
	if f0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if p == 0 {
		goto K
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto K
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if o == 0 {
		i = V
		j = c
		k = W
		l = X
		n = Y
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		i = V
		j = c
		k = W
		l = X
		n = Y
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f4
	if f4 != 0 {
		i = V
		j = c
		k = W
		l = X
		n = Y
		goto a
	}
	f5 = o
	f6 = V
	f7 = c
	f8 = W
	f9 = X
	ga = Y
	goto aq
ar:
	V = 0
	W = fV
	X = fW
	Y = fX
	goto p
b:
	fV = 0
	fW = au
	fX = av
	goto ar
as:
	au = 0
	av = 663
	goto b
at:
	au = ai
	av = 664
	goto b
br:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ee + 1
bB:
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ef {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ef + 1
bC:
	hE = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	b5 = L
	u = hE
	v = b4
	goto bs
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 == 0 {
		goto L
	}
	df = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < df {
		goto L
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dg
	if dg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
L:
	B = *(*int32)(unsafe.Add(a, uint32(I)+88))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	if B != 0 {
		goto bD
	}
	dh = 0
	q = dh
	d = dh
M:
	dk = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[2])))
	bP = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[6])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bP, g5)
	a = m.M
	if aC == 0 {
		goto bE
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		r = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl + 1
	r = aC
au:
	g9 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[7])))
	ha = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dp == 0 {
		goto bF
	}
	hb = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, r, do)
	a = m.M
	e = hb
bG:
	if e != 0 {
		goto bH
	}
	dq = 0
	V = r
	W = dq
	X = dq
	Y = 663
	goto p
bk:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bI
	}
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cT, gY)
	a = m.M
	if gZ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	bJ = Fn1225(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	if bJ == 0 {
		goto c
	}
	z = bJ
	goto bm
bn:
	ad = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU + 1
bJ:
	cV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cV {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	bK = 2
	bL = b + 64
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		A = ad
		K = ae
		aZ = bK
		a0 = bL
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		A = ad
		K = ae
		aZ = bK
		a0 = bL
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = ad
	K = ae
	aZ = bK
	a0 = bL
	goto A
bo:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dd {
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = de
	if de != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto c
bD:
	af = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	di = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < di {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = di + 1
bL:
	ag = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	if ag == 0 {
		q = 0
		d = af
		goto M
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dj {
		q = ag
		d = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj + 1
	q = ag
	d = af
	goto M
bE:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bM
	}
	g6 = m.G16
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dm, g7)
	a = m.M
	if g8 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dn = Fn1225(m, bP)
	a = m.M
	if dn == 0 {
		goto as
	}
	r = dn
	goto au
bF:
	hc = m.Env.PyObject_GetAttr(m, r, do)
	a = m.M
	e = hc
	goto bG
bH:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto av
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	if d == e {
		a4 = 1
		goto N
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+84))
	if -1 < he {
		goto O
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if hf&64 == 0 {
		goto O
	}
	hg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hg)+84))
	if -1 < dt {
		goto aw
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hh&64 == 0 {
		goto aw
	}
	du = 1
	if d == e {
		aD = du
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bQ == 0 {
		goto bN
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if 1 <= dv {
		goto bO
	}
	dz = 0
bP:
	a4 = dz
N:
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dH {
		goto ax
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dI
	if dI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	if B == 0 {
		goto ay
	}
	hq = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if hq == q {
		goto ay
	}
	hr = m.Env.PyException_SetTraceback(m, B, q)
	a = m.M
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = B
	if a5 == 0 {
		goto P
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
P:
	if d == 0 {
		goto Q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto Q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	if dM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if q == 0 {
		goto R
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto R
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	if a4 != 0 {
		goto bQ
	}
	au = ai
	av = 662
	goto b
O:
	hp = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	a4 = hp
	goto N
aw:
	if dt&67108864 == 0 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bU {
		goto bR
	}
	b0 = 0
az:
	a4 = b0
	goto N
f:
	dz = aD
	goto bP
bN:
	bT = d
bS:
	if bT == 0 {
		goto bT
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if dy != e {
		bT = dy
		goto bS
	}
	aD = du
	goto f
bO:
	bR = bQ + 16
	bS = dv + -1
bU:
	dw = *(*int32)(unsafe.Add(a, uint32(bR)))
	dx = base.B2i32(dw == e)
	if dw == e {
		aD = dx
		goto f
	}
	if bS != 0 {
		bR = bR + 4
		bS = bS + -1
		goto bU
	}
	aD = dx
	goto f
bT:
	hi = m.G18
	aD = base.B2i32(e == hi)
	goto f
bR:
	bV = e + 16
	dA = bU
bV:
	hj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if d == hj {
		goto bW
	}
	dB = dA + -1
	if dB != 0 {
		bV = bV + 4
		dA = dB
		goto bV
	}
	bW = 0
bX:
	ah = *(*int32)(unsafe.Add(a, uint32(e+16+bW<<2)))
	hk = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+84))
	if -1 < hl {
		goto g
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if hm&64 == 0 {
		goto g
	}
	a3 = 1
	if d == ah {
		aE = a3
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bX == 0 {
		goto bY
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if dC < 1 {
		goto g
	}
	bY = bX + 16
	dD = dC
bZ:
	hn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hn == ah {
		aE = a3
		goto h
	}
	dE = dD + -1
	if dE == 0 {
		goto g
	}
	bY = bY + 4
	dD = dE
	goto bZ
bW:
	b0 = 1
	goto az
h:
	b0 = aE
	goto az
b0:
	aE = 0
	goto h
g:
	dG = bW + 1
	if dG != bU {
		bW = dG
		goto bX
	}
	goto b0
bY:
	bZ = d
b1:
	if bZ == 0 {
		goto b2
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if dF != ah {
		bZ = dF
		goto b1
	}
	aE = a3
	goto h
b2:
	ho = m.G18
	if ah == ho {
		aE = a3
		goto h
	}
	goto g
bQ:
	a6 = m.G1
	Fn1222(m, a6+52280, 662, a6+1806)
	a = m.M
	Fn1447(m, I, b+104, b+100, b+108)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6])))
	ht = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hs, b1, ht)
	a = m.M
	if aF == 0 {
		goto b3
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dP {
		s = aF
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dP + 1
	s = aF
aA:
	hx = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[8])))
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if dT == 0 {
		goto b4
	}
	hz = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, s, dS)
	a = m.M
	t = hz
b5:
	aj = 664
	if t == 0 {
		fV = s
		fW = ai
		fX = aj
		goto ar
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	hB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hC = m.G21
	if hB == hC {
		goto b6
	}
	N = 0
	d0 = -2147483648
	ak = t
	d1 = aY
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	d2 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hD
	O = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[10])))
	if O != 0 {
		goto b8
	}
	V = N
	W = 0
	X = ak
	Y = aj
	goto p
b3:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto b9
	}
	hu = m.G16
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, dQ, hv)
	a = m.M
	if hw == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dR = Fn1225(m, b1)
	a = m.M
	if dR == 0 {
		goto at
	}
	s = dR
	goto aA
b4:
	hA = m.Env.PyObject_GetAttr(m, s, dS)
	a = m.M
	t = hA
	goto b5
b6:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dW {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dW + 1
ca:
	dX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dX {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dX + 1
cb:
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aC
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aC:
	N = b3
	d0 = 1
	ak = b2
	d1 = b + 64
	goto b7
b8:
	d3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = d3 + 1
cc:
	aG = m.Env.PyObject_Vectorcall(m, ak, d1, d0, O)
	a = m.M
	if N == 0 {
		goto S
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		goto aD
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aD:
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d8 {
		goto aE
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d9
	if d9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	a7 = 0
	if aG == 0 {
		ea = 0
		V = ea
		W = ea
		X = a7
		Y = aj
		goto p
	}
	eb = 0
	Fn1263(m, aG, eb, eb)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		au = a7
		av = aj
		goto b
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		au = a7
		av = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	au = a7
	av = aj
	goto b
d:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == ca {
		goto T
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eE {
		goto T
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eF
	if eF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
T:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	hM = m.G3
	bd = 667
	if eH == eG {
		U = bd
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hM)))
	if Q == E {
		goto U
	}
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if eI&67108864 == 0 {
		goto cd
	}
	hO = Fn1502(m, Q, E)
	a = m.M
	ce = hO
aF:
	if ce == 0 {
		U = bd
		goto q
	}
U:
	eN = m.G1
	Fn1222(m, eN+52280, 667, eN+1806)
	a = m.M
	Fn1447(m, aB, b+108, b+104, b+100)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eO {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eO + 1
ce:
	eP = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[2])))
	cf = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[6])))
	hX = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hW, cf, hX)
	a = m.M
	if aI == 0 {
		goto cf
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eQ {
		w = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eQ + 1
	w = aI
aG:
	h1 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[8])))
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eU == 0 {
		goto cg
	}
	h3 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, w, eT)
	a = m.M
	h = h3
ch:
	if h != 0 {
		goto ci
	}
	fi = w
	fj = 0
cj:
	ap = fi
	aq = 0
	ar = fj
aH:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if ap == be {
		goto V
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fk {
		goto V
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fl
	if fl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
V:
	if ar == 0 {
		goto W
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fm {
		goto W
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fn
	if fn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
W:
	if aq == 0 {
		goto X
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fo {
		goto X
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fp
	if fp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	fq = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	x = *(*int32)(unsafe.Add(a, uint32(fq)))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(fq))) = ci
	if x == ci {
		goto ck
	}
	ia = m.G5
	if x != ia {
		goto cl
	}
ck:
	if x == 0 {
		goto Y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fr {
		goto Y
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fs
	if fs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	fv = 0
	aO = fv
	fw = ci
	aP = fv
cm:
	Fn1447(m, aM, b+96, b+92, b+88)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aI:
	fz = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fw
	if bf == 0 {
		goto Z
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fA {
		goto Z
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fB
	if fB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
Z:
	if aP == 0 {
		goto aa
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fC {
		goto aa
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fD
	if fD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	if aO == 0 {
		goto ab
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fE {
		goto ab
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fF
	if fF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ab:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bh == 0 {
		goto aJ
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if ib == as {
		goto aJ
	}
	ic = m.Env.PyException_SetTraceback(m, bh, as)
	a = m.M
aJ:
	bi = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = bh
	if bi == 0 {
		goto ac
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fG {
		goto ac
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fH
	if fH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ac:
	if bg == 0 {
		goto ad
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fI {
		goto ad
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fJ
	if fJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	if as == 0 {
		goto ae
	}
	fK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fK {
		goto ae
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fL
	if fL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ae:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	U = 669
q:
	fM = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = b5
	if bj == 0 {
		goto af
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fN {
		goto af
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fO
	if fO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
af:
	if v == 0 {
		goto ag
	}
	fP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fP {
		goto ag
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fQ
	if fQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	fR = 0
	if u == fR {
		goto aK
	}
	fS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fS {
		goto aK
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fT
	at = 0
	if fT != 0 {
		i = at
		j = g
		k = at
		l = at
		n = U
		goto a
	}
	f5 = u
	f6 = at
	f7 = g
	f8 = at
	f9 = at
	ga = U
	goto aq
bt:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto cn
	}
	hH = m.G16
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, ej, hI)
	a = m.M
	if hJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	b7 = Fn1225(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	if b7 == 0 {
		goto d
	}
	C = b7
	goto bv
bw:
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	am = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ek {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ek + 1
co:
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < el {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = el + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	b8 = 2
	b9 = b + 64
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < em {
		D = al
		P = am
		a8 = b9
		a9 = b8
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = en
	if en != 0 {
		D = al
		P = am
		a8 = b9
		a9 = b8
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	D = al
	P = am
	a8 = b9
	a9 = b8
	goto F
bx:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eC {
		goto d
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eD
	if eD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto d
by:
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(eA <= 1073741823) {
		aS = an
		aw = g
		goto o
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eB
	if eB != 0 {
		aS = an
		aw = g
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aS = an
	aw = g
	goto o
cd:
	hP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+84))
	if -1 < hQ {
		goto r
	}
	if -1 < eI {
		goto r
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if hR&1073741824 == 0 {
		goto r
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if hS&64 == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if cb == 0 {
		goto cq
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if eJ < 1 {
		U = bd
		goto q
	}
	cc = cb + 16
	eK = eJ
cr:
	hT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hT == E {
		goto U
	}
	eL = eK + -1
	if eL == 0 {
		U = bd
		goto q
	}
	cc = cc + 4
	eK = eL
	goto cr
r:
	hV = m.Env.PyErr_GivenExceptionMatches(m, Q, E)
	a = m.M
	ce = hV
	goto aF
cq:
	cd = Q
cs:
	if cd == 0 {
		goto ct
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cd)+128))
	if eM != E {
		cd = eM
		goto cs
	}
	goto U
ct:
	hU = m.G18
	ce = base.B2i32(E == hU)
	goto aF
i:
	fi = 0
	fj = aL
	goto cj
aL:
	aL = 0
	goto i
cf:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto cu
	}
	hY = m.G16
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, eR, hZ)
	a = m.M
	if h0 == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	eS = Fn1225(m, cf)
	a = m.M
	if eS == 0 {
		goto aL
	}
	w = eS
	goto aG
cg:
	h4 = m.Env.PyObject_GetAttr(m, w, eT)
	a = m.M
	h = h4
	goto ch
ci:
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto aM
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eW
	if eW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h6 = m.G27
	if h5 != h6 {
		goto cv
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eX {
		R = f
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eX + 1
	R = f
aN:
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h8 = m.G21
	if h7 == h8 {
		goto cw
	}
	ao = h
	e4 = -2147483648
	e5 = aY
	S = 0
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	h9 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[10])))
	if T == 0 {
		ap = R
		aq = ao
		ar = S
		goto aH
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = e6 + 1
cy:
	aJ = m.Env.PyObject_Vectorcall(m, ao, e5, e4, T)
	a = m.M
	if S == 0 {
		goto ah
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e7 {
		goto ah
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e8
	if e8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	e9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e9 {
		goto aO
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fa
	if fa != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aO:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto aP
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aP:
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto aQ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	aK = 0
	if aJ == aK {
		aL = aK
		goto i
	}
	ff = 0
	Fn1263(m, aJ, ff, ff)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fg {
		aL = aK
		goto i
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fh
	if fh != 0 {
		aL = aK
		goto i
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aL = aK
	goto i
cv:
	eY = m.Env.PyObject_Str(m, f)
	a = m.M
	if eY != 0 {
		R = eY
		goto aN
	}
	eZ = 0
	ap = eZ
	aq = h
	ar = eZ
	goto aH
cw:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < e0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = e0 + 1
cz:
	e1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < e1 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = e1 + 1
cA:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e2 {
		goto aR
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e3
	if e3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	ao = cg
	e4 = 1
	e5 = b + 64
	S = ch
	goto cx
cl:
	cj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ft {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ft + 1
cB:
	aN = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aN != 0 {
		goto cC
	}
	ck = 0
aS:
	aO = ck
	fw = x
	aP = cj
	goto cm
cC:
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		ck = aN
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
	ck = aN
	goto aS
aK:
	fU = 0
	i = fU
	j = g
	k = fU
	l = fR
	n = U
	goto a
}
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, gx, b, bn, b5, bo, bp, b6, bq, b7, br, b8, bs, b9, gy, gz int32
	var ca, gA, cb, gB, cc, aH, cd, aI, ce, aJ, cf, gC, cg, gD, ch, aK int32
	var gE, bt, gF, aL, ci, cj, aM, ck, bu, bv, bw, cl, bx, cm, gG, cn int32
	var gH, co, cp, aN, cq, cr, gI, cs, gJ, ct, al, gK, cu, cv, gL, gM int32
	var gN, am, an, ao, aO, c, cw, cx, gO, by, gP, ap, cy, cz, gQ, gR int32
	var gS, cA, s, gT, cB, gU, cC, gV, gW, q, cD, cE, cF, gX, bz, gY int32
	var aq, cG, cH, gZ, g0, g1, cI, I, g2, g3, bA, bB, cJ, cK, cL, cM int32
	var J, ar, cN, cO, cP, D, cQ, cR, cS, cT, cU, cV, g4, cW, g5, cX int32
	var g6, g7, cY, cZ, c0, c1, g8, c2, g9, c3, ha, hb, c4, c5, hc, c6 int32
	var hd, c7, he, hf, hg, hh, c8, c9, da, db, dc, hi, dd, hj, hk, de int32
	var bC, df, hl, bD, hm, as, dg, dh, hn, ho, hp, di, t, hq, hr, bE int32
	var bF, dj, dk, dl, dm, K, at, dn, do, bG, E, dp, dq, dr, ds, hs int32
	var dt, ht, du, hu, hv, dv, dw, dx, dy, hw, dz, hx, dA, hy, hz, dB int32
	var dC, hA, dD, hB, dE, hC, hD, dF, dG, hE, dH, hF, dI, hG, hH, dJ int32
	var dK, hI, dL, hJ, dM, hK, hL, hM, hN, dN, dO, hO, dP, hP, dQ, hQ int32
	var hR, hS, hT, dR, dS, dT, dU, dV, hU, dW, hV, hW, dX, dY, hX, aP int32
	var hY, hZ, u, h0, dZ, h1, d0, h2, h3, k, d1, d2, d3, h4, h5, bH int32
	var d, d4, bI, d5, d6, d7, h6, h7, v, h8, d8, h9, d9, ia, ib, l int32
	var ea, eb, ec, ed, ee, ef, eg, ic, id, eh, L, ei, bJ, ej, ek, el int32
	var bK, r, em, en, ie, ig, ih, ii, eo, ep, eq, er, es, ij, bL, et int32
	var ik, il, N, eu, ev, bM, bN, im, in, ew, F, f, O, ex, ey, ez int32
	var eA, eB, io, ip, eC, P, Q, eD, eE, eF, eG, eH, iq, ir, eI, eJ int32
	var eK, is, it, aQ, eL, eM, eN, iu, iv, eO, G, aR, eP, eQ, n, g int32
	var iw, ix, w, iy, eR, iz, eS, iA, iB, o, eT, eU, eV, eW, iC, iD int32
	var eX, e, eY, bO, eZ, e0, e1, e2, iE, iF, e3, e4, aS, e5, iG, e6 int32
	var bP, e7, e8, au, iH, iI, iJ, iK, e9, fa, fb, iL, iM, iN, aT, fc int32
	var bQ, fd, fe, bR, ff, av, aw, fg, fh, h, fi, fj, iO, bS, H, ax int32
	var fk, iP, iQ, fl, fm, fn, fo, fp, x, y, iR, fq, iS, fr, iT, iU int32
	var fs, iV, ft, iW, fu, iX, iY, fv, bT, bU, bV, bW, fw, fx, fy, fz int32
	var fA, fB, fC, fD, iZ, fE, fF, i0, i1, i2, bX, bY, bZ, aU, b0, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, b1, aV, aW, aX, ay, aY, aZ, a0 int32
	var fP, fQ, a1, a2, a3, a4, a5, a6, fR, fS, R, S, T, U, V, a7 int32
	var a8, a9, ba, bb, fT, fU, W, X, Y, Z, fV, fW, fX, z, A, B int32
	var C, b2, fY, fZ, az, aA, aB, aC, aD, b3, i, j, b4, aa, ab, ac int32
	var ad, ae, af, f0, ag, ah, ai, p, aj, ak, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, bc, f9, ga, bd, gb, gc, be, gd, ge, bf, gf, gg, bg, gh int32
	var gi, gj, bh, i3, i4, i5, bi, gk, gl, bj, gm, gn, bk, gp, gq, bl int32
	var gr, gs, bm, gt, gu, gv, aE, aF int32
	var gw, i6, i7, i8 int64
	_, _, _, _, _, _ = gK, gN, iK, iN, i2, i5
	aG = 0
	gx = m.G0
	b = gx - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gw
	bn = m.G1
	i6 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i8
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aG {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto k
	}
	if bo == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 21920
	gK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	cu = al + 5130
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	if l2 < 2 {
		goto aM
	}
	cv = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cv
	gL = m.G12
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, al+104287, b)
	a = m.M
e:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj == 0 {
		goto l
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gm {
		goto l
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gn
	if gn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bk == 0 {
		goto m
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gp {
		goto m
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gq
	if gq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bl == 0 {
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gr {
		goto n
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gs
	if gs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bm == 0 {
		goto o
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gt {
		goto o
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gu
	if gu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
o:
	gv = m.G1
	Fn3081(m, gv+79387, 419, gv+843)
	a = m.M
	aE = 0
	aF = b
f:
	m.G0 = aF + 176
	return aE
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gk {
		goto e
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gl
	if gl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 21920
	i3 = m.G12
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, bh+104287, b+80)
	a = m.M
	goto k
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	cx = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[14])))
	by = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[15])))
	gP = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gO, by, gP)
	a = m.M
	if ap == cw {
		goto aO
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cy {
		s = ap
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy + 1
	s = ap
O:
	gT = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[16])))
	gU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if cC == 0 {
		goto aP
	}
	gV = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, s, cB)
	a = m.M
	q = gV
aQ:
	if q != 0 {
		goto aR
	}
	ea = 0
	eb = s
	ec = 428
aS:
	ed = 0
	a7 = ea
	a8 = ed
	a9 = eb
	ba = ed
	bb = ec
aT:
	fT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fT {
		W = a7
		X = a8
		Y = ba
		Z = bb
		goto h
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fU
	if fU != 0 {
		W = a7
		X = a8
		Y = ba
		Z = bb
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	W = a7
	X = a8
	Y = ba
	Z = bb
h:
	if X != 0 {
		z = W
		A = X
		B = Y
		C = Z
		goto b
	}
	az = W
	aA = b
	aB = 0
	aC = Y
	aD = Z
i:
	aa = az
	ab = 0
	ac = aA
	ad = aC
	ae = aB
	af = aD
c:
	f0 = m.G1
	Fn3081(m, f0+79387, af, f0+843)
	a = m.M
	ag = aa
	ah = 0
	ai = ab
	p = ac
	aj = ad
	ak = ae
P:
	if ag == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ai == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	if ak == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+144))
	if bc == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+148))
	if bd == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
u:
	be = *(*int32)(unsafe.Add(a, uint32(p)+152))
	if be == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if bf == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+160))
	if bg == 0 {
		aE = ah
		aF = p
		goto f
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gh {
		aE = ah
		aF = p
		goto f
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gi
	if gi != 0 {
		aE = ah
		aF = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aE = ah
	aF = p
	goto f
I:
	switch l2 + -2 {
	case 0:
		bu = aG
		bv = 0
		goto Q
	case 1:
		cj = aG
		goto R
	case 2:
		goto aU
	default:
		goto aJ
	}
J:
	gy = m.G1
	gz = Fn3189(m, l3, l1+l2<<2, b+112, b+144, l2, bo, gy+80351)
	a = m.M
	if gz < 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca != 0 {
		aH = ca
		goto aV
	}
	gA = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < cb {
		goto aW
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = cb + 1
aW:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	aH = cc
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cd != 0 {
		aJ = cd
		goto aX
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ce + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	aJ = aI
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cf != 0 {
		aK = cf
		goto aZ
	}
	gC = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cg {
		goto a0
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = cg + 1
a0:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	aK = ch
aZ:
	if 1 < uint32(l2) {
		am = aJ
		an = aH
		ao = aK
		goto g
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if gE == 0 {
		gj = l2
		goto N
	}
	bt = l2 + 1
	if bt == 2 {
		am = aJ
		an = aH
		ao = aK
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b+144+bt<<2)))
	if gF == 0 {
		gj = bt
		goto N
	}
	am = aJ
	an = aH
	ao = aK
	goto g
K:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	goto J
L:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	goto K
M:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b7 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	goto L
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b6 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b6 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	goto M
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cl {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cl + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cm + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	if bv != 0 {
		cp = bv
		goto a7
	}
	gG = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < cn {
		goto a8
	}
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(gH))) = cn + 1
a8:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	cp = co
a7:
	if bu != 0 {
		cr = bu
		goto a9
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	cr = aN
a9:
	gI = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < cs {
		goto bb
	}
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cs + 1
bb:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	am = cr
	an = cp
	ao = ct
	goto g
R:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ck {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ck + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
	bu = cj
	bv = aM
	goto Q
aU:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ci + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	cj = aL
	goto R
aK:
	cu = al + 5883
	goto aL
aM:
	cv = 2
	goto aN
a:
	b4 = 0
	aa = b4
	ab = b4
	ac = b
	ad = i
	ae = b4
	af = j
	goto c
x:
	i = 0
	j = b3
	goto a
y:
	b3 = 428
	goto x
aO:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto be
	}
	gQ = m.G16
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, cz, gR)
	a = m.M
	if gS == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cA = Fn3084(m, by)
	a = m.M
	if cA == 0 {
		goto y
	}
	s = cA
	goto O
aP:
	gW = m.Env.PyObject_GetAttr(m, s, cB)
	a = m.M
	q = gW
	goto aQ
b:
	b2 = 0
	fY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fY {
		az = z
		aA = b
		aB = b2
		aC = B
		aD = C
		goto i
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fZ
	if fZ != 0 {
		az = z
		aA = b
		aB = b2
		aC = B
		aD = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	az = z
	aA = b
	aB = b2
	aC = B
	aD = C
	goto i
S:
	fX = 0
	z = fX
	A = fV
	B = fX
	C = fW
	goto b
T:
	fV = q
	fW = 428
	goto S
d:
	if T == 0 {
		W = R
		X = S
		Y = U
		Z = V
		goto h
	}
	a7 = R
	a8 = S
	a9 = T
	ba = U
	bb = V
	goto aT
U:
	fR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fR {
		R = a1
		S = a2
		T = a3
		U = a5
		V = a6
		goto d
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fS
	if fS != 0 {
		R = a1
		S = a2
		T = a3
		U = a5
		V = a6
		goto d
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	R = a1
	S = a2
	T = a3
	U = a5
	V = a6
	goto d
z:
	fP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fP {
		goto V
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fQ
	if fQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
V:
	if aY == 0 {
		R = aV
		S = aW
		T = aX
		U = aZ
		V = a0
		goto d
	}
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
	goto U
W:
	b1 = 0
	aV = fL
	aW = b1
	aX = b1
	ay = fM
	aY = fN
	aZ = b1
	a0 = fO
	goto z
X:
	fL = fI
	fM = fJ
	fN = 0
	fO = fK
	goto W
Y:
	i = bC
	j = 432
	goto a
Z:
	fH = 0
	aa = d
	ab = fH
	ac = b
	ad = fG
	ae = fH
	af = 449
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	aa = d
	ab = 0
	ac = b
	ad = aU
	ae = bN
	af = b0
	goto c
B:
	aa = g
	ab = bX
	ac = b
	ad = n
	ae = bY
	af = bZ
	goto c
aa:
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	if fD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	iZ = Fn3204(m)
	a = m.M
	if iZ != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fB
	fE = m.G1
	if H != 0 {
		goto bg
	}
	fF = 21920
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE + fF
	i0 = m.G22
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, fE+45284, b+64)
	a = m.M
bf:
	R = g
	S = 0
	T = H
	U = n
	V = 455
	goto d
ac:
	bX = x
	bY = y
	bZ = fA
	goto B
bi:
	fA = 457
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	z = d
	A = fz
	B = f
	C = 452
	goto b
ae:
	fw = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < fx {
		ag = bT
		ah = fw
		ai = bU
		p = b
		aj = bV
		ak = bW
		goto P
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = fx + 1
	ag = bT
	ah = fy
	ai = bU
	p = b
	aj = bV
	ak = bW
	goto P
bj:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto af
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eg + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	eh = 0
	L = m.Env.PyObject_VectorcallMethod(m, id, b+112, int32(-2147483646), eh)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto C
	}
	bJ = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		ek = bJ
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto C
	}
	ek = ej
bl:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = el
	if el != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if L == 0 {
		fG = eh
		goto Z
	}
	bK = 0
	r = Fn3195(m, L, bK, bK)
	a = m.M
	if r != 0 {
		goto bm
	}
	fL = d
	fM = L
	fN = bK
	fO = 449
	goto W
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	cF = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[14])))
	bz = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[18])))
	gY = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bz, gY)
	a = m.M
	if aq == 0 {
		goto bn
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cG {
		I = aq
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cG + 1
	I = aq
ah:
	g2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g3 = m.G21
	if g2 == g3 {
		goto bo
	}
	J = 0
	ar = q
	cN = b + 116
	cO = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	cP = 0
	D = Fn3071(m, ar, cN, cO, cP)
	a = m.M
	if J == cP {
		goto D
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		goto D
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	if cR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	if D == 0 {
		goto y
	}
	g4 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[19])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if cX == 0 {
		goto bq
	}
	g6 = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, c, cW, D)
	a = m.M
	cY = g6
br:
	cZ = 0
	if cZ <= cY {
		goto bs
	}
	fI = cZ
	fJ = D
	fK = 428
	goto X
bn:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bt
	}
	gZ = m.G16
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, cH, g0)
	a = m.M
	if g1 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cI = Fn3084(m, bz)
	a = m.M
	if cI == 0 {
		goto T
	}
	I = cI
	goto ah
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cJ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cJ + 1
bu:
	cK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cK + 1
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto ak
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	J = bB
	ar = bA
	cN = b + 112
	cO = 2
	goto bp
bq:
	g7 = m.Env.PyObject_SetAttr(m, c, cW, D)
	a = m.M
	cY = g7
	goto br
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	g8 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[20])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if c3 == 0 {
		goto bw
	}
	ha = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, am)
	a = m.M
	c4 = ha
bx:
	c5 = 0
	if c5 <= c4 {
		goto by
	}
	i = c5
	j = 429
	goto a
bw:
	hb = m.Env.PyObject_SetAttr(m, c, c2, am)
	a = m.M
	c4 = hb
	goto bx
by:
	hc = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[21])))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hd)+76))
	if c7 == 0 {
		goto bz
	}
	he = m.G9
	hf = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c, c6, he)
	a = m.M
	c8 = hf
bA:
	c9 = 0
	if c9 <= c8 {
		goto bB
	}
	i = c9
	j = 430
	goto a
bz:
	hg = m.G9
	hh = m.Env.PyObject_SetAttr(m, c, c6, hg)
	a = m.M
	c8 = hh
	goto bA
bB:
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[22])))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[23])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if dd == 0 {
		goto bC
	}
	hj = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, c, dc, db)
	a = m.M
	de = hj
bD:
	bC = 0
	if bC <= de {
		goto bE
	}
	i = bC
	j = 431
	goto a
bC:
	hk = m.Env.PyObject_SetAttr(m, c, dc, db)
	a = m.M
	de = hk
	goto bD
bE:
	df = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[14])))
	bD = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[24])))
	hm = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bD, hm)
	a = m.M
	if as == 0 {
		goto bF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		t = as
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
	t = as
am:
	hq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hr = m.G21
	if hq == hr {
		goto bG
	}
	K = 0
	at = t
	dn = -2147483648
	do = b + 116
bH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	E = Fn3071(m, at, do, dn, bG)
	a = m.M
	if K == bG {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto E
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	dr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dr {
		goto an
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ds
	if ds != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
an:
	if E != 0 {
		goto bI
	}
	b3 = 432
	goto x
bF:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto bJ
	}
	hn = m.G16
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dh, ho)
	a = m.M
	if hp == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	di = Fn3084(m, bD)
	a = m.M
	if di == 0 {
		goto Y
	}
	t = di
	goto am
bG:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dj {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dj + 1
bK:
	dk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dk {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dk + 1
bL:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	K = bF
	at = bE
	dn = 1
	do = b + 112
	goto bH
bI:
	hs = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[25])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ht)+76))
	if du == 0 {
		goto bM
	}
	hu = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, E)
	a = m.M
	dv = hu
bN:
	dw = 0
	if dw <= dv {
		goto bO
	}
	fI = dw
	fJ = E
	fK = 432
	goto X
bM:
	hv = m.Env.PyObject_SetAttr(m, c, dt, E)
	a = m.M
	dv = hv
	goto bN
bO:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	hw = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[26])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hx)+76))
	if dA == 0 {
		goto bP
	}
	hy = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, an)
	a = m.M
	dB = hy
bQ:
	dC = 0
	if dC <= dB {
		goto bR
	}
	i = dC
	j = 435
	goto a
bP:
	hz = m.Env.PyObject_SetAttr(m, c, dz, an)
	a = m.M
	dB = hz
	goto bQ
bR:
	hA = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[27])))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hB)+76))
	if dE == 0 {
		goto bS
	}
	hC = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, c, dD, aO)
	a = m.M
	dF = hC
bT:
	dG = 0
	if dG <= dF {
		goto bU
	}
	i = dG
	j = 436
	goto a
bS:
	hD = m.Env.PyObject_SetAttr(m, c, dD, aO)
	a = m.M
	dF = hD
	goto bT
bU:
	hE = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[28])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hF)+76))
	if dI == 0 {
		goto bV
	}
	hG = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, c, dH, ao)
	a = m.M
	dJ = hG
bW:
	dK = 0
	if dK <= dJ {
		goto bX
	}
	i = dK
	j = 437
	goto a
bV:
	hH = m.Env.PyObject_SetAttr(m, c, dH, ao)
	a = m.M
	dJ = hH
	goto bW
bX:
	hI = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[29])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hJ)+76))
	if dM == 0 {
		goto bY
	}
	hK = m.G5
	hL = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, c, dL, hK)
	a = m.M
	dN = hL
bZ:
	dO = 0
	if dO <= dN {
		goto b0
	}
	i = dO
	j = 441
	goto a
bY:
	hM = m.G5
	hN = m.Env.PyObject_SetAttr(m, c, dL, hM)
	a = m.M
	dN = hN
	goto bZ
b0:
	hO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[30])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hP)+76))
	if dQ == 0 {
		goto b1
	}
	hQ = m.G5
	hR = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, hQ)
	a = m.M
	dR = hR
b2:
	dS = 0
	if dS <= dR {
		goto b3
	}
	i = dS
	j = 444
	goto a
b1:
	hS = m.G5
	hT = m.Env.PyObject_SetAttr(m, c, dP, hS)
	a = m.M
	dR = hT
	goto b2
b3:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[31])))
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[32])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if dW == 0 {
		goto b4
	}
	hV = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, c, dV, dU)
	a = m.M
	dX = hV
b5:
	dY = 0
	if dY <= dX {
		goto b6
	}
	i = dY
	j = 445
	goto a
b4:
	hW = m.Env.PyObject_SetAttr(m, c, dV, dU)
	a = m.M
	dX = hW
	goto b5
b6:
	hX = m.G5
	if aO == hX {
		aP = 0
		bT = aP
		bU = aP
		bV = aP
		bW = aP
		goto ae
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[33])))
	u = Fn3063(m, hZ)
	a = m.M
	if u == 0 {
		b3 = 448
		goto x
	}
	h0 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[34])))
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if d0 == 0 {
		goto b7
	}
	h2 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, u, dZ)
	a = m.M
	k = h2
b8:
	if k != 0 {
		goto b9
	}
	fV = u
	fW = 448
	goto S
b7:
	h3 = m.Env.PyObject_GetAttr(m, u, dZ)
	a = m.M
	k = h3
	goto b8
b9:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d3 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	bH = 0
	d = m.Env.PyObject_VectorcallMethod(m, h5, b+112, int32(-2147483646), bH)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		goto F
	}
	bI = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		d6 = bI
		goto cb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto F
	}
	d6 = d5
cb:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if d == 0 {
		i = bH
		j = 448
		goto a
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[33])))
	v = Fn3063(m, h7)
	a = m.M
	if v == 0 {
		fG = bH
		goto Z
	}
	h8 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[34])))
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if d9 == 0 {
		goto cc
	}
	ia = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, v, d8)
	a = m.M
	l = ia
cd:
	if l != 0 {
		goto bj
	}
	ea = d
	eb = v
	ec = 449
	goto aS
cc:
	ib = m.Env.PyObject_GetAttr(m, v, d8)
	a = m.M
	l = ib
	goto cd
bm:
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto ar
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	ie = m.G9
	if r == ie {
		goto as
	}
	ig = m.G10
	if r == ig {
		goto as
	}
	ih = m.G5
	if r != ih {
		goto ce
	}
as:
	ii = m.G9
	eq = base.B2i32(r == ii)
cf:
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto at
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	if eq != 0 {
		goto cg
	}
	n = 0
	g = d
G:
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[33])))
	w = Fn3063(m, ix)
	a = m.M
	if w != 0 {
		goto ch
	}
	bX = 0
	bY = 0
	bZ = 455
	goto B
ce:
	eo = 0
	ep = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eo <= ep {
		eq = ep
		goto cf
	}
	W = d
	X = r
	Y = eo
	Z = 449
	goto h
cg:
	ij = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[22])))
	et = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < et {
		N = bL
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = et + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[22])))
	N = il
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	eu = m.Env.PyObject_Size(m, d)
	a = m.M
	if eu == -1 {
		ev = 0
		aa = d
		ab = ev
		ac = b
		ad = N
		ae = ev
		af = 451
		goto c
	}
	bM = 452
	bN = 0
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[36])))
	ew = Fn3206(m, N, in, 1, bN)
	a = m.M
	if ew == bN {
		aU = N
		b0 = bM
		goto A
	}
	F = ew
	f = N
cj:
	O = m.Env.PyLong_FromSsize_t(m, eu)
	a = m.M
	if O == 0 {
		fz = F
		goto ad
	}
	ex = Fn3232(m, F, O)
	a = m.M
	if ex < 0 {
		eD = F
		eE = O
		goto ck
	}
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ey {
		goto au
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ez
	if ez != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	eA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eA {
		goto av
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eB
	if eB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if ex == 0 {
		goto aw
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[36])))
	eC = 0
	P = Fn3206(m, f, ip, 1, eC)
	a = m.M
	if P == eC {
		eL = bM
		goto ax
	}
	Q = Fn3070(m, d, P)
	a = m.M
	if Q != 0 {
		goto cl
	}
	eD = 0
	eE = P
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	eF = 0
	aV = d
	aW = eD
	aX = eF
	ay = eE
	aY = eF
	aZ = f
	a0 = 452
	goto z
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	G = 0
	aR = Fn3207(m, d, G, G, b+172, G, G, G, G)
	a = m.M
	if aR != 0 {
		goto cn
	}
	az = d
	aA = b
	aB = G
	aC = f
	aD = 454
	goto i
aw:
	goto cm
co:
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eM {
		goto ay
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eN
	if eN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ay:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[36])))
	eO = Fn3206(m, aQ, iv, 1, 0)
	a = m.M
	if eO != 0 {
		F = eO
		f = aQ
		goto cj
	}
	aU = aQ
	b0 = bM
	goto A
ax:
	aU = f
	b0 = eL
	goto A
cl:
	eG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eG {
		goto az
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eH
	if eH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[37])))
	eI = Fn3233(m, Q, ir, 58)
	a = m.M
	if eI < 0 {
		fz = Q
		goto ad
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if eI == 0 {
		goto aw
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[38])))
	aQ = Fn3206(m, f, it, 2, 1)
	a = m.M
	if aQ != 0 {
		goto co
	}
	eL = 453
	goto ax
cn:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		n = f
		g = aR
		goto G
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		n = f
		g = aR
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = f
	g = aR
	goto G
ch:
	iy = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[34])))
	iz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eS == 0 {
		goto cp
	}
	iA = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, w, eR)
	a = m.M
	o = iA
cq:
	if o != 0 {
		goto cr
	}
	eT = 0
	a1 = g
	a2 = eT
	a3 = eT
	a4 = w
	a5 = n
	a6 = 455
	goto U
cp:
	iB = m.Env.PyObject_GetAttr(m, w, eR)
	a = m.M
	o = iB
	goto cq
cr:
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eU {
		goto aB
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eV
	if eV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	eW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eW {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eW + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	eX = 0
	e = m.Env.PyObject_VectorcallMethod(m, iD, b+112, int32(-2147483646), eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eY {
		goto H
	}
	bO = eY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		e0 = bO
		goto ct
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto H
	}
	e0 = eZ
ct:
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if e == 0 {
		bX = 0
		bY = eX
		bZ = 455
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iE = m.G31
	if e2 == iE {
		goto cu
	}
	iF = m.G32
	if e2 != iF {
		goto cv
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e3 != 2 {
		au = e3
		goto aC
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e5 {
		e6 = e4
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e5 + 1
	iG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e6 = iG
cw:
	bP = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if e7 <= 1073741823 {
		fe = aS
		bR = bP
		ff = e7
		goto aD
	}
	av = aS
	aw = bP
aE:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		x = av
		y = aw
		goto j
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh == 0 {
		fn = e
		fo = av
		fp = aw
		goto aF
	}
	x = av
	y = aw
j:
	iR = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[30])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(iS)+76))
	if fr == 0 {
		goto cx
	}
	iT = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, c, fq, x)
	a = m.M
	fs = iT
cy:
	if 0 <= fs {
		goto cz
	}
	fA = 456
	goto ac
aF:
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	x = fo
	y = fp
	goto j
cA:
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto aG
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	iO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	H = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if H != 0 {
		goto cB
	}
	fB = 0
	goto aa
aH:
	z = g
	A = e
	B = n
	C = 455
	goto b
cv:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto cA
	}
	goto aH
aD:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ff + 1
	av = fe
	aw = bR
	goto aE
cC:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fc {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fc + 1
cD:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= fd {
		av = aT
		aw = bQ
		goto aE
	}
	fe = aT
	bR = bQ
	ff = fd
	goto aD
aC:
	if au < 3 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iH = m.G1
	iI = m.G22
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+104371, b+32)
	a = m.M
	goto aH
cu:
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e8 == 2 {
		goto cC
	}
	au = e8
	goto aC
cE:
	e9 = 455
	if !(0 <= au) {
		z = g
		A = e
		B = n
		C = e9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	fa = m.G1
	if au == 1 {
		goto cF
	}
	fb = 21920
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fa + fb
	iL = m.G22
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, fa+45284, b+48)
	a = m.M
	z = g
	A = e
	B = n
	C = e9
	goto b
cF:
	fb = 104833
	goto cG
cB:
	ax = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ax == 0 {
		fB = 1
		goto aa
	}
	fk = 0
	iP = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	iQ = Fn3202(m, iP, 2)
	a = m.M
	if !(fk <= iQ) {
		aV = g
		aW = fk
		aX = H
		ay = ax
		aY = h
		aZ = n
		a0 = 455
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		x = H
		y = ax
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		x = H
		y = ax
		goto j
	}
	fn = h
	fo = H
	fp = ax
	goto aF
cx:
	iU = m.Env.PyObject_SetAttr(m, c, fq, x)
	a = m.M
	fs = iU
	goto cy
cz:
	iV = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[32])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(iW)+76))
	if fu == 0 {
		goto cH
	}
	iX = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, c, ft, y)
	a = m.M
	fv = iX
cI:
	if fv < 0 {
		goto bi
	}
	bT = g
	bU = x
	bV = n
	bW = y
	goto ae
cH:
	iY = m.Env.PyObject_SetAttr(m, c, ft, y)
	a = m.M
	fv = iY
	goto cI
bg:
	fF = 104833
	goto bh
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, bV, fr, aD, bW, bb, bX, bc, bY, fs, bZ, ft, bd, b0, be int32
	var b1, aE, fu, fv, fw, fx, b2, fy, b3, bf, bg, b4, fz, b5, b6, bh int32
	var F, G, fA, fB, fC, fD, b7, o, e, p, c, b8, fE, b9, ca, fF int32
	var fG, fH, fI, cb, fJ, cc, bi, fK, cd, ce, fL, fM, fN, cf, fO, fP int32
	var cg, ch, aF, ci, fQ, bj, aG, cj, fR, ck, aH, cl, cm, T, fS, fT int32
	var fU, fV, bk, cn, co, cp, fW, fX, fY, U, cq, V, cr, W, cs, f int32
	var fZ, aI, H, f0, bl, f1, bm, f2, ct, f3, f4, cu, cv, q, w, t int32
	var cw, cx, bn, f5, cy, f6, cz, f7, f8, cA, cB, cC, cD, cE, A, f9 int32
	var ga, gb, cF, cG, cH, aJ, bo, gc, gd, ge, cI, cJ, gf, gg, h, cK int32
	var cL, cM, cN, gh, gi, X, cO, bp, cP, cQ, cR, cS, cT, cU, gj, cV int32
	var gk, cW, bq, cX, gl, gm, cY, cZ, aK, c0, gn, br, aL, c1, gp, c2 int32
	var aM, c3, c4, Y, gq, gr, gs, gt, bs, c5, c6, c7, gu, gv, gw, Z int32
	var c8, aa, c9, ab, da, g, gx, aN, bt, gy, db, ac, gz, bu, gA, dc int32
	var gB, gC, dd, de, r, x, s, df, dg, bv, gD, dh, gE, di, gF, gG int32
	var dj, dk, dl, dm, aO, gH, bw, B, gI, dn, bx, do, by, dp, gJ, I int32
	var J, K, dq, aP, dr, gK, ds, dt, C, gL, gM, du, dv, dw, dx, dy int32
	var gN, ad, gO, gP, gQ, bz, dz, dA, D, gR, dB, gS, dC, gT, gU, y int32
	var bA, aQ, bB, bC, gV, aR, gW, gX, gY, dD, z, dE, dF, dG, gZ, g0 int32
	var dH, bD, g1, g2, dI, dJ, dK, dL, dM, ae, dN, dO, dP, dQ, dR, g3 int32
	var g4, L, dS, dT, af, dU, aS, dV, dW, dX, v, dY, ag, aT, aU, aV int32
	var aW, g5, d, g6, dZ, aX, d0, d1, d2, d3, d4, d5, g7, g8, d6, ah int32
	var d7, bE, d8, d9, ea, bF, g9, aY, bG, eb, u, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, E, ha, hb, hc, el, em, en, aZ, bH, hd, he, hf int32
	var eo, ep, hg, hh, i, eq, er, es, et, hi, hj, ai, eu, bI, ev, ew int32
	var ex, bJ, ey, ez, eA, eB, eC, a0, hk, a1, hl, hm, hn, ho, eD, N int32
	var eE, hp, hq, bK, a2, eF, eG, hr, hs, ht, hu, hv, hw, O, hx, eH int32
	var eI, bL, bM, a3, eJ, eK, eL, eM, hy, hz, hA, hB, hC, aj, ak, eN int32
	var eO, eP, eQ, eR, eS, eT, al, am, an, ao, j, k, l, n, bN, bO int32
	var eU, eV, eW, eX, hD, hE, hF, hG, hH, P, Q, R, S, ap, bP, bQ int32
	var bR, bS, aq, bT, eY, eZ, ar, as, at, au, av, a4, e0, e1, aw, e2 int32
	var e3, ax, e4, a5, e5, e6, e7, e8, e9, fa, fb, ay, az, aA, fc, fd int32
	var fe, ff, a6, fg, fh, a7, fi, fj, aB, a8, hI, hJ, hK, a9, fk, fl int32
	var ba, fm, fn, fo, aC int32
	var hL, bU, fp int64
	var hM, hN float64
	_, _, _, _, _, _, _, _, _ = fw, fV, fY, gt, gw, gL, hC, hH, hK
	fq = m.G0
	b = fq - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	bV = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fr
	hL = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hL
	if l3 == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto g
	}
	if aD == 0 {
		goto H
	}
	bW = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto I
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE + 51582
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 21920
	fu = m.G12
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aE+104287, b+96)
	a = m.M
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	fo = m.G1
	Fn3622(m, fo+51568, 180, fo+2194)
	a = m.M
	aC = 0
i:
	m.G0 = b + 240
	return aC
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fk {
		goto h
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fl
	if fl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8 + 51582
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8 + 21920
	hI = m.G12
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, a8+104287, b+128)
	a = m.M
	goto g
ay:
	aB = F + 2
	goto b
az:
	aB = F + 3
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	c = Fn3715(m, e, p, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	if c != 0 {
		goto aA
	}
	b8 = 0
	j = b8
	k = p
	l = b8
	n = 182
a:
	ar = j
	as = k
	at = l
	au = 0
	av = n
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if a4 == 0 {
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e0 {
		goto o
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1
	if e1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	aw = ar
	e2 = at
	e3 = as
	ax = au
	e4 = av
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if a5 == 0 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e5 {
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e6
	if e6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	if aw == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	if ax == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	fb = m.G1
	Fn3622(m, fb+51568, e4, fb+2194)
	a = m.M
	ay = 0
	az = e2
	aA = e3
aC:
	if az == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a6 == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a7 == 0 {
		aC = ay
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fi {
		aC = ay
		goto i
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fj
	if fj != 0 {
		aC = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aC = ay
	goto i
J:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bh = l2
		goto aD
	}
	bf = l2
	bg = b + 160 + l2<<2
	b4 = b3
aE:
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fz == 0 {
		aB = bf
		goto b
	}
	b5 = bf + 1
	b6 = b4 + -1
	if b6 != 0 {
		bf = b5
		bg = bg + 4
		b4 = b6
		goto aE
	}
	bh = b5
aD:
	if uint32(l2+1) < 3 {
		goto j
	}
	F = bh
	G = b + 160 + bh<<2
aF:
	fA = *(*int32)(unsafe.Add(a, uint32(G)))
	if fA == 0 {
		aB = F
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if fB != 0 {
		goto aG
	}
	aB = F + 1
	goto b
av:
	fx = m.G1
	b2 = 0
	fy = Fn3708(m, l3, bW, b+176, b+160, l2, aD, fx+51582, b2)
	a = m.M
	if fy < b2 {
		goto g
	}
	goto J
H:
	if l2 != 2 {
		goto ax
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b0 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b1 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	goto j
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	fs = m.G1
	bZ = 0
	ft = Fn3708(m, l3, bW, b+176, b+160, l2, aD, fs+51582, bZ)
	a = m.M
	if ft < bZ {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	goto I
aG:
	fC = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if fC == 0 {
		goto ay
	}
	fD = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if fD == 0 {
		goto az
	}
	b7 = F + 4
	if b7 != 2 {
		F = b7
		G = G + 16
		goto aF
	}
	goto j
v:
	eY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	ar = bP
	as = bQ
	at = bR
	au = bT
	av = bS
	goto k
c:
	ap = 0
	if S == ap {
		ar = ap
		as = P
		at = Q
		au = ap
		av = R
		goto k
	}
	bP = ap
	bQ = P
	bR = Q
	bS = R
	aq = S
	bT = ap
	goto v
w:
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eU {
		goto L
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eV
	if eV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	eW = 0
	eX = 184
	hD = Fn3735(m)
	a = m.M
	if hD != 0 {
		P = eW
		Q = c
		R = eX
		S = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	hE = m.G1
	hF = m.G22
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, hE+45284, b+32)
	a = m.M
	P = eW
	Q = c
	R = eX
	S = H
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fE = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[42])))
	if c == b9 {
		goto M
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = m.G28
	if ca != fF {
		goto aL
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fG&-6 != 8 {
		goto aM
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = base.B2i32(fH == 3)
N:
	if bi != 0 {
		goto M
	}
aM:
	fK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[43])))
	if c == cd {
		goto aN
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = m.G28
	if ce != fL {
		goto aO
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fM&-6 != 8 {
		goto O
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = base.B2i32(fN == 2)
P:
	if bq == 0 {
		goto O
	}
aN:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gl = m.G31
	if cX == gl {
		goto aP
	}
	gm = m.G32
	if cX != gm {
		goto aQ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cY != 3 {
		Y = cY
		goto Q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c0 {
		br = cZ
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = c0 + 1
	gn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = gn
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c1 {
		c2 = br
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c1 + 1
	gp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = gp
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aM
	r = aL
	x = aM
	s = aK
x:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bv
	gD = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[44])))
	gE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gE)+76))
	if di == bv {
		goto aU
	}
	gF = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, o, dh, x)
	a = m.M
	dj = gF
aV:
	dk = 0
	if dk <= dj {
		goto aW
	}
	j = dk
	k = r
	l = s
	n = 187
	goto a
d:
	j = al
	k = am
	l = ao
	n = an
	goto a
S:
	al = 0
	am = eR
	an = eS
	ao = eT
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	eN = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < eO {
		eQ = eN
		goto aX
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = eO + 1
	eQ = eP
aX:
	ay = eQ
	az = ak
	aA = aj
	goto aC
y:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eL = 0
	eM = 187
	hy = Fn3735(m)
	a = m.M
	if hy != 0 {
		P = eL
		Q = c
		R = eM
		S = a3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	hz = m.G1
	hA = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+45284, b+80)
	a = m.M
	P = eL
	Q = c
	R = eM
	S = a3
	goto c
l:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn3595(m, hk)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a1
	Fn3595(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a1
	hl = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn3595(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a1
	hm = m.G22
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn3725(m, aO, hn)
	a = m.M
	if ho != 0 {
		goto aY
	}
	eH = 193
	eI = a1
aZ:
	Fn3719(m, aO, J, I, K)
	a = m.M
	P = r
	Q = s
	R = eH
	S = eI
	goto c
U:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	aj = eB
	ak = eC
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto V
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ee
	if J == ee {
		goto z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if I == 0 {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto B
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto a0
	}
	ha = m.G1
	hb = m.G6
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+43478)
	a = m.M
	al = 0
	am = u
	an = 196
	ao = s
	goto d
W:
	if 1073741823 < bG {
		u = aY
		goto m
	}
	eb = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		u = aY
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = aY
	goto m
a1:
	bF = m.Env.PySequence_Tuple(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bF
	if bF == 0 {
		a0 = d
		goto l
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = bF
	bG = g9
	goto W
a2:
	ea = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	aY = d
	bG = ea
	goto W
C:
	d7 = m.G1
	Fn3622(m, d7+25761, 193, d7+2194)
	a = m.M
	bE = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d8 {
		a0 = bE
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9
	if d9 != 0 {
		a0 = bE
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	a0 = bE
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dY + 1
a3:
	ag = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[46])))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47])))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[48])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
	d = m.Env.X_PyObject_GC_New(m, g5)
	a = m.M
	if d == 0 {
		ah = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	g6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g6 + 1962
	dZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ + 1
a4:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aX
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aX)
	fp = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fp
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fp
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	if aU == aX {
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d0 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aU
	if aV == 0 {
		goto Z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d1 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aV
	if aT == 0 {
		goto aa
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aT
	if aW == 0 {
		goto ab
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3 + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aW
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d4 {
		goto ac
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d5
	if d5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g8 = m.G31
	if g7 != g8 {
		goto a1
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6 <= 1073741823 {
		goto a2
	}
	u = d
	goto m
a5:
	aS = 0
	Fn3655(m, L, aS, aS, aS)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dV {
		goto ad
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dW
	if dW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dX
	j = dX
	k = aS
	l = c
	n = bD
	goto a
f:
	dU = 0
	j = dU
	k = dU
	l = c
	n = af
	goto a
a6:
	gV = m.G1
	aR = m.Env.PyObject_Str(m, y)
	a = m.M
	if aR == 0 {
		j = y
		k = aQ
		l = c
		n = bA
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[50])))
	gX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gY = m.G27
	if gX == gY {
		z = aR
		goto a7
	}
	dD = Fn3731(m, aR, gW)
	a = m.M
	if dD == 0 {
		j = y
		k = aQ
		l = c
		n = bA
		goto a
	}
	z = dD
a7:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	dG = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	dH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	bD = 198
	g1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	ae = Fn3732(m, b+176, 4, g1+g2+59, dI<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dI)>>(uint(dL)%32))&dM|(dH<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dH)>>(uint(dL)%32))&dM))
	a = m.M
	if ae != 0 {
		goto a8
	}
	ar = 0
	as = aQ
	at = c
	au = z
	av = bD
	goto k
D:
	j = 0
	k = bB
	l = c
	n = bC
	goto a
O:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	gN = m.G1
	ad = m.Env.PyObject_Str(m, c)
	a = m.M
	if ad != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dz = dy
ba:
	dA = 0
	aw = dA
	e2 = c
	e3 = dA
	ax = dz
	e4 = 200
	goto aB
aO:
	gj = m.G29
	if ce != gj {
		goto bb
	}
	hN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bq = base.F64_eq(hN, float64(2))
	goto P
M:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fO = m.G31
	if cf == fO {
		goto bc
	}
	fP = m.G32
	if cf != fP {
		goto bd
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cg != 3 {
		T = cg
		goto af
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ci {
		bj = ch
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ci + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = fQ
be:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cj {
		ck = bj
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cj + 1
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ck = fR
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	q = aG
	w = aH
	t = aF
E:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bn
	f5 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[44])))
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(f6)+76))
	if cz == bn {
		goto bh
	}
	f7 = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, o, cy, w)
	a = m.M
	cA = f7
bi:
	cB = 0
	if cB <= cA {
		goto bj
	}
	al = cB
	am = q
	an = 184
	ao = t
	goto d
aL:
	fI = m.G29
	if ca == fI {
		hM = *(*float64)(unsafe.Add(a, uint32(c)+8))
		bi = base.F64_eq(hM, float64(3))
		goto N
	}
	cb = 0
	fJ = m.Env.PyObject_RichCompare(m, c, b9, int32(2))
	a = m.M
	cc = Fn3714(m, fJ)
	a = m.M
	if cb <= cc {
		bi = cc
		goto N
	}
	j = 0
	k = cb
	l = c
	n = 183
	goto a
bd:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto bk
	}
	af = 184
	goto f
bl:
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cq + 1
bm:
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cr + 1
bn:
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = W
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		q = V
		w = W
		t = U
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cs + 1
	q = V
	w = W
	t = U
	goto E
af:
	if T < 4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fS = m.G1
	fT = m.G22
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, fS+104371, b)
	a = m.M
	af = 184
	goto f
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cm == 3 {
		goto bl
	}
	T = cm
	goto af
bo:
	bk = 0
	cn = 184
	if T < bk {
		bB = bk
		bC = cn
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	co = m.G1
	if T == 1 {
		goto bp
	}
	cp = 21920
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co + cp
	fW = m.G22
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, co+45284, b+16)
	a = m.M
	j = 0
	k = bk
	l = c
	n = cn
	goto a
bp:
	cp = 104833
	goto bq
bk:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(fZ)+112))
	H = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = H
	f0 = m.G1
	if H == 0 {
		bN = f0 + 21920
		bO = 0
		goto w
	}
	bl = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bl
	f1 = m.G1
	if bl == 0 {
		bN = f1 + 104833
		bO = 1
		goto w
	}
	bm = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	f2 = m.G1
	if bm == 0 {
		bN = f2 + 21920
		bO = 2
		goto w
	}
	ct = 0
	f3 = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	f4 = Fn3730(m, f3, 3)
	a = m.M
	if !(ct <= f4) {
		bP = f
		bQ = ct
		bR = c
		bS = 184
		aq = H
		bT = 0
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	q = bl
	w = bm
	t = H
	goto E
bh:
	f8 = m.Env.PyObject_SetAttr(m, o, cy, w)
	a = m.M
	cA = f8
	goto bi
bj:
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto ai
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cE
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == 0 {
		f9 = m.G1
		ga = m.G6
		gb = *(*int32)(unsafe.Add(a, uint32(ga)))
		m.Env.PyErr_SetString(m, gb, f9+43478)
		a = m.M
		al = cE
		am = q
		an = 185
		ao = t
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cF + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	cG = b + 180
	cH = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[53])))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[54])))
	if bo != gc {
		goto bs
	}
	cI = 24
bt:
	cJ = *(*int32)(unsafe.Add(a, uint32(aJ+cI)))
	if cJ == 0 {
		goto aj
	}
	gf = m.T0[cJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, cG, -2147483646, 0)
	a = m.M
	h = gf
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	cM = 185
	if h == 0 {
		eR = q
		eS = cM
		eT = t
		goto S
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cN + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	X = m.Env.PyObject_VectorcallMethod(m, gi, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = X
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if cO < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
F:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cS
	if X != 0 {
		goto bx
	}
	ar = 0
	as = q
	at = t
	au = cS
	av = cM
	goto k
aj:
	gg = m.Env.PyObject_VectorcallDict(m, aJ, cG, int32(-2147483646), int32(0))
	a = m.M
	h = gg
	goto bu
bs:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+85)))
	if gd&8 == 0 {
		goto aj
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	cI = ge
	goto bt
bw:
	bp = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	cQ = bp
bz:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto F
by:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP
	goto bz
bx:
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		aj = q
		ak = t
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU == 0 {
		eA = X
		eB = q
		eC = t
		goto U
	}
	aj = q
	ak = t
	goto e
bb:
	cV = 0
	gk = m.Env.PyObject_RichCompare(m, c, cd, int32(2))
	a = m.M
	cW = Fn3714(m, gk)
	a = m.M
	if cV <= cW {
		bq = cW
		goto P
	}
	j = 0
	k = cV
	l = c
	n = 186
	goto a
aQ:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto bA
	}
	af = 187
	goto f
bB:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8 + 1
bC:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c9 + 1
bD:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		r = aa
		x = ab
		s = Z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = da + 1
	r = aa
	x = ab
	s = Z
	goto x
Q:
	if Y < 4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	gq = m.G1
	gr = m.G22
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, gq+104371, b+48)
	a = m.M
	af = 187
	goto f
aP:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c4 == 3 {
		goto bB
	}
	Y = c4
	goto Q
bE:
	bs = 0
	c5 = 187
	if Y < bs {
		bB = bs
		bC = c5
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	c6 = m.G1
	if Y == 1 {
		goto bF
	}
	c7 = 21920
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6 + c7
	gu = m.G22
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, c6+45284, b+64)
	a = m.M
	j = 0
	k = bs
	l = c
	n = c5
	goto a
bF:
	c7 = 104833
	goto bG
bA:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	bt = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	gy = m.G1
	if bt == 0 {
		db = 0
		bL = gy + 21920
		bM = db
		a3 = db
		goto y
	}
	ac = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ac
	gz = m.G1
	if ac == 0 {
		bL = gz + 104833
		bM = 1
		a3 = 0
		goto y
	}
	bu = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bu
	gA = m.G1
	if bu == 0 {
		bL = gA + 21920
		bM = 2
		a3 = ac
		goto y
	}
	dc = 0
	gB = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	gC = Fn3730(m, gB, 3)
	a = m.M
	if !(dc <= gC) {
		bP = 0
		bQ = dc
		bR = c
		bS = 187
		aq = ac
		bT = g
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	r = ac
	x = bu
	s = bt
	goto x
aU:
	gG = m.Env.PyObject_SetAttr(m, o, dh, x)
	a = m.M
	dj = gG
	goto aV
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bw = gH
bH:
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	if B == 0 {
		goto bI
	}
	gI = m.G5
	if B != gI {
		goto bJ
	}
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dn != 0 {
		bw = dn
		goto bH
	}
	bx = 0
	I = bx
	J = bx
	K = bx
bK:
	dq = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[56])))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[57])))
	if dr < 1 {
		goto an
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if gK != 28 {
		goto an
	}
	ds = m.G1
	dt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[57]))) = dt
	C = *(*int32)(unsafe.Add(a, uint32(ds+906676+dt<<2)+2164))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bU
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(C))) = bU
	gL = m.Env.PyObject_Init(m, C, aP)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	v = C
	goto X
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = do + 1
bL:
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dp + 1
bM:
	gJ = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	I = B
	J = by
	K = gJ
	goto bK
an:
	gM = *(*int32)(unsafe.Add(a, uint32(aP)+152))
	du = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, aP, 0)
	a = m.M
	if du != 0 {
		v = du
		goto X
	}
	dv = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < dw {
		ah = dv
		goto C
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw + 1
	ah = dx
	goto C
ao:
	gR = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[58])))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dC == 0 {
		goto bN
	}
	gT = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, o, dB)
	a = m.M
	y = gT
bO:
	bA = 200
	aQ = 0
	if y != 0 {
		goto a6
	}
	bB = aQ
	bC = bA
	goto D
a9:
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[50])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gQ = m.G27
	if gP == gQ {
		*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
		D = ad
		goto ao
	}
	bz = Fn3731(m, ad, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bz
	if bz != 0 {
		D = bz
		goto ao
	}
	dz = 0
	goto ba
bN:
	gU = m.Env.PyObject_GetAttr(m, o, dB)
	a = m.M
	y = gU
	goto bO
a8:
	dN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dN {
		goto ap
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dO
	if dO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	g3 = m.G22
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	L = Fn3608(m, g4, b+172, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = L
	dS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	if L != 0 {
		goto a5
	}
	af = bD
	goto f
a0:
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = el + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	em = b + 180
	en = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[53])))
	bH = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[54])))
	if bH != hd {
		goto bQ
	}
	eo = 24
bR:
	ep = *(*int32)(unsafe.Add(a, uint32(aZ+eo)))
	if ep == 0 {
		goto as
	}
	hg = m.T0[ep].(func(*base.Module, int32, int32, int32, int32) int32)(m, aZ, em, -2147483646, 0)
	a = m.M
	i = hg
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eq {
		goto at
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = er
	if er != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
at:
	es = 196
	if i == 0 {
		eR = u
		eS = es
		eT = s
		goto S
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = et + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	ai = m.Env.PyObject_VectorcallMethod(m, hj, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ai
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if eu < 1073741824 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
G:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bJ
	if ai == bJ {
		al = bJ
		am = u
		an = es
		ao = s
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ey {
		aj = u
		ak = s
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ez
	if ez != 0 {
		aj = u
		ak = s
		goto e
	}
	eA = ai
	eB = u
	eC = s
	goto U
as:
	hh = m.Env.PyObject_VectorcallDict(m, aZ, em, int32(-2147483646), int32(0))
	a = m.M
	i = hh
	goto bS
bQ:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+85)))
	if he&8 == 0 {
		goto as
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	eo = hf
	goto bR
bU:
	bI = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ew = bI
bW:
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ex
	if ex != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto G
bV:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ev {
		goto G
	}
	ew = ev
	goto bW
aY:
	eD = m.G1
	Fn3622(m, eD+51568, 193, eD+2194)
	a = m.M
	Fn3718(m, aO, b+236, b+232, b+228)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eE + 1
bX:
	hp = m.G12
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	bK = 0
	Fn3655(m, hq, bK, bK, N)
	a = m.M
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK
	Fn3734(m, a2, b+212, b+208, b+204)
	a = m.M
	Fn3718(m, a2, b+224, b+220, b+216)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn3719(m, a2, hr, hs, ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn3645(m, a2, hu, hv, hw)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	hx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eH = 195
	eI = hx
	goto aZ
}
func Fn4169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var he, b, c1, hf, b3, b4, c2, b5, c3, hg, hh, c4, hi, c5, hj, c6 int32
	var b6, hk, bn, hl, hm, hn, bo, c7, c8, bp, c9, b7, b8, da, ho, db int32
	var hp, dc, e, G, b9, dd, ca, hq, de, df, dg, dh, aI, hr, di, dj int32
	var dk, hs, ht, hu, bq, dl, dm, dn, do, aJ, dp, dq, dr, ds, dt, du int32
	var hv, dv, dw, cb, aK, dx, a9, hw, cc, br, dy, i, hx, dz, hy, dA int32
	var hz, hA, r, dB, hB, hC, hD, hE, dC, dD, C, dE, au, dF, dG, j int32
	var cd, c, dH, av, hF, ce, aw, hG, dI, cf, dJ, cg, dK, hH, ax, u int32
	var v, hI, dL, hJ, dM, hK, hL, z, dN, hM, hN, hO, k, dO, ch, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, hP, dY, hQ, dZ, hR, ba, hS, ay int32
	var L, hT, d0, hU, hV, hW, hX, hY, ci, d1, d2, cj, hZ, d3, ck, d4 int32
	var h0, h1, cl, h2, bs, d5, bt, d6, d7, d8, d9, bu, ea, eb, ec, ed int32
	var ee, ef, eg, eh, bv, ei, ej, ek, el, em, en, eo, s, h3, H, h4 int32
	var ep, h5, eq, h6, h7, h, I, er, es, et, h8, h9, eu, ev, ew, bw int32
	var ia, ex, N, f, cm, bx, bb, D, A, l, w, x, E, ib, ic, ey int32
	var id, cn, ez, co, eA, cp, eB, cq, eC, eD, ie, ig, ih, cr, eE, eF int32
	var eG, g, bc, eH, eI, ii, eJ, ij, eK, ik, il, t, eL, eM, eN, eO int32
	var im, eP, in, eQ, io, ip, n, eR, eS, eT, eU, iq, ir, bd, be, eV int32
	var eW, cs, ct, eX, eY, by, az, O, bz, eZ, d, e0, e1, e2, e3, bf int32
	var e4, e5, e6, is, it, iu, iv, e7, e8, e9, fa, iw, cu, ix, bg, fb int32
	var fc, iy, iz, iA, fd, J, iB, fe, iC, ff, iD, iE, aA, bA, fg, fh int32
	var o, fi, fj, iF, iG, iH, iI, fk, fl, fm, aB, fn, fo, iJ, cv, iK int32
	var bh, fp, fq, fr, iL, iM, iN, cw, iO, aC, aL, cx, p, fs, iP, cy int32
	var iQ, bi, ft, fu, iR, iS, iT, fv, K, iU, fw, iV, fx, iW, iX, aD int32
	var aM, fy, fz, fA, q, fB, fC, fD, iY, iZ, i0, i1, fE, fF, fG, aE int32
	var fH, fI, i2, cz, i3, bj, fJ, fK, fL, i4, i5, i6, cA, i7, aN, aF int32
	var cB, y, aG, fM, fN, fO, fP, fQ, fR, fS, i8, fT, i9, fU, ja, jb int32
	var aH, fV, fW, cC, fX, fY, B, fZ, f0, bB, f1, jc, jd, f2, f3, f4 int32
	var f5, cD, cE, bC, bD, bE, cF, cG, cH, cI, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, aO, aP, P, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var gh, gi, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aY, gj, gk, gl int32
	var gm, gn, cJ, cK, cL, cM, cN, gp, gq, gr, gs, gt, gu, bP, cO, cP int32
	var F, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var gv, gw, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, gP, aZ, a0, at, a1, bk, a2, a3 int32
	var a4, a5, a6, a7, a8, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, b1, ha, hb, b2, hc, hd, bl int32
	var bm int32
	var je int64
	_, _, _ = hn, hr, hu
	he = m.G0
	b = he - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	c1 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hf
	je = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = je
	if l3 == 0 {
		goto ab
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto q
	}
	if b3 == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 10891
	hr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a1
	}
	di = aI + 5130
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	if l2 < 1 {
		goto a3
	}
	dj = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	if l2 < 1 {
		goto a5
	}
	dk = aI + 21920
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dk
	hs = m.G12
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, aI+104287, b)
	a = m.M
g:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq == 0 {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dl {
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dm
	if dm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
r:
	dn = m.G1
	Fn4053(m, dn+10801, 540, dn+1180)
	a = m.M
	bl = b
	bm = 0
h:
	m.G0 = bl + 80
	return bm
s:
	if a5 == 0 {
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gQ {
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gR
	if gR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	if a3 == 0 {
		goto u
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gS {
		goto u
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gT
	if gT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
u:
	if a4 == 0 {
		goto v
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gU {
		goto v
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gV
	if gV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	gW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gW {
		goto w
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gX
	if gX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a8 == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gY {
		goto x
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gZ
	if gZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g0 {
		goto y
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g1
	if g1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	if a6 == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g2 {
		goto z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g3
	if g3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if a0 == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g4 {
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g5
	if g5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	g8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if b1 == 0 {
		goto C
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ha {
		goto C
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hb
	if hb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
C:
	b2 = *(*int32)(unsafe.Add(a, uint32(at)+60))
	if b2 == 0 {
		bl = at
		bm = a2
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hc {
		bl = at
		bm = a2
		goto h
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hd
	if hd != 0 {
		bl = at
		bm = a2
		goto h
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	bl = at
	bm = a2
	goto h
i:
	gP = m.G1
	Fn4053(m, gP+10801, bU, gP+1180)
	a = m.M
	aZ = bQ
	a0 = bR
	at = b
	a1 = bS
	bk = bT
	a2 = 0
	a3 = bV
	a4 = bW
	a5 = bX
	a6 = bY
	a7 = bZ
	a8 = b0
	goto s
D:
	bQ = cW
	bR = cX
	bS = cQ
	bT = cT
	bU = cU
	bV = cV
	bW = cZ
	bX = c0
	bY = cY
	bZ = cS
	b0 = cR
	goto i
af:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	cQ = gD
	cR = gE
	cS = gF
	cT = gG
	cU = gH
	cV = gJ
	cW = gK
	cX = gL
	cY = gM
	cZ = gN
	c0 = gO
	goto D
d:
	if am == 0 {
		goto E
	}
	gx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gx {
		goto E
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gy
	if gy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gz {
		goto F
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gA
	if gA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if al == 0 {
		cQ = af
		cR = ag
		cS = ah
		cT = ai
		cU = ak
		cV = an
		cW = ao
		cX = ap
		cY = aq
		cZ = ar
		c0 = as
		goto D
	}
	gB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gB {
		cQ = af
		cR = ag
		cS = ah
		cT = ai
		cU = ak
		cV = an
		cW = ao
		cX = ap
		cY = aq
		cZ = ar
		c0 = as
		goto D
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gC
	if gC != 0 {
		bQ = ao
		bR = ap
		bS = af
		bT = ai
		bU = ak
		bV = an
		bW = ar
		bX = as
		bY = aq
		bZ = ah
		b0 = ag
		goto i
	}
	gD = af
	gE = ag
	gF = ah
	gG = ai
	gH = ak
	gI = al
	gJ = an
	gK = ao
	gL = ap
	gM = aq
	gN = ar
	gO = as
	goto af
c:
	gv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gv {
		af = Q
		ag = R
		ah = S
		ai = U
		aj = V
		ak = W
		al = X
		am = Y
		an = Z
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = ae
		goto d
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gw
	if gw != 0 {
		af = Q
		ag = R
		ah = S
		ai = U
		aj = V
		ak = W
		al = X
		am = Y
		an = Z
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = ae
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	af = Q
	ag = R
	ah = S
	ai = U
	aj = V
	ak = W
	al = X
	am = Y
	an = Z
	ao = aa
	ap = ab
	aq = ac
	ar = ad
	as = ae
	goto d
G:
	F = 0
	Q = F
	R = F
	S = F
	T = e
	U = e
	V = cO
	W = 541
	X = cP
	Y = F
	Z = F
	aa = F
	ab = F
	ac = F
	ad = F
	ae = F
	goto c
e:
	hx = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[61])))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if dA == 0 {
		goto a7
	}
	hz = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, G, dz)
	a = m.M
	r = hz
a8:
	dB = 0
	if r == dB {
		goto ag
	}
	hB = m.G9
	if r == hB {
		goto ah
	}
	hC = m.G10
	if r == hC {
		goto ah
	}
	hD = m.G5
	if r != hD {
		goto a9
	}
ah:
	hE = m.G9
	dE = base.B2i32(r == hE)
ba:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if dE != 0 {
		goto bb
	}
	if 1073741823 < au {
		goto ai
	}
	dF = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	dG = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if dG == 0 {
		goto ag
	}
	j = dG
bc:
	cd = 0
	c = m.Env.PyList_New(m, cd)
	a = m.M
	if c != 0 {
		goto bd
	}
	dH = 0
	cJ = cd
	cK = 546
	cL = dH
	cM = dH
	cN = j
aj:
	gp = cJ
	gq = cK
	gr = cL
	gs = cM
	gt = cN
	gu = 0
be:
	bP = 0
	bQ = bP
	bR = bP
	bS = gp
	bT = i
	bU = gq
	bV = gr
	bW = gs
	bX = gt
	bY = bP
	bZ = bP
	b0 = gu
	goto i
ak:
	if 1073741823 < cc {
		i = br
		goto e
	}
	dy = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		i = br
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = br
	goto e
bf:
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ca + 1
bg:
	do = 0
	aJ = m.Env.PyLong_FromLong(m, do)
	a = m.M
	if aJ != 0 {
		goto bh
	}
	cO = 0
	cP = do
	goto G
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		ca = b9
		goto bi
	}
	dd = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	ca = dd
bi:
	hq = m.G5
	if e != hq {
		goto bf
	}
	de = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < df {
		i = de
		goto e
	}
	dg = m.G5
	dh = df + 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	cc = dh
	br = dg
	goto ak
ab:
	switch l2 + -1 {
	case 0:
		b7 = 0
		goto al
	case 1:
		goto bj
	default:
		goto a0
	}
q:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bo == 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c7 {
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = c8
	if c8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto g
ac:
	hg = m.G1
	hh = Fn4093(m, l3, l1+l2<<2, b+64, b+56, l2, b3, hg+10891)
	a = m.M
	if hh < 0 {
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c4 != 0 {
		b6 = c4
		goto bk
	}
	hi = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < c5 {
		goto bl
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = c5 + 1
bl:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	b6 = c6
bk:
	if l2 != 0 {
		e = b6
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if hk != 0 {
		e = b6
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 10891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 104833
	hl = m.G12
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, bn+104287, b+32)
	a = m.M
	goto q
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c3 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	goto ac
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c2 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	goto ad
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = da + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8
	if b7 != 0 {
		e = b7
		goto j
	}
	ho = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < db {
		goto bp
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = db + 1
bp:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dc
	e = dc
	goto j
bj:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < c9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = c9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	b7 = bp
	goto al
a1:
	di = aI + 5883
	goto a2
a3:
	dj = 1
	goto a4
a5:
	dk = aI + 104833
	goto a6
bh:
	dp = 0
	dq = Fn4149(m, aJ, e)
	a = m.M
	if dq < dp {
		cO = aJ
		cP = dp
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if dq == 0 {
		goto br
	}
	dt = 0
	du = m.Env.PyLong_FromLong(m, dt)
	a = m.M
	if du != 0 {
		goto bs
	}
	cO = dt
	cP = 0
	goto G
an:
	if 1073741823 < cb {
		goto ao
	}
	dx = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a9 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a9 + 1
	if a9 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	hw = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = hw
	br = aK
	goto ak
br:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if dv <= 1073741823 {
		goto bt
	}
	i = e
	goto e
bs:
	hv = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = hv
	aK = du
	goto an
bt:
	dw = dv + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	cb = dw
	aK = e
	goto an
a7:
	hA = m.Env.PyObject_GetAttr(m, G, dz)
	a = m.M
	r = hA
	goto a8
ap:
	cJ = 0
	cK = gk
	cL = gl
	cM = gm
	cN = gn
	goto aj
ag:
	gj = 0
	gk = 545
	gl = dB
	gm = gj
	gn = gj
	goto ap
a9:
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dC <= dD {
		dE = dD
		goto ba
	}
	C = 0
	af = C
	ag = C
	ah = C
	ai = i
	aj = dC
	ak = 545
	al = C
	am = r
	an = C
	ao = C
	ap = C
	aq = C
	ar = C
	as = C
	goto d
bb:
	if 1073741823 < au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
	if au == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	j = r
	goto bc
bd:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(av)+92))
	ce = hF
bu:
	aw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if aw == 0 {
		goto bv
	}
	hG = m.G5
	if aw != hG {
		goto bw
	}
bv:
	dI = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if dI != 0 {
		ce = dI
		goto bu
	}
	cf = 0
	ax = cf
	u = cf
	v = cf
bx:
	hI = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[62])))
	hJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dM == 0 {
		goto by
	}
	hK = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, G, dL)
	a = m.M
	z = hK
bz:
	if z == 0 {
		goto aq
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dN + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hM
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	k = m.Env.PyObject_VectorcallMethod(m, hO, b+64, int32(-2147483644), int32(0))
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto J
	}
	ch = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		dQ = ch
		goto bB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto J
	}
	dQ = dP
bB:
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if k == 0 {
		goto aq
	}
	if u == 0 {
		goto K
	}
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto K
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if ax == 0 {
		goto L
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto L
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	if v == 0 {
		goto M
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	hP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[64])))
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dZ == 0 {
		goto bC
	}
	hR = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, G, dY)
	a = m.M
	H = hR
bD:
	if H != 0 {
		goto bE
	}
	gk = 552
	gl = c
	gm = k
	gn = j
	goto ap
bw:
	dJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dJ + 1
bF:
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dK {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dK + 1
bG:
	hH = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	ax = aw
	u = cg
	v = hH
	goto bx
by:
	hL = m.Env.PyObject_GetAttr(m, G, dL)
	a = m.M
	z = hL
	goto bz
k:
	aY = 0
	aZ = ee
	a0 = aY
	at = b
	a1 = aY
	bk = i
	a2 = c
	a3 = c
	a4 = aY
	a5 = j
	a6 = aY
	a7 = aY
	a8 = aY
	goto s
ar:
	cJ = cd
	cK = 548
	cL = c
	cM = 0
	cN = j
	goto aj
bC:
	h3 = m.Env.PyObject_GetAttr(m, G, dY)
	a = m.M
	H = h3
	goto bD
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(av)+88))
	hS = m.G61
	if ba == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	L = *(*int32)(unsafe.Add(a, uint32(hS)))
	if ay != L {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = 0
	bt = ba
bI:
	d6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
N:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d8 + 1
bJ:
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ax
	if bu == 0 {
		goto O
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ea {
		goto O
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eb
	if eb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
O:
	if u == 0 {
		goto P
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	ee = 0
	if v == ee {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto k
l:
	eh = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ax
	if bv == 0 {
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Q:
	if u == 0 {
		goto R
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto R
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	if v == 0 {
		goto ar
	}
	em = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < em {
		goto ar
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	eo = 548
	s = 0
	if en == s {
		gD = s
		gE = s
		gF = s
		gG = i
		gH = eo
		gI = v
		gJ = c
		gK = s
		gL = s
		gM = s
		gN = s
		gO = j
		goto af
	}
	bQ = s
	bR = s
	bS = s
	bT = i
	bU = eo
	bV = c
	bW = s
	bX = j
	bY = s
	bZ = s
	b0 = s
	goto i
bH:
	hT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hT)+84))
	if d0&67108864 == 0 {
		goto bK
	}
	hU = Fn4094(m, ay, L)
	a = m.M
	cl = hU
as:
	if cl == 0 {
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	bs = h2
at:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = d5
	if bs == d5 {
		goto N
	}
	bt = bs
	goto bI
bK:
	hV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+84))
	if -1 < hW {
		goto m
	}
	if -1 < d0 {
		goto m
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if hX&1073741824 == 0 {
		goto m
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if hY&64 == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ay)+172))
	if ci == 0 {
		goto bL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if d1 < 1 {
		goto l
	}
	d2 = d1
	cj = ci + 16
bM:
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if hZ == L {
		bs = ba
		goto at
	}
	d3 = d2 + -1
	if d3 == 0 {
		goto l
	}
	d2 = d3
	cj = cj + 4
	goto bM
m:
	h1 = m.Env.PyErr_GivenExceptionMatches(m, ay, L)
	a = m.M
	cl = h1
	goto as
bL:
	ck = ay
bN:
	if ck == 0 {
		goto bO
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ck)+128))
	if d4 != L {
		ck = d4
		goto bN
	}
	bs = ba
	goto at
bO:
	h0 = m.G18
	cl = base.B2i32(L == h0)
	goto as
bE:
	h4 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[65])))
	h5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if eq == 0 {
		goto bP
	}
	h6 = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, H, ep)
	a = m.M
	h = h6
bQ:
	if h != 0 {
		goto bR
	}
	I = 0
	aO = I
	aP = I
	P = H
	aQ = I
	aR = I
	aS = 552
	aT = I
	aU = I
	aV = I
	aW = I
	aX = I
f:
	gh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gh {
		goto au
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gi
	if gi != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	bF = aO
	bG = aW
	bH = aQ
	bI = aR
	bJ = aS
	bK = aT
	bL = aU
	bM = aV
	bN = aP
	bO = aX
av:
	if bH == 0 {
		af = h
		ag = bF
		ah = bG
		ai = i
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = c
		ao = bM
		ap = bN
		aq = bO
		ar = k
		as = j
		goto d
	}
	Q = h
	R = bF
	S = bG
	T = bH
	U = i
	V = bI
	W = bJ
	X = bK
	Y = bL
	Z = c
	aa = bM
	ab = bN
	ac = bO
	ad = k
	ae = j
	goto c
bP:
	h7 = m.Env.PyObject_GetAttr(m, H, ep)
	a = m.M
	h = h7
	goto bQ
bR:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	et = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h8 = m.G32
	if et == h8 {
		goto bS
	}
	h9 = m.G31
	if et != h9 {
		goto bT
	}
bS:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ev {
		f = k
		cm = eu
		bx = eu
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ev + 1
	ew = 0
	f = k
	cm = ew
	bx = ew
ax:
	bb = 0
	D = bb
	A = bb
	l = bb
	w = bb
	x = bb
	E = cm
n:
	if bx != 0 {
		goto bU
	}
	ib = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ic = m.G32
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ib != ic {
		goto bV
	}
	if ey <= E {
		goto o
	}
	id = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(id+E<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ez < 1073741824 {
		cp = cn
		eB = ez
		goto ay
	}
	cq = cn
az:
	g = cq
	bc = E + 1
bW:
	if D == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eH {
		goto S
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	if eI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	ii = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[66])))
	ij = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eK == 0 {
		goto bX
	}
	ik = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, g, eJ)
	a = m.M
	t = ik
bY:
	eL = 0
	if t != 0 {
		goto bZ
	}
	eM = 0
	Q = h
	R = g
	S = A
	T = f
	U = i
	V = eL
	W = 554
	X = eM
	Y = eM
	Z = c
	aa = l
	ab = w
	ac = x
	ad = k
	ae = j
	goto c
bT:
	bw = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if bw == 0 {
		gp = h
		gq = 553
		gr = c
		gs = k
		gt = j
		gu = 0
		goto be
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	if ex != 0 {
		f = bw
		cm = -1
		bx = ex
		goto ax
	}
	N = 0
	Q = h
	R = N
	S = N
	T = bw
	U = i
	V = N
	W = 553
	X = N
	Y = N
	Z = c
	aa = N
	ab = N
	ac = N
	ad = k
	ae = j
	goto c
aA:
	Q = h
	R = g
	S = t
	T = f
	U = i
	V = gb
	W = gc
	X = gd
	Y = ge
	Z = c
	aa = l
	ab = gf
	ac = gg
	ad = k
	ae = j
	goto c
aB:
	gb = f6
	gc = f7
	gd = f8
	ge = f9
	gf = ga
	gg = n
	goto aA
T:
	f6 = cF
	f7 = cG
	f8 = cH
	f9 = cI
	ga = d
	goto aB
p:
	cF = bC
	cG = bD
	cH = bE
	cI = 0
	goto T
aC:
	bC = 0
	bD = 558
	bE = bf
	goto p
U:
	cE = 0
	aO = g
	aP = d
	P = p
	aQ = f
	aR = cE
	aS = cD
	aT = cE
	aU = cE
	aV = l
	aW = t
	aX = n
	goto f
aD:
	cD = 559
	goto U
aE:
	bF = g
	bG = t
	bH = f
	bI = 0
	bJ = fW
	bK = fV
	bL = f5
	bM = aG
	bN = d
	bO = n
	goto av
b0:
	f5 = f4
	goto aE
o:
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eG + 1
b1:
	aZ = l
	a0 = w
	at = b
	a1 = h
	bk = i
	a2 = c
	a3 = c
	a4 = k
	a5 = j
	a6 = x
	a7 = A
	a8 = D
	goto s
bU:
	eC = m.T0[bx].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if eC != 0 {
		g = eC
		bc = E
		goto bW
	}
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto o
	}
	ie = m.G23
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn4106(m, eD, ig)
	a = m.M
	if ih != 0 {
		goto b2
	}
	cr = 0
	Q = h
	R = D
	S = A
	T = f
	U = i
	V = cr
	W = 553
	X = cr
	Y = cr
	Z = c
	aa = l
	ab = w
	ac = x
	ad = k
	ae = j
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(cp))) = eB + 1
	cq = cp
	goto az
bV:
	if ey <= E {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(f+16+E<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eA {
		cq = co
		goto az
	}
	cp = co
	eB = eA
	goto ay
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bX:
	il = m.Env.PyObject_GetAttr(m, g, eJ)
	a = m.M
	t = il
	goto bY
bZ:
	if A == 0 {
		goto V
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eN {
		goto V
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	if eO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	im = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[67])))
	in = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if eQ == 0 {
		goto b3
	}
	io = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, g, eP)
	a = m.M
	n = io
b4:
	if n != 0 {
		goto b5
	}
	eR = 0
	gb = eL
	gc = 555
	gd = eR
	ge = eR
	gf = w
	gg = x
	goto aA
b3:
	ip = m.Env.PyObject_GetAttr(m, g, eP)
	a = m.M
	n = ip
	goto b4
b5:
	if x == 0 {
		goto W
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eU {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eU + 1
b6:
	iq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ir = m.G21
	if iq == ir {
		goto b7
	}
	by = -2147483647
	az = h
	O = 0
	bz = b + 68
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	eZ = 0
	d = Fn4046(m, az, bz, by, eZ)
	a = m.M
	if O == eZ {
		goto Y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e0 {
		goto Y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e1
	if e1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aG:
	bf = 0
	if d != 0 {
		goto b8
	}
	e4 = 0
	f6 = e4
	f7 = 556
	f8 = bf
	f9 = e4
	ga = w
	goto aB
b7:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eV + 1
b9:
	eW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eW {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW + 1
ca:
	cs = 2
	ct = b + 64
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eX {
		by = cs
		az = bd
		O = be
		bz = ct
		goto X
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	if eY != 0 {
		by = cs
		az = bd
		O = be
		bz = ct
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	by = cs
	az = bd
	O = be
	bz = ct
	goto X
b8:
	if w == 0 {
		goto Z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e6
	if e6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	is = m.G9
	if d == is {
		goto aH
	}
	it = m.G10
	if d == it {
		goto aH
	}
	iu = m.G5
	if d != iu {
		goto cb
	}
aH:
	iv = m.G9
	e9 = base.B2i32(d == iv)
cc:
	if e9 == 0 {
		D = g
		A = t
		w = d
		x = n
		E = bc
		goto n
	}
	fa = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[68])))
	cu = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[69])))
	ix = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, iw, cu, ix)
	a = m.M
	if bg == 0 {
		goto cd
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fb {
		J = bg
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fb + 1
	J = bg
aI:
	iB = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[70])))
	iC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if ff == 0 {
		goto ce
	}
	iD = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, J, fe)
	a = m.M
	aA = iD
cf:
	bA = 558
	if aA == 0 {
		bC = J
		bD = bA
		bE = bf
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto aJ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	o = Fn4170(m, n, aA)
	a = m.M
	if o != 0 {
		goto cg
	}
	cF = 0
	cG = bA
	cH = bf
	cI = aA
	goto T
cb:
	e7 = 0
	e8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if e7 <= e8 {
		e9 = e8
		goto cc
	}
	bC = e7
	bD = 557
	bE = 0
	goto p
cd:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto ch
	}
	iy = m.G16
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, fc, iz)
	a = m.M
	if iA == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	fd = Fn4059(m, cu)
	a = m.M
	if fd == 0 {
		goto aC
	}
	J = fd
	goto aI
ce:
	iE = m.Env.PyObject_GetAttr(m, J, fe)
	a = m.M
	aA = iE
	goto cf
cg:
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		goto aK
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fj
	if fj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	iF = m.G9
	if o == iF {
		goto aL
	}
	iG = m.G10
	if o == iG {
		goto aL
	}
	iH = m.G5
	if o != iH {
		goto ci
	}
aL:
	iI = m.G9
	fm = base.B2i32(o == iI)
cj:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if fm == 0 {
		goto ck
	}
	if 1073741823 < aB {
		goto aM
	}
	fn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fn
	if fn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	fo = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[68])))
	cv = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[71])))
	iK = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cv, iK)
	a = m.M
	if bh == 0 {
		goto cl
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fp {
		p = bh
		goto a
	}
	fq = fp + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fq
	aC = bh
	aL = fq
cm:
	if 1073741823 < aL {
		p = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aL + 1
	if aL == 1073741823 {
		p = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aL
	if aL != 0 {
		p = aC
		goto a
	}
	cx = aC
cn:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	p = cx
a:
	fs = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[68])))
	cy = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[69])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cy, iQ)
	a = m.M
	if bi == 0 {
		goto co
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ft {
		K = bi
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ft + 1
	K = bi
aN:
	iU = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[72])))
	iV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if fx == 0 {
		goto cp
	}
	iW = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, K, fw)
	a = m.M
	aD = iW
cq:
	aM = 559
	if aD != 0 {
		goto cr
	}
	fy = 0
	aO = g
	aP = d
	P = p
	aQ = f
	aR = fy
	aS = aM
	aT = fy
	aU = K
	aV = l
	aW = t
	aX = n
	goto f
ci:
	fk = 0
	fl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fk <= fl {
		fm = fl
		goto cj
	}
	cF = o
	cG = bA
	cH = 0
	cI = fk
	goto T
aO:
	bC = 0
	bD = bA
	bE = bf
	goto p
ck:
	if 1073741823 < aB {
		p = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
	if aB == 1073741823 {
		p = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		p = o
		goto a
	}
	cx = o
	goto cn
cl:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto cs
	}
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, fr, iM)
	a = m.M
	if iN == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	cw = Fn4059(m, cv)
	a = m.M
	if cw == 0 {
		goto aO
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cw)))
	aC = cw
	aL = iO
	goto cm
co:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto ct
	}
	iR = m.G16
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, fu, iS)
	a = m.M
	if iT == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fv = Fn4059(m, cy)
	a = m.M
	if fv == 0 {
		goto aD
	}
	K = fv
	goto aN
cp:
	iX = m.Env.PyObject_GetAttr(m, K, fw)
	a = m.M
	aD = iX
	goto cq
cr:
	fz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aP:
	q = Fn4170(m, n, aD)
	a = m.M
	if q == 0 {
		fB = 0
		aO = g
		aP = d
		P = p
		aQ = f
		aR = fB
		aS = aM
		aT = aD
		aU = fB
		aV = l
		aW = t
		aX = n
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aQ:
	iY = m.G9
	if q == iY {
		goto aR
	}
	iZ = m.G10
	if q == iZ {
		goto aR
	}
	i0 = m.G5
	if q != i0 {
		goto cu
	}
aR:
	i1 = m.G9
	fG = base.B2i32(q == i1)
cv:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if fG == 0 {
		goto cw
	}
	if 1073741823 < aE {
		goto aS
	}
	fH = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fH
	if fH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	fI = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[68])))
	cz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[73])))
	i3 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, i2, cz, i3)
	a = m.M
	if bj == 0 {
		goto cx
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		y = bj
		goto b
	}
	fK = fJ + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fK
	aN = fK
	aF = bj
cy:
	if 1073741823 < aN {
		y = aF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aN + 1
	if aN == 1073741823 {
		y = aF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aN
	if aN != 0 {
		y = aF
		goto b
	}
	cB = aF
cz:
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	y = cB
b:
	aG = Fn4132(m, p, y)
	a = m.M
	if aG != 0 {
		goto cA
	}
	fM = 0
	aO = g
	aP = d
	P = p
	aQ = f
	aR = y
	aS = aM
	aT = fM
	aU = fM
	aV = l
	aW = t
	aX = n
	goto f
cu:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fE <= fF {
		fG = fF
		goto cv
	}
	aO = g
	aP = d
	P = p
	aQ = f
	aR = fE
	aS = aM
	aT = 0
	aU = q
	aV = l
	aW = t
	aX = n
	goto f
cw:
	if 1073741823 < aE {
		y = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
	if aE == 1073741823 {
		y = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		y = q
		goto b
	}
	cB = q
	goto cz
cx:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto cB
	}
	i4 = m.G16
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, fL, i5)
	a = m.M
	if i6 == 0 {
		cD = aM
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	cA = Fn4059(m, cz)
	a = m.M
	if cA == 0 {
		cD = aM
		goto U
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cA)))
	aN = i7
	aF = cA
	goto cy
cA:
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		goto aT
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	fP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fP {
		goto aU
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if l == 0 {
		goto aa
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	i8 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[74])))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if fU == 0 {
		goto cC
	}
	ja = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, d, fT)
	a = m.M
	aH = ja
cD:
	fV = 0
	fW = 560
	if aH != 0 {
		goto cE
	}
	f5 = 0
	goto aE
cC:
	jb = m.Env.PyObject_GetAttr(m, d, fT)
	a = m.M
	aH = jb
	goto cD
cE:
	cC = Fn4133(m, aG, aH)
	a = m.M
	if cC == 0 {
		f4 = aH
		goto aV
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fX {
		goto aW
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fY
	if fY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aW:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B != 0 {
		goto cF
	}
	bF = g
	bG = t
	bH = f
	bI = cC
	bJ = fW
	bK = fV
	bL = 0
	bM = aG
	bN = d
	bO = n
	goto av
aV:
	goto b0
cF:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = d
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f0 <= bB {
		goto aX
	}
	if bB <= f0>>1 {
		goto aX
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f1 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = f1 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB + 1
	jc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jc+bB<<2))) = B
aY:
	f2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f2 {
		D = g
		A = t
		l = aG
		w = d
		x = n
		E = bc
		goto n
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f3
	if f3 != 0 {
		D = g
		A = t
		l = aG
		w = d
		x = n
		E = bc
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	D = g
	A = t
	l = aG
	w = d
	x = n
	E = bc
	goto n
aX:
	jd = m.Env.PyList_Append(m, c, B)
	a = m.M
	if jd == -1 {
		f4 = B
		goto aV
	}
	goto aY
	goto aY
}
func Fn4513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, fW, b, b3, b4, bn, bo, b5, bp, b6, bq, b7, fX, b8, fY, b9 int32
	var aJ, ca, aK, fZ, br, f0, aL, cb, bs, bt, cc, bu, cd, aM, ce, aw int32
	var f1, cf, cg, f2, f3, f4, X, bv, bw, bx, f5, ch, f6, ci, f7, f8 int32
	var f, f9, cj, ga, ck, gb, gc, c, by, gd, Y, ax, cl, h, cm, cn int32
	var co, bz, ge, cp, cq, F, gf, cr, cs, gg, gh, ct, e, cu, gi, cv int32
	var cw, G, cx, cy, cz, aN, gj, H, cA, gk, aO, aP, cB, cC, cD, cE int32
	var ay, Z, cF, cG, bA, g, cH, cI, cJ, cK, cL, cM, cN, aQ, aR, gl int32
	var bB, I, gm, cO, bC, cP, bD, cQ, gn, J, i, j, gp, A, k, cR int32
	var gq, gr, az, aA, cS, cT, bE, bF, cU, cV, K, aS, B, aT, cW, d int32
	var cX, cY, cZ, c0, c1, c2, gs, gt, gu, gv, c3, c4, c5, c6, c7, c8 int32
	var bG, gw, c9, aB, gx, s, da, db, aU, gy, dc, dd, L, gz, de, df int32
	var gA, gB, gC, gD, gE, dg, dh, l, gF, di, dj, N, dk, dl, dm, aV int32
	var gG, O, dn, gH, aW, bH, do, dp, dq, dr, aC, aa, ds, dt, bI, t int32
	var du, dv, dw, dx, dy, dz, dA, aX, gI, bJ, P, gJ, dB, bK, dC, bL int32
	var dD, gK, Q, R, S, bM, dE, gL, gM, ab, ac, dF, dG, bN, bO, dH int32
	var dI, C, T, aY, aZ, dJ, aD, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, gN, gO, a0, dZ, d0, d1, d2, d3, ad, bP int32
	var bQ, aE, u, d4, d5, d6, d7, gP, gQ, gR, gS, gT, bR, d8, d9, gU int32
	var a1, a2, gV, gW, bS, ea, eb, ec, gX, gY, aF, aG, ed, ee, bT, bU int32
	var ef, eg, U, D, a3, a4, eh, a5, ei, ej, ek, el, bV, em, en, bW int32
	var gZ, g0, p, q, a6, a7, eo, ep, bX, g1, g2, bY, eq, er, ae, af int32
	var es, E, et, eu, ev, ew, ex, ey, g3, ez, g4, eA, g5, g6, g7, eB int32
	var g8, g9, ha, hb, ag, eC, eD, eE, eF, bZ, a8, eG, n, o, ah, v int32
	var eH, eI, eJ, a9, eK, eL, eM, ai, aj, ak, al, hc, eN, hd, he, hf int32
	var eO, hg, hh, hi, hj, r, eP, eQ, eR, eS, hk, hl, hm, hn, ho, b0 int32
	var eT, eU, hp, b1, eV, ba, eW, eX, eY, eZ, aH, e0, e1, w, x, y int32
	var z, bb, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bc int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, V, W, fp, fq, fr, fs int32
	var b2, am, an, ao, ap, aq, bd, ft, fu, be, fv, fw, fx, ar, as, at int32
	var au, av, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bf, fI, fJ, bg int32
	var fK, fL, bh, fM, fN, fO, bi, hq, hr, hs, bj, fP, fQ, bk, fR, fS int32
	var bl, fT, fU, fV, aI int32
	var ht, hu int64
	_, _, _, _ = f1, f4, gE, hs
	bm = 0
	fW = m.G0
	b = fW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	b3 = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hu
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bm {
		goto ab
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto k
	}
	if bn == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 35763
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 21920
	f1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aQ
	}
	cf = aw + 5130
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	if l2 < 2 {
		goto aS
	}
	cg = 3
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	f2 = m.G12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, aw+104287, b)
	a = m.M
i:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bk == 0 {
		goto l
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fR {
		goto l
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fS
	if fS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bl == 0 {
		goto m
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fT {
		goto m
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fU
	if fU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	fV = m.G1
	Fn4346(m, fV+35756, 229, fV+2225)
	a = m.M
	aI = 0
j:
	m.G0 = b + 128
	return aI
k:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj == 0 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fP {
		goto i
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fQ
	if fQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi + 35763
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi + 21920
	hq = m.G12
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, bi+104287, b+48)
	a = m.M
	goto k
d:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	f5 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[77])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if ci == bx {
		goto aU
	}
	f7 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, bw, ch)
	a = m.M
	f = f7
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f != 0 {
		goto aW
	}
	fs = 235
aX:
	b2 = 0
	am = 0
	an = b2
	ao = b2
	ap = fs
	aq = b2
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bd == 0 {
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ft {
		goto n
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fu
	if fu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be == 0 {
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fv {
		goto o
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fw
	if fw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
o:
	fx = m.G1
	Fn4346(m, fx+35756, ap, fx+2225)
	a = m.M
	ar = 0
	as = am
	at = an
	au = ao
	av = aq
ag:
	if f == 0 {
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fy {
		goto p
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fz
	if fz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if at == 0 {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
q:
	if av == 0 {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if as == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fE {
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fF
	if fF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	if au == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bf == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bg == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh == 0 {
		aI = ar
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fM {
		aI = ar
		goto j
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fN
	if fN != 0 {
		aI = ar
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aI = ar
	goto j
ab:
	switch l2 + -2 {
	case 0:
		bs = bm
		goto ah
	case 1:
		goto aY
	default:
		goto aP
	}
ac:
	fX = m.G1
	b8 = 0
	fY = Fn4490(m, l3, l1+l2<<2, b+80, b+104, l2, bn, fX+35763, b8)
	a = m.M
	if fY < b8 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b9 != 0 {
		aK = b9
		goto aZ
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ca {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ca + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = aJ
aZ:
	if 1 < uint32(l2) {
		X = aK
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if fZ == 0 {
		fO = l2
		goto af
	}
	br = l2 + 1
	if br == 2 {
		X = aK
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b+104+br<<2)))
	if f0 == 0 {
		fO = br
		goto af
	}
	X = aK
	goto d
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	goto ac
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b6 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	goto ad
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b5 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	goto ae
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cc {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cc + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	if bs != 0 {
		X = bs
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ce {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ce + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	X = aM
	goto d
aY:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cb + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	bs = aL
	goto ah
aQ:
	cf = aw + 5883
	goto aR
aS:
	cg = 2
	goto aT
aU:
	f8 = m.Env.PyObject_GetAttr(m, bw, ch)
	a = m.M
	f = f8
	goto aV
aW:
	f9 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[78])))
	ga = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if ck == 0 {
		goto a8
	}
	gb = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, bv, cj)
	a = m.M
	c = gb
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto ba
	}
	fs = 236
	goto aX
a8:
	gc = m.Env.PyObject_GetAttr(m, bv, cj)
	a = m.M
	c = gc
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	gd = m.G36
	Y = Fn4371(m, gd, b+84, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	ax = 237
	if Y == 0 {
		cl = 0
		am = by
		an = c
		ao = cl
		ap = ax
		aq = cl
		goto e
	}
	h = m.Env.PyMemoryView_FromObject(m, Y)
	a = m.M
	if h != 0 {
		goto bb
	}
	cm = 0
	ae = cm
	af = cm
f:
	es = 0
	w = ae
	x = af
	y = es
	z = es
g:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bb == 0 {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e2 {
		goto w
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e3
	if e3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
w:
	if w == 0 {
		am = x
		an = c
		ao = y
		ap = ax
		aq = z
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e4 {
		am = x
		an = c
		ao = y
		ap = ax
		aq = z
		goto e
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e5
	if e5 != 0 {
		am = x
		an = c
		ao = y
		ap = ax
		aq = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	am = x
	an = c
	ao = y
	ap = ax
	aq = z
	goto e
b:
	fp = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < fq {
		ar = fp
		as = V
		at = c
		au = W
		av = g
		goto ag
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq + 1
	ar = fr
	as = V
	at = c
	au = W
	av = g
	goto ag
ai:
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	V = fm
	W = fn
	goto b
bc:
	if ai == 0 {
		goto x
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e6 {
		goto x
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e7
	if e7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e8
	if aj == e8 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fb
	if ak == fb {
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fc {
		goto z
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fd
	if fd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	fe = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = J
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ff
	if bc == ff {
		goto A
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fg {
		goto A
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fh
	if fh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fi {
		goto B
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fj
	if fj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		V = n
		W = o
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		V = n
		W = o
		goto b
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fl
	if fl != 0 {
		V = n
		W = o
		goto b
	}
	fm = n
	fn = o
	fo = i
	goto ai
c:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eH
	if v == eH {
		goto C
	}
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		goto C
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ
	if eJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a9 == 0 {
		goto D
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eK {
		goto D
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eL
	if eL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	eM = m.G1
	Fn4346(m, eM+35756, ah, eM+2225)
	a = m.M
	Fn4347(m, aR, b+116, b+120, b+124)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if al == 0 {
		goto E
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(hc)+64))
	if eN != 0 {
		goto bd
	}
	hd = m.Env.PyObject_Call(m, e, al, int32(0))
	a = m.M
	r = hd
aj:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		goto ak
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	eR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eR {
		goto al
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eS
	if eS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	if r == 0 {
		goto E
	}
	hk = m.G9
	if r == hk {
		goto am
	}
	hl = m.G10
	if r == hl {
		goto am
	}
	hm = m.G5
	if r != hm {
		goto be
	}
am:
	hn = m.G9
	b0 = base.B2i32(r == hn)
bf:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto an
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	if b0 < 0 {
		goto E
	}
	if b0 != 0 {
		goto bc
	}
	hp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4391(m, hp, ai, aj, ak)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b1
E:
	eV = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = J
	if ba == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	aH = 0
	if i == aH {
		w = aH
		x = n
		y = o
		z = g
		goto g
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e0 {
		w = aH
		x = n
		y = o
		z = g
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e1
	if e1 != 0 {
		w = aH
		x = n
		y = o
		z = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = aH
	x = n
	y = o
	z = g
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eG
	n = d
	o = eG
	ah = bZ
	v = a8
	goto c
h:
	if j == 0 {
		goto I
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto I
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if J == 0 {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto K
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	g3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[79])))
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(g4)+64))
	if eA != 0 {
		goto bg
	}
	g5 = m.Env.PyObject_Call(m, e, ez, int32(0))
	a = m.M
	ag = g5
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto ap
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	if ag != 0 {
		goto bh
	}
	w = 0
	x = d
	y = E
	z = g
	goto g
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		goto aq
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = co
	if co != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	ge = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[80])))
	F = m.Env.X_PyType_Lookup(m, cp, cq)
	a = m.M
	if F == bz {
		goto bi
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gf)+136))
	if cr != 0 {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cs {
		e = F
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cs + 1
	e = F
ar:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
	gi = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[81])))
	G = m.Env.X_PyType_Lookup(m, cv, cw)
	a = m.M
	if G == cu {
		goto bk
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+136))
	if cy != 0 {
		goto bl
	}
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cz {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cz + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = G
	cA = cx
bn:
	gk = m.G21
	if cA == gk {
		goto bo
	}
	ay = H
	Z = 0
	cF = b + 84
	cG = -2147483648
bp:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	g = Fn4371(m, ay, cF, cG, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if Z == bA {
		goto L
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cJ {
		goto as
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cK
	if cK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
as:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cL
	if g == cL {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto at
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	aQ = b + 84
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	bB = gl
bq:
	I = *(*int32)(unsafe.Add(a, uint32(bB)))
	if I == 0 {
		goto br
	}
	gm = m.G5
	if I != gm {
		goto bs
	}
br:
	cO = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if cO != 0 {
		bB = cO
		goto bq
	}
	bC = 0
	J = bC
	i = bC
	j = bC
bt:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	A = 0
	k = gp
N:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cR + 1
bu:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gr = m.G21
	if gq == gr {
		goto bv
	}
	K = f
	aS = -2147483647
	B = 0
	aT = aQ
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cW = 0
	d = Fn4371(m, K, aT, aS, cW)
	a = m.M
	if B == cW {
		goto P
	}
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cX {
		goto P
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	cZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
au:
	if d == 0 {
		goto bw
	}
	if A == 0 {
		goto Q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c1 {
		goto Q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c2
	if c2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	gs = m.G9
	if d == gs {
		goto av
	}
	gt = m.G10
	if d == gt {
		goto av
	}
	gu = m.G5
	if d != gu {
		goto bx
	}
av:
	gv = m.G9
	c5 = base.B2i32(d == gv)
by:
	if c5 == 0 {
		goto bz
	}
	c6 = Fn4503(m, d, X)
	a = m.M
	if 0 <= c6 {
		goto bA
	}
	bZ = 242
	a8 = k
	goto H
bj:
	ct = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, F, h, cp)
	a = m.M
	if ct != 0 {
		e = ct
		goto ar
	}
	ae = h
	af = 0
	goto f
bi:
	gg = m.G4
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	m.Env.PyErr_SetObject(m, gh, cq)
	a = m.M
	ae = h
	af = bz
	goto f
M:
	bY = 0
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eq {
		ae = h
		af = bY
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	if er != 0 {
		ae = h
		af = bY
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = h
	af = bY
	goto f
bk:
	g1 = m.G4
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	m.Env.PyErr_SetObject(m, g2, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto M
bl:
	aN = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, G, h, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	if aN == 0 {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	H = aN
	cA = gj
	goto bn
bo:
	aO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cB {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cB + 1
bB:
	cC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cC {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cC + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		goto aw
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cE
	if cE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	ay = aP
	Z = aO
	cF = b + 80
	cG = 1
	goto bp
bs:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cP + 1
bD:
	bD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cQ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cQ + 1
bE:
	gn = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	i = gn
	j = bD
	goto bt
bF:
	Fn4328(m, ad)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn4328(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bX
	Fn4328(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	Fn4348(m, aX, S, Q, R)
	a = m.M
	E = t
	goto h
a:
	a6 = 243
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a7 == 0 {
		n = d
		o = p
		ah = a6
		v = q
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eo {
		n = d
		o = p
		ah = a6
		v = q
		goto c
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ep
	if ep != 0 {
		n = d
		o = p
		ah = a6
		v = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	n = d
	o = p
	ah = a6
	v = q
	goto c
bG:
	gZ = m.G4
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetObject(m, g0, dd)
	a = m.M
	p = aU
	q = k
	goto a
bz:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	E = bW
	goto h
bv:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cS {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS + 1
bH:
	cT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cT {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cT + 1
bI:
	bE = 2
	bF = b + 80
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		K = az
		aS = bE
		B = aA
		aT = bF
		goto O
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		K = az
		aS = bE
		B = aA
		aT = bF
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = az
	aS = bE
	B = aA
	aT = bF
	goto O
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	n = A
	o = c4
	ah = 239
	v = k
	goto c
bx:
	c3 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c3 {
		c5 = c3
		goto by
	}
	bZ = 240
	a8 = k
	goto H
bA:
	if c6 == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(c8)+56))
	if bG == c7 {
		goto ax
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if gw == 0 {
		goto ax
	}
	c9 = m.G5
	aB = m.Env.PySlice_New(m, c9, d, c9)
	a = m.M
	if aB == 0 {
		goto ay
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	s = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, g, aB)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < da {
		goto az
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = db
	if db != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	aU = 0
	if s == aU {
		p = aU
		q = k
		goto a
	}
	gy = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[80])))
	L = m.Env.X_PyType_Lookup(m, dc, dd)
	a = m.M
	if L == 0 {
		goto bG
	}
	gz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gz)+136))
	if de != 0 {
		goto bK
	}
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < df {
		l = L
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = df + 1
	l = L
aA:
	gF = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[81])))
	N = m.Env.X_PyType_Lookup(m, di, dj)
	a = m.M
	if N == 0 {
		goto bL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+136))
	if dl != 0 {
		goto bM
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dm + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	O = N
	dn = dk
bO:
	gH = m.G21
	if dn == gH {
		goto bP
	}
	aC = O
	aa = 0
	ds = aQ
	dt = -2147483648
bQ:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	t = Fn4371(m, aC, ds, dt, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if aa == bI {
		goto R
	}
	du = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < du {
		goto R
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
R:
	dw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dw {
		goto aB
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dx
	if dx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	if t == dy {
		goto S
	}
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		goto aC
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bJ = gI
bR:
	P = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if P == 0 {
		goto bS
	}
	gJ = m.G5
	if P != gJ {
		goto bT
	}
bS:
	dB = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if dB != 0 {
		bJ = dB
		goto bR
	}
	bK = 0
	Q = bK
	R = bK
	S = bK
bU:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G21
	if gL == gM {
		goto bW
	}
	C = bM
	T = c
	aY = aQ
	aZ = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	dJ = 0
	aD = Fn4371(m, T, aY, aZ, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	if C == dJ {
		goto U
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		goto U
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	if dL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dM {
		goto aD
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dN
	if dN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dO
	if aD == dO {
		goto bX
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dP {
		goto aE
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dQ
	if dQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aE:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dR
	if S == dR {
		goto V
	}
	dS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dS {
		goto V
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dT
	if dT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	if Q == 0 {
		goto W
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dU {
		goto W
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dV
	if dV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	if R == 0 {
		goto X
	}
	dW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dW {
		goto X
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dX
	if dX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	dY = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[79])))
	a0 = Fn4363(m, l, gO, dY)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dZ {
		goto aF
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d0
	if d0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aF:
	if a0 == 0 {
		p = t
		q = dY
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d1 {
		E = t
		goto h
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d2
	if d2 != 0 {
		E = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	E = t
	goto h
bJ:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ec {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ec + 1
bY:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gY = m.G21
	if gX == gY {
		goto bZ
	}
	U = c
	D = 0
	a3 = -2147483647
	a4 = aQ
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	eh = 0
	a5 = Fn4371(m, U, a4, a3, eh)
	a = m.M
	if D == eh {
		goto Z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ei {
		goto Z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ej
	if ej != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto aG
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	if a5 != 0 {
		goto b0
	}
	bZ = 247
	a8 = 0
	goto H
bK:
	dh = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, L, s, dc)
	a = m.M
	if dh == 0 {
		p = aU
		q = k
		goto a
	}
	l = dh
	goto aA
ay:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg
	p = dg
	q = k
	goto a
ax:
	gA = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = m.G1
	gC = m.G12
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+61493, b+32)
	a = m.M
	goto ay
S:
	bS = 0
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	if ea <= 1073741823 {
		goto b1
	}
	p = 0
	q = bS
	goto a
bL:
	gV = m.G4
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	m.Env.PyErr_SetObject(m, gW, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto S
bM:
	aV = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, N, s, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	if aV == 0 {
		goto S
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	O = aV
	dn = gG
	goto bO
bP:
	aW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < do {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = do + 1
b2:
	dp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dp {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dp + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	dq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dq {
		goto aH
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dr
	if dr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	aC = aW
	aa = bH
	ds = b + 80
	dt = 1
	goto bQ
bT:
	dC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dC + 1
b4:
	bL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dD {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dD + 1
b5:
	gK = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	R = gK
	S = bL
	goto bU
bW:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF + 1
b6:
	dG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dG {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dG + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	bN = 2
	bO = b + 80
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		C = ab
		T = ac
		aY = bO
		aZ = bN
		goto T
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	if dI != 0 {
		C = ab
		T = ac
		aY = bO
		aZ = bN
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = ab
	T = ac
	aY = bO
	aZ = bN
	goto T
bX:
	d3 = m.G1
	Fn4346(m, d3+35756, 244, d3+2225)
	a = m.M
	Fn4347(m, aX, b+120, b+124, b+116)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	aE = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if aE == 0 {
		a2 = ad
		goto aa
	}
	u = Fn4363(m, l, aE, 0)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		goto aI
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d5
	if d5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto aJ
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aJ:
	if u == 0 {
		a2 = ad
		goto aa
	}
	gP = m.G9
	if u == gP {
		goto aK
	}
	gQ = m.G10
	if u == gQ {
		goto aK
	}
	gR = m.G5
	if u != gR {
		goto b8
	}
aK:
	gS = m.G9
	bR = base.B2i32(u == gS)
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d8 {
		goto aL
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d9
	if d9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aL:
	if bR < 0 {
		a2 = ad
		goto aa
	}
	if bR != 0 {
		goto bF
	}
	gU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4391(m, gU, ad, bP, bQ)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = a1
aa:
	Fn4348(m, aX, S, Q, R)
	a = m.M
	p = t
	q = a2
	goto a
b8:
	gT = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bR = gT
	goto b9
b1:
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eb
	if eb != 0 {
		p = 0
		q = bS
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = 0
	q = bS
	goto a
bZ:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ed {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed + 1
ca:
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee + 1
cb:
	bT = 2
	bU = b + 80
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		U = aF
		D = aG
		a3 = bT
		a4 = bU
		goto Y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		U = aF
		D = aG
		a3 = bT
		a4 = bU
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = aF
	D = aG
	a3 = bT
	a4 = bU
	goto Y
b0:
	bV = 0
	em = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < em {
		A = d
		k = bV
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = en
	if en != 0 {
		A = d
		k = bV
		goto N
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	A = d
	k = bV
	goto N
bg:
	g6 = m.G1
	g7 = m.Env.Py_EnterRecursiveCall(m, g6+11065)
	a = m.M
	if g7 != 0 {
		goto aM
	}
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, e, ez, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eB != 0 {
		ag = eB
		goto ao
	}
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 != 0 {
		goto aM
	}
	g9 = m.G1
	ha = m.G19
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+43629)
	a = m.M
aM:
	ag = 0
	goto ao
bh:
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		V = d
		W = E
		goto b
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		V = d
		W = E
		goto b
	}
	fm = d
	fn = E
	fo = ag
	goto ai
bd:
	he = m.G1
	hf = m.Env.Py_EnterRecursiveCall(m, he+11065)
	a = m.M
	if hf != 0 {
		goto aN
	}
	eO = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, e, al, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eO != 0 {
		r = eO
		goto aj
	}
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg != 0 {
		goto aN
	}
	hh = m.G1
	hi = m.G19
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	m.Env.PyErr_SetString(m, hj, hh+43629)
	a = m.M
aN:
	r = 0
	goto aj
be:
	ho = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	b0 = ho
	goto bf
}
func Fn4940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, f6, b, bH, f7, aW, f8, ad, bI, bJ, f9, ga, gb, bK, aX, o int32
	var gc, gd, ge, gf, bL, bM, bN, bO, bP, bQ, gg, aY, gh, ae, bR, bS int32
	var gi, gj, gk, bT, aZ, N, bU, gl, gm, bV, bW, bX, bY, gn, a0, gp int32
	var af, bZ, b0, gq, gr, gs, b1, a1, O, gt, gu, b2, b3, b4, b5, b6 int32
	var b7, b8, p, gv, a2, D, gw, b9, a3, ca, a4, cb, gx, w, f, g int32
	var cc, gy, a5, gz, ag, cd, ce, gA, gB, gC, cf, a6, x, cg, gD, a7 int32
	var gE, ah, ch, ci, gF, gG, gH, cj, a8, ck, ai, cl, gI, a9, gJ, aj int32
	var cm, cn, gK, gL, gM, co, P, gN, gO, aA, ba, cp, cq, cr, cs, ak int32
	var ct, cu, Q, t, cv, cw, cx, cy, cz, cA, cB, cC, y, gP, cD, cE int32
	var E, gQ, cF, cG, cH, h, gR, cI, cJ, F, cK, cL, cM, aB, gS, G int32
	var cN, gT, aC, bb, cO, cP, cQ, cR, al, R, cS, cT, cU, c, cV, cW int32
	var cX, cY, cZ, c0, c1, am, gU, bc, H, gV, c2, bd, c3, be, c4, gW int32
	var aD, j, k, c5, c6, gX, bf, gY, an, c7, c8, gZ, g0, g1, c9, bg int32
	var da, I, db, g2, bh, g3, ao, dc, dd, g4, g5, g6, de, g7, g8, df int32
	var dg, g9, ha, S, dh, hb, hc, ap, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, hd, bi, he, aq, ds, dt, hf, hg, hh, bj, du, J, dv, hi int32
	var bk, hj, ar, dw, dx, hk, hl, hm, bl, as, hn, ho, l, dy, dz, dA int32
	var dB, dC, dD, dE, hp, dF, hq, dG, hr, hs, ht, hu, dH, hv, hw, hx int32
	var dI, dJ, K, dK, dL, dM, aE, bm, dN, dO, dP, dQ, dR, dS, hy, dT int32
	var hz, dU, hA, dV, dW, dX, hB, hC, dY, hD, hE, hF, hG, T, dZ, d0 int32
	var d1, d2, d3, aF, d4, d5, d6, d7, d8, d9, ea, eb, at, ec, ed, ee int32
	var U, ef, eg, eh, ei, ej, z, A, ek, el, em, en, eo, B, ep, V int32
	var W, X, Y, hH, eq, hI, hJ, hK, er, hL, hM, hN, hO, n, es, et int32
	var eu, ev, hP, hQ, hR, hS, hT, bn, ew, ex, hU, bo, ey, aG, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aH, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, d, aI int32
	var e4, e5, L, aJ, e6, e7, aK, e8, e9, C, bp, fa, Z, fb, aa, fc int32
	var q, e, fd, hV, bq, hW, au, fe, ff, hX, hY, hZ, fg, i, h0, h1 int32
	var h2, h3, fh, h4, fi, br, fj, bs, bt, fk, fl, bu, fm, h5, av, fn int32
	var bv, bw, fo, h6, fp, bx, ab, h7, h8, h9, aL, by, fq, bz, fr, ia int32
	var fs, bA, ft, ib, fu, aw, bB, ic, aM, fv, fw, id, ie, aN, fx, fy int32
	var fz, fA, fB, fC, aO, aP, fD, fE, fF, ig, fG, ih, fH, aQ, fI, fJ int32
	var fK, fL, ii, fM, ij, fN, ik, il, aR, fO, fP, fQ, aS, fR, fS, fT int32
	var fU, fV, fW, bC, bD, bE, ax, ay, az, fX, fY, r, s, aT, fZ, f0 int32
	var aU, f1, f2, f3, bF, bG, u, v, f4, f5, ac int32
	var im float64
	_ = ie
	aV = 0
	f6 = m.G0
	b = f6 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	bH = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[82])))
	aW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[83])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f7, aW, f8)
	a = m.M
	if ad == aV {
		goto aZ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bI + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	o = ad
a1:
	gc = m.G9
	if o == gc {
		goto Z
	}
	gd = m.G10
	if o == gd {
		goto Z
	}
	ge = m.G5
	if o != ge {
		goto a2
	}
Z:
	gf = m.G9
	bN = base.B2i32(o == gf)
a3:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto aa
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if bN == 0 {
		goto l
	}
	bQ = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[82])))
	aY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	gh = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gg, aY, gh)
	a = m.M
	if ae == 0 {
		goto a4
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	N = ae
a6:
	bU = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[85])))
	bV = m.Env.PyObject_HasAttrWithError(m, N, gm)
	a = m.M
	if bV != -1 {
		goto a7
	}
	ax = N
	ay = bU
	az = 897
ab:
	fX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fX {
		r = ay
		s = az
		goto b
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fY
	if fY != 0 {
		r = ay
		s = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	r = ay
	s = az
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == 0 {
		goto m
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fZ {
		goto m
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f0
	if f0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU == 0 {
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f1 {
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f2
	if f2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	f3 = m.G1
	Fn4766(m, f3+96443, s, f3+922)
	a = m.M
	bF = 0
	bG = r
a8:
	if bG == 0 {
		ac = bF
		goto e
	}
	u = bF
	v = bG
d:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		ac = u
		goto e
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f5
	if f5 != 0 {
		ac = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ac = u
e:
	m.G0 = b + 32
	return ac
aZ:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto ac
	}
	f9 = m.G16
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, bJ, ga)
	a = m.M
	if gb != 0 {
		goto a9
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	r = bK
	s = 896
	goto b
ac:
	aX = Fn4790(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	if aX != 0 {
		o = aX
		goto a1
	}
	r = 0
	s = 896
	goto b
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
ad:
	if bC == 0 {
		r = bD
		s = bE
		goto b
	}
	ax = bC
	ay = bD
	az = bE
	goto ab
a2:
	bL = 0
	bM = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bL <= bM {
		bN = bM
		goto a3
	}
	bC = o
	bD = bL
	bE = 896
	goto ad
ba:
	b8 = b + 4
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(p)+92))
	a2 = gv
bb:
	D = *(*int32)(unsafe.Add(a, uint32(a2)))
	if D == 0 {
		goto bc
	}
	gw = m.G5
	if D != gw {
		goto bd
	}
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if b9 != 0 {
		a2 = b9
		goto bb
	}
	a3 = 0
	w = a3
	f = a3
	g = a3
be:
	cc = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[82])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[86])))
	gz = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gy, a5, gz)
	a = m.M
	if ag == 0 {
		goto bf
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	x = ag
bh:
	cg = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[82])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[87])))
	gE = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gD, a7, gE)
	a = m.M
	if ah == 0 {
		goto bi
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ch {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = ah
bk:
	cl = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[82])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[88])))
	gJ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gI, a9, gJ)
	a = m.M
	if aj == 0 {
		goto bl
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cm {
		P = aj
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm + 1
	P = aj
ae:
	gN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gO = m.G21
	if gN == gO {
		goto bm
	}
	ak = x
	ct = b8
	cu = -2147483646
	Q = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	t = Fn4772(m, ak, ct, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if Q == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto ag
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if t == y {
		d = y
		goto a
	}
	gP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[89])))
	E = m.Env.X_PyType_Lookup(m, cD, cE)
	a = m.M
	if E == 0 {
		goto bo
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gQ)+136))
	if cF != 0 {
		goto bp
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		h = E
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cG + 1
	h = E
ai:
	gR = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[90])))
	F = m.Env.X_PyType_Lookup(m, cI, cJ)
	a = m.M
	if F == 0 {
		goto bq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+136))
	if cL != 0 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	G = F
	cN = cK
bt:
	gT = m.G21
	if cN == gT {
		goto bu
	}
	al = G
	R = 0
	cS = b8
	cT = -2147483648
bv:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	c = Fn4772(m, al, cS, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if R == cU {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ
	if c == cZ {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bc = gU
bw:
	H = *(*int32)(unsafe.Add(a, uint32(bc)))
	if H == 0 {
		goto bx
	}
	gV = m.G5
	if H != gV {
		goto by
	}
bx:
	c2 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if c2 != 0 {
		bc = c2
		goto bw
	}
	bd = 0
	aD = bd
	j = bd
	k = bd
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 + 1
bA:
	c6 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[82])))
	bf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[85])))
	gY = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bf, gY)
	a = m.M
	if an == 0 {
		goto bB
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c7 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	I = an
bD:
	db = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[82])))
	bh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[91])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bh, g3)
	a = m.M
	if ao == 0 {
		goto bE
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		S = ao
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc + 1
	S = ao
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	dh = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ap = m.Env.PyObject_VectorcallMethod(m, hc, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto am
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dk {
		goto an
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dl
	if dl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	if ap != 0 {
		goto bF
	}
	B = 902
c:
	ep = m.G1
	Fn4766(m, ep+96443, B, ep+922)
	a = m.M
	Fn4767(m, am, b+28, b+20, b+24)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if Y == 0 {
		goto r
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if eq != 0 {
		goto bG
	}
	hI = m.Env.PyObject_Call(m, h, Y, int32(0))
	a = m.M
	n = hI
ap:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto aq
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = et
	if et != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	if n == 0 {
		goto r
	}
	hP = m.G9
	if n == hP {
		goto as
	}
	hQ = m.G10
	if n == hQ {
		goto as
	}
	hR = m.G5
	if n != hR {
		goto bH
	}
as:
	hS = m.G9
	bn = base.B2i32(n == hS)
bI:
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ew {
		goto at
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ex
	if ex != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	if bn < 0 {
		goto r
	}
	if bn != 0 {
		goto bJ
	}
	hU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4843(m, hU, V, W, X)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
r:
	ey = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = aD
	if aG == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if k != 0 {
		goto bK
	}
	d = c
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aI == 0 {
		L = d
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e4 {
		L = d
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e5
	if e5 != 0 {
		L = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	L = d
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aJ == 0 {
		goto u
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e6 {
		goto u
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e7
	if e7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aK == 0 {
		goto v
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e8 {
		goto v
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e9
	if e9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	C = *(*int32)(unsafe.Add(a, uint32(p)+88))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if C != 0 {
		goto bL
	}
	fa = 0
	q = fa
	e = fa
w:
	fd = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[82])))
	bq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[94])))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hV, bq, hW)
	a = m.M
	if au == 0 {
		goto bM
	}
	fe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fe {
		i = au
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fe + 1
	i = au
au:
	if e == i {
		aM = 1
		goto x
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+84))
	if -1 < h1 {
		goto y
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if h2&64 == 0 {
		goto y
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(h3)+84))
	if -1 < fh {
		goto av
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if h4&64 == 0 {
		goto av
	}
	fi = 1
	if e == i {
		av = fi
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if br == 0 {
		goto bN
	}
	fj = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if 1 <= fj {
		goto bO
	}
	fn = 0
bP:
	aM = fn
x:
	fv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	if C == 0 {
		goto ax
	}
	id = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if id == q {
		goto ax
	}
	ie = m.Env.PyException_SetTraceback(m, C, q)
	a = m.M
ax:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = C
	if aN == 0 {
		goto z
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fx {
		goto z
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fy
	if fy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fz {
		goto A
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	if fA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto B
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fC
	if fC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	if aM != 0 {
		goto bQ
	}
	fO = aO
	fP = 901
bR:
	fQ = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = w
	if aS == 0 {
		goto C
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fR {
		goto C
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fS
	if fS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bC = fO
	bD = L
	bE = fP
	goto ad
l:
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		ac = b5
		goto e
	}
	b7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	ac = b7
	goto e
a4:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ay
	}
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, bS, gj)
	a = m.M
	if gk != 0 {
		goto bS
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bT
	r = bT
	s = 897
	goto b
ay:
	aZ = Fn4790(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	if aZ != 0 {
		N = aZ
		goto a6
	}
	r = 0
	s = 897
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
a7:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto az
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	if bV == 0 {
		goto l
	}
	bY = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[82])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[84])))
	gp = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gn, a0, gp)
	a = m.M
	if af == 0 {
		goto bT
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	O = af
bV:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[91])))
	b2 = m.Env.PyObject_HasAttrWithError(m, O, gu)
	a = m.M
	if b2 != -1 {
		goto bW
	}
	ax = O
	ay = bU
	az = 898
	goto ab
bT:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aA
	}
	gq = m.G16
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, b0, gr)
	a = m.M
	if gs != 0 {
		goto bX
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	r = b1
	s = 898
	goto b
aA:
	a1 = Fn4790(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	if a1 != 0 {
		O = a1
		goto bV
	}
	r = 0
	s = 898
	goto b
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bW:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto aB
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if b2 != 0 {
		goto ba
	}
	goto l
bd:
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ca + 1
bY:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cb {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cb + 1
bZ:
	gx = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	w = D
	f = a4
	g = gx
	goto be
bf:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto aC
	}
	gA = m.G16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, ce, gB)
	a = m.M
	if gC != 0 {
		goto b0
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	d = cf
	goto a
aC:
	a6 = Fn4790(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	if a6 != 0 {
		x = a6
		goto bh
	}
	d = 0
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bi:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aD
	}
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, ci, gG)
	a = m.M
	if gH != 0 {
		goto b1
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj
	L = cj
	goto f
aD:
	a8 = Fn4790(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	ck = 0
	if a8 == ck {
		L = ck
		goto f
	}
	ai = a8
	goto bk
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bl:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto aE
	}
	gK = m.G16
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cn, gL)
	a = m.M
	if gM != 0 {
		goto b2
	}
	d = 0
	goto a
aE:
	co = Fn4790(m, a9)
	a = m.M
	if co != 0 {
		P = co
		goto ae
	}
	d = 0
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bm:
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cp {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cp + 1
b3:
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cq + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto aF
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	ak = aA
	ct = b
	cu = 3
	Q = ba
	goto bn
aG:
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	B = en
	goto c
h:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ek
	if A == ek {
		B = z
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < el {
		B = z
		goto c
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = em
	if em != 0 {
		B = z
		goto c
	}
	en = z
	eo = A
	goto aG
aH:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ei
	A = ej
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if ef <= 1073741823 {
		goto b5
	}
	z = 902
	A = U
	goto h
bo:
	g9 = m.G4
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	m.Env.PyErr_SetObject(m, ha, cE)
	a = m.M
	d = y
	goto a
bp:
	cH = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, E, t, cD)
	a = m.M
	if cH == 0 {
		d = y
		goto a
	}
	h = cH
	goto ai
q:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		d = y
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		d = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = y
	goto a
bq:
	g7 = m.G4
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetObject(m, g8, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto q
br:
	aB = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, F, t, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	if aB == 0 {
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	G = aB
	cN = gS
	goto bt
bu:
	aC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cO {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cO + 1
b6:
	cP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cP {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cP + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto aI
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	al = aC
	R = bb
	cS = b
	cT = 1
	goto bv
by:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c3 + 1
b8:
	be = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c4 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c4 + 1
b9:
	gW = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	aD = H
	j = be
	k = gW
	goto bz
bB:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto aJ
	}
	gZ = m.G16
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, c8, g0)
	a = m.M
	if g1 != 0 {
		goto ca
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c9
	U = c9
	goto k
aJ:
	bg = Fn4790(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	da = 0
	if bg == da {
		U = da
		goto k
	}
	I = bg
	goto bD
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bE:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto aK
	}
	g4 = m.G16
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dd, g5)
	a = m.M
	if g6 != 0 {
		goto cb
	}
	U = I
	goto k
aK:
	de = Fn4790(m, bh)
	a = m.M
	if de != 0 {
		S = de
		goto al
	}
	U = I
	goto k
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
bF:
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto aL
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
cc:
	dr = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[82])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[85])))
	he = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hd, bi, he)
	a = m.M
	if aq == 0 {
		goto cd
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ds + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	J = aq
cf:
	dv = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[82])))
	bk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[91])))
	hj = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bk, hj)
	a = m.M
	if ar == 0 {
		goto cg
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	as = ar
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	l = m.Env.PyObject_VectorcallMethod(m, ho, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto aM
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto aN
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dC {
		goto aO
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dD
	if dD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	dE = 905
	if l == 0 {
		B = dE
		goto c
	}
	hp = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[92])))
	hq = m.G9
	if l == dF {
		K = hq
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hr = m.G28
	if dG != hr {
		goto cj
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	ht = m.G10
	hu = m.G9
	if hs&1 != 0 {
		goto ck
	}
	dH = ht
cl:
	K = dH
F:
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dK {
		goto aP
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dL
	if dL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aP:
	dM = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aD
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	if aE == bm {
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto G
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if k == 0 {
		goto I
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto I
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dS
	if dS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	hy = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[96])))
	hz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hz)+64))
	if dU != 0 {
		goto cm
	}
	hA = m.Env.PyObject_Call(m, h, dT, int32(0))
	a = m.M
	T = hA
aQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto aR
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	if T != 0 {
		goto cn
	}
	d = c
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if ec <= 1073741823 {
		goto co
	}
	z = 905
	A = at
	goto h
aS:
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	at = eb
	goto J
cd:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto aT
	}
	hf = m.G16
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, dt, hg)
	a = m.M
	if hh != 0 {
		goto cp
	}
	ea = b + 24
	eb = 0
	goto aS
aT:
	bj = Fn4790(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	du = 0
	if bj == du {
		at = du
		goto J
	}
	J = bj
	goto cf
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cg:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aU
	}
	hk = m.G16
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, dx, hl)
	a = m.M
	if hm != 0 {
		goto cq
	}
	ea = b + 28
	eb = J
	goto aS
aU:
	bl = Fn4790(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	if bl != 0 {
		as = bl
		goto ci
	}
	at = J
	goto J
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cm:
	hB = m.G1
	hC = m.Env.Py_EnterRecursiveCall(m, hB+11065)
	a = m.M
	if hC != 0 {
		goto aV
	}
	dY = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, h, dT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dY != 0 {
		T = dY
		goto aQ
	}
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD != 0 {
		goto aV
	}
	hE = m.G1
	hF = m.G19
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetString(m, hG, hE+43629)
	a = m.M
aV:
	T = 0
	goto aQ
cr:
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		B = dE
		goto c
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	dX = 905
	if dW == 0 {
		en = dX
		eo = l
		goto aG
	}
	B = dX
	goto c
cj:
	hv = m.G29
	if dG != hv {
		goto cs
	}
	im = *(*float64)(unsafe.Add(a, uint32(l)+8))
	hw = m.G10
	hx = m.G9
	if base.F64_eq(im, float64(0)) != 0 {
		goto ct
	}
	dI = hw
cu:
	K = dI
	goto F
ck:
	dH = hu
	goto cl
cs:
	dJ = m.Env.PyObject_RichCompare(m, l, dF, int32(2))
	a = m.M
	if dJ == 0 {
		goto cr
	}
	K = dJ
	goto F
ct:
	dI = hx
	goto cu
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d1 {
		goto aW
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d2
	if d2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = w
	if aF == 0 {
		goto K
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if f == 0 {
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if g == 0 {
		u = K
		v = c
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		u = K
		v = c
		goto d
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		u = K
		v = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = K
	v = c
	goto d
co:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	ee = 905
	if ed == 0 {
		ei = ee
		ej = at
		goto aH
	}
	z = ee
	A = at
	goto h
b5:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	eh = 902
	if eg != 0 {
		z = eh
		A = U
		goto h
	}
	ei = eh
	ej = U
	goto aH
bK:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e2 <= 1073741823 {
		goto cv
	}
	d = c
	goto a
bJ:
	if V == 0 {
		goto M
	}
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto M
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eF
	if W == eF {
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eG {
		goto N
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eH
	if eH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eI
	if X == eI {
		goto O
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eJ {
		goto O
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eK
	if eK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	eL = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aD
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eM
	if aH == eM {
		goto P
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eN {
		goto P
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eO
	if eO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eP {
		goto Q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eQ
	if eQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	if k == 0 {
		goto R
	}
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto R
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if f == 0 {
		goto S
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto S
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	if w == 0 {
		goto T
	}
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if g == 0 {
		goto U
	}
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eX {
		goto U
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eY
	if eY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < e0 {
		u = eZ
		v = c
		goto d
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0 + 1
	u = e1
	v = c
	goto d
bG:
	hJ = m.G1
	hK = m.Env.Py_EnterRecursiveCall(m, hJ+11065)
	a = m.M
	if hK != 0 {
		goto aX
	}
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, h, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er != 0 {
		n = er
		goto ap
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL != 0 {
		goto aX
	}
	hM = m.G1
	hN = m.G19
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+43629)
	a = m.M
aX:
	n = 0
	goto ap
bH:
	hT = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bn = hT
	goto bI
cv:
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		d = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = c
	goto a
bL:
	Z = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	fb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fb {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb + 1
cw:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	if aa == 0 {
		q = 0
		e = Z
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fc {
		q = aa
		e = Z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fc + 1
	q = aa
	e = Z
	goto w
bM:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cx
	}
	hX = m.G16
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, ff, hY)
	a = m.M
	if hZ == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fg = Fn4790(m, bq)
	a = m.M
	if fg != 0 {
		i = fg
		goto au
	}
cy:
	fO = q
	fP = 906
	goto bR
y:
	ic = m.Env.PyErr_GivenExceptionMatches(m, e, i)
	a = m.M
	aM = ic
	goto x
av:
	if fh&67108864 == 0 {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= bv {
		goto cz
	}
	bB = 0
aY:
	aM = bB
	goto x
g:
	fn = av
	goto bP
bN:
	bu = e
cA:
	if bu == 0 {
		goto cB
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if fm != i {
		bu = fm
		goto cA
	}
	av = fi
	goto g
bO:
	bs = br + 16
	bt = fj + -1
cC:
	fk = *(*int32)(unsafe.Add(a, uint32(bs)))
	fl = base.B2i32(fk == i)
	if fk == i {
		av = fl
		goto g
	}
	if bt != 0 {
		bs = bs + 4
		bt = bt + -1
		goto cC
	}
	av = fl
	goto g
cB:
	h5 = m.G18
	av = base.B2i32(i == h5)
	goto g
cz:
	bw = i + 16
	fo = bv
cD:
	h6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if e == h6 {
		goto cE
	}
	fp = fo + -1
	if fp != 0 {
		bw = bw + 4
		fo = fp
		goto cD
	}
	bx = 0
cF:
	ab = *(*int32)(unsafe.Add(a, uint32(i+16+bx<<2)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+84))
	if -1 < h8 {
		goto i
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if h9&64 == 0 {
		goto i
	}
	aL = 1
	if e == ab {
		aw = aL
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if by == 0 {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if fq < 1 {
		goto i
	}
	bz = by + 16
	fr = fq
cH:
	ia = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ia == ab {
		aw = aL
		goto j
	}
	fs = fr + -1
	if fs == 0 {
		goto i
	}
	bz = bz + 4
	fr = fs
	goto cH
cE:
	bB = 1
	goto aY
j:
	bB = aw
	goto aY
cI:
	aw = 0
	goto j
i:
	fu = bx + 1
	if fu != bv {
		bx = fu
		goto cF
	}
	goto cI
cG:
	bA = e
cJ:
	if bA == 0 {
		goto cK
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if ft != ab {
		bA = ft
		goto cJ
	}
	aw = aL
	goto j
cK:
	ib = m.G18
	if ab == ib {
		aw = aL
		goto j
	}
	goto i
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+88))
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = fD
	if aP == fD {
		goto V
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fE {
		goto V
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fF
	if fF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
V:
	ig = m.G10
	fG = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < fG {
		goto cL
	}
	ih = m.G10
	*(*int32)(unsafe.Add(a, uint32(ih))) = fG + 1
cL:
	fH = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = w
	if aQ == 0 {
		goto W
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fI {
		goto W
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ
	if fJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fK {
		goto X
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fL
	if fL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	ii = m.G10
	if g == 0 {
		aR = ii
		goto Y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	ij = m.G10
	if 1073741823 < fM {
		aR = ij
		goto Y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	ik = m.G10
	if fN != 0 {
		aR = ik
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	il = m.G10
	aR = il
Y:
	bF = aR
	bG = L
	goto a8
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ge, b, ck, gf, be, cl, bI, cm, bJ, cn, bK, gg, gh, bL, co, bM int32
	var cp, bf, gi, gj, gk, bN, gl, gm, cq, bO, bP, cr, gn, cs, ct, bQ int32
	var ax, ay, gp, gq, gr, gs, cu, z, f, cv, gt, gu, cw, gv, gw, gx int32
	var e, aN, gy, aO, gz, gA, bR, gB, gC, gD, gE, A, gF, gG, gH, gI int32
	var gJ, bS, cx, cy, cz, cA, gK, aP, gL, gM, bT, gN, gO, gP, gQ, B int32
	var gR, gS, gT, gU, gV, bU, cB, cC, j, aQ, cD, cE, aR, cF, cG, gW int32
	var cH, gX, cI, gY, gZ, C, aS, g0, cJ, g1, cK, g2, g3, bV, cL, g4 int32
	var g5, g6, g7, h, cM, g, cN, cO, cP, cQ, g8, bW, g9, aT, cR, cS int32
	var ha, hb, hc, cT, bX, D, hd, he, bg, bh, cU, cV, cW, cX, az, cY int32
	var aU, cZ, c0, i, c1, c2, bY, c3, c4, c5, c6, c7, t, hf, c8, hg int32
	var c9, hh, hi, n, bZ, da, hj, hk, d, db, b0, dc, dd, de, df, b1 int32
	var hl, hm, hn, ho, dg, dh, di, dj, b2, hp, hq, c, dk, dl, dm, hr int32
	var dn, hs, ht, hu, hv, do, hw, hx, dp, hy, dq, dr, ds, dt, aa, du int32
	var dv, dw, dx, hz, hA, b3, b4, dy, dz, hB, bi, bj, b5, aV, b6, aA int32
	var aB, aC, dA, hC, b7, hD, aW, dB, dC, hE, hF, hG, dD, b8, ab, hH int32
	var dE, hI, dF, hJ, hK, bk, dG, dH, dI, b9, bl, ac, aD, dJ, ad, dK int32
	var aE, p, q, aX, hL, aF, dL, dM, dN, ca, dO, dP, dQ, hM, dR, hN int32
	var dS, hO, hP, u, dT, dU, dV, dW, hQ, hR, hS, hT, o, dX, dY, dZ int32
	var d0, hU, hV, aG, d1, cb, d2, d3, d4, d5, hW, d6, d7, d8, d9, ea int32
	var eb, hX, hY, cc, aH, ec, ed, ee, ef, hZ, h0, r, eg, eh, ei, ej int32
	var ek, el, aI, v, em, en, cd, aY, eo, h1, h2, aZ, ep, eq, er, es int32
	var et, eu, ce, h3, k, ev, ew, ex, h4, h5, cf, a0, ey, ez, eA, eB int32
	var l, eC, eD, h6, h7, h8, eE, eF, h9, ia, eG, aJ, eH, eI, eJ, ib int32
	var ic, id, eK, eL, eM, aK, eN, ie, ig, ih, eO, eP, ii, eQ, ij, eR int32
	var ik, il, ae, eS, eT, im, in, io, eU, eV, ip, iq, E, cg, bm, ir int32
	var eW, is, eX, it, iu, bn, eY, eZ, a1, e0, ch, ci, e1, e2, af, ag int32
	var ah, e3, a2, a3, a4, a5, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, ai, a6, a7, a8, a9, ba, aL, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aM, bb, bo int32
	var bp, s, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, F int32
	var G, H, I, aw, J, K, w, L, x, y, N, O, P, bq, fA, fB int32
	var fC, fD, br, fE, fF, fG, fH, fI, fJ, fK, cj, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, fL, fM, Q, R, S, T, U, V, W, X int32
	var Y, Z, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, bD, f5, f6, bE, f7, f8, bc, bF, iv, iw, ix, bG int32
	var f9, ga, bH, gb, gc, gd, bd int32
	var iy int64
	_, _, _ = gk, hu, ix
	ge = m.G0
	b = ge - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ck = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gf
	iy = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iy
	if l3 == 0 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto g
	}
	if be == 0 {
		goto Q
	}
	cl = l1 + l2<<2
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto R
	case 2:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf + 21920
	gi = m.G12
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bf+104287, b+16)
	a = m.M
h:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bH == 0 {
		goto q
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gb {
		goto q
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gc
	if gc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	gd = m.G1
	Fn8478(m, gd+20469, 417, gd+2303)
	a = m.M
	bd = 0
i:
	m.G0 = b + 112
	return bd
g:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bG == 0 {
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f9 {
		goto h
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ga
	if ga != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF + 21920
	iv = m.G12
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, bF+104287, b+48)
	a = m.M
	goto g
aM:
	bc = ax + 2
	goto d
aN:
	bc = ax + 3
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gt = m.G11
	gu = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[99])))
	if cv == gt {
		goto aO
	}
	gv = m.G33
	if cv != gv {
		goto aP
	}
aO:
	gw = Fn8720(m, f, cw)
	a = m.M
	e = gw
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	aN = 419
	if e == 0 {
		bb = aN
		goto e
	}
	gy = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[100])))
	gz = m.G5
	if aO != gz {
		goto aR
	}
	gA = m.G5
	if e != gA {
		goto k
	}
r:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	gW = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[101])))
	gX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cI == 0 {
		goto aS
	}
	gY = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, f, cH)
	a = m.M
	C = gY
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	aS = 420
	if C == 0 {
		bb = aS
		goto e
	}
	g0 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[102])))
	g1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if cK == 0 {
		goto aU
	}
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+11065)
	a = m.M
	if g3 != 0 {
		bb = aS
		goto e
	}
	bV = 0
	cL = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, C, cJ, bV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cL != 0 {
		g = cL
		goto S
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		bo = bV
		bp = aS
		goto t
	}
	g5 = m.G1
	g6 = m.G19
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+43629)
	a = m.M
	bo = bV
	bp = aS
t:
	s = 0
	aj = s
	ak = bo
	al = s
	am = s
	an = bp
	ao = s
	ap = s
	aq = s
	ar = s
	as = s
	at = s
	au = s
	av = s
a:
	F = aj
	G = ak
	H = al
	I = am
	aw = an
	J = ao
	K = ap
	w = aq
	L = ar
	x = as
	y = at
	N = au
	O = av
	P = 0
b:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bq == 0 {
		goto u
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fA {
		goto u
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fB
	if fB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fC {
		goto v
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fD
	if fD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if br == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fG {
		goto x
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fH
	if fH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if y == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	fK = m.G1
	Fn8478(m, fK+20469, aw, fK+2303)
	a = m.M
	cj = 0
	if P == cj {
		Q = F
		R = G
		S = cj
		T = H
		U = I
		V = J
		W = K
		X = L
		Y = N
		Z = O
		goto l
	}
	bs = F
	bt = G
	bu = cj
	bv = H
	bw = I
	bx = J
	by = K
	bz = L
	bA = N
	bB = O
	bC = P
aV:
	fL = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fL {
		Q = bs
		R = bt
		S = bu
		T = bv
		U = bw
		V = bx
		W = by
		X = bz
		Y = bA
		Z = bB
		goto l
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fM
	if fM != 0 {
		Q = bs
		R = bt
		S = bu
		T = bv
		U = bw
		V = bx
		W = by
		X = bz
		Y = bA
		Z = bB
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	Q = bs
	R = bt
	S = bu
	T = bv
	U = bw
	V = bx
	W = by
	X = bz
	Y = bA
	Z = bB
l:
	if Z == 0 {
		goto z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fN {
		goto z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fO
	if fO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto A
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fQ
	if fQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if Q == 0 {
		goto B
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fR {
		goto B
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fS
	if fS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	if U == 0 {
		goto C
	}
	fT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fT {
		goto C
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fU
	if fU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if Y == 0 {
		goto D
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto D
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if X == 0 {
		goto E
	}
	fX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fX {
		goto E
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fY
	if fY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	if R == 0 {
		goto F
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fZ {
		goto F
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f0
	if f0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
F:
	if V == 0 {
		goto G
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	if W == 0 {
		goto H
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f3 {
		goto H
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f4
	if f4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bD == 0 {
		goto I
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f5 {
		goto I
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f6
	if f6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
I:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == 0 {
		bd = S
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f7 {
		bd = S
		goto i
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f8
	if f8 != 0 {
		bd = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bd = S
	goto i
T:
	cq = (2 - l2) & 3
	if cq == 0 {
		bQ = l2
		goto aW
	}
	bO = l2
	bP = b + 80 + l2<<2
	cr = cq
aX:
	gn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if gn == 0 {
		bc = bO
		goto d
	}
	cs = bO + 1
	ct = cr + -1
	if ct != 0 {
		bO = cs
		bP = bP + 4
		cr = ct
		goto aX
	}
	bQ = cs
aW:
	if uint32(l2+1) < 3 {
		goto j
	}
	ax = bQ
	ay = b + 80 + bQ<<2
aY:
	gp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gp == 0 {
		bc = ax
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if gq != 0 {
		goto aZ
	}
	bc = ax + 1
	goto d
aJ:
	bN = 0
	gl = m.G1
	gm = Fn8676(m, l3, cl, b+88, bN, b+80, l2, be, gl+20602, bN)
	a = m.M
	if gm < bN {
		goto g
	}
	goto T
Q:
	if l2 != 2 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < co {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = co + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cp + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	goto j
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cn + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = 0
	gg = m.G1
	gh = Fn8676(m, l3, cl, b+88, bK, b+80, l2, be, gg+20602, bK)
	a = m.M
	if gh < bK {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto T
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cm + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	goto R
aZ:
	gr = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if gr == 0 {
		goto aM
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if gs == 0 {
		goto aN
	}
	cu = ax + 4
	if cu != 2 {
		ax = cu
		ay = ay + 16
		goto aY
	}
	goto j
aP:
	gx = m.Env.PyObject_GetItem(m, f, cw)
	a = m.M
	e = gx
	goto aQ
e:
	bo = 0
	bp = bb
	goto t
U:
	aM = 0
	aj = aM
	ak = fw
	al = i
	am = aM
	an = 422
	ao = fx
	ap = fy
	aq = fz
	ar = aM
	as = aM
	at = aM
	au = aM
	av = g
	goto a
V:
	fv = 0
	aj = fk
	ak = fl
	al = fm
	am = fv
	an = fn
	ao = fo
	ap = fp
	aq = fq
	ar = fr
	as = fs
	at = ft
	au = fv
	av = fu
	goto a
f:
	aL = 0
	fk = a6
	fl = a7
	fm = a8
	fn = a9
	fo = aL
	fp = aL
	fq = aL
	fr = aL
	fs = aL
	ft = aL
	fu = ba
	goto V
W:
	ai = 0
	aj = d
	ak = fh
	al = i
	am = fi
	an = fj
	ao = ai
	ap = ai
	aq = ai
	ar = ai
	as = ai
	at = ai
	au = ai
	av = g
	goto a
X:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	p = aE
	q = aE
a4:
	aX = 0
	hL = Fn8723(m, ad, dK, b+100, b+108, b+104, dJ)
	a = m.M
	switch hL + 1 {
	case 0:
		F = d
		G = aE
		H = i
		I = c
		aw = 425
		J = aX
		K = aX
		w = ad
		L = p
		x = aX
		y = aX
		N = q
		O = g
		P = aX
		goto b
	case 1:
		goto a5
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == dN {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dQ
	hM = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[103])))
	hN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dS == dQ {
		goto a6
	}
	hO = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, z, dR)
	a = m.M
	u = hO
a7:
	if u == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+52))
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+56))
	if dV == 0 {
		goto Z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if dW == 0 {
		goto Z
	}
	hQ = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, u, aF)
	a = m.M
	o = hQ
aa:
	if o != 0 {
		goto a8
	}
	dX = 0
	fd = aE
	fe = dX
	ff = dX
	fg = u
a9:
	aj = d
	ak = fd
	al = i
	am = c
	an = 426
	ao = fe
	ap = ff
	aq = ad
	ar = ca
	as = fg
	at = 0
	au = aF
	av = g
	goto a
ab:
	dJ = dt
	ad = aa
	dK = 0
	goto X
ac:
	dA = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[104])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[105])))
	hD = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hC, b7, hD)
	a = m.M
	if aW == 0 {
		goto ba
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	ab = aW
bc:
	hH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[106])))
	hI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dF == 0 {
		goto bd
	}
	hJ = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, ab, dE)
	a = m.M
	bk = hJ
be:
	dG = 448
	if bk != 0 {
		goto bf
	}
	a6 = aA
	a7 = 0
	a8 = aB
	a9 = dG
	ba = aC
	goto f
ad:
	if cA != 0 {
		goto r
	}
	gK = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[107])))
	gL = m.G5
	if aP != gL {
		goto bg
	}
	gM = m.G5
	if e != gM {
		goto m
	}
	aQ = 1
n:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto ae
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	if aQ == aR {
		aA = aR
		aB = aR
		aC = aR
		goto ac
	}
	goto s
k:
	A = m.Env.PyObject_RichCompare(m, e, aO, int32(2))
	a = m.M
	if A == 0 {
		bb = aN
		goto e
	}
	gF = m.G9
	if A == gF {
		goto af
	}
	gG = m.G10
	if A == gG {
		goto af
	}
	gH = m.G5
	if A != gH {
		goto bh
	}
af:
	gI = m.G9
	bS = base.B2i32(A == gI)
bi:
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto ag
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cz = 0
	if bS < cz {
		bo = cz
		bp = aN
		goto t
	}
	cA = bS
	goto ad
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gB = m.G29
	if bR == gB {
		goto k
	}
	gC = m.G28
	if bR != gC {
		goto bj
	}
	if e == aO {
		goto r
	}
	goto k
bj:
	gD = m.G27
	if bR != gD {
		goto k
	}
	if e == aO {
		goto r
	}
	gE = m.Env.PyUnicode_Equal(m, e, aO)
	a = m.M
	cA = base.B2i32(gE != 0)
	goto ad
bh:
	gJ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bS = gJ
	goto bi
m:
	B = m.Env.PyObject_RichCompare(m, e, aP, int32(2))
	a = m.M
	if B == 0 {
		bb = aN
		goto e
	}
	gR = m.G9
	if B == gR {
		goto ah
	}
	gS = m.G10
	if B == gS {
		goto ah
	}
	gT = m.G5
	if B != gT {
		goto bk
	}
ah:
	gU = m.G9
	bU = base.B2i32(B == gU)
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto ai
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	j = 0
	if bU < j {
		F = j
		G = j
		H = j
		I = j
		aw = aN
		J = j
		K = j
		w = j
		L = j
		x = j
		y = j
		N = j
		O = j
		P = j
		goto b
	}
	aQ = bU
	goto n
bg:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gN = m.G29
	if bT == gN {
		goto m
	}
	gO = m.G28
	if bT != gO {
		goto bm
	}
	if e != aP {
		goto m
	}
	aQ = 1
	goto n
bm:
	gP = m.G27
	if bT != gP {
		goto m
	}
	if e == aP {
		aQ = 1
		goto n
	}
	gQ = m.Env.PyUnicode_Equal(m, e, aP)
	a = m.M
	aQ = base.B2i32(gQ != 0)
	goto n
bk:
	gV = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bU = gV
	goto bl
aS:
	gZ = m.Env.PyObject_GetAttr(m, f, cH)
	a = m.M
	C = gZ
	goto aT
S:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cP
	cQ = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[104])))
	bW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[108])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bW, g9)
	a = m.M
	if aT == cP {
		goto bn
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	D = aT
bp:
	hd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	he = m.G21
	if hd == he {
		goto bq
	}
	az = 0
	cY = b + 92
	aU = D
	cZ = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	c0 = 0
	i = Fn8476(m, aU, cY, cZ, c0)
	a = m.M
	if az == c0 {
		goto L
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c4
	if c4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if i != 0 {
		goto bs
	}
	c5 = bY
bt:
	c6 = c5
	c7 = 421
bu:
	t = 0
	aj = t
	ak = c6
	al = t
	am = t
	an = c7
	ao = t
	ap = t
	aq = t
	ar = t
	as = t
	at = t
	au = t
	av = g
	goto a
aU:
	h = 0
	cM = m.Env.PyObject_Call(m, C, cJ, h)
	a = m.M
	if cM == h {
		F = h
		G = h
		H = h
		I = h
		aw = aS
		J = h
		K = h
		w = h
		L = h
		x = h
		y = h
		N = h
		O = h
		P = h
		goto b
	}
	g = cM
	goto S
bs:
	hf = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[109])))
	hg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if c9 == 0 {
		goto bv
	}
	hh = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, z, c8)
	a = m.M
	n = hh
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n != 0 {
		goto bx
	}
	bZ = 0
	fw = bY
	fx = bZ
	fy = bZ
	fz = bZ
	goto U
bn:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto al
	}
	ha = m.G16
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, cS, hb)
	a = m.M
	if hc != 0 {
		goto by
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	c5 = cT
	goto bt
al:
	bX = Fn8485(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	if bX != 0 {
		D = bX
		goto bp
	}
	c6 = 0
	c7 = 421
	goto bu
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bq:
	bg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cU {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cU + 1
bz:
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cV {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	az = bg
	cY = b + 88
	aU = bh
	cZ = 2
	goto br
bv:
	hi = m.Env.PyObject_GetAttr(m, z, c8)
	a = m.M
	n = hi
	goto bw
bx:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = da + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	d = m.Env.PyObject_VectorcallMethod(m, hk, b+88, int32(-2147483646), int32(0))
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if db < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
M:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df
	if d != 0 {
		goto bD
	}
	b1 = 0
	fw = b1
	fx = b1
	fy = b1
	fz = df
	goto U
bC:
	b0 = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dd = b0
bF:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto M
bE:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc
	goto bF
bD:
	hl = m.G9
	if d == hl {
		goto an
	}
	hm = m.G10
	if d == hm {
		goto an
	}
	hn = m.G5
	if d != hn {
		goto bG
	}
an:
	ho = m.G9
	di = base.B2i32(d == ho)
bH:
	if di == 0 {
		aA = d
		aB = i
		aC = g
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bI:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	c = m.Env.PyObject_VectorcallMethod(m, hq, b+88, int32(-2147483647), b2)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if c != 0 {
		goto bJ
	}
	a6 = d
	a7 = b2
	a8 = i
	a9 = 424
	ba = g
	goto f
bG:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dg <= dh {
		di = dh
		goto bH
	}
	a6 = d
	a7 = dg
	a8 = i
	a9 = 423
	ba = g
	goto f
bJ:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dm
	hr = m.G5
	if c != hr {
		goto bK
	}
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dn + 16426
	hs = m.G4
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, dn+104538, b)
	a = m.M
	hv = m.G5
	dv = dm
	dw = hv
bL:
	fh = dv
	fi = dw
	fj = 425
	goto W
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	if aV != 0 {
		dJ = b5
		ad = aV
		dK = b6
		goto X
	}
	fh = 0
	fi = c
	fj = 425
	goto W
o:
	b5 = 0
	aV = bi
	b6 = bj
	goto N
bM:
	hB = m.Env.PyObject_GetIter(m, c)
	a = m.M
	bi = hB
	bj = 0
	goto o
bN:
	dx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = m.G31
	if dx == hz {
		goto ab
	}
	hA = m.G32
	if dx == hA {
		goto ab
	}
	b3 = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	b4 = 0
	dy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dy {
		bi = b3
		bj = b4
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dz
	if dz != 0 {
		bi = b3
		bj = b4
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bi = b3
	bj = b4
	goto o
bK:
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = m.G11
	hx = m.G1
	if do == hw {
		goto bO
	}
	dp = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[112])))
	hy = m.G33
	if do != hy {
		goto bP
	}
bO:
	dq = m.Env.PyDict_Size(m, c)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if dr <= 1073741823 {
		goto bQ
	}
	b5 = 1
	aV = c
	b6 = dq
	goto N
bP:
	if dp == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dt = 0
	aa = m.Env.PyObject_VectorcallMethod(m, dp, b+88, int32(-2147483647), dt)
	a = m.M
	if aa != 0 {
		goto bN
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	dv = du
	dw = c
	goto bL
bQ:
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + ds
	b5 = ds
	aV = c
	b6 = dq
	goto N
ba:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto ap
	}
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dC, hF)
	a = m.M
	if hG != 0 {
		goto bR
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	a6 = aA
	a7 = dD
	a8 = aB
	a9 = 448
	ba = aC
	goto f
ap:
	b8 = Fn8485(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	if b8 != 0 {
		ab = b8
		goto bc
	}
	a6 = aA
	a7 = 0
	a8 = aB
	a9 = 448
	ba = aC
	goto f
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bd:
	hK = m.Env.PyObject_GetAttr(m, ab, dE)
	a = m.M
	bk = hK
	goto be
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aq:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	if b9 == 0 {
		goto bS
	}
	bl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bl != 0 {
		*(*int32)(unsafe.Add(a, uint32(bl)+20)) = b9
		*(*int32)(unsafe.Add(a, uint32(bl)+16)) = bk
		ac = 0
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
		Q = aA
		R = ac
		S = bl
		T = aB
		U = ac
		V = ac
		W = ac
		X = ac
		Y = ac
		Z = aC
		goto l
	}
bS:
	aD = 0
	fk = aA
	fl = aD
	fm = aB
	fn = dG
	fo = aD
	fp = aD
	fq = aD
	fr = aD
	fs = aD
	ft = bk
	fu = aC
	goto V
ar:
	fc = 0
	fd = fa
	fe = fb
	ff = fc
	fg = fc
	goto a9
Y:
	fa = aE
	fb = 0
	goto ar
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
as:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bT:
	eb = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cc = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hY, b+88, int32(-2147483646), cc)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ee = 427
	if aH != 0 {
		goto bU
	}
	ef = 0
	a2 = ef
	a3 = ee
	a4 = cc
	a5 = ef
p:
	e4 = a2
	e5 = a3
	e6 = a4
	e7 = a5
	e8 = 0
bV:
	e9 = 0
	aj = d
	ak = e4
	al = i
	am = c
	an = e5
	ao = e6
	ap = e7
	aq = e8
	ar = p
	as = e9
	at = e9
	au = q
	av = g
	goto a
a6:
	hP = m.Env.PyObject_GetAttr(m, z, dR)
	a = m.M
	u = hP
	goto a7
Z:
	if dU == 0 {
		goto bW
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if hR != 0 {
		hS = Fn8486(m, u, aF)
		a = m.M
		o = hS
		goto aa
	}
bW:
	hT = Fn8487(m, u, aF)
	a = m.M
	o = hT
	goto aa
a8:
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto au
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d0 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	aG = m.Env.PyObject_VectorcallMethod(m, hV, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d1 < 1073741824 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
O:
	if aG == 0 {
		goto Y
	}
	d5 = 0
	hW = m.Env.PyObject_SetItem(m, c, aF, aG)
	a = m.M
	if d5 <= hW {
		goto bZ
	}
	fa = 0
	fb = d5
	goto ar
bY:
	cb = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d3 = cb
b1:
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto O
b0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto O
	}
	d3 = d2
	goto b1
bZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	p = ca
	q = aF
	goto a4
bU:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[116])))
	r = m.Env.PyNumber_Add(m, h0, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r == 0 {
		eg = 0
		e4 = eg
		e5 = ee
		e6 = cc
		e7 = eg
		e8 = aH
		goto bV
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	ek = 428
	el = m.Env.PyObject_Size(m, r)
	a = m.M
	if el == -1 {
		et = ek
		eu = ej
		goto ax
	}
	aI = 0
	v = Fn8711(m, i, aI, aI-el, aI, aI, aI, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	if v != 0 {
		goto b2
	}
	a2 = r
	a3 = ek
	a4 = 0
	a5 = aI
	goto p
b3:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	h3 = m.G11
	k = Fn8476(m, h3, b+92, -2147483647, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ev {
		goto ay
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ew
	if ew != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ay:
	if k == 0 {
		a2 = r
		a3 = cd
		a4 = v
		a5 = ce
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ex {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ex + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	cf = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, h5, b+88, int32(-2147483646), cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	if a0 != 0 {
		goto b5
	}
	af = 430
	ag = 0
	ah = cf
c:
	e3 = 0
	F = d
	G = r
	H = i
	I = c
	aw = af
	J = v
	K = ag
	w = ah
	L = p
	x = e3
	y = e3
	N = q
	O = g
	P = k
	goto b
ax:
	a2 = r
	a3 = et
	a4 = eu
	a5 = 0
	goto p
b2:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = en + 1
b6:
	cd = 429
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		a2 = r
		a3 = cd
		a4 = v
		a5 = em
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	eo = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aZ = m.Env.PyObject_VectorcallMethod(m, h2, b+88, int32(-2147483645), int32(0))
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ep {
		goto aA
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	if eq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < er {
		goto aB
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = es
	if es != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aB:
	if aZ != 0 {
		goto b3
	}
	et = cd
	eu = v
	goto ax
b5:
	eA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eA {
		goto aC
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eB
	if eB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	eC = 432
	if l == 0 {
		e2 = cf
		goto aD
	}
	eD = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[118])))
	h8 = m.Env.PyDict_SetItem(m, l, h7, k)
	a = m.M
	if h8 < eD {
		e2 = eD
		goto aD
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eE {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eE + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	eF = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	eG = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, ia, b+88, int32(-2147483645), eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aE:
	if aJ != 0 {
		goto b8
	}
	af = 443
	ag = 0
	ah = eG
	goto c
aD:
	af = eC
	ag = 0
	ah = e2
	goto c
b8:
	eJ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[119])))
	id = m.Env.PyDict_SetItem(m, l, ic, aJ)
	a = m.M
	if id < eJ {
		ch = eJ
		ci = aJ
		goto P
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eK {
		goto aF
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eL
	if eL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aF:
	eM = 0
	aK = Fn8708(m, g, v, eM)
	a = m.M
	if aK != 0 {
		goto b9
	}
	af = 444
	ag = 0
	ah = eM
	goto c
P:
	e1 = 0
	F = d
	G = r
	H = i
	I = c
	aw = eC
	J = v
	K = e1
	w = ch
	L = p
	x = e1
	y = ci
	N = q
	O = g
	P = k
	goto b
b9:
	eN = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[120])))
	ih = m.Env.PyDict_SetItem(m, l, ig, aK)
	a = m.M
	if ih < eN {
		ch = eN
		ci = aK
		goto P
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eO {
		goto aG
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	ii = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[121])))
	ij = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eR == 0 {
		goto ca
	}
	ik = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, z, eQ)
	a = m.M
	ae = ik
cb:
	if ae != 0 {
		goto cc
	}
	eS = 0
	af = 445
	ag = eS
	ah = eS
	goto c
ca:
	il = m.Env.PyObject_GetAttr(m, z, eQ)
	a = m.M
	ae = il
	goto cb
cc:
	eT = 0
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[122])))
	io = m.Env.PyDict_SetItem(m, l, in, ae)
	a = m.M
	if io < eT {
		ch = eT
		ci = ae
		goto P
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aH:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[105])))
	E = Fn8475(m, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	cg = 447
	bm = 0
	if E == bm {
		af = cg
		ag = l
		ah = bm
		goto c
	}
	ir = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[123])))
	is = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eX == 0 {
		goto cd
	}
	it = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, E, eW)
	a = m.M
	bn = it
ce:
	if bn == 0 {
		af = cg
		ag = l
		ah = bm
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	a1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	if a1 != 0 {
		goto cf
	}
	F = d
	G = r
	H = i
	I = c
	aw = cg
	J = v
	K = l
	w = bm
	L = p
	x = 0
	y = bn
	N = q
	O = g
	P = k
	goto b
cd:
	iu = m.Env.PyObject_GetAttr(m, E, eW)
	a = m.M
	bn = iu
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = bn
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e0 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bs = d
	bt = r
	bu = a1
	bv = i
	bw = c
	bx = v
	by = l
	bz = p
	bA = q
	bB = g
	bC = k
	goto aV
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ae, bL, E, af, O, ag, P, ah, bM, bN, Q, ai, R, aj int32
	var F, bO, bP, bQ, bR, bS, ak, S, T, al, bT, am, an, U, s, t int32
	var bU, bV, bW, bX, ao, ap, bY, bZ, V, b0, x, aq, ar, b1, b2, b3 int32
	var as, i, b4, b5, W, X, at, au, av, aw, u, ax, y, ay, g, az int32
	var aA, aB, aC, aD, b6, Y, b7, z, aE, aF, b8, b9, ca, aG, j, cb int32
	var aH, cc, aI, cd, ce, c, aJ, aK, aL, aM, aN, cf, Z, cg, A, aO int32
	var aP, ch, ci, cj, aQ, k, ck, aR, cl, aS, cm, cn, l, aT, aU, co int32
	var aV, cp, aW, cq, cr, d, aX, aY, aZ, a0, cs, ct, f, a1, a2, a3 int32
	var cu, cv, a4, a5, a6, cw, G, aa, a7, e, cx, a8, cy, cz, ab, a9 int32
	var cA, cB, cC, cD, ac, ba, B, bb, bc, bd, be, cE, cF, bf, bg, bh int32
	var bi, bj, bk, bl, bm, n, h, o, bn, bo, bp, v, w, bq, ad, br int32
	var bs, bt, p, q, bu, bv, bw, bx, by, H, bz, bA, r, I, bB, bC int32
	var J, bD, bE, C, K, cG, cH, cI, L, bF, bG, N, bH, bI, bJ, D int32
	var cJ int64
	_, _ = bQ, cI
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cJ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto p
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto q
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 45999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21920
	bO = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+104287, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bJ = m.G1
	Fn8828(m, bJ+45946, 107, bJ+1834)
	a = m.M
	D = 0
f:
	m.G0 = b + 80
	return D
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 45999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21920
	cG = m.G12
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, K+104287, b+32)
	a = m.M
	goto d
O:
	C = s + 2
	goto c
P:
	C = s + 3
	goto c
g:
	ap = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126])))
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[127])))
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, V, b0)
	a = m.M
	if x == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		i = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	i = x
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G21
	if b4 == b5 {
		goto R
	}
	u = 0
	ax = b + 60
	y = i
	ay = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	g = Fn8834(m, y, ax, ay)
	a = m.M
	if u == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if g == 0 {
		goto k
	}
	aD = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[126])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[128])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b6, Y, b7)
	a = m.M
	if z == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		j = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	j = z
t:
	cb = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[129])))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aI == 0 {
		goto U
	}
	cd = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, j, aH)
	a = m.M
	c = cd
V:
	aJ = 0
	if c != 0 {
		goto W
	}
	n = 0
	h = j
	o = aJ
a:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if c == 0 {
		p = n
		q = o
		goto h
	}
	v = n
	w = o
v:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		p = v
		q = w
		goto h
	}
	ad = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		bs = ad
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		p = v
		q = w
		goto h
	}
	bs = br
X:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		p = v
		q = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = v
	q = w
h:
	if p == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if q == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b:
	by = m.G1
	Fn8828(m, by+45946, 113, by+1834)
	a = m.M
	H = 0
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		r = H
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		r = H
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = H
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		D = r
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		D = r
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		D = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	D = r
	goto f
w:
	ak = (2 - l2) & 3
	if ak == 0 {
		U = l2
		goto Z
	}
	S = l2
	T = b + 72 + l2<<2
	al = ak
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT == 0 {
		C = S
		goto c
	}
	am = S + 1
	an = al + -1
	if an != 0 {
		S = am
		T = T + 4
		al = an
		goto aa
	}
	U = am
Z:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = U
	t = b + 72 + U<<2
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if bU == 0 {
		C = s
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bV != 0 {
		goto ac
	}
	C = s + 1
	goto c
L:
	bR = m.G1
	bS = Fn8936(m, l3, af, b+56, b+72, l2, E, bR+45999)
	a = m.M
	if bS < 0 {
		goto d
	}
	goto w
p:
	if l2 != 2 {
		goto N
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bM = m.G1
	bN = Fn8936(m, l3, af, b+56, b+72, l2, E, bM+45999)
	a = m.M
	if bN < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto q
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bW == 0 {
		goto O
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bX == 0 {
		goto P
	}
	ao = s + 4
	if ao != 2 {
		s = ao
		t = t + 16
		goto ab
	}
	goto g
x:
	bp = 0
	v = bp
	w = bp
	goto v
k:
	bm = m.G1
	Fn8828(m, bm+45946, 112, bm+1834)
	a = m.M
	r = 0
	goto m
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ah
	}
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, ar, b2)
	a = m.M
	if b3 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	as = Fn8831(m, V)
	a = m.M
	if as == 0 {
		goto k
	}
	i = as
	goto r
R:
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
ai:
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
aj:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	u = X
	ax = b + 56
	y = W
	ay = 2
	goto S
T:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ak
	}
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aF, b9)
	a = m.M
	if ca == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aG = Fn8831(m, Y)
	a = m.M
	if aG == 0 {
		goto b
	}
	j = aG
	goto t
U:
	ce = m.Env.PyObject_GetAttr(m, j, aH)
	a = m.M
	c = ce
	goto V
W:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
al:
	aN = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[126])))
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[128])))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cf, Z, cg)
	a = m.M
	if A == 0 {
		goto am
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		k = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
	k = A
A:
	ck = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[129])))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aS == 0 {
		goto an
	}
	cm = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, k, aR)
	a = m.M
	l = cm
ao:
	if l != 0 {
		goto ap
	}
	n = 0
	h = k
	o = aJ
	goto a
am:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aP, ci)
	a = m.M
	if cj == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn8831(m, Z)
	a = m.M
	if aQ == 0 {
		goto x
	}
	k = aQ
	goto A
an:
	cn = m.Env.PyObject_GetAttr(m, k, aR)
	a = m.M
	l = cn
	goto ao
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	co = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[130])))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aW == 0 {
		goto ar
	}
	cq = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, l, aV)
	a = m.M
	d = cq
as:
	if d != 0 {
		goto at
	}
	v = l
	w = 0
	goto v
ar:
	cr = m.Env.PyObject_GetAttr(m, l, aV)
	a = m.M
	d = cr
	goto as
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
au:
	a0 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	f = m.Env.PyObject_VectorcallMethod(m, ct, b+56, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if f == 0 {
		a3 = 0
		n = a3
		h = d
		o = a3
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = m.G31
	if cu != cv {
		goto av
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 <= 1073741823 {
		goto aw
	}
	e = f
o:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if a8 == 0 {
		goto ax
	}
	cy = m.G1
	cz = m.Env.Py_EnterRecursiveCall(m, cy+11065)
	a = m.M
	if cz == 0 {
		goto ay
	}
	n = 0
	h = d
	o = e
	goto a
E:
	if 1073741823 < aa {
		e = G
		goto o
	}
	a7 = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		e = G
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = G
	goto o
av:
	a6 = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if a6 != 0 {
		goto az
	}
	n = f
	h = d
	o = 0
	goto a
aw:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	G = f
	aa = a5
	goto E
az:
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	G = a6
	aa = cw
	goto E
F:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bf = m.Env.PyObject_VectorcallMethod(m, cF, b+56, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if bf != 0 {
		H = bf
		goto Y
	}
	goto b
ax:
	ac = 0
	ba = m.Env.PyObject_Call(m, d, e, ac)
	a = m.M
	if ba == ac {
		n = ac
		h = d
		o = e
		goto a
	}
	B = ba
	goto F
ay:
	ab = 0
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, d, e, ab)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		B = a9
		goto F
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA != 0 {
		n = ab
		h = d
		o = e
		goto a
	}
	cB = m.G1
	cC = m.G19
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetString(m, cD, cB+43629)
	a = m.M
	n = ab
	h = d
	o = e
	goto a
}
func Fn11261(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, eI, b, eJ, bI, eK, eL, eM, bJ, bK, ay, ab, bL, bM, bN, bO int32
	var bP, bQ, a0, eN, eO, eP, eQ, a1, bR, a2, bS, eR, a3, eS, bT, a4 int32
	var eT, bU, a5, bV, bW, a6, bX, bY, a7, g, ak, bZ, b0, a8, eU, eV int32
	var ac, az, W, eW, eX, b1, b2, eY, b3, b4, a9, al, eZ, e0, ba, aA int32
	var bb, bc, aB, aC, bd, aD, be, bf, e1, e2, b5, b6, aE, e3, aF, b7 int32
	var b8, e4, b9, ca, e5, cb, cc, e6, cd, ce, cf, bg, e7, e8, e9, cg int32
	var fa, ch, am, ci, cj, ck, cl, fb, fc, cm, fd, bh, fe, ff, fg, fh int32
	var cn, bi, fi, fj, fk, fl, bj, fm, fn, co, cp, fo, fp, y, bk, cq int32
	var fq, cr, fr, aG, fs, ft, F, cs, ct, fu, fv, fw, cu, cv, cw, cx int32
	var G, fx, fy, fz, fA, fB, fC, fD, ad, cy, aH, cz, fE, fF, fG, cA int32
	var cB, bl, c, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, X, cC, d, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, bm int32
	var cD, ae, gT, gU, gV, cE, cF, cG, cH, cI, cJ, an, z, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, r, H, g4, g5, g6, g7, g8, g9, ha, bn, bo int32
	var cK, cL, l, hb, bp, hc, hd, he, hf, hg, hh, hi, cM, cN, cO, cP int32
	var cQ, aI, cR, hj, hk, hl, hm, cS, hn, ho, e, ao, hp, hq, hr, hs int32
	var A, cT, ht, hu, hv, hw, cU, hx, hy, cV, cW, cX, cY, ap, hz, hA int32
	var hB, hC, I, hD, hE, hF, hG, cZ, hH, hI, c0, c1, c2, c3, hJ, hK int32
	var Y, hL, c4, hM, hN, hO, c5, c6, c7, c8, hP, hQ, af, bq, Z, br int32
	var c9, da, db, dc, dd, hR, hS, hT, de, df, hU, bs, hV, hW, aJ, aK int32
	var h, f, i, aq, hX, hY, hZ, h0, aL, h1, h2, h3, h4, dg, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, bt, ie, ig, ag, aM, aN, aO, ih, ii int32
	var J, dh, ij, di, ik, dj, il, im, K, dk, dl, in, io, ah, ar, dm int32
	var dn, do, dp, bu, as, dq, dr, ds, dt, bv, du, dv, bw, ip, iq, aa int32
	var dw, ir, is, L, B, bx, dx, it, dy, iu, dz, iv, iw, ai, dA, dB int32
	var aP, at, dC, dD, dE, dF, by, dG, dH, ix, iy, s, dI, iz, iA, iB int32
	var iC, dJ, dK, dL, dM, dN, bz, dO, iD, iE, au, av, dP, dQ, dR, dS int32
	var dT, dU, bA, iF, dV, iG, iH, dW, dX, dY, dZ, bB, iI, d0, iJ, iK int32
	var d1, bC, aj, d2, d3, iL, iM, iN, d4, d5, n, o, p, d6, d7, d8 int32
	var d9, ea, C, eb, ec, ed, ee, ef, bD, eg, eh, iO, iP, iQ, bE, ei int32
	var ej, ek, j, k, el, em, en, eo, ep, t, u, v, w, x, eq, aQ int32
	var aR, aS, aT, aU, aV, aW, er, es, N, D, O, P, Q, R, aX, et int32
	var eu, S, q, T, U, aw, ax, aY, ev, ew, ex, ey, ez, eA, eB, eC int32
	var iR, eD, iS, iT, bF, eE, aZ, iU, eF, eG, iV, iW, iX, iY, E, iZ int32
	var i0, eH, bG, bH int32
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	_, _, _, _ = eR, ht, hD, hL
	V = 0
	eI = m.G0
	b = eI - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	eJ = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[134])))
	if bI == V {
		goto ac
	}
	if bI == l0 {
		bG = b
		bH = V
		goto p
	}
	eK = m.G1
	eL = m.G6
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+100818)
	a = m.M
	bG = b
	bH = -1
p:
	m.G0 = bG + 272
	return bH
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ + 1
ad:
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[134]))) = l0
	ay = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[135]))) = ay
	ab = 1
	if ay == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bL + 1
ae:
	bM = m.G1
	bN = m.Env.PyImport_AddModuleRef(m, bM+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[136]))) = bN
	if bN == 0 {
		goto i
	}
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[137]))) = bP
	if bP == 0 {
		goto i
	}
	bQ = 0
	a0 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[134])))
	eO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[136])))
	eP = m.Env.PyObject_SetAttrString(m, eN, a0+84169, eO)
	a = m.M
	if eP < bQ {
		j = bQ
		k = ab
		goto a
	}
	eQ = m.G7
	a1 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if a1&-65536 == 51314688 {
		goto q
	}
	bR = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(a1) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(a1)>>(uint(bR)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2 + 17811
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2 + 46433
	bS = b + 64
	eR = m.Env.PyOS_snprintf(m, bS, int32(200), a2+68343, b+bR)
	a = m.M
	a3 = 0
	eS = m.Env.PyErr_WarnEx(m, a3, bS, int32(1))
	a = m.M
	if a3 <= eS {
		goto q
	}
	bT = 0
	em = a3
	en = bT
	eo = bT
	ep = 1
af:
	t = em
	u = en
	v = eo
	w = ep
	x = 0
e:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eq == 0 {
		N = t
		D = b
		O = u
		P = v
		Q = w
		R = x
		goto g
	}
	aQ = t
	aR = b
	aS = u
	aT = v
	aU = w
	aV = eq
	aW = x
ag:
	er = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < er {
		N = aQ
		D = aR
		O = aS
		P = aT
		Q = aU
		R = aW
		goto g
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = es
	if es != 0 {
		N = aQ
		D = aR
		O = aS
		P = aT
		Q = aU
		R = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	N = aQ
	D = aR
	O = aS
	P = aT
	Q = aU
	R = aW
g:
	aX = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if aX == 0 {
		S = N
		q = D
		T = O
		U = P
		aw = Q
		ax = R
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < et {
		S = N
		q = D
		T = O
		U = P
		aw = Q
		ax = R
		goto h
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eu
	if eu != 0 {
		S = N
		q = D
		T = O
		U = P
		aw = Q
		ax = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	S = N
	q = D
	T = O
	U = P
	aw = Q
	ax = R
h:
	aY = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if aY == 0 {
		goto j
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ev {
		goto j
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ew
	if ew != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
j:
	if U == 0 {
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ex {
		goto k
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	if S == 0 {
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto l
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eA
	if eA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	if T == 0 {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eB {
		goto m
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eC
	if eC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	iR = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[134])))
	if eD == 0 {
		goto ah
	}
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[135])))
	if ax^1|base.B2i32(iT == 0) != 0 {
		aZ = eD
		goto ai
	}
	bF = m.G1
	Fn11275(m, bF+17806, aw, bF+1668)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[134])))
	if eE == 0 {
		E = q
		goto f
	}
	aZ = eE
ai:
	iU = m.G1
	*(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[134]))) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eF {
		E = q
		goto f
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eG
	if eG != 0 {
		E = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	E = q
f:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[134])))
	if i0 != 0 {
		goto aj
	}
	eH = -1
ak:
	bG = E
	bH = eH
	goto p
a:
	el = 0
	em = j
	en = el
	eo = el
	ep = k
	goto af
i:
	j = 0
	k = ab
	goto a
q:
	a4 = 0
	eT = m.G1
	bU = m.Env.PyTuple_New(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[138]))) = bU
	if bU == a4 {
		j = a4
		k = ab
		goto a
	}
	a5 = 0
	bV = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, bV+104833, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[139]))) = bW
	if bW == a5 {
		j = a5
		k = ab
		goto a
	}
	a6 = 0
	bX = m.G1
	bY = m.Env.PyUnicode_FromStringAndSize(m, bX+104833, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[140]))) = bY
	if bY == a6 {
		j = a6
		k = ab
		goto a
	}
	a7 = 0
	g = m.Env.PyBytes_FromStringAndSize(m, a7, int32(1047))
	a = m.M
	if g == a7 {
		j = a7
		k = ab
		goto a
	}
	ak = g + 16
	bZ = 0
	b0 = bZ
	a8 = bZ
al:
	eU = m.G1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU+621584+a8))))
	ac = b0
	az = eV | 65280
	W = a8 + 1
am:
	if az&1 == 0 {
		goto an
	}
	eW = m.G1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW+621584+W))))
	*(*uint8)(unsafe.Add(a, uint32(ak+ac))) = uint8(eX)
	b1 = 1
	aB = ac + b1
	aC = W + b1
ao:
	if 1047 <= uint32(aB) {
		goto ap
	}
	if az&512 == 0 {
		b0 = aB
		a8 = aC
		goto al
	}
	ac = aB
	az = int32(uint32(az) >> 1)
	W = aC
	goto am
ap:
	if aC != 664 {
		goto aq
	}
	bd = 0
	aD = bd
	be = bd
	bf = bd
ar:
	e1 = m.G1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+621232+aD))))
	b5 = e2 & 31
	b6 = 0
	aE = m.Env.PyUnicode_DecodeUTF8(m, ak+be, b5, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	if aE == b6 {
		aF = aE
		goto r
	}
	if uint32(bf) < 3 {
		aF = aE
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aF = e3
r:
	if aF != 0 {
		goto as
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	j = 0
	k = 1
	goto a
an:
	b2 = W + 2
	eY = m.G1
	b3 = eY + 621584 + W
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	a9 = b4 & 255
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b3+1))))
	if b4 <= -1 {
		goto at
	}
	ba = b2
	aA = al
	bb = a9
s:
	bc = aA + 3
	if bc == 0 {
		goto au
	}
	base.MemoryCopy(m, ak+ac, ak+(ac-(bb+aA))+-3, bc)
au:
	aB = bc + ac
	aC = ba
	goto ao
at:
	if !(base.I32_extend8_s(al) < 0) {
		ba = b2
		aA = al & 31
		bb = al<<2&384 + a9
		goto s
	}
	eZ = m.G1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+621584+W+2))))
	ba = W + 3
	aA = e0
	bb = al<<7&16256 + a9
	goto s
t:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = 0
	k = ek
	goto a
aq:
	iO = m.G1
	iP = m.G6
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	m.Env.PyErr_SetString(m, iQ, iO+67512)
	a = m.M
	bE = 1
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ei {
		j = 0
		k = bE
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ej
	if ej != 0 {
		j = 0
		k = bE
		goto a
	}
	ek = bE
	goto t
av:
	e5 = m.G1
	cb = ak + b9
	cc = m.Env.PyBytes_FromStringAndSize(m, cb, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[141]))) = cc
	if cc == 0 {
		goto u
	}
	e6 = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, cb+7, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[142]))) = cd
	if cd == 0 {
		goto u
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bg = 92
aw:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+973236+bg)))
	e9 = m.Env.PyObject_Hash(m, e8)
	a = m.M
	if e9 == -1 {
		goto n
	}
	cg = bg + 4
	if cg != 440 {
		bg = cg
		goto aw
	}
	fa = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	ch = 1
	am = m.Env.PyTuple_Pack(m, ch, b)
	a = m.M
	if am == 0 {
		goto ax
	}
	ci = m.G1
	cj = Fn11262(m, 0, ci+850352, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[143]))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ck {
		cm = cj
		goto ay
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cl
	if cl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[143])))
	cm = fc
ay:
	if cm != 0 {
		goto w
	}
ax:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto w
	}
	eb = 0
	ec = ch
aA:
	ed = eb
	ee = 0
	ef = ec
aB:
	t = ed
	u = ee
	v = 0
	w = ef
	x = 1
	goto e
as:
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e4+973236+aD+92))) = aF
	b9 = be + b5
	ca = bf + 1
	if ca != 85 {
		aD = aD + 4
		be = b9
		bf = ca
		goto ar
	}
	goto av
u:
	bD = 1
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		j = 0
		k = bD
		goto a
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		j = 0
		k = bD
		goto a
	}
	ek = bD
	goto t
w:
	bh = 0
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe != 0 {
		C = bh
		goto d
	}
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff != 0 {
		C = bh
		goto d
	}
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[144])))
	if fh == 0 {
		goto x
	}
	cn = 0
	bi = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[134])))
	fj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[145])))
	fk = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[146])))
	fl = m.Env.PyObject_SetAttr(m, fi, fj, fk)
	a = m.M
	if cn <= fl {
		goto x
	}
	ed = 0
	ee = cn
	ef = 1
	goto aB
d:
	eb = C
	ec = 1
	goto aA
x:
	bj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bj == 0 {
		C = bh
		goto d
	}
	fm = m.G1
	fn = m.Env.PyDict_GetItemString(m, bj, fm+17811)
	a = m.M
	if fn != 0 {
		goto aC
	}
	co = 0
	cp = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[134])))
	fp = m.Env.PyDict_SetItemString(m, bj, cp+17811, fo)
	a = m.M
	if fp < co {
		C = co
		goto d
	}
aC:
	y = m.G1
	bk = m.G11
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147]))) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[148]))) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[149]))) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150]))) = y + 973648
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151]))) = y + 973620
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152]))) = y + 973608
	cq = 0
	fq = Fn11263(m)
	a = m.M
	if fq < cq {
		C = cq
		goto d
	}
	cr = 0
	fr = Fn11264(m)
	a = m.M
	if fr < cr {
		C = cr
		goto d
	}
	aG = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[153])))
	F = Fn11265(m, ft, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	if F == aG {
		C = aG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	cs = 0
	ct = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[135])))
	fv = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[153])))
	fw = m.Env.PyDict_SetItem(m, fu, fv, F)
	a = m.M
	if !(cs <= fw) {
		cu = 1
		cv = 0
		aQ = cv
		aR = b
		aS = cv
		aT = cs
		aU = cu
		aV = F
		aW = cu
		goto ag
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	G = m.G1
	i1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i1
	fx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fD
	ad = Fn11266(m, b+64, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	if ad != 0 {
		goto aD
	}
	d8 = 0
	d9 = 3
aE:
	ea = 0
	N = ea
	D = b
	O = ea
	P = d8
	Q = d9
	R = 1
	goto g
aD:
	cy = 0
	aH = 1
	cz = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[135])))
	fF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[162])))
	fG = m.Env.PyDict_SetItem(m, fE, fF, ad)
	a = m.M
	if cy <= fG {
		goto aF
	}
	n = cy
	o = 3
	p = aH
c:
	d6 = 0
	t = n
	u = d6
	v = d6
	w = o
	x = p
	goto e
z:
	d8 = d7
	d9 = 93
	goto aE
aF:
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	c = m.G1
	i2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i2
	fH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fJ
	i3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = i5
	fK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	X = Fn11265(m, gh, b+64, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	cC = 15
	if X == bl {
		n = bl
		o = cC
		p = aH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	d = m.G1
	i6 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i6
	gi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gk
	i7 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = i9
	gl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gS
	bm = 0
aG:
	cD = *(*int32)(unsafe.Add(a, uint32(b+64+bm)))
	ae = Fn11267(m, X, cD)
	a = m.M
	if ae == 0 {
		goto B
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[135])))
	gV = m.Env.PyDict_SetItem(m, gU, cD, ae)
	a = m.M
	if gV < 0 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	cG = bm + 4
	if cG != 176 {
		bm = cG
		goto aG
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11268(m, an, b+60, b+48, b+44)
	a = m.M
	z = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g2
	ja = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ja
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[201])))
	r = Fn11265(m, g3, b+64, 9)
	a = m.M
	if r != 0 {
		goto aH
	}
	aJ = cH
	aK = 65
o:
	h = aJ
	f = aK
	i = 0
b:
	Fn11260(m, i)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn11260(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	hX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11260(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	hY = m.G3
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn11274(m, an, hZ)
	a = m.M
	if h0 == aq {
		dg = f
		goto aI
	}
	aL = m.G1
	Fn11275(m, aL+17811, f, aL+1668)
	a = m.M
	Fn11276(m, an, b+56, b+40, b+52)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[135])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[202])))
	h3 = m.G10
	h4 = m.Env.PyDict_SetItem(m, h1, h2, h3)
	a = m.M
	if 0 <= h4 {
		goto aJ
	}
	dg = 89
aI:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11277(m, an, h5, h6, h7)
	a = m.M
	n = aq
	o = dg
	p = aH
	goto c
E:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[182])))
	ag = Fn11272(m, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	if ag == bt {
		d7 = bt
		goto z
	}
	aM = 1
	aN = 93
	aO = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[153])))
	J = Fn11272(m, ii)
	a = m.M
	if J != 0 {
		goto aK
	}
	dh = 0
	t = dh
	u = aO
	v = dh
	w = aN
	x = aM
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	n = 0
	o = cC
	p = aH
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	H = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ha
	jb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = jb
	bn = b + 64
	bo = 0
aL:
	cK = 65
	cL = *(*int32)(unsafe.Add(a, uint32(bn)))
	l = Fn11267(m, r, cL)
	a = m.M
	if l == 0 {
		h = l
		f = cK
		i = r
		goto b
	}
	hb = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[135])))
	switch bo + -1 {
	case 0:
		goto aM
	default:
	case 2:
		goto aN
	}
	hi = m.Env.PyDict_SetItem(m, bp, cL, l)
	a = m.M
	if hi < 0 {
		h = l
		f = cK
		i = r
		goto b
	}
F:
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	cO = bo + 1
	if cO != 9 {
		bn = bn + 4
		bo = cO
		goto aL
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	aI = 0
	cR = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[135])))
	hk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[202])))
	hl = m.G9
	hm = m.Env.PyDict_SetItem(m, hj, hk, hl)
	a = m.M
	if aI <= hm {
		goto aO
	}
	aJ = aI
	aK = 77
	goto o
aN:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[193])))
	hh = m.Env.PyDict_SetItem(m, bp, hg, l)
	a = m.M
	if 0 <= hh {
		goto F
	}
	h = l
	f = 69
	i = r
	goto b
aM:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[191])))
	he = m.Env.PyDict_SetItem(m, bp, hd, l)
	a = m.M
	if 0 <= he {
		goto F
	}
	h = l
	f = 67
	i = r
	goto b
aO:
	cS = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[203])))
	ho = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[204])))
	e = Fn11269(m, hn, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	if e == 0 {
		h = aI
		f = 79
		i = 0
		goto b
	}
	ao = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[205])))
	hq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[204])))
	hr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[135])))
	hs = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[206])))
	A = Fn11270(m, ao+850320, hp, hq, hr, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	cT = 80
	if A == 0 {
		h = aI
		f = cT
		i = e
		goto b
	}
	ht = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hv = m.G11
	hw = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[207])))
	if hu != hv {
		goto aP
	}
	hx = m.Env.PyDict_SetItem(m, e, cU, A)
	a = m.M
	cV = hx
aQ:
	if 0 <= cV {
		goto aR
	}
	h = A
	f = cT
	i = e
	goto b
aP:
	hy = m.Env.PyObject_SetItem(m, e, cU, A)
	a = m.M
	cV = hy
	goto aQ
aR:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	cY = 84
	ap = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[208])))
	hA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[204])))
	hB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[135])))
	hC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[209])))
	I = Fn11270(m, ap+850336, hz, hA, hB, hC)
	a = m.M
	if I == 0 {
		h = 0
		f = cY
		i = e
		goto b
	}
	hD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hF = m.G11
	hG = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[210])))
	if hE != hF {
		goto aS
	}
	hH = m.Env.PyDict_SetItem(m, e, cZ, I)
	a = m.M
	c0 = hH
aT:
	if c0 < 0 {
		h = I
		f = cY
		i = e
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c1 {
		goto J
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c2
	if c2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c3 = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[203])))
	hK = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[138])))
	Y = Fn11271(m, hJ, hK, e)
	a = m.M
	if Y != 0 {
		goto aU
	}
	h = 0
	f = 79
	i = e
	goto b
aS:
	hI = m.Env.PyObject_SetItem(m, e, cZ, I)
	a = m.M
	c0 = hI
	goto aT
aU:
	hL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	c4 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[135])))
	hN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[203])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, Y)
	a = m.M
	if !(0 <= hO) {
		h = Y
		f = 79
		i = e
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c5 {
		goto K
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c6
	if c6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		goto L
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[203])))
	af = Fn11272(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	bq = 87
	if af == 0 {
		aJ = 0
		aK = bq
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = Fn11273(m, af, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	br = 0
	Fn11260(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		goto M
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	if Z == db {
		aJ = br
		aK = bq
		goto o
	}
	dc = 0
	dd = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[135])))
	hS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[177])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, Z)
	a = m.M
	if hT < dc {
		h = dc
		f = bq
		i = Z
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
N:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11260(m, hU)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	hV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11260(m, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	hW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11260(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	goto E
aJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11260(m, h8)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11260(m, h9)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11260(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+48))
	id = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11277(m, an, ib, ic, id)
	a = m.M
	goto E
aK:
	ij = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[211])))
	ik = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if dj == 0 {
		goto aV
	}
	il = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, J, di)
	a = m.M
	K = il
aW:
	if K != 0 {
		goto aX
	}
	t = 0
	u = aO
	v = J
	w = aN
	x = aM
	goto e
aV:
	im = m.Env.PyObject_GetAttr(m, J, di)
	a = m.M
	K = im
	goto aW
aX:
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dl
	if dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[145])))
	ah = Fn11272(m, io)
	a = m.M
	if ah == 0 {
		t = K
		u = aO
		v = 0
		w = aN
		x = aM
		goto e
	}
	ar = Fn11278(m, K, ah)
	a = m.M
	if ar == 0 {
		t = K
		u = aO
		v = ah
		w = aN
		x = aM
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dn
	if dn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto Q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = Fn11273(m, ag, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	Fn11260(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto R
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ds {
		goto S
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dt
	if dt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	if as == bv {
		d7 = bv
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[180])))
	aa = Fn11272(m, iq)
	a = m.M
	if aa == 0 {
		dw = 0
		S = bw
		q = b
		T = dw
		U = dw
		aw = 94
		ax = 1
		goto h
	}
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[153])))
	L = Fn11272(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	B = 1
	bx = 94
	dx = 0
	if L == 0 {
		t = dx
		u = aa
		v = 0
		w = bx
		x = B
		goto e
	}
	it = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[212])))
	iu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if dz == 0 {
		goto aY
	}
	iv = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, L, dy)
	a = m.M
	ai = iv
aZ:
	if ai != 0 {
		goto a0
	}
	t = dx
	u = aa
	v = 0
	w = bx
	x = B
	goto e
aY:
	iw = m.Env.PyObject_GetAttr(m, L, dy)
	a = m.M
	ai = iw
	goto aZ
a0:
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		goto U
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	at = Fn11273(m, aa, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	Fn11260(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		goto V
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dD
	if dD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	dE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dE {
		goto W
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dF
	if dF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	by = 0
	if at == by {
		n = by
		o = bx
		p = B
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dG {
		goto X
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dH
	if dH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[202])))
	s = Fn11272(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	dI = 95
	if s == 0 {
		n = by
		o = dI
		p = B
		goto c
	}
	iz = m.G9
	if s == iz {
		goto Y
	}
	iA = m.G10
	if s == iA {
		goto Y
	}
	iB = m.G5
	if s != iB {
		goto a1
	}
Y:
	iC = m.G9
	dL = base.B2i32(s == iC)
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto Z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	if dL != 0 {
		goto a3
	}
	dO = 96
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[184])))
	au = Fn11272(m, iE)
	a = m.M
	if au == 0 {
		n = bz
		o = dO
		p = B
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	av = Fn11273(m, au, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	dP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dP {
		goto aa
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dQ
	if dQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aa:
	if av == 0 {
		n = bz
		o = dO
		p = B
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dR {
		goto ab
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dS
	if dS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
a3:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[202])))
	bA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[134])))
	iF = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iF)+76))
	if dV == 0 {
		goto a4
	}
	iG = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, bA, dU, 0)
	a = m.M
	dW = iG
a5:
	dX = 0
	if dX <= dW {
		goto a6
	}
	n = dX
	o = 98
	p = B
	goto c
a1:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dK < dJ {
		n = dJ
		o = dI
		p = B
		goto c
	}
	dL = dK
	goto a2
a4:
	iH = m.Env.PyObject_SetAttr(m, bA, dU, int32(0))
	a = m.M
	dW = iH
	goto a5
a6:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[184])))
	bB = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[134])))
	iI = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iI)+76))
	if d0 == 0 {
		goto a7
	}
	iJ = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, bB, dZ, 0)
	a = m.M
	d1 = iJ
a8:
	bC = 0
	if bC <= d1 {
		goto a9
	}
	n = bC
	o = 99
	p = B
	goto c
a7:
	iK = m.Env.PyObject_SetAttr(m, bB, dZ, int32(0))
	a = m.M
	d1 = iK
	goto a8
a9:
	aj = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	if aj == 0 {
		C = bC
		goto d
	}
	d2 = 0
	d3 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[135])))
	iM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[213])))
	iN = m.Env.PyDict_SetItem(m, iL, iM, aj)
	a = m.M
	if iN < d2 {
		C = d2
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d4 {
		E = b
		goto f
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d5
	if d5 != 0 {
		E = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	E = b
	goto f
ah:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV != 0 {
		E = q
		goto f
	}
	iW = m.G1
	iX = m.G3
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	m.Env.PyErr_SetString(m, iY, iW+17806)
	a = m.M
	E = q
	goto f
aj:
	eH = 0
	goto ak
}
