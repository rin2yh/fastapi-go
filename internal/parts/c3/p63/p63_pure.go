//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p62"
	"unsafe"
)

func Fn278(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+96938)
	return b
}
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm + 18272
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm + 21920
	gX = m.G12
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, bm+104287, c+16)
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
	Fn1817(m, gT+18243, 523, gT+1609)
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bN + 18272
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bN + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bN + 21920
	jq = m.G12
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, bN+104287, c+48)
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
	Fn1817(m, gv+18243, bF, gv+1609)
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
	g1 = Fn1956(m, l3, c6, c+96, bY, c+72, l2, bl, g0+18272, bY)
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
	gW = Fn1956(m, l3, c6, c+96, bU, c+72, l2, bl, gV+18272, bU)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 16426
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, di+104538, c)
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
	ho = Fn1981(m, l, aS, b+124, b+120, b+116, aT)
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
	h7 = m.G9
	if u == h7 {
		goto af
	}
	h8 = m.G10
	if u == h8 {
		goto af
	}
	h9 = m.G5
	if u != h9 {
		goto by
	}
af:
	ia = m.G9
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
	ib = m.G27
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
	hj = m.G31
	if dr == hj {
		goto ai
	}
	hk = m.G32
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
	hf = m.G11
	hg = m.G1
	if dj == hf {
		goto bG
	}
	dk = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[7])))
	hh = m.G33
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
	hu = m.G9
	if h == hu {
		goto al
	}
	hv = m.G10
	if h == hv {
		goto al
	}
	hw = m.G5
	if h != hw {
		goto bJ
	}
al:
	hx = m.G9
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
	hr = m.G16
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
	cb = Fn1820(m, ca)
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
	hA = m.G9
	if s == hA {
		goto ap
	}
	hB = m.G10
	if s == hB {
		goto ap
	}
	hC = m.G5
	if s != hC {
		goto bQ
	}
ap:
	hD = m.G9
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
	hE = m.G50
	ai = Fn1810(m, hE, b+100, -2147483647, bp)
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
	hX = m.G23
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn1842(m, eA, hY)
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
	hI = m.G50
	aq = Fn1810(m, hI, b+100, -2147483647, aY)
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
	hG = m.G49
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
	hU = m.G23
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = Fn1842(m, ev, hV)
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
	hN = m.G9
	if t == hN {
		goto aB
	}
	hO = m.G10
	if t == hO {
		goto aB
	}
	hP = m.G5
	if t != hP {
		goto b2
	}
aB:
	hQ = m.G9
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
	h2 = m.G16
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
	cq = Fn1820(m, cp)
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
	ic = m.G28
	if cs != ic {
		goto cb
	}
	id = m.G28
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
	ih = m.G29
	if cs == ih {
		ii = m.G29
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
	iF = m.G12
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	au = Fn1810(m, iG, b+100, -2147483647, cw)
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
	iv = m.G9
	if A == iv {
		goto aO
	}
	iw = m.G10
	if A == iw {
		goto aO
	}
	ix = m.G5
	if A != ix {
		goto cf
	}
aO:
	iy = m.G9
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
	ir = m.G29
	if ct == ir {
		goto p
	}
	is = m.G28
	if ct != is {
		goto ch
	}
	if e == a4 {
		goto Q
	}
	goto p
ch:
	it = m.G27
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
	iJ = m.G29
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
	Fn1853(m, au, a6, a6, a6)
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
	fq = Fn2004(m, ah, e)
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
	iU = Fn1973(m, iT)
	a = m.M
	a9 = iU
	goto r
ci:
	iQ = m.G28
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
	iL = m.G9
	if C == iL {
		goto aV
	}
	iM = m.G10
	if C == iM {
		goto aV
	}
	iN = m.G5
	if C != iN {
		goto cu
	}
aV:
	iO = m.G9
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
	i6 = m.G27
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
	bb = Fn1960(m, b+96, 4, jl+jm+46, fT<<(uint(fU)%32)>>(uint(fV)%32)+int32(uint32(fT)>>(uint(fW)%32))&fX|(fS<<(uint(fU)%32)>>(uint(fV)%32)+int32(uint32(fS)>>(uint(fW)%32))&fX))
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
	i7 = m.G28
	if cS != i7 {
		goto cA
	}
	i8 = m.G28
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
	jb = m.G29
	if cS == jb {
		jc = m.G29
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
	jn = m.G12
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	aw = Fn1810(m, jo, b+92, -2147483647, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	Fn1787(m, f2)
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
	Fn1853(m, aw, bc, bc, bc)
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
func Fn2283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 30119
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 21920
	gI = m.G12
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, a0+104287, b)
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
	Fn2089(m, gD+30096, 316, gD+1200)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 30119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 21920
	iC = m.G12
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, by+104287, b+32)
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
	g1 = m.G21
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
	g2 = Fn2085(m, av, cK, cM)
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
	Fn2089(m, gq+30096, aR, gq+1200)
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
	gM = Fn2217(m, l3, cm, b+56, b+72, l2, aZ, gL+30119)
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
	gH = Fn2217(m, l3, cm, b+56, b+72, l2, aZ, gG+30119)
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
	ih = m.G22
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
	ij = Fn2230(m, Y, G)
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
	Fn2089(m, bp+30096, v, bp+1200)
	a = m.M
	Fn2227(m, a1, b+84, b+88, b+92)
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
	g3 = m.G36
	if bN == g3 {
		goto N
	}
	if cA&134217728 != 0 {
		goto N
	}
	g4 = m.G36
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
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cE, gY)
	a = m.M
	if gZ == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cF = Fn2092(m, bO)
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
	hi = m.G22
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
	hb = m.G16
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
	bU = Fn2092(m, bT)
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
	hh = m.G21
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
	am = Fn2085(m, ay, dc, db)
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
	hk = Fn2230(m, S, z)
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
	Fn2089(m, a8+30096, 322, a8+1200)
	a = m.M
	Fn2227(m, aw, b+92, b+88, b+84)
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
	hy = m.G21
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
	hu = m.G16
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, dI, hv)
	a = m.M
	if hw == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dJ = Fn2092(m, b0)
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
	hC = m.G16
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
	b4 = Fn2092(m, b3)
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
	A = Fn2082(m, hG)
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
	hM = m.G21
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
	hN = Fn2085(m, V, bf, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2065(m, hO)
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
	Fn2126(m, aF, b8, b8)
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
	hZ = m.G9
	if f == hZ {
		goto aM
	}
	h0 = m.G10
	if f == h0 {
		goto aM
	}
	h1 = m.G5
	if f != h1 {
		goto ch
	}
aM:
	h2 = m.G9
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
	eZ = Fn2265(m, X, f)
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
	B = Fn2082(m, h8)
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
	ie = m.G21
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
	Fn2065(m, b9)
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
	Fn2126(m, aH, fi, fi)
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
	it = m.G16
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
	fQ = Fn2092(m, ch)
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
	iB = m.G21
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
	aP = Fn2085(m, Z, br, bq)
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
	Fn2126(m, aP, f4, f4)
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
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 43114
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 21920
	h1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a5
	}
	dG = a2 + 5130
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	if l2 < 2 {
		goto a7
	}
	dH = 3
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH
	h2 = m.G12
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_Format(m, h3, a2+104287, b)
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
	Fn7064(m, hT+43064, 224, hT+1233)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq + 43114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq + 21920
	kE = m.G12
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, cq+104287, b+32)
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
	Fn7064(m, hj+43064, cm, hj+1233)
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
	hW = Fn7174(m, l3, l1+l2<<2, b+80, b+64, l2, cv, hV+43114)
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
	dG = a2 + 5883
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
	Fn7064(m, hr+43064, aW, hr+1233)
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
	Fn7064(m, eT+43064, 225, eT+1233)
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
	h7 = m.G16
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dK, h8)
	a = m.M
	if h9 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dL = Fn7108(m, cD)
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
	iB = m.G21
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
	I = Fn7091(m, a6, ek, el)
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
	q = Fn7091(m, iD, b+84, -2147483647)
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
	ie = m.G9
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
	it = m.G16
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, d4, iu)
	a = m.M
	if iv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	d5 = Fn7108(m, cH)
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
	iE = m.G32
	if er == iE {
		goto bL
	}
	iF = m.G31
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
	iI = m.G10
	y = iI
	z = 0
	r = Q
	A = b7
H:
	if a7 != 0 {
		goto bO
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iK = m.G32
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
	iM = m.G23
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = Fn7098(m, eE, iN)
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
	b9 = Fn7194(m, r, aw, 1)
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
	iR = m.G9
	if 1073741823 < eR {
		y = iR
		z = R
		r = b9
		A = b8
		goto H
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eS
	iS = m.G9
	if eS != 0 {
		y = iS
		z = R
		r = b9
		A = b8
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	iT = m.G9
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
	iW = m.G16
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, eW, iX)
	a = m.M
	if iY == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eX = Fn7108(m, cQ)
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
	i5 = m.G9
	if C == i5 {
		goto aA
	}
	i6 = m.G10
	if C == i6 {
		goto aA
	}
	i7 = m.G5
	if C != i7 {
		goto bX
	}
aA:
	i8 = m.G9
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
	n = Fn7091(m, S, b+84, -2147483647)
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
	ju = m.G27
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
	jn = m.G16
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, fi, jo)
	a = m.M
	if jp == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	fj = Fn7108(m, cT)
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
	jv = m.G28
	if cV != jv {
		goto cj
	}
	jw = m.G28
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
	jz = m.G29
	if cV == jz {
		jA = m.G29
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
	jJ = m.G16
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
	fw = Fn7108(m, cX)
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
	jR = m.G27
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
	o = Fn7091(m, K, b+84, -2147483647)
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
	jS = m.G27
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
	j7 = *(*int32)(unsafe.Add(a, uint32(fO+454576+c2<<2)))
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
	jT = m.G28
	if cZ != jT {
		goto cF
	}
	jU = m.G28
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
	jX = m.G29
	if cZ == jX {
		jY = m.G29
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
	kg = m.G30
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	m.Env.PyErr_SetString(m, kh, kf+47128)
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
	kk = m.G16
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, gg, kl)
	a = m.M
	if km == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	gh = Fn7108(m, c8)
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
	kC = m.G21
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
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, gq, ku)
	a = m.M
	if kv == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	gr = Fn7108(m, c9)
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
	ky = m.G16
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, gu, kz)
	a = m.M
	if kA == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gv = Fn7108(m, da)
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
func Fn10058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9 + 7884
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9 + 104833
	gS = m.G12
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a9+104287, b+16)
	a = m.M
e:
	gG = m.G1
	Fn9920(m, gG+7875, 416, gG+1941)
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
	Fn9920(m, gp+7875, ah, gp+1941)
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
	gM = Fn9995(m, l3, l1+l2<<2, b+72, bG, b+68, l2, bE, gL+7884, bG)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 7884
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 104833
	gN = m.G12
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, a6+104287, b+48)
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
	hl = m.G32
	if dz == hl {
		goto bd
	}
	hm = m.G31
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
	hp = m.G32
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
	jn = m.G9
	if g == jn {
		goto ah
	}
	jo = m.G10
	if g == jo {
		goto ah
	}
	jp = m.G5
	if g != jp {
		goto bi
	}
ah:
	jq = m.G9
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
	jt = m.G9
	if y == jt {
		goto aj
	}
	ju = m.G10
	if y == ju {
		goto aj
	}
	jv = m.G5
	if y != jv {
		goto bl
	}
aj:
	jw = m.G9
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
	g0 = m.G12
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
	hi = m.G12
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	ax = Fn9916(m, hj, b+76, -2147483647)
	a = m.M
	if ax == b2 {
		bd = b2
		goto O
	}
	ay = 0
	hk = m.G5
	Fn9951(m, ax, ay, ay, hk)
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
	Fn9920(m, bW+7875, 430, bW+1941)
	a = m.M
	Fn10024(m, a8, b+92, b+88, b+84)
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
	hf = m.G27
	if he == hf {
		al = bc
		goto bH
	}
	dr = Fn10059(m, bc, hd)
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
	hr = m.G23
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = Fn9940(m, dK, hs)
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
	hE = m.G32
	if d0 == hE {
		goto bQ
	}
	hF = m.G31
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
	hI = m.G32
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
	hN = m.G28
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
	iS = m.G32
	if fe == iS {
		goto bZ
	}
	iT = m.G31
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
	iW = m.G32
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
	i5 = m.G9
	if x == i5 {
		goto aM
	}
	i6 = m.G10
	if x == i6 {
		goto aM
	}
	i7 = m.G5
	if x != i7 {
		goto b6
	}
aM:
	i8 = m.G9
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
	hK = m.G23
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = Fn9940(m, eb, hL)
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
	hU = m.G29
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
	hQ = m.G28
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
		h0 = Fn10005(m, r, f)
		a = m.M
		c = h0
		goto aF
	}
cj:
	h1 = Fn10006(m, r, f)
	a = m.M
	c = h1
	goto aF
bY:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = m.G29
	if aG != h2 {
		goto ck
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h3 = m.G29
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
	iK = m.G9
	if G == iK {
		goto aT
	}
	iL = m.G10
	if G == iL {
		goto aT
	}
	iM = m.G5
	if G != iM {
		goto co
	}
aT:
	iN = m.G9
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
	iI = m.G35
	if eS != iI {
		goto j
	}
	iJ = Fn10060(m, d, c)
	a = m.M
	e = iJ
	goto a
b:
	e = 0
	goto a
ck:
	ib = m.G28
	if aG != ib {
		goto cr
	}
	if d == c {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = m.G28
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
	h4 = m.G28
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
	h6 = m.G9
	if E == h6 {
		goto aU
	}
	h7 = m.G10
	if E == h7 {
		goto aU
	}
	h8 = m.G5
	if E != h8 {
		goto cz
	}
aU:
	h9 = m.G9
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
	in = m.G27
	if aG != in {
		goto cB
	}
	if d == c {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = m.G27
	if io != ip {
		goto j
	}
	iq = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(iq == 0)
	goto a
cs:
	ig = m.G29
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
	ii = m.G9
	if F == ii {
		goto aV
	}
	ij = m.G10
	if F == ij {
		goto aV
	}
	ik = m.G5
	if F != ik {
		goto cH
	}
aV:
	il = m.G9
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
	ir = m.G35
	if aG != ir {
		goto cJ
	}
	if d == c {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = m.G35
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
	iC = m.G36
	if aG != iC {
		goto j
	}
	if d == c {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = m.G36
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
	ix = m.G36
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
	jk = m.G12
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, jj+61493, b)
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
	iY = m.G23
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = Fn9940(m, fn, iZ)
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
func Fn11972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, fU, b, bt, a4, a5, bu, a6, bv, a7, bw, fV, fW, bx, fX, by int32
	var fY, bz, aA, fZ, a8, f0, aB, bA, a9, ba, bB, bb, bC, f1, bD, f2 int32
	var bE, aa, f3, bF, bG, f4, f5, f6, h, f7, f8, f9, c, f, bH, ga int32
	var bI, bJ, bK, gb, bL, gc, bM, gd, ge, k, gf, gg, gh, gi, bN, bO int32
	var bP, bQ, bR, bc, gj, gk, bS, gl, gm, ab, aC, bT, bU, bV, bW, gn int32
	var bX, gp, bY, gq, gr, l, gs, gt, gu, gv, bZ, b0, b1, b2, b3, bd int32
	var gw, gx, b4, gy, gz, ac, aD, b5, b6, be, b7, b8, b9, ca, gA, cb int32
	var gB, gC, cc, cd, ce, cf, cg, gD, ch, gE, gF, ci, aE, cj, gG, bf int32
	var gH, ad, ck, cl, gI, gJ, gK, cm, v, gL, cn, gM, co, gN, gO, cp int32
	var cq, cr, cs, gP, ct, gQ, cu, gR, gS, w, cv, gT, bg, gU, ae, cw int32
	var cx, gV, gW, gX, cy, B, cz, cA, cB, cC, cD, cE, gY, cF, gZ, cG int32
	var g0, g1, x, cH, g2, bh, g3, af, cI, cJ, g4, g5, g6, cK, C, D int32
	var cL, cM, cN, cO, g7, cP, g8, cQ, g9, ha, cR, cS, cT, cU, hb, cV int32
	var hc, cW, hd, he, n, aF, hf, hg, hh, hi, cX, cY, cZ, c0, c1, hj int32
	var c2, hk, c3, hl, hm, y, c4, hn, bi, ho, ag, c5, c6, hp, hq, hr int32
	var c7, E, F, c8, c9, da, db, dc, hs, dd, ht, de, hu, hv, df, dg int32
	var dh, di, hw, dj, hx, dk, hy, hz, o, hA, hB, hC, hD, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, hE, du, hF, hG, dv, hH, dw, dx, dy, hI int32
	var dz, hJ, dA, hK, hL, p, dB, hM, hN, aG, hO, hP, hQ, hR, hS, hT int32
	var t, dC, dD, dE, dF, dG, dH, hU, bj, hV, ah, dI, dJ, hW, hX, hY int32
	var dK, G, u, dL, dM, dN, dO, ai, g, hZ, dP, h0, dQ, h1, h2, q int32
	var dR, h3, h4, h5, h6, dS, dT, dU, dV, dW, h7, h8, h9, ia, dX, dY int32
	var bk, ib, ic, z, id, ie, bl, bm, dZ, d0, d1, d2, bn, aj, d3, d4 int32
	var ig, ih, ak, d5, d6, bo, d7, d8, d9, ii, ea, ij, eb, ik, il, r int32
	var im, in, io, ip, ec, ed, ee, ef, eg, iq, eh, ir, ei, is, it, i int32
	var ej, iu, ek, iv, el, iw, ix, R, iy, iz, aH, em, en, eo, ep, eq int32
	var er, es, et, iA, eu, iB, ev, iC, iD, s, ew, ex, ey, iE, iF, H int32
	var ez, bp, eA, eB, eC, iG, eD, iH, eE, iI, iJ, eF, eG, eH, eI, eJ int32
	var iK, iL, aI, eK, eL, eM, eN, iM, eO, iN, eP, iO, iP, iQ, iR, eQ int32
	var iS, eR, iT, eS, iU, iV, j, eT, eU, iW, iX, al, eV, eW, iY, iZ int32
	var aJ, eX, eY, eZ, e0, e1, e2, e3, e4, i0, e5, i1, e6, i2, i3, i4 int32
	var i5, e7, e8, i6, i7, A, i8, i9, bq, br, e9, fa, fb, fc, fd, am int32
	var fe, bs, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, aK, aL, aM, fu, an, ao, ap, aq, ar, aN, aO, aP, aQ, aR, aS int32
	var fv, fw, I, J, K, L, N, as, at, au, av, aw, fx, fy, S, T int32
	var U, V, W, X, Y, Z, fz, fA, O, P, Q, fB, fC, aT, aU, aV int32
	var d, e, fD, ax, ay, fE, fF, aW, fG, fH, aX, fI, fJ, aY, fK, fL int32
	var fM, aZ, ja, jb, jc, a0, fN, fO, a1, fP, fQ, a2, fR, fS, fT, az int32
	var jd, je int64
	var jf, jg float64
	_, _, _ = f3, f6, jc
	a3 = 0
	fU = m.G0
	b = fU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bt = m.G1
	jd = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = je
	if l3 == a3 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto p
	}
	if a4 == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 50566
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21920
	f3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aI
	}
	bF = aa + 5130
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto aK
	}
	bG = 3
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	f4 = m.G12
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, aa+104287, b)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 == 0 {
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fP {
		goto q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fQ
	if fQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2 == 0 {
		goto r
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fR {
		goto r
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fS
	if fS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
r:
	fT = m.G1
	Fn11626(m, fT+50550, 1829, fT+2932)
	a = m.M
	az = 0
h:
	m.G0 = b + 96
	return az
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a0 == 0 {
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		goto g
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fO
	if fO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 50566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 21920
	ja = m.G12
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, aZ+104287, b+32)
	a = m.M
	goto p
c:
	f7 = m.G5
	f8 = m.G10
	f9 = m.G9
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bH = base.B2i32(h == f9) | (base.B2i32(h == f8) | base.B2i32(h == f7))
	if bH != 1 {
		goto aM
	}
	ga = m.G9
	bK = base.B2i32(h == ga)
aN:
	if bK == 0 {
		goto D
	}
	gb = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[88])))
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if bM == 0 {
		goto aO
	}
	gd = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, f, bL)
	a = m.M
	k = gd
aP:
	if k != 0 {
		goto aQ
	}
	d = 0
	e = 1830
a:
	fD = m.G1
	Fn11626(m, fD+50550, e, fD+2932)
	a = m.M
	ax = 0
	ay = d
aR:
	if ay == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fE {
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF
	if fF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
t:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aX == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aY == 0 {
		az = ax
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fK {
		az = ax
		goto h
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fL
	if fL != 0 {
		az = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	az = ax
	goto h
y:
	switch l2 + -2 {
	case 0:
		a9 = a3
		goto E
	case 1:
		goto aS
	default:
		goto aH
	}
z:
	fV = m.G1
	fW = Fn11780(m, l3, l1+l2<<2, b+80, b+64, l2, a4, fV+50566)
	a = m.M
	if fW < 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bx != 0 {
		aA = bx
		goto aT
	}
	fX = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < by {
		goto aU
	}
	fY = m.G10
	*(*int32)(unsafe.Add(a, uint32(fY))) = by + 1
aU:
	bz = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	aA = bz
aT:
	if 1 < uint32(l2) {
		h = aA
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fZ == 0 {
		fM = l2
		goto C
	}
	a8 = l2 + 1
	if a8 == 2 {
		h = aA
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b+64+a8<<2)))
	if f0 == 0 {
		fM = a8
		goto C
	}
	h = aA
	goto c
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	goto z
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bv {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bv + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	goto A
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bu + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	goto B
E:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bB + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bC + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	if a9 != 0 {
		h = a9
		goto c
	}
	f1 = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < bD {
		goto a0
	}
	f2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(f2))) = bD + 1
a0:
	bE = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	h = bE
	goto c
aS:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a9 = aB
	goto E
aI:
	bF = aa + 5883
	goto aJ
aK:
	bG = 2
	goto aL
aM:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aN
	}
	d = bI
	e = 1830
	goto a
i:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	d = aT
	e = aU
	goto a
j:
	if Q == 0 {
		d = O
		e = P
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fB {
		d = O
		e = P
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fC
	if fC != 0 {
		d = O
		e = P
		goto a
	}
	aT = O
	aU = P
	aV = Q
	goto i
k:
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fz {
		O = W
		P = X
		Q = Y
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fA
	if fA != 0 {
		O = W
		P = X
		Q = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	O = W
	P = X
	Q = Y
	goto j
d:
	if V == 0 {
		O = S
		P = T
		Q = U
		goto j
	}
	W = S
	X = T
	Y = U
	Z = V
	goto k
v:
	fx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fx {
		S = as
		T = at
		U = av
		V = aw
		goto d
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fy
	if fy != 0 {
		S = as
		T = at
		U = av
		V = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	S = as
	T = at
	U = av
	V = aw
	goto d
b:
	if K == 0 {
		S = I
		T = J
		U = L
		V = N
		goto d
	}
	as = I
	at = J
	au = K
	av = L
	aw = N
	goto v
F:
	fv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fv {
		I = aO
		J = aP
		K = aQ
		L = aR
		N = aS
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fw
	if fw != 0 {
		I = aO
		J = aP
		K = aQ
		L = aR
		N = aS
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	I = aO
	J = aP
	K = aQ
	L = aR
	N = aS
	goto b
e:
	aN = an
	aO = ao
	aP = ap
	aQ = 0
	aR = aq
	aS = ar
	goto F
l:
	fu = 0
	an = aK
	ao = aL
	ap = aM
	aq = fu
	ar = fu
	goto e
D:
	gn = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[74])))
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if bY == 0 {
		goto a2
	}
	gq = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	l = gq
a3:
	if l != 0 {
		goto a4
	}
	d = 0
	e = 1835
	goto a
aO:
	ge = m.Env.PyObject_GetAttr(m, f, bL)
	a = m.M
	k = ge
	goto aP
aQ:
	gf = m.G9
	if k == gf {
		goto G
	}
	gg = m.G10
	if k == gg {
		goto G
	}
	gh = m.G5
	if k != gh {
		goto a5
	}
G:
	gi = m.G9
	bP = base.B2i32(k == gi)
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if bP != 0 {
		goto D
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gk
	bS = 1831
	gl = m.G22
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	ab = Fn11635(m, gm, b+84, -2147483647)
	a = m.M
	if ab == bc {
		d = bc
		e = bS
		goto a
	}
	aC = 0
	Fn11676(m, ab, aC, aC, aC)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		d = aC
		e = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	bV = 0
	bW = 1831
	if bU != 0 {
		d = bV
		e = bW
		goto a
	}
	aT = bV
	aU = bW
	aV = ab
	goto i
a5:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bN <= bO {
		bP = bO
		goto a6
	}
	aK = k
	aL = bN
	aM = 1830
	goto l
a2:
	gr = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	l = gr
	goto a3
a4:
	gs = m.G9
	if l == gs {
		goto I
	}
	gt = m.G10
	if l == gt {
		goto I
	}
	gu = m.G5
	if l != gu {
		goto a7
	}
I:
	gv = m.G9
	b1 = base.B2i32(l == gv)
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if b1 == 0 {
		goto a9
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx
	b4 = 1836
	gy = m.G22
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	ac = Fn11635(m, gz, b+84, -2147483647)
	a = m.M
	if ac == bd {
		d = bd
		e = b4
		goto a
	}
	aD = 0
	Fn11676(m, ac, aD, aD, aD)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b5 {
		d = aD
		e = b4
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6
	be = 0
	b7 = 1836
	if b6 == be {
		aT = be
		aU = b7
		aV = ac
		goto i
	}
	d = be
	e = b7
	goto a
a7:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a8
	}
	aK = l
	aL = bZ
	aM = 1835
	goto l
a9:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[75])))
	ca = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[76])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	if cb == 0 {
		goto ba
	}
	gB = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, b9)
	a = m.M
	cc = gB
bb:
	cd = 0
	if cd <= cc {
		goto bc
	}
	d = cd
	e = 1841
	goto a
ba:
	gC = m.Env.PyObject_SetAttr(m, c, ca, b9)
	a = m.M
	cc = gC
	goto bb
bc:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[75])))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[77])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gD)+76))
	if ch == 0 {
		goto bd
	}
	gE = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, cf)
	a = m.M
	ci = gE
be:
	aE = 0
	if aE <= ci {
		goto bf
	}
	d = aE
	e = 1842
	goto a
bd:
	gF = m.Env.PyObject_SetAttr(m, c, cg, cf)
	a = m.M
	ci = gF
	goto be
bf:
	cj = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[78])))
	bf = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[79])))
	gH = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bf, gH)
	a = m.M
	if ad == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		v = ad
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck + 1
	v = ad
K:
	gL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[80])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gM)+76))
	if co == 0 {
		goto bh
	}
	gN = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, c, cn, v)
	a = m.M
	cp = gN
bi:
	cq = 0
	if cq <= cp {
		goto bj
	}
	aK = v
	aL = cq
	aM = 1844
	goto l
bg:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto L
	}
	gI = m.G16
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, cl, gJ)
	a = m.M
	if gK != 0 {
		goto bk
	}
	d = aE
	e = 1844
	goto a
L:
	cm = Fn11645(m, bf)
	a = m.M
	if cm != 0 {
		v = cm
		goto K
	}
	d = aE
	e = 1844
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
bh:
	gO = m.Env.PyObject_SetAttr(m, c, cn, v)
	a = m.M
	cp = gO
	goto bi
bj:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto M
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	gP = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[81])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if cu == 0 {
		goto bl
	}
	gR = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	w = gR
bm:
	if w != 0 {
		goto bn
	}
	d = 0
	e = 1845
	goto a
bl:
	gS = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	w = gS
	goto bm
bn:
	cv = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[78])))
	bg = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[82])))
	gU = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bg, gU)
	a = m.M
	if ae == 0 {
		goto bo
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		B = ae
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw + 1
	B = ae
N:
	cz = 0
	cA = Fn11801(m, w, B)
	a = m.M
	if cz <= cA {
		goto bp
	}
	fp = w
	fq = cz
	fr = 1845
	fs = B
bq:
	ft = 0
	aN = fp
	aO = fq
	aP = fr
	aQ = fs
	aR = ft
	aS = ft
	goto F
O:
	aK = w
	aL = 0
	aM = 1845
	goto l
bo:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto br
	}
	gV = m.G16
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, cx, gW)
	a = m.M
	if gX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cy = Fn11645(m, bg)
	a = m.M
	if cy == 0 {
		goto O
	}
	B = cy
	goto N
bp:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto Q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if cA == 0 {
		goto m
	}
	gY = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[80])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if cG == 0 {
		goto bs
	}
	g0 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	x = g0
bt:
	if x != 0 {
		goto bu
	}
	d = 0
	e = 1847
	goto a
R:
	fo = 0
	as = fo
	at = fl
	au = fm
	av = fo
	aw = fn
	goto v
S:
	fl = 1847
	fm = x
	fn = 0
	goto R
m:
	hb = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[83])))
	hc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cW == 0 {
		goto bv
	}
	hd = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, f, cV)
	a = m.M
	n = hd
bw:
	aF = 0
	if n != 0 {
		goto bx
	}
	d = aF
	e = 1848
	goto a
bs:
	g1 = m.Env.PyObject_GetAttr(m, c, cF)
	a = m.M
	x = g1
	goto bt
bu:
	cH = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[78])))
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[91])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bh, g3)
	a = m.M
	if af == 0 {
		goto by
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		C = af
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cI + 1
	C = af
T:
	D = Fn11869(m, x, C, 1)
	a = m.M
	if D != 0 {
		goto bz
	}
	fp = C
	fq = 0
	fr = 1847
	fs = x
	goto bq
by:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bA
	}
	g4 = m.G16
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, cJ, g5)
	a = m.M
	if g6 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cK = Fn11645(m, bh)
	a = m.M
	if cK == 0 {
		goto S
	}
	C = cK
	goto T
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cL {
		goto U
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cM
	if cM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto V
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	g7 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[80])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(g8)+76))
	if cQ == 0 {
		goto bB
	}
	g9 = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, c, cP, D)
	a = m.M
	cR = g9
bC:
	cS = 0
	if cS <= cR {
		goto bD
	}
	W = cS
	X = 1847
	Y = 0
	Z = D
	goto k
bB:
	ha = m.Env.PyObject_SetAttr(m, c, cP, D)
	a = m.M
	cR = ha
	goto bC
bD:
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto m
bv:
	he = m.Env.PyObject_GetAttr(m, f, cV)
	a = m.M
	n = he
	goto bw
bx:
	hf = m.G9
	if n == hf {
		goto W
	}
	hg = m.G10
	if n == hg {
		goto W
	}
	hh = m.G5
	if n != hh {
		goto bE
	}
W:
	hi = m.G9
	cZ = base.B2i32(n == hi)
bF:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	if cZ != 0 {
		goto n
	}
	hj = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[80])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if c3 == 0 {
		goto bG
	}
	hl = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	y = hl
bH:
	if y != 0 {
		goto bI
	}
	d = aF
	e = 1849
	goto a
bE:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bF
	}
	S = 0
	T = 1848
	U = cX
	V = n
	goto d
Y:
	fk = 0
	W = fk
	X = fi
	Y = fk
	Z = fj
	goto k
Z:
	fi = 1849
	fj = y
	goto Y
n:
	hw = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[84])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dk == 0 {
		goto bJ
	}
	hy = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	o = hy
bK:
	if o != 0 {
		goto bL
	}
	d = aF
	e = 1851
	goto a
bG:
	hm = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	y = hm
	goto bH
bI:
	c4 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[78])))
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[92])))
	ho = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bi, ho)
	a = m.M
	if ag == 0 {
		goto bM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		E = ag
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5 + 1
	E = ag
aa:
	F = Fn11869(m, y, E, 1)
	a = m.M
	if F != 0 {
		goto bN
	}
	c8 = 0
	an = E
	ao = c8
	ap = 1849
	aq = c8
	ar = y
	goto e
bM:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bO
	}
	hp = m.G16
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, c6, hq)
	a = m.M
	if hr == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c7 = Fn11645(m, bi)
	a = m.M
	if c7 == 0 {
		goto Z
	}
	E = c7
	goto aa
bN:
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	hs = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[80])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ht)+76))
	if de == 0 {
		goto bP
	}
	hu = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, c, dd, F)
	a = m.M
	df = hu
bQ:
	dg = 0
	if dg <= df {
		goto bR
	}
	fl = 1849
	fm = F
	fn = dg
	goto R
bP:
	hv = m.Env.PyObject_SetAttr(m, c, dd, F)
	a = m.M
	df = hv
	goto bQ
bR:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dh {
		goto n
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = di
	if di != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto n
bJ:
	hz = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	o = hz
	goto bK
bL:
	hA = m.G9
	if o == hA {
		goto ad
	}
	hB = m.G10
	if o == hB {
		goto ad
	}
	hC = m.G5
	if o != hC {
		goto bS
	}
ad:
	hD = m.G9
	do = base.B2i32(o == hD)
bT:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto ae
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	if do != 0 {
		goto af
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[93])))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[84])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if du == 0 {
		goto bU
	}
	hF = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, ds)
	a = m.M
	dv = hF
bV:
	if 0 <= dv {
		goto af
	}
	d = 0
	e = 1852
	goto a
bS:
	dl = 0
	dm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dl <= dm {
		do = dm
		goto bT
	}
	dn = 0
	I = dn
	J = 1851
	K = o
	L = dl
	N = dn
	goto b
af:
	if bH == 0 {
		goto bW
	}
	hH = m.G9
	dx = base.B2i32(h == hH)
bX:
	if dx == 0 {
		goto bY
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if dy <= 1073741823 {
		goto bZ
	}
	g = h
f:
	hZ = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[88])))
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dQ == 0 {
		goto b0
	}
	h1 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, f, dP)
	a = m.M
	q = h1
b1:
	dR = 1856
	if q == 0 {
		d = g
		e = dR
		goto a
	}
	h3 = m.G9
	if q == h3 {
		goto ag
	}
	h4 = m.G10
	if q == h4 {
		goto ag
	}
	h5 = m.G5
	if q != h5 {
		goto b2
	}
ag:
	h6 = m.G9
	dU = base.B2i32(q == h6)
b3:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	if dU != 0 {
		goto ai
	}
	h7 = m.G9
	if g == h7 {
		goto aj
	}
	h8 = m.G10
	if g == h8 {
		goto aj
	}
	h9 = m.G5
	if g != h9 {
		goto b4
	}
aj:
	ia = m.G9
	dY = base.B2i32(g == ia)
b5:
	if dY == 0 {
		goto ai
	}
	bk = 1857
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[94])))
	z = Fn11624(m, ic)
	a = m.M
	if z == 0 {
		d = g
		e = bk
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ie = m.G21
	if id == ie {
		goto b6
	}
	bn = 0
	aj = z
	d3 = b + 84
	d4 = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ih
	ak = Fn11635(m, aj, d3, d4)
	a = m.M
	Fn11604(m, bn)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d5 {
		goto ak
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6
	if d6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	if ak == 0 {
		d = g
		e = bk
		goto a
	}
	bo = 0
	Fn11676(m, ak, bo, bo, bo)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		d = g
		e = bk
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	d9 = 1857
	if d8 == 0 {
		aT = g
		aU = d9
		aV = ak
		goto i
	}
	d = g
	e = d9
	goto a
bU:
	hG = m.Env.PyObject_SetAttr(m, c, dt, ds)
	a = m.M
	dv = hG
	goto bV
bW:
	dw = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= dw {
		dx = dw
		goto bX
	}
	d = 0
	e = 1855
	goto a
al:
	fi = 1855
	fj = t
	goto Y
bY:
	hI = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[85])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dA == 0 {
		goto b8
	}
	hK = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	p = hK
b9:
	if p != 0 {
		goto ca
	}
	d = aF
	e = 1855
	goto a
bZ:
	*(*int32)(unsafe.Add(a, uint32(h))) = dy + 1
	g = h
	goto f
b8:
	hL = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	p = hL
	goto b9
ca:
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hM = m.G29
	hN = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[86])))
	if dB != hM {
		goto cb
	}
	hO = m.G5
	if aG == hO {
		goto cc
	}
	jf = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	jg = *(*float64)(unsafe.Add(a, uint32(p)+8))
	hP = m.Env.PyFloat_FromDouble(m, base.F64_mul(jf, jg))
	a = m.M
	t = hP
w:
	dC = 1855
	dD = 0
	if t != 0 {
		goto cd
	}
	dE = 0
	an = p
	ao = dE
	ap = dC
	aq = dD
	ar = dE
	goto e
cb:
	hR = m.G28
	if dB != hR {
		goto ce
	}
	hS = Fn11974(m, p, aG)
	a = m.M
	t = hS
	goto w
cc:
	hQ = Fn11973(m, p)
	a = m.M
	t = hQ
	goto w
ce:
	hT = m.Env.PyNumber_Multiply(m, p, aG)
	a = m.M
	t = hT
	goto w
cd:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dH = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[78])))
	bj = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[87])))
	hV = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hU, bj, hV)
	a = m.M
	if ah == 0 {
		goto cf
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dI {
		G = ah
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI + 1
	G = ah
an:
	u = Fn11871(m, t, G)
	a = m.M
	if u != 0 {
		goto cg
	}
	an = G
	ao = 0
	ap = dC
	aq = dD
	ar = t
	goto e
cf:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto ch
	}
	hW = m.G16
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dJ, hX)
	a = m.M
	if hY == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dK = Fn11645(m, bj)
	a = m.M
	if dK == 0 {
		goto al
	}
	G = dK
	goto an
cg:
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dL {
		goto ao
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dM
	if dM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	dN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dN {
		goto ap
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dO
	if dO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		g = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	if ai == 1073741823 {
		g = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		g = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = u
	goto f
b0:
	h2 = m.Env.PyObject_GetAttr(m, f, dP)
	a = m.M
	q = h2
	goto b1
b2:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dS <= dT {
		dU = dT
		goto b3
	}
	I = g
	J = 1856
	K = q
	L = dS
	N = 0
	goto b
ai:
	ii = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[83])))
	ij = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eb == 0 {
		goto ci
	}
	ik = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, f, ea)
	a = m.M
	r = ik
cj:
	if r != 0 {
		goto ck
	}
	d = g
	e = 1859
	goto a
b4:
	dX = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dX < 0 {
		d = g
		e = dR
		goto a
	}
	dY = dX
	goto b5
b6:
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dZ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ + 1
cl:
	d0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = d0 + 1
cm:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	bn = bm
	aj = bl
	d3 = b + 80
	d4 = 2
	goto b7
ci:
	il = m.Env.PyObject_GetAttr(m, f, ea)
	a = m.M
	r = il
	goto cj
ck:
	im = m.G9
	if r == im {
		goto ar
	}
	in = m.G10
	if r == in {
		goto ar
	}
	io = m.G5
	if r != io {
		goto cn
	}
ar:
	ip = m.G9
	ee = base.B2i32(r == ip)
co:
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto as
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	if ee == 0 {
		goto o
	}
	iq = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[96])))
	ir = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if ei == 0 {
		goto cp
	}
	is = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, f, eh)
	a = m.M
	i = is
cq:
	if i != 0 {
		goto cr
	}
	d = g
	e = 1860
	goto a
cn:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ec <= ed {
		ee = ed
		goto co
	}
	I = g
	J = 1859
	K = r
	L = ec
	N = 0
	goto b
o:
	iA = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[96])))
	iB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if ev == 0 {
		goto cs
	}
	iC = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, f, eu)
	a = m.M
	s = iC
ct:
	ew = 1861
	if s == 0 {
		d = g
		e = ew
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ex + 1
cu:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ey
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	H = m.Env.PyObject_VectorcallMethod(m, iF, b+80, int32(-2147483647), ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto x
	}
	bp = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		eB = bp
		goto cv
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto x
	}
	eB = eA
cv:
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if H == 0 {
		d = g
		e = ew
		goto a
	}
	iG = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[98])))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(iH)+76))
	if eE == 0 {
		goto cw
	}
	iI = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, c, eD, H)
	a = m.M
	eF = iI
cx:
	eG = 0
	if eG <= eF {
		goto cy
	}
	as = g
	at = 1861
	au = H
	av = 0
	aw = eG
	goto v
cp:
	it = m.Env.PyObject_GetAttr(m, f, eh)
	a = m.M
	i = it
	goto cq
cr:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ej + 1
cz:
	iu = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[99])))
	iv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	el = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if el == 0 {
		goto cA
	}
	iw = m.T0[el].(func(*base.Module, int32, int32) int32)(m, f, ek)
	a = m.M
	R = iw
cB:
	if R != 0 {
		goto cC
	}
	an = i
	ao = g
	ap = 1860
	aq = i
	ar = 0
	goto e
cA:
	ix = m.Env.PyObject_GetAttr(m, f, ek)
	a = m.M
	R = ix
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aH = m.Env.PyObject_VectorcallMethod(m, iz, b+80, int32(-2147483646), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		goto at
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	eo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eo {
		goto au
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ep
	if ep != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	if aH == 0 {
		d = g
		e = 1860
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto o
cs:
	iD = m.Env.PyObject_GetAttr(m, f, eu)
	a = m.M
	s = iD
	goto ct
cw:
	iJ = m.Env.PyObject_SetAttr(m, c, eD, H)
	a = m.M
	eF = iJ
	goto cx
cy:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto aw
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aI = m.Env.PyObject_VectorcallMethod(m, iL, b+80, int32(-2147483646), int32(0))
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eK {
		goto ax
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eL
	if eL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if aI == 0 {
		d = g
		e = 1863
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eM {
		goto ay
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eN
	if eN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ay:
	iM = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[102])))
	iN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iN)+76))
	if eP == 0 {
		goto cE
	}
	iO = m.G9
	iP = m.T0[eP].(func(*base.Module, int32, int32, int32) int32)(m, f, eO, iO)
	a = m.M
	eQ = iP
cF:
	if 0 <= eQ {
		goto cG
	}
	d = g
	e = 1864
	goto a
cE:
	iQ = m.G9
	iR = m.Env.PyObject_SetAttr(m, f, eO, iQ)
	a = m.M
	eQ = iR
	goto cF
cG:
	iS = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[96])))
	iT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eS == 0 {
		goto cH
	}
	iU = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, f, eR)
	a = m.M
	j = iU
cI:
	if j != 0 {
		goto cJ
	}
	d = g
	e = 1866
	goto a
cH:
	iV = m.Env.PyObject_GetAttr(m, f, eR)
	a = m.M
	j = iV
	goto cI
cJ:
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eT + 1
cK:
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	al = m.Env.PyObject_VectorcallMethod(m, iX, b+80, int32(-2147483646), int32(0))
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto az
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if al == 0 {
		W = g
		X = 1866
		Y = j
		Z = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aJ = m.Env.PyObject_VectorcallMethod(m, iZ, b+80, int32(-2147483646), int32(0))
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		goto aA
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	eZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e1 {
		goto aC
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e2
	if e2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aC:
	if aJ == 0 {
		d = g
		e = 1866
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aD:
	i0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[74])))
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(i1)+76))
	if e6 == 0 {
		goto cM
	}
	i2 = m.G9
	i3 = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, f, e5, i2)
	a = m.M
	e7 = i3
cN:
	if 0 <= e7 {
		goto cO
	}
	d = g
	e = 1868
	goto a
cM:
	i4 = m.G9
	i5 = m.Env.PyObject_SetAttr(m, f, e5, i4)
	a = m.M
	e7 = i5
	goto cN
cO:
	e8 = 1869
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[105])))
	A = Fn11624(m, i7)
	a = m.M
	if A == 0 {
		d = g
		e = e8
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i9 = m.G21
	if i8 == i9 {
		goto cP
	}
	fd = b + 80 | 4
	am = A
	fe = -2147483645
	bs = 0
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	ff = Fn11635(m, am, fd, fe)
	a = m.M
	Fn11604(m, bs)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	if ff != 0 {
		ax = ff
		ay = g
		goto aR
	}
	d = g
	e = e8
	goto a
cP:
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = e9 + 1
cR:
	fa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fa {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fa + 1
cS:
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	fd = b + 80
	am = bq
	fe = 4
	bs = br
	goto cQ
}
func Fn11990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h9 = *(*int64)(unsafe.Add(a, uint32(fl)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 104833
	fu = m.G12
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ap+104287, b)
	a = m.M
d:
	fj = m.G1
	Fn11626(m, fj+54335, 2114, fj+2932)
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
	Fn11626(m, fe+54335, p, fe+2932)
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
	bg = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[96])))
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
	fn = Fn11780(m, l3, l1+l2<<2, b+56, b+52, l2, aU, fm+54610)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 104833
	fo = m.G12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, an+104287, b+32)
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
	bq = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[74])))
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
	fD = m.G9
	if h == fD {
		goto ad
	}
	fE = m.G10
	if h == fE {
		goto ad
	}
	fF = m.G5
	if h != fF {
		goto aY
	}
ad:
	fG = m.G9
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
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fI
	fJ = m.G22
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	I = Fn11635(m, fK, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	bw = 2121
	if I == aW {
		n = aW
		p = bw
		goto b
	}
	as = 0
	Fn11676(m, I, as, as, as)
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
	eX = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[96])))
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
	Fn11627(m, T, b+88, b+72, b+76)
	a = m.M
	hJ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[96])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[102])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[108])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[109])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[110])))
	if d == bB {
		goto e
	}
	fQ = m.G5
	if d == fQ {
		goto bi
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = m.G27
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[111])))
	gw = m.G5
	if gv != gw {
		goto bd
	}
	goto e
B:
	f3 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[111])))
	if d == bI {
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G27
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
	bH = Fn11800(m, f2)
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
	bP = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[108])))
	if d != bP {
		goto bC
	}
	ae = 1
	goto g
bp:
	gf = m.Env.PyObject_RichCompare(m, d, bI, int32(2))
	a = m.M
	bO = Fn11800(m, gf)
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
	gi = m.G27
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
	bV = Fn11800(m, gt)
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
	gE = m.G9
	if k == gE {
		goto aj
	}
	gF = m.G10
	if k == gF {
		goto aj
	}
	gG = m.G5
	if k != gG {
		goto bX
	}
aj:
	gH = m.G9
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
	ca = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[112])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[113])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[114])))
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
	gQ = m.G21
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
	ax = Fn11635(m, af, cr, cs)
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
	cG = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[83])))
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
	Fn11626(m, ds+54335, N, ds+2932)
	a = m.M
	Fn11627(m, ay, b+92, b+80, b+84)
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
	hp = m.G9
	if o == hp {
		goto ar
	}
	hq = m.G10
	if o == hq {
		goto ar
	}
	hr = m.G5
	if o != hr {
		goto ck
	}
ar:
	hs = m.G9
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
	Fn11667(m, hu, s, O, P)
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
	hy = m.Env.Py_EnterRecursiveCall(m, hx+11065)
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
	hB = m.G19
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+43629)
	a = m.M
ax:
	S = 0
	goto K
ci:
	gY = m.G9
	if i == gY {
		goto ay
	}
	gZ = m.G10
	if i == gZ {
		goto ay
	}
	g0 = m.G5
	if i != g0 {
		goto cs
	}
ay:
	g1 = m.G9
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
	cO = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[96])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[115])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[99])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[100])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[116])))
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
	hk = m.Env.Py_EnterRecursiveCall(m, hj+11065)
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
	hn = m.G19
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.Env.PyErr_SetString(m, ho, hm+43629)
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
	em = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[96])))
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
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[117])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[96])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[117])))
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
		Fn11626(m, e6+54335, 2134, e6+2932)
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
func Fn12252(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, k, eh, bg, ei, ej, ek, bh, bi, ar, aF, bj, bk, bl, bm, bn int32
	var bo, aG, el, em, en, eo, aH, bp, aI, bq, ep, br, aJ, eq, bs, er int32
	var bt, bu, bv, bw, bx, by, bz, aK, n, T, bA, bB, aL, es, et, N int32
	var as, G, eu, ev, bC, bD, ew, bE, bF, aM, U, ex, ey, aN, at, aO int32
	var aP, au, av, aQ, aR, aw, aS, ez, eA, bG, bH, ax, eB, ay, bI, bJ int32
	var eC, bK, bL, aT, az, bM, eD, bN, bO, aU, aV, bP, bQ, bR, bS, bT int32
	var aW, bU, eE, eF, eG, bV, aX, eH, bW, bX, eI, V, W, bY, bZ, b0 int32
	var b1, b2, eJ, b3, eK, eL, eM, b4, X, b5, b6, b7, b8, eN, eO, b9 int32
	var eP, eQ, aY, eR, ca, eS, eT, eU, aZ, eV, eW, eX, eY, a0, eZ, e0 int32
	var cb, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, O, cc, cd, fb, fc int32
	var fd, ce, cf, aA, fe, ff, P, a1, cg, fg, fh, fi, ch, ci, fj, fk int32
	var v, fl, cj, fm, ck, fn, fo, q, cl, cm, fp, fq, w, cn, fr, co int32
	var fs, cp, ft, fu, o, a2, aB, cq, cr, fv, fw, cs, ct, cu, fx, aC int32
	var a3, cv, r, fy, fz, x, fA, cw, fB, cx, fC, fD, s, cy, cz, fE int32
	var fF, fG, fH, cA, cB, cC, cD, cE, fI, fJ, y, cF, Q, cG, cH, cI int32
	var cJ, R, cK, cL, cM, cN, cO, fK, fL, fM, cP, cQ, a4, fN, fO, fP int32
	var b, u, cR, cS, fQ, fR, fS, fT, fU, fV, cT, fW, fX, cU, cV, cW int32
	var t, cX, cY, fY, fZ, f0, Y, f1, f2, f3, f4, l, f5, f6, f7, cZ int32
	var c0, a5, f8, f9, c1, ga, gb, Z, gc, gd, ge, c2, gf, gg, c3, c4 int32
	var c5, c6, aa, gh, gi, gj, gk, z, gl, gm, gn, gp, c7, gq, gr, c8 int32
	var c9, da, db, ab, gs, gt, gu, gv, A, gw, gx, gy, gz, dc, gA, gB int32
	var dd, de, df, dg, ac, gC, gD, gE, gF, B, gG, gH, gI, gJ, dh, gK int32
	var gL, di, dj, dk, dl, ad, gM, gN, gO, gP, C, gQ, gR, gS, gT, dm int32
	var gU, gV, dn, do, dp, dq, ae, gW, gX, gY, gZ, D, g0, g1, g2, g3 int32
	var dr, g4, g5, ds, dt, du, dv, af, g6, g7, g8, g9, E, ha, hb, hc int32
	var hd, dw, he, hf, dx, dy, dz, dA, ag, hg, hh, hi, hj, F, hk, hl int32
	var hm, hn, dB, ho, hp, dC, dD, dE, dF, dG, hq, hr, H, hs, dH, dI int32
	var ht, hu, hv, dJ, dK, dL, dM, ah, hw, hx, hy, hz, I, hA, dN, hB int32
	var hC, hD, dO, dP, p, aD, dQ, hE, hF, hG, dR, hH, hI, hJ, dS, hK int32
	var hL, hM, dT, hN, hO, hP, dU, dV, dW, a6, a7, a8, a9, ba, dX, ai int32
	var S, aj, ak, al, dY, dZ, g, h, i, j, d0, d1, am, an, ao, J int32
	var K, L, d2, d3, ap, aq, e, f, bb, d4, d5, d6, hQ, hR, hS, bc int32
	var bd, d7, d8, d9, ea, c, d, hT, eb, hU, hV, be, ec, aE, hW, ed int32
	var ee, hX, hY, hZ, h0, h1, h2, ef, bf int32
	_, _, _, _, _, _, _, _, _, _, _ = ep, f5, gl, gw, gG, gQ, g0, ha, hk, hs, hA
	eg = m.G0
	k = eg - 256
	m.G0 = k
	eh = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[118])))
	if bg == 0 {
		goto Y
	}
	if bg != l0 {
		goto Z
	}
	bf = 0
n:
	m.G0 = k + 256
	return bf
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bh {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh + 1
aa:
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[118]))) = l0
	ar = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[119]))) = ar
	aF = 0
	if ar != 0 {
		goto ab
	}
	c = aF
	d = 1
a:
	hT = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[118])))
	if eb == 0 {
		goto ac
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[119])))
	if c^1|base.B2i32(hV == 0) != 0 {
		aE = eb
		goto ad
	}
	be = m.G1
	Fn12266(m, be+68956, d, be+2566)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[118])))
	if ec == 0 {
		goto e
	}
	aE = ec
ad:
	hW = m.G1
	*(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[118]))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
e:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[118])))
	if h2 != 0 {
		goto ae
	}
	ef = -1
af:
	bf = ef
	goto n
Z:
	ei = m.G1
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+103879)
	a = m.M
	bf = -1
	goto n
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bj + 1
ag:
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[120]))) = bl
	if bl == 0 {
		c = aF
		d = 1
		goto a
	}
	bm = m.G1
	bn = m.Env.PyImport_AddModuleRef(m, bm+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[121]))) = bn
	if bn == 0 {
		c = aF
		d = 1
		goto a
	}
	bo = 0
	aG = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	em = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[120])))
	en = m.Env.PyObject_SetAttrString(m, el, aG+84169, em)
	a = m.M
	if !(bo <= en) {
		c = bo
		d = 1
		goto a
	}
	eo = m.G7
	aH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if aH&-65536 == 51314688 {
		goto ah
	}
	bp = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aH) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aH)>>(uint(bp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aI + 68961
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aI + 46433
	bq = k + 48
	ep = m.Env.PyOS_snprintf(m, bq, int32(200), aI+68343, k+bp)
	a = m.M
	br = 1
	aJ = 0
	eq = m.Env.PyErr_WarnEx(m, aJ, bq, br)
	a = m.M
	if eq < aJ {
		c = aJ
		d = br
		goto a
	}
ah:
	bs = 0
	er = m.G1
	bt = m.Env.PyTuple_New(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[122]))) = bt
	if bt == 0 {
		c = bs
		d = 1
		goto a
	}
	bu = 0
	bv = m.G1
	bw = m.Env.PyBytes_FromStringAndSize(m, bv+104833, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123]))) = bw
	if bw == 0 {
		c = bu
		d = 1
		goto a
	}
	bx = 0
	by = m.G1
	bz = m.Env.PyUnicode_FromStringAndSize(m, by+104833, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[124]))) = bz
	if bz == 0 {
		c = bx
		d = 1
		goto a
	}
	aK = 0
	n = m.Env.PyBytes_FromStringAndSize(m, aK, int32(2373))
	a = m.M
	if n == aK {
		c = aK
		d = 1
		goto a
	}
	T = n + 16
	bA = 0
	bB = bA
	aL = bA
ai:
	es = m.G1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+667328+aL))))
	N = bB
	as = et | 65280
	G = aL + 1
aj:
	if as&1 == 0 {
		goto ak
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+667328+G))))
	*(*uint8)(unsafe.Add(a, uint32(T+N))) = uint8(ev)
	bC = 1
	au = N + bC
	av = G + bC
al:
	if 2373 <= uint32(au) {
		goto am
	}
	if as&512 == 0 {
		bB = au
		aL = av
		goto ai
	}
	N = au
	as = int32(uint32(as) >> 1)
	G = av
	goto aj
am:
	if av != 1431 {
		goto an
	}
	aQ = 0
	aR = aQ
	aw = aQ
	aS = aQ
ao:
	ez = m.G1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+666880+aw))))
	bG = eA & 511
	bH = 0
	ax = m.Env.PyUnicode_DecodeUTF8(m, T+aR, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ax
	if ax == bH {
		ay = ax
		goto o
	}
	if uint32(aS) < 32 {
		ay = ax
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(k)+48))
	ay = eB
o:
	if ay != 0 {
		goto ap
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	c = 0
	d = 1
	goto a
ak:
	bD = G + 2
	ew = m.G1
	bE = ew + 667328 + G
	bF = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	aM = bF & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bE+1))))
	if bF <= -1 {
		goto aq
	}
	aN = bD
	at = U
	aO = aM
q:
	aP = at + 3
	if aP == 0 {
		goto ar
	}
	base.MemoryCopy(m, T+N, T+(N-(aO+at))+-3, aP)
ar:
	au = aP + N
	av = aN
	goto al
aq:
	if !(base.I32_extend8_s(U) < 0) {
		aN = bD
		at = U & 31
		aO = U<<2&384 + aM
		goto q
	}
	ex = m.G1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+667328+G+2))))
	aN = G + 3
	at = ey
	aO = U<<7&16256 + aM
	goto q
r:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = d9
	d = ea
	goto a
an:
	hQ = m.G1
	hR = m.G6
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	m.Env.PyErr_SetString(m, hS, hQ+67512)
	a = m.M
	bc = 0
	bd = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d7 {
		c = bc
		d = bd
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d8
	if d8 != 0 {
		c = bc
		d = bd
		goto a
	}
	d9 = bc
	ea = bd
	goto r
as:
	aT = bK
	az = -44
at:
	bM = m.G1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bM+667280+az+44))))
	bN = eD & 127
	bO = m.Env.PyBytes_FromStringAndSize(m, T+aT, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM+983252+az+596))) = bO
	if bO != 0 {
		goto au
	}
	aU = 0
	aV = 1
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		c = aU
		d = aV
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ == 0 {
		d9 = aU
		ea = aV
		goto r
	}
	c = aU
	d = aV
	goto a
ap:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC+983252+aw+152))) = ay
	bK = aR + bG
	bL = aS + 1
	if bL != 100 {
		aR = bK
		aw = aw + 4
		aS = bL
		goto ao
	}
	goto as
av:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aW = 152
aw:
	bU = 1
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE+983252+aW)))
	eG = m.Env.PyObject_Hash(m, eF)
	a = m.M
	if eG == -1 {
		goto ax
	}
	bV = aW + 4
	if bV == 596 {
		goto ay
	}
	aW = bV
	goto aw
au:
	bR = az + 4
	if bR != 0 {
		aT = aT + bN
		az = bR
		goto at
	}
	goto av
ay:
	aX = 0
	eH = m.G1
	bW = m.Env.PyLong_FromLong(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[125]))) = bW
	if bW == aX {
		c = aX
		d = bU
		goto a
	}
	bX = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bX == 0 {
		goto f
	}
	eI = m.G1
	V = m.Env.PyUnicode_FromStringAndSize(m, eI+94257, int32(9))
	a = m.M
	if V == 0 {
		goto f
	}
	W = m.Env.PyObject_GetItem(m, bX, V)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if W == 0 {
		goto f
	}
	b0 = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if b0 == -1 {
		goto f
	}
	eJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[126]))) = b0
az:
	eM = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	b4 = 1
	X = m.Env.PyTuple_Pack(m, b4, k)
	a = m.M
	if X == 0 {
		goto aA
	}
	b5 = m.G1
	b6 = Fn12253(m, 0, b5+865808, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[127]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		b9 = b6
		goto aB
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[127])))
	b9 = eO
aB:
	if b9 != 0 {
		goto v
	}
aA:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto v
	}
	c = 1
	d = b4
	goto a
ax:
	c = 0
	d = bU
	goto a
f:
	b3 = 1
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[126]))) = b3
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto az
	}
	c = 1
	d = b3
	goto a
v:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto c
	}
	aY = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[127])))
	ca = Fn12253(m, eR, aY+865896, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[128]))) = ca
	if ca != 0 {
		goto aD
	}
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS != 0 {
		goto c
	}
aD:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[129])))
	if eU == 0 {
		goto aE
	}
	aZ = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118])))
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[130])))
	eX = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[131])))
	eY = m.Env.PyObject_SetAttr(m, eV, eW, eX)
	a = m.M
	if eY < 0 {
		goto c
	}
aE:
	a0 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a0 == 0 {
		goto c
	}
	eZ = m.G1
	e0 = m.Env.PyDict_GetItemString(m, a0, eZ+68961)
	a = m.M
	if e0 != 0 {
		goto aF
	}
	cb = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[118])))
	e2 = m.Env.PyDict_SetItemString(m, a0, cb+68961, e1)
	a = m.M
	if e2 < 0 {
		goto c
	}
aF:
	e3 = Fn12254(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn12255(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn12256(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	e6 = Fn12257(m)
	a = m.M
	if e6 < 0 {
		goto c
	}
	e7 = Fn12258(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	e8 = Fn12259(m)
	a = m.M
	if e8 < 0 {
		goto c
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[132])))
	O = Fn12260(m, fa)
	a = m.M
	if O == 0 {
		goto c
	}
	cc = 0
	cd = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[119])))
	fc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[132])))
	fd = m.Env.PyDict_SetItem(m, fb, fc, O)
	a = m.M
	if cc <= fd {
		goto aG
	}
	a8 = 1
	a9 = O
	ba = cc
w:
	dX = 0
	ai = a8
	S = a9
	aj = dX
	ak = dX
	al = ba
h:
	dY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dY {
		goto x
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dZ
	if dZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	if al == 0 {
		am = ai
		an = aj
		ao = ak
		goto i
	}
	g = ai
	h = aj
	i = ak
	j = al
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		am = g
		an = h
		ao = i
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		am = g
		an = h
		ao = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = g
	an = h
	ao = i
i:
	if an == 0 {
		ap = am
		aq = ao
		goto j
	}
	J = am
	K = an
	L = ao
g:
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		ap = J
		aq = L
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		ap = J
		aq = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ap = J
	aq = L
j:
	if aq != 0 {
		e = ap
		f = aq
		goto b
	}
	c = 1
	d = ap
	goto a
c:
	d6 = 1
	c = d6
	d = d6
	goto a
b:
	bb = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d4 {
		c = bb
		d = e
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	if d5 != 0 {
		c = bb
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = bb
	d = e
	goto a
aG:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	aA = 1
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[133])))
	P = Fn12260(m, ff)
	a = m.M
	if P == 0 {
		c = aA
		d = 2
		goto a
	}
	a1 = 0
	cg = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[119])))
	fh = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[133])))
	fi = m.Env.PyDict_SetItem(m, fg, fh, P)
	a = m.M
	if !(a1 <= fi) {
		a8 = 2
		a9 = P
		ba = a1
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[132])))
	v = Fn12261(m, fk)
	a = m.M
	if v == 0 {
		c = aA
		d = 4
		goto a
	}
	fl = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[134])))
	fm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if ck == 0 {
		goto aH
	}
	fn = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, v, cj)
	a = m.M
	q = fn
aI:
	if q != 0 {
		goto aJ
	}
	a8 = 4
	a9 = v
	ba = a1
	goto w
aH:
	fo = m.Env.PyObject_GetAttr(m, v, cj)
	a = m.M
	q = fo
	goto aI
aJ:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[132])))
	w = Fn12261(m, fq)
	a = m.M
	if w == 0 {
		cn = 0
		g = 4
		h = cn
		i = cn
		j = q
		goto d
	}
	fr = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[135])))
	fs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cp == 0 {
		goto aK
	}
	ft = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, w, co)
	a = m.M
	o = ft
aL:
	a2 = 4
	aB = 0
	if o == aB {
		a6 = w
		a7 = aB
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	fv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fw = m.G27
	if fv != fw {
		goto aM
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if cs <= 1073741823 {
		goto aN
	}
	r = o
l:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[132])))
	x = Fn12261(m, fz)
	a = m.M
	if x == 0 {
		a6 = r
		a7 = aB
		goto k
	}
	fA = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[135])))
	fB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cx == 0 {
		goto aO
	}
	fC = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, x, cw)
	a = m.M
	s = fC
aP:
	if s != 0 {
		goto aQ
	}
	ai = a2
	S = r
	aj = x
	ak = aB
	al = q
	goto h
aK:
	fu = m.Env.PyObject_GetAttr(m, w, co)
	a = m.M
	o = fu
	goto aL
k:
	ai = a2
	S = a6
	aj = 0
	ak = a7
	al = q
	goto h
C:
	g = 4
	h = dW
	i = 0
	j = q
	goto d
D:
	if 1073741823 < a3 {
		r = aC
		goto l
	}
	cv = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		r = aC
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = aC
	goto l
aM:
	cu = m.Env.PyObject_Str(m, o)
	a = m.M
	if cu == 0 {
		dW = o
		goto C
	}
	fx = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = cu
	a3 = fx
	goto D
aN:
	ct = cs + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	aC = o
	a3 = ct
	goto D
aO:
	fD = m.Env.PyObject_GetAttr(m, x, cw)
	a = m.M
	s = fD
	goto aP
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	fE = m.G9
	if s == fE {
		goto F
	}
	fF = m.G10
	if s == fF {
		goto F
	}
	fG = m.G5
	if s != fG {
		goto aR
	}
F:
	fH = m.G9
	cC = base.B2i32(s == fH)
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	fI = m.G10
	fJ = m.G9
	if cC != 0 {
		goto aT
	}
	y = fI
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cF + 1
aV:
	Q = m.Env.PyNumber_Multiply(m, r, y)
	a = m.M
	if Q == 0 {
		a6 = r
		a7 = y
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	R = m.Env.PyNumber_Add(m, q, Q)
	a = m.M
	if R == 0 {
		dW = Q
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto J
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	cO = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[119])))
	fL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[136])))
	fM = m.Env.PyDict_SetItem(m, fK, fL, R)
	a = m.M
	if 0 <= fM {
		goto aW
	}
	e = 4
	f = R
	goto b
aR:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cA <= cB {
		cC = cB
		goto aS
	}
	ai = a2
	S = r
	aj = cA
	ak = s
	al = q
	goto h
aT:
	y = fJ
	goto aU
aW:
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	a4 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[137])))
	fO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[138])))
	fP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[139])))
	b = Fn12262(m, fN, fO, fP)
	a = m.M
	if b == 0 {
		c = aA
		d = 7
		goto a
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		e = 7
		f = b
		goto b
	}
	cR = 7
	cS = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[140])))
	fR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[141])))
	fS = m.Env.PyDict_SetItem(m, u, fQ, fR)
	a = m.M
	if fS < 0 {
		J = cR
		K = u
		L = b
		goto g
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fU = m.G11
	fV = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[142])))
	if fT != fU {
		goto aX
	}
	fW = m.Env.PyDict_SetItem(m, b, cT, u)
	a = m.M
	cU = fW
aY:
	if cU < 0 {
		J = cR
		K = u
		L = b
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto aZ
	}
	e = 22
	f = b
	goto b
aX:
	fX = m.Env.PyObject_SetItem(m, b, cT, u)
	a = m.M
	cU = fX
	goto aY
aZ:
	cX = 22
	cY = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[140])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[141])))
	f0 = m.Env.PyDict_SetItem(m, t, fY, fZ)
	a = m.M
	if f0 < 0 {
		J = cX
		K = t
		L = b
		goto g
	}
	Y = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[143])))
	f2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[119])))
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[144])))
	l = Fn12263(m, Y+865664, f1, f2, f3, f4)
	a = m.M
	if l == 0 {
		J = cX
		K = t
		L = b
		goto g
	}
	f5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[145])))
	cZ = 0
	c0 = m.Env.PyObject_CallObject(m, f7, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = c0
	a5 = 22
	if c0 == cZ {
		g = a5
		h = t
		i = b
		j = l
		goto d
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[136])))
	c1 = Fn12261(m, f9)
	a = m.M
	if c1 == 0 {
		g = a5
		h = t
		i = b
		j = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = t
	ga = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = c1
	gb = m.G2
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = gb + 6874
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
	if Z == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gd = m.G11
	ge = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[146])))
	if gc != gd {
		goto a0
	}
	gf = m.Env.PyDict_SetItem(m, b, c2, l)
	a = m.M
	c3 = gf
a1:
	c4 = 0
	if c3 < c4 {
		g = a5
		h = c4
		i = b
		j = l
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	aa = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[147])))
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[138])))
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[119])))
	gk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[148])))
	z = Fn12263(m, aa+865680, gh, gi, gj, gk)
	a = m.M
	if z != 0 {
		goto a2
	}
	e = 26
	f = b
	goto b
a0:
	gg = m.Env.PyObject_SetItem(m, b, c2, l)
	a = m.M
	c3 = gg
	goto a1
a2:
	gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gn = m.G11
	gp = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[149])))
	if gm != gn {
		goto a3
	}
	gq = m.Env.PyDict_SetItem(m, b, c7, z)
	a = m.M
	c8 = gq
a4:
	c9 = 0
	if c9 <= c8 {
		goto a5
	}
	g = 26
	h = c9
	i = b
	j = z
	goto d
a3:
	gr = m.Env.PyObject_SetItem(m, b, c7, z)
	a = m.M
	c8 = gr
	goto a4
a5:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ab = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[150])))
	gt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138])))
	gu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[119])))
	gv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[151])))
	A = Fn12263(m, ab+865696, gs, gt, gu, gv)
	a = m.M
	if A == 0 {
		e = 32
		f = b
		goto b
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gy = m.G11
	gz = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[152])))
	if gx != gy {
		goto a6
	}
	gA = m.Env.PyDict_SetItem(m, b, dc, A)
	a = m.M
	dd = gA
a7:
	de = 0
	if de <= dd {
		goto a8
	}
	g = 32
	h = de
	i = b
	j = A
	goto d
a6:
	gB = m.Env.PyObject_SetItem(m, b, dc, A)
	a = m.M
	dd = gB
	goto a7
a8:
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	ac = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[153])))
	gD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	gE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119])))
	gF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[154])))
	B = Fn12263(m, ac+865712, gC, gD, gE, gF)
	a = m.M
	if B == 0 {
		e = 43
		f = b
		goto b
	}
	gG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = m.G11
	gJ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[155])))
	if gH != gI {
		goto a9
	}
	gK = m.Env.PyDict_SetItem(m, b, dh, B)
	a = m.M
	di = gK
ba:
	dj = 0
	if dj <= di {
		goto bb
	}
	g = 43
	h = dj
	i = b
	j = B
	goto d
a9:
	gL = m.Env.PyObject_SetItem(m, b, dh, B)
	a = m.M
	di = gL
	goto ba
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto Q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ad = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[156])))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[138])))
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[119])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[157])))
	C = Fn12263(m, ad+865728, gM, gN, gO, gP)
	a = m.M
	if C == 0 {
		e = 51
		f = b
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = m.G11
	gT = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[158])))
	if gR != gS {
		goto bc
	}
	gU = m.Env.PyDict_SetItem(m, b, dm, C)
	a = m.M
	dn = gU
bd:
	do = 0
	if do <= dn {
		goto be
	}
	g = 51
	h = do
	i = b
	j = C
	goto d
bc:
	gV = m.Env.PyObject_SetItem(m, b, dm, C)
	a = m.M
	dn = gV
	goto bd
be:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ae = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[159])))
	gX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[138])))
	gY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[119])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	D = Fn12263(m, ae+865744, gW, gX, gY, gZ)
	a = m.M
	if D == 0 {
		e = 66
		f = b
		goto b
	}
	g0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = m.G11
	g3 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[161])))
	if g1 != g2 {
		goto bf
	}
	g4 = m.Env.PyDict_SetItem(m, b, dr, D)
	a = m.M
	ds = g4
bg:
	dt = 0
	if dt <= ds {
		goto bh
	}
	g = 66
	h = dt
	i = b
	j = D
	goto d
bf:
	g5 = m.Env.PyObject_SetItem(m, b, dr, D)
	a = m.M
	ds = g5
	goto bg
bh:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	af = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[162])))
	g7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	g8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[119])))
	g9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[163])))
	E = Fn12263(m, af+865760, g6, g7, g8, g9)
	a = m.M
	if E == 0 {
		e = 77
		f = b
		goto b
	}
	ha = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hc = m.G11
	hd = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[164])))
	if hb != hc {
		goto bi
	}
	he = m.Env.PyDict_SetItem(m, b, dw, E)
	a = m.M
	dx = he
bj:
	dy = 0
	if dy <= dx {
		goto bk
	}
	g = 77
	h = dy
	i = b
	j = E
	goto d
bi:
	hf = m.Env.PyObject_SetItem(m, b, dw, E)
	a = m.M
	dx = hf
	goto bj
bk:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto T
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	ag = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[165])))
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[138])))
	hi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[119])))
	hj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[166])))
	F = Fn12263(m, ag+865776, hg, hh, hi, hj)
	a = m.M
	if F == 0 {
		e = 91
		f = b
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = m.G11
	hn = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[167])))
	if hl != hm {
		goto bl
	}
	ho = m.Env.PyDict_SetItem(m, b, dB, F)
	a = m.M
	dC = ho
bm:
	dD = 0
	if dD <= dC {
		goto bn
	}
	g = 91
	h = dD
	i = b
	j = F
	goto d
bl:
	hp = m.Env.PyObject_SetItem(m, b, dB, F)
	a = m.M
	dC = hp
	goto bm
bn:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	dG = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[137])))
	hr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[122])))
	H = Fn12265(m, hq, hr, b)
	a = m.M
	if H == 0 {
		e = 7
		f = b
		goto b
	}
	hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	dH = 0
	dI = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[119])))
	hu = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[137])))
	hv = m.Env.PyDict_SetItem(m, ht, hu, H)
	a = m.M
	if !(dH <= hv) {
		g = 7
		h = dH
		i = b
		j = H
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto V
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	ah = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[168])))
	hx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	hy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[119])))
	hz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[169])))
	I = Fn12263(m, ah+865792, hw, hx, hy, hz)
	a = m.M
	if I == 0 {
		c = aA
		d = 104
		goto a
	}
	hA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dN = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[119])))
	hC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[168])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, I)
	a = m.M
	if !(0 <= hD) {
		e = 104
		f = I
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto X
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		goto c
	}
	aD = 1
	dQ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[170])))
	hF = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[171])))
	hG = m.Env.PyDict_SetItem(m, p, hE, hF)
	a = m.M
	if hG < 0 {
		e = aD
		f = p
		goto b
	}
	dR = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[172])))
	hI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[173])))
	hJ = m.Env.PyDict_SetItem(m, p, hH, hI)
	a = m.M
	if hJ < 0 {
		e = aD
		f = p
		goto b
	}
	dS = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[174])))
	hL = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[175])))
	hM = m.Env.PyDict_SetItem(m, p, hK, hL)
	a = m.M
	if hM < 0 {
		e = aD
		f = p
		goto b
	}
	dT = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[119])))
	hO = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[176])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, p)
	a = m.M
	if hP < 0 {
		e = aD
		f = p
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
ac:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto e
	}
	hY = m.G1
	hZ = m.G3
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+68956)
	a = m.M
	goto e
ae:
	ef = 0
	goto af
}
func Fn12692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hV = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	kU = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[178])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 45789
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 21920
	h4 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto a0
	}
	c7 = aw + 5130
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	if l2 < 0 {
		goto a2
	}
	c8 = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	h5 = m.G12
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, aw+104287, b)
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
	Fn12602(m, dd+45772, 5, dd+2276)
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
	ia = m.G27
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
	Fn12602(m, hI+45772, i, hI+2276)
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
	hX = Fn12693(m, l3, l1+l2<<2, b+48, b+32, l2, b1, hW+45789)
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
	bm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[179])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[179])))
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
	c7 = aw + 5883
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
	kQ = m.G31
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
	kR = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[180])))
	kS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[181])))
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
	jF = m.G32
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
	kC = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[180])))
	cJ = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[182])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[183])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[180])))
	cg = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[182])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[184])))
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
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[185])))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ir = m.G27
	if iq == ir {
		o = bs
		goto bB
	}
	dg = Fn12694(m, bs, ip)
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
	is = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = is
	it = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[187])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(b9+675584+ca<<2)))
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
	ic = m.G28
	if b7 == ic {
		id = m.G28
		ie = *(*int32)(unsafe.Add(a, uint32(id)+44))
		ig = m.T0[ie].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		ay = ig
		goto p
	}
	ih = m.G29
	if b7 == ih {
		ii = m.G29
		ij = *(*int32)(unsafe.Add(a, uint32(ii)+44))
		ik = m.T0[ij].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		ay = ik
		goto p
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[185])))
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
	iA = m.G12
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	aB = Fn12610(m, iB, b+44, -2147483647)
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
	Fn12636(m, aB, ce, ce)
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
	iD = m.G30
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	m.Env.PyErr_SetString(m, iE, iC+47128)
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
	iF = m.G32
	if dR == iF {
		goto bT
	}
	iG = m.G31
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
	iK = m.G16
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
	d0 = Fn12609(m, cg)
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
	jc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[180])))
	ck = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[188])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[189])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[190])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[191])))
	i0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(i0)+64))
	if ea == 0 {
		goto b0
	}
	i1 = m.G1
	ch = 27
	i2 = m.G5
	i3 = m.Env.Py_EnterRecursiveCall(m, i1+11065)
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
	i7 = m.G19
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+43629)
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
	jv = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[180])))
	co = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[192])))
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
	jD = m.G21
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
	eP = Fn12610(m, aH, eN, eO)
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
	je = m.G16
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
	en = Fn12609(m, ck)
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
	jo = m.G21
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jq
	bv = Fn12610(m, aF, ex, ey)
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
	jx = m.G16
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
	eI = Fn12609(m, co)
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
	j0 = m.G9
	if r == j0 {
		goto az
	}
	j1 = m.G10
	if r == j1 {
		goto az
	}
	j2 = m.G5
	if r != j2 {
		goto ci
	}
az:
	j3 = m.G9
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	fD = 18
	j6 = m.G12
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	aM = Fn12610(m, j7, b+52, -2147483647)
	a = m.M
	if aM == cy {
		F = cy
		G = fD
		goto b
	}
	cz = 0
	Fn12636(m, aM, cz, cz)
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
	jZ = Fn12619(m, y, jY, b+48)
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
	Fn12602(m, fq+25588, fp, fq+2276)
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
	jO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[194])))
	jP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[195])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[196])))
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[197])))
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[198])))
	y = Fn12696(m, jO, jN+7062, jP, L, jQ, jR, jS)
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
	jW = m.G22
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	m.Env.PyErr_SetString(m, jX, jV+46668)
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
	by = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[199])))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[200])))
	if fe < 1 {
		goto aG
	}
	jK = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if jK != 16 {
		goto aG
	}
	ff = m.G1
	fg = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[200]))) = fg
	aI = *(*int32)(unsafe.Add(a, uint32(ff+985124+fg<<2)+776))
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
	jH = m.G23
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = Fn12625(m, e6, jI)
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
	j8 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[180])))
	cA = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[182])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[201])))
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
	ka = m.G16
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fJ, kb)
	a = m.M
	if kc == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fK = Fn12609(m, cA)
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
	fP = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[202])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[203])))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[204])))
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
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	s = Fn12610(m, kr, b+52, -2147483647)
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
	ks = m.G9
	if s == ks {
		goto aP
	}
	kt = m.G10
	if s == kt {
		goto aP
	}
	ku = m.G5
	if s != ku {
		goto cA
	}
aP:
	kv = m.G9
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
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[206])))
	E = Fn12595(m, kx)
	a = m.M
	if E == 0 {
		F = cD
		G = bA
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kz = m.G21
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
	aQ = Fn12610(m, aP, gc, gb)
	a = m.M
	Fn12583(m, cG)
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
	kA = m.G22
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	aR = Fn12610(m, kB, b+52, -2147483647)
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
	Fn12636(m, aR, cH, cH)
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
	kE = m.G16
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
	gw = Fn12609(m, cJ)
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
	kM = m.G21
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
	N = Fn12610(m, aU, gF, gG)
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
