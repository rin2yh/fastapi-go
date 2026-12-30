//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p54"
	"unsafe"
)

func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 18628
	gD = m.G13
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, aX+88888, b)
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
	Fn363(m, gy+44184, 656, gy+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs + 18628
	ie = m.G13
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, bs+88888, b+32)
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
	Fn363(m, gn+44184, aR, gn+1587)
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
	gH = Fn574(m, l3, cp, b+64, b+80, l2, aW, gG+44600)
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
	gC = Fn574(m, l3, cp, b+64, b+80, l2, aW, gB+44600)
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
	gP = m.G15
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
	bD = Fn366(m, bC)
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
	g1 = m.G28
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
	g = Fn352(m, K, a0, aZ, cY)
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
	hL = m.G28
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
	an = Fn352(m, P, a8, a9, eo)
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
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cT, gY)
	a = m.M
	if gZ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	bJ = Fn366(m, bI)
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
	g6 = m.G15
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dm, g7)
	a = m.M
	if g8 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dn = Fn366(m, bP)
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
	Fn363(m, a6+44184, 662, a6+1587)
	a = m.M
	Fn587(m, I, b+104, b+100, b+108)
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
	hC = m.G28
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
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, dQ, hv)
	a = m.M
	if hw == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dR = Fn366(m, b1)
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
	Fn404(m, aG, eb, eb)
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
	hO = Fn642(m, Q, E)
	a = m.M
	ce = hO
aF:
	if ce == 0 {
		U = bd
		goto q
	}
U:
	eN = m.G1
	Fn363(m, eN+44184, 667, eN+1587)
	a = m.M
	Fn587(m, aB, b+108, b+104, b+100)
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
	Fn587(m, aM, b+96, b+92, b+88)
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
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, ej, hI)
	a = m.M
	if hJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	b7 = Fn366(m, b6)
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
	hY = m.G15
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, eR, hZ)
	a = m.M
	if h0 == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	eS = Fn366(m, cf)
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
	h6 = m.G10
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
	h8 = m.G28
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
	Fn404(m, aJ, ff, ff)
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
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 18628
	gK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	cu = al + 4318
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	if l2 < 2 {
		goto aM
	}
	cv = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cv
	gL = m.G13
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, al+88888, b)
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
	Fn2215(m, gv+67542, 419, gv+741)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 18628
	i3 = m.G13
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, bh+88888, b+80)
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
	Fn2215(m, f0+67542, af, f0+741)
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
	gz = Fn2322(m, l3, l1+l2<<2, b+112, b+144, l2, bo, gy+68419)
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
	cu = al + 5029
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
	gQ = m.G15
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, cz, gR)
	a = m.M
	if gS == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cA = Fn2218(m, by)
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
	iZ = Fn2337(m)
	a = m.M
	if iZ != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fB
	fE = m.G1
	if H != 0 {
		goto bg
	}
	fF = 18628
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE + fF
	i0 = m.G38
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, fE+37992, b+64)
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
	r = Fn2328(m, L, bK, bK)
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
	g3 = m.G28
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
	D = Fn2205(m, ar, cN, cO, cP)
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
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, cH, g0)
	a = m.M
	if g1 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cI = Fn2218(m, bz)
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
	he = m.G11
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
	hg = m.G11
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
	hr = m.G28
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
	E = Fn2205(m, at, do, dn, bG)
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
	hn = m.G15
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dh, ho)
	a = m.M
	if hp == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	di = Fn2218(m, bD)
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
	u = Fn2197(m, hZ)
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
	v = Fn2197(m, h7)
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
	ie = m.G11
	if r == ie {
		goto as
	}
	ig = m.G12
	if r == ig {
		goto as
	}
	ih = m.G5
	if r != ih {
		goto ce
	}
as:
	ii = m.G11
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
	w = Fn2197(m, ix)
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
	ew = Fn2339(m, N, in, 1, bN)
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
	ex = Fn2365(m, F, O)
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
	P = Fn2339(m, f, ip, 1, eC)
	a = m.M
	if P == eC {
		eL = bM
		goto ax
	}
	Q = Fn2204(m, d, P)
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
	aR = Fn2340(m, d, G, G, b+172, G, G, G, G)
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
	eO = Fn2339(m, aQ, iv, 1, 0)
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
	eI = Fn2366(m, Q, ir, 58)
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
	aQ = Fn2339(m, f, it, 2, 1)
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
	iE = m.G21
	if e2 == iE {
		goto cu
	}
	iF = m.G20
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
	iI = m.G38
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+88972, b+32)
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
	fb = 18628
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fa + fb
	iL = m.G38
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, fa+37992, b+48)
	a = m.M
	z = g
	A = e
	B = n
	C = e9
	goto b
cF:
	fb = 89434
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
	iQ = Fn2335(m, iP, 2)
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
	fF = 89434
	goto bh
}
func Fn3643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ht = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 30201
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 18628
	f1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aQ
	}
	cf = aw + 4318
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	if l2 < 2 {
		goto aS
	}
	cg = 3
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	f2 = m.G13
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, aw+88888, b)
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
	Fn3477(m, fV+30194, 229, fV+1979)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi + 30201
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi + 18628
	hq = m.G13
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, bi+88888, b+48)
	a = m.M
	goto k
d:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	f5 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[42])))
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
	Fn3477(m, fx+30194, ap, fx+1979)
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
	fY = Fn3620(m, l3, l1+l2<<2, b+80, b+104, l2, bn, fX+30201, b8)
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
	cf = aw + 5029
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
	cj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[43])))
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
	gd = m.G41
	Y = Fn3502(m, gd, b+84, -2147483647, by)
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
	Fn3477(m, eM+30194, ah, eM+1979)
	a = m.M
	Fn3478(m, aR, b+116, b+120, b+124)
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
	hk = m.G11
	if r == hk {
		goto am
	}
	hl = m.G12
	if r == hl {
		goto am
	}
	hm = m.G5
	if r != hm {
		goto be
	}
am:
	hn = m.G11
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
	Fn3522(m, hp, ai, aj, ak)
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
	ez = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[44])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[45])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[46])))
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
	gk = m.G28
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
	g = Fn3502(m, ay, cF, cG, bA)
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
	gr = m.G28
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
	d = Fn3502(m, K, aT, aS, cW)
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
	gs = m.G11
	if d == gs {
		goto av
	}
	gt = m.G12
	if d == gt {
		goto av
	}
	gu = m.G5
	if d != gu {
		goto bx
	}
av:
	gv = m.G11
	c5 = base.B2i32(d == gv)
by:
	if c5 == 0 {
		goto bz
	}
	c6 = Fn3633(m, d, X)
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
	Fn3459(m, ad)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn3459(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bX
	Fn3459(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	Fn3479(m, aX, S, Q, R)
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
	dd = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[45])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[46])))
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
	gH = m.G28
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
	t = Fn3502(m, aC, ds, dt, bI)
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
	gM = m.G28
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
	aD = Fn3502(m, T, aY, aZ, dJ)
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
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[44])))
	a0 = Fn3494(m, l, gO, dY)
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
	gY = m.G28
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
	a5 = Fn3502(m, U, a4, a3, eh)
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
	gC = m.G13
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+52105, b+32)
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
	Fn3477(m, d3+30194, 244, d3+1979)
	a = m.M
	Fn3478(m, aX, b+120, b+124, b+116)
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
	u = Fn3494(m, l, aE, 0)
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
	gP = m.G11
	if u == gP {
		goto aK
	}
	gQ = m.G12
	if u == gQ {
		goto aK
	}
	gR = m.G5
	if u != gR {
		goto b8
	}
aK:
	gS = m.G11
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
	Fn3522(m, gU, ad, bP, bQ)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	a2 = a1
aa:
	Fn3479(m, aX, S, Q, R)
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
	g7 = m.Env.Py_EnterRecursiveCall(m, g6+9520)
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
	ha = m.G16
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+36487)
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
	hf = m.Env.Py_EnterRecursiveCall(m, he+9520)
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
	hi = m.G16
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	m.Env.PyErr_SetString(m, hj, hh+36487)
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
func Fn4069(m *base.Module, l0 int32, l1 int32) int32 {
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
	f7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[47])))
	aW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[48])))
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
	gc = m.G11
	if o == gc {
		goto Z
	}
	gd = m.G12
	if o == gd {
		goto Z
	}
	ge = m.G5
	if o != ge {
		goto a2
	}
Z:
	gf = m.G11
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
	gg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[47])))
	aY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[49])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[50])))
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
	Fn3895(m, f3+81875, s, f3+820)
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
	f9 = m.G15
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
	aX = Fn3919(m, aW)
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
	gy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[47])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[51])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[47])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[52])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[47])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[53])))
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
	gO = m.G28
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
	t = Fn3901(m, ak, ct, cu)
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
	cE = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[54])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[55])))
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
	gT = m.G28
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
	c = Fn3901(m, al, cS, cT)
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
	gX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[47])))
	bf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[50])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[47])))
	bh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[56])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[58])))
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
	Fn3895(m, ep+81875, B, ep+820)
	a = m.M
	Fn3896(m, am, b+28, b+20, b+24)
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
	hP = m.G11
	if n == hP {
		goto as
	}
	hQ = m.G12
	if n == hQ {
		goto as
	}
	hR = m.G5
	if n != hR {
		goto bH
	}
as:
	hS = m.G11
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
	Fn3972(m, hU, V, W, X)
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
	hV = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[47])))
	bq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[59])))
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
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		ac = b5
		goto e
	}
	b7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	ac = b7
	goto e
a4:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ay
	}
	gi = m.G15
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
	aZ = Fn3919(m, aY)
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
	gn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[47])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[49])))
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
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[56])))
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
	gq = m.G15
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
	a1 = Fn3919(m, a0)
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
	gA = m.G15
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
	a6 = Fn3919(m, a5)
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
	gF = m.G15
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
	a8 = Fn3919(m, a7)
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
	gK = m.G15
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cn, gL)
	a = m.M
	if gM != 0 {
		goto b2
	}
	d = 0
	goto a
aE:
	co = Fn3919(m, a9)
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
	gZ = m.G15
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
	bg = Fn3919(m, bf)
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
	g4 = m.G15
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dd, g5)
	a = m.M
	if g6 != 0 {
		goto cb
	}
	U = I
	goto k
aK:
	de = Fn3919(m, bh)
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
	hd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[47])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[50])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[47])))
	bk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[56])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[60])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[57])))
	hq = m.G11
	if l == dF {
		K = hq
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hr = m.G26
	if dG != hr {
		goto cj
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	ht = m.G12
	hu = m.G11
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
	dT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[61])))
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
	hf = m.G15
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
	bj = Fn3919(m, bi)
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
	hk = m.G15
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
	bl = Fn3919(m, bk)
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
	hC = m.Env.Py_EnterRecursiveCall(m, hB+9520)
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
	hF = m.G16
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetString(m, hG, hE+36487)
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
	hv = m.G27
	if dG != hv {
		goto cs
	}
	im = *(*float64)(unsafe.Add(a, uint32(l)+8))
	hw = m.G12
	hx = m.G11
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
	hK = m.Env.Py_EnterRecursiveCall(m, hJ+9520)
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
	hN = m.G16
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+36487)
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
	hX = m.G15
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, ff, hY)
	a = m.M
	if hZ == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fg = Fn3919(m, bq)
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
	ig = m.G12
	fG = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < fG {
		goto cL
	}
	ih = m.G12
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
	ii = m.G12
	if g == 0 {
		aR = ii
		goto Y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	ij = m.G12
	if 1073741823 < fM {
		aR = ij
		goto Y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	ik = m.G12
	if fN != 0 {
		aR = ik
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	il = m.G12
	aR = il
Y:
	bF = aR
	bG = L
	goto a8
}
func Fn6604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gf = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gf
	iy = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf + 18628
	gi = m.G13
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bf+88888, b+16)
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
	Fn6328(m, gd+17400, 417, gd+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF + 18628
	iv = m.G13
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, bF+88888, b+48)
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
	gt = m.G9
	gu = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[64])))
	if cv == gt {
		goto aO
	}
	gv = m.G22
	if cv != gv {
		goto aP
	}
aO:
	gw = Fn6569(m, f, cw)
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
	aO = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[65])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[66])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[67])))
	g1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if cK == 0 {
		goto aU
	}
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+9520)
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
	g6 = m.G16
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+36487)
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
	Fn6328(m, fK+17400, aw, fK+2057)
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
	gm = Fn6525(m, l3, cl, b+88, bN, b+80, l2, be, gl+17533, bN)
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
	gh = Fn6525(m, l3, cl, b+88, bK, b+80, l2, be, gg+17533, bK)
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
	hL = Fn6572(m, ad, dK, b+100, b+108, b+104, dJ)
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
	dR = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[68])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[69])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[70])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[71])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[72])))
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
	gF = m.G11
	if A == gF {
		goto af
	}
	gG = m.G12
	if A == gG {
		goto af
	}
	gH = m.G5
	if A != gH {
		goto bh
	}
af:
	gI = m.G11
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
	gB = m.G27
	if bR == gB {
		goto k
	}
	gC = m.G26
	if bR != gC {
		goto bj
	}
	if e == aO {
		goto r
	}
	goto k
bj:
	gD = m.G10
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
	gR = m.G11
	if B == gR {
		goto ah
	}
	gS = m.G12
	if B == gS {
		goto ah
	}
	gT = m.G5
	if B != gT {
		goto bk
	}
ah:
	gU = m.G11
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
	gN = m.G27
	if bT == gN {
		goto m
	}
	gO = m.G26
	if bT != gO {
		goto bm
	}
	if e != aP {
		goto m
	}
	aQ = 1
	goto n
bm:
	gP = m.G10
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
	g8 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[69])))
	bW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[73])))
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
	he = m.G28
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
	i = Fn6326(m, aU, cY, cZ, c0)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[74])))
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
	ha = m.G15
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
	bX = Fn6335(m, bW)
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[75])))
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
	hl = m.G11
	if d == hl {
		goto an
	}
	hm = m.G12
	if d == hm {
		goto an
	}
	hn = m.G5
	if d != hn {
		goto bG
	}
an:
	ho = m.G11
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
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = dn + 13808
	hs = m.G4
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, dn+89139, b)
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
	hz = m.G21
	if dx == hz {
		goto ab
	}
	hA = m.G20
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
	hw = m.G9
	hx = m.G1
	if do == hw {
		goto bO
	}
	dp = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[77])))
	hy = m.G22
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
	hE = m.G15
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
	b8 = Fn6335(m, b7)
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
	hX = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[79])))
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
		hS = Fn6336(m, u, aF)
		a = m.M
		o = hS
		goto aa
	}
bW:
	hT = Fn6337(m, u, aF)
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[80])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[81])))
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
	v = Fn6560(m, i, aI, aI-el, aI, aI, aI, 1)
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
	h3 = m.G9
	k = Fn6326(m, h3, b+92, -2147483647, ce)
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[82])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[66])))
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
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[83])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[66])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[84])))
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
	aK = Fn6557(m, g, v, eM)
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
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[85])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[86])))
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
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[87])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[70])))
	E = Fn6325(m, iq)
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
	eW = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[88])))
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
func Fn6617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fK, b, cl, fL, aO, cm, bC, cn, bD, co, bE, fM, fN, bF, cp, bG int32
	var cq, aP, fO, fP, fQ, bH, fR, fS, cr, bI, bJ, cs, fT, ct, cu, bK int32
	var aj, ak, fU, fV, fW, fX, cv, H, D, cw, fY, fZ, cx, f0, f1, f2 int32
	var f, bL, f3, at, f4, f5, bM, f6, f7, f8, f9, I, ga, gb, gc, gd int32
	var ge, bN, cy, cz, cA, cB, gf, au, gg, gh, bO, gi, gj, gk, gl, J int32
	var gm, gn, gp, gq, gr, bP, cC, cD, w, av, cE, cF, al, cG, cH, cI int32
	var gs, bQ, gt, aw, cJ, cK, gu, gv, gw, cL, K, gx, gy, bR, bS, cM int32
	var cN, cO, cP, am, cQ, U, cR, gz, ax, cS, gA, cT, cU, bT, cV, cW int32
	var cX, cY, cZ, d, c0, c1, c2, c3, gB, bU, gC, ay, c4, c5, gD, gE int32
	var gF, c6, bV, Q, c7, c8, gG, gH, c9, az, da, db, dc, gI, gJ, aQ int32
	var bW, dd, de, df, dg, aA, an, dh, di, dj, e, dk, dl, dm, dn, do int32
	var dp, bX, gK, dq, gL, bY, gM, aB, dr, ds, gN, gO, gP, dt, gQ, bZ int32
	var gR, gS, du, gT, dv, gU, gV, z, dw, dx, dy, gW, gX, j, dz, b0 int32
	var dA, dB, dC, aR, gY, dD, gZ, dE, g0, g1, A, dF, g2, g3, c, dG int32
	var b1, dH, dI, dJ, b2, g4, g5, g6, g7, dK, dL, dM, dN, b3, g8, g9 int32
	var k, dO, dP, dQ, ha, dR, hb, hc, hd, he, hf, hg, R, dS, dT, dU int32
	var ao, ap, hh, hi, x, y, b4, hj, aq, dV, dW, dX, b5, dY, dZ, d0 int32
	var hk, d1, hl, d2, hm, hn, E, d3, d4, d5, d6, ho, hp, hq, hr, B int32
	var d7, d8, d9, hs, ht, ar, ea, b6, eb, ec, ed, ee, hu, ef, eg, eh int32
	var ei, ej, ek, aC, el, hv, hw, aD, em, en, eo, ep, aE, b7, hx, L int32
	var eq, er, b8, aS, aT, es, et, b9, C, eu, hy, hz, hA, hB, ev, hC int32
	var ew, hD, hE, V, ex, hF, hG, hH, ey, ez, ca, cb, hI, hJ, S, eA int32
	var hK, eB, hL, eC, hM, hN, aU, eD, eE, aV, eF, aF, aG, aH, aI, eG int32
	var hO, cc, hP, aJ, eH, eI, hQ, hR, hS, eJ, N, hT, eK, hU, eL, hV int32
	var hW, aW, eM, eN, eO, cd, aK, eP, as, aX, aY, aZ, a0, a1, a2, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, aL, ce, cf, cg, eZ, ch, ci, e0 int32
	var e1, T, W, hX, e2, hY, e3, hZ, h0, a3, h1, cj, a4, e4, e5, ck int32
	var h2, h3, a5, O, h4, X, Y, Z, P, a6, a7, F, e6, e7, a8, a9 int32
	var ba, G, g, l, h, n, o, p, i, q, r, s, t, u, v, bb int32
	var e8, e9, fa, fb, fc, fd, bc, fe, ff, fg, fh, fi, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var fj, fk, aa, ab, ac, ad, ae, af, ag, ah, ai, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, bx, fB, fC, by, fD int32
	var fE, aM, bz, h5, h6, h7, bA, fF, fG, bB, fH, fI, fJ, aN int32
	var h8 int64
	_, _, _ = fQ, hd, h7
	fK = m.G0
	b = fK - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cl = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fL
	h8 = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h8
	if l3 == 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto d
	}
	if aO == 0 {
		goto O
	}
	cm = l1 + l2<<2
	switch l2 {
	case 0:
		goto aI
	case 1:
		goto P
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 18628
	fO = m.G13
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aP+88888, b+16)
	a = m.M
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bB == 0 {
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fH {
		goto m
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fI
	if fI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
m:
	fJ = m.G1
	Fn6328(m, fJ+17369, 501, fJ+2057)
	a = m.M
	aN = 0
f:
	m.G0 = b + 112
	return aN
d:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA == 0 {
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fF {
		goto e
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fG
	if fG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz + 18628
	h5 = m.G13
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, bz+88888, b+48)
	a = m.M
	goto d
aL:
	aM = aj + 2
	goto c
aM:
	aM = aj + 3
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fY = m.G9
	fZ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[64])))
	if cw == fY {
		goto aN
	}
	f0 = m.G22
	if cw != f0 {
		goto aO
	}
aN:
	f1 = Fn6569(m, D, cx)
	a = m.M
	f = f1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	bL = 502
	if f == 0 {
		goto n
	}
	f3 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[65])))
	f4 = m.G5
	if at != f4 {
		goto aQ
	}
	f5 = m.G5
	if f != f5 {
		goto h
	}
o:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto Q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
aR:
	cI = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[69])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[89])))
	gt = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bQ, gt)
	a = m.M
	if aw == 0 {
		goto aS
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cJ {
		K = aw
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cJ + 1
	K = aw
R:
	gx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gy = m.G28
	if gx == gy {
		goto aT
	}
	am = K
	cQ = b + 84
	U = 0
	cR = -2147483648
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	gz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	if ax == 0 {
		c0 = am
		c1 = U
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cS {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS + 1
aW:
	gA = m.Env.PyObject_Vectorcall(m, am, cQ, cR, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gA
	if U == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cV {
		goto S
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = cW
	if cW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
S:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto T
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d != 0 {
		goto aX
	}
	c0 = 0
	c1 = cX
aV:
	a8 = c0
	a9 = c1
	ba = 503
q:
	G = 0
	g = a8
	l = G
	h = a9
	n = G
	o = G
	p = ba
	i = G
	q = G
	r = G
	s = G
	t = G
	u = G
	v = G
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e8 {
		goto r
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e9
	if e9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		goto s
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	if fb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto t
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == 0 {
		goto u
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fe {
		goto u
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ff
	if ff != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
u:
	if i == 0 {
		goto v
	}
	fg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fg {
		goto v
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fh
	if fh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	fi = m.G1
	Fn6328(m, fi+17369, p, fi+2057)
	a = m.M
	bd = l
	be = 0
	bf = n
	bg = o
	bh = q
	bi = r
	bj = s
	bk = t
	bl = u
	bm = v
U:
	if bd == 0 {
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		af = bj
		ag = bk
		ah = bl
		ai = bm
		goto w
	}
	bn = bd
	bo = be
	bp = bf
	bq = bg
	br = bh
	bs = bi
	bt = bj
	bu = bk
	bv = bl
	bw = bm
aY:
	fj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fj {
		aa = bo
		ab = bp
		ac = bq
		ad = br
		ae = bs
		af = bt
		ag = bu
		ah = bv
		ai = bw
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fk
	if fk != 0 {
		aa = bo
		ab = bp
		ac = bq
		ad = br
		ae = bs
		af = bt
		ag = bu
		ah = bv
		ai = bw
		goto w
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	aa = bo
	ab = bp
	ac = bq
	ad = br
	ae = bs
	af = bt
	ag = bu
	ah = bv
	ai = bw
w:
	if ab == 0 {
		goto x
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fl {
		goto x
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fm
	if fm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fn {
		goto y
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fo
	if fo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fp {
		goto z
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fq
	if fq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if ah == 0 {
		goto A
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fr {
		goto A
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fs
	if fs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ag == 0 {
		goto B
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ft {
		goto B
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fu
	if fu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	fv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fv {
		goto C
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fw
	if fw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	if ae == 0 {
		goto D
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto D
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fy
	if fy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		goto E
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bx == 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
F:
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if by == 0 {
		aN = aa
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fD {
		aN = aa
		goto f
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fE
	if fE != 0 {
		aN = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aN = aa
	goto f
V:
	cr = (2 - l2) & 3
	if cr == 0 {
		bK = l2
		goto aZ
	}
	bI = l2
	bJ = b + 72 + l2<<2
	cs = cr
a0:
	fT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if fT == 0 {
		aM = bI
		goto c
	}
	ct = bI + 1
	cu = cs + -1
	if cu != 0 {
		bI = ct
		bJ = bJ + 4
		cs = cu
		goto a0
	}
	bK = ct
aZ:
	if uint32(l2+1) < 3 {
		goto g
	}
	aj = bK
	ak = b + 72 + bK<<2
a1:
	fU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fU == 0 {
		aM = aj
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if fV != 0 {
		goto a2
	}
	aM = aj + 1
	goto c
aI:
	bH = 0
	fR = m.G1
	fS = Fn6525(m, l3, cm, b+80, bH, b+72, l2, aO, fR+17533, bH)
	a = m.M
	if fS < bH {
		goto d
	}
	goto V
O:
	if l2 != 2 {
		goto aK
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	goto g
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = co + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = 0
	fM = m.G1
	fN = Fn6525(m, l3, cm, b+80, bE, b+72, l2, aO, fM+17533, bE)
	a = m.M
	if fN < bE {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto V
aJ:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cn + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	goto P
a2:
	fW = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if fW == 0 {
		goto aL
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if fX == 0 {
		goto aM
	}
	cv = aj + 4
	if cv != 2 {
		aj = cv
		ak = ak + 16
		goto a1
	}
	goto g
aO:
	f2 = m.Env.PyObject_GetItem(m, D, cx)
	a = m.M
	f = f2
	goto aP
n:
	e7 = 0
	a8 = e7
	a9 = e7
	ba = bL
	goto q
W:
	e6 = 0
	a8 = e6
	a9 = e6
	ba = 503
	goto q
i:
	F = 0
	g = F
	l = d
	h = a6
	n = F
	o = F
	p = a7
	i = F
	q = F
	r = F
	s = F
	t = F
	u = F
	v = F
	goto a
b:
	P = 0
	g = P
	l = d
	h = X
	n = Y
	o = P
	p = Z
	i = P
	q = P
	r = P
	s = P
	t = P
	u = P
	v = P
	goto a
X:
	hX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[71])))
	hY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if e3 == 0 {
		goto a7
	}
	hZ = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, W, e2)
	a = m.M
	a3 = hZ
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	h1 = m.G5
	cj = 506
	a4 = 0
	if a3 == a4 {
		X = a4
		Y = h1
		Z = cj
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e4 {
		goto Y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e5
	if e5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	ck = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ck
	h2 = m.G5
	if ck == 0 {
		X = a4
		Y = h2
		Z = cj
		goto b
	}
	h3 = m.G5
	a5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a5 == 0 {
		X = a4
		Y = h3
		Z = cj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = a3
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	h4 = m.G5
	bn = d
	bo = a5
	bp = h4
	bq = O
	br = O
	bs = O
	bt = O
	bu = O
	bv = O
	bw = O
	goto aY
Z:
	T = 0
	g = T
	l = d
	h = e1
	n = e
	o = T
	p = 509
	i = T
	q = T
	r = T
	s = T
	t = T
	u = T
	v = j
	goto a
G:
	e0 = 0
	g = ch
	l = d
	h = R
	n = e
	o = c
	p = 513
	i = ci
	q = e0
	r = e0
	s = b5
	t = aq
	u = k
	v = j
	goto a
aa:
	ch = 0
	ci = ap
	goto G
H:
	eZ = 0
	g = ce
	l = d
	h = cf
	n = e
	o = c
	p = cg
	i = eZ
	q = eZ
	r = L
	s = x
	t = y
	u = k
	v = j
	goto a
ab:
	ce = eu
	cf = C
	cg = b9
	goto H
ac:
	aL = 0
	g = eR
	l = eS
	h = eT
	n = eU
	o = eV
	p = eW
	i = eX
	q = aL
	r = aL
	s = aL
	t = aL
	u = aL
	v = eY
	goto a
j:
	eQ = 0
	eR = eQ
	eS = aX
	eT = aY
	eU = aZ
	eV = a0
	eW = a1
	eX = eQ
	eY = a2
	goto ac
ad:
	eG = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[69])))
	cc = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[70])))
	hP = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hO, cc, hP)
	a = m.M
	if aJ == 0 {
		goto a9
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		N = aJ
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eH + 1
	N = aJ
ae:
	hT = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[71])))
	hU = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if eL == 0 {
		goto ba
	}
	hV = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, N, eK)
	a = m.M
	aW = hV
bb:
	eM = 518
	if aW == 0 {
		aX = aF
		aY = N
		aZ = aG
		a0 = aH
		a1 = eM
		a2 = aI
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto af
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd != 0 {
		goto bc
	}
	eP = 0
bd:
	eR = 0
	eS = aF
	eT = eP
	eU = aG
	eV = aH
	eW = eM
	eX = aW
	eY = aI
	goto ac
ag:
	if cB != 0 {
		goto o
	}
	gf = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[72])))
	gg = m.G5
	if au != gg {
		goto be
	}
	gh = m.G5
	if f != gh {
		goto k
	}
	av = 1
l:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if av == al {
		aF = al
		aG = al
		aH = al
		aI = al
		goto ad
	}
	goto aR
h:
	I = m.Env.PyObject_RichCompare(m, f, at, int32(2))
	a = m.M
	if I == 0 {
		goto n
	}
	ga = m.G11
	if I == ga {
		goto ai
	}
	gb = m.G12
	if I == gb {
		goto ai
	}
	gc = m.G5
	if I != gc {
		goto bf
	}
ai:
	gd = m.G11
	bN = base.B2i32(I == gd)
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto aj
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	cA = 0
	if cA <= bN {
		cB = bN
		goto ag
	}
	a8 = 0
	a9 = cA
	ba = bL
	goto q
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = m.G27
	if bM == f6 {
		goto h
	}
	f7 = m.G26
	if bM != f7 {
		goto bh
	}
	if f == at {
		goto o
	}
	goto h
bh:
	f8 = m.G10
	if bM != f8 {
		goto h
	}
	if f == at {
		goto o
	}
	f9 = m.Env.PyUnicode_Equal(m, f, at)
	a = m.M
	cB = base.B2i32(f9 != 0)
	goto ag
bf:
	ge = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	bN = ge
	goto bg
k:
	J = m.Env.PyObject_RichCompare(m, f, au, int32(2))
	a = m.M
	if J == 0 {
		goto n
	}
	gm = m.G11
	if J == gm {
		goto ak
	}
	gn = m.G12
	if J == gn {
		goto ak
	}
	gp = m.G5
	if J != gp {
		goto bi
	}
ak:
	gq = m.G11
	bP = base.B2i32(J == gq)
bj:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	w = 0
	if bP < w {
		g = w
		l = w
		h = w
		n = w
		o = w
		p = bL
		i = w
		q = w
		r = w
		s = w
		t = w
		u = w
		v = w
		goto a
	}
	av = bP
	goto l
be:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gi = m.G27
	if bO == gi {
		goto k
	}
	gj = m.G26
	if bO != gj {
		goto bk
	}
	if f != au {
		goto k
	}
	av = 1
	goto l
bk:
	gk = m.G10
	if bO != gk {
		goto k
	}
	if f == au {
		av = 1
		goto l
	}
	gl = m.Env.PyUnicode_Equal(m, f, au)
	a = m.M
	av = base.B2i32(gl != 0)
	goto l
bi:
	gr = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	bP = gr
	goto bj
aS:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bl
	}
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cK, gv)
	a = m.M
	if gw == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cL = Fn6335(m, bQ)
	a = m.M
	if cL == 0 {
		goto W
	}
	K = cL
	goto R
aT:
	bR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cM {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cM + 1
bm:
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cO {
		goto am
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cP
	if cP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	am = bR
	cQ = b + 80
	U = bS
	cR = 1
	goto aU
aX:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	c3 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[69])))
	bU = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[91])))
	gC = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bU, gC)
	a = m.M
	if ay == c2 {
		goto bo
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c4 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	Q = ay
bq:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
br:
	c8 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	c9 = 0
	az = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483646), c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	dc = 504
	if az == 0 {
		a6 = c9
		a7 = dc
		goto i
	}
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gJ = m.G28
	if gI == gJ {
		goto bs
	}
	aA = Q
	an = 0
	dh = b + 84
	di = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	dj = 0
	e = Fn6326(m, aA, dh, di, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if an == dj {
		goto I
	}
	dk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dk {
		goto I
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dl
	if dl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ao:
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		goto ap
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ap:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	if e == bX {
		a6 = bX
		a7 = dc
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gK = m.G5
	if e != gK {
		goto bu
	}
	dq = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[69])))
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[70])))
	gM = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bY, gM)
	a = m.M
	if aB == 0 {
		goto bv
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dr + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	W = aB
	goto X
bo:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aq
	}
	gD = m.G15
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c5, gE)
	a = m.M
	if gF != 0 {
		goto bx
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	a6 = c6
	a7 = 504
	goto i
aq:
	bV = Fn6335(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	if bV != 0 {
		Q = bV
		goto bq
	}
	a6 = 0
	a7 = 504
	goto i
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bs:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dd + 1
by:
	de = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < de {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = de + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto ar
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	aA = aQ
	an = bW
	dh = b + 80
	di = 2
	goto bt
bu:
	gS = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[92])))
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dv == 0 {
		goto bA
	}
	gU = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, e, du)
	a = m.M
	z = gU
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	dw = 507
	if z != 0 {
		goto bC
	}
	X = 0
	Y = e
	Z = dw
	goto b
bv:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto as
	}
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, ds, gO)
	a = m.M
	if gP != 0 {
		goto bD
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt
	gQ = m.G5
	X = dt
	Y = gQ
	Z = 506
	goto b
as:
	bZ = Fn6335(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	gR = m.G5
	if bZ != 0 {
		W = bZ
		goto X
	}
	X = 0
	Y = gR
	Z = 506
	goto b
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bA:
	gV = m.Env.PyObject_GetAttr(m, e, du)
	a = m.M
	z = gV
	goto bB
bC:
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dx + 1
bE:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dy
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	j = m.Env.PyObject_VectorcallMethod(m, gX, b+80, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if dz < 1073741824 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
J:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	if j == aR {
		X = aR
		Y = e
		Z = dw
		goto b
	}
	gY = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[94])))
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dE == 0 {
		goto bG
	}
	g0 = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, H, dD)
	a = m.M
	A = g0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A == 0 {
		e1 = aR
		goto Z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	c = m.Env.PyObject_VectorcallMethod(m, g3, b+80, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	if dG < 1073741824 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
K:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	if c == b2 {
		e1 = b2
		goto Z
	}
	g4 = m.G11
	if c == g4 {
		goto at
	}
	g5 = m.G12
	if c == g5 {
		goto at
	}
	g6 = m.G5
	if c != g6 {
		goto bK
	}
at:
	g7 = m.G11
	dM = base.B2i32(c == g7)
bL:
	if dM == 0 {
		aF = d
		aG = e
		aH = c
		aI = j
		goto ad
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bM:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	k = m.Env.PyObject_VectorcallMethod(m, g9, b+80, int32(-2147483647), b3)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if k != 0 {
		goto bN
	}
	aX = d
	aY = b3
	aZ = e
	a0 = c
	a1 = 511
	a2 = j
	goto j
bF:
	b0 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dB = b0
bP:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto J
bO:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dA {
		goto J
	}
	dB = dA
	goto bP
bG:
	g1 = m.Env.PyObject_GetAttr(m, H, dD)
	a = m.M
	A = g1
	goto bH
bJ:
	b1 = dG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dI = b1
bR:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto K
bQ:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH
	goto bR
bK:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dK <= dL {
		dM = dL
		goto bL
	}
	aX = d
	aY = dK
	aZ = e
	a0 = c
	a1 = 510
	a2 = j
	goto j
bN:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dQ
	ha = m.G5
	if k != ha {
		goto bS
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dR + 13808
	hb = m.G4
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dR+89139, b)
	a = m.M
	he = m.G5
	dT = 512
	dU = he
bT:
	ao = 0
	g = dQ
	l = d
	h = ao
	n = e
	o = c
	p = dT
	i = ao
	q = ao
	r = ao
	s = ao
	t = ao
	u = dU
	v = j
	goto a
bU:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	hh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	x = ap
	y = ap
bV:
	b4 = 0
	hj = Fn6572(m, R, hi, b+100, b+108, b+104, hh)
	a = m.M
	switch hj + 1 {
	case 0:
		g = b4
		l = d
		h = R
		n = e
		o = c
		p = dS
		i = ap
		q = b4
		r = b4
		s = x
		t = y
		u = k
		v = j
		goto a
	case 1:
		goto bW
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto L
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto L
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dX
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == dX {
		goto M
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dY {
		goto M
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dZ
	if dZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	hk = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[68])))
	hl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if d2 == d0 {
		goto bX
	}
	hm = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, H, d1)
	a = m.M
	E = hm
bY:
	if E == 0 {
		goto aa
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	if d5 == 0 {
		goto av
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if d6 == 0 {
		goto av
	}
	ho = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, aq)
	a = m.M
	B = ho
aw:
	if B == 0 {
		ch = E
		ci = ap
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto ax
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d9 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d9 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	ar = m.Env.PyObject_VectorcallMethod(m, ht, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if ea < 1073741824 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
N:
	if ar == 0 {
		goto aa
	}
	ee = 0
	hu = m.Env.PyObject_SetItem(m, k, aq, ar)
	a = m.M
	if ee <= hu {
		goto b1
	}
	ch = ee
	ci = 0
	goto G
bS:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[77])))
	R = Fn6573(m, k, hg, b+96, b+92)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	dS = 512
	if R != 0 {
		goto bU
	}
	dT = dS
	dU = k
	goto bT
bW:
	eh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ek {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ek + 1
b2:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		b8 = ej
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	el = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aD = m.Env.PyObject_VectorcallMethod(m, hw, b+80, int32(-2147483645), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	aE = 0
	if aD == aE {
		b8 = aE
		goto az
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	hx = m.G9
	L = Fn6326(m, hx, b+84, -2147483647, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		goto aC
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = er
	if er != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	if L != 0 {
		goto b3
	}
	b8 = aE
az:
	aS = 0
	g = aS
	l = d
	h = b8
	n = e
	o = c
	p = 514
	i = aS
	q = aS
	r = aS
	s = x
	t = y
	u = k
	v = j
	goto a
bX:
	hn = m.Env.PyObject_GetAttr(m, H, d1)
	a = m.M
	E = hn
	goto bY
av:
	if d4 == 0 {
		goto b4
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if hp != 0 {
		hq = Fn6336(m, E, aq)
		a = m.M
		B = hq
		goto aw
	}
b4:
	hr = Fn6337(m, E, aq)
	a = m.M
	B = hr
	goto aw
b0:
	b6 = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ec = b6
b6:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto N
b5:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb
	goto b6
b1:
	ef = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	x = b5
	y = aq
	goto bV
b3:
	aT = Fn6618(m, L, k)
	a = m.M
	if aT == 0 {
		ce = 0
		cf = aE
		cg = 515
		goto H
	}
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aE:
	b9 = 516
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		ce = 0
		cf = aE
		cg = b9
		goto H
	}
	eu = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[83])))
	hA = m.Env.PyDict_SetItem(m, C, hz, L)
	a = m.M
	if hA < eu {
		goto ab
	}
	hB = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[86])))
	hC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if ew == 0 {
		goto b7
	}
	hD = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, H, ev)
	a = m.M
	V = hD
b8:
	if V == 0 {
		goto ab
	}
	ex = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[87])))
	hH = m.Env.PyDict_SetItem(m, C, hG, V)
	a = m.M
	if ex <= hH {
		goto b9
	}
	g = ex
	l = d
	h = C
	n = e
	o = c
	p = b9
	i = V
	q = 0
	r = L
	s = x
	t = y
	u = k
	v = j
	goto a
b7:
	hE = m.Env.PyObject_GetAttr(m, H, ev)
	a = m.M
	V = hE
	goto b8
b9:
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto aF
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ez
	if ez != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	ca = 517
	cb = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[70])))
	S = Fn6325(m, hJ)
	a = m.M
	if S == 0 {
		eA = 0
		g = cb
		l = d
		h = eA
		n = e
		o = c
		p = ca
		i = eA
		q = C
		r = L
		s = x
		t = y
		u = k
		v = j
		goto a
	}
	hK = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[88])))
	hL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eC == 0 {
		goto ca
	}
	hM = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, S, eB)
	a = m.M
	aU = hM
cb:
	if aU != 0 {
		goto cc
	}
	g = cb
	l = d
	h = S
	n = e
	o = c
	p = ca
	i = 0
	q = C
	r = L
	s = x
	t = y
	u = k
	v = j
	goto a
ca:
	hN = m.Env.PyObject_GetAttr(m, S, eB)
	a = m.M
	aU = hN
	goto cb
cc:
	eD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eD {
		goto aG
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eE
	if eE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	aV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aV == 0 {
		g = cb
		l = d
		h = 0
		n = e
		o = c
		p = ca
		i = aU
		q = C
		r = L
		s = x
		t = y
		u = k
		v = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = aU
	eF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eF + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = C
	bd = d
	be = aV
	bf = e
	bg = c
	bh = C
	bi = L
	bj = x
	bk = y
	bl = k
	bm = j
	goto U
aH:
	aX = aF
	aY = 0
	aZ = aG
	a0 = aH
	a1 = 518
	a2 = aI
	goto j
a9:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto ce
	}
	hQ = m.G15
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, eI, hR)
	a = m.M
	if hS == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eJ = Fn6335(m, cc)
	a = m.M
	if eJ == 0 {
		goto aH
	}
	N = eJ
	goto ae
ba:
	hW = m.Env.PyObject_GetAttr(m, N, eK)
	a = m.M
	aW = hW
	goto bb
cf:
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = aW
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	bd = aF
	be = aK
	bf = aG
	bg = aH
	bh = as
	bi = as
	bj = as
	bk = as
	bl = as
	bm = aI
	goto U
bc:
	aK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	if aK != 0 {
		goto cf
	}
	eP = cd
	goto bd
a7:
	h0 = m.Env.PyObject_GetAttr(m, W, e2)
	a = m.M
	a3 = h0
	goto a8
}
func Fn6794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, gL, b, cA, bG, bH, cB, bI, cC, bJ, cD, gM, gN, cE, gO, cF int32
	var gP, cG, bK, cH, gQ, cI, gR, cJ, bL, gS, aT, gT, gU, gV, aU, cK int32
	var cL, aV, cM, cN, aW, cO, bM, bN, bO, cP, gW, cQ, gX, cR, bP, gY int32
	var cS, gZ, cT, F, o, bQ, e, g0, cU, aX, cV, g1, Z, g2, cW, cX int32
	var cY, g3, g4, g5, aY, cZ, c0, aZ, c1, c2, c3, g6, c4, g7, g8, g9 int32
	var ha, c5, c6, c7, c8, bR, y, ac, k, c9, hb, hc, da, db, dc, a0 int32
	var a1, hd, dd, bS, de, df, dg, dh, di, he, bT, a2, a3, a4, dj, a5 int32
	var c, ad, a6, z, G, h, i, f, hf, hg, dk, hh, bU, dl, bV, dm int32
	var bW, dn, bX, do, dp, hi, hj, hk, ae, dq, dr, ds, dt, d, bY, du int32
	var dv, bZ, hl, hm, hn, dw, dx, a7, dy, ho, dz, a8, dA, dB, af, hp int32
	var hq, hr, hs, b0, dC, dD, dE, ht, hu, hv, a9, dF, ba, dG, p, hw int32
	var b1, H, ag, hx, hy, dH, dI, v, w, dJ, dK, dL, dM, hz, b2, dN int32
	var hA, hB, ah, dO, dP, dQ, dR, j, l, dS, hC, b3, hD, ai, dT, dU int32
	var hE, hF, hG, dV, A, hH, dW, hI, dX, hJ, hK, s, dY, dZ, d0, d1 int32
	var hL, hM, n, d2, b4, d3, d4, d5, P, d6, d7, hN, hO, hP, hQ, bb int32
	var hR, hS, aj, hT, hU, hV, d8, I, d9, hW, hX, ea, hY, hZ, ak, eb int32
	var ec, b5, h0, h1, ed, h2, ee, h3, h4, h5, ef, h6, eg, h7, h8, aa int32
	var Q, eh, ei, h9, ia, bc, ib, ic, id, ej, J, ek, ie, ig, ih, el int32
	var al, em, en, bd, ii, ij, eo, ep, eq, ik, b6, il, am, er, es, im int32
	var in, io, et, B, ip, eu, iq, ev, ir, is, g, ew, ex, ey, ez, eA int32
	var it, b7, iu, an, eB, eC, iv, iw, ix, eD, C, iy, eE, iz, eF, iA int32
	var iB, q, be, eG, eH, eI, iC, eJ, iD, eK, iE, iF, ab, eL, eM, iG int32
	var iH, ao, eN, eO, eP, eQ, eR, eS, iI, iJ, r, eT, eU, eV, eW, eX int32
	var eY, b8, eZ, e0, iK, iL, iM, iN, K, iO, e1, iP, e2, iQ, iR, t int32
	var e3, e4, e5, e6, iS, iT, x, e7, b9, e8, e9, fa, bf, fb, iU, iV int32
	var iW, iX, fc, fd, fe, ff, fg, iY, bg, iZ, i0, i1, fh, D, i2, bh int32
	var i3, i4, i5, fi, L, ca, i6, i7, i8, fj, i9, ja, fk, fl, fm, fn int32
	var fo, ap, fp, fq, fr, fs, cb, jb, jc, ft, fu, fv, bi, fw, jd, je int32
	var fx, fy, cc, cd, fz, bj, bk, bl, fA, fB, fC, fD, fE, fF, ce, cf int32
	var bm, cg, ch, ci, cj, ck, cl, cm, fG, fH, fI, fJ, fK, bn, bo, bp int32
	var bq, br, bs, bt, fL, bu, bv, bw, fM, aq, ar, as, at, cn, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, jf, fY, fZ, jg, jh, ji, f0 int32
	var N, au, R, av, aw, ax, ay, az, aA, aB, f1, f2, co, cp, cq, cr int32
	var cs, ct, cu, cv, S, cw, cx, bx, aC, aD, aE, aF, aG, T, aH, aI int32
	var aJ, aK, aL, f3, f4, f5, aM, E, aN, f6, f7, f8, f9, aO, aP, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, cy, gq int32
	var gr, gs, gt, gu, gv, jj, by, cz, bz, bA, bB, bC, gw, U, V, W int32
	var X, Y, gx, gy, gz, gA, gB, gC, gD, gE, O, u, bD, gF, gG, bE int32
	var gH, gI, bF, gJ, gK, aQ, aR int32
	var jk, jl int64
	_, _, _, _, _, _ = gV, g2, g5, hs, hv, ji
	aS = 0
	gL = m.G0
	b = gL - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cA = m.G1
	jk = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jl
	if l3 == aS {
		goto Q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto q
	}
	if bG == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 17353
	g2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aZ
	}
	cW = Z + 4318
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	if l2 < 1 {
		goto a1
	}
	cX = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	if l2 < 1 {
		goto a3
	}
	cY = Z + 18628
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cY
	g3 = m.G13
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, Z+88888, b)
	a = m.M
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY == 0 {
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cZ {
		goto r
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c0
	if c0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	c3 = m.G1
	Fn6677(m, c3+17319, 59, c3+1615)
	a = m.M
	aQ = 0
	aR = b
g:
	m.G0 = aR + 160
	return aQ
c:
	bD = *(*int32)(unsafe.Add(a, uint32(u)+112))
	if bD == 0 {
		goto t
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gF {
		goto t
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gG
	if gG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
t:
	bE = *(*int32)(unsafe.Add(a, uint32(u)+116))
	if bE == 0 {
		goto u
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gH {
		goto u
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gI
	if gI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(u)+120))
	if bF == 0 {
		aQ = O
		aR = u
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gJ {
		aQ = O
		aR = u
		goto g
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gK
	if gK != 0 {
		aQ = O
		aR = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aQ = O
	aR = u
	goto g
h:
	if V == 0 {
		goto v
	}
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto v
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gy
	if gy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	if W == 0 {
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gz {
		goto w
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gA
	if gA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if X == 0 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gB {
		goto x
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gC
	if gC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if Y == 0 {
		O = U
		u = b
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gD {
		O = U
		u = b
		goto c
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gE
	if gE != 0 {
		O = U
		u = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	O = U
	u = b
	goto c
U:
	if 1073741823 < cz {
		U = by
		V = bz
		W = bA
		X = bB
		Y = bC
		goto h
	}
	gw = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gw
	if gw != 0 {
		U = by
		V = bz
		W = bA
		X = bB
		Y = bC
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = by
	V = bz
	W = bA
	X = bB
	Y = bC
	goto h
V:
	gv = m.G1
	Fn6677(m, gv+17319, gr, gv+1615)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(e)))
	by = 0
	cz = jj
	bz = gq
	bA = gs
	bB = gt
	bC = gu
	goto U
W:
	cy = 0
	gq = gn
	gr = gp
	gs = cy
	gt = cy
	gu = cy
	goto V
y:
	g7 = m.G11
	if o == g7 {
		goto X
	}
	g8 = m.G12
	if o == g8 {
		goto X
	}
	g9 = m.G5
	if o != g9 {
		goto a5
	}
X:
	ha = m.G11
	c7 = base.B2i32(o == ha)
a6:
	if c7 == 0 {
		goto a7
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c8 + 1
	k = o
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hb = m.G20
	if c9 == hb {
		goto a8
	}
	hc = m.G21
	if c9 != hc {
		goto a9
	}
a8:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if da <= 1073741823 {
		goto ba
	}
	a5 = 0
	c = k
	ad = 0
z:
	a6 = 0
	z = a6
	G = a5
	h = a6
	i = a6
	f = a6
Y:
	if ad != 0 {
		goto bb
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hg = m.G20
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hf != hg {
		goto bc
	}
	if dk <= G {
		goto i
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(hh+G<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dl < 1073741824 {
		bW = bU
		dn = dl
		goto Z
	}
	bX = bU
aa:
	d = bX
	bY = G + 1
bd:
	if z == 0 {
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto A
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+87)))
	if hl&4 == 0 {
		goto be
	}
	hm = m.G21
	if bZ == hm {
		goto bf
	}
	hn = m.G20
	if bZ != hn {
		goto bg
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw != 2 {
		af = dw
		goto ab
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dy {
		dz = dx
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dy + 1
	ho = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = ho
bh:
	a8 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dA {
		v = a7
		w = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dA + 1
	v = a7
	w = a8
a:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto ac
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if h == 0 {
		j = v
		l = w
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		j = v
		l = w
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM == 0 {
		dQ = v
		dR = w
		goto ad
	}
	j = v
	l = w
b:
	dS = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[97])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[98])))
	hD = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hC, b3, hD)
	a = m.M
	if ai == 0 {
		goto bi
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dT {
		A = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dT + 1
	A = ai
ae:
	hH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[99])))
	hI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dX == 0 {
		goto bj
	}
	hJ = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, A, dW)
	a = m.M
	s = hJ
bk:
	dY = 77
	if s == 0 {
		bu = A
		bv = dY
		bw = i
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		goto af
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	n = m.Env.PyObject_VectorcallMethod(m, hM, b+128, int32(-2147483646), int32(0))
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto B
	}
	b4 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	if b4 != 0 {
		d4 = b4
		goto bm
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d3 {
		goto B
	}
	d4 = d3
bm:
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	if d5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	P = 0
	if n == P {
		bu = P
		bv = dY
		bw = i
		goto j
	}
	if i == 0 {
		goto C
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto C
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[101])))
	if hO == 0 {
		goto ag
	}
	hP = m.G5
	if n != hP {
		goto bn
	}
	hQ = m.G1
	bb = m.Env.PyObject_Repr(m, j)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[102])))
	hS = m.G5
	aj = 78
	if bb == 0 {
		bu = P
		bv = aj
		bw = hS
		goto j
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hU = m.G10
	if hT == hU {
		I = bb
		goto bo
	}
	hV = m.G5
	d8 = Fn6795(m, bb, hR)
	a = m.M
	if d8 == 0 {
		bu = P
		bv = aj
		bw = hV
		goto j
	}
	I = d8
bo:
	d9 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	ea = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hZ = m.G5
	ak = Fn6793(m, b+128, 3, hY+28, ea<<25>>31+int32(uint32(ea)>>2)&7)
	a = m.M
	if ak == 0 {
		aq = P
		ar = aj
		as = hZ
		at = I
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	b5 = 0
	h0 = m.G50
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	Fn6713(m, h1, ak, b5)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(ak)))
	h2 = m.G5
	if 1073741823 < ed {
		fL = h2
		goto ai
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee
	h3 = m.G5
	if ee != 0 {
		fL = h3
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	h4 = m.G5
	aq = 0
	ar = aj
	as = h4
	at = b5
k:
	cn = 0
	fN = cn
	fO = cn
	fP = aq
	fQ = ar
	fR = as
	fS = f
	fT = at
	fU = cn
bp:
	aC = j
	aD = fN
	aE = fO
	aF = fP
	aG = fQ
	T = c
	aH = l
	aI = fR
	aJ = fS
	aK = fT
	aL = fU
l:
	f3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f3 {
		goto aj
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f4
	if f4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	f5 = aC
	aM = aF
	E = aE
	aN = aD
	f6 = aG
	f7 = aH
	f8 = aI
	f9 = aJ
	aO = aK
	aP = aL
bq:
	if aO == 0 {
		goto D
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ga {
		goto D
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gb
	if gb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
D:
	if aM == 0 {
		goto E
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gc {
		goto E
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gd
	if gd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	if aP == 0 {
		goto F
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ge {
		goto F
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gf
	if gf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if E == 0 {
		goto G
	}
	gg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gg {
		goto G
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gh
	if gh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if aN == 0 {
		goto H
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gi {
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj
	if gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gk {
		goto I
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gl
	if gl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	gq = f5
	gr = f6
	gs = f7
	gt = f8
	gu = f9
	goto V
br:
	c4 = m.G1
	Fn6677(m, c4+17319, 68, c4+1615)
	a = m.M
	O = bQ
	u = b
	goto c
ak:
	g6 = m.Env.PyList_Append(m, e, F)
	a = m.M
	if g6 != -1 {
		goto y
	}
	gn = 0
	gp = 70
	goto W
m:
	bQ = 0
	e = m.Env.PyList_New(m, bQ)
	a = m.M
	if e == bQ {
		goto br
	}
	g0 = m.G5
	if F == g0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU <= aX {
		goto ak
	}
	if aX <= cU>>1 {
		goto ak
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cV + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g1+aX<<2))) = F
	goto y
Q:
	switch l2 + -1 {
	case 0:
		bM = 0
		bN = aS
		goto al
	case 1:
		cN = aS
		goto am
	case 2:
		goto bt
	default:
		goto aY
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aU == 0 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cK {
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cL
	if cL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto f
R:
	gM = m.G1
	gN = Fn6784(m, l3, l1+l2<<2, b+128, b+112, l2, bG, gM+17353)
	a = m.M
	if gN < 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE != 0 {
		bK = cE
		goto bu
	}
	gO = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < cF {
		goto bv
	}
	gP = m.G5
	*(*int32)(unsafe.Add(a, uint32(gP))) = cF + 1
bv:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cG
	bK = cG
bu:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cH != 0 {
		bL = cH
		goto bw
	}
	gQ = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < cI {
		goto bx
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = cI + 1
bx:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	bL = cJ
bw:
	if l2 != 0 {
		F = bK
		o = bL
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gS != 0 {
		F = bK
		o = bL
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT + 17353
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT + 89434
	gT = m.G13
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aT+88888, b+80)
	a = m.M
	goto q
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cD {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cD + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	goto R
T:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cC + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	goto S
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cB {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cB + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	goto T
al:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cP {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cP + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	if bM != 0 {
		bP = bM
		goto bC
	}
	gW = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < cQ {
		goto bD
	}
	gX = m.G5
	*(*int32)(unsafe.Add(a, uint32(gX))) = cQ + 1
bD:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	bP = cR
bC:
	if bN != 0 {
		F = bP
		o = bN
		goto m
	}
	gY = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < cS {
		goto bE
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cS + 1
bE:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	F = bP
	o = cT
	goto m
am:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	bM = aW
	bN = cN
	goto al
bt:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cM {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cM + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	cN = aV
	goto am
aZ:
	cW = Z + 5029
	goto a0
a1:
	cX = 1
	goto a2
a3:
	cY = Z + 89434
	goto a4
an:
	gn = gm
	gp = 72
	goto W
a5:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if c6 < c5 {
		gm = c5
		goto an
	}
	c7 = c6
	goto a6
a7:
	bR = 0
	y = m.Env.PyList_New(m, bR)
	a = m.M
	if y == bR {
		gm = bR
		goto an
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		k = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
	if ac == 1073741823 {
		k = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		k = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = y
	goto d
J:
	bx = 0
	aC = d
	aD = bx
	aE = bx
	aF = bx
	aG = cw
	T = c
	aH = h
	aI = i
	aJ = f
	aK = cx
	aL = bx
	goto l
ao:
	S = 0
	if cr == S {
		f5 = co
		aM = cp
		E = S
		aN = S
		f6 = cq
		f7 = cs
		f8 = ct
		f9 = cu
		aO = cv
		aP = S
		goto bq
	}
	aC = co
	aD = S
	aE = S
	aF = cp
	aG = cq
	T = cr
	aH = cs
	aI = ct
	aJ = cu
	aK = cv
	aL = S
	goto l
e:
	f1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f1 {
		goto ap
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f2
	if f2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	co = au
	cp = aA
	cq = av
	cr = aw
	cs = ax
	ct = ay
	cu = az
	cv = aB
	goto ao
aq:
	if 1073741823 < bT {
		a5 = a2
		c = a3
		ad = a4
		goto z
	}
	dj = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		a5 = a2
		c = a3
		ad = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a5 = a2
	c = a3
	ad = a4
	goto z
a9:
	a0 = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if a0 != 0 {
		goto bH
	}
	a1 = 0
	de = a1
	df = a1
	dg = a1
	dh = a1
bI:
	di = 0
	au = 0
	R = k
	av = 72
	aw = de
	ax = df
	ay = dg
	az = dh
	aA = di
	aB = di
	goto e
ba:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	dc = 0
	bT = db
	a2 = dc
	a3 = k
	a4 = dc
	goto aq
bJ:
	he = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = he
	a2 = -1
	a3 = a0
	a4 = dd
	goto aq
bH:
	hd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hd)+112))
	if dd != 0 {
		goto bJ
	}
	bS = 0
	de = a0
	df = bS
	dg = bS
	dh = bS
	goto bI
ar:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto as
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	jf = Fn6785(m)
	a = m.M
	if jf != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fV
	fY = m.G1
	if H != 0 {
		goto bL
	}
	fZ = 18628
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY + fZ
	jg = m.G38
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, fY+37992, b+64)
	a = m.M
bK:
	f0 = 74
	N = 0
	if H == N {
		aC = d
		aD = N
		aE = N
		aF = N
		aG = f0
		T = c
		aH = h
		aI = i
		aJ = f
		aK = N
		aL = N
		goto l
	}
	au = d
	R = H
	av = f0
	aw = c
	ax = h
	ay = i
	az = f
	aA = N
	aB = N
	goto e
at:
	fM = 0
	aq = fM
	ar = 77
	as = i
	at = fM
	goto k
j:
	aq = bu
	ar = bv
	as = bw
	at = 0
	goto k
ai:
	aq = 0
	ar = aj
	as = fL
	at = b5
	goto k
n:
	fN = bn
	fO = bo
	fP = bp
	fQ = bq
	fR = n
	fS = br
	fT = bs
	fU = bt
	goto bp
au:
	bn = fG
	bo = 0
	bp = fH
	bq = fI
	br = f
	bs = fJ
	bt = fK
	goto n
K:
	fG = 0
	fH = cj
	fI = ck
	fJ = cl
	fK = cm
	goto au
L:
	cj = cg
	ck = ch
	cl = ci
	cm = 0
	goto K
o:
	cg = P
	ch = bm
	ci = 0
	goto L
M:
	cg = 0
	ch = ce
	ci = cf
	goto L
av:
	bm = 80
	goto o
aw:
	cj = g
	ck = fF
	cl = 0
	cm = g
	goto K
ax:
	fF = 80
	goto aw
ay:
	fE = 0
	bn = fE
	bo = fE
	bp = fA
	bq = fB
	br = r
	bs = fC
	bt = fD
	goto n
p:
	fA = bj
	fB = bk
	fC = bl
	fD = 0
	goto ay
N:
	fz = 0
	bn = fz
	bo = fz
	bp = fb
	bq = 82
	br = r
	bs = cc
	bt = cd
	goto n
az:
	fy = 0
	cc = fy
	cd = fy
	goto N
aA:
	cc = D
	cd = 0
	goto N
aB:
	bj = 0
	bk = bf
	bl = cb
	goto p
bN:
	fx = 0
	co = j
	cp = fx
	cq = 84
	cr = c
	cs = l
	ct = n
	cu = r
	cv = fx
	goto ao
i:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto aC
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if ds <= 1073741823 {
		goto bO
	}
	U = e
	V = z
	W = h
	X = i
	Y = f
	goto h
bb:
	do = m.T0[ad].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if do != 0 {
		d = do
		bY = G
		goto bd
	}
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto i
	}
	hi = m.G37
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn6714(m, dp, hj)
	a = m.M
	if hk != 0 {
		goto bP
	}
	ae = 0
	aC = z
	aD = ae
	aE = ae
	aF = ae
	aG = 72
	T = c
	aH = h
	aI = i
	aJ = f
	aK = ae
	aL = ae
	goto l
Z:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dn + 1
	bX = bW
	goto aa
bc:
	if dk <= G {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+16+G<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dm {
		bX = bV
		goto aa
	}
	bW = bV
	dn = dm
	goto Z
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bO:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	by = e
	cz = dt
	bz = z
	bA = h
	bB = i
	bC = f
	goto U
ad:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = dQ
	l = dR
	goto b
be:
	hz = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[105])))
	dN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dN {
		ah = b2
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dN + 1
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[105])))
	ah = hB
bQ:
	if h != 0 {
		goto bR
	}
	j = d
	l = ah
	goto b
bS:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	H = m.T0[b1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if H != 0 {
		goto bT
	}
	fV = 0
	goto ar
aD:
	cw = 74
	cx = 0
	goto J
bg:
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p != 0 {
		goto bS
	}
	goto aD
bU:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dF {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dF + 1
bV:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dG {
		v = a9
		w = ba
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dG + 1
	v = a9
	w = ba
	goto a
ab:
	if af < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hp = m.G1
	hq = m.G38
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+88972, b+32)
	a = m.M
	goto aD
bf:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dB == 2 {
		goto bU
	}
	af = dB
	goto ab
bW:
	b0 = 0
	dC = 74
	if af < b0 {
		cw = dC
		cx = b0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	dD = m.G1
	if af == 1 {
		goto bX
	}
	dE = 18628
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dD + dE
	ht = m.G38
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dD+37992, b+48)
	a = m.M
	cw = dC
	cx = b0
	goto J
bX:
	dE = 89434
	goto bY
bT:
	ag = m.T0[b1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		fV = 1
		goto ar
	}
	hx = m.T0[b1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	hy = Fn6787(m, hx)
	a = m.M
	if !(0 <= hy) {
		au = d
		R = H
		av = 74
		aw = c
		ax = h
		ay = i
		az = f
		aA = p
		aB = ag
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		v = H
		w = ag
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI != 0 {
		v = H
		w = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = H
	w = ag
	goto a
bR:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(dO <= 1073741823) {
		j = d
		l = ah
		goto b
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dP
	if dP != 0 {
		j = d
		l = ah
		goto b
	}
	dQ = d
	dR = ah
	goto ad
bi:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bZ
	}
	hE = m.G15
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dU, hF)
	a = m.M
	if hG == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dV = Fn6680(m, b3)
	a = m.M
	if dV == 0 {
		goto at
	}
	A = dV
	goto ae
bj:
	hK = m.Env.PyObject_GetAttr(m, A, dW)
	a = m.M
	s = hK
	goto bk
ag:
	eq = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[97])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[106])))
	il = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ik, b6, il)
	a = m.M
	if am == 0 {
		goto b0
	}
	er = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < er {
		B = am
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = er + 1
	B = am
aE:
	ip = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[107])))
	iq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if ev == 0 {
		goto b1
	}
	ir = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, B, eu)
	a = m.M
	g = ir
b2:
	if g != 0 {
		goto b3
	}
	ew = 0
	au = j
	R = B
	av = 80
	aw = c
	ax = l
	ay = n
	az = f
	aA = ew
	aB = ew
	goto e
bn:
	h5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[108])))
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if eg == 0 {
		goto b4
	}
	h7 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, n, ef)
	a = m.M
	aa = h7
b5:
	Q = 79
	if aa == 0 {
		bm = Q
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aF:
	h9 = m.G5
	if aa != h9 {
		goto ag
	}
	ia = m.G1
	bc = m.Env.PyObject_Repr(m, j)
	a = m.M
	if bc == 0 {
		bm = Q
		goto o
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[102])))
	ic = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	id = m.G10
	if ic == id {
		J = bc
		goto b6
	}
	ej = Fn6795(m, bc, ib)
	a = m.M
	if ej == 0 {
		bm = Q
		goto o
	}
	J = ej
b6:
	ek = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	ih = *(*int32)(unsafe.Add(a, uint32(J)+8))
	el = *(*int32)(unsafe.Add(a, uint32(J)+16))
	al = Fn6793(m, b+128, 3, ih+28, el<<25>>31+int32(uint32(el)>>2)&7)
	a = m.M
	if al != 0 {
		goto b7
	}
	cj = P
	ck = Q
	cl = 0
	cm = J
	goto K
b4:
	h8 = m.Env.PyObject_GetAttr(m, n, ef)
	a = m.M
	aa = h8
	goto b5
b7:
	em = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	bd = 0
	ii = m.G50
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	Fn6713(m, ij, al, bd)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eo {
		ce = Q
		cf = bd
		goto M
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ep
	if ep != 0 {
		ce = Q
		cf = bd
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	cg = 0
	ch = Q
	ci = bd
	goto L
b0:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto b8
	}
	im = m.G15
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, es, in)
	a = m.M
	if io == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	et = Fn6680(m, b6)
	a = m.M
	if et == 0 {
		goto av
	}
	B = et
	goto aE
b1:
	is = m.Env.PyObject_GetAttr(m, B, eu)
	a = m.M
	g = is
	goto b2
b3:
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ex {
		goto aH
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ey
	if ey != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ez + 1
b9:
	eA = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[97])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[106])))
	iu = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, it, b7, iu)
	a = m.M
	if an == 0 {
		goto ca
	}
	eB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eB {
		C = an
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eB + 1
	C = an
aI:
	iy = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[107])))
	iz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eF == 0 {
		goto cb
	}
	iA = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, C, eE)
	a = m.M
	q = iA
cc:
	be = 80
	if q != 0 {
		goto cd
	}
	fG = C
	fH = g
	fI = be
	fJ = 0
	fK = g
	goto au
ca:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto ce
	}
	iv = m.G15
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, eC, iw)
	a = m.M
	if ix == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eD = Fn6680(m, b7)
	a = m.M
	if eD == 0 {
		goto ax
	}
	C = eD
	goto aI
cb:
	iB = m.Env.PyObject_GetAttr(m, C, eE)
	a = m.M
	q = iB
	goto cc
cd:
	eG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eG {
		goto aJ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eH
	if eH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eI {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eI + 1
cf:
	iC = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[108])))
	iD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if eK == 0 {
		goto cg
	}
	iE = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, n, eJ)
	a = m.M
	ab = iE
ch:
	if ab != 0 {
		goto ci
	}
	eL = 0
	bn = eL
	bo = q
	bp = g
	bq = be
	br = f
	bs = eL
	bt = g
	goto n
cg:
	iF = m.Env.PyObject_GetAttr(m, n, eJ)
	a = m.M
	ab = iF
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	eM = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	ao = m.Env.PyObject_VectorcallMethod(m, iH, b+128, int32(-2147483644), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		goto aK
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aK:
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto aL
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	eR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eR {
		goto aM
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eS
	if eS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if ao == 0 {
		fF = be
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	r = m.Env.PyObject_VectorcallMethod(m, iJ, b+128, int32(-2147483646), int32(0))
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto aN
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto aO
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eW
	if eW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eX {
		goto aP
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eY
	if eY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	b8 = 0
	if r == b8 {
		ce = be
		cf = b8
		goto M
	}
	if f == 0 {
		goto O
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eZ {
		goto O
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	if e0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[101])))
	if iL == 0 {
		goto aQ
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[106])))
	K = Fn6669(m, iN)
	a = m.M
	if K != 0 {
		goto cj
	}
	bj = 0
	bk = 81
	bl = b8
	goto p
aQ:
	fv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fv <= bi {
		goto aR
	}
	if bi <= fv>>1 {
		goto aR
	}
	fw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fw {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fw + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bi + 1
	jd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jd+bi<<2))) = r
	z = j
	G = bY
	h = l
	i = n
	f = r
	goto Y
cj:
	iO = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[107])))
	iP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if e2 == 0 {
		goto cl
	}
	iQ = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, K, e1)
	a = m.M
	t = iQ
cm:
	if t != 0 {
		goto cn
	}
	e3 = 0
	au = j
	R = K
	av = 81
	aw = c
	ax = l
	ay = n
	az = r
	aA = e3
	aB = e3
	goto e
cl:
	iR = m.Env.PyObject_GetAttr(m, K, e1)
	a = m.M
	t = iR
	goto cm
cn:
	e4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	e6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e6 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e6 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	x = m.Env.PyObject_VectorcallMethod(m, iT, b+128, int32(-2147483646), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e7 {
		goto P
	}
	b9 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b9
	if b9 != 0 {
		e9 = b9
		goto cp
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e8 {
		goto P
	}
	e9 = e8
cp:
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	bf = 81
	fb = 0
	if x == 0 {
		bj = fb
		bk = bf
		bl = 0
		goto p
	}
	iU = m.G11
	if x == iU {
		goto aT
	}
	iV = m.G12
	if x == iV {
		goto aT
	}
	iW = m.G5
	if x != iW {
		goto cq
	}
aT:
	iX = m.G11
	fe = base.B2i32(x == iX)
cr:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aU
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	if fe != 0 {
		goto aQ
	}
	iY = m.G1
	bg = m.Env.PyObject_Repr(m, l)
	a = m.M
	if bg == 0 {
		goto az
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[102])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	i1 = m.G10
	if i0 == i1 {
		D = bg
		goto cs
	}
	fh = Fn6795(m, bg, iZ)
	a = m.M
	if fh == 0 {
		goto az
	}
	D = fh
cs:
	i2 = m.G1
	bh = m.Env.PyObject_Repr(m, j)
	a = m.M
	if bh == 0 {
		goto aA
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[102])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	i5 = m.G10
	if i4 == i5 {
		L = bh
		goto ct
	}
	fi = Fn6795(m, bh, i3)
	a = m.M
	if fi == 0 {
		goto aA
	}
	L = fi
ct:
	ca = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	fj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	i9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fl = 25
	fm = 31
	fn = 2
	fo = 7
	ap = Fn6793(m, b+128, 5, i9+ja+44, fk<<(uint(fl)%32)>>(uint(fm)%32)+int32(uint32(fk)>>(uint(fn)%32))&fo|(fj<<(uint(fl)%32)>>(uint(fm)%32)+int32(uint32(fj)>>(uint(fn)%32))&fo))
	a = m.M
	if ap == 0 {
		cc = D
		cd = L
		goto N
	}
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fp {
		goto aV
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fq
	if fq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aV:
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		goto aW
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	cb = 0
	jb = m.G50
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	Fn6713(m, jc, ap, cb)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bj = 0
	bk = bf
	bl = cb
	goto p
cq:
	fc = 0
	fd = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fc <= fd {
		fe = fd
		goto cr
	}
	fA = 0
	fB = bf
	fC = x
	fD = fc
	goto ay
aR:
	je = m.Env.PyList_Append(m, e, r)
	a = m.M
	if je != -1 {
		z = j
		G = bY
		h = l
		i = n
		f = r
		goto Y
	}
	goto bN
bL:
	fZ = 89434
	goto bM
}
func Fn7132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, N, bP, x, ae, O, af, P, ag, Q, ah, R, ai, bQ, bR int32
	var S, aj, T, ak, U, al, V, am, y, bS, bT, bU, bV, bW, an, ao int32
	var W, ap, X, bX, aq, ar, Y, n, o, bY, bZ, b0, b1, as, at, j int32
	var b2, b3, b4, d, au, av, aw, z, ax, ay, A, Z, b5, b6, b7, az int32
	var aA, b8, b9, e, aB, aC, aD, aE, ca, cb, B, aF, aa, aG, aH, aI int32
	var aJ, aK, cc, cd, aL, ce, cf, aM, cg, ch, ci, k, cj, ck, aN, aO int32
	var aP, cl, cm, aQ, cn, aR, co, aS, cp, cq, aT, cr, aU, cs, aV, ct int32
	var cu, aW, aX, cv, ab, cw, p, aY, aZ, cx, cy, cz, a0, f, cA, a1 int32
	var cB, a2, cC, cD, h, a3, a4, cE, a5, cF, a6, cG, cH, a7, a8, a9 int32
	var ba, cI, ac, cJ, q, bb, bc, cK, cL, cM, bd, g, cN, be, cO, bf int32
	var cP, cQ, i, bg, bh, cR, bi, cS, bj, cT, cU, bk, bl, bm, bn, bo int32
	var bp, C, D, bq, br, r, s, bs, bt, c, bu, ad, bv, t, u, bw int32
	var bx, l, E, by, bz, F, bA, bB, G, bC, bD, v, H, cV, cW, cX int32
	var I, bE, bF, J, bG, bH, K, bI, bJ, L, bK, bL, bM, w int32
	var bN, cY, cZ int64
	_, _ = bU, cX
	bO = m.G0
	b = bO - 112
	m.G0 = b
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	N = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	cY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto n
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 18628
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, y+88888, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bM = m.G1
	Fn6933(m, bM+63828, 33, bM+944)
	a = m.M
	w = 0
e:
	m.G0 = b + 112
	return w
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 18628
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, H+88888, b+32)
	a = m.M
	goto c
L:
	v = o + 2
	goto b
M:
	v = o + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto N
	}
	b2 = m.G1
	b3 = m.G6
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+36336)
	a = m.M
	c = 34
a:
	bu = m.G1
	Fn6933(m, bu+63828, c, bu+944)
	a = m.M
	ad = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bv == ad {
		l = ad
		goto j
	}
	t = bv
	u = ad
r:
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		l = u
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		l = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = u
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		w = l
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		w = l
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		w = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = l
	goto e
s:
	an = 0
	ao = (an - l2) & 3
	if ao == an {
		Y = l2
		goto O
	}
	W = b + 96 + l2<<2
	ap = ao
	X = l2
P:
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if bX == 0 {
		v = X
		goto b
	}
	aq = X + 1
	ar = ap + -1
	if ar != 0 {
		W = W + 4
		ap = ar
		X = aq
		goto P
	}
	Y = aq
O:
	if uint32(l2+-1) < 3 {
		goto f
	}
	n = b + 96 + Y<<2
	o = Y
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if bY == 0 {
		v = o
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bZ != 0 {
		goto R
	}
	v = o + 1
	goto b
I:
	bV = m.G1
	bW = Fn7124(m, l3, ae, b+64, b+96, l2, x, bV+68419)
	a = m.M
	if bW < 0 {
		goto c
	}
	goto s
n:
	if l2 != 4 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto f
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	bQ = m.G1
	bR = Fn7124(m, l3, ae, b+64, b+96, l2, x, bQ+68419)
	a = m.M
	if bR < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto s
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto p
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto q
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b0 == 0 {
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b1 == 0 {
		goto M
	}
	as = 4
	at = o + as
	if at != as {
		n = n + 16
		o = at
		goto Q
	}
	goto f
N:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ax = b + 68
	ay = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[118])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[119])))
	if Z != b5 {
		goto ab
	}
	az = 24
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(A+az)))
	if aA == 0 {
		goto t
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, ax, -2147483646, 0)
	a = m.M
	e = b8
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aD = 34
	if e == 0 {
		c = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto m
	}
	aa = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		aH = aa
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG
af:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if B == 0 {
		c = aD
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[121])))
	if cd == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ce = m.G9
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[122])))
	if aL == ce {
		goto ag
	}
	cg = m.G22
	if aL != cg {
		goto ah
	}
ag:
	ch = Fn7133(m, z, aM)
	a = m.M
	k = ch
ai:
	if k == 0 {
		goto x
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[123])))
	aN = Fn7134(m, k, ck)
	a = m.M
	if 0 <= aN {
		goto aj
	}
	r = k
	s = 35
y:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		c = s
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
t:
	b9 = m.Env.PyObject_VectorcallDict(m, A, ax, int32(-2147483646), int32(0))
	a = m.M
	e = b9
	goto ad
ab:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if b6&8 == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	az = b7
	goto ac
w:
	cn = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[124])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if aS == 0 {
		goto ak
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, aR, aw)
	a = m.M
	aT = cp
al:
	if 0 <= aT {
		goto am
	}
	c = 36
	goto a
ah:
	ci = m.Env.PyObject_GetItem(m, z, aM)
	a = m.M
	k = ci
	goto ai
x:
	c = 35
	goto a
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aN != 0 {
		goto w
	}
	cl = m.G50
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aQ = 0
	Fn6970(m, cm, aQ, aQ)
	a = m.M
	goto x
ak:
	cq = m.Env.PyObject_SetAttr(m, d, aR, aw)
	a = m.M
	aT = cq
	goto al
am:
	cr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[125])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aV == 0 {
		goto an
	}
	ct = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, d, aU, av)
	a = m.M
	aW = ct
ao:
	if 0 <= aW {
		goto ap
	}
	c = 37
	goto a
an:
	cu = m.Env.PyObject_SetAttr(m, d, aU, av)
	a = m.M
	aW = cu
	goto ao
ap:
	aX = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[126])))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[127])))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ab, cw)
	a = m.M
	if p == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		f = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
	f = p
A:
	cA = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[128])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a2 == 0 {
		goto ar
	}
	cC = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	h = cC
as:
	if h != 0 {
		goto at
	}
	r = f
	s = 38
	goto y
aq:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto B
	}
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aZ, cy)
	a = m.M
	if cz != 0 {
		goto au
	}
	c = 38
	goto a
B:
	a0 = Fn6936(m, ab)
	a = m.M
	if a0 != 0 {
		f = a0
		goto A
	}
	c = 38
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ar:
	cD = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	h = cD
	goto as
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cE = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[129])))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if a6 == 0 {
		goto av
	}
	cG = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, d, a5, h)
	a = m.M
	a7 = cG
aw:
	if 0 <= a7 {
		goto ax
	}
	C = h
	D = 38
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		c = D
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = D
	goto a
av:
	cH = m.Env.PyObject_SetAttr(m, d, a5, h)
	a = m.M
	a7 = cH
	goto aw
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	ba = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[126])))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[127])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ac, cJ)
	a = m.M
	if q == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		g = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
	g = q
E:
	cN = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[128])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bf == 0 {
		goto aA
	}
	cP = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, g, be)
	a = m.M
	i = cP
aB:
	if i != 0 {
		goto aC
	}
	C = g
	D = 39
	goto ay
az:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto F
	}
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, bc, cL)
	a = m.M
	if cM != 0 {
		goto aD
	}
	c = 39
	goto a
F:
	bd = Fn6936(m, ac)
	a = m.M
	if bd != 0 {
		g = bd
		goto E
	}
	c = 39
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aA:
	cQ = m.Env.PyObject_GetAttr(m, g, be)
	a = m.M
	i = cQ
	goto aB
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	cR = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[130])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if bj == 0 {
		goto aE
	}
	cT = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, d, bi, i)
	a = m.M
	bk = cT
aF:
	if 0 <= bk {
		goto aG
	}
	r = i
	s = 39
	goto y
aE:
	cU = m.Env.PyObject_SetAttr(m, d, bi, i)
	a = m.M
	bk = cU
	goto aF
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		t = d
		u = bn
		goto r
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	t = d
	u = bp
	goto r
}
func Fn9103(m *base.Module, l0 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[131])))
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
	m.Env.PyErr_SetString(m, eM, eK+85734)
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
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[131]))) = l0
	ay = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[132]))) = ay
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
	bN = m.Env.PyImport_AddModuleRef(m, bM+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[133]))) = bN
	if bN == 0 {
		goto i
	}
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[134]))) = bP
	if bP == 0 {
		goto i
	}
	bQ = 0
	a0 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[131])))
	eO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[133])))
	eP = m.Env.PyObject_SetAttrString(m, eN, a0+71284, eO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2 + 15005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2 + 38923
	bS = b + 64
	eR = m.Env.PyOS_snprintf(m, bS, int32(200), a2+58098, b+bR)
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
	eD = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[131])))
	if eD == 0 {
		goto ah
	}
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[132])))
	if ax^1|base.B2i32(iT == 0) != 0 {
		aZ = eD
		goto ai
	}
	bF = m.G1
	Fn9117(m, bF+15000, aw, bF+1479)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[131])))
	if eE == 0 {
		E = q
		goto f
	}
	aZ = eE
ai:
	iU = m.G1
	*(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[131]))) = 0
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[135]))) = bU
	if bU == a4 {
		j = a4
		k = ab
		goto a
	}
	a5 = 0
	bV = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, bV+89434, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[136]))) = bW
	if bW == a5 {
		j = a5
		k = ab
		goto a
	}
	a6 = 0
	bX = m.G1
	bY = m.Env.PyUnicode_FromStringAndSize(m, bX+89434, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137]))) = bY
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
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU+541136+a8))))
	ac = b0
	az = eV | 65280
	W = a8 + 1
am:
	if az&1 == 0 {
		goto an
	}
	eW = m.G1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW+541136+W))))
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
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+540784+aD))))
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
	b3 = eY + 541136 + W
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
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+541136+W+2))))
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
	m.Env.PyErr_SetString(m, iQ, iO+57320)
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
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[138]))) = cc
	if cc == 0 {
		goto u
	}
	e6 = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, cb+7, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[139]))) = cd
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
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+833764+bg)))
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
	cj = Fn9104(m, 0, ci+731280, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[140]))) = cj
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
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(e4+833764+aD+92))) = aF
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[141])))
	if fh == 0 {
		goto x
	}
	cn = 0
	bi = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[131])))
	fj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[142])))
	fk = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[143])))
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
	fn = m.Env.PyDict_GetItemString(m, bj, fm+15005)
	a = m.M
	if fn != 0 {
		goto aC
	}
	co = 0
	cp = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[131])))
	fp = m.Env.PyDict_SetItemString(m, bj, cp+15005, fo)
	a = m.M
	if fp < co {
		C = co
		goto d
	}
aC:
	y = m.G1
	bk = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144]))) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145]))) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146]))) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147]))) = y + 834176
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[148]))) = y + 834148
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[149]))) = y + 834136
	cq = 0
	fq = Fn9105(m)
	a = m.M
	if fq < cq {
		C = cq
		goto d
	}
	cr = 0
	fr = Fn9106(m)
	a = m.M
	if fr < cr {
		C = cr
		goto d
	}
	aG = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[150])))
	F = Fn9107(m, ft, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	if F == aG {
		C = aG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	cs = 0
	ct = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[132])))
	fv = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[150])))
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
	i1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i1
	fx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fD
	ad = Fn9108(m, b+64, 9)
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
	fE = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[132])))
	fF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[159])))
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
	i2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i2
	fH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fJ
	i3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = i5
	fK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	X = Fn9107(m, gh, b+64, 44)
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
	i6 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i6
	gi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gk
	i7 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = i9
	gl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gS
	bm = 0
aG:
	cD = *(*int32)(unsafe.Add(a, uint32(b+64+bm)))
	ae = Fn9109(m, X, cD)
	a = m.M
	if ae == 0 {
		goto B
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[132])))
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
	Fn9110(m, an, b+60, b+48, b+44)
	a = m.M
	z = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g2
	ja = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ja
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[198])))
	r = Fn9107(m, g3, b+64, 9)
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
	Fn9102(m, i)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn9102(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	hX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9102(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	hY = m.G3
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn9116(m, an, hZ)
	a = m.M
	if h0 == aq {
		dg = f
		goto aI
	}
	aL = m.G1
	Fn9117(m, aL+15005, f, aL+1479)
	a = m.M
	Fn9118(m, an, b+56, b+40, b+52)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[132])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[199])))
	h3 = m.G12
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
	Fn9119(m, an, h5, h6, h7)
	a = m.M
	n = aq
	o = dg
	p = aH
	goto c
E:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[179])))
	ag = Fn9114(m, ig)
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[150])))
	J = Fn9114(m, ii)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ha
	jb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = jb
	bn = b + 64
	bo = 0
aL:
	cK = 65
	cL = *(*int32)(unsafe.Add(a, uint32(bn)))
	l = Fn9109(m, r, cL)
	a = m.M
	if l == 0 {
		h = l
		f = cK
		i = r
		goto b
	}
	hb = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[132])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[132])))
	hk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[199])))
	hl = m.G11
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[190])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[188])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[200])))
	ho = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[201])))
	e = Fn9111(m, hn, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	if e == 0 {
		h = aI
		f = 79
		i = 0
		goto b
	}
	ao = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[202])))
	hq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[201])))
	hr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[132])))
	hs = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[203])))
	A = Fn9112(m, ao+731248, hp, hq, hr, hs)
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
	hv = m.G9
	hw = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[204])))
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
	hz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[205])))
	hA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[201])))
	hB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[132])))
	hC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[206])))
	I = Fn9112(m, ap+731264, hz, hA, hB, hC)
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
	hF = m.G9
	hG = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[207])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[200])))
	hK = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[135])))
	Y = Fn9113(m, hJ, hK, e)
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
	hM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[132])))
	hN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[200])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[200])))
	af = Fn9114(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	bq = 87
	if af == 0 {
		aJ = 0
		aK = bq
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = Fn9115(m, af, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	br = 0
	Fn9102(m, br)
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
	hR = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[132])))
	hS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[174])))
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
	Fn9102(m, hU)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	hV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9102(m, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	hW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9102(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	goto E
aJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9102(m, h8)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9102(m, h9)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9102(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+48))
	id = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9119(m, an, ib, ic, id)
	a = m.M
	goto E
aK:
	ij = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[208])))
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[142])))
	ah = Fn9114(m, io)
	a = m.M
	if ah == 0 {
		t = K
		u = aO
		v = 0
		w = aN
		x = aM
		goto e
	}
	ar = Fn9120(m, K, ah)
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
	as = Fn9115(m, ag, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	Fn9102(m, bu)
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[177])))
	aa = Fn9114(m, iq)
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
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[150])))
	L = Fn9114(m, is)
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
	dy = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[209])))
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
	at = Fn9115(m, aa, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	Fn9102(m, aP)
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[199])))
	s = Fn9114(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	dI = 95
	if s == 0 {
		n = by
		o = dI
		p = B
		goto c
	}
	iz = m.G11
	if s == iz {
		goto Y
	}
	iA = m.G12
	if s == iA {
		goto Y
	}
	iB = m.G5
	if s != iB {
		goto a1
	}
Y:
	iC = m.G11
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
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[181])))
	au = Fn9114(m, iE)
	a = m.M
	if au == 0 {
		n = bz
		o = dO
		p = B
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	av = Fn9115(m, au, b+68, -2147483648)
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[199])))
	bA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[131])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[181])))
	bB = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[131])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[132])))
	iM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[210])))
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
	m.Env.PyErr_SetString(m, iY, iW+15000)
	a = m.M
	E = q
	goto f
aj:
	eH = 0
	goto ak
}
