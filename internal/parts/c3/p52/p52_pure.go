//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p51"
	"unsafe"
)

func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, gU, c, c5, bl, c6, bR, c7, bS, c8, bT, c9, bU, gV, gW, bV int32
	var da, bW, db, bX, dc, bm, gX, gY, gZ, bY, g0, g1, dd, de, bZ, b0 int32
	var g2, b1, b2, ao, ap, g3, g4, g5, g6, df, g7, z, g8, b3, b4, g9 int32
	var dg, ha, dh, hb, di, hc, hd, he, dj, hf, hg, dk, hh, dl, dm, dn int32
	var do, ag, dp, dq, hi, dr, hj, hk, b5, b6, ds, dt, hl, bn, bo, aQ int32
	var b7, b8, hm, du, dv, dw, aR, hn, l, d, b, g, h, o, ah, aS int32
	var aT, f, i, j, b9, ho, e, dx, dy, dz, k, dA, dB, dC, hp, ca int32
	var hq, aU, dD, dE, hr, hs, ht, cb, dF, dG, hu, hv, hw, hx, dH, dI int32
	var dJ, dK, dL, hy, hz, dM, s, dN, dO, hA, hB, hC, hD, dP, dQ, dR int32
	var dS, dT, bp, hE, ai, aV, dU, cc, hF, cd, dV, dW, dX, aW, ce, aX int32
	var cf, dY, dZ, hG, hH, bq, d0, d1, d2, d3, aY, hI, aq, d4, p, d5 int32
	var hJ, cg, d6, d7, ch, aZ, ci, ar, cj, D, ck, d8, d9, as, ea, hK int32
	var E, eb, ec, ed, ee, ef, hL, hM, t, eg, eh, cl, hN, hO, hP, hQ int32
	var ei, ej, ek, el, em, en, hR, hS, at, eo, ep, cm, eq, hT, er, es int32
	var cn, et, eu, br, bs, ev, hU, hV, hW, ew, ex, ey, ez, bt, bu, eA int32
	var hX, hY, hZ, eB, eC, eD, eE, eF, co, a0, a1, eG, eH, eI, eJ, h0 int32
	var cp, h1, a2, eK, eL, h2, h3, h4, cq, a3, eM, eN, eO, eP, h5, h6 int32
	var u, eQ, eR, cr, h7, h8, h9, ia, eS, eT, eU, eV, eW, cs, ib, eX int32
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, bv, io, a4, ip, iq int32
	var ct, ir, is, it, iu, eY, A, iv, iw, ix, iy, iz, cu, eZ, e0, e1 int32
	var e2, e3, iA, iB, a5, e4, e5, e6, e7, cv, iC, cw, iD, iE, iF, iG int32
	var au, a6, e8, e9, fa, fb, iH, B, iI, iJ, cx, iK, fc, cy, C, iL int32
	var iM, iN, iO, iP, bw, fd, fe, iQ, a7, cz, ff, cA, fg, fh, fi, fj int32
	var a8, fk, fl, cB, cC, cD, iR, iS, cE, fm, iT, iU, a9, fn, iV, iW int32
	var ba, fo, fp, bx, fq, fr, fs, v, ft, fu, fv, fw, iX, iY, aj, fx int32
	var iZ, i0, av, fy, fz, fA, fB, cF, fC, i1, fD, fE, fF, fG, fH, fI int32
	var fJ, cG, cH, by, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, fK, fL, q int32
	var i2, fM, i3, fN, i4, i5, n, bz, cR, cS, i6, fO, fP, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, bA, ji, cT, bB, fQ, w, fR, jj int32
	var jk, fS, jl, jm, fT, fU, fV, fW, fX, bb, fY, fZ, f0, f1, f2, cU int32
	var jn, jo, aw, f3, f4, bc, f5, f6, f7, f8, f9, ga, F, G, H, I int32
	var bC, bD, bE, gb, x, y, ax, ay, az, aA, aB, gc, J, K, L, N int32
	var O, P, Q, R, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var gd, ge, gf, gg, gh, gi, gj, cV, S, T, U, V, W, X, Y, Z int32
	var cW, bd, ak, aO, al, be, bf, bF, bg, bh, am, an, bG, gk, gl, bH int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, jp, cX, cY, bI, cZ, bJ, c0 int32
	var c1, c2, c3, gw, aa, r, ab, ac, ad, ae, af, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, bK, gH, gI, bL, gJ, gK, bM, gL, gM, bi, bN int32
	var jq, jr, js, bO, gN, gO, bP, gP, gQ, bQ, gR, gS, gT, bj, bk int32
	var jt, ju int64
	var aP float64
	_, _, _, _, _ = gZ, he, hH, hK, js
	c4 = 0
	gU = m.G0
	c = gU - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c4
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	c5 = m.G1
	jt = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ju
	if l3 == c4 {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto i
	}
	if bl == 0 {
		goto V
	}
	c6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a3
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto a4
	default:
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm + 15419
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm + 18628
	gX = m.G13
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, bm+88888, c+16)
	a = m.M
j:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bP == 0 {
		goto s
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gP {
		goto s
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gQ
	if gQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bQ == 0 {
		goto t
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gR {
		goto t
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gS
	if gS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
t:
	gT = m.G1
	Fn956(m, gT+15390, 523, gT+1451)
	a = m.M
	bj = c
	bk = 0
k:
	m.G0 = bj + 128
	return bk
i:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bO == 0 {
		goto j
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gN {
		goto j
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gO
	if gO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bN + 15419
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bN + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bN + 18628
	jq = m.G13
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, bN+88888, c+48)
	a = m.M
	goto i
a6:
	bi = ap + 2
	goto g
a7:
	bi = ap + 3
	goto g
a8:
	bi = l2 + b0
	goto g
l:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b3
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 != 0 {
		goto a9
	}
	gf = b3
	gg = 534
ba:
	gh = 0
	gi = gf
	gj = gg
bb:
	cV = 0
	S = gh
	T = c
	U = b4
	V = gi
	W = cV
	X = gj
	Y = cV
	Z = cV
c:
	cW = 0
	bd = S
	ak = T
	aO = U
	al = cW
	be = V
	bf = W
	bF = X
	bg = Y
	bh = Z
	am = cW
	an = cW
u:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+120))
	if bG == 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gk {
		goto v
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gl
	if gl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
v:
	bH = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	if bH == 0 {
		goto w
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gm {
		goto w
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gn
	if gn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
w:
	if al == 0 {
		goto x
	}
	gp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gp {
		goto x
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gq
	if gq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if an == 0 {
		goto y
	}
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gr {
		goto y
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gs
	if gs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	if am == 0 {
		goto z
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gt {
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gu
	if gu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	gv = m.G1
	Fn956(m, gv+15390, bF, gv+1451)
	a = m.M
	if aO != 0 {
		goto bc
	}
	aa = bd
	r = ak
	ab = 0
	ac = be
	ad = bf
	ae = bg
	af = bh
m:
	if ac == 0 {
		goto A
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gx {
		goto A
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gy
	if gy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	if aa == 0 {
		goto B
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gz {
		goto B
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gA
	if gA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gB {
		goto C
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gC
	if gC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	if ae == 0 {
		goto D
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gD {
		goto D
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gE
	if gE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gF {
		goto E
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gG
	if gG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if bK == 0 {
		goto F
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gH {
		goto F
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gI
	if gI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
F:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if bL == 0 {
		goto G
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gJ {
		goto G
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gK
	if gK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if bM == 0 {
		bj = r
		bk = ab
		goto k
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gL {
		bj = r
		bk = ab
		goto k
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gM
	if gM != 0 {
		bj = r
		bk = ab
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bj = r
	bk = ab
	goto k
Y:
	dd = 3
	de = l2 & dd
	if de == dd {
		b2 = l2
		goto bd
	}
	bZ = c + 72 + l2<<2
	b0 = 0
be:
	g2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if g2 == 0 {
		goto a8
	}
	b1 = b0 + 1
	if de^b1 != 3 {
		bZ = bZ + 4
		b0 = b1
		goto be
	}
	b2 = l2 + b1
bd:
	if uint32(l2) < 3 {
		goto l
	}
	ao = c + 72 + b2<<2
	ap = b2
bf:
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if g3 == 0 {
		bi = ap
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if g4 != 0 {
		goto bg
	}
	bi = ap + 1
	goto g
a3:
	bY = 0
	g0 = m.G1
	g1 = Fn1094(m, l3, c6, c+96, bY, c+72, l2, bl, g0+15419, bY)
	a = m.M
	if g1 < bY {
		goto i
	}
	goto Y
V:
	if l2 != 3 {
		goto a5
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < da {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = da + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < db {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = db + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dc {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dc + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bX
	goto l
W:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c9 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bT
	bU = 0
	gV = m.G1
	gW = Fn1094(m, l3, c6, c+96, bU, c+72, l2, bl, gV+15419, bU)
	a = m.M
	if gW < bU {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto Y
X:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c8 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c8 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bS
	goto W
a4:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c7 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bR
	goto X
bg:
	g5 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if g5 == 0 {
		goto a6
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if g6 == 0 {
		goto a7
	}
	df = ap + 4
	if df != 3 {
		ao = ao + 16
		ap = df
		goto bf
	}
	goto l
H:
	if 1073741823 < bI {
		goto Z
	}
	gw = bI + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gw
	if gw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Z:
	aa = cX
	r = cZ
	ab = cY
	ac = c0
	ad = c1
	ae = c2
	af = c3
	goto m
a9:
	g9 = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < dg {
		goto bn
	}
	ha = m.G5
	*(*int32)(unsafe.Add(a, uint32(ha))) = dg + 1
bn:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dh
	hb = m.G5
	if z != hb {
		goto bo
	}
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 13808
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, di+89139, c)
	a = m.M
	dq = dh
bp:
	hi = m.G5
	gh = dq
	gi = hi
	gj = 536
	goto bb
aa:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aR
	hn = m.G5
	l = du
	d = g8
	b = c
	g = b4
	h = hn
	o = aR
	ah = g7
	aS = dv
	aT = dw
	f = aR
	i = aR
	j = aR
ab:
	b9 = 0
	ho = Fn1119(m, l, aS, b+124, b+120, b+116, aT)
	a = m.M
	switch ho + 1 {
	case 0:
		aC = j
		aD = l
		aE = b
		aF = g
		aG = b9
		aH = h
		aI = o
		aJ = 536
		aK = f
		aL = i
		aM = b9
		aN = b9
		goto I
	case 1:
		goto bq
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dz
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if i == dz {
		goto K
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto K
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	dC = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
	ca = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[3])))
	hq = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, hp, ca, hq)
	a = m.M
	if aU == 0 {
		goto br
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dD {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dD + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	a0 = aU
bt:
	a1 = 537
	eG = m.Env.PyObject_IsInstance(m, k, a0)
	a = m.M
	if eG == -1 {
		x = o
		y = a1
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eH {
		goto ac
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eI
	if eI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if eG != 0 {
		goto L
	}
	eJ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[2])))
	cp = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[4])))
	h1 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, h0, cp, h1)
	a = m.M
	if a2 == 0 {
		goto bu
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eK + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	a3 = a2
bw:
	eM = m.Env.PyObject_IsInstance(m, k, a3)
	a = m.M
	if eM == -1 {
		x = o
		y = a1
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eN {
		goto ad
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eO
	if eO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if eM != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eP + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	u = m.Env.PyObject_VectorcallMethod(m, h6, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto ae
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	if u == cr {
		bD = cr
		bE = a1
		goto n
	}
	h7 = m.G11
	if u == h7 {
		goto af
	}
	h8 = m.G12
	if u == h8 {
		goto af
	}
	h9 = m.G5
	if u != h9 {
		goto by
	}
af:
	ia = m.G11
	eU = base.B2i32(u == ia)
bz:
	eV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eV {
		goto ag
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eW
	if eW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if eU != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = m.G10
	if cs != ib {
		goto bA
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eX {
		q = e
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eX + 1
	q = e
ah:
	i2 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[6])))
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if fN == 0 {
		goto bB
	}
	i4 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, k, fM)
	a = m.M
	n = i4
bC:
	bz = 538
	cR = 0
	if n != 0 {
		goto bD
	}
	J = e
	K = l
	L = q
	N = cR
	O = bz
	P = f
	Q = k
	R = 0
d:
	aC = J
	aD = K
	aE = b
	aF = g
	aG = L
	aH = h
	aI = N
	aJ = O
	aK = P
	aL = Q
	aM = R
	aN = 0
I:
	gd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gd {
		bd = aC
		ak = aE
		aO = aF
		al = aG
		be = aH
		bf = aI
		bF = aJ
		bg = aK
		bh = aL
		am = aM
		an = aN
		goto u
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ge
	if ge != 0 {
		bd = aC
		ak = aE
		aO = aF
		al = aG
		be = aH
		bf = aI
		bF = aJ
		bg = aK
		bh = aL
		am = aM
		an = aN
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	bd = aC
	ak = aE
	aO = aF
	al = aG
	be = aH
	bf = aI
	bF = aJ
	bg = aK
	bh = aL
	am = aM
	an = aN
	goto u
ai:
	du = ag
	dv = 0
	dw = do
	goto aa
M:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aQ
	hm = m.G5
	if aQ != 0 {
		du = aQ
		dv = b7
		dw = b8
		goto aa
	}
	gf = hm
	gg = 536
	goto ba
o:
	aQ = bn
	b7 = bo
	b8 = 0
	goto M
bE:
	hl = m.Env.PyObject_GetIter(m, z)
	a = m.M
	bn = hl
	bo = 0
	goto o
bF:
	dr = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hj = m.G21
	if dr == hj {
		goto ai
	}
	hk = m.G20
	if dr == hk {
		goto ai
	}
	b5 = m.Env.PyObject_GetIter(m, ag)
	a = m.M
	b6 = 0
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ds {
		bn = b5
		bo = b6
		goto o
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dt
	if dt != 0 {
		bn = b5
		bo = b6
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	bn = b5
	bo = b6
	goto o
bo:
	dj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hf = m.G9
	hg = m.G1
	if dj == hf {
		goto bG
	}
	dk = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[7])))
	hh = m.G22
	if dj != hh {
		goto bH
	}
bG:
	dl = m.Env.PyDict_Size(m, z)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		aQ = z
		b7 = dl
		b8 = 1
		goto M
	}
	dn = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm + dn
	aQ = z
	b7 = dl
	b8 = dn
	goto M
bH:
	if dk == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = z
	do = 0
	ag = m.Env.PyObject_VectorcallMethod(m, dk, c+96, int32(-2147483647), do)
	a = m.M
	if ag != 0 {
		goto bF
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dp
	dq = dp
	goto bp
f:
	gc = 0
	J = ax
	K = ay
	L = gc
	N = az
	O = aA
	P = f
	Q = aB
	R = gc
	goto d
a:
	ax = e
	ay = l
	az = x
	aA = y
	aB = k
	goto f
n:
	gb = 0
	J = e
	K = l
	L = bD
	N = gb
	O = bE
	P = f
	Q = k
	R = gb
	goto d
b:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	aC = e
	aD = l
	aE = b
	aF = g
	aG = bC
	aH = h
	aI = bC
	aJ = G
	aK = H
	aL = k
	aM = bC
	aN = I
	goto I
aj:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	F = b + 116
	G = ga
	H = f
	I = 0
	goto b
bI:
	fL = 0
	J = e
	K = l
	L = fK
	N = fL
	O = 548
	P = v
	Q = k
	R = fL
	goto d
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	hu = m.G11
	if h == hu {
		goto al
	}
	hv = m.G12
	if h == hv {
		goto al
	}
	hw = m.G5
	if h != hw {
		goto bJ
	}
al:
	hx = m.G11
	dJ = base.B2i32(h == hx)
bK:
	if dJ != 0 {
		goto bL
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if dK <= 1073741823 {
		goto bM
	}
	aa = j
	r = b
	ab = g
	ac = h
	ad = 0
	ae = f
	af = i
	goto m
br:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto am
	}
	hr = m.G15
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dE, hs)
	a = m.M
	if ht != 0 {
		goto bN
	}
	F = b + 116
	G = 537
	H = f
	I = 0
	goto b
am:
	cb = Fn959(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	if cb != 0 {
		a0 = cb
		goto bt
	}
	x = o
	y = 537
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bJ:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bK
	}
	S = j
	T = b
	U = g
	V = h
	W = dH
	X = 550
	Y = f
	Z = i
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	cX = eF
	cY = g
	bI = co
	cZ = b
	bJ = g
	c0 = h
	c1 = 0
	c2 = f
	c3 = i
	goto H
bL:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	dM = 0
	s = m.Env.PyObject_VectorcallMethod(m, hz, b+96, int32(-2147483646), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto ao
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if s != 0 {
		goto bP
	}
	S = j
	T = b
	U = g
	V = h
	W = dM
	X = 552
	Y = f
	Z = i
	goto c
bM:
	eF = j
	co = dK + 1
	goto an
bP:
	hA = m.G11
	if s == hA {
		goto ap
	}
	hB = m.G12
	if s == hB {
		goto ap
	}
	hC = m.G5
	if s != hC {
		goto bQ
	}
ap:
	hD = m.G11
	dR = base.B2i32(s == hD)
bR:
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto aq
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	if dR == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	hE = m.G45
	ai = Fn949(m, hE, b+100, -2147483647, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	if ai != 0 {
		goto bT
	}
	S = j
	T = b
	U = g
	V = h
	W = bp
	X = 553
	Y = f
	Z = i
	goto c
bQ:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bR
	}
	ax = j
	ay = s
	az = dP
	aA = 552
	aB = i
	goto f
ar:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto as
	}
	hX = m.G37
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn981(m, eA, hY)
	a = m.M
	if hZ != 0 {
		goto bU
	}
	S = bt
	T = b
	U = g
	V = h
	W = 0
	X = 553
	Y = f
	Z = i
	goto c
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	hI = m.G45
	aq = Fn949(m, hI, b+100, -2147483647, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	d4 = 556
	if aq == aY {
		S = j
		T = b
		U = g
		V = h
		W = aY
		X = d4
		Y = f
		Z = i
		goto c
	}
	p = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	if p == 0 {
		S = j
		T = b
		U = g
		V = h
		W = aY
		X = d4
		Y = f
		Z = i
		goto c
	}
	d5 = 556
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(hJ)+112))
	if cg != 0 {
		goto bV
	}
	ax = j
	ay = p
	az = 0
	aA = d5
	aB = i
	goto f
bT:
	aV = m.Env.PyObject_GetIter(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	dU = 553
	cc = 0
	if aV == cc {
		ax = j
		ay = ai
		az = cc
		aA = dU
		aB = i
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(hF)+112))
	if cd == 0 {
		ax = j
		ay = ai
		az = cc
		aA = dU
		aB = i
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto at
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	dX = m.T0[cd].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	if dX == 0 {
		bt = j
		bu = aV
		goto ar
	}
	ce = j
	cf = dX
	aW = ce
	aX = cf
bW:
	if aW == 0 {
		goto N
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	hG = m.G29
	hH = m.Env.PyDict_SetDefaultRef(m, g, aX, hG, b+96)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		S = aX
		T = b
		U = g
		V = h
		W = 0
		X = 554
		Y = f
		Z = i
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < d0 {
		goto au
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = d1
	if d1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
au:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d3 = m.T0[cd].(func(*base.Module, int32) int32)(m, d2)
	a = m.M
	if d3 != 0 {
		ce = aX
		cf = d3
		aW = ce
		aX = cf
		goto bW
	}
	bt = aX
	bu = d2
	goto ar
bV:
	d6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	if ch != 0 {
		goto bX
	}
	br = j
	bs = 0
bY:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto bZ
	}
	hU = m.G37
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = Fn981(m, ev, hV)
	a = m.M
	if hW == 0 {
		ax = br
		ay = p
		az = bs
		aA = d5
		aB = i
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	ey = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ey {
		aa = br
		r = b
		ab = g
		ac = h
		ad = bs
		ae = f
		af = i
		goto m
	}
	ez = ey + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ez
	cX = br
	cY = g
	bI = ez
	cZ = b
	bJ = g
	c0 = h
	c1 = bs
	c2 = f
	c3 = i
	goto H
bX:
	ci = j
	cj = 0
	ck = ch
	aZ = ci
	ar = cj
	D = ck
b0:
	if aZ == 0 {
		goto O
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d8 {
		goto O
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d9
	if d9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
O:
	as = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	ea = 0
	if as == ea {
		goto ax
	}
	hK = m.Env.PyDict_SetDefaultRef(m, g, D, as, b+96)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if E == 0 {
		goto ax
	}
	eb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eb {
		goto ay
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ec
	if ec != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ay:
	if ar == 0 {
		goto P
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ef + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	t = m.Env.PyObject_VectorcallMethod(m, hM, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	if t == cl {
		eu = cl
		goto aA
	}
	hN = m.G11
	if t == hN {
		goto aB
	}
	hO = m.G12
	if t == hO {
		goto aB
	}
	hP = m.G5
	if t != hP {
		goto b2
	}
aB:
	hQ = m.G11
	ek = base.B2i32(t == hQ)
b3:
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto aC
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ek != 0 {
		goto b4
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < en {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = en + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	at = m.Env.PyObject_VectorcallMethod(m, hS, b+96, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aD
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ep
	if ep != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if at == cm {
		et = cm
		goto aE
	}
	eq = 0
	hT = m.Env.PyDict_SetItem(m, g, D, at)
	a = m.M
	if hT < eq {
		et = eq
		goto aE
	}
	er = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < er {
		goto aF
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = es
	if es != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
b4:
	cn = m.T0[cg].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	if cn == 0 {
		br = D
		bs = E
		goto bY
	}
	ci = D
	cj = E
	ck = cn
	aZ = ci
	ar = cj
	D = ck
	goto b0
ax:
	J = D
	K = p
	L = ea
	N = ar
	O = 557
	P = f
	Q = i
	R = 0
	goto d
aA:
	J = D
	K = p
	L = eu
	N = E
	O = 558
	P = f
	Q = i
	R = 0
	goto d
b6:
	J = D
	K = p
	L = et
	N = E
	O = 559
	P = f
	Q = i
	R = 0
	goto d
b2:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if ej < ei {
		eu = ei
		goto aA
	}
	ek = ej
	goto b3
aE:
	goto b6
as:
	eB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eB {
		goto aG
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eC
	if eC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aG:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		aa = bt
		r = b
		ab = g
		ac = h
		ad = eD
		ae = f
		af = i
		goto m
	}
	eF = bt
	co = eE + 1
	goto an
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
L:
	io = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[9])))
	ip = m.G5
	if a4 != ip {
		goto b7
	}
	iq = m.G5
	if e != iq {
		goto p
	}
Q:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e3 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a5 = m.Env.PyObject_VectorcallMethod(m, iB, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto aH
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aH:
	if a5 != 0 {
		goto b9
	}
	x = o
	y = 540
	goto a
bu:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto aI
	}
	h2 = m.G15
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, eL, h3)
	a = m.M
	if h4 != 0 {
		goto ca
	}
	F = b + 116
	G = 537
	H = f
	I = 0
	goto b
aI:
	cq = Fn959(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	if cq == 0 {
		x = o
		y = a1
		goto a
	}
	a3 = cq
	goto bw
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
by:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eT < eS {
		bD = eS
		bE = a1
		goto n
	}
	eU = eT
	goto bz
bA:
	ic = m.G26
	if cs != ic {
		goto cb
	}
	id = m.G26
	ie = *(*int32)(unsafe.Add(a, uint32(id)+44))
	ig = m.T0[ie].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bv = ig
aJ:
	if bv != 0 {
		q = bv
		goto ah
	}
	x = 0
	y = 538
	goto a
cb:
	ih = m.G27
	if cs == ih {
		ii = m.G27
		ij = *(*int32)(unsafe.Add(a, uint32(ii)+44))
		ik = m.T0[ij].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bv = ik
		goto aJ
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[11])))
	in = m.Env.PyObject_Format(m, e, im)
	a = m.M
	bv = in
	goto aJ
aK:
	goto bI
R:
	*(*int32)(unsafe.Add(a, uint32(by)+116)) = 0
	l = cG
	d = cH
	b = by
	g = cI
	h = cJ
	o = cK
	ah = cL
	aS = cM
	aT = cN
	f = cO
	i = cP
	j = cQ
	goto ab
aL:
	cG = l
	cH = d
	by = b
	cI = g
	cJ = fI
	cK = o
	cL = ah
	cM = aS
	cN = aT
	cO = fJ
	cP = k
	cQ = e
	goto R
aM:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	fI = fF
	fJ = fG
	goto aL
cc:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+87)))
	if iC&1 != 0 {
		goto cd
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iE
	iF = m.G13
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	au = Fn949(m, iG, b+100, -2147483647, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	if au != 0 {
		goto ce
	}
	x = cw
	y = 543
	goto a
aN:
	if e2 == 0 {
		goto cc
	}
	goto Q
p:
	eY = 539
	A = m.Env.PyObject_RichCompare(m, e, a4, int32(2))
	a = m.M
	if A == 0 {
		x = o
		y = eY
		goto a
	}
	iv = m.G11
	if A == iv {
		goto aO
	}
	iw = m.G12
	if A == iw {
		goto aO
	}
	ix = m.G5
	if A != ix {
		goto cf
	}
aO:
	iy = m.G11
	cu = base.B2i32(A == iy)
cg:
	eZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	e1 = 0
	if cu < e1 {
		bD = e1
		bE = eY
		goto n
	}
	e2 = cu
	goto aN
b7:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ir = m.G27
	if ct == ir {
		goto p
	}
	is = m.G26
	if ct != is {
		goto ch
	}
	if e == a4 {
		goto Q
	}
	goto p
ch:
	it = m.G10
	if ct != it {
		goto p
	}
	if e == a4 {
		goto Q
	}
	iu = m.Env.PyUnicode_Equal(m, e, a4)
	a = m.M
	e2 = base.B2i32(iu != 0)
	goto aN
cf:
	iz = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	cu = iz
	goto cg
b9:
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		fI = a5
		fJ = f
		goto aL
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e7
	if e7 == 0 {
		fF = a5
		fG = f
		fH = h
		goto aM
	}
	cG = l
	cH = d
	by = b
	cI = g
	cJ = a5
	cK = o
	cL = ah
	cM = aS
	cN = aT
	cO = f
	cP = k
	cQ = e
	goto R
cd:
	iH = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[13])))
	iI = m.G5
	if B == iI {
		goto aQ
	}
	if e == B {
		goto e
	}
	iJ = m.G27
	if cv != iJ {
		goto ci
	}
	aP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 15 < uint32(cx) {
		goto cj
	}
	iK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if base.F64_lt(aP, base.F64_convert_i32_s(iK*(1-cx&3))) != 0 {
		goto h
	}
e:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		v = e
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
	v = e
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	if f == 0 {
		goto S
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ft {
		goto S
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fu
	if fu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fv {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fv + 1
ck:
	fw = m.Env.PyDict_GetItemWithError(m, g, v)
	a = m.M
	if fw != 0 {
		aj = fw
		goto aS
	}
	iX = m.G5
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		aj = iX
		goto aS
	}
	F = b + 120
	G = 548
	H = v
	I = d
	goto b
ce:
	a6 = 0
	Fn992(m, au, a6, a6, a6)
	a = m.M
	e8 = b + 116
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if !(e9 <= 1073741823) {
		F = e8
		G = 543
		H = f
		I = a6
		goto b
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fa
	fb = 543
	if fa != 0 {
		F = e8
		G = fb
		H = f
		I = a6
		goto b
	}
	f9 = au
	ga = fb
	goto aj
aT:
	bD = fr
	bE = 547
	goto n
h:
	fq = Fn1142(m, ah, e)
	a = m.M
	if fq != 0 {
		v = fq
		goto aR
	}
	x = o
	y = 547
	goto a
q:
	if bx == 0 {
		goto e
	}
	goto h
aU:
	bx = int32(uint32(fp) >> 31)
	goto q
T:
	if ba == 0 {
		goto e
	}
	if a7&2 != 0 {
		goto cl
	}
	fo = ba
cm:
	fp = fo
	goto aU
cn:
	iV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ba = iV - iW
	goto T
r:
	fn = 0
	if a9 < fn {
		fr = fn
		goto aT
	}
	bx = a9
	goto q
aQ:
	iT = m.Env.PyObject_RichCompare(m, e, B, int32(0))
	a = m.M
	iU = Fn1111(m, iT)
	a = m.M
	a9 = iU
	goto r
ci:
	iQ = m.G26
	if cv != iQ {
		goto aQ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if a7 != cz {
		goto co
	}
	a8 = int32(uint32(a7) >> 3)
cp:
	if a8 == 0 {
		goto e
	}
	if a8 == 1 {
		goto cn
	}
	fk = a8 << 2
	fl = 8
	cB = a8
	cC = e + fk + fl
	cD = B + fk + fl
cq:
	iR = *(*int32)(unsafe.Add(a, uint32(cC)))
	iS = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = iR - iS
	if uint32(cB) < 2 {
		ba = cE
		goto T
	}
	fm = -4
	if cE == 0 {
		cB = cB + -1
		cC = cC + fm
		cD = cD + fm
		goto cq
	}
	ba = cE
	goto T
cj:
	if uint64(base.I64_reinterpret_f64(aP)<<1) < 18437736874454810624 {
		goto cr
	}
	if base.F64_lt(aP, float64(0)) == 0 {
		goto e
	}
	goto h
cr:
	fc = cx & 3
	if base.F64_ge(aP, float64(0)) == 0 {
		goto cs
	}
	if 1 < uint32(fc) {
		goto e
	}
	if base.F64_lt(aP, float64(1.073741824e+09)) != 0 {
		goto h
	}
ct:
	cy = 0
	C = m.Env.PyObject_RichCompare(m, e, B, cy)
	a = m.M
	if C == cy {
		fr = cy
		goto aT
	}
	iL = m.G11
	if C == iL {
		goto aV
	}
	iM = m.G12
	if C == iM {
		goto aV
	}
	iN = m.G5
	if C != iN {
		goto cu
	}
aV:
	iO = m.G11
	bw = base.B2i32(C == iO)
cv:
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fd {
		a9 = bw
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fe
	if fe != 0 {
		a9 = bw
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	a9 = bw
	goto r
cs:
	if fc == 0 {
		goto h
	}
	if base.F64_gt(aP, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto ct
cu:
	iP = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bw = iP
	goto cv
co:
	ff = 3
	cA = a7 & ff
	fg = cz & ff
	if !(uint32(cA) <= uint32(fg)) {
		bx = 1
		goto q
	}
	if !(uint32(fg) <= uint32(cA)) {
		bx = 0
		goto q
	}
	fh = 3
	fi = int32(uint32(a7) >> (uint(fh) % 32))
	fj = (fi - int32(uint32(cz)>>(uint(fh)%32))) * (1 - cA)
	if fj != 0 {
		fp = fj
		goto aU
	}
	a8 = fi
	goto cp
cl:
	fo = 0 - ba
	goto cm
aS:
	fx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fx {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fx + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	av = m.Env.PyObject_VectorcallMethod(m, i0, b+96, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fy {
		goto aW
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fz
	if fz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	fA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fA {
		goto aX
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fB
	if fB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aX:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cF
	if av == cF {
		fK = cF
		goto aK
	}
	fC = 0
	i1 = m.Env.PyDict_SetItem(m, g, v, av)
	a = m.M
	if i1 < fC {
		fK = fC
		goto aK
	}
	fD = *(*int32)(unsafe.Add(a, uint32(av)))
	if !(fD <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
		f = v
		i = k
		j = e
		goto ab
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fE
	if fE != 0 {
		cG = l
		cH = d
		by = b
		cI = g
		cJ = h
		cK = o
		cL = ah
		cM = aS
		cN = aT
		cO = v
		cP = k
		cQ = e
		goto R
	}
	fF = h
	fG = v
	fH = av
	goto aM
bB:
	i5 = m.Env.PyObject_GetAttr(m, k, fM)
	a = m.M
	n = i5
	goto bC
bD:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i6 = m.G10
	if cS != i6 {
		goto cx
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if fO <= 1073741823 {
		goto cy
	}
	w = n
U:
	fR = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	fS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	jl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fU = 25
	fV = 31
	fW = 2
	fX = 7
	bb = Fn1098(m, b+96, 4, jl+jm+46, fT<<(uint(fU)%32)>>(uint(fV)%32)+int32(uint32(fT)>>(uint(fW)%32))&fX|(fS<<(uint(fU)%32)>>(uint(fV)%32)+int32(uint32(fS)>>(uint(fW)%32))&fX))
	a = m.M
	if bb != 0 {
		goto cz
	}
	J = e
	K = l
	L = q
	N = cR
	O = bz
	P = f
	Q = k
	R = w
	goto d
aY:
	if 1073741823 < cT {
		w = bB
		goto U
	}
	fQ = cT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fQ
	if fQ != 0 {
		w = bB
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = bB
	goto U
cx:
	i7 = m.G26
	if cS != i7 {
		goto cA
	}
	i8 = m.G26
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+44))
	ja = m.T0[i9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bA = ja
aZ:
	if bA != 0 {
		goto cB
	}
	aC = e
	aD = l
	aE = b
	aF = g
	aG = q
	aH = h
	aI = cR
	aJ = bz
	aK = f
	aL = k
	aM = 0
	aN = n
	goto I
cy:
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	cT = fP
	bB = n
	goto aY
cA:
	jb = m.G27
	if cS == jb {
		jc = m.G27
		jd = *(*int32)(unsafe.Add(a, uint32(jc)+44))
		je = m.T0[jd].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		bA = je
		goto aZ
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[11])))
	jh = m.Env.PyObject_Format(m, n, jg)
	a = m.M
	bA = jh
	goto aZ
cB:
	ji = *(*int32)(unsafe.Add(a, uint32(n)))
	cT = ji
	bB = bA
	goto aY
cz:
	fY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fY {
		goto a0
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fZ
	if fZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a0:
	f0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f0 {
		goto a1
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f1
	if f1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	cU = 0
	jn = m.G13
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	aw = Fn949(m, jo, b+92, -2147483647, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	Fn926(m, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	f3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f3 {
		goto a2
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4
	if f4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a2:
	if aw == 0 {
		x = cU
		y = bz
		goto a
	}
	bc = 0
	Fn992(m, aw, bc, bc, bc)
	a = m.M
	f5 = b + 116
	f6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if !(f6 <= 1073741823) {
		F = f5
		G = 538
		H = f
		I = bc
		goto b
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f7
	f8 = 538
	if f7 != 0 {
		F = f5
		G = f8
		H = f
		I = bc
		goto b
	}
	f9 = aw
	ga = f8
	goto aj
bc:
	jp = *(*int32)(unsafe.Add(a, uint32(aO)))
	cX = bd
	cY = 0
	bI = jp
	cZ = ak
	bJ = aO
	c0 = be
	c1 = bf
	c2 = bg
	c3 = bh
	goto H
}
func Fn1420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gE, b, cl, gF, aZ, cm, bB, cn, bC, co, gG, gH, bD, cp, bE, cq int32
	var a0, gI, gJ, gK, gL, gM, cr, bF, bG, cs, gN, ct, cu, bH, ag, ah int32
	var gO, gP, gQ, gR, cv, bI, d, bJ, cw, ai, a1, gS, bK, P, gT, cx int32
	var bL, cy, bM, cz, gU, aj, l, n, bN, cA, cB, cC, gV, bO, gW, au int32
	var cD, cE, gX, gY, gZ, cF, o, g0, g1, a2, bP, cG, cH, cI, cJ, av int32
	var cK, cL, cM, g2, a3, cN, cO, cP, cQ, cR, cS, cT, cU, g3, g4, g5 int32
	var aw, g6, bQ, Q, g7, cV, bR, cW, bS, cX, g8, R, e, g, cY, g9 int32
	var bT, ha, ax, cZ, c0, hb, hc, hd, c1, bU, c2, p, c3, c4, he, hf int32
	var ak, c5, c6, hg, hh, a4, bV, c7, c8, c9, da, db, ay, dc, al, am int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var az, a5, dt, du, j, dv, a6, dw, dx, dy, dz, dA, an, dB, hi, a7 int32
	var S, z, hj, dC, hk, hl, hm, hn, ho, bW, dD, bX, dE, hp, dF, bY int32
	var dG, hq, hr, bZ, a8, hs, b0, ht, aA, dH, dI, hu, hv, hw, dJ, q int32
	var hx, hy, b1, b2, dK, dL, dM, dN, dO, T, dP, ao, hz, U, dQ, aB int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, a9, d2, d3, d4, ba int32
	var d5, d6, d7, bb, d8, d9, ea, bc, eb, ec, ed, ee, ef, eg, eh, ei int32
	var c, ej, ek, el, em, en, eo, ep, hA, b3, hB, aC, eq, er, hC, hD int32
	var hE, es, b4, aD, et, eu, ev, b5, ew, hF, hG, A, ex, hH, ey, hI int32
	var ez, hJ, hK, r, eA, eB, hL, hM, ap, aE, eC, eD, b6, b7, eE, eF int32
	var V, bd, be, bf, eG, hN, hO, eH, eI, eJ, aF, b8, eK, eL, hP, eM int32
	var hQ, eN, hR, hS, W, hT, hU, hV, hW, eO, hX, hY, eP, f, eQ, eR int32
	var hZ, h0, h1, h2, eS, eT, eU, h3, eV, h4, eW, h5, h6, X, eX, eY int32
	var eZ, e0, e1, e2, h7, h8, B, h9, e3, ia, e4, ib, ic, k, aq, e5 int32
	var e6, id, ie, bg, bh, e7, e8, e9, fa, aG, fb, b9, fc, ig, C, fd int32
	var aH, fe, ff, fg, fh, aI, fi, fj, fk, bi, aJ, aK, fl, ca, cb, cc int32
	var fm, bj, bk, fn, s, t, u, fo, bl, fp, fq, fr, fs, ft, fu, fv int32
	var D, v, E, bm, fw, fx, fy, fz, fA, fB, fC, bn, fD, fE, F, bo int32
	var fF, fG, fH, fI, ih, Y, G, ii, fJ, ij, ik, il, im, in, cd, fK int32
	var ce, fL, io, fM, cf, fN, ip, iq, cg, bp, ir, ch, is, aL, fO, fP int32
	var it, iu, iv, fQ, w, iw, fR, ix, fS, iy, iz, x, aM, fT, fU, iA int32
	var iB, aN, aO, fV, fW, ci, cj, fX, fY, H, Z, bq, br, fZ, aP, f0 int32
	var f1, f2, f3, aQ, f4, f5, f6, h, i, f7, bs, f8, f9, ga, gb, gc int32
	var gd, ge, aa, ab, ac, ad, ae, bt, gf, gg, I, J, K, L, N, bu int32
	var gh, gi, gj, gk, ar, as, O, aR, bv, gl, gm, gn, gp, gq, ck, aS int32
	var aT, aU, aV, gr, gs, at, y, af, gt, gu, bw, gv, gw, bx, gx, gy int32
	var aW, by, iC, iD, iE, bz, gz, gA, bA, gB, gC, gD, aX, aY int32
	var iF int64
	_, _ = gK, iE
	gE = m.G0
	b = gE - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cl = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gF
	iF = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iF
	if l3 == 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto h
	}
	if aZ == 0 {
		goto af
	}
	cm = l1 + l2<<2
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto ag
	case 2:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 25537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 18628
	gI = m.G13
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, a0+88888, b)
	a = m.M
i:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bA == 0 {
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gB {
		goto q
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gC
	if gC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	gD = m.G1
	Fn1227(m, gD+25514, 316, gD+1069)
	a = m.M
	aX = b
	aY = 0
j:
	m.G0 = aX + 96
	return aY
h:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bz == 0 {
		goto i
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gz {
		goto i
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gA
	if gA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 25537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 18628
	iC = m.G13
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, by+88888, b+32)
	a = m.M
	goto h
aZ:
	aW = ag + 2
	goto e
a0:
	aW = ag + 3
	goto e
k:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cw + 1
a1:
	ai = b + 60
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(a1)+92))
	bK = gS
a2:
	P = *(*int32)(unsafe.Add(a, uint32(bK)))
	if P == 0 {
		goto a3
	}
	gT = m.G5
	if P != gT {
		goto a4
	}
a3:
	cx = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if cx != 0 {
		bK = cx
		goto a2
	}
	bL = 0
	aj = bL
	l = bL
	n = bL
a5:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	if cA&268435456 == 0 {
		goto a6
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	cC = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[18])))
	bO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[19])))
	gW = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bO, gW)
	a = m.M
	if au == cB {
		goto a7
	}
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cD {
		o = au
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cD + 1
	o = au
ah:
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g1 = m.G28
	if g0 == g1 {
		goto a8
	}
	av = o
	cK = ai
	cL = 0
	cM = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cL
	g2 = Fn1223(m, av, cK, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
r:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS == 0 {
		fv = cP
		goto aj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto ak
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = cS
b:
	if l == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if aj == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	ep = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[18])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[19])))
	hB = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hA, b3, hB)
	a = m.M
	if aC == 0 {
		goto ba
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	aD = aC
bc:
	et = m.Env.PyObject_IsInstance(m, c, aD)
	a = m.M
	if et != -1 {
		goto bd
	}
	bj = 0
	bk = 330
v:
	fn = 0
	aa = fn
	ab = c
	ac = fn
	ad = bj
	ae = bk
w:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt == 0 {
		I = aa
		J = ab
		K = ac
		L = ad
		N = ae
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gf {
		I = aa
		J = ab
		K = ac
		L = ad
		N = ae
		goto l
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gg
	if gg != 0 {
		I = aa
		J = ab
		K = ac
		L = ad
		N = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	I = aa
	J = ab
	K = ac
	L = ad
	N = ae
l:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bu == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	if K == 0 {
		ar = I
		as = J
		O = L
		aR = N
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gj {
		ar = I
		as = J
		O = L
		aR = N
		goto m
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gk
	if gk != 0 {
		ar = I
		as = J
		O = L
		aR = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ar = I
	as = J
	O = L
	aR = N
m:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bv == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gl {
		goto y
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gm
	if gm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gn {
		goto z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gp
	if gp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	gq = m.G1
	Fn1227(m, gq+25514, aR, gq+1069)
	a = m.M
	ck = 0
	if ar == ck {
		at = as
		y = b
		af = ck
		goto A
	}
	aS = ar
	aT = as
	aU = b
	aV = ck
al:
	gr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gr {
		at = aT
		y = aU
		af = aV
		goto A
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gs
	if gs != 0 {
		at = aT
		y = aU
		af = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	at = aT
	y = aU
	af = aV
A:
	gt = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gt {
		goto am
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gu
	if gu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	bw = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if bw == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
B:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+76))
	if bx == 0 {
		aX = y
		aY = af
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gx {
		aX = y
		aY = af
		goto j
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gy
	if gy != 0 {
		aX = y
		aY = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aX = y
	aY = af
	goto j
an:
	cr = (2 - l2) & 3
	if cr == 0 {
		bH = l2
		goto be
	}
	bF = l2
	bG = b + 72 + l2<<2
	cs = cr
bf:
	gN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gN == 0 {
		aW = bF
		goto e
	}
	ct = bF + 1
	cu = cs + -1
	if cu != 0 {
		bF = ct
		bG = bG + 4
		cs = cu
		goto bf
	}
	bH = ct
be:
	if uint32(l2+1) < 3 {
		goto k
	}
	ag = bH
	ah = b + 72 + bH<<2
bg:
	gO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gO == 0 {
		aW = ag
		goto e
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if gP != 0 {
		goto bh
	}
	aW = ag + 1
	goto e
aW:
	gL = m.G1
	gM = Fn1354(m, l3, cm, b+56, b+72, l2, aZ, gL+25537)
	a = m.M
	if gM < 0 {
		goto h
	}
	goto an
af:
	if l2 != 2 {
		goto aY
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cq {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cq + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	goto k
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	gG = m.G1
	gH = Fn1354(m, l3, cm, b+56, b+72, l2, aZ, gG+25537)
	a = m.M
	if gH < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto an
aX:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cn + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	goto ag
bh:
	gQ = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if gQ == 0 {
		goto aZ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if gR == 0 {
		goto a0
	}
	cv = ag + 4
	if cv != 2 {
		ag = cv
		ah = ah + 16
		goto bg
	}
	goto k
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cy {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cy + 1
bm:
	bM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cz {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cz + 1
bn:
	gU = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	aj = P
	l = bM
	n = gU
	goto a5
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bm == 0 {
		goto C
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fw {
		goto C
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fx
	if fx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
C:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fy
	if D == fy {
		goto D
	}
	fz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fz {
		goto D
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fA
	if fA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if E == 0 {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fC
	if fC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bn == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
F:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == F {
		goto G
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fF {
		goto G
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fG
	if fG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
G:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	ih = m.G38
	if fI == fH {
		h = F
		i = v
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ih)))
	if Y == G {
		goto H
	}
	ii = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ii)+84))
	if fJ&67108864 == 0 {
		goto bo
	}
	ij = Fn1367(m, Y, G)
	a = m.M
	cg = ij
ao:
	if cg == 0 {
		h = F
		i = v
		goto a
	}
H:
	bp = m.G1
	Fn1227(m, bp+25514, v, bp+1069)
	a = m.M
	Fn1364(m, a1, b+84, b+88, b+92)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[18])))
	ch = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[20])))
	is = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, ir, ch, is)
	a = m.M
	if aL == 0 {
		goto bp
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fO {
		w = aL
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO + 1
	w = aL
ap:
	iw = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[21])))
	ix = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if fS == 0 {
		goto bq
	}
	iy = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, w, fR)
	a = m.M
	x = iy
br:
	aM = 328
	if x != 0 {
		goto bs
	}
	h = w
	i = aM
a:
	f7 = *(*int32)(unsafe.Add(a, uint32(a1)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = aj
	if bs == 0 {
		goto I
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gb
	if gb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	gc = 0
	if n == gc {
		goto K
	}
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto K
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	aa = 0
	ab = d
	ac = gc
	ad = h
	ae = i
	goto w
aj:
	D = 0
	v = 319
	E = fv
	goto f
aq:
	fv = 0
	goto aj
c:
	fo = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = R
	if bl == 0 {
		goto L
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fp {
		goto L
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq
	if fq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto M
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	if fs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if g == 0 {
		D = s
		v = t
		E = u
		goto f
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ft {
		D = s
		v = t
		E = u
		goto f
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fu
	if fu != 0 {
		D = s
		v = t
		E = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = s
	v = t
	E = u
	goto f
ar:
	s = 0
	t = 326
	u = an
	goto c
a6:
	g3 = m.G41
	if bN == g3 {
		goto N
	}
	if cA&134217728 != 0 {
		goto N
	}
	g4 = m.G41
	g5 = m.Env.PyType_IsSubtype(m, bN, g4)
	a = m.M
	if g5 != 0 {
		goto N
	}
	c = d
	goto b
a7:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bt
	}
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cE, gY)
	a = m.M
	if gZ == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cF = Fn1230(m, bO)
	a = m.M
	if cF == 0 {
		goto aq
	}
	o = cF
	goto ah
a8:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cG + 1
bu:
	cH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cH {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cH + 1
bv:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		goto as
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	av = bP
	cK = b + 56
	cL = a2
	cM = 2
	goto a9
N:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	bQ = g6
bw:
	Q = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if Q == 0 {
		goto bx
	}
	g7 = m.G5
	if Q != g7 {
		goto by
	}
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if cV != 0 {
		bQ = cV
		goto bw
	}
	bR = 0
	R = bR
	e = bR
	g = bR
bz:
	cY = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[18])))
	bT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[19])))
	ha = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bT, ha)
	a = m.M
	if ax == 0 {
		goto bA
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cZ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cZ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	p = ax
bC:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c3 + 1
bD:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, hf, b+56, int32(-2147483647), c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto at
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	if c6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if ak != 0 {
		goto bE
	}
	j = p
d:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == dv {
		goto O
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dw {
		goto O
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dx
	if dx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
O:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dy
	if j == dy {
		goto P
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto P
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	if dA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	hi = m.G38
	a7 = 322
	if dB != 0 {
		goto bF
	}
	s = 0
	t = a7
	u = an
	goto c
by:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW + 1
bG:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cX + 1
bH:
	g8 = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	R = Q
	e = bS
	g = g8
	goto bz
au:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = ei
	goto b
bA:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto av
	}
	hb = m.G15
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, c0, hc)
	a = m.M
	if hd != 0 {
		goto bI
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	j = c1
	goto d
av:
	bU = Fn1230(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	c2 = 0
	if bU == c2 {
		j = c2
		goto d
	}
	p = bU
	goto bC
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bE:
	hg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hh = m.G28
	if hg == hh {
		goto bJ
	}
	db = -2147483647
	ay = p
	dc = ai
	al = 0
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = Fn1223(m, ay, dc, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if al == 0 {
		goto Q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		goto Q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	if de != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	df = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < df {
		goto aw
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dg
	if dg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	if am == dj {
		goto bL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	if e == dm {
		goto R
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto R
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if R == 0 {
		goto S
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		goto S
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	if g == 0 {
		c = am
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		c = am
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds == 0 {
		ei = am
		goto au
	}
	c = am
	goto b
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c7 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
bM:
	c8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c8 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c8 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		goto az
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	db = 2
	ay = a4
	dc = b + 56
	al = bV
	goto bK
bL:
	az = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 == az {
		j = az
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dt {
		j = az
		goto d
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = du
	if du != 0 {
		j = az
		goto d
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	j = az
	goto d
bF:
	S = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	z = *(*int32)(unsafe.Add(a, uint32(hi)))
	if S == z {
		goto T
	}
	hj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if dC&67108864 == 0 {
		goto bO
	}
	hk = Fn1367(m, S, z)
	a = m.M
	bZ = hk
aA:
	if bZ == 0 {
		s = 0
		t = a7
		u = an
		goto c
	}
T:
	a8 = m.G1
	Fn1227(m, a8+25514, 322, a8+1069)
	a = m.M
	Fn1364(m, aw, b+92, b+88, b+84)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[18])))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[19])))
	ht = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hs, b0, ht)
	a = m.M
	if aA == 0 {
		goto bP
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		q = aA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH + 1
	q = aA
aB:
	hx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hy = m.G28
	if hx == hy {
		goto bQ
	}
	dO = -2147483648
	T = 0
	dP = ai
	ao = q
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	hz = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[23])))
	if U != 0 {
		goto bS
	}
	dY = T
	dZ = ao
bT:
	s = dY
	t = 326
	u = dZ
	goto c
bO:
	hl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < hm {
		goto n
	}
	if -1 < dC {
		goto n
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if hn&1073741824 == 0 {
		goto n
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if ho&64 == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if bW == 0 {
		goto bU
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if 1 <= dD {
		goto bV
	}
	s = 0
	t = a7
	u = an
	goto c
n:
	hr = m.Env.PyErr_GivenExceptionMatches(m, S, z)
	a = m.M
	bZ = hr
	goto aA
bU:
	bY = S
bW:
	if bY == 0 {
		goto bX
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bY)+128))
	if dG == z {
		goto T
	}
	bY = dG
	goto bW
bV:
	bX = bW + 16
	dE = dD
bY:
	hp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hp == z {
		goto T
	}
	dF = dE + -1
	if dF != 0 {
		bX = bX + 4
		dE = dF
		goto bY
	}
	s = 0
	t = a7
	u = an
	goto c
bX:
	hq = m.G18
	bZ = base.B2i32(z == hq)
	goto aA
bP:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bZ
	}
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, dI, hv)
	a = m.M
	if hw == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dJ = Fn1230(m, b0)
	a = m.M
	if dJ == 0 {
		goto ar
	}
	q = dJ
	goto aB
bQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dK {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dK + 1
b0:
	dL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dL {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dL + 1
b1:
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dM {
		goto aC
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dN
	if dN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	dO = 1
	T = b2
	dP = b + 56
	ao = b1
	goto bR
b2:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		goto aD
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d1
	if d1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a9 == 0 {
		goto U
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d2 {
		goto U
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d3
	if d3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
U:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ba == d4 {
		goto V
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d5 {
		goto V
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = d6
	if d6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
V:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d7
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == d7 {
		goto W
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
W:
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = R
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eb
	if bc == eb {
		goto X
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
X:
	if e == 0 {
		goto Y
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ef
	if ef != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if g == 0 {
		c = aB
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		c = aB
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		c = aB
		goto b
	}
	ei = aB
	goto au
bS:
	dQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dQ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ + 1
b3:
	aB = m.Env.PyObject_Vectorcall(m, ao, dP, dO, U)
	a = m.M
	if T == 0 {
		goto Z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dR {
		goto Z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dS
	if dS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto aE
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dV {
		goto aF
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dW
	if dW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	if aB != 0 {
		goto b2
	}
	dX = 0
	dY = dX
	dZ = dX
	goto bT
aa:
	fm = 0
	I = cb
	J = c
	K = fm
	L = fm
	N = cc
	goto l
ab:
	cb = 0
	cc = ca
	goto aa
ba:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aG
	}
	hC = m.G15
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, er, hD)
	a = m.M
	if hE != 0 {
		goto b4
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = es
	cb = es
	cc = 330
	goto aa
aG:
	b4 = Fn1230(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	if b4 != 0 {
		aD = b4
		goto bc
	}
	ca = 330
	goto ab
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eu {
		goto aH
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ev
	if ev != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	if et != 0 {
		goto b5
	}
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ew
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[20])))
	A = Fn1220(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	ex = 331
	if A == ew {
		bj = b5
		bk = ex
		goto v
	}
	hH = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[21])))
	hI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if ez == 0 {
		goto b6
	}
	hJ = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, A, ey)
	a = m.M
	r = hJ
b7:
	if r == 0 {
		bj = b5
		bk = ex
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hM = m.G28
	if hL == hM {
		goto b8
	}
	V = r
	bd = 0
	be = -2147483648
	bf = ai
ac:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	hN = Fn1223(m, V, bf, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1203(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eH {
		goto aJ
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eI
	if eI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	eJ = 331
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF == 0 {
		ca = eJ
		goto ab
	}
	b8 = 0
	Fn1264(m, aF, b8, b8)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eK {
		goto aK
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eL
	if eL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cb = b8
	cc = eJ
	goto aa
b5:
	hP = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[24])))
	hQ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if eN == 0 {
		goto b9
	}
	hR = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, bI, eM)
	a = m.M
	W = hR
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	if W != 0 {
		goto cb
	}
	ca = 333
	goto ab
b6:
	hK = m.Env.PyObject_GetAttr(m, A, ey)
	a = m.M
	r = hK
	goto b7
b8:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eC + 1
cc:
	eD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eD + 1
cd:
	b6 = 1
	b7 = b + 56
	eE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eE {
		V = aE
		bd = ap
		be = b6
		bf = b7
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eF
	if eF != 0 {
		V = aE
		bd = ap
		be = b6
		bf = b7
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	V = aE
	bd = ap
	be = b6
	bf = b7
	goto ac
b9:
	hS = m.Env.PyObject_GetAttr(m, bI, eM)
	a = m.M
	W = hS
	goto ca
cb:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[25])))
	hV = m.Env.PyObject_GetOptionalAttr(m, W, hU, b+56)
	a = m.M
	if hV != 0 {
		goto ce
	}
	hW = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < eO {
		goto cf
	}
	hX = m.G5
	*(*int32)(unsafe.Add(a, uint32(hX))) = eO + 1
cf:
	hY = m.G5
	f = hY
cg:
	eQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eQ {
		goto aL
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eR
	if eR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hZ = m.G11
	if f == hZ {
		goto aM
	}
	h0 = m.G12
	if f == h0 {
		goto aM
	}
	h1 = m.G5
	if f != h1 {
		goto ch
	}
aM:
	h2 = m.G11
	eU = base.B2i32(f == h2)
ci:
	if eU == 0 {
		goto aN
	}
	h3 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[26])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if eW == 0 {
		goto cj
	}
	h5 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, c, eV)
	a = m.M
	X = h5
ck:
	eX = 334
	if X == 0 {
		bi = eX
		goto o
	}
	eY = 0
	eZ = Fn1402(m, X, f)
	a = m.M
	if eZ < eY {
		aa = f
		ab = c
		ac = X
		ad = eY
		ae = eX
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aO:
	if eZ == 0 {
		goto aN
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[20])))
	B = Fn1220(m, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if B != 0 {
		goto cl
	}
	ar = f
	as = c
	O = e2
	aR = 335
	goto m
ce:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eP != 0 {
		f = eP
		goto cg
	}
	bj = 0
	bk = 333
	goto v
aN:
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if fl <= 1073741823 {
		goto cm
	}
	aS = f
	aT = c
	aU = b
	aV = c
	goto al
g:
	aa = f
	ab = c
	ac = 0
	ad = aJ
	ae = aK
	goto w
ch:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if eS <= eT {
		eU = eT
		goto ci
	}
	aJ = eS
	aK = 334
	goto g
cj:
	h6 = m.Env.PyObject_GetAttr(m, c, eV)
	a = m.M
	X = h6
	goto ck
o:
	aJ = 0
	aK = bi
	goto g
cl:
	h9 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[27])))
	ia = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if e4 == 0 {
		goto cn
	}
	ib = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, B, e3)
	a = m.M
	k = ib
co:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	aq = 335
	if k == 0 {
		bi = aq
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e5 {
		goto aP
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e6
	if e6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aP:
	id = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ie = m.G28
	if id == ie {
		goto cp
	}
	aG = k
	fb = -2147483648
	b9 = 0
	fc = ai
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	ig = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	if C == 0 {
		bi = aq
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fd {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fd + 1
cr:
	aH = m.Env.PyObject_Vectorcall(m, aG, fc, fb, C)
	a = m.M
	Fn1203(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto aQ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ff
	if ff != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fg {
		goto aR
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fh
	if fh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	if aH == aI {
		bi = aq
		goto o
	}
	fi = 0
	Fn1264(m, aH, fi, fi)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fj {
		aJ = aI
		aK = aq
		goto g
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fk
	if fk != 0 {
		aJ = aI
		aK = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aJ = aI
	aK = aq
	goto g
cn:
	ic = m.Env.PyObject_GetAttr(m, B, e3)
	a = m.M
	k = ic
	goto co
cp:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e7 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = e7 + 1
cs:
	e8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e8 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = e8 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aS:
	aG = bh
	fb = 1
	b9 = bg
	fc = b + 56
	goto cq
cm:
	*(*int32)(unsafe.Add(a, uint32(c))) = fl + 1
	aS = f
	aT = c
	aU = b
	aV = c
	goto al
bo:
	ik = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if -1 < il {
		goto p
	}
	if -1 < fJ {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if im&1073741824 == 0 {
		goto p
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if in&64 == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if cd == 0 {
		goto cu
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if fK < 1 {
		h = F
		i = v
		goto a
	}
	ce = cd + 16
	fL = fK
cv:
	io = *(*int32)(unsafe.Add(a, uint32(ce)))
	if io == G {
		goto H
	}
	fM = fL + -1
	if fM == 0 {
		h = F
		i = v
		goto a
	}
	ce = ce + 4
	fL = fM
	goto cv
p:
	iq = m.Env.PyErr_GivenExceptionMatches(m, Y, G)
	a = m.M
	cg = iq
	goto ao
cu:
	cf = Y
cw:
	if cf == 0 {
		goto cx
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if fN != G {
		cf = fN
		goto cw
	}
	goto H
cx:
	ip = m.G18
	cg = base.B2i32(G == ip)
	goto ao
bp:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto aT
	}
	it = m.G15
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, fP, iu)
	a = m.M
	if iv != 0 {
		goto cy
	}
	h = F
	i = 328
	goto a
aT:
	fQ = Fn1230(m, ch)
	a = m.M
	if fQ != 0 {
		w = fQ
		goto ap
	}
	h = F
	i = 328
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
bq:
	iz = m.Env.PyObject_GetAttr(m, w, fR)
	a = m.M
	x = iz
	goto br
bs:
	fT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fT {
		goto aU
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fU
	if fU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aU:
	iA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iB = m.G28
	if iA == iB {
		goto cz
	}
	H = 0
	Z = x
	bq = -2147483648
	br = ai
ad:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aP = Fn1223(m, Z, br, bq)
	a = m.M
	if H == fZ {
		goto ae
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f0 {
		goto ae
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f1
	if f1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aV:
	aQ = 0
	if aP == aQ {
		h = aQ
		i = aM
		goto a
	}
	f4 = 0
	Fn1264(m, aP, f4, f4)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f5 {
		h = aQ
		i = aM
		goto a
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f6
	if f6 != 0 {
		h = aQ
		i = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	h = aQ
	i = aM
	goto a
cz:
	aN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fV {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fV + 1
cA:
	fW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fW {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW + 1
cB:
	ci = 1
	cj = b + 56
	fX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fX {
		H = aO
		Z = aN
		bq = ci
		br = cj
		goto ad
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fY
	if fY != 0 {
		H = aO
		Z = aN
		bq = ci
		br = cj
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	H = aO
	Z = aN
	bq = ci
	br = cj
	goto ad
}
func Fn5701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, hU, b, dw, cv, cw, dx, cx, dy, cy, dz, hV, hW, dA, hX, bY int32
	var dB, bZ, hY, cz, hZ, b0, dC, cA, cB, dD, cC, dE, h0, b1, dF, a2 int32
	var h1, dG, dH, h2, h3, h4, a3, dI, b2, au, h5, cD, h6, a4, dJ, dK int32
	var h7, h8, h9, dL, u, ia, dM, ib, dN, ic, id, p, cE, dO, dP, dQ int32
	var ie, ig, P, dR, ih, ii, c, dS, dT, dU, dV, dW, dX, cF, v, ij int32
	var cG, dY, ik, il, Q, im, dZ, in, d0, io, ip, h, iq, d1, d2, ir int32
	var cH, is, a5, d3, d4, it, iu, iv, d5, w, iw, d6, ix, d7, iy, iz int32
	var x, d8, d9, ea, eb, ec, ed, ee, ef, iA, iB, cI, cJ, eg, eh, ei int32
	var ej, av, a6, ek, el, I, em, en, eo, ep, eq, iC, iD, q, er, iE int32
	var iF, es, et, eu, ev, ew, b3, cK, iG, ex, iH, cL, b4, b5, b6, ey int32
	var l, b7, a7, iI, y, z, r, A, iJ, iK, ez, iL, cM, eA, cN, eB int32
	var eC, cO, cP, eD, eE, iM, iN, iO, a8, eF, eG, R, b8, eH, eI, eJ int32
	var eK, iP, iQ, aw, eL, eM, eN, eO, a9, b9, eP, eQ, eR, iR, eS, iS int32
	var iT, eT, f, d, g, eU, iU, cQ, iV, ba, eV, eW, iW, iX, iY, eX int32
	var B, iZ, eY, i0, eZ, i1, i2, J, bb, e0, e1, e2, i3, i4, C, i5 int32
	var i6, i7, i8, i9, cR, e3, e4, e5, e6, e7, ja, ca, jb, e8, jc, jd int32
	var cS, e9, je, fa, jf, jg, D, fb, jh, fc, ji, fd, jj, jk, bc, fe int32
	var ff, i, fg, jl, cT, jm, bd, fh, fi, jn, jo, jp, fj, E, jq, fk int32
	var jr, fl, js, jt, S, fm, fn, be, cU, n, fo, fp, cV, ju, fq, fr int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, cb, jG, cc, cW, fs int32
	var e, ft, jH, cX, jI, bf, fu, fv, jJ, jK, jL, fw, F, jM, fx, jN int32
	var fy, jO, jP, K, fz, fA, jQ, jR, fB, fC, cY, T, fD, o, fE, fF int32
	var fG, fH, cZ, jS, fI, fJ, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, cd, fK, j4, ce, c0, fL, j, fM, fN, fO, bg, cf, cg, j5, j6 int32
	var c1, fP, fQ, fR, fS, fT, fU, c2, j7, k, U, fV, fW, j8, ch, ci int32
	var c3, G, c4, fX, j9, fY, fZ, c5, ka, bh, c6, f0, kb, f1, f2, kc int32
	var f3, cj, ck, c7, f4, kd, f5, f6, ke, f7, kf, kg, kh, f8, f9, ga int32
	var gb, gc, gd, ge, ki, c8, kj, bi, gf, gg, kk, kl, km, gh, H, kn int32
	var gi, ko, gj, kp, kq, s, gk, gl, gm, gn, kr, c9, ks, bj, gp, gq int32
	var kt, ku, kv, gr, L, gs, kw, da, kx, bk, gt, gu, ky, kz, kA, gv int32
	var V, kB, kC, db, dc, gw, gx, gy, gz, W, ax, gA, gB, kD, X, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, ay, az, aA, aB, g0, dd, de, df, dg int32
	var dh, di, dj, g1, bl, bm, bn, bo, bp, bq, br, bs, bt, g2, g3, g4 int32
	var g5, g6, g7, g8, cl, aC, aD, N, aE, aF, aG, aH, aI, aJ, aK, g9 int32
	var ha, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, hb, hc, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, hd, he, bF, bG, bH, cm, bI, bJ, bK, bL, bM, ak, al, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, aW, aX, aY, aZ, a0, a1 int32
	var hr, bN, bO, bP, bQ, bR, bS, bT, bU, bV, hs, ht, am, an, ao, ap int32
	var aq, ar, as, at, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var t, O, cn, hG, hH, co, hI, hJ, cp, hK, hL, hM, cq, kE, kF, kG int32
	var cr, hN, hO, cs, hP, hQ, ct, hR, hS, hT, bW, bX int32
	var kH, kI int64
	_, _, _ = h1, h4, kG
	cu = 0
	hU = m.G0
	b = hU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dw = m.G1
	kH = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kI
	if l3 == cu {
		goto Q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto o
	}
	if cv == 0 {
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
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 35972
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 18628
	h1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a5
	}
	dG = a2 + 4318
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	if l2 < 2 {
		goto a7
	}
	dH = 3
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH
	h2 = m.G13
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_Format(m, h3, a2+88888, b)
	a = m.M
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs == 0 {
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hP {
		goto p
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hQ
	if hQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
p:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ct == 0 {
		goto q
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hR {
		goto q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hS
	if hS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
q:
	hT = m.G1
	Fn5565(m, hT+35922, 224, hT+1102)
	a = m.M
	bW = b
	bX = 0
g:
	m.G0 = bW + 112
	return bX
o:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cr == 0 {
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq + 35972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq + 18628
	kE = m.G13
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, cq+88888, b+32)
	a = m.M
	goto o
d:
	dI = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h5 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[31])))
	cD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[32])))
	h6 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, h5, cD, h6)
	a = m.M
	if a4 == 0 {
		goto a9
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dJ {
		u = a4
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dJ + 1
	u = a4
V:
	ia = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[33])))
	ib = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dN == 0 {
		goto ba
	}
	ic = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, u, dM)
	a = m.M
	p = ic
bb:
	if p != 0 {
		goto bc
	}
	cE = 0
	d8 = u
	d9 = 225
	ea = cE
	eb = cE
	ec = cE
bd:
	ed = 0
	dd = d8
	de = ed
	df = d9
	dg = ea
	dh = eb
	di = ec
	dj = ed
W:
	g1 = 0
	bl = dd
	bm = de
	bn = g1
	bo = df
	bp = dg
	bq = dh
	br = di
	bs = dj
	bt = g1
h:
	g2 = 0
	aL = bl
	aM = bm
	aN = bn
	aO = bo
	aP = bp
	aQ = bq
	aR = br
	aS = bs
	aT = bt
	aU = g2
	aV = g2
r:
	hd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hd {
		bF = aM
		bG = b
		bH = aN
		cm = aO
		bI = aP
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		ak = aU
		al = aV
		goto s
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = he
	if he != 0 {
		bF = aM
		bG = b
		bH = aN
		cm = aO
		bI = aP
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		ak = aU
		al = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bF = aM
	bG = b
	bH = aN
	cm = aO
	bI = aP
	bJ = aQ
	bK = aR
	bL = aS
	bM = aT
	ak = aU
	al = aV
s:
	if al == 0 {
		goto t
	}
	hf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hf {
		goto t
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hg
	if hg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ak == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	hj = m.G1
	Fn5565(m, hj+35922, cm, hj+1102)
	a = m.M
	hk = 0
	if bI != 0 {
		bN = bF
		bO = bG
		bP = bH
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = hk
		goto v
	}
	am = bF
	an = bG
	ao = bH
	ap = bJ
	aq = bK
	ar = bL
	as = bM
	at = hk
w:
	if ap == 0 {
		goto x
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hu {
		goto x
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv
	if hv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if aq == 0 {
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		goto y
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if ar == 0 {
		goto z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hy {
		goto z
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hz
	if hz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	if am == 0 {
		goto A
	}
	hA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hA {
		goto A
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hB
	if hB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	if as == 0 {
		goto B
	}
	hC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hC {
		goto B
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hD
	if hD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	if ao == 0 {
		t = an
		O = at
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hE {
		t = an
		O = at
		goto i
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hF
	if hF != 0 {
		t = an
		O = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	t = an
	O = at
i:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if cn == 0 {
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hG {
		goto C
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hH
	if hH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
C:
	co = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if co == 0 {
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hI {
		goto D
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hJ
	if hJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
D:
	cp = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if cp == 0 {
		bW = t
		bX = O
		goto g
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hK {
		bW = t
		bX = O
		goto g
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hL
	if hL != 0 {
		bW = t
		bX = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bW = t
	bX = O
	goto g
Q:
	switch l2 + -2 {
	case 0:
		cA = cu
		goto X
	case 1:
		goto be
	default:
		goto a4
	}
R:
	hV = m.G1
	hW = Fn5674(m, l3, l1+l2<<2, b+80, b+64, l2, cv, hV+35972)
	a = m.M
	if hW < 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dA != 0 {
		bZ = dA
		goto bf
	}
	hX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[34])))
	dB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dB {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dB + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = bY
bf:
	if 1 < uint32(l2) {
		a3 = bZ
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if hY == 0 {
		hM = l2
		goto U
	}
	cz = l2 + 1
	if cz == 2 {
		a3 = bZ
		goto d
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b+64+cz<<2)))
	if hZ == 0 {
		hM = cz
		goto U
	}
	a3 = bZ
	goto d
S:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dz + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	goto R
T:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dy + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	goto S
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dx + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	goto T
X:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dD + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dE {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dE + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	if cA != 0 {
		a3 = cA
		goto d
	}
	h0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[34])))
	dF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	a3 = b1
	goto d
be:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dC {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dC + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cA = b0
	goto X
a5:
	dG = a2 + 5029
	goto a6
a7:
	dH = 2
	goto a8
v:
	hs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hs {
		am = bN
		an = bO
		ao = bP
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto w
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ht
	if ht != 0 {
		am = bN
		an = bO
		ao = bP
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto w
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	am = bN
	an = bO
	ao = bP
	ap = bR
	aq = bS
	ar = bT
	as = bU
	at = bV
	goto w
a:
	hr = m.G1
	Fn5565(m, hr+35922, aW, hr+1102)
	a = m.M
	bN = aX
	bO = b
	bP = aY
	bQ = c
	bR = aZ
	bS = h
	bT = a0
	bU = a1
	bV = 0
	goto v
Y:
	hq = 0
	aW = hn
	aX = ho
	aY = hq
	aZ = Q
	a0 = hp
	a1 = hq
	goto a
Z:
	hn = hl
	ho = 0
	hp = hm
	goto Y
E:
	hl = 231
	hm = 0
	goto Z
j:
	if bu == 0 {
		bF = bv
		bG = b
		bH = bw
		cm = bx
		bI = by
		bJ = bz
		bK = bA
		bL = bB
		bM = bC
		ak = bD
		al = bE
		goto s
	}
	aL = bu
	aM = bv
	aN = bw
	aO = bx
	aP = by
	aQ = bz
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	goto r
e:
	hb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hb {
		bu = Y
		bv = aa
		bw = ab
		bx = ac
		by = ad
		bz = ae
		bA = af
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		goto j
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hc
	if hc != 0 {
		bu = Y
		bv = aa
		bw = ab
		bx = ac
		by = ad
		bz = ae
		bA = af
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bu = Y
	bv = aa
	bw = ab
	bx = ac
	by = ad
	bz = ae
	bA = af
	bB = ag
	bC = ah
	bD = ai
	bE = aj
	goto j
aa:
	if dl == 0 {
		bu = dk
		bv = dm
		bw = dn
		bx = do
		by = dp
		bz = dq
		bA = dr
		bB = ds
		bC = dt
		bD = du
		bE = dv
		goto j
	}
	Y = dk
	Z = dl
	aa = dm
	ab = dn
	ac = do
	ad = dp
	ae = dq
	af = dr
	ag = ds
	ah = dt
	ai = du
	aj = dv
	goto e
b:
	g9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g9 {
		goto ab
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ha
	if ha != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	dk = aC
	dl = aD
	dm = aF
	dn = aE
	do = aG
	dp = c
	dq = aK
	dr = h
	ds = aH
	dt = aI
	du = aJ
	dv = 0
	goto aa
ac:
	cl = 0
	aC = cl
	aD = g4
	N = g5
	aE = cl
	aF = g6
	aG = g7
	aH = I
	aI = cl
	aJ = cl
	aK = g8
	goto b
ad:
	g3 = 0
	aW = 236
	aX = f
	aY = g3
	aZ = d
	a0 = g
	a1 = g3
	goto a
ae:
	aW = 242
	aX = f
	aY = 0
	aZ = d
	a0 = g
	a1 = i
	goto a
c:
	g0 = 0
	Y = ay
	Z = az
	aa = f
	ab = g0
	ac = aA
	ad = c
	ae = d
	af = h
	ag = g
	ah = i
	ai = g0
	aj = aB
	goto e
af:
	gZ = 0
	ay = gZ
	az = gY
	aA = 242
	aB = gZ
	goto c
ag:
	gX = 0
	aC = gX
	aD = gX
	N = gP
	aE = gQ
	aF = gR
	aG = gS
	aH = gT
	aI = gU
	aJ = gV
	aK = gW
	goto b
ah:
	eU = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[31])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[35])))
	iV = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, iU, cQ, iV)
	a = m.M
	if ba == 0 {
		goto bo
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eV {
		B = ba
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV + 1
	B = ba
ai:
	iZ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[36])))
	i0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if eZ == 0 {
		goto bp
	}
	i1 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, B, eY)
	a = m.M
	J = i1
bq:
	if J != 0 {
		goto br
	}
	bb = 0
	Y = bb
	Z = B
	aa = f
	ab = bb
	ac = 236
	ad = c
	ae = d
	af = h
	ag = g
	ah = bb
	ai = bb
	aj = bb
	goto e
aj:
	eT = m.G1
	Fn5565(m, eT+35922, 225, eT+1102)
	a = m.M
	t = b
	O = 0
	goto i
a9:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bs
	}
	h7 = m.G15
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dK, h8)
	a = m.M
	if h9 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dL = Fn5608(m, cD)
	a = m.M
	if dL == 0 {
		goto aj
	}
	u = dL
	goto V
ba:
	id = m.Env.PyObject_GetAttr(m, u, dM)
	a = m.M
	p = id
	goto bb
bt:
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ee {
		goto ak
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ef
	if ef != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	iA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iB = m.G28
	if iA == iB {
		goto bu
	}
	av = 0
	a6 = x
	ek = b + 84
	el = -2147483646
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	I = Fn5592(m, a6, ek, el)
	a = m.M
	if av == 0 {
		goto F
	}
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	eo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eo {
		goto al
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep
	if ep != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
al:
	if I == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[37])))
	q = Fn5592(m, iD, b+84, -2147483647)
	a = m.M
	if q != 0 {
		goto bw
	}
	hn = 232
	ho = eq
	hp = I
	goto Y
bc:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto am
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ + 1
bx:
	ie = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	ig = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[38])))
	if P == 0 {
		cF = p
		goto by
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dR + 1
bz:
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[39])))
	c = m.Env.PyObject_VectorcallMethod(m, ii, b+80, int32(-2147483646), P)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if c != 0 {
		goto bA
	}
	cF = 0
by:
	v = 0
	dk = v
	dl = cF
	dm = v
	dn = v
	do = 225
	dp = v
	dq = v
	dr = v
	ds = v
	dt = v
	du = v
	dv = cF
	goto aa
bA:
	ij = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[40])))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		Q = cG
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[40])))
	Q = il
bB:
	im = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[41])))
	in = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if d0 == 0 {
		goto bC
	}
	io = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, b2, dZ)
	a = m.M
	h = io
bD:
	if h != 0 {
		goto bE
	}
	hl = 229
	hm = 0
	goto Z
bC:
	ip = m.Env.PyObject_GetAttr(m, b2, dZ)
	a = m.M
	h = ip
	goto bD
bE:
	iq = m.G5
	if h == iq {
		d1 = 0
		f = d1
		d = Q
		g = d1
		goto ah
	}
	d2 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[31])))
	cH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[42])))
	is = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cH, is)
	a = m.M
	if a5 == 0 {
		goto bF
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d3 {
		w = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d3 + 1
	w = a5
aq:
	iw = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[43])))
	ix = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if d7 == 0 {
		goto bG
	}
	iy = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, w, d6)
	a = m.M
	x = iy
bH:
	if x != 0 {
		goto bt
	}
	d8 = w
	d9 = 231
	ea = c
	eb = Q
	ec = h
	goto bd
bF:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bI
	}
	it = m.G15
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, d4, iu)
	a = m.M
	if iv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	d5 = Fn5608(m, cH)
	a = m.M
	if d5 == 0 {
		goto E
	}
	w = d5
	goto aq
bG:
	iz = m.Env.PyObject_GetAttr(m, w, d6)
	a = m.M
	x = iz
	goto bH
bu:
	cI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eg + 1
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eh + 1
bK:
	ei = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	av = cJ
	a6 = cI
	ek = b + 80
	el = 3
	goto bv
bw:
	er = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iE = m.G20
	if er == iE {
		goto bL
	}
	iF = m.G21
	if er != iF {
		goto bM
	}
bL:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if es <= 1073741823 {
		goto bN
	}
	l = q
	b7 = 0
	a7 = 0
G:
	iI = m.G12
	y = iI
	z = 0
	r = Q
	A = b7
H:
	if a7 != 0 {
		goto bO
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iK = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iJ != iK {
		goto bP
	}
	if ez <= A {
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(iL+A<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(cM)))
	if eA < 1073741824 {
		eC = eA
		cO = cM
		goto as
	}
	cP = cM
at:
	R = cP
	b8 = A + 1
bQ:
	if z == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	eJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eJ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ + 1
bR:
	eK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eK {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eK + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	aw = m.Env.PyObject_VectorcallMethod(m, iQ, b+80, int32(-2147483645), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	if aw != 0 {
		goto bT
	}
	a9 = 0
	Y = a9
	Z = l
	aa = R
	ab = a9
	ac = 233
	ad = c
	ae = r
	af = h
	ag = I
	ah = a9
	ai = a9
	aj = a9
	goto e
aw:
	if 1073741823 < cL {
		l = b4
		b7 = b5
		a7 = b6
		goto G
	}
	ey = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ey
	if ey != 0 {
		l = b4
		b7 = b5
		a7 = b6
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = b4
	b7 = b5
	a7 = b6
	goto G
bM:
	ev = 232
	ew = 0
	b3 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if b3 != 0 {
		goto bU
	}
	cK = 0
	gP = q
	gQ = cK
	gR = ew
	gS = ev
	gT = I
	gU = cK
	gV = cK
	gW = Q
	goto ag
bN:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	eu = 0
	cL = et
	b4 = q
	b5 = eu
	b6 = eu
	goto aw
bU:
	iG = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	if ex == 0 {
		g4 = b3
		g5 = q
		g6 = ew
		g7 = ev
		g8 = Q
		goto ac
	}
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	cL = iH
	b4 = b3
	b5 = -1
	b6 = ex
	goto aw
k:
	eF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eF {
		goto ax
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eG
	if eG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	f = z
	d = r
	g = I
	goto ah
bO:
	eD = m.T0[a7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if eD != 0 {
		R = eD
		b8 = A
		goto bQ
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto k
	}
	iM = m.G37
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = Fn5599(m, eE, iN)
	a = m.M
	if iO != 0 {
		goto bV
	}
	a8 = 0
	Y = a8
	Z = l
	aa = z
	ab = a8
	ac = 232
	ad = c
	ae = r
	af = h
	ag = I
	ah = a8
	ai = a8
	aj = a8
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(cO))) = eC + 1
	cP = cO
	goto at
bP:
	if ez <= A {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l+16+A<<2)))
	eB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eB {
		cP = cN
		goto at
	}
	eC = eB
	cO = cN
	goto as
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bT:
	b9 = Fn5694(m, r, aw, 1)
	a = m.M
	if b9 == 0 {
		g4 = l
		g5 = aw
		g6 = R
		g7 = 233
		g8 = r
		goto ac
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eP {
		goto ay
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ
	if eQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	iR = m.G11
	if 1073741823 < eR {
		y = iR
		z = R
		r = b9
		A = b8
		goto H
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eS
	iS = m.G11
	if eS != 0 {
		y = iS
		z = R
		r = b9
		A = b8
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	iT = m.G11
	y = iT
	z = R
	r = b9
	A = b8
	goto H
bo:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto bW
	}
	iW = m.G15
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, eW, iX)
	a = m.M
	if iY == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eX = Fn5608(m, cQ)
	a = m.M
	if eX == 0 {
		goto ad
	}
	B = eX
	goto ai
bp:
	i2 = m.Env.PyObject_GetAttr(m, B, eY)
	a = m.M
	J = i2
	goto bq
br:
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto az
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e1
	if e1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	e2 = 236
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[45])))
	C = m.Env.PyObject_RichCompare(m, J, i4, int32(5))
	a = m.M
	if C == 0 {
		dd = J
		de = f
		df = e2
		dg = c
		dh = d
		di = h
		dj = g
		goto W
	}
	i5 = m.G11
	if C == i5 {
		goto aA
	}
	i6 = m.G12
	if C == i6 {
		goto aA
	}
	i7 = m.G5
	if C != i7 {
		goto bX
	}
aA:
	i8 = m.G11
	cR = base.B2i32(C == i8)
bY:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto aB
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e4
	if e4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	e5 = 0
	if e5 <= cR {
		goto bZ
	}
	bl = J
	bm = f
	bn = e5
	bo = e2
	bp = c
	bq = d
	br = h
	bs = g
	bt = 0
	goto h
bX:
	i9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cR = i9
	goto bY
bZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e6 {
		goto aC
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e7
	if e7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if cR == 0 {
		goto b0
	}
	jb = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[46])))
	if ca == 0 {
		goto b1
	}
	jc = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	cS = jc
b2:
	if cS != 0 {
		i = cS
		goto l
	}
	e9 = 0
	aW = 237
	aX = f
	aY = e9
	aZ = d
	a0 = g
	a1 = e9
	goto a
l:
	fg = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[31])))
	cT = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[47])))
	jm = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cT, jm)
	a = m.M
	if bd == 0 {
		goto b3
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fh {
		E = bd
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fh + 1
	E = bd
aD:
	jq = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[48])))
	jr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fl == 0 {
		goto b4
	}
	js = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, E, fk)
	a = m.M
	S = js
b5:
	if S == 0 {
		gY = E
		goto af
	}
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		goto aE
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fn
	if fn != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	cU = 242
	n = Fn5592(m, S, b+84, -2147483647)
	a = m.M
	if n == be {
		bl = S
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	fo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fo {
		goto aF
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fp
	if fp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ju = m.G10
	if cV != ju {
		goto b6
	}
	fq = *(*int32)(unsafe.Add(a, uint32(n)))
	if fq <= 1073741823 {
		goto b7
	}
	e = n
J:
	ft = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[31])))
	cX = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[47])))
	jI = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cX, jI)
	a = m.M
	if bf == 0 {
		goto b8
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fu {
		F = bf
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fu + 1
	F = bf
aG:
	jM = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[48])))
	jN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if fy == 0 {
		goto b9
	}
	jO = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, F, fx)
	a = m.M
	K = jO
ca:
	if K != 0 {
		goto cb
	}
	ay = e
	az = F
	aA = 242
	aB = 0
	goto c
b0:
	je = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[49])))
	if ca == 0 {
		goto cc
	}
	jf = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, fa)
	a = m.M
	D = jf
cd:
	if D != 0 {
		goto ce
	}
	fb = 0
	aW = 239
	aX = f
	aY = fb
	aZ = d
	a0 = g
	a1 = fb
	goto a
b1:
	jd = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	cS = jd
	goto b2
cc:
	jg = m.Env.PyObject_GetAttr(m, c, fa)
	a = m.M
	D = jg
	goto cd
ce:
	jh = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[50])))
	ji = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fd == 0 {
		goto cf
	}
	jj = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, D, fc)
	a = m.M
	bc = jj
cg:
	if bc != 0 {
		goto ch
	}
	dd = D
	de = f
	df = 239
	dg = c
	dh = d
	di = h
	dj = g
	goto W
cf:
	jk = m.Env.PyObject_GetAttr(m, D, fc)
	a = m.M
	bc = jk
	goto cg
ch:
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		i = bc
		goto l
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ff
	if ff != 0 {
		i = bc
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = bc
	goto l
b3:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto ci
	}
	jn = m.G15
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, fi, jo)
	a = m.M
	if jp == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	fj = Fn5608(m, cT)
	a = m.M
	if fj == 0 {
		goto ae
	}
	E = fj
	goto aD
b4:
	jt = m.Env.PyObject_GetAttr(m, E, fk)
	a = m.M
	S = jt
	goto b5
aH:
	if 1073741823 < cW {
		e = cc
		goto J
	}
	fs = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		e = cc
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = cc
	goto J
b6:
	jv = m.G26
	if cV != jv {
		goto cj
	}
	jw = m.G26
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+44))
	jy = m.T0[jx].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	cb = jy
aI:
	if cb == 0 {
		gY = n
		goto af
	}
	jG = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = cb
	cW = jG
	goto aH
b7:
	fr = fq + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fr
	cc = n
	cW = fr
	goto aH
cj:
	jz = m.G27
	if cV == jz {
		jA = m.G27
		jB = *(*int32)(unsafe.Add(a, uint32(jA)+44))
		jC = m.T0[jB].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		cb = jC
		goto aI
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[51])))
	jF = m.Env.PyObject_Format(m, n, jE)
	a = m.M
	cb = jF
	goto aI
b8:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto ck
	}
	jJ = m.G15
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, fv, jK)
	a = m.M
	if jL == 0 {
		bl = e
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	fw = Fn5608(m, cX)
	a = m.M
	if fw == 0 {
		bl = e
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	F = fw
	goto aG
b9:
	jP = m.Env.PyObject_GetAttr(m, F, fx)
	a = m.M
	K = jP
	goto ca
cb:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jR = m.G10
	if jQ != jR {
		goto cl
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		T = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
	T = c
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fD
	o = Fn5592(m, K, b+84, -2147483647)
	a = m.M
	if o != 0 {
		goto cm
	}
	aC = e
	aD = T
	N = K
	aE = fD
	aF = f
	aG = 242
	aH = g
	aI = i
	aJ = 0
	aK = d
	goto b
cl:
	fC = m.Env.PyObject_Str(m, c)
	a = m.M
	if fC != 0 {
		T = fC
		goto aK
	}
	cY = 0
	aC = e
	aD = cY
	N = K
	aE = cY
	aF = f
	aG = 242
	aH = g
	aI = i
	aJ = cY
	aK = d
	goto b
cm:
	fE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	fG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fG {
		goto aM
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fH
	if fH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aM:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jS = m.G10
	if cZ != jS {
		goto cn
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if fI <= 1073741823 {
		goto co
	}
	j = o
K:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fO = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[52])))
	cf = 242
	cg = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c1 = 2
	fP = j5 + j6 + c1
	fQ = 25
	fR = 31
	fS = 7
	fT = fN<<(uint(fQ)%32)>>(uint(fR)%32) + int32(uint32(fN)>>(uint(c1)%32))&fS | (fM<<(uint(fQ)%32)>>(uint(fR)%32) + int32(uint32(fM)>>(uint(c1)%32))&fS)
	fU = 4
	if fT < fU {
		goto cp
	}
	c2 = fU
cq:
	j7 = *(*int32)(unsafe.Add(a, uint32(fO+387712+c2<<2)))
	k = m.Env.PyUnicode_New(m, fP, j7)
	a = m.M
	if k == 0 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	U = c2 >> 1
	fV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if fV&32 == 0 {
		goto cr
	}
	if fV&64 != 0 {
		goto cs
	}
	fW = 28
ct:
	ch = k + fW
cu:
	ci = int32(base.Ui32(int32(2147483647)) >> (uint(U) % 32))
	if ci < fP {
		goto m
	}
	c3 = int32(1) << (uint(U) % 32)
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G == 0 {
		goto L
	}
	if ci < G {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c4&32 == 0 {
		goto cv
	}
	if c4&64 != 0 {
		goto cw
	}
	fX = 28
cx:
	fY = e + fX
cy:
	if int32(uint32(c4)>>2)&7 != c3 {
		goto cz
	}
	fZ = G << (uint(U) % 32)
	if fZ == 0 {
		goto L
	}
	base.MemoryCopy(m, ch, fY, fZ)
L:
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if bh == 0 {
		cj = G
		goto aN
	}
	if ci-bh < G {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if c6&32 == 0 {
		goto cA
	}
	if c6&64 != 0 {
		goto cB
	}
	f0 = 28
cC:
	f1 = bg + f0
cD:
	if int32(uint32(c6)>>2)&7 == c3 {
		goto cE
	}
	f2 = 0
	kc = m.Env.PyUnicode_CopyCharacters(m, k, G, bg, f2, bh)
	a = m.M
	if f2 <= kc {
		goto M
	}
N:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f8 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f9
	if f9 != 0 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ay = e
	az = j
	aA = cf
	aB = cg
	goto c
aO:
	if 1073741823 < c0 {
		j = ce
		goto K
	}
	fL = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fL
	if fL != 0 {
		j = ce
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = ce
	goto K
cn:
	jT = m.G26
	if cZ != jT {
		goto cF
	}
	jU = m.G26
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
	jW = m.T0[jV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	cd = jW
aP:
	if cd != 0 {
		goto cG
	}
	fK = 0
	aL = e
	aM = f
	aN = fK
	aO = 242
	aP = c
	aQ = d
	aR = h
	aS = g
	aT = i
	aU = fK
	aV = o
	goto r
co:
	fJ = fI + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	ce = o
	c0 = fJ
	goto aO
cF:
	jX = m.G27
	if cZ == jX {
		jY = m.G27
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
		j0 = m.T0[jZ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		cd = j0
		goto aP
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[51])))
	j3 = m.Env.PyObject_Format(m, o, j2)
	a = m.M
	cd = j3
	goto aP
cG:
	j4 = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = cd
	c0 = j4
	goto aO
cp:
	c2 = fT
	goto cq
cr:
	j8 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ch = j8
	goto cu
cs:
	fW = 20
	goto ct
n:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ga {
		goto aQ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gb
	if gb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aQ:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto aR
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gd
	if gd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	ge = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[31])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[53])))
	kj = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ki, c8, kj)
	a = m.M
	if bi == 0 {
		goto cH
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gf {
		H = bi
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gf + 1
	H = bi
aS:
	kn = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[54])))
	ko = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if gj == 0 {
		goto cI
	}
	kp = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, H, gi)
	a = m.M
	s = kp
cJ:
	if s != 0 {
		goto cK
	}
	gk = 0
	aL = H
	aM = f
	aN = k
	aO = 244
	aP = c
	aQ = d
	aR = h
	aS = g
	aT = i
	aU = gk
	aV = gk
	goto r
m:
	kf = m.G1
	kg = m.G23
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	m.Env.PyErr_SetString(m, kh, kf+39618)
	a = m.M
	goto N
cv:
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fY = j9
	goto cy
cw:
	fX = 20
	goto cx
cz:
	c5 = 0
	ka = m.Env.PyUnicode_CopyCharacters(m, k, c5, e, c5, G)
	a = m.M
	if ka < c5 {
		goto N
	}
	goto L
aN:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ck == 0 {
		goto n
	}
	if ci-ck < cj {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c7&32 == 0 {
		goto cL
	}
	if c7&64 != 0 {
		goto cM
	}
	f4 = 28
cN:
	f5 = j + f4
cO:
	if int32(uint32(c7)>>2)&7 == c3 {
		goto cP
	}
	f6 = 0
	ke = m.Env.PyUnicode_CopyCharacters(m, k, cj, j, f6, ck)
	a = m.M
	if ke < f6 {
		goto N
	}
	goto n
cA:
	kb = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	f1 = kb
	goto cD
cB:
	f0 = 20
	goto cC
M:
	cj = bh + G
	goto aN
cE:
	f3 = bh << (uint(U) % 32)
	if f3 == 0 {
		goto M
	}
	base.MemoryCopy(m, int32(int64(ch)+int64(G<<(uint(U)%32))), f1, f3)
	goto M
cL:
	kd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	f5 = kd
	goto cO
cM:
	f4 = 20
	goto cN
cP:
	f7 = ck << (uint(U) % 32)
	if f7 == 0 {
		goto n
	}
	base.MemoryCopy(m, int32(int64(ch)+int64(cj<<(uint(U)%32))), f5, f7)
	goto n
aT:
	gP = s
	gQ = k
	gR = f
	gS = 244
	gT = g
	gU = i
	gV = 0
	gW = d
	goto ag
aU:
	gO = 0
	aC = L
	aD = gO
	N = s
	aE = k
	aF = f
	aG = 244
	aH = g
	aI = i
	aJ = gO
	aK = d
	goto b
O:
	aW = 244
	aX = f
	aY = k
	aZ = d
	a0 = g
	a1 = i
	goto a
cH:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cQ
	}
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, gg, kl)
	a = m.M
	if km == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	gh = Fn5608(m, c8)
	a = m.M
	if gh == 0 {
		goto O
	}
	H = gh
	goto aS
cI:
	kq = m.Env.PyObject_GetAttr(m, H, gi)
	a = m.M
	s = kq
	goto cJ
cK:
	gl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gl {
		goto aV
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gm
	if gm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	gn = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[31])))
	c9 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[55])))
	ks = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kr, c9, ks)
	a = m.M
	if bj == 0 {
		goto cR
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gp {
		L = bj
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gp + 1
	L = bj
aW:
	gs = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[31])))
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[56])))
	kx = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kw, da, kx)
	a = m.M
	if bk == 0 {
		goto cS
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gt {
		V = bk
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gt + 1
	V = bk
aX:
	kB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kC = m.G28
	if kB == kC {
		goto cT
	}
	W = 0
	ax = s
	gA = -2147483648
	gB = b + 80 | 4
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	kD = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[57])))
	if X == 0 {
		goto cV
	}
	gC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gC {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gC + 1
cW:
	gD = m.Env.PyObject_Vectorcall(m, ax, gB, gA, X)
	a = m.M
	if W == 0 {
		goto P
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		goto P
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	gG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gG {
		goto aY
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gH
	if gH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	gI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aZ:
	gK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gK {
		goto a0
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	gM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gM {
		goto a1
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gN
	if gN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	if gD == 0 {
		goto O
	}
	bN = f
	bO = b
	bP = k
	bQ = c
	bR = d
	bS = h
	bT = g
	bU = i
	bV = gD
	goto v
cR:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cX
	}
	kt = m.G15
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, gq, ku)
	a = m.M
	if kv == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	gr = Fn5608(m, c9)
	a = m.M
	if gr == 0 {
		goto aT
	}
	L = gr
	goto aW
cS:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto cY
	}
	ky = m.G15
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, gu, kz)
	a = m.M
	if kA == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gv = Fn5608(m, da)
	a = m.M
	if gv == 0 {
		goto aU
	}
	V = gv
	goto aX
cT:
	db = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gw {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gw + 1
cZ:
	gx = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gx {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gx + 1
c0:
	gy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gy {
		goto a2
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gz
	if gz != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	W = dc
	ax = db
	gA = 1
	gB = b + 80
	goto cU
cV:
	aC = L
	aD = W
	N = ax
	aE = k
	aF = f
	aG = 244
	aH = g
	aI = i
	aJ = V
	aK = d
	goto b
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, gJ, b, gK, bE, bF, cW, bG, gL, gM, R, a6, gN, gO, gP, a7 int32
	var cX, t, cY, a8, gQ, bH, S, gR, cZ, bI, a9, gS, gT, gU, c0, c1 int32
	var c2, bJ, c3, gV, ak, B, C, c4, c5, gW, gX, h, c6, c7, bK, c8 int32
	var c9, da, db, dc, dd, ba, i, bL, de, gY, k, gZ, T, g0, q, g1 int32
	var g2, g3, aw, bM, bN, df, dg, bO, bP, dh, bQ, g4, bR, di, g5, dj int32
	var bS, dk, bT, bU, dl, dm, bV, dn, g6, p, bb, g7, g8, do, bW, dp int32
	var bX, g9, dq, ha, hb, U, bY, hc, bc, hd, he, hf, dr, al, ds, dt int32
	var hg, hh, bZ, b0, b1, du, dv, dw, b2, hi, hj, ax, ay, hk, dx, dy int32
	var bd, dz, hl, hm, dA, dB, dC, be, hn, dD, b3, V, bf, u, o, ho int32
	var hp, dE, hq, b4, dF, b5, dG, b6, dH, b7, dI, dJ, dK, hr, hs, ht int32
	var b8, dL, dM, dN, dO, dP, bg, dQ, hu, L, dR, hv, hw, l, dS, dT int32
	var W, az, dU, hx, N, dV, hy, hz, r, dW, dX, aA, hA, bh, dY, hB int32
	var aB, dZ, hC, hD, bi, bj, d0, hE, hF, d1, d2, d3, bk, d4, hG, d5 int32
	var b9, X, bl, v, aC, f, aD, O, aE, D, aF, hH, hI, d6, hJ, ca int32
	var d7, cb, d8, cc, d9, cd, ea, ce, eb, hK, hL, hM, ec, cf, ed, ee int32
	var d, cg, ef, eg, eh, ei, ej, ek, hN, hO, am, ch, el, em, en, hP int32
	var hQ, hR, hS, hT, hU, hV, hW, eo, ep, hX, an, n, eq, er, es, et int32
	var eu, ev, hY, hZ, h0, h1, c, ao, aG, h2, ew, h3, h4, ci, ex, h5 int32
	var cj, ey, ck, E, h6, h7, h8, h9, ia, bm, ez, eA, ib, eB, ic, bn int32
	var cl, eC, eD, eE, eF, eG, aH, eH, eI, cm, cn, co, id, ie, eJ, eK int32
	var ig, cp, eL, ih, cq, eM, cr, F, ii, ij, ik, il, im, bo, eN, eO int32
	var in, io, ip, iq, ir, eP, is, cs, ct, it, iu, iv, eQ, iw, ix, cu int32
	var cv, iy, iz, eR, iA, iB, iC, eS, iD, cw, bp, iE, eT, iF, eU, iG int32
	var iH, iI, iJ, G, iK, iL, iM, iN, iO, bq, eV, eW, cx, cy, P, iP int32
	var iQ, e, eX, eY, iR, eZ, e0, e1, cz, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, H, w, ap, br, fb, fc, fd, cA, aI, fe, iS, iT, ff, fg int32
	var fh, bs, iU, fi, cB, cC, bt, I, Y, aJ, s, iV, iW, fj, iX, cD int32
	var fk, cE, fl, cF, fm, bu, cG, fn, iY, iZ, i0, fo, fp, cH, fq, fr int32
	var i1, i2, cI, fs, ft, cJ, fu, j, fv, fw, fx, fy, fz, i3, i4, x int32
	var fA, fB, aq, i5, i6, i7, i8, fC, fD, fE, fF, fG, cK, i9, fH, aK int32
	var ja, fI, fJ, fK, jb, cL, fL, jc, jd, Q, ar, je, cM, jf, jg, fM int32
	var fN, jh, ji, jj, jk, jl, jm, J, K, cN, fO, fP, bv, bw, Z, aa int32
	var ab, aL, aM, aN, aO, fQ, cO, aP, g, fR, fS, jn, jo, jp, jq, fT int32
	var fU, fV, fW, jr, js, y, fX, fY, cP, jt, ju, jv, jw, fZ, cQ, f0 int32
	var f1, f2, jx, cR, f3, jy, jz, cS, bx, cT, f4, f5, f6, as, at, au int32
	var av, f7, by, f8, f9, ga, gb, aQ, gc, gd, ac, cU, aR, aS, aT, aU int32
	var aV, bz, ad, ae, z, af, ag, ah, A, ai, aj, bA, ge, gf, bB, gg int32
	var gh, bC, gi, gj, gk, gl, gm, gn, gp, aW, aX, aY, aZ, a0, a1, a2 int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, bD, gE int32
	var gF, gG, a3 int32
	var jA, jB, jC, gH, gI int64
	var jD, jE, jF, a4, a5 float64
	_, _, _ = gP, gU, jm
	cV = 0
	gJ = m.G0
	b = gJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	gK = m.G1
	jA = *(*int64)(unsafe.Add(a, uint32(gK)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jA
	if l3 == cV {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto e
	}
	if bE == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9 + 6728
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9 + 89434
	gS = m.G13
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a9+88888, b+16)
	a = m.M
e:
	gG = m.G1
	Fn7766(m, gG+6719, 416, gG+1722)
	a = m.M
	a3 = 0
l:
	m.G0 = b + 96
	return a3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c4 + 1
a1:
	c5 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	h = m.Env.PyObject_VectorcallMethod(m, gX, b+72, int32(-2147483646), int32(0))
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if h == bK {
		goto a2
	}
	if B == 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if ak == 0 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	dc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dc {
		goto u
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dd
	if dd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	ba = 0
	i = m.Env.PyList_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	if i != 0 {
		goto a3
	}
	ac = ba
f:
	cU = 0
	aR = cU
	aS = cU
	aT = ac
	aU = 436
	aV = cU
m:
	bz = 0
	ad = bz
	ae = aR
	z = aS
	af = aT
	ag = bz
	ah = aU
	A = aV
	ai = bz
	aj = bz
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA == 0 {
		goto v
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ge {
		goto v
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gf
	if gf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bB == 0 {
		goto w
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gg {
		goto w
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gh
	if gh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
w:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC == 0 {
		goto x
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gi {
		goto x
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gj
	if gj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if A == 0 {
		goto y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gk {
		goto y
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gl
	if gl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto z
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gn
	if gn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	gp = m.G1
	Fn7766(m, gp+6719, ah, gp+1722)
	a = m.M
	aW = ad
	aX = 0
	aY = ae
	aZ = af
	a0 = ag
	a1 = ai
	a2 = aj
a4:
	if h == 0 {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gq {
		goto A
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gr
	if gr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gs {
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gt
	if gt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gu {
		goto C
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gv
	if gv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto D
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if a2 == 0 {
		goto E
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gy {
		goto E
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gz
	if gz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gA {
		goto F
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gB
	if gB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aW == 0 {
		goto G
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gC {
		goto G
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gD
	if gD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bD == 0 {
		a3 = aX
		goto l
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gE {
		a3 = aX
		goto l
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gF
	if gF != 0 {
		a3 = aX
		goto l
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	a3 = aX
	goto l
a5:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c2 + 1
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c3 + 1
a7:
	gV = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	ak = S
	B = bJ
	C = gV
	goto aa
a8:
	if R == 0 {
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
H:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	a8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	bH = gQ
a9:
	S = *(*int32)(unsafe.Add(a, uint32(bH)))
	if S == 0 {
		goto ba
	}
	gR = m.G5
	if S != gR {
		goto a5
	}
ba:
	cZ = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if cZ != 0 {
		bH = cZ
		goto a9
	}
	bI = 0
	ak = bI
	B = bI
	C = bI
	goto aa
Y:
	if l2 != 1 {
		goto a0
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cX {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cX + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	t = a7
	goto H
Z:
	bG = 0
	gL = m.G1
	gM = Fn7840(m, l3, l1+l2<<2, b+72, bG, b+68, l2, bE, gL+6728, bG)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gM < bG {
		goto a8
	}
	if l2 != 0 {
		t = R
		goto H
	}
	if R != 0 {
		t = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 6728
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 89434
	gN = m.G13
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, a6+88888, b+48)
	a = m.M
	goto e
aZ:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cW + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	goto Z
I:
	f7 = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	by = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = ak
	if by == 0 {
		goto J
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f8 {
		goto J
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f9
	if f9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
J:
	if B == 0 {
		goto K
	}
	ga = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ga {
		goto K
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gb
	if gb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	aQ = 0
	if C == aQ {
		aR = aQ
		aS = as
		aT = at
		aU = au
		aV = av
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gc {
		aR = aQ
		aS = as
		aT = at
		aU = au
		aV = av
		goto m
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gd
	if gd != 0 {
		aR = aQ
		aS = as
		aT = at
		aU = au
		aV = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aR = aQ
	aS = as
	aT = at
	aU = au
	aV = av
	goto m
ac:
	f6 = 0
	as = f6
	at = f6
	au = bY
	av = U
	goto I
a3:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hl = m.G20
	if dz == hl {
		goto bd
	}
	hm = m.G21
	if dz != hm {
		goto be
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	dA = 0
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		b3 = dA
		V = h
		bf = dA
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dB + 1
	dC = 0
	b3 = dC
	V = h
	bf = dC
ad:
	u = b3
	o = 0
n:
	if bf != 0 {
		goto bf
	}
	ho = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hp = m.G20
	dE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ho != hp {
		goto bg
	}
	if dE <= u {
		goto ae
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(hq+u<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dF < 1073741824 {
		b6 = b4
		dH = dF
		goto af
	}
	b7 = b4
ag:
	aP = u + 1
	g = b7
bh:
	if o == 0 {
		goto L
	}
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto L
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	jn = m.G11
	if g == jn {
		goto ah
	}
	jo = m.G12
	if g == jo {
		goto ah
	}
	jp = m.G5
	if g != jp {
		goto bi
	}
ah:
	jq = m.G11
	fU = base.B2i32(g == jq)
bj:
	if fU == 0 {
		u = aP
		o = g
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fV + 1
bk:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fW
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	y = m.Env.PyObject_VectorcallMethod(m, js, b+72, int32(-2147483647), fW)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		goto ai
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	cP = 0
	if y == cP {
		cS = cP
		goto M
	}
	jt = m.G11
	if y == jt {
		goto aj
	}
	ju = m.G12
	if y == ju {
		goto aj
	}
	jv = m.G5
	if y != jv {
		goto bl
	}
aj:
	jw = m.G11
	f0 = base.B2i32(y == jw)
bm:
	f1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f2
	if f2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	if f0 != 0 {
		u = aP
		o = g
		goto n
	}
	jx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jx <= cR {
		goto bn
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f3 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cR + 1
	jy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(jy+cR<<2))) = g
	u = aP
	o = g
	goto n
a2:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	de = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	if de == bL {
		k = bL
		goto bp
	}
	gY = *(*int32)(unsafe.Add(a, uint32(de)+4))
	k = gY
bp:
	gZ = m.G4
	T = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = m.G13
	if k == T {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(g0)))
	if k == q {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+84))
	if -1 < g2 {
		goto al
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if g3&64 == 0 {
		goto al
	}
	if T == 0 {
		goto bq
	}
	aw = 1
	if k == T {
		p = aw
		goto c
	}
	if k == q {
		p = aw
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bM != 0 {
		goto br
	}
	bN = k
bs:
	if bN == 0 {
		goto bt
	}
	df = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if df != T {
		bN = df
		goto bs
	}
	p = aw
c:
	bb = p
N:
	do = bb
bu:
	if do != 0 {
		goto o
	}
	b0 = 0
	b1 = 430
am:
	du = 0
	as = b0
	at = du
	au = b1
	av = du
	goto I
bv:
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dv {
		goto an
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dw
	if dw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	hi = m.G13
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	ax = Fn7762(m, hj, b+76, -2147483647)
	a = m.M
	if ax == b2 {
		bd = b2
		goto O
	}
	ay = 0
	hk = m.G5
	Fn7797(m, ax, ay, ay, hk)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		bd = ay
		goto O
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		bd = ay
		goto O
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bd = ay
O:
	as = bd
	at = bZ
	au = 433
	av = 0
	goto I
o:
	bW = m.G1
	Fn7766(m, bW+6719, 430, bW+1722)
	a = m.M
	Fn7869(m, a8, b+92, b+88, b+84)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[62])))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dq == 0 {
		goto bw
	}
	ha = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, bX, dp)
	a = m.M
	U = ha
bx:
	bY = 432
	if U != 0 {
		goto by
	}
	b0 = 0
	b1 = bY
	goto am
al:
	g7 = m.Env.PyErr_GivenExceptionMatches(m, k, T)
	a = m.M
	if g7 != 0 {
		goto o
	}
	g8 = m.Env.PyErr_GivenExceptionMatches(m, k, q)
	a = m.M
	do = g8
	goto bu
bq:
	dj = 1
	if k == q {
		p = dj
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bS == 0 {
		goto bz
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if 1 <= dk {
		goto bA
	}
	bb = 0
	goto N
bt:
	g4 = m.G18
	if T == g4 {
		p = aw
		goto c
	}
	bR = k
bB:
	if bR == 0 {
		goto bC
	}
	di = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if di != q {
		bR = di
		goto bB
	}
	p = aw
	goto c
br:
	dg = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if !(1 <= dg) {
		bb = 0
		goto N
	}
	bO = bM + 16
	bP = dg + -1
bD:
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = base.B2i32(dh == T) | base.B2i32(dh == q)
	if bQ != 0 {
		p = bQ
		goto c
	}
	if bP != 0 {
		bO = bO + 4
		bP = bP + -1
		goto bD
	}
	p = bQ
	goto c
bC:
	g5 = m.G18
	bb = base.B2i32(q == g5)
	goto N
bz:
	bV = k
bE:
	if bV == 0 {
		goto bF
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if dn != q {
		bV = dn
		goto bE
	}
	p = dj
	goto c
bA:
	bT = bS + 16
	bU = dk + -1
bG:
	dl = *(*int32)(unsafe.Add(a, uint32(bT)))
	dm = base.B2i32(dl == q)
	if dl == q {
		p = dm
		goto c
	}
	if bU != 0 {
		bT = bT + 4
		bU = bU + -1
		goto bG
	}
	p = dm
	goto c
bF:
	g6 = m.G18
	p = base.B2i32(q == g6)
	goto c
bw:
	hb = m.Env.PyObject_GetAttr(m, bX, dp)
	a = m.M
	U = hb
	goto bx
by:
	hc = m.G1
	bc = m.Env.PyObject_Repr(m, U)
	a = m.M
	if bc == 0 {
		goto ac
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[63])))
	he = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hf = m.G10
	if he == hf {
		al = bc
		goto bH
	}
	dr = Fn7904(m, bc, hd)
	a = m.M
	if dr == 0 {
		goto ac
	}
	al = dr
bH:
	ds = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ds {
		goto ao
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dt
	if dt != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[64])))
	bZ = m.Env.PyUnicode_Concat(m, hh, al)
	a = m.M
	if bZ != 0 {
		goto bv
	}
	b0 = al
	b1 = bY
	goto am
be:
	be = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if be == 0 {
		ac = ba
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hn)+112))
	if dD == 0 {
		ac = ba
		goto f
	}
	b3 = -1
	V = be
	bf = dD
	goto ad
ap:
	cT = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f4 {
		ac = cT
		goto f
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f5
	if f5 != 0 {
		ac = cT
		goto f
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	ac = cT
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	bx = g
	goto ap
aq:
	cS = cP
	goto M
ar:
	if cQ != 0 {
		bx = cQ
		goto ap
	}
	ac = 0
	goto f
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
as:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
	if o == dN {
		goto Q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto Q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	dQ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hu
	L = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if L == bg {
		goto bI
	}
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dR + 1
bJ:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[67])))
	l = m.Env.PyObject_Vectorcall(m, hw, b+76, int32(-2147483647), L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	dS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if l != 0 {
		goto bK
	}
bI:
	W = 0
	ad = W
	ae = W
	z = W
	af = W
	ag = i
	ah = 437
	A = W
	ai = W
	aj = W
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto P
bf:
	dI = m.T0[bf].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if dI != 0 {
		aP = u
		g = dI
		goto bh
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dJ
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == dJ {
		goto P
	}
	hr = m.G37
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = Fn7786(m, dK, hs)
	a = m.M
	if ht != 0 {
		goto bL
	}
	cQ = o
	goto ar
af:
	*(*int32)(unsafe.Add(a, uint32(b6))) = dH + 1
	b7 = b6
	goto ag
bg:
	if dE <= u {
		goto ae
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V+16+u<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dG {
		b7 = b5
		goto ag
	}
	b6 = b5
	dH = dG
	goto af
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
bK:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	dU = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hx
	N = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	if N == az {
		goto bM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dV + 1
bN:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[68])))
	r = m.Env.PyObject_Vectorcall(m, hz, b+76, int32(-2147483647), N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto au
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if r != 0 {
		goto bO
	}
bM:
	aA = 0
	ad = aA
	ae = aA
	z = aA
	af = az
	ag = i
	ah = 438
	A = aA
	ai = l
	aj = aA
	goto g
bO:
	hA = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[69])))
	dY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dY <= 1073741823 {
		goto bP
	}
	bi = bh
	bj = bh
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hE = m.G20
	if d0 == hE {
		goto bQ
	}
	hF = m.G21
	if d0 != hF {
		goto bR
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		b9 = d1
		X = l
		bl = d1
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d2 + 1
	d3 = 0
	b9 = d3
	X = l
	bl = d3
aw:
	aC = 0
	aD = bi
	aE = b9
	aF = bj
	v = aC
	f = aD
	O = aE
	D = aF
ax:
	if bl != 0 {
		goto bS
	}
	hH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hI = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if hH != hI {
		goto bT
	}
	if d6 <= O {
		goto ay
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(hJ+O<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if d7 < 1073741824 {
		cc = ca
		d9 = d7
		goto az
	}
	cd = ca
aA:
	d = cd
	cg = O + 1
bU:
	if v == 0 {
		goto R
	}
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eh + 1
bV:
	ei = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ek = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hN = m.G26
	hO = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[70])))
	if ek != hN {
		goto bW
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ch&1 == 0 {
		goto bX
	}
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < el {
		n = am
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = el + 1
	n = am
aC:
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	es = *(*int32)(unsafe.Add(a, uint32(r)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+52))
	eu = *(*int32)(unsafe.Add(a, uint32(es)+56))
	if eu == 0 {
		goto aE
	}
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ev == 0 {
		goto aE
	}
	hY = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	c = hY
aF:
	ao = 441
	if c != 0 {
		goto bY
	}
	Z = 0
	aa = n
	ab = ao
h:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	aL = d
	aM = f
	aN = 0
	aO = ab
p:
	fQ = 0
	ad = aL
	ae = aM
	z = fQ
	af = aN
	ag = i
	ah = aO
	A = fQ
	ai = l
	aj = r
	goto g
bP:
	*(*int32)(unsafe.Add(a, uint32(bh))) = dY + 1
	hB = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[69])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if !(dZ <= 1073741823) {
		bi = aB
		bj = aB
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ + 1
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[69])))
	bi = hD
	bj = aB
	goto av
aG:
	cO = 0
	ad = cO
	ae = bj
	z = cO
	af = d4
	ag = i
	ah = 440
	A = cO
	ai = l
	aj = r
	goto g
bR:
	bk = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	d4 = 0
	if bk == d4 {
		goto aG
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hG)+112))
	if d5 == 0 {
		goto aG
	}
	b9 = -1
	X = bk
	bl = d5
	goto aw
q:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	fb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	fd = 0
	cA = m.Env.PyList_New(m, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA
	aI = 444
	if cA == fd {
		aL = H
		aM = w
		aN = br
		aO = aI
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iS = m.G20
	if fe == iS {
		goto bZ
	}
	iT = m.G21
	if fe != iT {
		goto b0
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	ff = 0
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fg {
		cB = h
		cC = ff
		bt = ff
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fg + 1
	fh = 0
	cB = h
	cC = fh
	bt = fh
aI:
	I = cB
	Y = cC
	aJ = cA
	s = 0
b1:
	if bt != 0 {
		goto b2
	}
	iV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iW = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if iV != iW {
		goto b3
	}
	if fj <= Y {
		goto r
	}
	iX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(iX+Y<<2)))
	fk = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fk < 1073741824 {
		cF = cD
		fm = fk
		goto aJ
	}
	bu = cD
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	j = bu
	fv = Y + 1
b4:
	if s == 0 {
		goto S
	}
	fw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fw {
		goto S
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fx
	if fx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fy {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fy + 1
b5:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fz
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	x = m.Env.PyObject_VectorcallMethod(m, i4, b+72, int32(-2147483647), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	aq = 0
	if x == aq {
		J = j
		K = aq
		goto i
	}
	i5 = m.G11
	if x == i5 {
		goto aM
	}
	i6 = m.G12
	if x == i6 {
		goto aM
	}
	i7 = m.G5
	if x != i7 {
		goto b6
	}
aM:
	i8 = m.G11
	fD = base.B2i32(x == i8)
b7:
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto aN
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	if fD != 0 {
		goto b8
	}
	fG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fG)+56))
	if cK == 0 {
		goto aO
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if i9 == 0 {
		goto aO
	}
	fH = m.G5
	aK = m.Env.PySlice_New(m, w, fH, fH)
	a = m.M
	if aK == 0 {
		J = j
		K = aq
		goto i
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	fI = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, j, aK)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aP:
	if fI != 0 {
		Q = fI
		goto T
	}
	J = j
	K = aq
i:
	cN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		bv = cN
		bw = K
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		bv = cN
		bw = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bv = cN
	bw = K
U:
	ad = H
	ae = w
	z = 0
	af = bv
	ag = i
	ah = aI
	A = bw
	ai = l
	aj = r
	goto g
aQ:
	H = e8
	w = fa
	ap = e9
	goto q
aR:
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	e8 = e4
	e9 = e5
	fa = e7
	goto aQ
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < e2 {
		H = d
		w = f
		ap = n
		goto q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = e3
	if e3 != 0 {
		H = d
		w = f
		ap = n
		goto q
	}
	e4 = d
	e5 = n
	e6 = cz
	e7 = f
	goto aR
V:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ed = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ed <= 1073741823 {
		goto ca
	}
	e8 = v
	e9 = f
	fa = D
	goto aQ
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto V
bS:
	ea = m.T0[bl].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if ea != 0 {
		d = ea
		cg = O
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == ce {
		goto V
	}
	hK = m.G37
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = Fn7786(m, eb, hL)
	a = m.M
	if hM != 0 {
		goto cb
	}
	ec = 0
	ad = v
	ae = D
	z = ec
	af = ce
	ag = i
	ah = 440
	A = ec
	ai = l
	aj = r
	goto g
az:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d9 + 1
	cd = cc
	goto aA
bT:
	if d6 <= O {
		goto ay
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X+16+O<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < d8 {
		cd = cb
		goto aA
	}
	cc = cb
	d9 = d8
	goto az
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
ca:
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ee
	if ee != 0 {
		H = v
		w = D
		ap = f
		goto q
	}
	e4 = v
	e5 = f
	e6 = cf
	e7 = D
	goto aR
k:
	if an != 0 {
		n = an
		goto aC
	}
	Z = 0
	aa = f
	ab = 440
	goto h
cc:
	eo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if em != 0 {
		goto cd
	}
	ep = eo
ce:
	hX = m.Env.PyLong_FromLong(m, ep+1)
	a = m.M
	an = hX
	goto k
bW:
	hU = m.G27
	if ek != hU {
		goto cf
	}
	jD = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hV = m.Env.PyFloat_FromDouble(m, base.F64_add(jD, float64(1)))
	a = m.M
	an = hV
	goto k
bX:
	em = ch & 2
	en = int32(uint32(ch) >> 3)
	if en == 1 {
		goto cc
	}
	if en != 2 {
		goto cg
	}
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	jC = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	gH = jB<<30 | jC
	if em != 0 {
		goto ch
	}
	gI = gH
ci:
	hP = m.Env.PyLong_FromLongLong(m, gI+1)
	a = m.M
	an = hP
	goto k
cg:
	hQ = m.G26
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+48))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	an = hT
	goto k
ch:
	gI = 0 - gH
	goto ci
cf:
	hW = m.Env.PyNumber_Add(m, f, am)
	a = m.M
	an = hW
	goto k
cd:
	ep = 0 - eo
	goto ce
aE:
	if et == 0 {
		goto cj
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(et)+12))
	if hZ != 0 {
		h0 = Fn7850(m, r, f)
		a = m.M
		c = h0
		goto aF
	}
cj:
	h1 = Fn7851(m, r, f)
	a = m.M
	c = h1
	goto aF
bY:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = m.G27
	if aG != h2 {
		goto ck
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h3 = m.G27
	if ew != h3 {
		goto cl
	}
	jE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(jE, jF) != 0 {
		goto b
	}
	e = 1
a:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aS
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	if e != 0 {
		goto cm
	}
	iR = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[71])))
	if d == eZ {
		aC = d
		aD = n
		aE = cg
		aF = f
		v = aC
		f = aD
		O = aE
		D = aF
		goto ax
	}
	e0 = 0
	e1 = m.Env.PyUnicode_Contains(m, eZ, d)
	a = m.M
	if e1 < e0 {
		Z = e0
		aa = n
		ab = ao
		goto h
	}
	if e1 != 0 {
		aC = d
		aD = n
		aE = cg
		aF = f
		v = aC
		f = aD
		O = aE
		D = aF
		goto ax
	}
cm:
	goto b9
cn:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.B2i32(iP-iQ != 0)
	goto a
d:
	if P < 0 {
		Z = c
		aa = n
		ab = ao
		goto h
	}
	e = P
	goto a
W:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	P = cy
	goto d
j:
	G = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if G == 0 {
		Z = c
		aa = n
		ab = ao
		goto h
	}
	iK = m.G11
	if G == iK {
		goto aT
	}
	iL = m.G12
	if G == iL {
		goto aT
	}
	iM = m.G5
	if G != iM {
		goto co
	}
aT:
	iN = m.G11
	bq = base.B2i32(G == iN)
cp:
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eV {
		P = bq
		goto d
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eW
	if eW != 0 {
		P = bq
		goto d
	}
	cx = G
	cy = bq
	goto W
cq:
	iI = m.G32
	if eS != iI {
		goto j
	}
	iJ = Fn7905(m, d, c)
	a = m.M
	e = iJ
	goto a
b:
	e = 0
	goto a
ck:
	ib = m.G26
	if aG != ib {
		goto cr
	}
	if d == c {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = m.G26
	if eB != ic {
		goto cs
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn != cl {
		goto ct
	}
	aH = int32(uint32(bn) >> 3)
cu:
	if aH != 0 {
		goto cv
	}
	e = 0
	goto a
cl:
	h4 = m.G26
	if ew != h4 {
		goto j
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ci) {
		goto cw
	}
	ex = 1
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(a4, base.F64_convert_i32_s(h5*(ex-ci&3))) != 0 {
		goto b
	}
	e = ex
	goto a
cw:
	cj = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a4)<<1) {
		e = cj
		goto a
	}
	ey = ci & 3
	if base.F64_ge(a4, float64(0)) == 0 {
		goto cx
	}
	ck = 1
	if uint32(ck) < uint32(ey) {
		e = ck
		goto a
	}
	if base.F64_lt(a4, float64(1.073741824e+09)) != 0 {
		e = ck
		goto a
	}
cy:
	E = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if E == 0 {
		Z = c
		aa = n
		ab = ao
		goto h
	}
	h6 = m.G11
	if E == h6 {
		goto aU
	}
	h7 = m.G12
	if E == h7 {
		goto aU
	}
	h8 = m.G5
	if E != h8 {
		goto cz
	}
aU:
	h9 = m.G11
	bm = base.B2i32(E == h9)
cA:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		P = bm
		goto d
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA == 0 {
		cx = E
		cy = bm
		goto W
	}
	P = bm
	goto d
cx:
	if ey == 0 {
		e = cj
		goto a
	}
	if base.F64_gt(a4, float64(-1.073741824e+09)) != 0 {
		e = cj
		goto a
	}
	goto cy
cz:
	ia = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bm = ia
	goto cA
cr:
	in = m.G10
	if aG != in {
		goto cB
	}
	if d == c {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = m.G10
	if io != ip {
		goto j
	}
	iq = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(iq == 0)
	goto a
cs:
	ig = m.G27
	if eB != ig {
		goto j
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cp) {
		goto cC
	}
	eL = 1
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(a5, base.F64_convert_i32_s(ih*(eL-cp&3))) != 0 {
		goto b
	}
	e = eL
	goto a
ct:
	eC = 3
	eD = bn & eC
	if eD != cl&eC {
		e = 1
		goto a
	}
	eE = 1
	eF = 3
	eG = int32(uint32(bn) >> (uint(eF) % 32))
	if base.B2i32(eG-int32(uint32(cl)>>(uint(eF)%32)) != 0)&base.B2i32(eD != eE) != 0 {
		e = eE
		goto a
	}
	aH = eG
	goto cu
cv:
	if aH == 1 {
		goto cn
	}
	eH = aH << 2
	eI = 8
	cm = aH
	cn = d + eH + eI
	co = c + eH + eI
cD:
	id = *(*int32)(unsafe.Add(a, uint32(cn)))
	ie = *(*int32)(unsafe.Add(a, uint32(co)))
	eJ = id - ie
	if uint32(cm) < 2 {
		goto cE
	}
	eK = -4
	if eJ == 0 {
		cm = cm + -1
		cn = cn + eK
		co = co + eK
		goto cD
	}
cE:
	e = base.B2i32(eJ != 0)
	goto a
cC:
	cq = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a5)<<1) {
		e = cq
		goto a
	}
	eM = cp & 3
	if base.F64_ge(a5, float64(0)) == 0 {
		goto cF
	}
	cr = 1
	if uint32(cr) < uint32(eM) {
		e = cr
		goto a
	}
	if base.F64_lt(a5, float64(1.073741824e+09)) != 0 {
		e = cr
		goto a
	}
cG:
	F = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if F == 0 {
		Z = c
		aa = n
		ab = ao
		goto h
	}
	ii = m.G11
	if F == ii {
		goto aV
	}
	ij = m.G12
	if F == ij {
		goto aV
	}
	ik = m.G5
	if F != ik {
		goto cH
	}
aV:
	il = m.G11
	bo = base.B2i32(F == il)
cI:
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		P = bo
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO == 0 {
		cx = F
		cy = bo
		goto W
	}
	P = bo
	goto d
cF:
	if eM == 0 {
		e = cq
		goto a
	}
	if base.F64_gt(a5, float64(-1.073741824e+09)) != 0 {
		e = cq
		goto a
	}
	goto cG
cH:
	im = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bo = im
	goto cI
cB:
	ir = m.G32
	if aG != ir {
		goto cJ
	}
	if d == c {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = m.G32
	if eP != is {
		goto cK
	}
	cs = 1
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	it = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct != it {
		e = cs
		goto a
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if iu != iv {
		e = cs
		goto a
	}
	if ct == 1 {
		goto b
	}
	eQ = 16
	iw = m.Env.Memcmp(m, d+eQ, c+eQ, ct)
	a = m.M
	if iw == 0 {
		goto b
	}
	e = cs
	goto a
cJ:
	iC = m.G41
	if aG != iC {
		goto j
	}
	if d == c {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = m.G41
	if eS != iD {
		goto cq
	}
	cw = 1
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp != iE {
		e = cw
		goto a
	}
	if bp == 0 {
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if iF != iG {
		e = cw
		goto a
	}
	if bp == 1 {
		goto b
	}
	iH = m.Env.Memcmp(m, eT, eU, bp)
	a = m.M
	if iH != 0 {
		e = cw
		goto a
	}
	goto b
cK:
	ix = m.G41
	if eP != ix {
		goto j
	}
	cu = 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv != iy {
		e = cu
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if iz != iA {
		e = cu
		goto a
	}
	if cv == 1 {
		goto b
	}
	iB = m.Env.Memcmp(m, d+16, eR, cv)
	a = m.M
	if iB == 0 {
		goto b
	}
	e = cu
	goto a
co:
	iO = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bq = iO
	goto cp
b0:
	bs = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	if bs == 0 {
		aL = H
		aM = w
		aN = br
		aO = aI
		goto p
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(iU)+112))
	if fi == 0 {
		aL = H
		aM = w
		aN = br
		aO = aI
		goto p
	}
	cB = bs
	cC = -1
	bt = fi
	goto aI
cL:
	ji = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ji
	jj = m.G1
	jk = m.G13
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, jj+52105, b)
	a = m.M
	J = j
	K = aq
	goto i
cM:
	fu = 0
	if s != 0 {
		J = s
		K = fu
		goto i
	}
	bv = 0
	bw = fu
	goto U
r:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto aW
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aW:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if s == cH {
		goto X
	}
	fq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fq {
		goto X
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fr
	if fr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[59])))
	cI = m.Env.PyUnicode_Join(m, i2, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cI
	if cI == 0 {
		aL = H
		aM = w
		aN = cH
		aO = aI
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fs {
		goto aX
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ft
	if ft != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	aW = H
	aX = cI
	aY = w
	aZ = cJ
	a0 = i
	a1 = l
	a2 = r
	goto a4
b2:
	cG = m.T0[bt].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	if cG != 0 {
		j = cG
		fv = Y
		goto b4
	}
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto r
	}
	iY = m.G37
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = Fn7786(m, fn, iZ)
	a = m.M
	if i0 == 0 {
		goto cM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
aJ:
	*(*int32)(unsafe.Add(a, uint32(cF))) = fm + 1
	bu = cF
	goto aK
b3:
	if fj <= Y {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(I+Y<<2+16)))
	fl = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fl {
		bu = cE
		goto aK
	}
	cF = cE
	fm = fl
	goto aJ
b6:
	fC = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto b7
	}
	J = j
	K = x
	goto i
aO:
	goto cL
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	je = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if je <= cM {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cM + 1
	jf = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(jf+cM<<2))) = Q
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = jh
	Y = fv
	aJ = ar
	s = j
	goto b1
b8:
	jb = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[65])))
	fL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fL {
		Q = cL
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fL + 1
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[65])))
	Q = jd
	goto T
cN:
	jg = m.Env.PyList_Append(m, ar, Q)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fM {
		goto aY
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fN
	if fN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aY:
	if jg != 0 {
		J = j
		K = aq
		goto i
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cQ = g
	goto ar
bi:
	fT = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fT < 0 {
		goto cP
	}
	fU = fT
	goto bj
bl:
	fZ = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= fZ {
		f0 = fZ
		goto bm
	}
	cS = y
	goto M
bn:
	jz = m.Env.PyList_Append(m, i, g)
	a = m.M
	if jz == 0 {
		u = aP
		o = g
		goto n
	}
	goto aq
	goto aq
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, gO, b, gP, bA, bB, cg, gQ, gR, V, a8, gS, gT, gU, a9, ch int32
	var l, bC, G, gV, bD, W, gW, ci, bE, ba, gX, gY, gZ, cj, ck, cl int32
	var bF, cm, g0, H, n, f, cn, g1, bG, g2, aw, co, cp, g3, g4, g5 int32
	var cq, w, g6, g7, bH, bI, cr, cs, ct, cu, cv, ax, ai, cw, c, cx int32
	var cy, cz, cA, g8, g9, ha, hb, cB, cC, cD, cE, hc, bJ, hd, ay, cF int32
	var cG, he, hf, hg, cH, x, cI, cJ, cK, cL, hh, hi, hj, hk, r, cM int32
	var cN, hl, cO, cP, hm, hn, ho, cQ, hp, cR, bb, cS, cT, cU, hq, bK int32
	var hr, az, cV, cW, hs, ht, hu, cX, y, cY, cZ, c0, c1, hv, hw, hx int32
	var hy, s, c2, c3, hz, c4, c5, hA, hB, hC, c6, hD, c7, bc, c8, c9 int32
	var da, hE, bL, hF, aA, db, dc, hG, hH, hI, dd, z, de, df, dg, dh int32
	var hJ, hK, hL, hM, t, di, dj, hN, dk, dl, hO, hP, hQ, dm, hR, dn int32
	var bd, do, dp, be, hS, dq, dr, hT, bM, hU, aB, ds, dt, hV, hW, hX int32
	var du, A, dv, dw, dx, dy, hY, hZ, h0, h1, u, dz, dA, dB, dC, h2 int32
	var bN, h3, aC, dD, dE, h4, h5, h6, dF, B, dG, dH, dI, dJ, h7, h8 int32
	var h9, ia, I, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, ib, bO int32
	var ic, aD, dV, dW, id, ie, ig, dX, C, ih, ii, bP, bQ, dY, dZ, d0 int32
	var d1, aE, aj, d2, d3, aF, d4, d5, d6, d7, d8, bR, ij, ik, aG, d9 int32
	var ea, il, im, bf, eb, ec, ed, ee, ef, eg, eh, ei, in, bS, io, aH int32
	var ej, ek, ip, iq, ir, el, D, em, en, eo, ep, is, it, iu, iv, e int32
	var bg, bh, eq, er, es, iw, bT, ix, aI, et, eu, iy, iz, iA, ev, d int32
	var aJ, iB, ew, iC, iD, iE, iF, ex, ey, iG, aK, bU, ez, bV, eA, eB int32
	var eC, eD, aL, eE, bW, bX, bY, iH, iI, bZ, eF, iJ, iK, iL, iM, iN int32
	var eG, iO, iP, eH, iQ, iR, iS, iT, iU, eI, iV, iW, iX, iY, E, iZ int32
	var i0, i1, i2, i3, bi, eJ, eK, ak, eL, i4, i5, aM, eM, bj, q, eN int32
	var eO, eP, eQ, eR, eS, i6, b0, i7, aN, eT, eU, i8, i9, ja, eV, al int32
	var jb, jc, o, eW, eX, eY, eZ, b1, e0, e1, X, jd, je, am, e2, e3 int32
	var e4, e5, e6, e7, jf, jg, J, jh, e8, ji, e9, jj, jk, v, fa, fb int32
	var jl, jm, aO, fc, jn, jo, b2, b3, fd, fe, ff, fg, b4, aP, fh, fi int32
	var F, fj, fk, fl, fm, jp, jq, an, Y, fn, fo, fp, fq, jr, js, ao int32
	var fr, fs, ft, fu, fv, jt, fw, bk, aQ, bl, bm, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, b5, b6, fG, fH, fI, fJ, fK, ju, bn, bo, fL, bp int32
	var fM, fN, fO, fP, jv, fQ, jw, fR, jx, jy, b7, b8, b9, fS, fT, ap int32
	var aq, ar, as, fU, aR, at, aS, aT, aU, aV, fV, fW, Z, aa, ab, ac int32
	var ad, fX, fY, aW, aX, aY, aZ, K, L, N, O, fZ, f0, f1, f2, au int32
	var av, f3, f4, f5, f6, f7, f8, ca, h, i, j, k, g, p, a0, jz int32
	var ae, P, jA, f9, jB, jC, jD, jE, jF, cb, ga, cc, gb, jG, gc, cd int32
	var gd, jH, jI, ce, jJ, bq, ge, br, gf, gg, gh, bs, gi, gj, gk, gl int32
	var gm, gn, gp, bt, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var Q, R, S, T, gC, gD, gE, a1, a2, a3, a4, a5, bu, bv, bw, bx int32
	var by, gF, gG, af, U, ag, ah, gH, gI, gJ, gK, bz, gL, gM, gN, a6 int32
	var a7 int32
	var jK int64
	var jL, jM, jN, jO, jP float64
	_, _ = gU, gZ
	cf = 0
	gO = m.G0
	b = gO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	gP = m.G1
	jK = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jK
	if l3 == cf {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto c
	}
	if bA == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 50730
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba + 89434
	gX = m.G13
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ba+88888, b)
	a = m.M
c:
	gN = m.G1
	Fn9467(m, gN+50722, 235, gN+2593)
	a = m.M
	a6 = 0
	a7 = b
k:
	m.G0 = a7 + 80
	return a6
T:
	cn = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[73])))
	bG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[74])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bG, g2)
	a = m.M
	if aw == 0 {
		goto bj
	}
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		w = aw
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = co + 1
	w = aw
U:
	g6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g7 = m.G28
	if g6 == g7 {
		goto bk
	}
	cv = -2147483647
	ax = w
	ai = 0
	cw = bC
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c = Fn9476(m, ax, cw, cv)
	a = m.M
	if ai == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	if c == 0 {
		goto r
	}
	g8 = m.G11
	if c == g8 {
		goto W
	}
	g9 = m.G12
	if c == g9 {
		goto W
	}
	ha = m.G5
	if c != ha {
		goto bm
	}
W:
	hb = m.G11
	cD = base.B2i32(c == hb)
bn:
	if cD == 0 {
		goto s
	}
	cE = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[73])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[75])))
	hd = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bJ, hd)
	a = m.M
	if ay == 0 {
		goto bo
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cF {
		x = ay
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cF + 1
	x = ay
X:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	if cK == 0 {
		goto Y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto Y
	}
	hh = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	r = hh
Z:
	if r == 0 {
		fS = x
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	hl = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[76])))
	if r != cO {
		goto bp
	}
	bb = 1
t:
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto ac
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	if bb == 0 {
		goto u
	}
	cU = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[73])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[77])))
	hr = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hq, bK, hr)
	a = m.M
	if az == 0 {
		goto bq
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		y = az
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cV + 1
	y = az
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	if c0 == 0 {
		goto ae
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1 == 0 {
		goto ae
	}
	hv = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	s = hv
af:
	if s != 0 {
		goto br
	}
	b8 = y
	b9 = 0
ag:
	K = b8
	L = b9
	N = 0
	O = 239
h:
	fZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fZ {
		h = c
		i = b
		j = L
		k = N
		g = f
		p = O
		goto a
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f0
	if f0 != 0 {
		h = c
		i = b
		j = L
		k = N
		g = f
		p = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = c
	i = b
	j = L
	k = N
	g = f
	p = O
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	jz = m.G54
	if a0 == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(jz)))
	if ae != P {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = 0
	br = a0
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gf {
		goto v
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	if gg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	gh = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = H
	if bs == 0 {
		goto w
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gi {
		goto w
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gj
	if gj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	gk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gk {
		goto x
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gl
	if gl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if g == 0 {
		Q = h
		R = i
		S = j
		T = k
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		Q = h
		R = i
		S = j
		T = k
		goto d
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn == 0 {
		gx = h
		gy = i
		gz = j
		gA = k
		gB = g
		goto ah
	}
	Q = h
	R = i
	S = j
	T = k
d:
	gC = m.G12
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < gD {
		a1 = Q
		a2 = gC
		a3 = R
		a4 = S
		a5 = T
		goto y
	}
	gE = m.G12
	*(*int32)(unsafe.Add(a, uint32(gE))) = gD + 1
	a1 = Q
	a2 = gE
	a3 = R
	a4 = S
	a5 = T
y:
	if a1 == 0 {
		af = a2
		U = a3
		ag = a4
		ah = a5
		goto z
	}
	bu = a1
	bv = a2
	bw = a3
	bx = a4
	by = a5
bu:
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		af = bv
		U = bw
		ag = bx
		ah = by
		goto z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		af = bv
		U = bw
		ag = bx
		ah = by
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	af = bv
	U = bw
	ag = bx
	ah = by
z:
	if ah == 0 {
		goto A
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gH {
		goto A
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gI
	if gI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ag == 0 {
		goto B
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gJ {
		goto B
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gK
	if gK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	bz = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if bz == 0 {
		a6 = af
		a7 = U
		goto k
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gL {
		a6 = af
		a7 = U
		goto k
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gM
	if gM != 0 {
		a6 = af
		a7 = U
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	a6 = af
	a7 = U
	goto k
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cl + 1
bw:
	bF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cm + 1
bx:
	g0 = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	H = W
	n = bF
	f = g0
	goto T
by:
	if V == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
C:
	bC = b + 68
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bD = gV
bz:
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	if W == 0 {
		goto bA
	}
	gW = m.G5
	if W != gW {
		goto bv
	}
bA:
	ci = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if ci != 0 {
		bD = ci
		goto bz
	}
	bE = 0
	H = bE
	n = bE
	f = bE
	goto T
R:
	if l2 != 1 {
		goto bi
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ch {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ch + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	l = a9
	goto C
S:
	gQ = m.G1
	gR = Fn9620(m, l3, l1+l2<<2, b+64, b+60, l2, bA, gQ+50730)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gR < 0 {
		goto by
	}
	if l2 != 0 {
		l = V
		goto C
	}
	if V != 0 {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 50730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 89434
	gS = m.G13
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a8+88888, b+32)
	a = m.M
	goto c
bh:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cg + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	goto S
ah:
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	Q = gx
	R = gy
	S = gz
	T = gA
	goto d
r:
	ca = 0
	h = ca
	i = b
	j = ca
	k = ca
	g = f
	p = 237
	goto a
bj:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bD
	}
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, cp, g4)
	a = m.M
	if g5 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cq = Fn9486(m, bG)
	a = m.M
	if cq == 0 {
		goto r
	}
	w = cq
	goto U
bk:
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cr {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cr + 1
bE:
	cs = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cs {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cs + 1
bF:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cv = 2
	ax = bH
	ai = bI
	cw = b + 64
	goto bl
bm:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cB <= cC {
		cD = cC
		goto bn
	}
	h = c
	i = b
	j = cB
	k = 0
	g = f
	p = 238
	goto a
D:
	if n == 0 {
		goto E
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f3 {
		goto E
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f4
	if f4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if H == 0 {
		goto F
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		goto F
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if f == 0 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f7 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f8
	if f8 != 0 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	gx = c
	gy = b
	gz = au
	gA = av
	gB = f
	goto ah
s:
	f2 = 0
	au = f2
	av = f2
	goto D
e:
	f1 = 0
	h = c
	i = b
	j = f1
	k = f1
	g = f
	p = 239
	goto a
bo:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bG
	}
	he = m.G15
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, cG, hf)
	a = m.M
	if hg == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cH = Fn9486(m, bJ)
	a = m.M
	if cH == 0 {
		goto e
	}
	x = cH
	goto X
Y:
	if cJ == 0 {
		goto bH
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if hi != 0 {
		hj = Fn9638(m, c, x)
		a = m.M
		r = hj
		goto Z
	}
bH:
	hk = Fn9639(m, c, x)
	a = m.M
	r = hk
	goto Z
m:
	if aW == 0 {
		h = c
		i = b
		j = aX
		k = aY
		g = f
		p = aZ
		goto a
	}
	K = aW
	L = aX
	N = aY
	O = aZ
	goto h
i:
	fX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fX {
		aW = Z
		aX = aa
		aY = ab
		aZ = ad
		goto m
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fY
	if fY != 0 {
		aW = Z
		aX = aa
		aY = ab
		aZ = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aW = Z
	aX = aa
	aY = ab
	aZ = ad
	goto m
n:
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aj
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	if aU == 0 {
		aW = aR
		aX = aS
		aY = aT
		aZ = aV
		goto m
	}
	Z = aR
	aa = aS
	ab = aT
	ac = aU
	ad = aV
	goto i
f:
	fU = 0
	aR = ap
	at = aq
	aS = fU
	aT = fU
	aU = ar
	aV = as
	goto n
aa:
	fT = 0
	ap = fT
	aq = fS
	ar = fT
	as = 239
	goto f
bp:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hm = m.G26
	if cP == hm {
		hn = *(*int32)(unsafe.Add(a, uint32(r)+8))
		bb = hn & 1
		goto t
	}
	ho = m.G27
	if cP == ho {
		jL = *(*float64)(unsafe.Add(a, uint32(r)+8))
		bb = base.F64_eq(jL, float64(0))
		goto t
	}
	cQ = 0
	hp = m.Env.PyObject_RichCompare(m, r, cO, int32(2))
	a = m.M
	cR = Fn9640(m, hp)
	a = m.M
	if cR < cQ {
		b8 = r
		b9 = cQ
		goto ag
	}
	bb = cR
	goto t
G:
	fL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = H
	if bp == 0 {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fO {
		goto I
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	if fP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	jv = m.G11
	if f != 0 {
		goto bI
	}
	bu = c
	bv = jv
	bw = b
	bx = bo
	by = bn
	goto bu
ak:
	ju = m.G11
	*(*int32)(unsafe.Add(a, uint32(ju))) = fI + 1
	bn = fK
	bo = fJ
	goto G
u:
	dr = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[73])))
	bM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[78])))
	hU = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bM, hU)
	a = m.M
	if aB == 0 {
		goto bJ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		A = aB
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ds + 1
	A = aB
al:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto am
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto am
	}
	hY = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	u = hY
an:
	if u != 0 {
		goto bK
	}
	dz = 0
	K = A
	L = dz
	N = dz
	O = 241
	goto h
bq:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bL
	}
	hs = m.G15
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cW, ht)
	a = m.M
	if hu == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cX = Fn9486(m, bK)
	a = m.M
	if cX == 0 {
		goto e
	}
	y = cX
	goto ad
ae:
	if cZ == 0 {
		goto bM
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if hw != 0 {
		hx = Fn9638(m, c, y)
		a = m.M
		s = hx
		goto af
	}
bM:
	hy = Fn9639(m, c, y)
	a = m.M
	s = hy
	goto af
br:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto ao
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	hz = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[76])))
	if s != c4 {
		goto bN
	}
	bc = 1
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto ap
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	if bc == 0 {
		goto u
	}
	da = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[73])))
	bL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[79])))
	hF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bL, hF)
	a = m.M
	if aA == 0 {
		goto bO
	}
	db = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < db {
		z = aA
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = db + 1
	z = aA
aq:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(de)+56))
	if dg == 0 {
		goto ar
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if dh == 0 {
		goto ar
	}
	hJ = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	t = hJ
as:
	if t == 0 {
		fS = z
		goto aa
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	hN = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[76])))
	if t != dk {
		goto bP
	}
	bd = 1
K:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto au
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	if bd == 0 {
		goto u
	}
	be = 0
	hS = m.G11
	dq = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741824 <= dq {
		bn = be
		bo = be
		goto G
	}
	fI = dq
	fJ = be
	fK = be
	goto ak
bN:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hA = m.G26
	if c5 == hA {
		hB = *(*int32)(unsafe.Add(a, uint32(s)+8))
		bc = hB & 1
		goto J
	}
	hC = m.G27
	if c5 == hC {
		jM = *(*float64)(unsafe.Add(a, uint32(s)+8))
		bc = base.F64_eq(jM, float64(0))
		goto J
	}
	c6 = 0
	hD = m.Env.PyObject_RichCompare(m, s, c4, int32(2))
	a = m.M
	c7 = Fn9640(m, hD)
	a = m.M
	if c6 <= c7 {
		bc = c7
		goto J
	}
	ap = c6
	aq = s
	ar = 0
	as = 239
	goto f
bO:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bQ
	}
	hG = m.G15
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dc, hH)
	a = m.M
	if hI == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dd = Fn9486(m, bL)
	a = m.M
	if dd == 0 {
		goto e
	}
	z = dd
	goto aq
ar:
	if df == 0 {
		goto bR
	}
	hK = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if hK != 0 {
		hL = Fn9638(m, c, z)
		a = m.M
		t = hL
		goto as
	}
bR:
	hM = Fn9639(m, c, z)
	a = m.M
	t = hM
	goto as
bP:
	dl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hO = m.G26
	if dl == hO {
		hP = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bd = hP & 1
		goto K
	}
	hQ = m.G27
	if dl == hQ {
		jN = *(*float64)(unsafe.Add(a, uint32(t)+8))
		bd = base.F64_eq(jN, float64(0))
		goto K
	}
	dm = 0
	hR = m.Env.PyObject_RichCompare(m, t, dk, int32(2))
	a = m.M
	dn = Fn9640(m, hR)
	a = m.M
	if dn < dm {
		b8 = t
		b9 = dm
		goto ag
	}
	bd = dn
	goto K
av:
	fH = 0
	h = c
	i = b
	j = fH
	k = fH
	g = f
	p = 241
	goto a
bJ:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bS
	}
	hV = m.G15
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dt, hW)
	a = m.M
	if hX == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	du = Fn9486(m, bM)
	a = m.M
	if du == 0 {
		goto av
	}
	A = du
	goto al
am:
	if dw == 0 {
		goto bT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if hZ != 0 {
		h0 = Fn9638(m, c, A)
		a = m.M
		u = h0
		goto an
	}
bT:
	h1 = Fn9639(m, c, A)
	a = m.M
	u = h1
	goto an
bK:
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto aw
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	dC = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[73])))
	bN = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[80])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bN, h3)
	a = m.M
	if aC == 0 {
		goto bU
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dD {
		B = aC
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD + 1
	B = aC
ax:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ay
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ay
	}
	h7 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	I = h7
az:
	dK = 241
	if I != 0 {
		goto bV
	}
	ap = B
	aq = u
	ar = 0
	as = dK
	goto f
aA:
	fG = 0
	ap = fG
	aq = u
	ar = fG
	as = 241
	goto f
bU:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bW
	}
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dE, h5)
	a = m.M
	if h6 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dF = Fn9486(m, bN)
	a = m.M
	if dF == 0 {
		goto aA
	}
	B = dF
	goto ax
ay:
	if dH == 0 {
		goto bX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if h8 != 0 {
		h9 = Fn9638(m, c, B)
		a = m.M
		I = h9
		goto az
	}
bX:
	ia = Fn9639(m, c, B)
	a = m.M
	I = ia
	goto az
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto aB
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	dN = 0
	dO = Fn9641(m, u, I)
	a = m.M
	if dO < dN {
		ap = dN
		aq = u
		ar = I
		as = dK
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto aC
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto aD
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	if dO == 0 {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dT + 1
bY:
	dU = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[73])))
	bO = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[81])))
	ic = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bO, ic)
	a = m.M
	if aD == 0 {
		goto bZ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dV {
		C = aD
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV + 1
	C = aD
aE:
	ih = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ii = m.G28
	if ih == ii {
		goto b0
	}
	aE = C
	aj = 0
	d2 = -2147483647
	d3 = bC
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aF = Fn9476(m, aE, d3, d2)
	a = m.M
	if aj == 0 {
		goto L
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	d8 = 243
	bR = 0
	if aF == bR {
		b5 = bR
		b6 = d8
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = Fn9476(m, ik, b+68, -2147483647)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aG:
	if aG == 0 {
		b5 = bR
		b6 = d8
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bf = m.Env.PyObject_VectorcallMethod(m, im, b+64, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto aH
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ed {
		goto aI
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ee
	if ee != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	ef = 0
	if bf != 0 {
		goto b2
	}
	h = c
	i = b
	j = ef
	k = 0
	g = f
	p = 243
	goto a
M:
	ap = b5
	aq = l
	ar = 0
	as = b6
	goto f
aJ:
	b5 = 0
	b6 = 243
	goto M
bZ:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto b3
	}
	id = m.G15
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dW, ie)
	a = m.M
	if ig == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	dX = Fn9486(m, bO)
	a = m.M
	if dX == 0 {
		goto aJ
	}
	C = dX
	goto aE
b0:
	bP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dY + 1
b4:
	dZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dZ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dZ + 1
b5:
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto aK
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	aE = bP
	aj = bQ
	d2 = 2
	d3 = b + 64
	goto b1
b2:
	eg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eg {
		goto aL
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eh
	if eh != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aL:
	ei = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[73])))
	bS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[77])))
	io = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, in, bS, io)
	a = m.M
	if aH == 0 {
		goto b6
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ej {
		D = aH
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ej + 1
	D = aH
aM:
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em)+52))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+56))
	if eo == 0 {
		goto aN
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if ep == 0 {
		goto aN
	}
	is = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = is
aO:
	bg = 244
	bh = 0
	if e == bh {
		fC = bh
		fD = D
		fE = bg
		goto aP
	}
	eq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eq {
		goto aQ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = er
	if er != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	es = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[73])))
	bT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[84])))
	ix = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iw, bT, ix)
	a = m.M
	if aI == 0 {
		goto b7
	}
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		d = aI
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = et + 1
	d = aI
aR:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G27
	if aJ != iB {
		goto b8
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iC = m.G27
	if ew != iC {
		goto b9
	}
	jO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(jO, jP) == 0 {
		goto ca
	}
	q = 1
b:
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eN {
		goto aS
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eO
	if eO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aS:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto aT
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	if q == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eR + 1
cb:
	eS = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[73])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[84])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, i6, b0, i7)
	a = m.M
	if aN == 0 {
		goto cc
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		al = aN
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eT + 1
	al = aN
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	o = m.Env.PyObject_VectorcallMethod(m, jc, b+64, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto aV
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto aW
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	b1 = 0
	if o != 0 {
		goto cd
	}
	h = c
	i = b
	j = b1
	k = 0
	g = f
	p = 245
	goto a
aX:
	h = c
	i = b
	j = ef
	k = 0
	g = f
	p = 244
	goto a
b6:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto ce
	}
	ip = m.G15
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, ek, iq)
	a = m.M
	if ir == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	el = Fn9486(m, bS)
	a = m.M
	if el == 0 {
		goto aX
	}
	D = el
	goto aM
aN:
	if en == 0 {
		goto cf
	}
	it = *(*int32)(unsafe.Add(a, uint32(en)+12))
	if it != 0 {
		iu = Fn9638(m, c, D)
		a = m.M
		e = iu
		goto aO
	}
cf:
	iv = Fn9639(m, c, D)
	a = m.M
	e = iv
	goto aO
aP:
	fF = 0
	Z = fF
	aa = fF
	ab = fC
	ac = fD
	ad = fE
	goto i
aY:
	fB = 0
	K = e
	L = fB
	N = fB
	O = 244
	goto h
b7:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu == 0 {
		goto cg
	}
	iy = m.G15
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eu, iz)
	a = m.M
	if iA == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	ev = Fn9486(m, bT)
	a = m.M
	if ev == 0 {
		goto aY
	}
	d = ev
	goto aR
o:
	q = int32(uint32(bj^-1) >> 31)
	goto b
N:
	if aM != 0 {
		goto ch
	}
	q = 1
	goto b
ca:
	q = 0
	goto b
ci:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = i4 - i5
	goto N
aZ:
	q = int32(uint32(eG^-1) >> 31)
	goto b
j:
	eL = 0
	if eL <= ak {
		q = ak
		goto b
	}
	Z = e
	aa = 0
	ab = eL
	ac = d
	ad = bg
	goto i
g:
	E = m.Env.PyObject_RichCompare(m, e, d, int32(5))
	a = m.M
	if E != 0 {
		goto cj
	}
	Z = e
	aa = 0
	ab = bh
	ac = d
	ad = bg
	goto i
b8:
	iF = m.G26
	if aJ != iF {
		goto ck
	}
	ex = 1
	if e == d {
		q = ex
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iG = m.G26
	if ey != iG {
		goto cl
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != bU {
		goto cm
	}
	aL = int32(uint32(aK) >> 3)
cn:
	if aL == 0 {
		q = ex
		goto b
	}
	if aL == 1 {
		goto ci
	}
	eE = aL<<2 + 8
	bW = e + eE
	bX = aL
	bY = d + eE
co:
	iH = *(*int32)(unsafe.Add(a, uint32(bW)))
	iI = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = iH - iI
	if uint32(bX) < 2 {
		aM = bZ
		goto N
	}
	eF = -4
	if bZ == 0 {
		bW = bW + eF
		bX = bX + -1
		bY = bY + eF
		goto co
	}
	aM = bZ
	goto N
b9:
	iD = m.G26
	if ew != iD {
		goto g
	}
	iE = Fn9642(m, e, d)
	a = m.M
	ak = iE
	goto j
ck:
	iL = m.G10
	if aJ != iL {
		goto cp
	}
	if e != d {
		goto cq
	}
	q = 1
	goto b
cl:
	iJ = m.G27
	if ey != iJ {
		goto g
	}
	iK = Fn9643(m, e, d)
	a = m.M
	ak = iK
	goto j
cm:
	ez = 3
	bV = aK & ez
	eA = bU & ez
	if !(uint32(bV) <= uint32(eA)) {
		bj = -1
		goto o
	}
	if !(uint32(eA) <= uint32(bV)) {
		bj = 1
		goto o
	}
	eB = 3
	eC = int32(uint32(aK) >> (uint(eB) % 32))
	eD = (eC - int32(uint32(bU)>>(uint(eB)%32))) * (1 - bV)
	if eD != 0 {
		bj = eD
		goto o
	}
	aL = eC
	goto cn
cp:
	iP = m.G32
	if aJ != iP {
		goto cr
	}
	if e != d {
		goto cs
	}
	q = 1
	goto b
cq:
	iM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iN = m.G10
	if iM != iN {
		goto g
	}
	eG = m.Env.PyUnicode_Compare(m, e, d)
	a = m.M
	if eG != -1 {
		goto aZ
	}
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto aZ
	}
	Z = e
	aa = 0
	ab = bh
	ac = d
	ad = bg
	goto i
cr:
	iU = m.G41
	if aJ != iU {
		goto g
	}
	if e != d {
		goto ct
	}
	q = 1
	goto b
cs:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G32
	if eH == iQ {
		iR = Fn9644(m, e, d)
		a = m.M
		q = iR
		goto b
	}
	iS = m.G41
	if eH != iS {
		goto g
	}
	iT = Fn9645(m, e, d)
	a = m.M
	q = iT
	goto b
ct:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iV = m.G41
	if eI == iV {
		iW = Fn9646(m, e, d)
		a = m.M
		q = iW
		goto b
	}
	iX = m.G32
	if eI != iX {
		goto g
	}
	iY = Fn9647(m, e, d)
	a = m.M
	q = iY
	goto b
cj:
	iZ = m.G11
	if E == iZ {
		goto a0
	}
	i0 = m.G12
	if E == i0 {
		goto a0
	}
	i1 = m.G5
	if E != i1 {
		goto cu
	}
a0:
	i2 = m.G11
	bi = base.B2i32(E == i2)
cv:
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		ak = bi
		goto j
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		ak = bi
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ak = bi
	goto j
cu:
	i3 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bi = i3
	goto cv
ch:
	if aK&2 != 0 {
		goto cw
	}
	eM = aM
cx:
	bj = eM
	goto o
cw:
	eM = 0 - aM
	goto cx
a1:
	fA = 0
	K = l
	L = fA
	N = fA
	O = 245
	goto h
cc:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cy
	}
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, eU, i9)
	a = m.M
	if ja == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eV = Fn9486(m, b0)
	a = m.M
	if eV == 0 {
		goto a1
	}
	al = eV
	goto aU
cd:
	e0 = 246
	e1 = m.Env.PyObject_Size(m, o)
	a = m.M
	if e1 == -1 {
		h = c
		i = b
		j = b1
		k = o
		g = f
		p = e0
		goto a
	}
	X = m.Env.PyLong_FromSsize_t(m, e1)
	a = m.M
	if X == 0 {
		h = c
		i = b
		j = b1
		k = o
		g = f
		p = e0
		goto a
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[84])))
	am = Fn9465(m, je)
	a = m.M
	if am == 0 {
		fC = o
		fD = X
		fE = 246
		goto aP
	}
	e2 = 0
	e3 = Fn9648(m, X, am)
	a = m.M
	if !(e2 <= e3) {
		aR = e2
		at = am
		aS = 0
		aT = o
		aU = X
		aV = 246
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e4 {
		goto a2
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e5
	if e5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	e6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e6 {
		goto a3
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e7
	if e7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	if e3 == 0 {
		au = 0
		av = o
		goto D
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[86])))
	J = Fn9465(m, jg)
	a = m.M
	if J == 0 {
		goto a4
	}
	jh = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[87])))
	ji = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e9 == 0 {
		goto cz
	}
	jj = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, J, e8)
	a = m.M
	v = jj
cA:
	if v != 0 {
		goto cB
	}
	K = J
	L = 0
	N = o
	O = 247
	goto h
a4:
	h = c
	i = b
	j = 0
	k = o
	g = f
	p = 247
	goto a
cz:
	jk = m.Env.PyObject_GetAttr(m, J, e8)
	a = m.M
	v = jk
	goto cA
cB:
	fa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fa {
		goto a5
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fb
	if fb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[88])))
	aO = Fn9465(m, jm)
	a = m.M
	if aO != 0 {
		goto cC
	}
	fc = 0
	bk = fc
	aQ = v
	bl = fc
	bm = 247
a6:
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		goto a7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fy
	if fy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	if bk == 0 {
		h = c
		i = b
		j = bl
		k = o
		g = f
		p = bm
		goto a
	}
	fz = 0
	aR = fz
	at = bk
	aS = bl
	aT = o
	aU = fz
	aV = bm
	goto n
cC:
	jn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jo = m.G28
	if jn == jo {
		goto cD
	}
	b4 = 0
	aP = v
	fh = -2147483646
	fi = bC
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	F = Fn9476(m, aP, fi, fh)
	a = m.M
	Fn9445(m, b4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fj {
		goto a8
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fk
	if fk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a8:
	fl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fl {
		goto a9
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fm
	if fm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a9:
	if F == 0 {
		goto a4
	}
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[89])))
	an = Fn9465(m, jq)
	a = m.M
	if an != 0 {
		goto cF
	}
	h = c
	i = b
	j = F
	k = o
	g = f
	p = 248
	goto a
cD:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fd {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fd + 1
cG:
	fe = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fe {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fe + 1
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ff {
		goto ba
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ba:
	b4 = b3
	aP = b2
	fh = 3
	fi = b + 64
	goto cE
cF:
	Y = Fn9649(m, F, an)
	a = m.M
	if Y == 0 {
		fn = 0
		aR = fn
		at = an
		aS = F
		aT = o
		aU = fn
		aV = 248
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fo {
		goto bb
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fp
	if fp != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	fq = 248
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[90])))
	ao = Fn9465(m, js)
	a = m.M
	if ao == 0 {
		bk = 0
		aQ = Y
		bl = F
		bm = fq
		goto a6
	}
	fr = Fn9641(m, Y, ao)
	a = m.M
	if fr < 0 {
		bk = ao
		aQ = Y
		bl = F
		bm = fq
		goto a6
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto bc
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bc:
	fu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fu {
		goto bd
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fv
	if fv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bd:
	if fr == 0 {
		au = F
		av = o
		goto D
	}
	jt = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(jt)))
	if fw < 1073741824 {
		fI = fw
		fJ = F
		fK = o
		goto ak
	}
	bn = o
	bo = F
	goto G
bI:
	fQ = *(*int32)(unsafe.Add(a, uint32(f)))
	jw = m.G11
	if 1073741823 < fQ {
		b7 = jw
		goto be
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fR
	jx = m.G11
	if fR != 0 {
		b7 = jx
		goto be
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	jy = m.G11
	b7 = jy
be:
	a1 = c
	a2 = b7
	a3 = b
	a4 = bo
	a5 = bn
	goto y
l:
	gp = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = H
	if bt == 0 {
		goto O
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gq {
		goto O
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gr
	if gr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto P
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if g == 0 {
		goto Q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gu {
		goto Q
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gv
	if gv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	gw = m.G1
	Fn9467(m, gw+50722, p, gw+2593)
	a = m.M
	a1 = h
	a2 = 0
	a3 = i
	a4 = j
	a5 = k
	goto y
bs:
	jA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(jA)+84))
	if f9&67108864 == 0 {
		goto cI
	}
	jB = Fn9487(m, ae, P)
	a = m.M
	ce = jB
bf:
	if ce == 0 {
		goto l
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(G)+88))
	bq = jJ
bg:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = ge
	if bq == ge {
		goto v
	}
	br = bq
	goto bt
cI:
	jC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+84))
	if -1 < jD {
		goto p
	}
	if -1 < f9 {
		goto p
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if jE&1073741824 == 0 {
		goto p
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if jF&64 == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	if cb == 0 {
		goto cJ
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if ga < 1 {
		goto l
	}
	cc = cb + 16
	gb = ga
cK:
	jG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if jG == P {
		bq = a0
		goto bg
	}
	gc = gb + -1
	if gc == 0 {
		goto l
	}
	cc = cc + 4
	gb = gc
	goto cK
p:
	jI = m.Env.PyErr_GivenExceptionMatches(m, ae, P)
	a = m.M
	ce = jI
	goto bf
cJ:
	cd = ae
cL:
	if cd == 0 {
		goto cM
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cd)+128))
	if gd != P {
		cd = gd
		goto cL
	}
	bq = a0
	goto bg
cM:
	jH = m.G18
	ce = base.B2i32(P == jH)
	goto bf
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, fk, b, fl, aU, aV, be, fm, fn, z, an, fo, fp, fq, ao, bf int32
	var c, H, fr, bg, fs, bh, ft, ap, fu, fv, fw, bi, bj, fx, A, bk int32
	var bl, bm, fy, bn, bo, bp, fz, bq, fA, br, fB, fC, h, aq, fD, fE int32
	var fF, fG, ar, bs, bt, bu, bv, aW, fH, fI, fJ, fK, I, bw, as, bx int32
	var by, fL, bz, fM, bA, fN, fO, d, J, fP, bB, fQ, fR, fS, fT, Y int32
	var aX, bC, bD, fU, bE, fV, fW, fX, fY, fZ, bF, f0, bG, f1, Z, f2 int32
	var bH, f3, bI, f4, f5, f6, aa, aY, bJ, bK, f7, bL, f8, f9, ga, gb int32
	var gc, bM, gd, bN, ge, ab, gf, bO, gg, bP, gh, gi, gj, ac, aZ, bQ int32
	var bR, gk, bS, gl, gm, gn, gp, gq, bT, gr, bU, gs, ad, gt, bV, gu int32
	var gv, gw, bW, bX, bY, bZ, gx, gy, gz, ae, b0, b1, b2, gA, b3, gB int32
	var b4, gC, gD, k, gE, gF, gG, gH, b5, b6, b7, b8, b9, gI, ca, gJ int32
	var cb, gK, gL, l, q, gM, cc, cd, B, gN, ce, cf, a0, at, cg, gO int32
	var ch, ci, C, cj, ck, cl, au, gP, D, cm, gQ, av, aw, cn, co, cp int32
	var cq, af, K, cr, cs, ct, ax, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var ay, gR, a1, x, gS, cD, az, cE, a2, cF, gT, ag, j, L, gU, cG int32
	var gV, cH, gW, gX, i, cI, gY, gZ, g0, g1, cJ, cK, cL, cM, cN, g2 int32
	var cO, g3, cP, g4, g5, f, a3, cQ, g6, cR, g7, cS, g8, g9, E, ha int32
	var hb, ah, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, a4, hc, hd int32
	var ai, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, F, he int32
	var dh, hf, di, hg, dj, dk, dl, dm, dn, r, N, aA, do, dp, dq, dr int32
	var ds, s, O, P, Q, R, hh, dt, hi, hj, hk, du, hl, hm, hn, ho int32
	var o, dv, dw, dx, dy, hp, hq, hr, hs, ht, a5, dz, dA, hu, aB, G int32
	var dB, aC, hv, aD, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, aE, hw, dR, aF, dS, dT, dU, dV, dW, dX, hx, hy, dY int32
	var hz, hA, hB, hC, S, dZ, d0, a6, d1, d2, hD, hE, d3, d4, hF, hG int32
	var hH, e, g, T, aG, d5, d6, d7, aH, d8, d9, ea, aI, eb, ec, ed int32
	var t, aJ, hI, ee, ef, a7, eg, aj, eh, a8, ei, u, v, a9, hJ, ej int32
	var hK, ek, hL, hM, U, el, hN, em, hO, en, hP, hQ, hR, hS, eo, ep int32
	var hT, hU, ak, eq, er, es, et, eu, aK, ev, ew, ex, ey, ez, eA, eB int32
	var V, aL, aM, hV, hW, aN, eC, eD, eE, eF, eG, eH, ba, bb, eI, aO int32
	var eJ, eK, eL, eM, eN, eO, aP, eP, eQ, eR, aQ, eS, eT, eU, aR, eV int32
	var eW, hX, eX, hY, eY, hZ, h0, y, eZ, h1, e0, h2, e1, h3, h4, h5 int32
	var h6, e2, e3, h7, h8, al, e4, e5, e6, e7, e8, e9, fa, fb, n, p int32
	var aS, fc, fd, fe, bc, W, X, ff, fg, w, aT, fh, fi, fj, am int32
	var h9 int64
	_, _, _ = fq, fw, hW
	bd = 0
	fk = m.G0
	b = fk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	fl = m.G1
	h9 = *(*int64)(unsafe.Add(a, uint32(fl)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h9
	if l3 == bd {
		goto Z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto d
	}
	if aU == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 89434
	fu = m.G13
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ap+88888, b)
	a = m.M
d:
	fj = m.G1
	Fn9467(m, fj+45766, 2114, fj+2593)
	a = m.M
	am = 0
i:
	m.G0 = b + 96
	return am
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	bk = 0
	if A != 0 {
		goto aQ
	}
	n = bk
	p = 2117
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto o
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto o
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
o:
	fe = m.G1
	Fn9467(m, fe+45766, p, fe+2593)
	a = m.M
	bc = 0
	if n == bc {
		w = bc
		goto f
	}
	W = n
	X = bc
p:
	ff = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ff {
		w = X
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fg
	if fg != 0 {
		w = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	w = X
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT == 0 {
		am = w
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		am = w
		goto i
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		am = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	am = w
	goto i
aR:
	fx = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	A = fx
	goto ab
aS:
	if z == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	fr = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[92])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if bh == H {
		goto aR
	}
	ft = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	A = ft
	goto ab
Z:
	if l2 != 1 {
		goto aP
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	c = ao
	goto q
aa:
	fm = m.G1
	fn = Fn9620(m, l3, l1+l2<<2, b+56, b+52, l2, aU, fm+46041)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fn < 0 {
		goto aS
	}
	if l2 != 0 {
		c = z
		goto q
	}
	if z != 0 {
		c = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 89434
	fo = m.G13
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, an+88888, b+32)
	a = m.M
	goto d
aO:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < be {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = be + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	goto aa
aQ:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto ac
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	fy = m.G5
	if A != fy {
		goto aV
	}
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		w = bn
		goto f
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	w = bp
	goto f
aV:
	fz = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[93])))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if br == 0 {
		goto aW
	}
	fB = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	h = fB
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aq = 2120
	if h == 0 {
		n = bk
		p = aq
		goto b
	}
	fD = m.G11
	if h == fD {
		goto ad
	}
	fE = m.G12
	if h == fE {
		goto ad
	}
	fF = m.G5
	if h != fF {
		goto aY
	}
ad:
	fG = m.G11
	bt = base.B2i32(h == fG)
aZ:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto ae
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	if bt == 0 {
		goto a0
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fI
	fJ = m.G38
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	I = Fn9476(m, fK, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	bw = 2121
	if I == aW {
		n = aW
		p = bw
		goto b
	}
	as = 0
	Fn9517(m, I, as, as, as)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto af
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	n = as
	p = bw
	goto b
aW:
	fC = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	h = fC
	goto aX
c:
	hX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[92])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if eY == 0 {
		goto a1
	}
	hZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, c, eX)
	a = m.M
	y = hZ
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	if y != 0 {
		goto a3
	}
	n = 0
	p = 2132
	goto b
a:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	if e == aG {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d7
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH == d7 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ea
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aI == ea {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eb {
		goto t
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec
	if ec != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	ed = *(*int32)(unsafe.Add(a, uint32(T)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ed)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(ed))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	if t == aJ {
		goto a4
	}
	hI = m.G5
	if t != hI {
		goto a5
	}
a4:
	if t == 0 {
		goto u
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto u
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ef
	if ef != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	ei = 0
	u = ei
	v = ei
	a9 = aJ
a6:
	Fn9468(m, T, b+88, b+72, b+76)
	a = m.M
	hJ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[92])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if ek == 0 {
		goto a7
	}
	hL = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, c, ej)
	a = m.M
	U = hL
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if U != 0 {
		goto a9
	}
	bb = 2132
ag:
	eI = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = a9
	if aO == 0 {
		goto v
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eJ {
		goto v
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eK
	if eK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
v:
	if v == 0 {
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		goto w
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eN {
		goto x
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eO
	if eO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP == 0 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == eR {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto z
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	if eT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == eU {
		goto A
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eV {
		goto A
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eW
	if eW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	n = U
	p = bb
	goto b
j:
	gA = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[95])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if b4 == 0 {
		goto ba
	}
	gC = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	k = gC
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto bc
	}
	e = 0
	g = J
	goto a
g:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto ah
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	if ae == b2 {
		goto c
	}
	goto j
bd:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[96])))
	gz = m.G5
	ae = base.B2i32(gy == gz)
	goto g
be:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		n = ar
		p = aq
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		n = ar
		p = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = ar
	p = aq
	goto b
aY:
	ar = 0
	bs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bs < ar {
		goto be
	}
	bt = bs
	goto aZ
a0:
	fL = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[97])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if bA == 0 {
		goto bf
	}
	fN = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	d = fN
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	J = 2126
	if d != 0 {
		goto bh
	}
	e = 0
	g = J
	goto a
bf:
	fO = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	d = fO
	goto bg
bh:
	fP = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[98])))
	if d == bB {
		goto e
	}
	fQ = m.G5
	if d == fQ {
		goto bi
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = m.G10
	if fR != fS {
		goto bj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fT != 1 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = Y & 32
	bC = int32(uint32(Y)>>2) & 7
	if bC == 1 {
		goto bk
	}
	if bC != 2 {
		goto bl
	}
	if aX == 0 {
		goto bm
	}
	if Y&64 != 0 {
		goto bn
	}
	bD = 28
bo:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(d+bD))))
	Z = fU
k:
	if Z != 119 {
		goto B
	}
e:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto j
bi:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[99])))
	gw = m.G5
	if gv != gw {
		goto bd
	}
	goto e
B:
	f3 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[99])))
	if d == bI {
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G10
	if f4 != f5 {
		goto bp
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f6 != 1 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = aa & 32
	bJ = int32(uint32(aa)>>2) & 7
	if bJ == 1 {
		goto bq
	}
	if bJ != 2 {
		goto br
	}
	if aY == 0 {
		goto bs
	}
	if aa&64 != 0 {
		goto bt
	}
	bK = 28
bu:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bK))))
	ab = f7
l:
	if ab != 120 {
		goto C
	}
	goto e
bj:
	f2 = m.Env.PyObject_RichCompare(m, d, bB, int32(2))
	a = m.M
	bH = Fn9640(m, f2)
	a = m.M
	if bH < 0 {
		e = d
		g = J
		goto a
	}
	if bH != 0 {
		goto e
	}
	goto B
bl:
	if aX == 0 {
		goto bv
	}
	if Y&64 != 0 {
		goto bw
	}
	bF = 28
bx:
	bG = d + bF
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	Z = f1
	goto k
bm:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	Z = fZ
	goto k
bk:
	if aX == 0 {
		goto bz
	}
	if Y&64 != 0 {
		goto bA
	}
	bE = 28
bB:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(d+bE))))
	Z = fV
	goto k
bn:
	bD = 20
	goto bo
bz:
	fW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	Z = fX
	goto k
bA:
	bE = 20
	goto bB
bv:
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = f0
	goto by
bw:
	bF = 20
	goto bx
C:
	gg = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[96])))
	if d != bP {
		goto bC
	}
	ae = 1
	goto g
bp:
	gf = m.Env.PyObject_RichCompare(m, d, bI, int32(2))
	a = m.M
	bO = Fn9640(m, gf)
	a = m.M
	if bO < 0 {
		e = d
		g = J
		goto a
	}
	if bO != 0 {
		goto e
	}
	goto C
br:
	if aY == 0 {
		goto bD
	}
	if aa&64 != 0 {
		goto bE
	}
	bM = 28
bF:
	bN = d + bM
bG:
	ge = *(*int32)(unsafe.Add(a, uint32(bN)))
	ab = ge
	goto l
bs:
	gb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(gb))))
	ab = gc
	goto l
bq:
	if aY == 0 {
		goto bH
	}
	if aa&64 != 0 {
		goto bI
	}
	bL = 28
bJ:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bL))))
	ab = f8
	goto l
bt:
	bK = 20
	goto bu
bH:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	ab = ga
	goto l
bI:
	bL = 20
	goto bJ
bD:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bN = gd
	goto bG
bE:
	bM = 20
	goto bF
bC:
	gh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = m.G10
	if gh != gi {
		goto bK
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gj != 1 {
		goto ai
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = ac & 32
	bQ = int32(uint32(ac)>>2) & 7
	if bQ == 1 {
		goto bL
	}
	if bQ != 2 {
		goto bM
	}
	if aZ == 0 {
		goto bN
	}
	if ac&64 != 0 {
		goto bO
	}
	bR = 28
bP:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(d+bR))))
	ad = gk
m:
	if ad != 97 {
		goto ai
	}
	ae = 1
	goto g
bK:
	gt = m.Env.PyObject_RichCompare(m, d, bP, int32(2))
	a = m.M
	bV = Fn9640(m, gt)
	a = m.M
	if 0 <= bV {
		ae = bV
		goto g
	}
	e = d
	g = J
	goto a
ai:
	ae = 0
	goto g
bM:
	if aZ == 0 {
		goto bQ
	}
	if ac&64 != 0 {
		goto bR
	}
	bT = 28
bS:
	bU = d + bT
bT:
	gs = *(*int32)(unsafe.Add(a, uint32(bU)))
	ad = gs
	goto m
bN:
	gp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
	ad = gq
	goto m
bL:
	if aZ == 0 {
		goto bU
	}
	if ac&64 != 0 {
		goto bV
	}
	bS = 28
bW:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d+bS))))
	ad = gl
	goto m
bO:
	bR = 20
	goto bP
bU:
	gm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	ad = gn
	goto m
bV:
	bS = 20
	goto bW
bQ:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bU = gr
	goto bT
bR:
	bT = 20
	goto bS
ba:
	gD = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	k = gD
	goto bb
bc:
	gE = m.G11
	if k == gE {
		goto aj
	}
	gF = m.G12
	if k == gF {
		goto aj
	}
	gG = m.G5
	if k != gG {
		goto bX
	}
aj:
	gH = m.G11
	b6 = base.B2i32(k == gH)
bY:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto ak
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9
	if b6 == b9 {
		goto c
	}
	gI = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[100])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if cb == 0 {
		goto bZ
	}
	gK = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	l = gK
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	q = 2127
	if l != 0 {
		goto b1
	}
	e = 0
	g = q
	goto a
bX:
	b5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b5 < 0 {
		e = k
		g = J
		goto a
	}
	b6 = b5
	goto bY
bZ:
	gL = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	l = gL
	goto b0
b1:
	gM = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[101])))
	B = m.Env.X_PyType_Lookup(m, cc, cd)
	a = m.M
	if B == 0 {
		goto b2
	}
	gN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(gN)+136))
	if ce != 0 {
		goto b3
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cf + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	at = B
b5:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	gO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[102])))
	C = m.Env.X_PyType_Lookup(m, ch, ci)
	a = m.M
	if C == cg {
		goto b6
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+136))
	if ck != 0 {
		goto b7
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cl + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = C
	cm = cj
b9:
	gQ = m.G28
	if cm == gQ {
		goto ca
	}
	af = D
	K = 0
	cr = b + 60
	cs = -2147483648
cb:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	ax = Fn9476(m, af, cr, cs)
	a = m.M
	if K == ct {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cu {
		goto D
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto al
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	if ax == cy {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		goto am
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cA
	if cA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto an
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	a1 = gR
cc:
	x = *(*int32)(unsafe.Add(a, uint32(a1)))
	if x == 0 {
		goto cd
	}
	gS = m.G5
	if x != gS {
		goto ce
	}
cd:
	cD = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cD != 0 {
		a1 = cD
		goto cc
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	ag = az
	j = az
	L = az
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	gU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[103])))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if cH == 0 {
		goto cg
	}
	gW = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	i = gW
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cI = 2128
	if i != 0 {
		goto ci
	}
	r = 0
	N = cI
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	ds = m.G1
	Fn9467(m, ds+45766, N, ds+2593)
	a = m.M
	Fn9468(m, ay, b+92, b+80, b+84)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if Q == 0 {
		G = s
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hh)+64))
	if dt != 0 {
		goto cj
	}
	hi = m.Env.PyObject_Call(m, R, Q, int32(0))
	a = m.M
	o = hi
ao:
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		goto aq
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	if o == 0 {
		G = s
		goto H
	}
	hp = m.G11
	if o == hp {
		goto ar
	}
	hq = m.G12
	if o == hq {
		goto ar
	}
	hr = m.G5
	if o != hr {
		goto ck
	}
ar:
	hs = m.G11
	a5 = base.B2i32(o == hs)
cl:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto as
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	if a5 < 0 {
		G = s
		goto H
	}
	if a5 != 0 {
		goto cm
	}
	hu = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, hu, s, O, P)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	G = aB
H:
	dB = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dB)))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(dB))) = hv
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		goto I
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if aD == 0 {
		e = G
		g = q
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		e = G
		g = q
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		e = G
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	e = G
	g = q
	goto a
b2:
	hG = m.G4
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetObject(m, hH, cd)
	a = m.M
	e = l
	g = q
	goto a
b3:
	a0 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, B, l, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	if a0 == 0 {
		e = l
		g = q
		goto a
	}
	at = a0
	goto b5
E:
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
at:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = hF
	g = q
	goto a
b6:
	hD = m.G4
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetObject(m, hE, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto E
b7:
	au = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, C, l, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	if au == 0 {
		goto E
	}
	gP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	D = au
	cm = gP
	goto b9
ca:
	av = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cn {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cn + 1
cn:
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = co + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto au
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	af = aw
	K = av
	cr = b + 56
	cs = 1
	goto cb
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cE + 1
cp:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cF {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cF + 1
cq:
	gT = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ag = x
	j = a2
	L = gT
	goto cf
cg:
	gX = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	i = gX
	goto ch
K:
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if S == a6 {
		e = a6
		g = q
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d1 {
		goto aw
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto c
cr:
	hx = m.G1
	hy = m.Env.Py_EnterRecursiveCall(m, hx+9520)
	a = m.M
	if hy != 0 {
		goto ax
	}
	dY = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, F, dh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dY != 0 {
		S = dY
		goto K
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto ax
	}
	hA = m.G1
	hB = m.G16
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+36487)
	a = m.M
ax:
	S = 0
	goto K
ci:
	gY = m.G11
	if i == gY {
		goto ay
	}
	gZ = m.G12
	if i == gZ {
		goto ay
	}
	g0 = m.G5
	if i != g0 {
		goto cs
	}
ay:
	g1 = m.G11
	cK = base.B2i32(i == g1)
ct:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto az
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	if cK == cN {
		goto n
	}
	g2 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[92])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cP == 0 {
		goto cu
	}
	g4 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	f = g4
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	a3 = 2129
	if f != 0 {
		goto cw
	}
	r = 0
	N = a3
	goto h
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dm {
		goto aA
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dn
	if dn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	r = f
	N = a3
	goto h
cy:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto aB
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	r = dl
	N = cI
	goto h
cs:
	cJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cJ < 0 {
		goto cy
	}
	cK = cJ
	goto ct
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
cz:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, hd, b+56, int32(-2147483647), a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aC
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ai != 0 {
		goto cA
	}
	r = a4
	N = 2130
	goto h
cu:
	g5 = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	f = g5
	goto cv
cw:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ + 1
cB:
	g6 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[105])))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if cS == 0 {
		goto cC
	}
	g8 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	E = g8
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	if E == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ah = m.Env.PyObject_VectorcallMethod(m, hb, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto aD
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cV {
		goto aE
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cW
	if cW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto aF
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	if ah == c0 {
		r = cX
		N = a3
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c1 {
		goto n
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2
	if c2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto n
cC:
	g9 = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	E = g9
	goto cD
cA:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c6 {
		goto aG
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c7
	if c7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aG:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	if j == c8 {
		goto L
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if ag == 0 {
		goto M
	}
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto M
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	if L == dd {
		goto N
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == dg {
		goto c
	}
	he = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[106])))
	hf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hf)+64))
	if di != 0 {
		goto cr
	}
	hg = m.Env.PyObject_Call(m, F, dh, int32(0))
	a = m.M
	S = hg
	goto K
cm:
	if s == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto O
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dK
	if O == dK {
		goto P
	}
	dL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dL {
		goto P
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dM
	if dM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dN
	if P == dN {
		goto Q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dO {
		goto Q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dP
	if dP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dQ)))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hw
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dR
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == dR {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dS {
		goto R
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dT
	if dT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	if j == 0 {
		goto S
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if aF == 0 {
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX
	if dX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto c
cj:
	hj = m.G1
	hk = m.Env.Py_EnterRecursiveCall(m, hj+9520)
	a = m.M
	if hk != 0 {
		goto aH
	}
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, R, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if du != 0 {
		o = du
		goto ao
	}
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl != 0 {
		goto aH
	}
	hm = m.G1
	hn = m.G16
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.Env.PyErr_SetString(m, ho, hm+36487)
	a = m.M
aH:
	o = 0
	goto ao
ck:
	ht = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	a5 = ht
	goto cl
a5:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eg {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eg + 1
cE:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aj != 0 {
		goto cF
	}
	a8 = 0
aI:
	u = a8
	v = a7
	a9 = t
	goto a6
cF:
	eh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eh {
		a8 = aj
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eh + 1
	a8 = aj
	goto aI
a7:
	hM = m.Env.PyObject_GetAttr(m, c, ej)
	a = m.M
	U = hM
	goto a8
a9:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	hN = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[92])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hO)+76))
	if en == el {
		goto cG
	}
	hP = m.G5
	hQ = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, c, em, hP)
	a = m.M
	eo = hQ
cH:
	if 0 <= eo {
		goto cI
	}
	bb = 2133
	goto ag
cG:
	hR = m.G5
	hS = m.Env.PyObject_SetAttr(m, c, em, hR)
	a = m.M
	eo = hS
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, hU, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto aJ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = er
	if er != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ak == 0 {
		bb = 2134
		goto ag
	}
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	eu = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = a9
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ev
	if aK == ev {
		goto T
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto T
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if v == 0 {
		goto U
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		goto U
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	if u == 0 {
		goto V
	}
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eA {
		goto V
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eB
	if eB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM == 0 {
		goto aL
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if hV == V {
		goto aL
	}
	hW = m.Env.PyException_SetTraceback(m, aM, V)
	a = m.M
aL:
	aN = *(*int32)(unsafe.Add(a, uint32(T)+88))
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = aM
	if aN == 0 {
		goto W
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eC {
		goto W
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eD
	if eD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
W:
	if aL == 0 {
		goto X
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eE {
		goto X
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eF
	if eF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	eG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	n = U
	p = g
	goto b
a1:
	h0 = m.Env.PyObject_GetAttr(m, c, eX)
	a = m.M
	y = h0
	goto a2
a3:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eZ
	h1 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[92])))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(h2)+76))
	if e1 == eZ {
		goto cK
	}
	h3 = m.G5
	h4 = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, c, e0, h3)
	a = m.M
	e2 = h4
cL:
	if 0 <= e2 {
		goto cM
	}
	n = y
	p = 2133
	goto b
cK:
	h5 = m.G5
	h6 = m.Env.PyObject_SetAttr(m, c, e0, h5)
	a = m.M
	e2 = h6
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = m.Env.PyObject_VectorcallMethod(m, h8, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if al == 0 {
		e6 = m.G1
		Fn9467(m, e6+45766, 2134, e6+2593)
		a = m.M
		W = y
		X = 0
		goto p
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e7 {
		goto aN
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e8
	if e8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e9 = m.G5
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < fa {
		W = y
		X = e9
		goto p
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = fa + 1
	W = y
	X = fb
	goto p
}
func Fn10000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, eG, b, d, bi, bj, e, bk, bl, eH, aK, aL, bm, bn, bo, eI int32
	var eJ, t, bp, bq, br, bs, bt, bu, bv, bw, al, bx, P, by, bz, bA int32
	var bB, eK, aM, eL, ab, bC, am, eM, eN, eO, bD, bE, bF, eP, eQ, eR int32
	var aN, aO, E, eS, eT, bG, aP, Q, eU, eV, bH, bI, eW, bJ, F, eX int32
	var bK, eY, eZ, aQ, e0, e1, e2, e3, bL, aR, bM, f, bN, bO, bP, bQ int32
	var bR, bS, bT, e4, e5, bU, bV, aS, bW, e6, aT, an, bX, e7, bY, ao int32
	var bZ, b0, ac, e8, e9, fa, fb, b1, aU, b2, b3, b4, fc, fd, fe, ap int32
	var b5, ad, b6, ae, b7, aV, aW, aX, b8, b9, aq, k, ca, cb, cc, cd int32
	var ff, fg, ar, G, af, fh, ag, fi, ce, fj, fk, cf, cg, g, c, j int32
	var ch, ci, cj, ck, cl, fl, cm, fm, cn, fn, fo, aY, ah, aZ, as, fp int32
	var a0, co, fq, fr, cp, cq, fs, R, ft, fu, cr, a1, ai, p, cs, ct int32
	var cu, cv, fv, fw, fx, fy, fz, fA, fB, a2, a3, fC, a4, S, T, fD int32
	var cw, fE, fF, a5, fG, fH, fI, fJ, cx, a6, w, cy, cz, cA, cB, cC int32
	var cD, a7, fK, cE, cF, H, fL, cG, cH, fM, fN, cI, cJ, h, fO, cK int32
	var cL, I, cM, cN, cO, at, fP, cP, J, fQ, au, a8, cQ, cR, cS, cT int32
	var U, aj, cU, cV, cW, i, cX, cY, cZ, c0, c1, c2, c3, ak, fR, a9 int32
	var K, fS, c4, ba, c5, bb, c6, fT, av, l, n, c7, c8, fU, fV, aw int32
	var c9, da, db, dc, ax, dd, de, df, dg, dh, di, dj, fW, dk, fX, dl int32
	var fY, dm, V, W, X, Y, fZ, dn, f0, f1, f2, do, f3, f4, f5, f6 int32
	var o, dp, dq, dr, ds, f7, f8, f9, ga, gb, bc, dt, du, gc, bd, dv int32
	var ay, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, az, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, gd, ge, dW, gf int32
	var gg, gh, gi, Z, dX, dY, dZ, d0, d1, gj, gk, be, d2, d3, aa, x int32
	var y, z, bf, bg, d4, d5, bh, gl, gm, gn, gp, gq, d6, q, r, s int32
	var d7, d8, d9, ea, L, aA, N, aB, aC, aD, aE, aF, eb, ec, aG, ed int32
	var ee, ef, eg, aH, eh, ei, ej, ek, el, A, B, u, C, v, em, en int32
	var eo, ep, eq, er, es, et, aI, eu, ev, ew, ex, ey, ez, eA, aJ, gr int32
	var gs, gt, eB, eC, eD, eE, eF, O int32
	var gu int64
	_, _, _, _, _ = eO, fb, fe, gq, gt
	D = 0
	eG = m.G0
	b = eG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == D {
		O = D
		goto d
	}
	bi = 1
	if bi < l2 {
		goto az
	}
	bj = bi
aA:
	e = m.Env.PyTuple_FromArray(m, l1+4, bj+-1)
	a = m.M
	if e != 0 {
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		O = D
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl == 0 {
		eA = D
		goto K
	}
	O = D
d:
	m.G0 = b + 128
	return O
b:
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto L
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto M
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	eF = m.G1
	Fn9872(m, eF+4092, 380, eF+2403)
	a = m.M
	O = D
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 4111
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 89434
	gr = m.G13
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, aJ+88888, b+80)
	a = m.M
	goto b
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = eA
	goto d
aB:
	eH = m.G1
	gu = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gu
	if l3 == 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto b
	}
	if aK == 0 {
		goto O
	}
	if l2 == 0 {
		goto aC
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bm + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
aC:
	bn = 1
	if l2 < bn {
		goto aE
	}
	bo = bn
aF:
	eI = m.G1
	eJ = Fn9955(m, l3, l1+l2<<2, b+104, d, b+100, bo, aK, eI+4111, 1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eJ < 0 {
		goto aG
	}
	if 0 < l2 {
		P = t
		goto g
	}
	bp = (1 - l2) & 7
	if bp == 0 {
		bu = l2
		goto aH
	}
	bq = l2
	br = bp
aI:
	if t == 0 {
		goto N
	}
	bs = bq + 1
	bt = br + -1
	if bt != 0 {
		bq = bs
		br = bt
		goto aI
	}
	bu = bs
aH:
	if uint32(l2+6) < 7 {
		P = t
		goto g
	}
	bv = bu + -1
aJ:
	if t == 0 {
		goto N
	}
	bw = bv + 8
	if bw != 0 {
		bv = bw
		goto aJ
	}
	P = t
g:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
aL:
	bB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[109])))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[110])))
	eL = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aM, eL)
	a = m.M
	if ab == 0 {
		goto aM
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	E = ab
aO:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = m.G21
	if eS != eT {
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	Q = e
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eV = m.G9
	if eU != eV {
		goto aS
	}
	bH = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bH == 0 {
		goto h
	}
	F = bH
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eX)+64))
	if bK == 0 {
		goto aU
	}
	eY = m.G1
	eZ = m.Env.Py_EnterRecursiveCall(m, eY+9520)
	a = m.M
	if eZ != 0 {
		goto i
	}
	aQ = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, E, Q, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aQ == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	f = aQ
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e4 = m.G21
	if bT == e4 {
		goto aX
	}
	e5 = m.G20
	if bT != e5 {
		goto aY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU != 3 {
		ac = bU
		goto S
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bW {
		aT = bV
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = e6
aZ:
	an = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		bY = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = e7
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bZ + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	aV = an
	aW = ao
	aX = aS
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = aV
	c = aW
	j = aX
j:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	fl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[111])))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cn == cl {
		goto a2
	}
	fn = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, P, cm)
	a = m.M
	aY = fn
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	ah = 0
	aZ = 382
	if aY == ah {
		aa = ah
		goto e
	}
	as = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	if as == 0 {
		aa = ah
		goto e
	}
	fp = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[112])))
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		cp = a0
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[112])))
	cp = fr
a4:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		R = as
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
	fs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = fs
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = j
	ft = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fu = m.G21
	if ft != fu {
		goto a6
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	ai = g
a8:
	p = m.Env.PyNumber_Add(m, R, ai)
	a = m.M
	if p == 0 {
		aa = ah
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fv = m.G5
	if c != fv {
		goto a9
	}
	fw = m.G1
	fx = m.G13
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	m.Env.PyErr_SetString(m, fy, fw+48097)
	a = m.M
	fz = m.G5
	x = p
	y = 0
	z = fz
c:
	L = x
	aA = g
	N = y
	aB = 0
	aC = z
	aD = aZ
	aE = j
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aF == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	if L == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto o
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	if N == 0 {
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto p
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	el = m.G1
	Fn9872(m, el+4092, aD, el+2403)
	a = m.M
	A = aA
	B = 0
	u = aB
	C = aC
	v = aE
f:
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	eo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eo {
		goto aa
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ep
	if ep != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if v == 0 {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eq {
		goto q
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = er
	if er != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < es {
		goto r
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = et
	if et != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aI == 0 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto s
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		O = B
		goto d
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		O = B
		goto d
	}
	eA = B
	goto K
az:
	bj = l2
	goto aA
ac:
	L = d7
	aA = e
	N = d8
	aB = d9
	aC = d
	aD = ea
	aE = 0
	goto k
a:
	d7 = q
	d8 = r
	d9 = 0
	ea = s
	goto ac
h:
	d6 = 0
	q = d6
	r = d6
	s = 381
	goto a
aM:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto ad
	}
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bF, eQ)
	a = m.M
	if eR != 0 {
		goto ba
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	q = aN
	r = aN
	s = 381
	goto a
aG:
	if t == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	if bE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 4111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 89434
	eM = m.G13
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, am+88888, b)
	a = m.M
	goto b
O:
	if l2 < 1 {
		goto bb
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	P = al
	goto g
aE:
	bo = l2
	goto aF
ad:
	aO = Fn9879(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	if aO == 0 {
		goto h
	}
	E = aO
	goto aO
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aP:
	aP = m.Env.PySequence_Tuple(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	if aP == 0 {
		goto h
	}
	Q = aP
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	eW = m.G9
	bJ = Fn9866(m, eW, b+108, -2147483647)
	a = m.M
	if bJ != 0 {
		F = bJ
		goto aT
	}
	q = 0
	r = bI
	s = 381
	goto a
ae:
	q = F
	r = bM
	s = 381
	goto a
aU:
	aR = m.Env.PyObject_Call(m, E, Q, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	if aR != 0 {
		f = aR
		goto aW
	}
	bM = 0
	goto ae
i:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	bM = bL
	goto ae
aV:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 != 0 {
		goto i
	}
	e1 = m.G1
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetString(m, e3, e1+36487)
	a = m.M
	goto i
t:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		goto af
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	bh = 0
	gl = Fn9965(m)
	a = m.M
	if gl == bh {
		goto bd
	}
	q = G
	r = bh
	s = aq
	goto a
aY:
	aq = 381
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto be
	}
	ca = 0
	q = ca
	r = ca
	s = aq
	goto a
bf:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b5 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b5 + 1
bg:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b6 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6 + 1
bh:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		aV = ad
		aW = ae
		aX = ap
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7 + 1
	aV = ad
	aW = ae
	aX = ap
	goto T
S:
	if ac < 4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	e8 = m.G1
	e9 = m.G38
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, e8+88972, b+32)
	a = m.M
	b1 = 0
	q = b1
	r = b1
	s = 381
	goto a
aX:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b0 == 3 {
		goto bf
	}
	ac = b0
	goto S
bi:
	aU = 0
	b2 = 381
	if !(aU <= ac) {
		q = 0
		r = aU
		s = b2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	b3 = m.G1
	if ac == 1 {
		goto bj
	}
	b4 = 18628
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + b4
	fc = m.G38
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, b3+37992, b+48)
	a = m.M
	q = 0
	r = aU
	s = b2
	goto a
bj:
	b4 = 89434
	goto bk
be:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	G = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if G == 0 {
		bf = cd
		bg = ff + 18628
		goto t
	}
	af = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	fh = m.G1
	if af == 0 {
		bf = 1
		bg = fh + 89434
		goto t
	}
	ag = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	fi = m.G1
	if ag == 0 {
		bf = 2
		bg = fi + 18628
		goto t
	}
	ce = 0
	fj = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fk = Fn9964(m, fj, 3)
	a = m.M
	if !(ce <= fk) {
		d7 = G
		d8 = k
		d9 = ce
		ea = aq
		goto ac
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cf {
		g = af
		c = ag
		j = G
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	if cg != 0 {
		g = af
		c = ag
		j = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = af
	c = ag
	j = G
	goto j
a2:
	fo = m.Env.PyObject_GetAttr(m, P, cm)
	a = m.M
	aY = fo
	goto a3
e:
	x = 0
	y = aa
	z = c
	goto c
a6:
	a1 = m.Env.PySequence_Tuple(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	if a1 == 0 {
		aa = ah
		goto e
	}
	ai = a1
	goto a8
a9:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = m.G9
	if fA != fB {
		goto bl
	}
	a2 = m.Env.PyDict_Copy(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	if a2 != 0 {
		S = a2
		goto ah
	}
bm:
	x = p
	y = 0
	z = c
	goto c
ah:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fD)+64))
	if cw == 0 {
		goto bn
	}
	fE = m.G1
	fF = m.Env.Py_EnterRecursiveCall(m, fE+9520)
	a = m.M
	if fF != 0 {
		goto u
	}
	a5 = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, T, p, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	w = a5
bp:
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	fK = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[113])))
	H = m.Env.X_PyType_Lookup(m, cE, cF)
	a = m.M
	if H == a7 {
		goto bq
	}
	fL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fL)+136))
	if cG != 0 {
		goto br
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		h = H
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cH + 1
	h = H
al:
	fO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[114])))
	I = m.Env.X_PyType_Lookup(m, cK, cL)
	a = m.M
	if I == 0 {
		goto bs
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+136))
	if cN != 0 {
		goto bt
	}
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cO + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	cP = cM
	J = I
bv:
	fQ = m.G28
	if cP == fQ {
		goto bw
	}
	U = 0
	aj = J
	cU = b + 108
	cV = -2147483648
bx:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	i = Fn9866(m, aj, cU, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	if U == cW {
		goto v
	}
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto v
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	if i == c1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c2 {
		goto an
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	a9 = fR
by:
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	if K == 0 {
		goto bz
	}
	fS = m.G5
	if K != fS {
		goto bA
	}
bz:
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if c4 != 0 {
		a9 = c4
		goto by
	}
	ba = 0
	av = ba
	l = ba
	n = ba
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c7 + 1
bC:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	aw = m.Env.PyObject_VectorcallMethod(m, fV, b+104, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto ao
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = db
	if aw == db {
		goto bD
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = av
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	if ax == dd {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < di {
		goto z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	fW = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[116])))
	fX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if dl != 0 {
		goto bE
	}
	fY = m.Env.PyObject_Call(m, h, dk, int32(0))
	a = m.M
	Z = fY
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if Z != 0 {
		goto bF
	}
	dZ = 0
	L = dZ
	aA = g
	N = dZ
	aB = i
	aC = c
	aD = aZ
	aE = j
	goto k
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	fC = m.G9
	a4 = Fn9866(m, fC, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	if a4 == a3 {
		x = p
		y = a3
		z = c
		goto c
	}
	S = a4
	goto ah
bn:
	a6 = m.Env.PyObject_Call(m, T, p, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if a6 == 0 {
		goto bm
	}
	w = a6
	goto bp
u:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	x = p
	y = cx
	z = c
	goto c
bo:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto u
	}
	fH = m.G1
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+36487)
	a = m.M
	goto u
br:
	cI = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, H, w, cE)
	a = m.M
	if cI != 0 {
		h = cI
		goto al
	}
	cJ = 0
	x = cJ
	y = cJ
	z = c
	goto c
bq:
	fM = m.G4
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetObject(m, fN, cF)
	a = m.M
	x = 0
	y = a7
	z = c
	goto c
w:
	be = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		aa = be
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		aa = be
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = 0
	y = be
	z = c
	goto c
bs:
	gj = m.G4
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	m.Env.PyErr_SetObject(m, gk, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto w
bt:
	at = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, I, w, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if at == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cP = fP
	J = at
	goto bv
bw:
	au = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cQ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cQ + 1
bG:
	cR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cS {
		goto ar
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cT
	if cT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	U = a8
	aj = au
	cU = b + 104
	cV = 1
	goto bx
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c5 + 1
bI:
	bb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = c6 + 1
bJ:
	fT = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	av = K
	l = bb
	n = fT
	goto bB
bE:
	gd = m.G1
	ge = m.Env.Py_EnterRecursiveCall(m, gd+9520)
	a = m.M
	if ge != 0 {
		goto as
	}
	dW = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, h, dk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dW != 0 {
		Z = dW
		goto ap
	}
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf != 0 {
		goto as
	}
	gg = m.G1
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+36487)
	a = m.M
as:
	Z = 0
	goto ap
bD:
	dm = m.G1
	Fn9872(m, dm+4092, 383, dm+2403)
	a = m.M
	Fn9967(m, ak, b+116, b+124, b+120)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	Y = m.Env.PyTuple_FromArray(m, b+104, int32(3))
	a = m.M
	if Y == 0 {
		goto A
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if dn != 0 {
		goto bK
	}
	f0 = m.Env.PyObject_Call(m, h, Y, int32(0))
	a = m.M
	o = f0
at:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto au
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dr {
		goto av
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ds
	if ds != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	if o == 0 {
		goto A
	}
	f7 = m.G11
	if o == f7 {
		goto aw
	}
	f8 = m.G12
	if o == f8 {
		goto aw
	}
	f9 = m.G5
	if o != f9 {
		goto bL
	}
aw:
	ga = m.G11
	bc = base.B2i32(o == ga)
bM:
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		goto ax
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	if bc < 0 {
		goto A
	}
	if bc != 0 {
		goto bN
	}
	gc = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9895(m, gc, V, W, X)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
A:
	dv = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = av
	if ay == 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if l == 0 {
		goto C
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dy {
		goto C
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	dA = 0
	if n == dA {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto D
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	L = 0
	aA = g
	N = dA
	aB = i
	aC = c
	aD = aZ
	aE = j
	goto k
bN:
	if V == 0 {
		goto E
	}
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dD {
		goto E
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dE
	if dE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	if W == dF {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dI
	if X == dI {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	dL = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = av
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	if az == dM {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	if l == 0 {
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if n == 0 {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	dT = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < dU {
		A = g
		B = dT
		u = i
		C = c
		v = j
		goto f
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU + 1
	A = g
	B = dV
	u = i
	C = c
	v = j
	goto f
bK:
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+9520)
	a = m.M
	if f2 != 0 {
		goto ay
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, h, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		o = do
		goto at
	}
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 != 0 {
		goto ay
	}
	f4 = m.G1
	f5 = m.G16
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+36487)
	a = m.M
ay:
	o = 0
	goto at
bL:
	gb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bc = gb
	goto bM
bF:
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d0 {
		A = g
		B = aw
		u = i
		C = c
		v = j
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d1
	if d1 != 0 {
		A = g
		B = aw
		u = i
		C = c
		v = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	A = g
	B = aw
	u = i
	C = c
	v = j
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	gm = m.G1
	gn = m.G38
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, gm+37992, b+64)
	a = m.M
	q = G
	r = bh
	s = aq
	goto a
}
func Fn10528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hU, b, cV, hV, b1, b2, cW, b3, cX, hW, hX, V, hY, cY, hZ, cZ int32
	var bl, c0, h0, bm, c1, bn, c2, b4, av, c3, h1, c4, h2, c5, b5, h3 int32
	var bo, c6, aw, h4, c7, c8, h5, h6, h7, c9, da, bp, db, dc, dd, ax int32
	var bq, b6, c, de, h8, D, h9, b7, ia, df, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, ay, j, io, b8, br, bs, ip, iq, ir, dg int32
	var o, b9, is, it, dh, iu, iv, di, dj, dk, dl, dm, dn, do, dp, ca int32
	var iw, k, dq, bt, dr, ds, ix, dt, du, dv, W, cb, az, aA, cc, dw int32
	var iy, dx, dy, dz, iz, dA, dB, dC, dD, dE, dF, dG, iA, iB, aB, dH int32
	var dI, dJ, iC, iD, iE, dK, cd, dL, J, dM, ce, dN, dO, dP, aC, dQ int32
	var d, dR, iF, iG, dS, dT, dU, dV, cf, bu, iH, dW, dX, iI, cg, iJ int32
	var aD, dY, dZ, iK, iL, iM, iN, iO, d0, t, iP, d1, iQ, d2, iR, iS int32
	var u, iT, d3, d4, iU, d5, iV, d6, iW, iX, l, iY, d7, d8, iZ, d9 int32
	var i0, ea, i1, ch, i2, i3, eb, ec, ed, ee, ci, ef, i4, i5, i6, i7 int32
	var i8, i9, eg, ja, eh, cj, ei, ej, jb, ek, jc, ck, jd, aE, el, em int32
	var je, jf, jg, jh, ji, en, v, jj, eo, jk, ep, jl, jm, w, eq, cl int32
	var er, es, jn, jo, cm, cn, et, eu, ev, ew, ex, aF, X, ey, jp, jq int32
	var bv, ez, eA, eB, eC, jr, js, eD, jt, eE, ju, Y, eF, jv, co, jw int32
	var aG, eG, eH, jx, jy, jz, jA, jB, eI, x, jC, jD, cp, cq, eJ, eK int32
	var eL, eM, eN, aH, Z, eO, eP, eQ, eR, eS, eT, eU, cr, bw, eV, eW int32
	var eX, eY, eZ, n, cs, bx, e0, K, p, jE, jF, e1, jG, ct, e2, cu int32
	var e3, e4, cv, cw, e5, e6, jH, jI, jJ, e7, e8, e9, fa, fb, fc, fd int32
	var by, fe, jK, ff, fg, aI, jL, jM, fh, fi, fj, fk, fl, L, fm, jN int32
	var aJ, jO, jP, jQ, jR, jS, y, fn, fo, jT, jU, cx, jV, jW, jX, aK int32
	var fp, fq, fr, fs, ft, aL, jY, jZ, fu, r, fv, fw, fx, j0, j1, j2 int32
	var j3, fy, fz, fA, fB, fC, cy, j4, j5, fD, j6, j7, aM, cz, fE, fF int32
	var fG, aN, fH, j8, cA, j9, aO, fI, fJ, ka, kb, kc, fK, z, kd, fL int32
	var ke, fM, kf, kg, A, cB, fN, fO, kh, fP, ki, fQ, kj, kk, aa, fR int32
	var fS, fT, fU, bz, cC, kl, km, kn, fV, fW, ko, kp, ab, fX, fY, fZ int32
	var cD, kq, kr, s, f0, f1, ks, kt, ku, kv, f2, f3, f4, f5, f6, bA int32
	var kw, kx, E, ky, kz, cE, cF, f7, f8, f9, ga, gb, aP, cG, gc, aQ int32
	var gd, ge, gf, kA, kB, aR, gg, gh, cH, gi, gj, gk, aS, gl, gm, gn int32
	var gp, cI, F, G, gq, H, gr, gs, gt, kC, cJ, kD, aT, gu, gv, kE int32
	var kF, kG, gw, B, kH, gx, kI, gy, kJ, kK, C, gz, gA, kL, kM, cK int32
	var cL, gB, gC, gD, gE, ac, aU, gF, gG, N, gH, gI, gJ, gK, gL, kN int32
	var cM, kO, cN, gM, gN, bB, q, aV, aW, kP, kQ, gO, gP, O, gQ, gR int32
	var kR, kS, kT, gS, gT, gU, gV, gW, cO, gX, bC, ad, bD, gY, gZ, g0 int32
	var g1, g2, cP, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, bE int32
	var bF, bG, aX, bH, bI, bJ, bK, hf, hg, bL, bM, bN, bO, bP, bQ, bR int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, ae, af, ag, ah, ai, aj, ak, cQ, cR, cS, cT, cU, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, hz, hA, a6, a7, a8, a9, ba, bb, bc, bS int32
	var bT, bU, bV, bW, bX, bY, hB, hC, al, am, an, ao, ap, aq, P, Q int32
	var R, S, T, U, hD, hE, bd, be, bf, bg, bh, bi, hF, hG, hH, e int32
	var f, g, h, i, hI, ar, as, I, at, au, hJ, hK, hL, hM, hN, hO int32
	var bZ, hP, hQ, b0, hR, hS, bj, bk int32
	var kU, hT int64
	_, _, _, _ = h4, h7, jL, jZ
	hU = m.G0
	b = hU - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	cV = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	kU = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kU
	if l3 == 0 {
		goto I
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 <= -1 {
		goto c
	}
	if b1 == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aY
	default:
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 38421
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 18628
	h4 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto a0
	}
	c7 = aw + 4318
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	if l2 < 0 {
		goto a2
	}
	c8 = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	h5 = m.G13
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, aw+88888, b)
	a = m.M
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bp == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dc
	if dc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
n:
	dd = m.G1
	Fn10439(m, dd+38404, 5, dd+2030)
	a = m.M
	bj = 0
	bk = b
h:
	m.G0 = bk + 64
	return bj
o:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
a4:
	h8 = m.G5
	if c == h8 {
		goto a5
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if h9&24 == 0 {
		goto a6
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ia = m.G10
	if b7 != ia {
		goto a7
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		j = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = df + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = ib
p:
	if ay != 0 {
		j = ay
		goto L
	}
	hF = c
	hG = 13
a8:
	hH = 0
	e = hH
	f = b
	g = hH
	h = hF
	i = hG
a:
	hI = m.G1
	Fn10439(m, hI+38404, i, hI+2030)
	a = m.M
	ar = 0
	as = e
	I = f
	at = g
	au = h
M:
	if au == 0 {
		goto q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hJ {
		goto q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hK
	if hK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	if as == 0 {
		goto r
	}
	hL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hL {
		goto r
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hM
	if hM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	if at == 0 {
		goto s
	}
	hN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hN {
		goto s
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hO
	if hO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if bZ == 0 {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hP {
		goto t
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hQ
	if hQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if b0 == 0 {
		bj = ar
		bk = I
		goto h
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hR {
		bj = ar
		bk = I
		goto h
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hS
	if hS != 0 {
		bj = ar
		bk = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bj = ar
	bk = I
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	b6 = ax
	c = bq
	goto o
a9:
	if V == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
I:
	switch l2 {
	case 0:
		goto ba
	case 1:
		b4 = 0
		goto N
	case 2:
		goto bb
	default:
		goto aZ
	}
J:
	hW = m.G1
	hX = Fn10529(m, l3, l1+l2<<2, b+48, b+32, l2, b1, hW+38421)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if hX < 0 {
		goto a9
	}
	if V != 0 {
		bl = V
		goto bc
	}
	hY = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < cY {
		goto bd
	}
	hZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hZ))) = cY + 1
bd:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	bl = cZ
bc:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c0 != 0 {
		b6 = c0
		c = bl
		goto o
	}
	h0 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[119])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c1 {
		ax = bm
		bq = bl
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c1 + 1
	ax = bm
	bq = bl
	goto i
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	goto J
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cW + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b2
	goto K
O:
	h3 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[119])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c6 {
		ax = bo
		bq = b5
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c6 + 1
	ax = bo
	bq = b5
	goto i
ba:
	h1 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < c4 {
		goto bg
	}
	h2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h2))) = c4 + 1
bg:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5
	b5 = c5
	goto O
N:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = c3 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	if b4 != 0 {
		b6 = b4
		c = av
		goto o
	}
	b5 = av
	goto O
bb:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c2 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn
	b4 = bn
	goto N
a0:
	c7 = aw + 5029
	goto a1
a2:
	c8 = 0
	goto a3
d:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	e = be
	f = bf
	g = bg
	h = bh
	i = bi
	goto a
e:
	hD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hD {
		e = Q
		f = R
		g = S
		h = T
		i = U
		goto a
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hE
	if hE != 0 {
		e = Q
		f = R
		g = S
		h = T
		i = U
		goto a
	}
	bd = P
	be = Q
	bf = R
	bg = S
	bh = T
	bi = U
	goto d
f:
	if al == 0 {
		e = am
		f = an
		g = ao
		h = ap
		i = aq
		goto a
	}
	P = al
	Q = am
	R = an
	S = ao
	T = ap
	U = aq
	goto e
P:
	hB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hB {
		al = bS
		am = bT
		an = bU
		ao = bV
		ap = bW
		aq = bX
		goto f
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hC
	if hC != 0 {
		al = bS
		am = bT
		an = bU
		ao = bV
		ap = bW
		aq = bX
		goto f
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	al = bS
	am = bT
	an = bU
	ao = bV
	ap = bW
	aq = bX
	goto f
j:
	if bc == 0 {
		al = a6
		am = a7
		an = a8
		ao = a9
		ap = ba
		aq = bb
		goto f
	}
	bS = a6
	bT = a7
	bU = a8
	bV = a9
	bW = ba
	bX = bb
	bY = bc
	goto P
u:
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hz {
		a6 = aY
		a7 = a0
		a8 = a1
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		goto j
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA
	if hA != 0 {
		a6 = aY
		a7 = a0
		a8 = a1
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		goto j
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	a6 = aY
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	goto j
v:
	cU = 0
	aY = cU
	aZ = cQ
	a0 = cR
	a1 = b
	a2 = cU
	a3 = cS
	a4 = cT
	a5 = cU
	goto u
g:
	if af == 0 {
		a6 = ae
		a7 = ag
		a8 = b
		a9 = ah
		ba = ai
		bb = aj
		bc = ak
		goto j
	}
	aY = ae
	aZ = af
	a0 = ag
	a1 = b
	a2 = ah
	a3 = ai
	a4 = aj
	a5 = ak
	goto u
bj:
	ae = bE
	af = bF
	ag = bG
	ah = bH
	ai = bI
	aj = bJ
	ak = 0
	goto g
Q:
	ae = hs
	af = ht
	ag = hv
	ah = hu
	ai = hw
	aj = hx
	ak = hy
	goto g
R:
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	hs = hk
	ht = hl
	hu = hm
	hv = hn
	hw = ho
	hx = hp
	hy = hq
	goto Q
S:
	hh = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hh <= 1073741823 {
		goto bk
	}
	hs = bL
	ht = bM
	hu = bN
	hv = bO
	hw = bP
	hx = bQ
	hy = 0
	goto Q
w:
	hf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hf {
		goto T
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hg
	if hg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if bK == 0 {
		goto bj
	}
	bL = bE
	bM = bF
	bN = bH
	bO = bG
	bP = bI
	bQ = bJ
	bR = bK
	goto S
U:
	he = 0
	bE = he
	bF = he
	bG = g8
	aX = g9
	bH = ha
	bI = hb
	bJ = hc
	bK = hd
	goto w
V:
	g8 = g3
	g9 = g4
	ha = g5
	hb = g6
	hc = g7
	hd = 0
	goto U
W:
	cP = 0
	bE = g0
	bF = cP
	bG = g1
	aX = d
	bH = cP
	bI = c
	bJ = g2
	bK = cP
	goto w
k:
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto X
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	bE = n
	bF = bC
	bG = 0
	aX = d
	bH = 0
	bI = c
	bJ = 16
	bK = bD
	goto w
x:
	gX = 0
	bC = gX
	ad = cO
	bD = gX
	goto k
Y:
	kP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kQ = m.G21
	if kP != kQ {
		goto bl
	}
	gO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gO {
		O = q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gO + 1
	O = q
Z:
	gQ = 0
	gR = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[120])))
	kS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[121])))
	kT = m.Env.PyDict_SetItem(m, kR, kS, O)
	a = m.M
	if gQ <= kT {
		goto bm
	}
	g8 = q
	g9 = O
	ha = aV
	hb = aW
	hc = 32
	hd = gQ
	goto U
y:
	e0 = b + 52
	K = cs
	p = 0
bn:
	if bx != 0 {
		goto bo
	}
	jE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jF = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jE != jF {
		goto bp
	}
	if e1 <= K {
		goto l
	}
	jG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(jG+K<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if e2 < 1073741824 {
		e4 = e2
		cv = ct
		goto aa
	}
	cw = ct
ab:
	gq = K + 1
	H = cw
bq:
	if p == 0 {
		goto z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gr {
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gs
	if gs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	gt = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[120])))
	cJ = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[122])))
	kD = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cJ, kD)
	a = m.M
	if aT == 0 {
		goto br
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gu {
		B = aT
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gu + 1
	B = aT
ac:
	kH = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[123])))
	kI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if gy == 0 {
		goto bs
	}
	kJ = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, B, gx)
	a = m.M
	C = kJ
bt:
	if C != 0 {
		goto bu
	}
	bC = B
	ad = H
	bD = 0
	goto k
ad:
	g3 = eW
	g4 = eX
	g5 = 0
	g6 = eY
	g7 = eZ
	goto V
a5:
	dX = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[120])))
	cg = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[122])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iI, cg, iJ)
	a = m.M
	if aD == 0 {
		goto bv
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dY {
		t = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dY + 1
	t = aD
ae:
	iP = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[124])))
	iQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if d2 == 0 {
		goto bw
	}
	iR = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, t, d1)
	a = m.M
	u = iR
bx:
	iT = m.G5
	if u != 0 {
		goto by
	}
	eb = t
	ec = iT
	ed = 27
bz:
	ee = 0
	P = eb
	Q = ee
	R = b
	S = ee
	T = ec
	U = ed
	goto e
a6:
	dQ = 0
	d = m.Env.PyList_New(m, dQ)
	a = m.M
	if d != 0 {
		goto bA
	}
	e = dQ
	f = b
	g = 0
	h = c
	i = 16
	goto a
L:
	io = m.G1
	b8 = 13
	br = 0
	bs = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bs == br {
		cQ = j
		cR = br
		cS = c
		cT = b8
		goto v
	}
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[125])))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ir = m.G10
	if iq == ir {
		o = bs
		goto bB
	}
	dg = Fn10530(m, bs, ip)
	a = m.M
	if dg == 0 {
		cQ = j
		cR = br
		cS = c
		cT = b8
		goto v
	}
	o = dg
bB:
	b9 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = is
	it = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	dh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	iu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	di = iu + iv + 39
	dj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dk = 25
	dl = 31
	dm = 2
	dn = 7
	do = dj<<(uint(dk)%32)>>(uint(dl)%32) + int32(uint32(dj)>>(uint(dm)%32))&dn | (dh<<(uint(dk)%32)>>(uint(dl)%32) + int32(uint32(dh)>>(uint(dm)%32))&dn)
	dp = 4
	if do < dp {
		goto bC
	}
	ca = dp
bD:
	iw = *(*int32)(unsafe.Add(a, uint32(b9+595136+ca<<2)))
	k = m.Env.PyUnicode_New(m, di, iw)
	a = m.M
	if k != 0 {
		goto bE
	}
	dq = 0
	aY = dq
	aZ = j
	a0 = br
	a1 = b
	a2 = dq
	a3 = c
	a4 = b8
	a5 = o
	goto u
a7:
	ic = m.G26
	if b7 == ic {
		id = m.G26
		ie = *(*int32)(unsafe.Add(a, uint32(id)+44))
		ig = m.T0[ie].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		ay = ig
		goto p
	}
	ih = m.G27
	if b7 == ih {
		ii = m.G27
		ij = *(*int32)(unsafe.Add(a, uint32(ii)+44))
		ik = m.T0[ij].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		ay = ik
		goto p
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[125])))
	in = m.Env.PyObject_Format(m, D, im)
	a = m.M
	ay = in
	goto p
bE:
	bt = ca >> 1
	dr = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if dr&32 == 0 {
		goto bF
	}
	if dr&64 != 0 {
		goto bG
	}
	ds = 28
bH:
	dt = k + ds
bI:
	du = int32(base.Ui32(int32(2147483647)) >> (uint(bt) % 32))
	if du < di {
		goto af
	}
	dv = 0
	W = dv
	cb = dv
bJ:
	az = *(*int32)(unsafe.Add(a, uint32(b+48+cb)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if aA == 0 {
		dA = W
		goto bK
	}
	if du-aA < W {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if cc&32 == 0 {
		goto bL
	}
	if cc&64 != 0 {
		goto bM
	}
	dw = 28
bN:
	dx = az + dw
bO:
	if int32(uint32(cc)>>2)&7 != int32(1)<<(uint(bt)%32) {
		goto bP
	}
	dy = aA << (uint(bt) % 32)
	if dy == 0 {
		goto ag
	}
	base.MemoryCopy(m, int32(int64(dt)+int64(W<<(uint(bt)%32))), dx, dy)
ag:
	dA = aA + W
bK:
	dB = cb + 4
	if dB != 16 {
		W = dA
		cb = dB
		goto bJ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto ah
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dE {
		goto ai
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	iA = m.G13
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	aB = Fn10447(m, iB, b+44, -2147483647)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto aj
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	dJ = 11
	if aB != 0 {
		goto bQ
	}
	e = dG
	f = b
	g = 0
	h = c
	i = dJ
	goto a
bC:
	ca = do
	goto bD
bF:
	ix = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dt = ix
	goto bI
bG:
	ds = 20
	goto bH
bQ:
	ce = 0
	Fn10473(m, aB, ce, ce)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dN <= 1073741823 {
		goto bR
	}
	e = ce
	f = b
	g = 0
	h = c
	i = dJ
	goto a
ak:
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if dK <= 1073741823 {
		goto bS
	}
	cd = 0
	ae = cd
	af = j
	ag = cd
	ah = cd
	ai = c
	aj = 13
	ak = o
	goto g
af:
	iC = m.G1
	iD = m.G23
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	m.Env.PyErr_SetString(m, iE, iC+39618)
	a = m.M
	goto ak
bL:
	iy = *(*int32)(unsafe.Add(a, uint32(az)+28))
	dx = iy
	goto bO
bM:
	dw = 20
	goto bN
bP:
	dz = 0
	iz = m.Env.PyUnicode_CopyCharacters(m, k, W, az, dz, aA)
	a = m.M
	if iz < dz {
		goto ak
	}
	goto ag
bS:
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	J = 0
	dM = 13
	if dL == J {
		hk = J
		hl = j
		hm = J
		hn = J
		ho = c
		hp = dM
		hq = o
		hr = k
		goto R
	}
	ae = J
	af = j
	ag = J
	ah = J
	ai = c
	aj = dM
	ak = o
	goto g
bR:
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dO
	dP = 11
	aC = 0
	if dO == aC {
		bd = aB
		be = aC
		bf = b
		bg = aC
		bh = c
		bi = dP
		goto d
	}
	e = aC
	f = b
	g = aC
	h = c
	i = dP
	goto a
bA:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = m.G20
	if dR == iF {
		goto bT
	}
	iG = m.G21
	if dR != iG {
		goto bU
	}
bT:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		n = c
		cs = dS
		bx = dS
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dT + 1
	dU = 0
	n = c
	cs = dU
	bx = dU
	goto y
bU:
	dV = 16
	cf = 0
	bu = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bu == cf {
		eW = cf
		eX = d
		eY = c
		eZ = dV
		goto ad
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	if dW != 0 {
		n = bu
		cs = -1
		bx = dW
		goto y
	}
	g0 = bu
	g1 = cf
	g2 = dV
	goto W
al:
	hF = eV
	hG = 27
	goto a8
bv:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bV
	}
	iK = m.G15
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.G5
	iN = m.Env.PyErr_GivenExceptionMatches(m, dZ, iL)
	a = m.M
	if iN == 0 {
		eV = iM
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	iO = m.G5
	d0 = Fn10446(m, cg)
	a = m.M
	if d0 == 0 {
		eV = iO
		goto al
	}
	t = d0
	goto ae
bw:
	iS = m.Env.PyObject_GetAttr(m, t, d1)
	a = m.M
	u = iS
	goto bx
am:
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	jb = m.G5
	if cj != jb {
		Y = cj
		goto m
	}
	ek = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[120])))
	ck = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[128])))
	jd = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, jc, ck, jd)
	a = m.M
	if aE == 0 {
		goto bW
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		v = aE
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = el + 1
	v = aE
ao:
	jj = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[129])))
	jk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if ep == 0 {
		goto bX
	}
	jl = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, v, eo)
	a = m.M
	w = jl
bY:
	eq = m.G5
	if w != 0 {
		goto bZ
	}
	cl = 0
	bL = cl
	bM = cl
	bN = eq
	bO = cl
	bP = eq
	bQ = 29
	bR = v
	goto S
b0:
	eg = 0
	ja = m.G5
	eh = m.Env.PyObject_Call(m, l, d9, eg)
	a = m.M
	if eh != 0 {
		cj = eh
		goto am
	}
	P = l
	Q = eg
	R = b
	S = 0
	T = ja
	U = 27
	goto e
b1:
	ci = 0
	ef = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, l, d9, ci)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ef != 0 {
		cj = ef
		goto am
	}
	i4 = m.G5
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto b2
	}
	P = l
	Q = ci
	R = b
	S = 0
	T = i4
	U = ch
	goto e
by:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto ap
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	iU = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[130])))
	iV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if d6 == 0 {
		goto b3
	}
	iW = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, u, d5)
	a = m.M
	l = iW
b4:
	iY = m.G5
	if l != 0 {
		goto b5
	}
	eW = 0
	eX = u
	eY = iY
	eZ = 27
	goto ad
b3:
	iX = m.Env.PyObject_GetAttr(m, u, d5)
	a = m.M
	l = iX
	goto b4
b5:
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		goto aq
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	iZ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[131])))
	i0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(i0)+64))
	if ea == 0 {
		goto b0
	}
	i1 = m.G1
	ch = 27
	i2 = m.G5
	i3 = m.Env.Py_EnterRecursiveCall(m, i1+9520)
	a = m.M
	if i3 == 0 {
		goto b1
	}
	eb = l
	ec = i2
	ed = ch
	goto bz
b2:
	i6 = m.G1
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+36487)
	a = m.M
	i9 = m.G5
	P = l
	Q = ci
	R = b
	S = 0
	T = i9
	U = ch
	goto e
A:
	e = 0
	f = b
	g = bw
	h = bw
	i = 29
	goto a
m:
	eF = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[120])))
	co = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[132])))
	jw = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jv, co, jw)
	a = m.M
	if aG == 0 {
		goto b6
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		x = aG
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eG + 1
	x = aG
ar:
	jC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jD = m.G28
	if jC == jD {
		goto b7
	}
	eN = b + 52
	aH = x
	Z = 0
	eO = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	eP = Fn10447(m, aH, eN, eO)
	a = m.M
	if Z == 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto B
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eS {
		goto as
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eT
	if eT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
as:
	eU = m.G5
	if eP != 0 {
		q = eP
		aV = Y
		aW = eU
		goto Y
	}
	cr = eU
at:
	e = 0
	f = b
	g = Y
	h = cr
	i = 30
	goto a
bW:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto b9
	}
	je = m.G15
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.G5
	jh = m.Env.PyErr_GivenExceptionMatches(m, em, jf)
	a = m.M
	if jh == 0 {
		bw = jg
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	ji = m.G5
	en = Fn10446(m, ck)
	a = m.M
	if en == 0 {
		bw = ji
		goto A
	}
	v = en
	goto ao
bX:
	jm = m.Env.PyObject_GetAttr(m, v, eo)
	a = m.M
	w = jm
	goto bY
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	jn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jo = m.G28
	if jn == jo {
		goto ca
	}
	ex = b + 52
	aF = w
	X = 0
	ey = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jq
	bv = Fn10447(m, aF, ex, ey)
	a = m.M
	if X == 0 {
		goto C
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		goto C
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	eB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eB {
		goto av
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eC
	if eC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
av:
	jr = m.G5
	if bv == 0 {
		bw = jr
		goto A
	}
	js = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < eD {
		Y = bv
		goto m
	}
	jt = m.G5
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = eE
	if eE != 0 {
		Y = bv
		goto m
	}
	ju = m.G5
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
	Y = bv
	goto m
ca:
	cm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	et = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < et {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = et + 1
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eu {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eu + 1
cd:
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	ex = b + 48
	aF = cm
	X = cn
	ey = 2
	goto cb
b6:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto ce
	}
	jx = m.G15
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.G5
	jA = m.Env.PyErr_GivenExceptionMatches(m, eH, jy)
	a = m.M
	if jA == 0 {
		cr = jz
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	jB = m.G5
	eI = Fn10446(m, co)
	a = m.M
	if eI == 0 {
		cr = jB
		goto at
	}
	x = eI
	goto ar
b7:
	cp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eJ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eJ + 1
cf:
	eK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eK {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eK + 1
cg:
	eL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	eN = b + 48
	aH = cp
	Z = cq
	eO = 3
	goto b8
b:
	e = F
	f = b
	g = 0
	h = d
	i = G
	goto a
D:
	F = 0
	G = cI
	goto b
ch:
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto ay
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fx
	if fx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	j0 = m.G11
	if r == j0 {
		goto az
	}
	j1 = m.G12
	if r == j1 {
		goto az
	}
	j2 = m.G5
	if r != j2 {
		goto ci
	}
az:
	j3 = m.G11
	fA = base.B2i32(r == j3)
cj:
	fB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fB {
		goto aA
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fC
	if fC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	if fA != 0 {
		goto ck
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	fD = 18
	j6 = m.G13
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	aM = Fn10447(m, j7, b+52, -2147483647)
	a = m.M
	if aM == cy {
		F = cy
		G = fD
		goto b
	}
	cz = 0
	Fn10473(m, aM, cz, cz)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fE {
		F = cz
		G = fD
		goto b
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fF
	fG = 18
	aN = 0
	if fF == aN {
		bd = aM
		be = aN
		bf = b
		bg = aN
		bh = d
		bi = fG
		goto d
	}
	e = aN
	f = b
	g = aN
	h = d
	i = fG
	goto a
aB:
	g3 = fv
	g4 = y
	g5 = 0
	g6 = d
	g7 = 17
	goto V
cl:
	jY = m.G5
	jZ = Fn10456(m, y, jY, b+48)
	a = m.M
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fu)
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if r != 0 {
		goto ch
	}
	fv = fu
	goto aB
E:
	fp = 17
	fq = m.G1
	Fn10439(m, fq+21350, fp, fq+2030)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fr {
		cI = fp
		goto D
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fs
	ft = 17
	aL = 0
	if fs == aL {
		bd = aK
		be = aL
		bf = b
		bg = aL
		bh = d
		bi = ft
		goto d
	}
	e = aL
	f = b
	g = aL
	h = d
	i = ft
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fm {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fm + 1
cm:
	jN = m.G2
	aJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[134])))
	jP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[135])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[136])))
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[137])))
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[138])))
	y = Fn10532(m, jO, jN+5756, jP, L, jQ, jR, jS)
	a = m.M
	if y == 0 {
		aK = L
		goto E
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto aD
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aD:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	jU = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(jU)
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if jT == cx {
		goto cl
	}
	jV = m.G1
	jW = m.G38
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	m.Env.PyErr_SetString(m, jX, jV+39158)
	a = m.M
	fv = cx
	goto aB
cn:
	fl = 0
	if p == fl {
		goto co
	}
	cO = p
	goto x
l:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e7 {
		goto aE
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	if e8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aE:
	if p == 0 {
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e9 {
		goto F
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fa
	if fa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	fd = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[139])))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[140])))
	if fe < 1 {
		goto aG
	}
	jK = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if jK != 16 {
		goto aG
	}
	ff = m.G1
	fg = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[140]))) = fg
	aI = *(*int32)(unsafe.Add(a, uint32(ff+845652+fg<<2)+776))
	hT = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = hT
	*(*int64)(unsafe.Add(a, uint32(aI))) = hT
	jL = m.Env.PyObject_Init(m, aI, by)
	a = m.M
	m.Env.PyObject_GC_Track(m, aI)
	a = m.M
	L = aI
	goto aC
bo:
	e5 = m.T0[bx].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if e5 != 0 {
		gq = K
		H = e5
		goto bq
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto l
	}
	jH = m.G37
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = Fn10462(m, e6, jI)
	a = m.M
	if jJ == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(cv))) = e4 + 1
	cw = cv
	goto ab
bp:
	if e1 <= K {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n+16+K<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < e3 {
		cw = cu
		goto ab
	}
	e4 = e3
	cv = cu
	goto aa
aG:
	jM = *(*int32)(unsafe.Add(a, uint32(by)+152))
	fh = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, by, 0)
	a = m.M
	if fh != 0 {
		L = fh
		goto aC
	}
	fi = m.G5
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < fj {
		aK = fi
		goto E
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = fj + 1
	aK = fk
	goto E
co:
	g0 = n
	g1 = fl
	g2 = 16
	goto W
aH:
	al = gm
	am = 0
	an = b
	ao = gn
	ap = d
	aq = gp
	goto f
ci:
	fy = 0
	fz = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fy <= fz {
		fA = fz
		goto cj
	}
	gm = r
	gn = fy
	gp = 17
	goto aH
ck:
	fH = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[120])))
	cA = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[122])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, j8, cA, j9)
	a = m.M
	if aO == 0 {
		goto cp
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fI {
		z = aO
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI + 1
	z = aO
aI:
	kd = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[141])))
	ke = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fM == 0 {
		goto cq
	}
	kf = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, z, fL)
	a = m.M
	A = kf
cr:
	if A != 0 {
		goto cs
	}
	cB = 0
	bS = cB
	bT = cB
	bU = b
	bV = cB
	bW = d
	bX = 23
	bY = z
	goto P
aJ:
	F = 0
	G = 23
	goto b
cp:
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ == 0 {
		goto ct
	}
	ka = m.G15
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fJ, kb)
	a = m.M
	if kc == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fK = Fn10446(m, cA)
	a = m.M
	if fK == 0 {
		goto aJ
	}
	z = fK
	goto aI
cq:
	kg = m.Env.PyObject_GetAttr(m, z, fL)
	a = m.M
	A = kg
	goto cr
cs:
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aK:
	kh = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[142])))
	ki = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fQ == 0 {
		goto cu
	}
	kj = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, A, fP)
	a = m.M
	aa = kj
cv:
	if aa != 0 {
		goto cw
	}
	cQ = A
	cR = 0
	cS = d
	cT = 23
	goto v
cu:
	kk = m.Env.PyObject_GetAttr(m, A, fP)
	a = m.M
	aa = kk
	goto cv
cw:
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aL
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fT = b + 52
	fU = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[143])))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[144])))
	if cC != kl {
		goto cx
	}
	fV = 24
cy:
	fW = *(*int32)(unsafe.Add(a, uint32(bz+fV)))
	if fW == 0 {
		goto aM
	}
	ko = m.T0[fW].(func(*base.Module, int32, int32, int32, int32) int32)(m, bz, fT, -2147483646, 0)
	a = m.M
	ab = ko
cz:
	fX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fX {
		goto aN
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fY
	if fY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	fZ = 23
	if ab == 0 {
		cI = fZ
		goto D
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	s = Fn10447(m, kr, b+52, -2147483647)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	if s == 0 {
		F = cD
		G = fZ
		goto b
	}
	ks = m.G11
	if s == ks {
		goto aP
	}
	kt = m.G12
	if s == kt {
		goto aP
	}
	ku = m.G5
	if s != ku {
		goto cA
	}
aP:
	kv = m.G11
	f4 = base.B2i32(s == kv)
cB:
	f5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f5 {
		goto aQ
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f6
	if f6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	if f4 != 0 {
		goto cC
	}
	bA = 24
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[146])))
	E = Fn10432(m, kx)
	a = m.M
	if E == 0 {
		F = cD
		G = bA
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kz = m.G28
	if ky == kz {
		goto cD
	}
	gb = -2147483647
	aP = E
	cG = 0
	gc = e0
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	aQ = Fn10447(m, aP, gc, gb)
	a = m.M
	Fn10420(m, cG)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gd {
		goto aR
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ge
	if ge != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aR:
	if aQ == 0 {
		cI = bA
		goto D
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	kA = m.G38
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	aR = Fn10447(m, kB, b+52, -2147483647)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gg {
		goto aS
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gh
	if gh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aS:
	if aR == 0 {
		F = gf
		G = bA
		goto b
	}
	cH = 0
	Fn10473(m, aR, cH, cH)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gi {
		F = cH
		G = bA
		goto b
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gj
	gk = 24
	aS = 0
	if gj == aS {
		bd = aR
		be = aS
		bf = b
		bg = aS
		bh = d
		bi = gk
		goto d
	}
	e = aS
	f = b
	g = aS
	h = d
	i = gk
	goto a
aM:
	kp = m.Env.PyObject_VectorcallDict(m, bz, fT, int32(-2147483646), int32(0))
	a = m.M
	ab = kp
	goto cz
cx:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+85)))
	if km&8 == 0 {
		goto aM
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	fV = kn
	goto cy
cA:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto cB
	}
	gm = s
	gn = f2
	gp = 23
	goto aH
cC:
	gl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gl + 1
cF:
	q = d
	aV = 0
	aW = d
	goto Y
cD:
	cE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f7 + 1
cG:
	f8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f8 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f8 + 1
cH:
	f9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f9 {
		goto aT
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ga
	if ga != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	gb = 2
	aP = cE
	cG = cF
	gc = b + 48
	goto cE
br:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto cI
	}
	kE = m.G15
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, gv, kF)
	a = m.M
	if kG == 0 {
		cO = H
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	gw = Fn10446(m, cJ)
	a = m.M
	if gw == 0 {
		cO = H
		goto x
	}
	B = gw
	goto ac
bs:
	kK = m.Env.PyObject_GetAttr(m, B, gx)
	a = m.M
	C = kK
	goto bt
bu:
	gz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gz {
		goto aU
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gA
	if gA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	kL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kM = m.G28
	if kL == kM {
		goto cJ
	}
	ac = 0
	aU = C
	gF = e0
	gG = -2147483647
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	N = Fn10447(m, aU, gF, gG)
	a = m.M
	if ac == 0 {
		goto G
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gH {
		goto G
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gI
	if gI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	gJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gJ {
		goto aV
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gK
	if gK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aV:
	gL = 0
	if N != 0 {
		goto cL
	}
	bC = gL
	ad = H
	bD = 0
	goto k
cJ:
	cK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gB {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gB + 1
cM:
	gC = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gC {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gC + 1
cN:
	gD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gD {
		goto aW
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gE
	if gE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	ac = cL
	aU = cK
	gF = b + 48
	gG = 2
	goto cK
cL:
	kN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kN <= cM {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cM + 1
	kO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kO+cM<<2))) = N
	bB = 0
H:
	if bB == 0 {
		K = gq
		p = H
		goto bn
	}
	bC = gL
	ad = H
	bD = N
	goto k
cO:
	cN = m.Env.PyList_Append(m, d, N)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gM {
		bB = cN
		goto H
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gN
	if gN != 0 {
		bB = cN
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bB = cN
	goto H
bl:
	gP = m.Env.PySequence_Tuple(m, q)
	a = m.M
	if gP != 0 {
		O = gP
		goto Z
	}
	e = q
	f = b
	g = aV
	h = aW
	i = 32
	goto a
bm:
	gS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gS {
		goto aX
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gT
	if gT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	gU = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if !(gV <= 1073741823) {
		ar = gU
		as = q
		I = b
		at = aV
		au = aW
		goto M
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = gV + 1
	ar = gW
	as = q
	I = b
	at = aV
	au = aW
	goto M
bk:
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hi
	hj = 0
	if hi != 0 {
		ae = bL
		af = bM
		ag = bO
		ah = bN
		ai = bP
		aj = bQ
		ak = hj
		goto g
	}
	hk = bL
	hl = bM
	hm = bN
	hn = bO
	ho = bP
	hp = bQ
	hq = hj
	hr = bR
	goto R
}
