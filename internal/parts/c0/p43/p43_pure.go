//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p42"
	"unsafe"
)

func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, hM, b, dg, cd, ce, dh, cf, di, cg, dj, ch, hN, hO, dk, hP int32
	var dl, hQ, dm, bD, hR, ci, hS, bE, dn, cj, ck, do, cl, dp, hT, dq int32
	var hU, dr, aV, hV, ds, dt, hW, hX, hY, G, g, H, du, dv, dw, hZ int32
	var dx, dy, h0, cm, h1, aW, dz, dA, h2, h3, h4, h5, h6, dB, B, h7 int32
	var h8, bF, cn, dC, dD, dE, dF, aX, dG, ap, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, h9, ia, dP, ib, dQ, ic, c, dR, id, co, ie, aY, dS, dT int32
	var ig, ih, ii, dU, cp, I, ij, ik, bG, cq, dV, dW, dX, dY, aq, dZ int32
	var Q, d0, il, im, J, d1, d, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, K, ec, ed, ee, in, io, cr, e, ef, eg, bH, ip, iq, ir, is int32
	var eh, ei, ej, ek, el, bI, it, em, iu, en, iv, iw, y, ix, eo, ep int32
	var iy, iz, iA, eq, iB, er, bJ, es, et, eu, ev, iC, cs, iD, aZ, ew int32
	var ex, iE, iF, iG, ey, ct, ez, eA, R, iH, eB, iI, eC, iJ, iK, S int32
	var eD, v, cu, eE, eF, iL, iM, eG, eH, w, eI, eJ, iN, eK, iO, eL int32
	var iP, iQ, L, eM, eN, ar, eO, eP, eQ, eR, eS, eT, eU, as, iR, iS int32
	var z, eV, eW, eX, eY, eZ, e0, e1, iT, iU, at, iV, iW, e2, e3, e4 int32
	var e5, e6, cv, iX, iY, iZ, i0, e7, e8, e9, fa, fb, fc, i1, i2, C int32
	var fd, i3, i4, bK, cw, fe, ff, fg, fh, cx, a0, fi, fj, fk, fl, fm int32
	var D, i5, i6, fn, fo, h, i7, fp, i8, fq, i9, ja, i, jb, fr, jc int32
	var fs, jd, je, N, ft, fu, T, fv, f, bL, fw, fx, fy, fz, a1, jf int32
	var jg, fA, jh, ji, U, fB, a2, bM, fC, fD, fE, fF, fG, cy, jj, jk int32
	var fH, au, V, a3, fI, fJ, fK, fL, fM, fN, fO, fP, a4, a5, k, cz int32
	var jl, jm, fQ, W, cA, fR, jn, jo, jp, X, E, a6, fS, fT, fU, jq int32
	var fV, jr, fW, js, jt, O, av, fX, fY, fZ, Y, cB, cC, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, u, gb, ju, jv, x, jw, gc, jx int32
	var gd, jy, jz, F, ge, gf, jA, jB, cD, j, gg, gh, cE, gi, jC, jD int32
	var jE, jF, gj, gk, gl, Z, gm, jG, cF, gn, jH, jI, A, jJ, gp, jK int32
	var gq, jL, jM, aw, jN, jO, bN, cG, gr, gs, gt, gu, gv, a7, cH, gw int32
	var cI, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, bO, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, gK, gL, gM, bh, bi, cJ, cK, cL int32
	var ax, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, cM, bj, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, gX, gY, bk, jP, jQ, gZ, g0, g1, g2, g3 int32
	var bP, g4, g5, cW, cX, cY, aa, ab, ac, g6, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, g7, g8, bl, bm, bn, ad, bo, bp, bq, br, bs, bt, bu, g9 int32
	var ha, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, hb, hc, bQ, bR, bS int32
	var bT, bU, bV, bW, ae, af, hd, he, hf, hg, hh, hi, hj, db, dc, dd int32
	var bX, l, n, o, p, q, r, s, t, hk, bv, aU, bw, bx, by, bz int32
	var bA, bB, jR, bY, de, bZ, b0, b1, df, b2, b3, b4, hl, ag, ah, ai int32
	var aj, ak, al, am, hm, hn, ho, hp, hq, hr, hs, ht, P, an, ao, hu int32
	var hv, hw, hx, b5, hy, hz, b6, hA, hB, b7, hC, hD, hE, b8, jS, jT int32
	var jU, b9, hF, hG, ca, hH, hI, cb, hJ, hK, hL, bC int32
	var jV, jW int64
	var jX float64
	_, _, _ = hV, hY, jU
	cc = 0
	hM = m.G0
	b = hM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dg = m.G1
	jV = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jW
	if l3 == cc {
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto k
	}
	if cd == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 14652
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 30796
	hV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	ds = aV + 6360
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	if l2 < 2 {
		goto a1
	}
	dt = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dt
	hW = m.G10
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, aV+124823, b)
	a = m.M
f:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ca == 0 {
		goto l
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hH {
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hI
	if hI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
l:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cb == 0 {
		goto m
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hJ {
		goto m
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hK
	if hK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
m:
	hL = m.G1
	Fn389(m, hL+14633, 3771, hL+2451)
	a = m.M
	bC = 0
g:
	m.G0 = b + 112
	return bC
k:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b9 == 0 {
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hF {
		goto f
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hG
	if hG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8 + 14652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8 + 30796
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, b8+124823, b+32)
	a = m.M
	goto k
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dv + 1
a3:
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dw + 1
a4:
	hZ = m.G5
	if G != hZ {
		c = G
		goto M
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	dy = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2])))
	cm = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[11])))
	h1 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, h0, cm, h1)
	a = m.M
	if aW == dx {
		goto a5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dz {
		B = aW
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dz + 1
	B = aW
N:
	h7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h8 = m.G43
	if h7 == h8 {
		goto a6
	}
	aX = B
	dG = b + 84
	ap = 0
	dH = -2147483648
a7:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	dJ = Fn400(m, aX, dG, dH)
	a = m.M
	if ap == dI {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dK {
		goto n
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dL
	if dL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dN {
		goto O
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dO
	if dO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
O:
	h9 = m.G5
	if dJ != 0 {
		goto a8
	}
	db = dM
	dc = h9
	dd = 3774
P:
	bX = 0
	l = bX
	n = db
	o = dc
	p = H
	q = bX
	r = dd
	s = bX
	t = bX
a:
	hk = m.G1
	Fn389(m, hk+14633, r, hk+2451)
	a = m.M
	bv = 0
	aU = l
	bw = n
	bx = o
	by = p
	bz = q
	bA = s
	bB = t
o:
	if aU == 0 {
		ag = bv
		ah = bw
		ai = bx
		aj = by
		ak = bz
		al = bA
		am = bB
		goto p
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aU)))
	bY = bv
	de = aU
	bZ = bw
	b0 = bx
	b1 = by
	df = jR
	b2 = bz
	b3 = bA
	b4 = bB
a9:
	if 1073741823 < df {
		ag = bY
		ah = bZ
		ai = b0
		aj = b1
		ak = b2
		al = b3
		am = b4
		goto p
	}
	hl = df + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = hl
	if hl != 0 {
		ag = bY
		ah = bZ
		ai = b0
		aj = b1
		ak = b2
		al = b3
		am = b4
		goto p
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	ag = bY
	ah = bZ
	ai = b0
	aj = b1
	ak = b2
	al = b3
	am = b4
p:
	if ah == 0 {
		goto q
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hm {
		goto q
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hn
	if hn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	if al == 0 {
		goto r
	}
	ho = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ho {
		goto r
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hp
	if hp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	if am == 0 {
		goto s
	}
	hq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hq {
		goto s
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hr
	if hr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	if ak == 0 {
		P = ag
		an = ai
		ao = aj
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hs {
		P = ag
		an = ai
		ao = aj
		goto h
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ht
	if ht != 0 {
		P = ag
		an = ai
		ao = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	P = ag
	an = ai
	ao = aj
h:
	hu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hu {
		goto Q
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hv
	if hv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	hw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hw {
		goto R
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hx
	if hx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b5 == 0 {
		goto t
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hy {
		goto t
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hz
	if hz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b6 == 0 {
		goto u
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hA {
		goto u
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hB
	if hB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
u:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b7 == 0 {
		bC = P
		goto g
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hC {
		bC = P
		goto g
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hD
	if hD != 0 {
		bC = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	bC = P
	goto g
H:
	switch l2 + -2 {
	case 0:
		cj = cc
		goto S
	case 1:
		goto ba
	default:
		goto aY
	}
I:
	ch = 0
	hN = m.G1
	hO = Fn526(m, l3, l1+l2<<2, b+80, ch, b+64, l2, cd, hN+14652, ch)
	a = m.M
	if hO < ch {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dk != 0 {
		bD = dk
		goto bb
	}
	hP = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < dl {
		goto bc
	}
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hQ))) = dl + 1
bc:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dm
	bD = dm
bb:
	if 1 < uint32(l2) {
		G = bD
		goto c
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if hR == 0 {
		hE = l2
		goto L
	}
	ci = l2 + 1
	if ci == 2 {
		G = bD
		goto c
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b+64+ci<<2)))
	if hS == 0 {
		hE = ci
		goto L
	}
	G = bD
	goto c
J:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dj + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	goto I
K:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < di {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = di + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	goto J
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dh {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dh + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	goto K
S:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < do {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = do + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dp {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dp + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	if cj != 0 {
		G = cj
		goto c
	}
	hT = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < dq {
		goto bi
	}
	hU = m.G5
	*(*int32)(unsafe.Add(a, uint32(hU))) = dq + 1
bi:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	G = dr
	goto c
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dn {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dn + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	cj = bE
	goto S
aZ:
	ds = aV + 7330
	goto a0
a1:
	dt = 2
	goto a2
T:
	db = 0
	dc = hi
	dd = hj
	goto P
U:
	hi = hh
	hj = 3774
	goto T
M:
	dR = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[2])))
	co = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[3])))
	ie = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, id, co, ie)
	a = m.M
	if aY == 0 {
		goto bk
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dS + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	I = aY
bm:
	ij = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ik = m.G43
	if ij == ik {
		goto bn
	}
	aq = I
	dZ = b + 84
	Q = 0
	d0 = -2147483647
bo:
	il = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	im = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	if J != 0 {
		goto bp
	}
	ea = Q
	eb = aq
bq:
	K = 0
	cZ = K
	c0 = K
	c1 = H
	c2 = ea
	c3 = K
	c4 = 3776
	c5 = K
	c6 = eb
	c7 = K
	c8 = K
	c9 = K
	da = K
br:
	if c6 == 0 {
		bl = cZ
		bm = c0
		bn = c1
		ad = c2
		bo = c3
		bp = c4
		bq = c5
		br = c7
		bs = c8
		bt = c9
		bu = da
		goto v
	}
	ay = cZ
	az = c0
	aA = c1
	aB = c2
	aC = c3
	aD = c4
	aE = c5
	aF = c6
	aG = c7
	aH = c8
	aI = c9
	aJ = da
w:
	g7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g7 {
		bl = ay
		bm = az
		bn = aA
		ad = aB
		bo = aC
		bp = aD
		bq = aE
		br = aG
		bs = aH
		bt = aI
		bu = aJ
		goto v
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g8
	if g8 != 0 {
		bl = ay
		bm = az
		bn = aA
		ad = aB
		bo = aC
		bp = aD
		bq = aE
		br = aG
		bs = aH
		bt = aI
		bu = aJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	bl = ay
	bm = az
	bn = aA
	ad = aB
	bo = aC
	bp = aD
	bq = aE
	br = aG
	bs = aH
	bt = aI
	bu = aJ
v:
	if ad == 0 {
		goto x
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g9 {
		goto x
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ha
	if ha != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if bu == 0 {
		bQ = bl
		bR = bm
		bS = bn
		bT = bo
		bU = bp
		bV = bq
		bW = br
		ae = bs
		af = bt
		goto y
	}
	aK = bl
	aL = bm
	aM = bn
	aN = bo
	aO = bp
	aP = bq
	aQ = br
	aR = bs
	aS = bt
	aT = bu
z:
	hb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hb {
		bQ = aK
		bR = aL
		bS = aM
		bT = aN
		bU = aO
		bV = aP
		bW = aQ
		ae = aR
		af = aS
		goto y
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hc
	if hc != 0 {
		bQ = aK
		bR = aL
		bS = aM
		bT = aN
		bU = aO
		bV = aP
		bW = aQ
		ae = aR
		af = aS
		goto y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	bQ = aK
	bR = aL
	bS = aM
	bT = aN
	bU = aO
	bV = aP
	bW = aQ
	ae = aR
	af = aS
y:
	if ae == 0 {
		goto A
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hd {
		goto A
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = he
	if he != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	if af == 0 {
		goto B
	}
	hf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hf {
		goto B
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hg
	if hg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	l = bQ
	n = bR
	o = c
	p = bS
	q = bT
	r = bU
	s = bV
	t = bW
	goto a
a5:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bs
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.G5
	h5 = m.Env.PyErr_GivenExceptionMatches(m, dA, h3)
	a = m.M
	if h5 == 0 {
		hh = h4
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	h6 = m.G5
	dB = Fn411(m, cm)
	a = m.M
	if dB == 0 {
		hh = h6
		goto U
	}
	B = dB
	goto N
a6:
	bF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	cn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dC {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dC + 1
bt:
	dD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dD + 1
bu:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	aX = cn
	dG = b + 80
	ap = bF
	dH = 1
	goto a7
a8:
	ia = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < dP {
		goto W
	}
	ib = m.G5
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = dQ
	if dQ != 0 {
		goto W
	}
	ic = m.G5
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
W:
	c = dJ
	goto M
bk:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto X
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, dT, ih)
	a = m.M
	if ii != 0 {
		goto bv
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	db = dU
	dc = c
	dd = 3776
	goto P
X:
	cp = Fn411(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if cp != 0 {
		I = cp
		goto bm
	}
	hi = c
	hj = 3776
	goto T
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bn:
	bG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dV + 1
bw:
	dW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dW + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	dX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	aq = bG
	dZ = b + 80
	Q = cq
	d0 = 2
	goto bo
by:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ec {
		goto Z
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ed
	if ed != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	ee = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ee {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ee + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	cr = 0
	e = m.Env.PyObject_VectorcallMethod(m, io, b+80, int32(-2147483645), cr)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		goto aa
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eg
	if eg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if e != 0 {
		goto bA
	}
	bH = 0
	l = bH
	n = cr
	o = c
	p = d
	q = bH
	r = 3778
	s = bH
	t = bH
	goto a
bp:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d1 + 1
bB:
	d = m.Env.PyObject_Vectorcall(m, aq, dZ, d0, J)
	a = m.M
	if Q == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	d4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d4 {
		goto ab
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d5
	if d5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d7 {
		goto ac
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d8
	if d8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	if d != 0 {
		goto by
	}
	ea = d9
	eb = d6
	goto bq
bA:
	ip = m.G31
	if e == ip {
		goto ad
	}
	iq = m.G30
	if e == iq {
		goto ad
	}
	ir = m.G5
	if e != ir {
		goto bC
	}
ad:
	is = m.G31
	ej = base.B2i32(e == is)
bD:
	if ej == 0 {
		goto bE
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if ek <= 1073741823 {
		goto bF
	}
	P = e
	an = c
	ao = d
	goto h
b:
	g6 = 0
	l = e
	n = aa
	o = c
	p = d
	q = ab
	r = ac
	s = g6
	t = g6
	goto a
D:
	aa = 0
	ab = cX
	ac = cY
	goto b
bC:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eh <= ei {
		ej = ei
		goto bD
	}
	cX = eh
	cY = 3779
	goto D
bE:
	it = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[6])))
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if en == 0 {
		goto bG
	}
	iv = m.T0[en].(func(*base.Module, int32, int32) int32)(m, d, em)
	a = m.M
	y = iv
bH:
	if y != 0 {
		goto bI
	}
	aa = cr
	ab = 0
	ac = 3782
	goto b
bF:
	el = ek + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = el
	bI = 0
	bY = e
	de = e
	bZ = bI
	b0 = c
	b1 = d
	df = el
	b2 = bI
	b3 = bI
	b4 = bI
	goto a9
bG:
	iw = m.Env.PyObject_GetAttr(m, d, em)
	a = m.M
	y = iw
	goto bH
bI:
	ix = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[7])))
	if y != eo {
		goto bJ
	}
	bJ = 0
E:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < es {
		goto ae
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = et
	if et != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	if bJ == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eu + 1
bL:
	ev = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[2])))
	cs = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[9])))
	iD = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iC, cs, iD)
	a = m.M
	if aZ == 0 {
		goto bM
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ew {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ew + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	bk = aZ
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	gZ = m.Env.PyObject_VectorcallMethod(m, jQ, b+80, int32(-2147483646), int32(0))
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g0 {
		goto af
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g1
	if g1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g2 {
		goto ag
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g3
	if g3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	if gZ == bP {
		goto bP
	}
	g4 = gZ
	g5 = bP
bQ:
	cW = 0
	bv = g4
	aU = e
	bw = g5
	bx = c
	by = d
	bz = cW
	bA = cW
	bB = cW
	goto o
bP:
	aa = bP
	ab = 0
	ac = 3783
	goto b
F:
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		goto ah
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gY
	if gY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ah:
	cZ = e
	c0 = cM
	c1 = d
	c2 = cN
	c3 = cV
	c4 = cO
	c5 = cU
	c6 = cP
	c7 = cQ
	c8 = cR
	c9 = cS
	da = cT
	goto br
ai:
	gW = 0
	cM = gW
	bj = gN
	cN = gO
	cO = gP
	cP = gW
	cQ = gQ
	cR = gR
	cS = gS
	cT = gT
	cU = gU
	cV = gV
	goto F
G:
	ax = 0
	gN = cJ
	gO = ax
	gP = cK
	gQ = ax
	gR = ax
	gS = ax
	gT = ax
	gU = cL
	gV = ax
	goto ai
bJ:
	ep = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iy = m.G36
	if ep == iy {
		iz = *(*int32)(unsafe.Add(a, uint32(y)+8))
		bJ = (iz ^ -1) & 1
		goto E
	}
	iA = m.G35
	if ep == iA {
		jX = *(*float64)(unsafe.Add(a, uint32(y)+8))
		bJ = base.F64_ne(jX, float64(0))
		goto E
	}
	eq = 0
	iB = m.Env.PyObject_RichCompare(m, y, eo, int32(3))
	a = m.M
	er = Fn424(m, iB)
	a = m.M
	if eq <= er {
		bJ = er
		goto E
	}
	cJ = y
	cK = 3782
	cL = eq
	goto G
bK:
	iH = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[8])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eC == 0 {
		goto bR
	}
	iJ = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	S = iJ
bS:
	if S != 0 {
		goto bT
	}
	eD = 0
	aa = eD
	ab = eD
	ac = 3784
	goto b
bM:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto aj
	}
	iE = m.G11
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, ex, iF)
	a = m.M
	if iG != 0 {
		goto bU
	}
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	ez = ey
	eA = 3783
bV:
	R = 0
	ay = e
	az = ez
	aA = d
	aB = R
	aC = R
	aD = eA
	aE = R
	aF = c
	aG = R
	aH = R
	aI = R
	aJ = R
	goto w
aj:
	ct = Fn411(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ct
	if ct != 0 {
		bk = ct
		goto bO
	}
	ez = 0
	eA = 3783
	goto bV
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bR:
	iK = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	S = iK
	goto bS
bT:
	v = m.Env.PyNumber_Negative(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	cu = 3784
	if v == 0 {
		cJ = S
		cK = cu
		cL = 0
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto ak
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eF
	if eF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	iL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iM = m.G36
	if iL != iM {
		goto bW
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		w = d
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
	w = d
al:
	eI = 0
	eJ = Fn560(m, v, w)
	a = m.M
	if eJ < eI {
		goto am
	}
	if eJ == 0 {
		goto bX
	}
	iN = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[8])))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if eL == 0 {
		goto bY
	}
	iP = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, c, eK)
	a = m.M
	L = iP
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	if L == 0 {
		goto am
	}
	eM = 0
	eN = Fn600(m, w, L)
	a = m.M
	if eM <= eN {
		goto b0
	}
	ar = 0
	cM = ar
	bj = w
	cN = ar
	cO = cu
	cP = L
	cQ = ar
	cR = ar
	cS = ar
	cT = v
	cU = eM
	cV = ar
	goto F
am:
	bi = 0
	gN = w
	gO = bi
	gP = cu
	gQ = bi
	gR = bi
	gS = bi
	gT = v
	gU = eI
	gV = bi
	goto ai
an:
	bh = 0
	aK = e
	aL = gK
	aM = d
	aN = bh
	aO = gL
	aP = bh
	aQ = bh
	aR = bh
	aS = bh
	aT = gM
	goto z
bW:
	eH = m.Env.PyNumber_Long(m, d)
	a = m.M
	if eH != 0 {
		w = eH
		goto al
	}
	gK = 0
	gL = 3784
	gM = v
	goto an
b1:
	iX = m.G31
	if z == iX {
		goto ao
	}
	iY = m.G30
	if z == iY {
		goto ao
	}
	iZ = m.G5
	if z != iZ {
		goto b2
	}
ao:
	i0 = m.G31
	e9 = base.B2i32(z == i0)
b3:
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto ap
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	if e9 == 0 {
		goto b4
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fc
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[12])))
	C = Fn383(m, i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	fd = 3788
	if C != 0 {
		goto b5
	}
	aa = fc
	ab = 0
	ac = fd
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e1 + 1
b6:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[9])))
	at = Fn383(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	if at != 0 {
		goto b7
	}
	gK = 0
	gL = 3785
	gM = c
	goto an
bX:
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto aq
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eY
	if eY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto i
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto i
bY:
	iQ = m.Env.PyObject_GetAttr(m, c, eK)
	a = m.M
	L = iQ
	goto bZ
b0:
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto as
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eS {
		goto at
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eT
	if eT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	if eN == 0 {
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eU + 1
b8:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	z = m.Env.PyObject_VectorcallMethod(m, iS, b+80, int32(-2147483647), as)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eV {
		goto au
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eW
	if eW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if z != 0 {
		goto b1
	}
	cX = as
	cY = 3787
	goto D
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e2 = m.Env.PyObject_VectorcallMethod(m, iW, b+80, int32(-2147483646), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto av
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e4
	if e4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e5 {
		goto aw
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e6
	if e6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aw:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	if e2 != 0 {
		g4 = e2
		g5 = cv
		goto bQ
	}
	aa = cv
	ab = 0
	ac = 3785
	goto b
b2:
	e7 = 0
	e8 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if e7 <= e8 {
		e9 = e8
		goto b3
	}
	cJ = z
	cK = 3787
	cL = e7
	goto G
b4:
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i6 = m.G36
	if i5 != i6 {
		goto b9
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		h = d
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fn + 1
	h = d
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	i7 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[14])))
	i8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fq == 0 {
		goto ca
	}
	i9 = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, g, fp)
	a = m.M
	i = i9
cb:
	if i != 0 {
		goto cc
	}
	aa = h
	ab = as
	ac = 3792
	goto b
b5:
	i3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i4 = m.G43
	if i3 == i4 {
		goto cd
	}
	cx = 0
	a0 = C
	fi = b + 84
	fj = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cx
	fk = Fn400(m, a0, fi, fj)
	a = m.M
	Fn369(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fl {
		goto ay
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fm
	if fm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ay:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	if fk != 0 {
		bv = fk
		aU = e
		bw = D
		bx = c
		by = d
		bz = D
		bA = D
		bB = D
		goto o
	}
	l = e
	n = D
	o = c
	p = d
	q = D
	r = fd
	s = D
	t = D
	goto a
cd:
	bK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fe {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fe + 1
cf:
	ff = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ff {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ff + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	fg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fg {
		goto az
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fh
	if fh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	cx = cw
	a0 = bK
	fi = b + 80
	fj = 2
	goto ce
b9:
	fo = m.Env.PyNumber_Long(m, d)
	a = m.M
	if fo != 0 {
		h = fo
		goto ax
	}
	cX = as
	cY = 3791
	goto D
ca:
	ja = m.Env.PyObject_GetAttr(m, g, fp)
	a = m.M
	i = ja
	goto cb
cc:
	jb = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[8])))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if fs == 0 {
		goto ch
	}
	jd = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, c, fr)
	a = m.M
	N = jd
ci:
	if N != 0 {
		goto cj
	}
	l = e
	n = h
	o = c
	p = d
	q = as
	r = 3793
	s = i
	t = 0
	goto a
ch:
	je = m.Env.PyObject_GetAttr(m, c, fr)
	a = m.M
	N = je
	goto ci
cj:
	ft = 3793
	fu = m.Env.PyObject_Size(m, i)
	a = m.M
	if fu == -1 {
		goto aA
	}
	T = m.Env.PyLong_FromSsize_t(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	if T == 0 {
		goto aA
	}
	fv = 0
	f = Fn628(m, N, T, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if f != 0 {
		goto ck
	}
	bL = 0
	a8 = N
	a9 = bL
	ba = ft
	bb = bL
	bc = bL
	bd = bL
	be = T
	bf = i
	bg = fv
j:
	cM = h
	bj = a8
	cN = a9
	cO = ba
	cP = 0
	cQ = bb
	cR = bc
	cS = bd
	cT = be
	cU = bf
	cV = bg
	goto F
aB:
	bO = 0
	a8 = gF
	a9 = bO
	ba = gG
	bb = gH
	bc = bO
	bd = bO
	be = bO
	bf = gI
	bg = gJ
	goto j
aA:
	gF = N
	gG = ft
	gH = 0
	gI = i
	gJ = 0
	goto aB
ck:
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto aC
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto aD
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[7])))
	fA = Fn403(m, f, jg)
	a = m.M
	if !(a1 <= fA) {
		l = e
		n = h
		o = c
		p = d
		q = a1
		r = 3794
		s = i
		t = f
		goto a
	}
	if fA == 0 {
		goto cl
	}
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[15])))
	U = m.Env.PyNumber_Multiply(m, ji, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if U != 0 {
		goto cm
	}
	l = e
	n = h
	o = c
	p = d
	q = a1
	r = 3795
	s = i
	t = f
	goto a
aE:
	cz = 0
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[7])))
	fQ = Fn778(m, h, jm)
	a = m.M
	if cz <= fQ {
		goto cn
	}
	l = e
	n = h
	o = c
	p = d
	q = cz
	r = 3800
	s = k
	t = f
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	k = a5
	goto aE
aF:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a4 = fO
	a5 = fP
	goto d
cl:
	cy = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[7])))
	fH = Fn401(m, f, jk)
	a = m.M
	if cy <= fH {
		goto co
	}
	l = e
	n = h
	o = c
	p = d
	q = cy
	r = 3796
	s = i
	t = f
	goto a
cm:
	fB = 0
	a2 = Fn592(m, U, i, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	if a2 == 0 {
		bM = 0
		ay = e
		az = h
		aA = d
		aB = bM
		aC = bM
		aD = 3795
		aE = i
		aF = U
		aG = f
		aH = bM
		aI = bM
		aJ = fB
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto aG
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(fE <= 1073741823) {
		a4 = b + 100
		a5 = a2
		goto d
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fF
	fG = b + 100
	if fF == 0 {
		fO = fG
		fP = a2
		goto aF
	}
	a4 = fG
	a5 = a2
	goto d
co:
	if fH == 0 {
		k = i
		goto aE
	}
	au = m.Env.PyNumber_Negative(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	if au == 0 {
		l = e
		n = h
		o = c
		p = d
		q = cy
		r = 3797
		s = i
		t = f
		goto a
	}
	V = 0
	a3 = Fn629(m, i, V, V, b+100, V, V, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	if a3 == 0 {
		fI = 0
		aK = e
		aL = h
		aM = d
		aN = fI
		aO = 3797
		aP = i
		aQ = f
		aR = fI
		aS = V
		aT = au
		goto z
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fJ {
		goto aH
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fK
	if fK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(fL <= 1073741823) {
		a4 = b + 104
		a5 = a3
		goto d
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fM
	fN = b + 104
	if fM != 0 {
		a4 = fN
		a5 = a3
		goto d
	}
	fO = fN
	fP = a3
	goto aF
cn:
	if fQ == 0 {
		goto cp
	}
	W = 0
	cA = Fn629(m, k, W, W, W, b+108, W, W, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	if cA != 0 {
		u = cA
		goto aI
	}
	l = e
	n = h
	o = c
	p = d
	q = W
	r = 3801
	s = k
	t = f
	goto a
aJ:
	l = e
	n = h
	o = c
	p = d
	q = cz
	r = 3803
	s = k
	t = f
	goto a
aI:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gb
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[16])))
	x = Fn383(m, jv)
	a = m.M
	if x == gb {
		goto aK
	}
	jw = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[17])))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if gd == 0 {
		goto cq
	}
	jy = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, g, gc)
	a = m.M
	F = jy
cr:
	if F != 0 {
		goto cs
	}
	gF = x
	gG = 3806
	gH = f
	gI = k
	gJ = u
	goto aB
cp:
	fR = Fn541(m, h)
	a = m.M
	if fR != -1 {
		goto ct
	}
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn != 0 {
		goto aJ
	}
ct:
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[15])))
	X = Fn727(m, jp, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	if X == 0 {
		goto aJ
	}
	E = m.Env.PyNumber_Add(m, k, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if E != 0 {
		goto cu
	}
	a6 = 0
	f0 = a6
	f1 = a6
	f2 = 3803
	f3 = X
	f4 = a6
	f5 = a6
	f6 = a6
cv:
	ay = e
	az = h
	aA = d
	aB = f0
	aC = f1
	aD = f2
	aE = k
	aF = f3
	aG = f
	aH = f4
	aI = f5
	aJ = f6
	goto w
cw:
	f7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f7 {
		goto aL
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f8
	if f8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aL:
	f9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f9 {
		goto aM
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ga
	if ga != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	u = cB
	goto aI
cu:
	fS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fS {
		goto aN
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fT
	if fT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fU
	jq = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[8])))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fW == fU {
		goto cx
	}
	js = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	O = js
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O != 0 {
		goto cz
	}
	l = e
	n = h
	o = c
	p = d
	q = E
	r = 3804
	s = k
	t = f
	goto a
cx:
	jt = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	O = jt
	goto cy
cz:
	av = m.Env.PyNumber_Negative(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	if av == 0 {
		fX = 0
		aK = e
		aL = h
		aM = d
		aN = E
		aO = 3804
		aP = k
		aQ = f
		aR = fX
		aS = fX
		aT = O
		goto z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fY {
		goto aO
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fZ
	if fZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	Y = 0
	cB = Fn629(m, E, Y, Y, b+104, Y, Y, Y, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cB
	if cB != 0 {
		goto cw
	}
	cC = 0
	f0 = cC
	f1 = E
	f2 = 3804
	f3 = av
	f4 = cC
	f5 = cC
	f6 = Y
	goto cv
aK:
	l = e
	n = h
	o = c
	p = d
	q = u
	r = 3806
	s = k
	t = f
	goto a
cq:
	jz = m.Env.PyObject_GetAttr(m, g, gc)
	a = m.M
	F = jz
	goto cr
cs:
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ge + 1
cA:
	gf = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	cD = 0
	j = m.Env.PyObject_VectorcallMethod(m, jB, b+80, int32(-2147483646), cD)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gg {
		goto aP
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gh
	if gh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	cE = 3807
	if j == 0 {
		gi = 0
		a8 = x
		a9 = F
		ba = cE
		bb = f
		bc = gi
		bd = cD
		be = gi
		bf = k
		bg = u
		goto j
	}
	jC = m.G31
	if j == jC {
		goto aQ
	}
	jD = m.G30
	if j == jD {
		goto aQ
	}
	jE = m.G5
	if j != jE {
		goto cB
	}
aQ:
	jF = m.G31
	gl = base.B2i32(j == jF)
cC:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if gl != 0 {
		goto cD
	}
	if 1073741823 < Z {
		goto aR
	}
	gm = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gm
	if gm != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	jG = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[15])))
	gn = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gn {
		A = cF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gn + 1
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[15])))
	A = jI
e:
	jJ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[6])))
	jK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if gq == 0 {
		goto cE
	}
	jL = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, g, gp)
	a = m.M
	aw = jL
cF:
	if aw != 0 {
		goto cG
	}
	a8 = x
	a9 = F
	ba = cE
	bb = f
	bc = A
	bd = cD
	be = 0
	bf = k
	bg = u
	goto j
cB:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gj <= gk {
		gl = gk
		goto cC
	}
	a8 = x
	a9 = F
	ba = cE
	bb = f
	bc = gj
	bd = j
	be = 0
	bf = k
	bg = u
	goto j
cD:
	if 1073741823 < Z {
		A = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	if Z == 1073741823 {
		A = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		A = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = j
	goto e
cE:
	jM = m.Env.PyObject_GetAttr(m, g, gp)
	a = m.M
	aw = jM
	goto cF
cG:
	jN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jO = m.G43
	if jN == jO {
		goto cH
	}
	gv = b + 80 | 4
	a7 = x
	cH = 0
	gw = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	cI = Fn400(m, a7, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cI
	Fn369(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gx {
		goto aS
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gy
	if gy != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gz {
		goto aT
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gA
	if gA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aT:
	gB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gB {
		goto aU
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gC
	if gC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aU:
	gD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gD {
		goto aV
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gE
	if gE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aV:
	if cI == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bv = cI
	aU = e
	bw = h
	bx = c
	by = d
	bz = u
	bA = k
	bB = f
	goto o
cH:
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	cG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gr + 1
cJ:
	gs = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gs + 1
cK:
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gt {
		goto aW
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gu
	if gu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	gv = b + 80
	a7 = cG
	cH = bN
	gw = 4
	goto cI
}
func Fn6765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, fH, b, c, fI, fJ, bP, fK, fL, fM, A, bQ, bR, fN, fO, T int32
	var bS, bT, bU, bV, bc, bW, fP, bd, fQ, U, bX, bY, fR, fS, fT, be int32
	var bZ, fU, fV, fW, fX, fY, fZ, f0, f1, b0, az, b1, f2, f3, s, f4 int32
	var f5, aA, aB, b2, b3, b4, b5, I, V, b6, b7, b8, bf, b9, ca, cb int32
	var cc, bg, cd, f6, bh, f7, W, ce, cf, f8, f9, ga, bi, t, gb, gc int32
	var aC, aD, cg, ch, ci, cj, J, X, ck, cl, cm, bj, cn, co, cp, cq int32
	var bk, cr, gd, bl, ge, Y, cs, ct, gf, gg, gh, bm, u, gi, gj, aE int32
	var aF, cu, cv, cw, cx, K, Z, cy, cz, cA, bn, cB, cC, cD, cE, bo int32
	var cF, gk, bp, gl, aa, cG, cH, gm, gn, gp, bq, v, gq, gr, aG, aH int32
	var cI, cJ, cK, cL, L, ab, cM, cN, cO, br, cP, cQ, cR, cS, w, cT int32
	var cU, gs, gt, gu, ac, gv, gw, gx, gy, aI, ad, cV, k, bs, cW, gz int32
	var gA, gB, cX, gC, gD, gE, ae, gF, gG, gH, gI, bt, af, x, cY, cZ int32
	var gJ, gK, gL, ag, c0, gM, gN, gO, gP, aJ, ah, aK, c1, gQ, gR, gS int32
	var c2, aL, c3, c4, c5, gT, c6, bu, gU, c7, gV, gW, l, c8, gX, c9 int32
	var gY, da, gZ, g0, h, db, dc, dd, g1, de, bv, g2, df, g3, g4, n int32
	var dg, g5, dh, g6, di, g7, g8, B, dj, dk, bw, dl, g9, ha, hb, ai int32
	var dm, dn, do, dp, dq, dr, ds, aj, dt, bx, hc, hd, ak, du, dv, dw int32
	var by, dx, dy, he, al, dz, dA, aM, dB, dC, aN, dD, dE, C, dF, dG int32
	var hf, hg, bz, dH, dI, hh, hi, hj, g, am, N, dJ, O, dK, an, aO int32
	var dL, hk, hl, o, dM, hm, hn, aP, bA, dN, dO, dP, dQ, ao, dR, bB int32
	var dS, dT, P, dU, dV, dW, ho, dX, dY, aQ, dZ, aR, d0, bC, hp, hq int32
	var ap, d1, d2, aq, hr, hs, ht, hu, d3, d4, bD, hv, hw, p, D, hx int32
	var hy, aS, aT, d5, d6, d7, d8, ar, d9, bE, ea, hz, hA, E, eb, F int32
	var ec, ed, ee, ef, eg, hB, hC, y, hD, hE, q, hF, hG, aU, bF, eh int32
	var ei, ej, ek, as, bG, el, em, at, en, eo, ep, eq, er, es, et, aV int32
	var eu, aW, hH, hI, au, ev, ew, ex, bH, ey, ez, hJ, av, z, eA, eB int32
	var eC, aX, eD, eE, eF, aY, eG, eH, eI, hK, eJ, hL, eK, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, Q, aZ, eL, bI, bJ, bK, aw, r, eM int32
	var eN, eO, eP, hW, hX, hY, hZ, h0, bL, eQ, eR, h1, bM, h2, h3, h4 int32
	var h5, h6, eS, h7, h8, h9, ia, R, eT, eU, eV, eW, eX, eY, ib, ic int32
	var id, G, eZ, e0, ie, ig, i, e1, e2, e3, e4, ih, ii, ij, ik, e5 int32
	var e6, e7, e8, H, e9, fa, il, im, ax, fb, fc, fd, fe, ff, S, a0 int32
	var a1, in, io, a2, fg, fh, fi, fj, fk, fl, bN, e, fm, a3, ip, a4 int32
	var a5, fn, fo, fp, fq, fr, fs, d, a6, ft, fu, j, a7, fv, fw, ay int32
	var a8, fx, fy, a9, fz, fA, ba, fB, fC, bb, fD, fE, iq, fF, ir, fG int32
	var bO int64
	_ = io
	f = 0
	fH = m.G0
	b = fH - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fI {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
		fG = f
	}
aO:
	m.G0 = b + 80
	return fG
f:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fG = ir
	goto aO
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6566(m, l0)
	a = m.M
	goto f
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 == 0 {
		goto h
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fx {
		goto h
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fy
	if fy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 == 0 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fz {
		goto i
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA
	if fA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba == 0 {
		goto j
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fB {
		goto j
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fC
	if fC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
j:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb == 0 {
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fD {
		goto k
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fE
	if fE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
k:
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iq == 0 {
		goto g
	}
	fF = m.G1
	Fn6730(m)
	a = m.M
	Fn6553(m, fF+93017, ay, fF+2799)
	a = m.M
	goto g
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a7 == 0 {
		ay = j
		goto d
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fv {
		ay = j
		goto d
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fw
	if fw != 0 {
		ay = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ay = j
	goto d
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		j = d
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ft {
		j = d
		goto c
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fu
	if fu != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	j = d
	goto c
b:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(fm)))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fm))) = ip
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	if a5 == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
m:
	if a4 == 0 {
		d = e
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fr {
		d = e
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fs
	if fs != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = e
	goto a
n:
	ff = m.Env.PyThreadState_Get(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == 0 {
		goto J
	}
	in = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if in == S {
		goto J
	}
	io = m.Env.PyException_SetTraceback(m, a1, S)
	a = m.M
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(ff)+88))
	*(*int32)(unsafe.Add(a, uint32(ff)+88)) = a1
	if a2 == 0 {
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fg {
		goto o
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fh
	if fh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	if a0 == 0 {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		goto p
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fj
	if fj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fk {
		goto q
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fl
	if fl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	e = 439
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eZ + 1
aP:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	i = m.Env.PyObject_VectorcallMethod(m, ig, b, int32(-2147483647), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	e4 = 436
	if i == e3 {
		e = e4
		goto b
	}
	ih = m.G31
	if i == ih {
		goto L
	}
	ii = m.G30
	if i == ii {
		goto L
	}
	ij = m.G5
	if i != ij {
		goto aQ
	}
L:
	ik = m.G31
	e6 = base.B2i32(i == ik)
aR:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e7 {
		goto M
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e8
	if e8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if e6 != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	e9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e9 + 1
aS:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ax = m.Env.PyObject_VectorcallMethod(m, im, b, int32(-2147483647), fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	fb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ax != 0 {
		goto aT
	}
	e = 437
	goto b
aU:
	Fn6522(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn6522(m, bJ)
	a = m.M
	Fn6522(m, bK)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+32))
	id = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6712(m, l1, ib, ic, id)
	a = m.M
	goto e
O:
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eX {
		e = D
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eY
	if eY != 0 {
		e = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = D
	goto b
r:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if R != 0 {
		goto aV
	}
	e = 433
	goto b
aW:
	h5 = m.G1
	h6 = m.Env.Py_EnterRecursiveCall(m, h5+19531)
	a = m.M
	if h6 != 0 {
		goto Q
	}
	eS = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, z, eJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eS != 0 {
		R = eS
		goto r
	}
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto Q
	}
	h8 = m.G1
	h9 = m.G12
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	m.Env.PyErr_SetString(m, ia, h8+56327)
	a = m.M
Q:
	R = 0
	goto r
s:
	aZ = 0
	Fn6522(m, aZ)
	a = m.M
	Fn6522(m, aZ)
	a = m.M
	Fn6522(m, aZ)
	a = m.M
	eL = m.G1
	Fn6553(m, eL+92984, 434, eL+2799)
	a = m.M
	Fn6713(m, l1, b+72, b+64, b+40)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aw == aZ {
		goto t
	}
	r = Fn6590(m, Q, aw, 0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eM {
		goto R
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eN
	if eN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		goto S
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eP
	if eP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	if r == 0 {
		goto t
	}
	hW = m.G31
	if r == hW {
		goto T
	}
	hX = m.G30
	if r == hX {
		goto T
	}
	hY = m.G5
	if r != hY {
		goto aX
	}
T:
	hZ = m.G31
	bL = base.B2i32(r == hZ)
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		goto U
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bL < 0 {
		goto t
	}
	if bL != 0 {
		goto aU
	}
	h1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6583(m, h1, bI, bJ, bK)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
t:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6712(m, l1, h2, h3, h4)
	a = m.M
	e = 433
	goto b
aZ:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hR
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	hS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
V:
	if av == 0 {
		goto u
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto u
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eB
	if eB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eC
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == eC {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eF
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY == eF {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eI
	if z == eI {
		goto e
	}
	hK = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[31])))
	hL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hL)+64))
	if eK != 0 {
		goto aW
	}
	hM = m.Env.PyObject_Call(m, z, eJ, int32(0))
	a = m.M
	R = hM
	goto r
W:
	if d4 != 0 {
		goto n
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[32])))
	p = Fn6544(m, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	D = 433
	if p == bD {
		e = D
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hy = m.G43
	if hx == hy {
		goto a0
	}
	ar = p
	d9 = b + 4
	bE = bD
	ea = -2147483648
a1:
	hz = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hz
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	hA = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[33])))
	if E == 0 {
		e = D
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eb + 1
a2:
	F = m.Env.PyObject_Vectorcall(m, ar, d9, ea, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	Fn6522(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	ee = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ef
	if ef != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	if F == eg {
		e = D
		goto b
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[34])))
	y = Fn6754(m, F, hC)
	a = m.M
	if y == 0 {
		e = D
		goto b
	}
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[35])))
	q = Fn6754(m, F, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto O
	}
	hF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hG = m.G43
	if hF == hG {
		goto a3
	}
	as = q
	bG = 0
	el = b + 4
	em = -2147483648
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	at = Fn6546(m, as, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	Fn6522(m, bG)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ep
	if at == ep {
		goto O
	}
	eq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eq {
		goto aa
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = er
	if er != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < es {
		goto ab
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = et
	if et != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn6718(m, l1, b+36, b+32, b+28)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eu + 1
a5:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[36])))
	au = m.Env.PyObject_VectorcallMethod(m, hI, b, int32(-2147483647), aW)
	a = m.M
	Fn6522(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	if au == aW {
		Q = y
		goto s
	}
	ev = Fn6729(m, l0, au, b+76)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ew {
		goto ac
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ex
	if ex != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if ev == 1 {
		goto aZ
	}
	if ev != 0 {
		Q = y
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ey {
		goto ad
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ez
	if ez != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = hJ
	z = y
	goto V
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	goto g
x:
	g = 0
	Fn6522(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	Fn6522(m, g)
	a = m.M
	Fn6522(m, g)
	a = m.M
	Fn6522(m, g)
	a = m.M
	Fn6522(m, g)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	if am == g {
		an = g
		aO = g
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dJ + 1
a7:
	O = *(*int32)(unsafe.Add(a, uint32(am)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if O != 0 {
		goto a8
	}
	an = N
	aO = 0
y:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[37])))
	o = Fn6544(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	dM = 430
	if o == dL {
		e = dM
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hn = m.G43
	if hm == hn {
		goto a9
	}
	ao = o
	dR = b + 4
	bB = 0
	dS = -2147483648
ba:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	P = Fn6546(m, ao, dR, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Fn6522(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto ae
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV
	if dV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dW
	if P == dW {
		e = dM
		goto b
	}
	ho = Fn6589(m, an, P)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto af
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dY
	if dY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	Fn6583(m, l1, an, am, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	if ho != 0 {
		goto bb
	}
	e = 429
	goto b
bc:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hj
	Fn6576(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
ag:
	if al == 0 {
		goto z
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aM == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aN == 0 {
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dD {
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dE
	if dE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dF + 1
bd:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	bz = m.Env.PyObject_VectorcallMethod(m, hg, b, int32(-2147483647), dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto ah
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bz != 0 {
		goto a6
	}
	d = 441
	goto a
ai:
	f4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f5 = m.G43
	if f4 == f5 {
		goto be
	}
	I = 0
	V = s
	b6 = b + 4
	b7 = -2147483648
bf:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	bf = Fn6546(m, V, b6, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	if I == b8 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto C
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto aj
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if bf != 0 {
		goto bg
	}
	d = 388
	goto a
aN:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bO
	fY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bO
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = az
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f3
	if l2 != 0 {
		av = b1
		z = b0
		goto V
	}
	Q = b0
	goto s
aM:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fU
	if l2 != 0 {
		al = bZ
		goto ag
	}
	goto x
aL:
	fJ = m.G5
	if l2 == fJ {
		goto bh
	}
	bP = 365
	if l2 == 0 {
		d = bP
		goto a
	}
	fK = m.G1
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetString(m, fM, fK+79133)
	a = m.M
	d = bP
	goto a
bh:
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
bi:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	T = m.Env.PyObject_VectorcallMethod(m, fO, b, int32(-2147483647), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto ak
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if T == 0 {
		d = 387
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto al
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bW = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[20])))
	bd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[21])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bd, fQ)
	a = m.M
	if U == bc {
		goto bj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	s = U
	goto ai
bj:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto am
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, bY, fS)
	a = m.M
	if fT != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = 388
	goto a
am:
	be = Fn6556(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	if be != 0 {
		s = be
		goto ai
	}
	d = 388
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
be:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
bm:
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto an
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	I = aA
	V = aB
	b6 = b
	b7 = 1
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	cd = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[20])))
	bh = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[22])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bh, f7)
	a = m.M
	if W == bg {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ce + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	t = W
bq:
	gb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gc = m.G43
	if gb == gc {
		goto br
	}
	J = 0
	X = t
	ck = b + 4
	cl = -2147483648
bs:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	bj = Fn6546(m, X, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	if J == cm {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto ao
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bj != 0 {
		goto bt
	}
	d = 389
	goto a
bo:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ap
	}
	f8 = m.G11
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cf, f9)
	a = m.M
	if ga != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = 389
	goto a
ap:
	bi = Fn6556(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if bi != 0 {
		t = bi
		goto bq
	}
	d = 389
	goto a
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
br:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cg + 1
bv:
	ch = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ch {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ch + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto aq
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	J = aC
	X = aD
	ck = b
	cl = 1
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	cr = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[20])))
	bl = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[23])))
	ge = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bl, ge)
	a = m.M
	if Y == bk {
		goto bx
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	u = Y
bz:
	gi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gj = m.G43
	if gi == gj {
		goto bA
	}
	K = 0
	Z = u
	cy = b + 4
	cz = -2147483648
bB:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	bn = Fn6546(m, Z, cy, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	if K == cA {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if bn != 0 {
		goto bC
	}
	d = 390
	goto a
bx:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, ct, gg)
	a = m.M
	if gh != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = 390
	goto a
as:
	bm = Fn6556(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	if bm != 0 {
		u = bm
		goto bz
	}
	d = 390
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bA:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cu + 1
bE:
	cv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto at
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	K = aE
	Z = aF
	cy = b
	cz = 1
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bn
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	cF = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[20])))
	bp = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[23])))
	gl = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bp, gl)
	a = m.M
	if aa == bo {
		goto bG
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	v = aa
bI:
	gq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gr = m.G43
	if gq == gr {
		goto bJ
	}
	L = 0
	ab = v
	cM = b + 4
	cN = -2147483648
bK:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	br = Fn6546(m, ab, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	if L == cO {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		goto au
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cS
	if cS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if br != 0 {
		goto bL
	}
	d = 391
	goto a
bG:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto av
	}
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, cH, gn)
	a = m.M
	if gp != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = 391
	goto a
av:
	bq = Fn6556(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	if bq != 0 {
		v = bq
		goto bI
	}
	d = 391
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bJ:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cI + 1
bN:
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cJ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cJ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		goto aw
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	L = aG
	ab = aH
	cM = b
	cN = 1
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if w == 0 {
		j = 393
		goto c
	}
	cT = 393
	cU = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[24])))
	gt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[25])))
	gu = m.Env.PyDict_SetItem(m, w, gs, gt)
	a = m.M
	if gu < 0 {
		d = cT
		goto a
	}
	ac = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	gw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	gx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	gy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[28])))
	aI = Fn6547(m, ac+779504, 8, gv, c, gw, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if aI == 0 {
		d = cT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = w
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
	if ad == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	if ad != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aI
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	k = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = 409
	if k == cV {
		d = bs
		goto a
	}
	cW = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[38])))
	gA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[39])))
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if gB < 0 {
		d = bs
		goto a
	}
	cX = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[24])))
	gD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[25])))
	gE = m.Env.PyDict_SetItem(m, k, gC, gD)
	a = m.M
	if gE < 0 {
		d = bs
		goto a
	}
	ae = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	gG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[27])))
	gH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	gI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	bt = Fn6547(m, ae+779520, 0, gF, c, gG, gH, gI)
	a = m.M
	if bt == 0 {
		j = 409
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = k
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	if af == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	x = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x == 0 {
		j = 417
		goto c
	}
	cY = 417
	cZ = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[24])))
	gK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[25])))
	gL = m.Env.PyDict_SetItem(m, x, gJ, gK)
	a = m.M
	if gL < 0 {
		d = cY
		goto a
	}
	ag = m.G1
	c0 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[42])))
	gN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[27])))
	gO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	aJ = Fn6547(m, ag+779536, c0, gM, c, gN, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if aJ == c0 {
		d = cY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = x
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	if ah == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = c1 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[44])))
	c2 = 0
	aL = m.Env.PyObject_VectorcallMethod(m, gS, b, int32(-2147483646), c2)
	a = m.M
	Fn6522(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	if aL == 0 {
		ay = 424
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c3 {
		goto ax
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = c4
	if c4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ax:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[45])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bQ
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, bu, c6)
	a = m.M
	l = gV
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c8 = 425
	if l == 0 {
		d = c8
		goto a
	}
	gX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[46])))
	gY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if da == 0 {
		goto bS
	}
	gZ = m.T0[da].(func(*base.Module, int32, int32) int32)(m, l, c9)
	a = m.M
	h = gZ
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h == 0 {
		d = c8
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ay
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dd + 1
bU:
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[45])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if df == 0 {
		goto bV
	}
	g3 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, bv, de)
	a = m.M
	n = g3
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	dg = 426
	if n == 0 {
		d = dg
		goto a
	}
	g5 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[47])))
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if di == 0 {
		goto bX
	}
	g7 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, n, dh)
	a = m.M
	B = g7
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if B == 0 {
		d = dg
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto az
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	dl = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	ai = m.Env.PyObject_VectorcallMethod(m, hb, b, int32(-2147483644), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	Fn6522(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dm {
		goto aA
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dn
	if dn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	if ai == dq {
		d = 425
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dr {
		goto aC
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds
	if ds != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn6718(m, l1, b+52, b+48, b+44)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt + 1
bZ:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[36])))
	ak = m.Env.PyObject_VectorcallMethod(m, hd, b, int32(-2147483647), bx)
	a = m.M
	Fn6522(m, aj)
	a = m.M
	if ak == bx {
		goto x
	}
	du = Fn6729(m, l0, ak, b+76)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto aD
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dw
	if dw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	if du == 1 {
		goto bc
	}
	if du != 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dx {
		goto aE
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dy
	if dy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al = he
	goto ag
bQ:
	gW = m.Env.PyObject_GetAttr(m, bu, c6)
	a = m.M
	l = gW
	goto bR
bS:
	g0 = m.Env.PyObject_GetAttr(m, l, c9)
	a = m.M
	h = g0
	goto bT
bV:
	g4 = m.Env.PyObject_GetAttr(m, bv, de)
	a = m.M
	n = g4
	goto bW
bX:
	g8 = m.Env.PyObject_GetAttr(m, n, dh)
	a = m.M
	B = g8
	goto bY
a8:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		an = N
		aO = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dK + 1
	an = N
	aO = O
	goto y
a9:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dO {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto aF
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dQ
	if dQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	ao = aP
	dR = b
	bB = bA
	dS = 1
	goto ba
bb:
	dZ = m.G1
	Fn6553(m, dZ+92984, 429, dZ+2799)
	a = m.M
	Fn6713(m, l1, b+56, b+60, b+68)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d0 + 1
b2:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[50])))
	ap = m.Env.PyObject_VectorcallMethod(m, hq, b, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn6522(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	if ap == 0 {
		e = 431
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto aG
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hr = m.G31
	if aq == hr {
		goto aH
	}
	hs = m.G30
	if aq == hs {
		goto aH
	}
	ht = m.G5
	if aq != ht {
		goto b3
	}
aH:
	hu = m.G31
	d4 = base.B2i32(aq == hu)
	goto W
b3:
	d3 = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if 0 <= d3 {
		d4 = d3
		goto W
	}
	e = 432
	goto b
a0:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5 + 1
b4:
	d6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d6 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d6 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto aI
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aI:
	ar = aT
	d9 = b
	bE = aS
	ea = 1
	goto a1
a3:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eh {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eh + 1
b6:
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ei + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	as = aU
	bG = bF
	el = b
	em = 1
	goto a4
aX:
	h0 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bL = h0
	goto aY
aV:
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eV {
		goto e
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eW
	if eW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
aQ:
	e5 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if e5 < 0 {
		e = e4
		goto b
	}
	e6 = e5
	goto aR
aT:
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		goto aK
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	if fe != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto n
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, hd, b, c, he, hf, cz, cA, hg, hh, hi, cB, cC, hj, bx, hk int32
	var az, cD, cE, hl, hm, hn, cF, by, ho, hp, cG, hq, cH, cI, N, hr int32
	var hs, aW, aX, cJ, cK, cL, cM, cN, ai, cO, aA, cP, aj, cQ, cR, cS int32
	var cT, cU, bz, cV, cW, cX, cY, aY, cZ, c0, bA, c1, c2, bB, ht, bC int32
	var U, hu, c3, bD, c4, bE, c5, hv, n, j, k, V, c6, c7, hw, hx int32
	var c8, c9, da, db, aZ, dc, dd, de, df, dg, dh, a0, di, dj, O, bF int32
	var dk, ak, dl, al, dm, o, E, dn, hy, bG, hz, aB, do, dp, hA, hB int32
	var hC, dq, bH, dr, p, hD, hE, hF, hG, ds, hH, dt, bI, du, bJ, bK int32
	var dv, dw, bL, dx, hI, aC, dy, bM, bN, dz, hJ, dA, bO, am, hK, hL int32
	var hM, a1, bP, dB, bQ, dC, hN, dD, bR, dE, hO, dF, aD, bS, hP, a2 int32
	var dG, dH, dI, hQ, hR, a3, dJ, dK, dL, dM, dN, dO, aE, bT, dP, bU int32
	var hS, dQ, hT, hU, W, dR, dS, hV, dT, hW, bV, hX, aF, dU, dV, hY int32
	var hZ, h0, dW, F, h1, dX, dY, dZ, d0, h2, h3, h4, h5, h6, h7, h8 int32
	var v, bW, d1, d2, h9, ia, an, aG, d3, d4, bX, d5, d6, P, X, a4 int32
	var a5, d7, Y, d8, d9, ea, eb, ec, ib, ed, bY, ic, ee, id, ie, ef int32
	var eg, eh, ei, ej, ek, ig, bZ, ih, aH, el, em, ii, ij, ik, en, G int32
	var il, im, ao, aI, eo, ep, b0, eq, er, Z, a6, a7, a8, es, in, a9 int32
	var et, eu, ev, ew, ex, ey, ez, io, eA, b1, ip, eB, iq, ir, r, eC int32
	var eD, is, it, iu, eE, aJ, eF, b2, eG, eH, eI, eJ, eK, ba, bb, iv int32
	var iw, aa, ix, iy, ap, H, eL, eM, eN, eO, iz, iA, aq, ar, eP, eQ int32
	var b3, eR, eS, ab, aK, bc, bd, eT, b4, eU, eV, be, iB, eW, b5, iC int32
	var eX, iD, iE, I, b6, iF, eY, iG, eZ, iH, iI, ac, e0, e1, b7, iJ int32
	var iK, iL, e2, e3, bf, e4, bg, iM, iN, aL, e5, e6, e7, b8, e8, e9 int32
	var J, s, t, iO, fa, b9, iP, fb, iQ, iR, K, fc, ca, iS, fd, iT int32
	var fe, iU, iV, w, ff, fg, fh, iW, iX, iY, iZ, aM, fi, cb, fj, fk int32
	var fl, fm, fn, fo, i0, fp, cc, i1, fq, i2, i3, ad, fr, fs, i4, i5 int32
	var ft, cd, i6, fu, i7, i8, u, fv, fw, i9, ja, jb, fx, aN, fy, ce int32
	var fz, fA, fB, fC, fD, jc, cf, Q, jd, fE, aO, bh, bi, bj, ae, R int32
	var je, fF, cg, jf, fG, jg, jh, L, ch, ji, fH, jj, fI, jk, jl, y int32
	var fJ, fK, fL, jm, jn, bk, jo, jp, aP, fM, fN, fO, fP, fQ, jq, fR int32
	var ci, jr, fS, js, jt, af, fT, fU, ju, jv, fV, cj, jw, fW, jx, jy int32
	var z, fX, fY, jz, ck, jA, jB, aQ, fZ, f0, f1, f2, f3, jC, jD, jE int32
	var jF, jG, jH, as, f4, bl, f5, jI, cl, at, ag, jJ, f6, cm, jK, f7 int32
	var jL, jM, cn, ah, jN, jO, jP, co, f8, f9, cp, ga, gb, cq, gc, gd int32
	var ge, bm, gf, gg, gh, gi, gj, gk, gl, gm, bn, gn, gp, gq, gr, gs int32
	var gt, cr, gu, cs, jQ, gv, jR, jS, x, gw, jT, jU, jV, jW, gx, gy int32
	var gz, gA, gB, jX, jY, aR, bo, jZ, gC, gD, gE, gF, j0, j1, aS, bp int32
	var j2, gG, gH, gI, gJ, gK, aT, au, av, j3, j4, j5, aw, ax, j6, j7 int32
	var j8, j9, ay, ka, kb, ct, cu, cv, cw, cx, gL, gM, gN, d, e, f int32
	var g, l, h, i, gO, bq, gP, gQ, gR, gS, gT, gU, A, B, C, D int32
	var br, gV, gW, aU, S, aV, T, bs, gX, gY, bt, gZ, g0, bu, g1, g2 int32
	var g3, g4, g5, g6, bv, g7, g8, bw, g9, ha, kc, hb, kd, hc int32
	var cy int64
	_ = hR
	q = 0
	hd = m.G0
	b = hd - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	he = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch he {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
		hc = q
	}
a1:
	m.G0 = b + 64
	return hc
l:
	kd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hc = kd
	goto a1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7807(m, l0)
	a = m.M
	goto l
e:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs == 0 {
		goto m
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gX {
		goto m
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY
	if gY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
m:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bt == 0 {
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gZ {
		goto n
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g0
	if g0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bu == 0 {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g1 {
		goto o
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g2
	if g2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
o:
	if T == 0 {
		goto p
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g3 {
		goto p
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g4
	if g4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g5 {
		goto q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g6
	if g6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bv == 0 {
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g7 {
		goto r
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = g8
	if g8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bw == 0 {
		goto s
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g9 {
		goto s
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ha
	if ha != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
s:
	kc = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	if kc == 0 {
		goto b
	}
	hb = m.G1
	Fn7925(m)
	a = m.M
	Fn7794(m, hb+70083, aV, hb+729)
	a = m.M
	goto b
c:
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br == 0 {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gV {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gW
	if gW != 0 {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = A
	S = B
	aV = C
	T = D
	goto e
a:
	gO = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = l
	if bq == 0 {
		goto t
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gP {
		goto t
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gQ
	if gQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gR {
		goto u
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gS
	if gS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if i == 0 {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gT {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gU
	if gU != 0 {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = d
	B = e
	C = f
	D = g
	goto c
W:
	gN = 0
	d = l1
	e = gN
	f = 122
	g = gN
	l = n
	h = j
	i = k
	goto a
X:
	d = l1
	e = gM
	f = 125
	g = 0
	l = n
	h = j
	i = k
	goto a
Y:
	gM = 0
	goto X
v:
	gL = 0
	d = ct
	e = gL
	f = cu
	g = gL
	l = cv
	h = cw
	i = cx
	goto a
d:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7923(m, ae, j6, j7, j8)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7773(m, j9)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	ka = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7773(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	kb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7773(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	d = ae
	e = aw
	f = ax
	g = 0
	l = bh
	h = bi
	i = bj
	goto a
a2:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto l
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	jJ = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[51])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if f7 == 0 {
		goto a3
	}
	jL = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, cm, f6)
	a = m.M
	cn = jL
a4:
	if cn != 0 {
		goto a5
	}
	ah = 0
	Fn7773(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn7773(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	Fn7773(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = Fn7924(m, l1, jO)
	a = m.M
	if jP != 0 {
		goto a6
	}
	aT = 138
j:
	au = 0
	av = aT
f:
	Fn7923(m, l1, at, cl, ag)
	a = m.M
	d = l1
	e = au
	f = av
	g = ah
	l = J
	h = s
	i = t
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4 + 1
a8:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	f5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f5 + 1
a9:
	jI = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	cl = Q
	at = bl
	ag = jI
	goto Z
w:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	Fn7773(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	Fn7773(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	Fn7773(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	Fn7922(m, ae, b+20, b+16, b+12)
	a = m.M
	Fn7921(m, ae, b+32, b+28, b+24)
	a = m.M
	je = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[52])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fG == R {
		goto ba
	}
	jg = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, cg, fF)
	a = m.M
	L = jg
bb:
	ch = 133
	if L != 0 {
		goto bc
	}
	aw = 0
	ax = ch
	goto d
aa:
	iO = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[52])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if fb == 0 {
		goto bd
	}
	iQ = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, b9, fa)
	a = m.M
	K = iQ
be:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	fc = 0
	ca = 133
	if K != 0 {
		goto bf
	}
	d = l1
	e = fc
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
ab:
	bB = b + 4
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bC = ht
bg:
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if U == 0 {
		goto bh
	}
	hu = m.G5
	if U != hu {
		goto bi
	}
bh:
	c3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if c3 != 0 {
		bC = c3
		goto bg
	}
	bD = 0
	n = bD
	j = bD
	k = bD
bj:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	c6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c6 + 1
bk:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	c8 = m.Env.PyObject_VectorcallMethod(m, hx, b, int32(-2147483647), c7)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if c8 == 0 {
		goto bl
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	if aZ == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if k == 0 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
bm:
	cV = Fn7920(m, l0, aj, b+60)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	if cV == 1 {
		goto bn
	}
	if cV == 0 {
		goto bo
	}
	aU = l1
	S = 0
	aV = 117
	T = cY
	goto e
z:
	A = l1
	B = bz
	C = 117
	D = 0
	goto c
ae:
	hr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hs = m.G43
	if hr == hs {
		goto bp
	}
	cN = b + 4
	ai = 0
	cO = -2147483648
	aA = N
bq:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = Fn7787(m, aA, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	if ai == cP {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if aj != 0 {
		goto bm
	}
	bz = cS
	goto z
ag:
	bz = 0
	goto z
a0:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = cy
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cy
	cH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hq
	if l2 != 0 {
		J = cI
		s = cG
		t = cH
		goto aa
	}
	bh = cI
	bi = cG
	bj = cH
	goto w
aZ:
	if l2 == 0 {
		goto ag
	}
	goto ab
aY:
	hf = m.G5
	if l2 == hf {
		goto br
	}
	cz = 0
	cA = 116
	if l2 != 0 {
		goto bs
	}
	A = l1
	B = cz
	C = cA
	D = 0
	goto c
br:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	cC = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[54])))
	bx = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[55])))
	hk = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bx, hk)
	a = m.M
	if az == cB {
		goto bt
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	N = az
	goto ae
bs:
	hg = m.G1
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+79133)
	a = m.M
	A = l1
	B = cz
	C = cA
	D = 0
	goto c
bt:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ah
	}
	hl = m.G11
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, cE, hm)
	a = m.M
	if hn != 0 {
		goto bv
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cF
	bz = cF
	goto z
ah:
	by = Fn7797(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	if by != 0 {
		N = by
		goto ae
	}
	goto ag
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bp:
	aW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cJ + 1
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	cN = b
	ai = aW
	cO = 1
	aA = aX
	goto bq
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto ab
bn:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 + 1
by:
	bE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = c5 + 1
bz:
	hv = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	n = U
	j = bE
	k = hv
	goto bj
bl:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	if O != 0 {
		goto bA
	}
	dk = 0
	o = dk
	E = dk
D:
	dn = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[54])))
	bG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[56])))
	hz = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bG, hz)
	a = m.M
	if aB == 0 {
		goto bB
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		p = aB
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 1
	p = aB
ak:
	if o == p {
		a2 = 1
		goto E
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+84))
	if -1 < hE {
		goto F
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if hF&64 == 0 {
		goto F
	}
	hG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if -1 < ds {
		goto al
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if hH&64 == 0 {
		goto al
	}
	dt = 1
	if o == p {
		aC = dt
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bI == 0 {
		goto bC
	}
	du = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= du {
		goto bD
	}
	dy = 0
bE:
	a2 = dy
E:
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dG {
		goto am
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dH
	if dH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dI
	if O == dI {
		goto an
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if hQ == E {
		goto an
	}
	hR = m.Env.PyException_SetTraceback(m, O, E)
	a = m.M
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = O
	if a3 == 0 {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	if o == 0 {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	if a2 != 0 {
		goto bF
	}
	d = l1
	e = aE
	f = 119
	g = 0
	l = n
	h = j
	i = k
	goto a
bA:
	ak = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dl + 1
bG:
	al = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	if al == 0 {
		o = ak
		E = 0
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dm {
		o = ak
		E = al
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dm + 1
	o = ak
	E = al
	goto D
bB:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ao
	}
	hA = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dp, hB)
	a = m.M
	if hC != 0 {
		goto bH
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dq
	dr = dq
bI:
	d = l1
	e = dr
	f = 120
	g = 0
	l = n
	h = j
	i = k
	goto a
ao:
	bH = Fn7797(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	if bH != 0 {
		p = bH
		goto ak
	}
	dr = 0
	goto bI
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
F:
	hP = m.Env.PyErr_GivenExceptionMatches(m, o, p)
	a = m.M
	a2 = hP
	goto E
al:
	if ds&67108864 == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= bM {
		goto bJ
	}
	bS = 0
ap:
	a2 = bS
	goto E
g:
	dy = aC
	goto bE
bC:
	bL = o
bK:
	if bL == 0 {
		goto bL
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if dx != p {
		bL = dx
		goto bK
	}
	aC = dt
	goto g
bD:
	bJ = bI + 16
	bK = du + -1
bM:
	dv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dw = base.B2i32(dv == p)
	if dv == p {
		aC = dw
		goto g
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto bM
	}
	aC = dw
	goto g
bL:
	hI = m.G14
	aC = base.B2i32(p == hI)
	goto g
bJ:
	bN = p + 16
	dz = bM
bN:
	hJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if o == hJ {
		goto bO
	}
	dA = dz + -1
	if dA != 0 {
		bN = bN + 4
		dz = dA
		goto bN
	}
	bO = 0
bP:
	am = *(*int32)(unsafe.Add(a, uint32(p+16+bO<<2)))
	hK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < hL {
		goto h
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if hM&64 == 0 {
		goto h
	}
	a1 = 1
	if o == am {
		aD = a1
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bP == 0 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if dB < 1 {
		goto h
	}
	bQ = bP + 16
	dC = dB
bR:
	hN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hN == am {
		aD = a1
		goto i
	}
	dD = dC + -1
	if dD == 0 {
		goto h
	}
	bQ = bQ + 4
	dC = dD
	goto bR
bO:
	bS = 1
	goto ap
i:
	bS = aD
	goto ap
bS:
	aD = 0
	goto i
h:
	dF = bO + 1
	if dF != bM {
		bO = dF
		goto bP
	}
	goto bS
bQ:
	bR = o
bT:
	if bR == 0 {
		goto bU
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if dE != am {
		bR = dE
		goto bT
	}
	aD = a1
	goto i
bU:
	hO = m.G14
	if am == hO {
		aD = a1
		goto i
	}
	goto h
bF:
	bT = m.G1
	Fn7794(m, bT+69793, 119, bT+729)
	a = m.M
	Fn7921(m, l1, b+52, b+48, b+56)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[57])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if dQ == 0 {
		goto bV
	}
	hT = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bU, dP)
	a = m.M
	W = hT
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	if W != 0 {
		goto bX
	}
	d = l1
	e = aE
	f = 121
	g = 0
	l = n
	h = j
	i = k
	goto a
bV:
	hU = m.Env.PyObject_GetAttr(m, bU, dP)
	a = m.M
	W = hU
	goto bW
bX:
	dR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hV = m.G5
	if W != hV {
		goto ar
	}
	dT = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[54])))
	bV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[58])))
	hX = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bV, hX)
	a = m.M
	if aF == 0 {
		goto bY
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dU {
		F = aF
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU + 1
	F = aF
as:
	h1 = m.G56
	dX = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+52))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if dZ == 0 {
		goto at
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if d0 == 0 {
		goto at
	}
	h2 = m.G56
	h3 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, h2, F)
	a = m.M
	v = h3
au:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	bW = 122
	if v != 0 {
		goto bZ
	}
	d = l1
	e = F
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
ar:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ej
	ek = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[54])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[58])))
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bZ, ih)
	a = m.M
	if aH == ej {
		goto b0
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		G = aH
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = el + 1
	G = aH
av:
	il = *(*int32)(unsafe.Add(a, uint32(G)+4))
	im = m.G43
	if il == im {
		goto b1
	}
	Z = G
	a6 = -2147483648
	a7 = 0
	a8 = bB
J:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	in = Fn7787(m, Z, a8, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = in
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 == es {
		goto K
	}
	et = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < et {
		goto K
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eu
	if eu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
K:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ey == 0 {
		gM = ev
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ez
	io = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[57])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if eB == ez {
		goto b2
	}
	iq = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, b1, eA)
	a = m.M
	r = iq
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	eC = 126
	if r == 0 {
		ct = l1
		cu = eC
		cv = n
		cw = j
		cx = k
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eD + 1
b4:
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = is
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	eE = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, iu, b, int32(-2147483646), eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eF {
		goto L
	}
	b2 = eF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		eH = b2
		goto b5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG
b5:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aJ != 0 {
		goto b6
	}
	d = l1
	e = eE
	f = eC
	g = 0
	l = n
	h = j
	i = k
	goto a
bY:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto b7
	}
	hY = m.G11
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, dV, hZ)
	a = m.M
	if h0 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dW = Fn7797(m, bV)
	a = m.M
	if dW == 0 {
		goto W
	}
	F = dW
	goto as
at:
	if dY == 0 {
		goto b8
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	if h4 != 0 {
		h5 = m.G56
		h6 = Fn7798(m, h5, F)
		a = m.M
		v = h6
		goto au
	}
b8:
	h7 = m.G56
	h8 = Fn7799(m, h7, F)
	a = m.M
	v = h8
	goto au
bZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ia = m.G43
	if h9 == ia {
		goto b9
	}
	P = 0
	X = v
	a4 = bB
	a5 = -2147483648
M:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Y = Fn7787(m, X, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	if P == d7 {
		goto N
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto N
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		goto ay
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ec
	if Y != 0 {
		goto ca
	}
	d = l1
	e = ec
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
b9:
	an = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3 + 1
cb:
	d4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d4 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	bX = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d5 {
		P = aG
		X = an
		a4 = b
		a5 = bX
		goto M
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	if d6 != 0 {
		P = aG
		X = an
		a4 = b
		a5 = bX
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	P = aG
	X = an
	a4 = b
	a5 = bX
	goto M
ca:
	ib = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[57])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ic)+76))
	if ee == 0 {
		goto cd
	}
	id = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, bY, ed, Y)
	a = m.M
	ef = id
ce:
	eg = 0
	if eg <= ef {
		goto cf
	}
	d = l1
	e = eg
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
cd:
	ie = m.Env.PyObject_SetAttr(m, bY, ed, Y)
	a = m.M
	ef = ie
	goto ce
cf:
	eh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ar
b0:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto cg
	}
	ii = m.G11
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, em, ij)
	a = m.M
	if ik == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	en = Fn7797(m, bZ)
	a = m.M
	if en == 0 {
		goto Y
	}
	G = en
	goto av
b1:
	ao = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	aI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eo {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo + 1
ch:
	ep = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ep {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep + 1
ci:
	b0 = 1
	eq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eq {
		Z = aI
		a6 = b0
		a7 = ao
		a8 = b
		goto J
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = er
	if er != 0 {
		Z = aI
		a6 = b0
		a7 = ao
		a8 = b
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = aI
	a6 = b0
	a7 = ao
	a8 = b
	goto J
b2:
	ir = m.Env.PyObject_GetAttr(m, b1, eA)
	a = m.M
	r = ir
	goto b3
b6:
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aA:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	bb = 127
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[60])))
	aa = Fn7786(m, iw)
	a = m.M
	if aa == 0 {
		d = l1
		e = ba
		f = bb
		g = 0
		l = n
		h = j
		i = k
		goto a
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[61])))
	ap = Fn7786(m, iy)
	a = m.M
	if ap == 0 {
		d = l1
		e = ba
		f = bb
		g = aa
		l = n
		h = j
		i = k
		goto a
	}
	H = Fn7792(m, aa, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if H == 0 {
		d = l1
		e = ap
		f = bb
		g = aa
		l = n
		h = j
		i = k
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	eN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eN {
		goto aC
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eO
	if eO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	iz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iA = m.G43
	if iz == iA {
		goto cj
	}
	ab = H
	aK = 0
	bc = -2147483648
	bd = bB
O:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	b4 = Fn7787(m, ab, bd, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	Fn7773(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	if b4 != 0 {
		goto ck
	}
	d = l1
	e = be
	f = bb
	g = 0
	l = n
	h = j
	i = k
	goto a
cj:
	aq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eP + 1
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eQ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eQ + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	b3 = 1
	eR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eR {
		ab = ar
		aK = aq
		bc = b3
		bd = b
		goto O
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eS
	if eS != 0 {
		ab = ar
		aK = aq
		bc = b3
		bd = b
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ab = ar
	aK = aq
	bc = b3
	bd = b
	goto O
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	iB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[52])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if eX == 0 {
		goto cn
	}
	iD = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, b5, eW)
	a = m.M
	I = iD
co:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	b6 = 128
	if I != 0 {
		goto cp
	}
	d = l1
	e = be
	f = b6
	g = 0
	l = n
	h = j
	i = k
	goto a
cn:
	iE = m.Env.PyObject_GetAttr(m, b5, eW)
	a = m.M
	I = iE
	goto co
cp:
	iF = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[62])))
	iG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eZ == 0 {
		goto cq
	}
	iH = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, I, eY)
	a = m.M
	ac = iH
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	if ac != 0 {
		goto cs
	}
	d = l1
	e = be
	f = b6
	g = 0
	l = n
	h = j
	i = k
	goto a
cq:
	iI = m.Env.PyObject_GetAttr(m, I, eY)
	a = m.M
	ac = iI
	goto cr
cs:
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e0 {
		goto aE
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e1
	if e1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iL = m.Env.PyObject_SetItem(m, ac, iJ, iK)
	a = m.M
	if !(b7 <= iL) {
		d = l1
		e = b7
		f = b6
		g = 0
		l = n
		h = j
		i = k
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aF
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e4 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e4 + 1
ct:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[63])))
	aL = m.Env.PyObject_VectorcallMethod(m, iN, b, int32(-2147483647), bg)
	a = m.M
	Fn7773(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	if aL == bg {
		bh = n
		bi = j
		bj = k
		goto w
	}
	e5 = Fn7920(m, l0, aL, b+60)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if e5 == 1 {
		goto a2
	}
	if e5 != 0 {
		bh = n
		bi = j
		bj = k
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	J = n
	s = j
	t = k
	goto aa
bd:
	iR = m.Env.PyObject_GetAttr(m, b9, fa)
	a = m.M
	K = iR
	goto be
bf:
	iS = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[62])))
	iT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fe == 0 {
		goto cu
	}
	iU = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, K, fd)
	a = m.M
	w = iU
cv:
	if w != 0 {
		goto cw
	}
	d = l1
	e = fc
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
cu:
	iV = m.Env.PyObject_GetAttr(m, K, fd)
	a = m.M
	w = iV
	goto cv
cw:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fh + 1
cx:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iW
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aM = m.Env.PyObject_VectorcallMethod(m, iZ, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if fi < 1073741824 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
P:
	fm = 0
	if aM != 0 {
		goto cz
	}
	d = l1
	e = fm
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
cy:
	cb = fi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fk = cb
cB:
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fl
	if fl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto P
cA:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fj {
		goto P
	}
	fk = fj
	goto cB
cz:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto aJ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	i0 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[57])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if fq == 0 {
		goto cC
	}
	i2 = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, cc, fp)
	a = m.M
	ad = i2
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	if ad != 0 {
		goto cE
	}
	d = l1
	e = fm
	f = 134
	g = 0
	l = J
	h = s
	i = t
	goto a
cC:
	i3 = m.Env.PyObject_GetAttr(m, cc, fp)
	a = m.M
	ad = i3
	goto cD
cE:
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fr {
		goto aK
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fs
	if fs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	i4 = m.G5
	if ad == i4 {
		goto k
	}
	i5 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[57])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fu == 0 {
		goto cF
	}
	i7 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, cd, ft)
	a = m.M
	u = i7
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	fv = 135
	if u == 0 {
		ct = l1
		cu = fv
		cv = J
		cw = s
		cx = t
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fw + 1
cH:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	fx = 0
	aN = m.Env.PyObject_VectorcallMethod(m, jb, b, int32(-2147483646), fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		goto Q
	}
	ce = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		fA = ce
		goto cI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fz {
		goto Q
	}
	fA = fz
cI:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if aN != 0 {
		goto cJ
	}
	d = l1
	e = fx
	f = fv
	g = 0
	l = J
	h = s
	i = t
	goto a
k:
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cf = jc
cK:
	Q = *(*int32)(unsafe.Add(a, uint32(cf)))
	if Q == 0 {
		goto cL
	}
	jd = m.G5
	if Q != jd {
		goto a7
	}
cL:
	fE = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if fE != 0 {
		cf = fE
		goto cK
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	cl = aO
	at = aO
	ag = aO
	goto Z
cF:
	i8 = m.Env.PyObject_GetAttr(m, cd, ft)
	a = m.M
	u = i8
	goto cG
cJ:
	fC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto k
ba:
	jh = m.Env.PyObject_GetAttr(m, cg, fF)
	a = m.M
	L = jh
	goto bb
bc:
	ji = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[62])))
	jj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if fI == 0 {
		goto cM
	}
	jk = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, L, fH)
	a = m.M
	y = jk
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if y == 0 {
		aw = L
		ax = ch
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fJ {
		goto aL
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fK
	if fK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fL + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	jm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jm
	bk = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[64])))
	aP = m.Env.PyObject_VectorcallMethod(m, jp, b, int32(-2147483645), bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	Fn7773(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	if aP == fO {
		aw = bk
		ax = ch
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	jq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[57])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fS == 0 {
		goto cP
	}
	js = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, ci, fR)
	a = m.M
	af = js
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	if af != 0 {
		goto cR
	}
	aw = bk
	ax = 134
	goto d
cM:
	jl = m.Env.PyObject_GetAttr(m, L, fH)
	a = m.M
	y = jl
	goto cN
cP:
	jt = m.Env.PyObject_GetAttr(m, ci, fR)
	a = m.M
	af = jt
	goto cQ
cR:
	fT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ju = m.G5
	if af == ju {
		goto aP
	}
	jv = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[57])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fW == 0 {
		goto cS
	}
	jx = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, cj, fV)
	a = m.M
	z = jx
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	fX = 135
	if z != 0 {
		goto cU
	}
	aw = 0
	ax = fX
	goto d
aP:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7923(m, ae, jC, jD, jE)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7823(m, ae, jF, jG, jH)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	ct = ae
	cu = 131
	cv = bh
	cw = bi
	cx = bj
	goto v
cS:
	jy = m.Env.PyObject_GetAttr(m, cj, fV)
	a = m.M
	z = jy
	goto cT
cU:
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fY + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	jz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jz
	ck = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[65])))
	aQ = m.Env.PyObject_VectorcallMethod(m, jB, b, int32(-2147483646), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	Fn7773(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto aQ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aQ:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f1
	if aQ == f1 {
		aw = ck
		ax = fX
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f2 {
		goto aR
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f3
	if f3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto aP
a3:
	jM = m.Env.PyObject_GetAttr(m, cm, f6)
	a = m.M
	cn = jM
	goto a4
a6:
	cr = m.G1
	Fn7794(m, cr+69793, 138, cr+729)
	a = m.M
	Fn7921(m, l1, b+36, b+44, b+40)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[66])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if gv == 0 {
		goto cW
	}
	jR = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, cs, gu)
	a = m.M
	x = jR
cX:
	gw = 140
	if x == 0 {
		aT = gw
		goto j
	}
	jT = m.G31
	if x == jT {
		goto aS
	}
	jU = m.G30
	if x == jU {
		goto aS
	}
	jV = m.G5
	if x != jV {
		goto cY
	}
aS:
	jW = m.G31
	gy = base.B2i32(x == jW)
cZ:
	gz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gz {
		goto aT
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gA
	if gA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	if gy == 0 {
		goto c0
	}
	gB = 141
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[67])))
	aR = Fn7786(m, jY)
	a = m.M
	if aR == 0 {
		aT = gB
		goto j
	}
	bo = 0
	jZ = m.G5
	Fn7828(m, aR, bo, bo, jZ)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gC {
		au = bo
		av = gB
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gD
	gE = 141
	if gD == 0 {
		gJ = aR
		gK = gE
		goto aU
	}
	au = bo
	av = gE
	goto f
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ga = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ga {
		goto aW
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gb
	if gb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gc {
		goto aX
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gd
	if gd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aX:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = cl
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	if bm == gf {
		goto R
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gg {
		goto R
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gh
	if gh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
R:
	if at == 0 {
		goto S
	}
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gi {
		goto S
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gj
	if gj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	if ag == 0 {
		goto T
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gk {
		goto T
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gl
	if gl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = J
	if bn == 0 {
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gn {
		goto U
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gp
	if gp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
U:
	if s == 0 {
		goto V
	}
	gq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gq {
		goto V
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gr
	if gr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if t == 0 {
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gs {
		goto b
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
cW:
	jS = m.Env.PyObject_GetAttr(m, cs, gu)
	a = m.M
	x = jS
	goto cX
cY:
	gx = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gx < 0 {
		au = x
		av = gw
		goto f
	}
	gy = gx
	goto cZ
aU:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	aT = gK
	goto j
c0:
	gF = 143
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[68])))
	aS = Fn7786(m, j1)
	a = m.M
	if aS == 0 {
		aT = gF
		goto j
	}
	bp = 0
	j2 = m.G5
	Fn7828(m, aS, bp, bp, j2)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gG {
		au = bp
		av = gF
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gH
	gI = 143
	if gH != 0 {
		au = bp
		av = gI
		goto f
	}
	gJ = aS
	gK = gI
	goto aU
}
func Fn8546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, iC, b, dn, bB, do, cj, dp, ck, dq, cl, dr, iD, iE, cm, ds int32
	var cn, dt, co, du, bC, iF, iG, iH, iI, iJ, dv, dw, cp, cq, iK, cr int32
	var cs, T, U, iL, iM, iN, iO, dx, iP, ct, cu, w, V, iQ, g, dy int32
	var dz, D, aS, dA, dB, iR, dC, iS, dD, iT, iU, W, X, iV, iW, i int32
	var dE, dF, dG, dH, dI, dJ, dK, iX, cv, iY, aT, dL, dM, iZ, i0, i1 int32
	var dN, x, i2, dO, i3, dP, i4, i5, l, bD, dQ, dR, i6, dS, i7, dT int32
	var i8, i9, bE, cw, dU, t, dV, dW, ja, cx, jb, aU, dX, dY, jc, jd int32
	var je, dZ, n, jf, jg, d0, d1, d2, jh, bF, cy, d3, E, N, bG, d4 int32
	var d5, d6, d7, ji, d8, cz, jj, jk, cA, d9, jl, jm, jn, jo, ea, eb int32
	var bH, ec, ed, ee, ef, eg, eh, ei, jp, cB, jq, aV, ej, ek, jr, js int32
	var jt, el, y, ju, em, jv, en, jw, jx, r, eo, ep, jy, eq, jz, er int32
	var jA, jB, O, es, cC, et, jC, cD, jD, aW, eu, ev, jE, jF, jG, ew int32
	var Y, jH, jI, cE, cF, ex, ey, ez, eA, aX, eB, Z, eC, e, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, cG, eL, jJ, jK, jL, jM, eM, eN, eO, eP int32
	var cH, jN, jO, F, jP, jQ, cI, cJ, eQ, eR, eS, eT, aY, eU, cK, eV int32
	var aZ, eW, eX, aa, eY, eZ, e0, jR, cL, jS, a0, e1, e2, jT, jU, jV int32
	var e3, z, jW, e4, jX, e5, jY, jZ, u, e6, e7, j0, e8, j1, e9, j2 int32
	var j3, ab, a1, j4, j5, cM, cN, fa, fb, fc, fd, ac, a2, fe, ff, j int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, j6, j7, j8, j9, ka, kb int32
	var kc, k, fq, kd, ke, fr, fs, bI, ft, kf, fu, cO, fv, fw, a3, kg int32
	var kh, ki, kj, cP, fx, fy, fz, kk, kl, km, bJ, fA, cQ, fB, cR, fC int32
	var fD, a4, a5, fE, fF, o, fG, fH, kn, cS, P, a6, fI, ko, kp, fJ int32
	var fK, fL, fM, fN, fO, c, f, fP, kq, kr, fQ, fR, bK, fS, ks, fT int32
	var cT, fU, fV, a7, kt, ku, kv, kw, cU, fW, fX, fY, kx, ky, kz, bL int32
	var fZ, cV, f0, cW, f1, f2, a8, a9, f3, f4, f5, p, f6, f7, kA, cX int32
	var Q, ba, f8, kB, kC, f9, ga, gb, gc, gd, q, s, ge, gf, gg, kD int32
	var cY, kE, bb, gh, gi, kF, kG, kH, gj, d, bc, kI, gk, kJ, kK, cZ int32
	var gl, kL, gm, A, kM, kN, kO, kP, kQ, bM, gn, gp, kR, gq, kS, bN int32
	var c0, gr, gs, gt, gu, gv, bd, gw, c1, c2, c3, kT, kU, gx, gy, kV int32
	var c4, gz, kW, gA, B, kX, kY, kZ, k0, k1, bO, gB, gC, k2, k3, k4 int32
	var k5, k6, gD, k7, k8, k9, la, lb, gE, lc, ld, le, lf, C, lg, lh int32
	var li, lj, lk, bP, gF, gG, c5, c6, G, gH, ll, lm, h, gI, gJ, gK int32
	var ln, lo, bQ, gL, gM, gN, gO, v, lp, lq, lr, ls, gP, gQ, c7, gR int32
	var gS, gT, gU, c8, c9, gV, gW, gX, lt, gY, gZ, lu, lv, lw, da, g0 int32
	var g1, g2, lx, g3, g4, ly, lz, lA, db, dc, dd, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, de, hd, he, hf, hg, bR, bS, bT, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, hh, hi, hj, bU, df, am, an, ao, ap, aq, ar, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, dg, dh, di, dj, dk int32
	var dl, hw, bV, bW, bX, bY, bZ, b0, b1, b2, hx, hy, b3, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, hU, hV, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, hW, hX, aL, bo, bp, bq, br, bs, bt, bu, bv, bw, hY, hZ, b4 int32
	var b5, b6, R, b7, b8, b9, S, h0, h1, h2, h3, h4, ca, cb, h5, H int32
	var I, J, K, h6, h7, h8, h9, ia, ib, aM, aN, aO, aP, aQ, aR, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, L, cc, ip, iq, cd int32
	var ir, is, ce, it, iu, bx, cf, lB, lC, lD, cg, iv, iw, ch, ix, iy int32
	var ci, iz, iA, iB, by int32
	var lE, lF int64
	var lG, lH, bz, bA float64
	_, _, _, _, _, _, _, _, _ = iH, ka, kj, km, kw, kz, lw, lA, lD
	dm = 0
	iC = m.G0
	b = iC - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	dn = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lF
	if l3 == dm {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB < 0 {
		goto h
	}
	if bB == 0 {
		goto O
	}
	do = l1 + l2<<2
	switch l2 {
	case 0:
		goto bb
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC + 56129
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bC + 30796
	iF = m.G10
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, bC+124823, b+112)
	a = m.M
i:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ch == 0 {
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ix {
		goto r
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iy
	if iy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ci == 0 {
		goto s
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iz {
		goto s
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iA
	if iA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
s:
	iB = m.G1
	Fn8439(m, iB+56062, 114, iB+2142)
	a = m.M
	by = 0
j:
	m.G0 = b + 208
	return by
h:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cg == 0 {
		goto i
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iv {
		goto i
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iw
	if iw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf + 56129
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf + 30796
	lB = m.G10
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, cf+124823, b+144)
	a = m.M
	goto h
be:
	bx = U + 2
	goto g
bf:
	bx = U + 3
	goto g
bg:
	bx = l2 + cq
	goto g
k:
	iP = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	w = *(*int32)(unsafe.Add(a, uint32(b)+192))
	V = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[71])))
	g = Fn8429(m, iQ, V, V, V, V)
	a = m.M
	if g == V {
		goto bh
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dy + 1
bi:
	dz = 121
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D != 0 {
		goto bj
	}
	aS = 0
	g5 = g
	g6 = aS
	g7 = aS
	g8 = aS
	g9 = aS
	ha = dz
	hb = aS
bk:
	hc = 0
	ad = hc
	ae = g5
	af = hc
	ag = g6
	ah = g7
	ai = g8
	aj = g9
	ak = ha
	al = hb
t:
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hh <= 1073741823 {
		goto bl
	}
	hi = 0
	hK = ad
	hL = af
	hM = ag
	hN = ah
	hO = ai
	hP = hi
	hQ = aj
	hR = ak
	hS = al
	hT = hi
bm:
	be = hK
	bf = hL
	bg = hM
	bh = hN
	bi = hO
	bj = hP
	bk = hR
	bl = hS
	bm = hQ
	bn = hT
u:
	if be == 0 {
		aC = bf
		aD = bg
		aE = bh
		aF = bi
		aG = bj
		aH = bk
		aI = bl
		aJ = bm
		aK = bn
		goto l
	}
	as = be
	at = bf
	au = bg
	av = bh
	aw = bi
	ax = bj
	ay = bk
	az = bl
	aA = bm
	aB = bn
v:
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		aJ = aA
		aK = aB
		goto l
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		aJ = aA
		aK = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aC = at
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	aK = aB
l:
	if aC == 0 {
		b4 = aD
		b5 = aE
		b6 = aF
		R = aG
		b7 = aH
		b8 = aI
		b9 = aJ
		S = aK
		goto w
	}
	bo = aC
	bp = aD
	bq = aE
	br = aF
	bs = aG
	bt = aH
	bu = aI
	bv = aJ
	bw = aK
R:
	hY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hY {
		b4 = bp
		b5 = bq
		b6 = br
		R = bs
		b7 = bt
		b8 = bu
		b9 = bv
		S = bw
		goto w
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hZ
	if hZ != 0 {
		b4 = bp
		b5 = bq
		b6 = br
		R = bs
		b7 = bt
		b8 = bu
		b9 = bv
		S = bw
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	b4 = bp
	b5 = bq
	b6 = br
	R = bs
	b7 = bt
	b8 = bu
	b9 = bv
	S = bw
w:
	if S == 0 {
		goto x
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h0 {
		goto x
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h1
	if h1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h2 {
		goto y
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h3
	if h3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	h4 = m.G1
	Fn8439(m, h4+56062, b7, h4+2142)
	a = m.M
	aM = b4
	aN = b5
	aO = b6
	aP = 0
	aQ = b8
	aR = b9
S:
	ic = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ic {
		goto T
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = id
	if id != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if aO == 0 {
		goto z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ie {
		goto z
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ig
	if ig != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	if aM == 0 {
		goto A
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ih {
		goto A
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ii
	if ii != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	if aN == 0 {
		goto B
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ij {
		goto B
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ik
	if ik != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	if aR == 0 {
		goto C
	}
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < il {
		goto C
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = im
	if im != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	if aQ == 0 {
		L = aP
		goto m
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		L = aP
		goto m
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		L = aP
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	L = aP
m:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cc == 0 {
		goto D
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ip {
		goto D
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iq
	if iq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
D:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cd == 0 {
		goto E
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ir {
		goto E
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = is
	if is != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
E:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ce == 0 {
		by = L
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < it {
		by = L
		goto j
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iu
	if iu != 0 {
		by = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	by = L
	goto j
U:
	dv = 3
	dw = l2 & dv
	if dw == dv {
		cs = l2
		goto bn
	}
	cp = b + 192 + l2<<2
	cq = 0
bo:
	iK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if iK == 0 {
		goto bg
	}
	cr = cq + 1
	if dw^cr != 3 {
		cp = cp + 4
		cq = cr
		goto bo
	}
	cs = l2 + cr
bn:
	if uint32(l2) < 3 {
		goto k
	}
	T = b + 192 + cs<<2
	U = cs
bp:
	iL = *(*int32)(unsafe.Add(a, uint32(T)))
	if iL == 0 {
		bx = U
		goto g
	}
	iM = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if iM != 0 {
		goto bq
	}
	bx = U + 1
	goto g
bb:
	iI = m.G1
	iJ = Fn8529(m, l3, do, b+176, b+192, l2, bB, iI+56129)
	a = m.M
	if iJ < 0 {
		goto h
	}
	goto U
O:
	if l2 != 3 {
		goto bd
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ds {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ds + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dt {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dt + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	du = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < du {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = du + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = co
	goto k
P:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dr {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dr + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	iD = m.G1
	iE = Fn8529(m, l3, do, b+176, b+192, l2, bB, iD+56129)
	a = m.M
	if iE < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto U
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	goto P
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	goto Q
bq:
	iN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if iN == 0 {
		goto be
	}
	iO = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if iO == 0 {
		goto bf
	}
	dx = U + 4
	if dx != 3 {
		T = T + 16
		U = dx
		goto bp
	}
	goto k
V:
	ib = m.G1
	Fn8439(m, ib+56062, h6, ib+2142)
	a = m.M
	aM = h7
	aN = h8
	aO = i
	aP = 0
	aQ = h9
	aR = ia
	goto S
c:
	h6 = H
	h7 = I
	h8 = J
	h9 = 0
	ia = K
	goto V
n:
	h5 = 0
	H = ca
	I = cb
	J = h5
	K = h5
	goto c
W:
	ca = 122
	cb = 0
	goto n
X:
	aL = 0
	bo = hW
	bp = aL
	bq = aL
	br = i
	bs = aL
	bt = hX
	bu = aL
	bv = aL
	bw = aL
	goto R
Y:
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	hK = hz
	hL = hB
	hM = hC
	hN = hD
	hO = hE
	hP = hF
	hQ = hG
	hR = hH
	hS = hI
	hT = hJ
	goto bm
Z:
	hx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hx <= 1073741823 {
		goto bx
	}
	be = bV
	bf = bX
	bg = bY
	bh = bZ
	bi = i
	bj = b0
	bk = b1
	bl = 0
	bm = 0
	bn = b2
	goto u
F:
	hw = 0
	bV = dg
	bW = dh
	bX = di
	bY = dj
	bZ = dk
	b0 = hw
	b1 = dl
	b2 = hw
	goto Z
aa:
	dg = 0
	dh = hs
	di = l
	dj = ht
	dk = hu
	dl = hv
	goto F
ab:
	hr = 0
	as = hk
	at = hl
	au = hm
	av = hn
	aw = i
	ax = hr
	ay = ho
	az = hp
	aA = hq
	aB = hr
	goto v
e:
	hk = am
	hl = an
	hm = ao
	hn = ap
	ho = aq
	hp = 0
	hq = ar
	goto ab
ac:
	df = 0
	am = t
	an = l
	ao = df
	ap = df
	aq = 122
	ar = df
	goto e
o:
	hs = N
	ht = bS
	hu = 0
	hv = bT
	goto aa
ad:
	ca = 123
	cb = 0
	goto n
ae:
	bR = 0
	hk = he
	hl = bR
	hm = hf
	hn = bR
	ho = hg
	hp = bR
	hq = bR
	goto ab
af:
	hd = 0
	am = r
	an = O
	ao = cC
	ap = hd
	aq = es
	ar = hd
	goto e
G:
	H = cH
	I = e
	J = de
	K = 0
	goto c
ag:
	H = 127
	I = e
	J = cG
	K = 0
	goto c
ah:
	if eP == 0 {
		goto by
	}
	cH = 125
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[72])))
	F = Fn8431(m, jO)
	a = m.M
	if F == 0 {
		de = cG
		goto G
	}
	jP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jQ = m.G43
	if jP == jQ {
		goto bz
	}
	aY = F
	eU = b + 180
	cK = 0
	eV = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cK
	aZ = Fn8437(m, aY, eU, eV)
	a = m.M
	Fn8421(m, cK)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ai:
	if aZ == 0 {
		ca = cH
		cb = e
		goto n
	}
	aa = 0
	Fn8472(m, aZ, aa, aa, aa)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eY {
		de = aa
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eZ
	if eZ != 0 {
		de = aa
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	H = cH
	I = e
	J = aa
	K = 0
	goto c
bh:
	eO = m.G1
	Fn8439(m, eO+56062, 119, eO+2142)
	a = m.M
	L = V
	goto m
bj:
	dA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dA + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cu
	dB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dB {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dB + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ct
	iR = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[73])))
	iS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if dD == 0 {
		goto bD
	}
	iT = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, g, dC)
	a = m.M
	W = iT
bE:
	if W != 0 {
		goto bF
	}
	X = 0
	ad = D
	ae = g
	af = X
	ag = X
	ah = X
	ai = X
	aj = X
	ak = dz
	al = X
	goto t
bD:
	iU = m.Env.PyObject_GetAttr(m, g, dC)
	a = m.M
	W = iU
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	i = m.Env.PyObject_VectorcallMethod(m, iW, b+176, int32(-2147483645), int32(0))
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dG {
		goto ak
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dH
	if dH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	dI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dI {
		goto al
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	if i == 0 {
		ca = 121
		cb = 0
		goto n
	}
	dK = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[75])))
	cv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[76])))
	iY = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cv, iY)
	a = m.M
	if aT == 0 {
		goto bG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		x = aT
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL + 1
	x = aT
am:
	i2 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[77])))
	i3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if dP == 0 {
		goto bH
	}
	i4 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, x, dO)
	a = m.M
	l = i4
bI:
	if l != 0 {
		goto bJ
	}
	bD = 0
	dg = bD
	dh = x
	di = bD
	dj = bD
	dk = bD
	dl = 122
	goto F
bG:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bK
	}
	iZ = m.G11
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dM, i0)
	a = m.M
	if i1 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dN = Fn8441(m, cv)
	a = m.M
	if dN == 0 {
		goto W
	}
	x = dN
	goto am
bH:
	i5 = m.Env.PyObject_GetAttr(m, x, dO)
	a = m.M
	l = i5
	goto bI
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	i6 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[78])))
	i7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dT == 0 {
		goto bL
	}
	i8 = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, w, dS)
	a = m.M
	bE = i8
bM:
	cw = 122
	if bE == 0 {
		hW = l
		hX = cw
		goto X
	}
	dU = 0
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t != 0 {
		goto bN
	}
	hs = bE
	ht = dU
	hu = 0
	hv = cw
	goto aa
bL:
	i9 = m.Env.PyObject_GetAttr(m, w, dS)
	a = m.M
	bE = i9
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bE
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dV + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	dW = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[75])))
	cx = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[79])))
	jb = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cx, jb)
	a = m.M
	if aU == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dX {
		n = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dX + 1
	n = aU
ao:
	jf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jg = m.G21
	if jf != jg {
		goto bQ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if d0 <= 1073741823 {
		goto bR
	}
	E = n
H:
	N = m.Env.PyNumber_Add(m, t, E)
	a = m.M
	if N != 0 {
		goto bS
	}
	bG = 0
	ad = t
	ae = E
	af = l
	ag = bG
	ah = bG
	ai = i
	aj = bG
	ak = 122
	al = bG
	goto t
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bT
	}
	jc = m.G11
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dY, jd)
	a = m.M
	if je == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dZ = Fn8441(m, cx)
	a = m.M
	if dZ == 0 {
		goto ac
	}
	n = dZ
	goto ao
ap:
	if 1073741823 < cy {
		E = bF
		goto H
	}
	d3 = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		E = bF
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	E = bF
	goto H
bQ:
	d2 = m.Env.PySequence_Tuple(m, n)
	a = m.M
	if d2 != 0 {
		goto bU
	}
	dg = t
	dh = n
	di = l
	dj = dU
	dk = 0
	dl = cw
	goto F
bR:
	d1 = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	bF = n
	cy = d1
	goto ap
bU:
	jh = *(*int32)(unsafe.Add(a, uint32(n)))
	bF = d2
	cy = jh
	goto ap
bS:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	ji = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ji)+64))
	if d8 == 0 {
		goto bV
	}
	cz = 122
	jj = m.G1
	jk = m.Env.Py_EnterRecursiveCall(m, jj+19531)
	a = m.M
	if jk == 0 {
		goto bW
	}
	bS = 0
	bT = cz
	goto o
as:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	eg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
av:
	ei = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[75])))
	cB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[80])))
	jq = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jp, cB, jq)
	a = m.M
	if aV == 0 {
		goto bX
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ej {
		y = aV
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ej + 1
	y = aV
aw:
	ju = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[81])))
	jv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if en == 0 {
		goto bY
	}
	jw = m.T0[en].(func(*base.Module, int32, int32) int32)(m, y, em)
	a = m.M
	r = jw
bZ:
	if r != 0 {
		goto b0
	}
	hW = y
	hX = 123
	goto X
bV:
	ea = 0
	eb = m.Env.PyObject_Call(m, l, N, ea)
	a = m.M
	if eb != 0 {
		bH = eb
		goto as
	}
	bS = ea
	bT = 122
	goto o
bW:
	cA = 0
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, l, N, cA)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		bH = d9
		goto as
	}
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl != 0 {
		bS = cA
		bT = cz
		goto o
	}
	jm = m.G1
	jn = m.G12
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	m.Env.PyErr_SetString(m, jo, jm+56327)
	a = m.M
	bS = cA
	bT = cz
	goto o
bX:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto b1
	}
	jr = m.G11
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_GivenExceptionMatches(m, ek, js)
	a = m.M
	if jt == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	el = Fn8441(m, cB)
	a = m.M
	if el == 0 {
		goto ad
	}
	y = el
	goto aw
bY:
	jx = m.Env.PyObject_GetAttr(m, y, em)
	a = m.M
	r = jx
	goto bZ
b0:
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	jy = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[82])))
	jz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	er = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if er == 0 {
		goto b2
	}
	jA = m.T0[er].(func(*base.Module, int32, int32) int32)(m, w, eq)
	a = m.M
	O = jA
b3:
	es = 123
	cC = 0
	if O == cC {
		he = r
		hf = cC
		hg = es
		goto ae
	}
	et = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[75])))
	cD = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[83])))
	jD = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, jC, cD, jD)
	a = m.M
	if aW == 0 {
		goto b4
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eu {
		Y = aW
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eu + 1
	Y = aW
ay:
	jH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jI = m.G43
	if jH == jI {
		goto b5
	}
	aX = r
	eB = b + 180
	Z = 0
	eC = -2147483646
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Z
	e = Fn8437(m, aX, eB, eC)
	a = m.M
	if Z == 0 {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eD {
		goto I
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eE
	if eE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto az
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eH {
		goto aA
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eI
	if eI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aB:
	cG = 0
	if e != 0 {
		goto b7
	}
	eL = 0
	H = 123
	I = eL
	J = cG
	K = eL
	goto c
b2:
	jB = m.Env.PyObject_GetAttr(m, w, eq)
	a = m.M
	O = jB
	goto b3
b4:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto b8
	}
	jE = m.G11
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, ev, jF)
	a = m.M
	if jG == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	ew = Fn8441(m, cD)
	a = m.M
	if ew == 0 {
		goto af
	}
	Y = ew
	goto ay
b5:
	cE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ex {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ex + 1
b9:
	ey = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ey {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ey + 1
ca:
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ez {
		goto aC
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eA
	if eA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aC:
	aX = cE
	eB = b + 176
	Z = cF
	eC = 3
	goto b6
b7:
	jJ = m.G31
	if e == jJ {
		goto aD
	}
	jK = m.G30
	if e == jK {
		goto aD
	}
	jL = m.G5
	if e != jL {
		goto cb
	}
aD:
	jM = m.G31
	eP = base.B2i32(e == jM)
	goto ah
cb:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eM <= eN {
		eP = eN
		goto ah
	}
	H = 124
	I = e
	J = 0
	K = eM
	goto c
by:
	e0 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[75])))
	cL = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[76])))
	jS = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cL, jS)
	a = m.M
	if a0 == 0 {
		goto cc
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e1 {
		z = a0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e1 + 1
	z = a0
aE:
	jW = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[84])))
	jX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if e5 == 0 {
		goto cd
	}
	jY = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, z, e4)
	a = m.M
	u = jY
ce:
	if u != 0 {
		goto cf
	}
	he = z
	hf = e
	hg = 127
	goto ae
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eQ {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eQ + 1
cg:
	eR = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eR + 1
ch:
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	aY = cI
	eU = b + 176
	cK = cJ
	eV = 2
	goto bA
cc:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto ci
	}
	jT = m.G11
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, e2, jU)
	a = m.M
	if jV == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	e3 = Fn8441(m, cL)
	a = m.M
	if e3 == 0 {
		goto ag
	}
	z = e3
	goto aE
cd:
	jZ = m.Env.PyObject_GetAttr(m, z, e4)
	a = m.M
	u = jZ
	goto ce
cf:
	e6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	j0 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[78])))
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if e9 == 0 {
		goto cj
	}
	j2 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, w, e8)
	a = m.M
	ab = j2
ck:
	if ab != 0 {
		goto cl
	}
	a1 = 0
	bo = u
	bp = e
	bq = a1
	br = i
	bs = a1
	bt = 127
	bu = a1
	bv = a1
	bw = a1
	goto R
cj:
	j3 = m.Env.PyObject_GetAttr(m, w, e8)
	a = m.M
	ab = j3
	goto ck
cl:
	j4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j5 = m.G43
	if j4 == j5 {
		goto cm
	}
	ac = 0
	a2 = u
	fe = b + 180
	ff = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac
	j = Fn8437(m, a2, fe, ff)
	a = m.M
	if ac == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fi {
		goto aH
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fj
	if fj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	fk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fk {
		goto aI
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fl
	if fl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aI:
	fm = 0
	if j != 0 {
		goto co
	}
	H = 127
	I = e
	J = 0
	K = fm
	goto c
cm:
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fa {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fa + 1
cp:
	fb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fb {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fb + 1
cq:
	fc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	ac = cN
	a2 = cM
	fe = b + 176
	ff = 2
	goto cn
co:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+56))
	if fo == 0 {
		goto cr
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp != 0 {
		goto cs
	}
cr:
	j6 = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = j6
	j7 = m.G1
	j8 = m.G10
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+82676, b)
	a = m.M
ct:
	H = 128
	I = e
	J = j
	K = fm
	goto c
cu:
	fq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kd = m.G21
	if fq == kd {
		goto cv
	}
	ke = m.G20
	if fq != ke {
		goto cw
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fr != 2 {
		a3 = fr
		goto aK
	}
	fs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ft {
		fu = fs
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ft + 1
	kf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fu = kf
cx:
	cO = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fv <= 1073741823 {
		cR = cO
		fC = bI
		fD = fv
		goto aL
	}
	a4 = cO
	a5 = bI
aM:
	fE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fE {
		c = a4
		f = a5
		goto p
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fF
	if fF == 0 {
		fM = a4
		fN = k
		fO = a5
		goto aN
	}
	c = a4
	f = a5
p:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kq = m.G21
	if fP == kq {
		goto cy
	}
	kr = m.G20
	if fP != kr {
		goto cz
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fQ != 2 {
		a7 = fQ
		goto aO
	}
	fR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fS {
		fT = fR
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fS + 1
	ks = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fT = ks
cA:
	cT = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fU <= 1073741823 {
		cW = cT
		f1 = fU
		f2 = bK
		goto aP
	}
	a8 = cT
	a9 = bK
aQ:
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f3 {
		q = a8
		s = a9
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f4
	if f4 == 0 {
		gb = a8
		gc = f
		gd = a9
		goto aR
	}
	q = a8
	s = a9
q:
	ge = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	gg = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[75])))
	cY = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[85])))
	kE = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cY, kE)
	a = m.M
	if bb == 0 {
		goto cB
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gh {
		d = bb
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gh + 1
	d = bb
aT:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = m.G35
	if bc != kI {
		goto cC
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kJ = m.G35
	if gk != kJ {
		goto cD
	}
	lG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	lH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(lG, lH) != 0 {
		goto b
	}
	h = 1
a:
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gI {
		goto aU
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gJ
	if gJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	if h != 0 {
		goto cE
	}
	v = s
K:
	lp = m.G31
	if q == lp {
		goto aV
	}
	lq = m.G30
	if q == lq {
		goto aV
	}
	lr = m.G5
	if q != lr {
		goto cF
	}
aV:
	ls = m.G31
	gQ = base.B2i32(q == ls)
cG:
	if gQ == 0 {
		goto cH
	}
	c7 = 0
	Fn8472(m, v, c7, c7, c7)
	a = m.M
	c8 = 133
	c9 = v
aW:
	h6 = c8
	h7 = e
	h8 = c9
	h9 = c
	ia = q
	goto V
cs:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[86])))
	k = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, j, kc)
	a = m.M
	if k != 0 {
		goto cu
	}
	goto ct
L:
	g5 = k
	g6 = e
	g7 = j
	g8 = i
	g9 = dc
	ha = dd
	hb = 0
	goto bk
aX:
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	lx = Fn8542(m)
	a = m.M
	if lx != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g0
	g3 = m.G1
	if P != 0 {
		goto cJ
	}
	g4 = 30796
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g3 + g4
	ly = m.G25
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, g3+60307, b+96)
	a = m.M
cI:
	db = 0
	aC = P
	aD = e
	aE = j
	aF = i
	aG = db
	aH = 128
	aI = db
	aJ = 0
	aK = db
	goto l
aN:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	c = fM
	f = fO
	goto p
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fG {
		goto aZ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fH
	if fH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	kn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	P = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if P != 0 {
		goto cM
	}
	g0 = 0
	goto aX
a0:
	dc = 0
	dd = 128
	goto L
cw:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o != 0 {
		goto cL
	}
	goto a0
aL:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fD + 1
	a4 = cR
	a5 = fC
	goto aM
cN:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fA {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fA + 1
cO:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= fB {
		a4 = cQ
		a5 = bJ
		goto aM
	}
	cR = cQ
	fC = bJ
	fD = fB
	goto aL
aK:
	if a3 < 3 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kg = m.G1
	kh = m.G25
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, kg+124907, b+64)
	a = m.M
	goto a0
cv:
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw == 2 {
		goto cN
	}
	a3 = fw
	goto aK
cP:
	cP = 0
	fx = 128
	if a3 < cP {
		dc = cP
		dd = fx
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	fy = m.G1
	if a3 != 0 {
		goto cQ
	}
	fz = 30796
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fy + fz
	kk = m.G25
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, fy+60307, b+80)
	a = m.M
	dc = cP
	dd = fx
	goto L
cQ:
	fz = 125401
	goto cR
cM:
	a6 = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if a6 == 0 {
		g0 = 1
		goto aX
	}
	fI = 0
	ko = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	kp = Fn8543(m, ko)
	a = m.M
	if !(fI <= kp) {
		fJ = 0
		as = a6
		at = P
		au = e
		av = j
		aw = i
		ax = fJ
		ay = 128
		az = fJ
		aA = fI
		aB = o
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fK {
		c = a6
		f = P
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fL
	if fL != 0 {
		c = a6
		f = P
		goto p
	}
	fM = a6
	fN = o
	fO = P
	goto aN
a1:
	gW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gW {
		goto a2
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gX
	if gX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	lt = Fn8542(m)
	a = m.M
	if lt != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gV
	gY = m.G1
	if Q != 0 {
		goto cT
	}
	gZ = 30796
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gY + gZ
	lu = m.G25
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, gY+60307, b+48)
	a = m.M
cS:
	da = 0
	as = c
	at = da
	au = e
	av = j
	aw = i
	ax = da
	ay = f5
	az = da
	aA = 0
	aB = Q
	goto v
aR:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	q = gb
	s = gd
	goto q
cz:
	f5 = 128
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p != 0 {
		goto cV
	}
	am = c
	an = f
	ao = e
	ap = j
	aq = f5
	ar = 0
	goto e
aP:
	*(*int32)(unsafe.Add(a, uint32(cW))) = f1 + 1
	a8 = cW
	a9 = f2
	goto aQ
cW:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fZ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fZ + 1
cX:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741824 <= f0 {
		a8 = cV
		a9 = bL
		goto aQ
	}
	cW = cV
	f1 = f0
	f2 = bL
	goto aP
aO:
	if a7 < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	kt = m.G1
	ku = m.G25
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, kt+124907, b+16)
	a = m.M
	am = c
	an = f
	ao = e
	ap = j
	aq = 128
	ar = 0
	goto e
cy:
	fV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fV == 2 {
		goto cW
	}
	a7 = fV
	goto aO
cY:
	cU = 0
	fW = 128
	if a7 < cU {
		am = c
		an = f
		ao = e
		ap = j
		aq = fW
		ar = cU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	fX = m.G1
	if a7 != 0 {
		goto cZ
	}
	fY = 30796
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fX + fY
	kx = m.G25
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, fX+60307, b+32)
	a = m.M
	am = c
	an = f
	ao = e
	ap = j
	aq = fW
	ar = cU
	goto e
cZ:
	fY = 125401
	goto c0
cV:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto a3
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	kA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(kA)+112))
	Q = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if Q == 0 {
		gV = 0
		goto a1
	}
	ba = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ba == 0 {
		gV = 1
		goto a1
	}
	f8 = 0
	kB = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	kC = Fn8543(m, kB)
	a = m.M
	if !(f8 <= kC) {
		bV = c
		bW = ba
		bX = f8
		bY = e
		bZ = j
		b0 = p
		b1 = 128
		b2 = Q
		goto Z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f9 {
		q = ba
		s = Q
		goto q
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ga
	if ga != 0 {
		q = ba
		s = Q
		goto q
	}
	gb = ba
	gc = p
	gd = Q
	goto aR
a4:
	c8 = gU
	c9 = s
	goto aW
a5:
	gU = 129
	goto a4
cB:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto c1
	}
	kF = m.G11
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, gi, kG)
	a = m.M
	if kH == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	gj = Fn8441(m, cY)
	a = m.M
	if gj == 0 {
		goto a5
	}
	d = gj
	goto aT
a6:
	ad = 0
	ae = d
	af = gS
	ag = e
	ah = s
	ai = i
	aj = q
	ak = gT
	al = c
	goto t
M:
	gS = 0
	gT = 129
	goto a6
b:
	h = 0
	goto a
c2:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = base.B2i32(ll-lm == 0)
	goto a
d:
	gH = 0
	if gH <= G {
		h = G
		goto a
	}
	gS = gH
	gT = 129
	goto a6
N:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	G = c6
	goto d
f:
	C = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if C == 0 {
		goto M
	}
	lg = m.G31
	if C == lg {
		goto a7
	}
	lh = m.G30
	if C == lh {
		goto a7
	}
	li = m.G5
	if C != li {
		goto c3
	}
a7:
	lj = m.G31
	bP = base.B2i32(C == lj)
c4:
	gF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gF {
		G = bP
		goto d
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gG
	if gG != 0 {
		G = bP
		goto d
	}
	c5 = C
	c6 = bP
	goto N
cC:
	kR = m.G36
	if bc != kR {
		goto c5
	}
	if c == d {
		h = 1
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kS = m.G36
	if gq != kS {
		goto c6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN != c0 {
		goto c7
	}
	bd = int32(uint32(bN) >> 3)
c8:
	if bd == 0 {
		h = 1
		goto a
	}
	if bd == 1 {
		goto c2
	}
	gw = bd<<2 + 8
	c1 = bd
	c2 = c + gw
	c3 = d + gw
c9:
	kT = *(*int32)(unsafe.Add(a, uint32(c2)))
	kU = *(*int32)(unsafe.Add(a, uint32(c3)))
	gx = kT - kU
	if uint32(c1) < 2 {
		goto da
	}
	gy = -4
	if gx == 0 {
		c1 = c1 + -1
		c2 = c2 + gy
		c3 = c3 + gy
		goto c9
	}
da:
	h = base.B2i32(gx == 0)
	goto a
cD:
	kK = m.G36
	if gk != kK {
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cZ) {
		goto db
	}
	gl = 1
	kL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bz, base.F64_convert_i32_s(kL*(gl-cZ&3))) != 0 {
		goto b
	}
	h = gl
	goto a
db:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bz)<<1) {
		goto b
	}
	gm = cZ & 3
	if base.F64_ge(bz, float64(0)) == 0 {
		goto dc
	}
	if 1 < uint32(gm) {
		goto b
	}
	if base.F64_lt(bz, float64(1.073741824e+09)) != 0 {
		goto b
	}
dd:
	A = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if A == 0 {
		goto M
	}
	kM = m.G31
	if A == kM {
		goto a8
	}
	kN = m.G30
	if A == kN {
		goto a8
	}
	kO = m.G5
	if A != kO {
		goto de
	}
a8:
	kP = m.G31
	bM = base.B2i32(A == kP)
df:
	gn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gn {
		G = bM
		goto d
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gp
	if gp == 0 {
		c5 = A
		c6 = bM
		goto N
	}
	G = bM
	goto d
dc:
	if gm == 0 {
		goto b
	}
	if base.F64_gt(bz, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto dd
de:
	kQ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bM = kQ
	goto df
c5:
	k2 = m.G17
	if bc != k2 {
		goto dg
	}
	if c != d {
		goto dh
	}
	h = 1
	goto a
c6:
	kV = m.G35
	if gq != kV {
		goto f
	}
	bA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c4) {
		goto di
	}
	gz = 1
	kW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(bA, base.F64_convert_i32_s(kW*(gz-c4&3))) != 0 {
		h = gz
		goto a
	}
	goto b
c7:
	gr = 3
	gs = bN & gr
	if gs != c0&gr {
		h = 0
		goto a
	}
	gt = 0
	gu = 3
	gv = int32(uint32(bN) >> (uint(gu) % 32))
	if base.B2i32(gv-int32(uint32(c0)>>(uint(gu)%32)) != gt)&base.B2i32(gs != 1) != 0 {
		h = gt
		goto a
	}
	bd = gv
	goto c8
di:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bA)<<1) {
		goto b
	}
	gA = c4 & 3
	if base.F64_ge(bA, float64(0)) == 0 {
		goto dj
	}
	if 1 < uint32(gA) {
		goto b
	}
	if base.F64_lt(bA, float64(1.073741824e+09)) != 0 {
		goto b
	}
dk:
	B = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if B == 0 {
		goto M
	}
	kX = m.G31
	if B == kX {
		goto a9
	}
	kY = m.G30
	if B == kY {
		goto a9
	}
	kZ = m.G5
	if B != kZ {
		goto dl
	}
a9:
	k0 = m.G31
	bO = base.B2i32(B == k0)
dm:
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		G = bO
		goto d
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gC
	if gC == 0 {
		c5 = B
		c6 = bO
		goto N
	}
	G = bO
	goto d
dj:
	if gA == 0 {
		goto b
	}
	if base.F64_gt(bA, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto dk
dl:
	k1 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bO = k1
	goto dm
dg:
	k6 = m.G37
	if bc != k6 {
		goto dn
	}
	if c != d {
		goto do
	}
	h = 1
	goto a
dh:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = m.G17
	if k3 != k4 {
		goto f
	}
	k5 = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	h = base.B2i32(k5 != 0)
	goto a
dn:
	lb = m.G38
	if bc != lb {
		goto f
	}
	if c != d {
		goto dp
	}
	h = 1
	goto a
do:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k7 = m.G37
	if gD == k7 {
		k8 = Fn8547(m, c, d)
		a = m.M
		h = k8
		goto a
	}
	k9 = m.G38
	if gD != k9 {
		goto f
	}
	la = Fn8548(m, c, d)
	a = m.M
	h = la
	goto a
dp:
	gE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lc = m.G38
	if gE == lc {
		ld = Fn8549(m, c, d)
		a = m.M
		h = ld
		goto a
	}
	le = m.G37
	if gE != le {
		goto f
	}
	lf = Fn8550(m, c, d)
	a = m.M
	h = lf
	goto a
c3:
	lk = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bP = lk
	goto c4
cE:
	gK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gK {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gK + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	bQ = m.Env.PyObject_VectorcallMethod(m, lo, b+176, int32(-2147483646), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		goto ba
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	if gM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ba:
	if bQ == 0 {
		gU = 130
		goto a4
	}
	gN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gN {
		v = bQ
		goto K
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gO
	if gO != 0 {
		v = bQ
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = bQ
	goto K
cF:
	gP = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gP {
		gQ = gP
		goto cG
	}
	c8 = 132
	c9 = v
	goto aW
cH:
	gR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gR {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gR + 1
dr:
	aM = e
	aN = v
	aO = i
	aP = v
	aQ = c
	aR = q
	goto S
cT:
	gZ = 125401
	goto cU
cJ:
	g4 = 125401
	goto cK
bl:
	hj = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hj
	bU = 0
	if hj != 0 {
		be = ad
		bf = af
		bg = ag
		bh = ah
		bi = ai
		bj = bU
		bk = ak
		bl = al
		bm = aj
		bn = bU
		goto u
	}
	hz = ad
	hA = ae
	hB = af
	hC = ag
	hD = ah
	hE = ai
	hF = bU
	hG = aj
	hH = ak
	hI = al
	hJ = bU
	goto Y
bx:
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hy
	b3 = 0
	if hy != 0 {
		be = bV
		bf = bX
		bg = bY
		bh = bZ
		bi = i
		bj = b0
		bk = b1
		bl = b3
		bm = b3
		bn = b2
		goto u
	}
	hz = bV
	hA = bW
	hB = bX
	hC = bY
	hD = bZ
	hE = i
	hF = b0
	hG = b3
	hH = b1
	hI = b3
	hJ = b2
	goto Y
}
func Fn12927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, hq, b, hr, bt, bu, cp, bv, hs, ht, V, aR, hu, hv, hw, aS int32
	var cq, c, ak, hx, hy, aT, hz, hA, hB, cr, cs, hC, ct, hD, cu, hE int32
	var hF, v, cv, hG, hH, hI, hJ, cw, cx, cy, cz, cA, cB, hK, hL, hM int32
	var hN, cC, cD, cE, w, hO, bw, W, hP, cF, bx, cG, by, cH, hQ, J int32
	var i, j, cI, hR, bz, hS, aq, cJ, cK, hT, hU, hV, bA, K, hW, cL int32
	var hX, cM, hY, hZ, x, cN, cO, h0, cP, h1, cQ, h2, h3, ar, h4, cR int32
	var h5, cS, h6, h7, aU, h8, h9, as, at, cT, cU, bB, bC, cV, cW, L int32
	var aV, aW, X, cX, ia, cY, cZ, bD, c0, c1, bE, c2, c3, c4, c5, d int32
	var ib, c6, ic, c7, id, ie, Y, aX, aY, c8, c9, da, q, ig, ih, db int32
	var ii, ij, ik, aZ, bF, dc, dd, de, df, dg, au, dh, bG, bH, bI, il int32
	var im, di, dj, in, io, bJ, dk, dl, dm, dn, a0, a1, do, dp, ip, iq int32
	var N, dq, dr, al, ir, ds, is, dt, it, iu, r, du, dv, bK, iv, iw int32
	var av, dw, bL, dx, dy, dz, dA, dB, dC, dD, ix, dE, iy, dF, iz, iA int32
	var n, bM, dG, iB, dH, iC, dI, iD, iE, Z, iF, iG, aw, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, a2, iH, iI, ax, dS, dT, dU, dV, iJ, dW int32
	var iK, dX, iL, iM, y, dY, iN, iO, iP, iQ, dZ, d0, d1, d2, d3, d4 int32
	var iR, d5, iS, d6, iT, iU, o, bN, d7, iV, d8, iW, d9, iX, iY, aa int32
	var iZ, i0, ay, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, i1, i2, i3 int32
	var ek, az, el, em, en, eo, i4, ep, i5, eq, a3, er, es, et, eu, i6 int32
	var ev, i7, ew, i8, i9, ja, jb, ex, jc, ey, jd, ez, je, jf, O, a4 int32
	var eA, bO, jg, eB, aA, eC, jh, ji, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, jj, jk, jl, jm, jn, eN, ab, eO, eP, eQ, a5, eR, eS, bP int32
	var aB, jo, k, jp, ac, jq, z, jr, js, jt, aC, bQ, bR, eT, eU, bS int32
	var bT, eV, bU, ju, bV, eW, jv, eX, bW, eY, bX, bY, eZ, e0, bZ, e1 int32
	var jw, s, a6, jx, jy, jz, jA, a7, e2, ad, e3, e4, e5, jB, l, jC int32
	var ae, jD, A, jE, jF, jG, aD, b0, b1, e6, e7, b2, b3, e8, b4, jH int32
	var b5, e9, jI, fa, b6, fb, b7, b8, fc, fd, b9, fe, jJ, t, a8, jK int32
	var jL, ff, fg, fh, am, a9, ba, jM, jN, bb, fi, fj, fk, fl, fm, fn int32
	var bc, fo, jO, bd, aE, af, P, jP, fp, jQ, jR, jS, jT, jU, ca, fq int32
	var cb, fr, jV, fs, cc, ft, jW, jX, cd, fu, fv, G, fw, jY, fx, jZ int32
	var fy, j0, j1, B, fz, fA, H, j2, j3, be, fB, ce, fC, fD, fE, fF int32
	var fG, j4, fH, j5, fI, j6, j7, h, ag, fJ, j8, j9, an, cf, fK, fL int32
	var fM, fN, ka, kb, kc, fO, kd, fP, fQ, fR, fS, fT, u, fU, fV, ke int32
	var fW, kf, fX, kg, kh, fY, fZ, f0, f1, ki, f2, kj, f3, kk, kl, p int32
	var cg, ch, f4, km, f5, kn, f6, ko, kp, ao, kq, kr, bf, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, ks, kt, gi, bg, gj, gk, gl, gm int32
	var gn, gp, ku, ci, kv, kw, gq, bh, gr, gs, gt, gu, cj, gv, gw, ck int32
	var aF, aG, ah, ai, aj, aH, aI, gx, aJ, aK, bi, gy, gz, gA, gB, gC int32
	var gD, gE, I, cl, kx, gF, gG, cm, gH, aL, gI, cn, gJ, aM, gK, aN int32
	var gL, gM, gN, bj, gO, gP, gQ, gR, gS, gT, ap, bk, bl, ky, kz, bm int32
	var gU, gV, gW, gX, gY, gZ, bn, C, D, e, f, g, g0, bo, g1, g2 int32
	var g3, g4, g5, g6, Q, R, S, bp, g7, g8, T, aO, aP, bq, g9, ha int32
	var hb, hc, br, hd, he, hf, hg, U, hh, hi, hj, E, F, hk, hl, bs int32
	var hm, hn, aQ int32
	var kA, kB, kC, ho, hp int64
	var kD float64
	_, _, _, _, _ = hw, hB, jn, jN, kz
	co = 0
	hq = m.G0
	b = hq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	hr = m.G1
	kA = *(*int64)(unsafe.Add(a, uint32(hr)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	if l3 == co {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto i
	}
	if bt == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 3812
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 125401
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aT+124823, b+16)
	a = m.M
i:
	cE = m.G1
	Fn12702(m, cE+3768, 753, cE+903)
	a = m.M
	aQ = 0
o:
	m.G0 = b + 112
	return aQ
e:
	if F == 0 {
		goto s
	}
	hk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hk {
		goto s
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hl
	if hl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs == 0 {
		aQ = E
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		aQ = E
		goto o
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		aQ = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aQ = E
	goto o
f:
	hh = m.G5
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		E = hh
		F = U
		goto e
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = hi + 1
	E = hj
	F = U
	goto e
ae:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	U = hg
	goto f
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bq == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	if T == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	hf = m.G1
	Fn12702(m, hf+3768, aP, hf+903)
	a = m.M
	E = 0
	F = aO
	goto e
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g7 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8
	if g8 != 0 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	T = Q
	aO = R
	aP = S
	goto k
af:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bw = hO
a8:
	W = *(*int32)(unsafe.Add(a, uint32(bw)))
	if W == 0 {
		goto a9
	}
	hP = m.G5
	if W != hP {
		goto ba
	}
a9:
	cF = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cF != 0 {
		bw = cF
		goto a8
	}
	bx = 0
	J = bx
	i = bx
	j = bx
bb:
	cI = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[89])))
	bz = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[90])))
	hS = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bz, hS)
	a = m.M
	if aq == 0 {
		goto bc
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	K = aq
be:
	hW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[91])))
	hX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if cM == 0 {
		goto bf
	}
	hY = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, K, cL)
	a = m.M
	x = hY
bg:
	if x == 0 {
		dl = K
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	h0 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[92])))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if cQ == 0 {
		goto bh
	}
	h2 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	ar = h2
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar == 0 {
		eN = x
		goto ai
	}
	h4 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[93])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if cS == 0 {
		goto bj
	}
	h6 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	aU = h6
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	if aU == 0 {
		dl = ar
		goto ag
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h9 = m.G43
	if h8 == h9 {
		goto bl
	}
	L = 0
	aV = b + 76
	aW = -2147483646
	X = x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cX = 0
	ia = Fn12691(m, X, aV, aW, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ia
	if L == cX {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		goto bm
	}
	ib = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[93])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if c7 == 0 {
		goto bn
	}
	id = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	Y = id
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	aX = 770
	aY = 0
	if Y == aY {
		e = aY
		f = d
		g = aX
		goto a
	}
	c8 = m.Env.PyObject_Size(m, Y)
	a = m.M
	if c8 == -1 {
		e = aY
		f = d
		g = aX
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	q = m.Env.PyLong_FromSsize_t(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q == 0 {
		e = aY
		f = d
		g = aX
		goto a
	}
	ig = m.G5
	if q != ig {
		goto bp
	}
	ih = m.G5
	if d != ih {
		goto an
	}
	N = 1
g:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto ao
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if N == al {
		goto bq
	}
	ir = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[93])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dt == 0 {
		goto br
	}
	it = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	r = it
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	du = 771
	if r == 0 {
		C = d
		D = du
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dv + 1
bt:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	av = m.Env.PyObject_VectorcallMethod(m, iw, b+72, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto y
	}
	bL = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		dy = bL
		goto bu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto y
	}
	dy = dx
bu:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if av == dA {
		e = bK
		f = d
		g = du
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	ix = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[95])))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dF == dD {
		goto bv
	}
	iz = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	n = iz
bw:
	bM = 772
	if n == 0 {
		C = d
		D = bM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
bx:
	iB = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[92])))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if dI == 0 {
		goto by
	}
	iD = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	Z = iD
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z == 0 {
		e = n
		f = d
		g = bM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	aw = m.Env.PyObject_VectorcallMethod(m, iG, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if aw == 0 {
		C = d
		D = bM
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
bA:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, iI, b+72, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if ax != 0 {
		goto bB
	}
	e = a2
	f = d
	g = 773
a:
	g0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = J
	if bo == 0 {
		goto z
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g1 {
		goto z
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g2
	if g2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g3 {
		goto A
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g4
	if g4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if j == 0 {
		Q = e
		R = f
		S = g
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		Q = e
		R = f
		S = g
		goto l
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		Q = e
		R = f
		S = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Q = e
	R = f
	S = g
	goto l
bC:
	hC = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[93])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cu == 0 {
		goto bD
	}
	hE = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	v = hE
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto bF
	}
	cv = 0
	T = cv
	aO = cv
	aP = 754
	goto k
bG:
	if V == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
B:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[98])))
	if hy != 0 {
		goto bC
	}
	goto af
ac:
	if l2 != 1 {
		goto a7
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cq {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cq + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	c = aS
	goto B
ad:
	bv = 0
	hs = m.G1
	ht = Fn12822(m, l3, l1+l2<<2, b+72, bv, b+68, l2, bt, hs+3812, bv)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ht < bv {
		goto bG
	}
	if l2 != 0 {
		c = V
		goto B
	}
	if V != 0 {
		c = V
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 3812
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 125401
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aR+124823, b+48)
	a = m.M
	goto i
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	goto ad
bD:
	hF = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	v = hF
	goto bE
bF:
	hG = m.G31
	if v == hG {
		goto av
	}
	hH = m.G30
	if v == hH {
		goto av
	}
	hI = m.G5
	if v != hI {
		goto bJ
	}
av:
	hJ = m.G31
	cy = base.B2i32(v == hJ)
bK:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto aw
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	if cy != 0 {
		goto af
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[99])))
	hM = m.G23
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cC = 0
	Fn12692(m, hN, hL, cC, cC)
	a = m.M
	cD = cB
bL:
	Q = 0
	R = cD
	S = 754
	goto l
bJ:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cx < cw {
		cD = cw
		goto bL
	}
	cy = cx
	goto bK
ba:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cG + 1
bM:
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cH + 1
bN:
	hQ = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	J = W
	i = by
	j = hQ
	goto bb
d:
	e = 0
	f = C
	g = D
	goto a
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eR {
		goto C
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS
	if eS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	aB = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if aB == bP {
		k = bP
		goto bO
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	k = jo
bO:
	jp = m.G80
	ac = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = m.G79
	if k == ac {
		ad = aB
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(jq)))
	if k == z {
		ad = aB
		goto D
	}
	jr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+84))
	if -1 < js {
		goto ax
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if jt&64 == 0 {
		goto ax
	}
	if ac == 0 {
		goto bP
	}
	aC = 1
	if k == ac {
		s = aC
		goto b
	}
	if k == z {
		s = aC
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bQ != 0 {
		goto bQ
	}
	bR = k
bR:
	if bR == 0 {
		goto bS
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if eT != ac {
		bR = eT
		goto bR
	}
	s = aC
b:
	a6 = s
E:
	a7 = aB
	e2 = a6
bT:
	if e2 == 0 {
		goto bU
	}
	ad = a7
D:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = e3
	if ad == e3 {
		goto p
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e4 {
		goto p
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e5
	if e5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	gq = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = J
	if bh == 0 {
		goto F
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gr {
		goto F
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gs
	if gs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gt {
		goto G
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gu
	if gu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cj = 0
	if j == cj {
		U = cj
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gv {
		U = cj
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gw
	ck = 0
	if gw == ck {
		hg = ck
		goto ae
	}
	U = ck
	goto f
q:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	if ab == eO {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ab = eN
	goto q
ay:
	eN = 0
	goto ai
bc:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bV
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, cK, hU)
	a = m.M
	if hV == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	bA = Fn12705(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA == 0 {
		goto ay
	}
	K = bA
	goto be
bf:
	hZ = m.Env.PyObject_GetAttr(m, K, cL)
	a = m.M
	x = hZ
	goto bg
bW:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	N = base.B2i32(ip-iq == 0)
	goto g
az:
	do = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < do {
		ab = a1
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dp
	if dp != 0 {
		ab = a1
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ab = a1
	goto q
bm:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dn == dm {
		goto m
	}
	a0 = dn
	a1 = dm
	goto az
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a0 = dl
	a1 = x
	goto az
bh:
	h3 = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	ar = h3
	goto bi
bj:
	h7 = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	aU = h7
	goto bk
bl:
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cT + 1
bX:
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cU + 1
bY:
	bB = 3
	bC = b + 72
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		L = at
		aV = bC
		aW = bB
		X = as
		goto w
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		L = at
		aV = bC
		aW = bB
		X = as
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	L = at
	aV = bC
	aW = bB
	X = as
	goto w
bn:
	ie = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	Y = ie
	goto bo
aA:
	dk = 0
	if bJ < dk {
		e = dk
		f = d
		g = aX
		goto a
	}
	N = bJ
	goto g
an:
	in = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	io = Fn12820(m, in)
	a = m.M
	bJ = io
	goto aA
bp:
	if d == q {
		N = 1
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = m.G35
	if db == ii {
		ij = Fn12843(m, d, q)
		a = m.M
		bJ = ij
		goto aA
	}
	ik = m.G36
	if db != ik {
		goto an
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aZ != bF {
		goto bZ
	}
	au = int32(uint32(aZ) >> 3)
b0:
	if au == 0 {
		N = 1
		goto g
	}
	if au == 1 {
		goto bW
	}
	dh = au<<2 + 8
	bG = au
	bH = d + dh
	bI = q + dh
b1:
	il = *(*int32)(unsafe.Add(a, uint32(bH)))
	im = *(*int32)(unsafe.Add(a, uint32(bI)))
	di = il - im
	if uint32(bG) < 2 {
		goto b2
	}
	dj = -4
	if di == 0 {
		bG = bG + -1
		bH = bH + dj
		bI = bI + dj
		goto b1
	}
b2:
	N = base.B2i32(di == 0)
	goto g
bZ:
	dc = 3
	dd = aZ & dc
	if dd != bF&dc {
		N = 0
		goto g
	}
	de = 0
	df = 3
	dg = int32(uint32(aZ) >> (uint(df) % 32))
	if base.B2i32(dg-int32(uint32(bF)>>(uint(df)%32)) != de)&base.B2i32(dd != 1) != 0 {
		N = de
		goto g
	}
	au = dg
	goto b0
bq:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[100])))
	ex = Fn12922(m, d, jb)
	a = m.M
	if 0 <= ex {
		goto b3
	}
	e = al
	f = d
	g = 778
	goto a
br:
	iu = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	r = iu
	goto bs
bv:
	iA = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	n = iA
	goto bw
by:
	iE = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	Z = iE
	goto bz
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	iJ = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[101])))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dX == 0 {
		goto b4
	}
	iL = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	y = iL
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	dY = 774
	if y == 0 {
		e = a2
		f = d
		g = dY
		goto a
	}
	iN = m.G31
	if y == iN {
		goto aC
	}
	iO = m.G30
	if y == iO {
		goto aC
	}
	iP = m.G5
	if y != iP {
		goto b6
	}
aC:
	iQ = m.G31
	d1 = base.B2i32(y == iQ)
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d2 {
		goto aD
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d3
	if d3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	if d1 == d4 {
		goto aE
	}
	iR = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[95])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if d6 == 0 {
		goto b8
	}
	iT = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	o = iT
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bN = 775
	if o == 0 {
		C = d
		D = bN
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d7 + 1
ca:
	iV = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[92])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if d9 == 0 {
		goto cb
	}
	iX = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	aa = iX
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	if aa == 0 {
		e = o
		f = d
		g = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	ay = m.Env.PyObject_VectorcallMethod(m, i0, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto aF
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aH
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aH:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if ay == eg {
		C = d
		D = bN
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eh {
		goto aI
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei
	if ei != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
cd:
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ek = 0
	az = m.Env.PyObject_VectorcallMethod(m, i3, b+72, int32(-2147483646), ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if az != 0 {
		goto ce
	}
	e = ek
	f = d
	g = 776
	goto a
b4:
	iM = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	y = iM
	goto b5
b6:
	dZ = 0
	d0 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if d0 < dZ {
		e = dZ
		f = d
		g = dY
		goto a
	}
	d1 = d0
	goto b7
aE:
	i4 = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ep {
		goto cf
	}
	i5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i5))) = ep + 1
cf:
	eq = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = J
	if a3 == 0 {
		goto H
	}
	er = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto I
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eu
	if eu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	i6 = m.G5
	if j == 0 {
		E = i6
		F = d
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	i7 = m.G5
	if 1073741823 < ev {
		E = i7
		F = d
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	i8 = m.G5
	if ew != 0 {
		E = i8
		F = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i9 = m.G5
	E = i9
	F = d
	goto e
b8:
	iU = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	o = iU
	goto b9
cb:
	iY = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	aa = iY
	goto cc
ce:
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < en {
		goto aK
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eo
	if eo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aE
b3:
	if ex == 0 {
		goto cg
	}
	jc = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[93])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ez == 0 {
		goto ch
	}
	je = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	O = je
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a4 = 779
	if O == 0 {
		e = al
		f = d
		g = a4
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eA)+56))
	if bO == 0 {
		goto aL
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if jg == 0 {
		goto aL
	}
	eB = m.G5
	aA = m.Env.PySlice_New(m, eB, d, eB)
	a = m.M
	if aA == 0 {
		e = al
		f = d
		g = a4
		goto a
	}
	eC = 0
	jh = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	ji = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, O, aA, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eD {
		goto aM
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eE
	if eE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if ji < 0 {
		e = eC
		f = d
		g = a4
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto aN
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
cg:
	if i == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eH {
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eI
	if eI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if j == 0 {
		U = d
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		U = d
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		U = d
		goto f
	}
	hg = d
	goto ae
aL:
	jj = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj
	jk = m.G1
	jl = m.G10
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+50570, b)
	a = m.M
	e = al
	f = d
	g = a4
	goto a
ch:
	jf = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	O = jf
	goto ci
aO:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if aI == bi {
		goto L
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gy {
		goto L
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gz
	if gz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if aJ == 0 {
		goto M
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gA {
		goto M
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gB
	if gB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	if aH == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	I = *(*int32)(unsafe.Add(a, uint32(gE)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = cl
	if I == cl {
		goto cj
	}
	kx = m.G5
	if I != kx {
		goto ck
	}
cj:
	if I == 0 {
		goto O
	}
	gF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gF {
		goto O
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gG
	if gG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	gJ = 0
	aM = gJ
	gK = cl
	aN = gJ
cl:
	Fn12840(m, aK, b+96, b+92, b+88)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gL {
		goto aP
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gM
	if gM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	gN = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	if bj == 0 {
		goto P
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gO {
		goto P
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gP
	if gP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
P:
	if aN == 0 {
		goto Q
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gQ {
		goto Q
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gR
	if gR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	if aM == 0 {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gS {
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gT
	if gT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto aQ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if ky == ap {
		goto aQ
	}
	kz = m.Env.PyException_SetTraceback(m, bl, ap)
	a = m.M
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bl
	if bm == 0 {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	if bk == 0 {
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gW {
		goto T
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gX
	if gX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	if ap == 0 {
		goto U
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gY {
		goto U
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gZ
	if gZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	C = bn
	D = gx
	goto d
h:
	aH = ah
	aI = ai
	gx = aj
	aJ = 0
	goto aO
n:
	ah = 0
	ai = aF
	aj = aG
	goto h
bU:
	if a7 != 0 {
		goto cm
	}
	l = 0
cn:
	jC = m.G75
	ae = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = m.G76
	if l == ae {
		goto V
	}
	A = *(*int32)(unsafe.Add(a, uint32(jD)))
	if l == A {
		goto V
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto aR
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if jG&64 == 0 {
		goto aR
	}
	if ae == 0 {
		goto co
	}
	aD = 1
	if l == ae {
		t = aD
		goto c
	}
	if l == A {
		t = aD
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if b0 != 0 {
		goto cp
	}
	b1 = l
cq:
	if b1 == 0 {
		goto cr
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if e6 != ae {
		b1 = e6
		goto cq
	}
	t = aD
c:
	a8 = t
W:
	ff = a8
cs:
	if ff == 0 {
		goto ct
	}
V:
	fg = m.G1
	Fn12702(m, fg+3768, 757, fg+903)
	a = m.M
	Fn12840(m, w, b+108, b+104, b+100)
	a = m.M
	fh = m.Env.PyThreadState_Get(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto aS
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if jM == am {
		goto aS
	}
	jN = m.Env.PyException_SetTraceback(m, ba, am)
	a = m.M
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(fh)+88))
	*(*int32)(unsafe.Add(a, uint32(fh)+88)) = ba
	if bb == 0 {
		goto X
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fi {
		goto X
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj
	if fj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	if a9 == 0 {
		goto Y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fk {
		goto Y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fl
	if fl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	if am == 0 {
		goto Z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	C = bc
	D = 761
	goto d
ax:
	jx = m.Env.PyErr_GivenExceptionMatches(m, k, ac)
	a = m.M
	if jx == 0 {
		goto cu
	}
	jy = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ad = jy
	goto D
bP:
	eX = 1
	if k == z {
		s = eX
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bW == 0 {
		goto cv
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if 1 <= eY {
		goto cw
	}
	a6 = 0
	goto E
bS:
	ju = m.G14
	if ac == ju {
		s = aC
		goto b
	}
	bV = k
cx:
	if bV == 0 {
		goto cy
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if eW != z {
		bV = eW
		goto cx
	}
	s = aC
	goto b
bQ:
	eU = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if !(1 <= eU) {
		a6 = 0
		goto E
	}
	bS = bQ + 16
	bT = eU + -1
cz:
	eV = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = base.B2i32(eV == ac) | base.B2i32(eV == z)
	if bU != 0 {
		s = bU
		goto b
	}
	if bT != 0 {
		bS = bS + 4
		bT = bT + -1
		goto cz
	}
	s = bU
	goto b
cy:
	jv = m.G14
	a6 = base.B2i32(z == jv)
	goto E
cv:
	bZ = k
cA:
	if bZ == 0 {
		goto cB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if e1 != z {
		bZ = e1
		goto cA
	}
	s = eX
	goto b
cw:
	bX = bW + 16
	bY = eY + -1
cC:
	eZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	e0 = base.B2i32(eZ == z)
	if eZ == z {
		s = e0
		goto b
	}
	if bY != 0 {
		bX = bX + 4
		bY = bY + -1
		goto cC
	}
	s = e0
	goto b
cB:
	jw = m.G14
	s = base.B2i32(z == jw)
	goto b
cu:
	jz = m.Env.PyErr_GivenExceptionMatches(m, k, z)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(w)+88))
	a7 = jA
	e2 = jz
	goto bT
cm:
	jB = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	l = jB
	goto cn
ct:
	fo = *(*int32)(unsafe.Add(a, uint32(w)+88))
	jO = m.G70
	bd = 757
	aE = 0
	if fo == aE {
		C = aE
		D = bd
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	P = *(*int32)(unsafe.Add(a, uint32(jO)))
	if af == P {
		goto aa
	}
	jP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if fp&67108864 == 0 {
		goto cD
	}
	jQ = Fn12829(m, af, P)
	a = m.M
	cd = jQ
aT:
	fu = 0
	if cd == fu {
		e = fu
		f = aE
		g = bd
		goto a
	}
aa:
	fv = m.G1
	Fn12702(m, fv+3768, 757, fv+903)
	a = m.M
	Fn12840(m, w, b+100, b+104, b+108)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fw {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fw + 1
cE:
	jY = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[93])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fy == 0 {
		goto cF
	}
	j0 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	B = j0
cG:
	fz = 763
	if B == 0 {
		gd = fz
		goto aU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fA + 1
cH:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	be = m.Env.PyObject_VectorcallMethod(m, j3, b+72, int32(-2147483647), H)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fB {
		goto ab
	}
	ce = fB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		fD = ce
		goto cI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC
cI:
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if be == 0 {
		aF = H
		aG = fz
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aV:
	j4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[104])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fI == 0 {
		goto cJ
	}
	j6 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, c, fH)
	a = m.M
	h = j6
cK:
	ag = 764
	if h == 0 {
		aF = H
		aG = ag
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j8 = m.G36
	j9 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[105])))
	if fJ != j8 {
		goto cL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cf&1 == 0 {
		goto cM
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		u = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fK + 1
	u = an
j:
	fU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fU {
		goto aW
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fV
	if fV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	ke = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[104])))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if fX == 0 {
		goto cN
	}
	kg = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, c, fW, u)
	a = m.M
	fY = kg
cO:
	fZ = 0
	if fZ <= fY {
		goto cP
	}
	ah = fZ
	ai = u
	aj = ag
	goto h
aR:
	jK = m.Env.PyErr_GivenExceptionMatches(m, l, ae)
	a = m.M
	if jK != 0 {
		goto V
	}
	jL = m.Env.PyErr_GivenExceptionMatches(m, l, A)
	a = m.M
	ff = jL
	goto cs
co:
	fa = 1
	if l == A {
		t = fa
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if b6 == 0 {
		goto cQ
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if 1 <= fb {
		goto cR
	}
	a8 = 0
	goto W
cr:
	jH = m.G14
	if ae == jH {
		t = aD
		goto c
	}
	b5 = l
cS:
	if b5 == 0 {
		goto cT
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b5)+128))
	if e9 != A {
		b5 = e9
		goto cS
	}
	t = aD
	goto c
cp:
	e7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if !(1 <= e7) {
		a8 = 0
		goto W
	}
	b2 = b0 + 16
	b3 = e7 + -1
cU:
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = base.B2i32(e8 == ae) | base.B2i32(e8 == A)
	if b4 != 0 {
		t = b4
		goto c
	}
	if b3 != 0 {
		b2 = b2 + 4
		b3 = b3 + -1
		goto cU
	}
	t = b4
	goto c
cT:
	jI = m.G14
	a8 = base.B2i32(A == jI)
	goto W
cQ:
	b9 = l
cV:
	if b9 == 0 {
		goto cW
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if fe != A {
		b9 = fe
		goto cV
	}
	t = fa
	goto c
cR:
	b7 = b6 + 16
	b8 = fb + -1
cX:
	fc = *(*int32)(unsafe.Add(a, uint32(b7)))
	fd = base.B2i32(fc == A)
	if fc == A {
		t = fd
		goto c
	}
	if b8 != 0 {
		b7 = b7 + 4
		b8 = b8 + -1
		goto cX
	}
	t = fd
	goto c
cW:
	jJ = m.G14
	t = base.B2i32(A == jJ)
	goto c
cD:
	jR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+84))
	if -1 < jS {
		goto r
	}
	if -1 < fp {
		goto r
	}
	jT = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if jT&1073741824 == 0 {
		goto r
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if jU&64 == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if ca == 0 {
		goto cY
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if fq < 1 {
		C = aE
		D = bd
		goto d
	}
	cb = ca + 16
	fr = fq
cZ:
	jV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jV == P {
		goto aa
	}
	fs = fr + -1
	if fs == 0 {
		C = aE
		D = bd
		goto d
	}
	cb = cb + 4
	fr = fs
	goto cZ
r:
	jX = m.Env.PyErr_GivenExceptionMatches(m, af, P)
	a = m.M
	cd = jX
	goto aT
cY:
	cc = af
c0:
	if cc == 0 {
		goto c1
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if ft != P {
		cc = ft
		goto c0
	}
	goto aa
c1:
	jW = m.G14
	cd = base.B2i32(P == jW)
	goto aT
cF:
	j1 = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	B = j1
	goto cG
c2:
	ge = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ge {
		goto aX
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gf
	if gf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	gh = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	gi = 0
	bg = m.Env.PyObject_VectorcallMethod(m, kt, b+72, int32(-2147483645), gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto aY
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if bg != 0 {
		goto c4
	}
	aF = gi
	aG = 768
	goto n
aU:
	aF = 0
	aG = gd
	goto n
cJ:
	j7 = m.Env.PyObject_GetAttr(m, c, fH)
	a = m.M
	h = j7
	goto cK
c5:
	fR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fL != 0 {
		goto c6
	}
	fS = fR
c7:
	fT = m.Env.PyLong_FromLong(m, fS+1)
	a = m.M
	if fT == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fT
	goto j
cL:
	kd = m.G35
	if fJ != kd {
		goto c8
	}
	kD = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fP = m.Env.PyFloat_FromDouble(m, base.F64_add(kD, float64(1)))
	a = m.M
	if fP == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fP
	goto j
cM:
	fL = cf & 2
	fM = int32(uint32(cf) >> 3)
	if fM == 1 {
		goto c5
	}
	if fM != 2 {
		goto c9
	}
	kB = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	ho = kB<<30 | kC
	if fL != 0 {
		goto da
	}
	hp = ho
db:
	fN = m.Env.PyLong_FromLongLong(m, hp+1)
	a = m.M
	if fN == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fN
	goto j
c9:
	ka = m.G36
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	fO = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, h, an)
	a = m.M
	if fO == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fO
	goto j
da:
	hp = 0 - ho
	goto db
c8:
	fQ = m.Env.PyNumber_InPlaceAdd(m, h, an)
	a = m.M
	if fQ == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fQ
	goto j
c6:
	fS = 0 - fR
	goto c7
cN:
	kh = m.Env.PyObject_SetAttr(m, c, fW, u)
	a = m.M
	fY = kh
	goto cO
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	ki = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[95])))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if f3 == 0 {
		goto dc
	}
	kk = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, c, f2)
	a = m.M
	p = kk
dd:
	cg = 767
	ch = 0
	if p == ch {
		aF = ch
		aG = cg
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f4 + 1
de:
	km = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[92])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f6 == 0 {
		goto df
	}
	ko = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	ao = ko
dg:
	if ao != 0 {
		goto dh
	}
	aH = p
	aI = ch
	gx = cg
	aJ = p
	goto aO
dc:
	kl = m.Env.PyObject_GetAttr(m, c, f2)
	a = m.M
	p = kl
	goto dd
df:
	kp = m.Env.PyObject_GetAttr(m, c, f5)
	a = m.M
	ao = kp
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	bf = m.Env.PyObject_VectorcallMethod(m, kr, b+72, int32(-2147483646), int32(0))
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto a0
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f8
	if f8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f9 {
		goto a1
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ga
	if ga != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	if bf != 0 {
		goto c2
	}
	gd = cg
	goto aU
c4:
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		goto a3
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm
	if gm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a3:
	gn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gn {
		goto a4
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gp
	if gp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a4:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12674(m, ku)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	kv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12674(m, kv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	kw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12674(m, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	goto p
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gH {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gH + 1
di:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aL != 0 {
		goto dj
	}
	cn = 0
a5:
	aM = cn
	gK = I
	aN = cm
	goto cl
dj:
	gI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gI {
		cn = aL
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gI + 1
	cn = aL
	goto a5
}
func Fn14007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hS
	kj = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 5979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 30796
	ib = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bi
	}
	db = an + 6360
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
	ie = m.Env.PyErr_Format(m, id, an+124823, b)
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
	Fn13916(m, hQ+5916, 173, hQ+1791)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD + 5979
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD + 30796
	kg = m.G10
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, bD+124823, b+96)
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
	y = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[112])))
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
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[113])))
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
	Fn13916(m, hk+5916, ah, hk+1791)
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
	hU = Fn13962(m, l3, l1+l2<<2, b+128, b+160, l2, bK, hT+5979)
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
	db = an + 7330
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
	bW = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[114])))
	dp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dp {
		f = bW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dp + 1
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[114])))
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
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[115])))
	d9 = Fn14008(m, h, iT)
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
	jc = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[116])))
	cg = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[117])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[118])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[119])))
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
	aw = Fn13911(m, av, eV, eU)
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
	iN = Fn13970(m)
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
	ir = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[116])))
	bX = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[120])))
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
	g = Fn13911(m, ap, dA, dz)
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
	bY = Fn13918(m, bX)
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
	iK = Fn13969(m, iJ, 1)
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
	iE = m.Env.PyErr_Format(m, iD, iB+124907, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + 30796
	iF = m.G25
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dN+60307, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + 30796
	iO = m.G25
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, d4+60307, b+80)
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
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iV
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	ar = Fn13911(m, iX, b+132, -2147483647)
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
	iY = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[116])))
	ca = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[122])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[123])))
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
	Fn13978(m, ar, aY)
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
	W = Fn13911(m, at, et, es)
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
	cc = Fn14009(m, W, h)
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
	cb = Fn13918(m, ca)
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
	jr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[116])))
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[124])))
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
	ch = Fn13918(m, cg)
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
	ft = Fn13918(m, ck)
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
	Fn13916(m, fR+5916, 226, fR+1791)
	a = m.M
	Fn13992(m, p, b+204, b+200, b+196)
	a = m.M
	jM = m.G5
	if X == jM {
		goto a4
	}
	fS = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[116])))
	cv = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[122])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[123])))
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
	ad = Fn13911(m, aC, f5, f4)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gb + 87191
	jY = m.G27
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, gb+11197, b+32)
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
	j5 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[116])))
	cA = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[122])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[125])))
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
	fV = Fn13918(m, cv)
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
	Fn13974(m, j1, j2, j3, j4)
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
	gd = Fn14010(m, ad, P)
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
	gk = Fn13918(m, cA)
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
	bb = Fn13911(m, aE, gw, gv)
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
func Fn14627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hs
	kR = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + 4676
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 30796
	hv = m.G10
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, aZ+124823, b+16)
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
	Fn14569(m, hq+4668, 60, hq+2579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ + 4676
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ + 30796
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, bZ+124823, b+48)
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
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[128])))
	if hG == U {
		goto ac
	}
	c8 = 61
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[129])))
	c9 = Fn14628(m, D, hI)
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
	Fn14569(m, g3+4668, bQ, g3+2579)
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
	hz = Fn14609(m, l3, cY, b+112, b+80, l2, aY, hy+4676)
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
	hu = Fn14609(m, l3, cY, b+112, b+80, l2, aY, ht+4676)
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[130])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[130])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[131])))
	cg = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[132])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[133])))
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
	db = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[134])))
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
	Fn14610(m, hK, da)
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
	dd = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[135])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[136])))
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
	ai = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[136])))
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
	h2 = Fn14629(m, dt, h1)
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
	ch = Fn14575(m, cg)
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
	iA = m.Env.PyErr_Format(m, iz, ix+125184, b)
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
	iL = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[131])))
	cj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[137])))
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
	em = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[138])))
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
	ck = Fn14575(m, cj)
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
	ex = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[139])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[140])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	i3 = m.G17
	if i2 == i3 {
		J = ba
		goto bW
	}
	ez = Fn14630(m, ba, i1)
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
	i4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ak = Fn14631(m, b+112, 3, i6+21, eD<<25>>31+int32(uint32(eD)>>2)&7)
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
	cs = Fn14568(m, bd, bc, bb)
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
	al = Fn14568(m, i8, b+96, -2147483647)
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
	Fn14610(m, al, eK)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[143])))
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
	Fn14559(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	jk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn14559(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	jl = m.G4
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = Fn14632(m, aP, jm)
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
	kG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[144])))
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
	aT = Fn14631(m, b+112, 4, kI+kJ+116, gl<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gl)>>(uint(gp)%32))&gq|(gk<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gk)>>(uint(gp)%32))&gq))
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
	kx = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[131])))
	bm = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[145])))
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
	Fn14569(m, cG+4668, 79, cG+2579)
	a = m.M
	Fn14633(m, aP, b+132, b+136, b+140)
	a = m.M
	fJ = 81
	jI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[146])))
	x = Fn14634(m, o, jI)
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
	fP = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[139])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[143])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[143])))
	cz = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[136])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[146])))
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
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jD
	jE = m.G10
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	am = Fn14568(m, jF, b+116, -2147483647)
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
	Fn14610(m, am, fn)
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
	ap = Fn14568(m, ad, bh, bi)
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
	Fn14635(m, aq, b+108, b+104, b+100)
	a = m.M
	j7 = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[148])))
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
	kd = Fn14632(m, aq, kc)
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
	Fn14636(m, aq, kg, kh, ki)
	a = m.M
	kj = m.G5
	f1 = kj
cJ:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn14559(m, kq)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	kr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn14559(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	ks = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn14559(m, ks)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	Fn14636(m, aP, v, Z, w)
	a = m.M
	i = f1
	goto g
cq:
	jQ = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	N = jQ
	goto cr
cs:
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[140])))
	jT = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	jU = m.G17
	if jT == jU {
		F = bj
		goto aS
	}
	fR = Fn14630(m, bj, jS)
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[140])))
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
	Fn14559(m, kn)
	a = m.M
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	ko = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn14559(m, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	kp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn14559(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	f1 = cI
	goto cJ
cH:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	km = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn14636(m, aq, kk, kl, km)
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
	cL = Fn14575(m, bm)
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
	cM = Fn14575(m, bm)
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
	aV = Fn14568(m, kL, b+96, -2147483647)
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
	Fn14610(m, aV, kM)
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
