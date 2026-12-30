//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p45"
	"unsafe"
)

func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 14495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 30434
	hV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	ds = aV + 6331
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
	hY = m.Env.PyErr_Format(m, hX, aV+123345, b)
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
	Fn388(m, hL+14476, 3771, hL+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8 + 14495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8 + 30434
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, b8+123345, b+32)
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
	dJ = Fn399(m, aX, dG, dH)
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
	Fn388(m, hk+14476, r, hk+2422)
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
	hO = Fn524(m, l3, l1+l2<<2, b+80, ch, b+64, l2, cd, hN+14495, ch)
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
	ds = aV + 7301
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
	dB = Fn410(m, cm)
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
	cp = Fn410(m, co)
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
	er = Fn423(m, iB)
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
	ct = Fn410(m, cs)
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
	eJ = Fn558(m, v, w)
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
	eN = Fn598(m, w, L)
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
	C = Fn382(m, i2)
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
	at = Fn382(m, iU)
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
	fk = Fn399(m, a0, fi, fj)
	a = m.M
	Fn368(m, cx)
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
	f = Fn626(m, N, T, fv)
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
	fA = Fn402(m, f, jg)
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
	fQ = Fn776(m, h, jm)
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
	fH = Fn400(m, f, jk)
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
	a2 = Fn590(m, U, i, fB)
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
	a3 = Fn627(m, i, V, V, b+100, V, V, V, V)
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
	cA = Fn627(m, k, W, W, W, b+108, W, W, W)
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
	x = Fn382(m, jv)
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
	fR = Fn539(m, h)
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
	X = Fn725(m, jp, fR)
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
	cB = Fn627(m, E, Y, Y, b+104, Y, Y, Y, Y)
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
	cI = Fn399(m, a7, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cI
	Fn368(m, cH)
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
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, ge, b, bf, aY, bY, bg, bZ, bh, b0, bi, b1, bj, b2, bk, b3 int32
	var bl, gf, gg, bm, b4, bn, b5, bo, b6, bp, b7, bq, b8, aZ, gh, gi int32
	var gj, br, gk, gl, b9, bs, ca, bt, gm, cb, cc, bu, ab, ac, gn, gp int32
	var gq, gr, cd, ce, a0, d, ad, bv, c, gs, cf, gt, cg, ch, am, gu int32
	var gv, ci, gw, cj, gx, ck, cl, cm, e, cn, co, cp, gy, bw, gz, an int32
	var cq, cr, gA, gB, gC, cs, x, gD, gE, bx, by, ct, cu, cv, cw, ae int32
	var ao, cx, cy, af, cz, cA, cB, cC, cD, gF, gG, cE, gH, gI, gJ, f int32
	var ap, gK, gL, gM, gN, cF, cG, cH, cI, gO, gP, gQ, gR, cJ, cK, cL int32
	var cM, V, cN, bz, cO, cP, cQ, cR, aq, bA, gS, gT, cS, gU, gV, bB int32
	var gW, gX, cT, gY, cU, gZ, g0, g1, g2, o, cV, cW, ar, cX, a1, cY int32
	var g3, cZ, c0, W, g4, g5, c1, c2, c3, c4, C, c5, c6, g6, as, g7 int32
	var g8, g9, ha, hb, at, c7, c8, c9, da, hc, hd, db, dc, dd, de, df int32
	var dg, au, a2, dh, di, dj, dk, dl, bC, dm, dn, av, he, hf, hg, hh int32
	var do, dp, dq, dr, hi, hj, ds, hk, hl, hm, p, hn, ho, hp, hq, dt int32
	var du, dv, dw, dx, dy, hr, hs, dz, ht, hu, hv, X, dA, hw, dB, dC int32
	var dD, bD, dE, dF, hx, dG, dH, hy, hz, hA, dI, hB, dJ, bE, dK, hC int32
	var hD, dL, hE, hF, hG, D, hH, dM, dN, dO, dP, dQ, dR, n, dS, aw int32
	var hI, dT, hJ, dU, hK, dV, hL, dW, dX, hM, hN, hO, bF, dY, hP, hQ int32
	var hR, dZ, hS, hT, d0, hU, hV, hW, Y, E, d1, d2, d3, d4, d5, hX int32
	var ag, d6, hY, hZ, d7, y, d8, d9, ea, h0, h1, eb, h2, h3, h4, h5 int32
	var h6, ec, ed, ee, ef, bG, eg, eh, g, ei, h7, h8, ej, h9, ia, ib int32
	var h, ic, ek, bH, id, ie, ig, ih, ax, bI, el, em, ii, en, ij, ik int32
	var il, im, in, eo, io, ep, ip, ay, eq, iq, er, az, es, et, ir, is int32
	var it, eu, bJ, ev, ew, ex, iu, iv, ey, iw, ix, iy, q, iz, iA, iB int32
	var iC, ez, eA, eB, eC, eD, eE, iD, iE, eF, iF, iG, iH, z, Z, eG int32
	var bK, eH, eI, eJ, ah, bL, bM, bN, eK, F, eL, eM, eN, eO, eP, eQ int32
	var eR, ai, eS, a3, eT, eU, eV, eW, iI, bO, eX, iJ, iK, A, eY, iL int32
	var bP, iM, aA, eZ, e0, iN, iO, iP, e1, B, iQ, iR, bQ, bR, e2, e3 int32
	var e4, e5, aj, aB, e6, e7, aC, e8, e9, fa, fb, fc, fd, fe, iS, bS int32
	var iT, aD, ff, fg, iU, iV, iW, fh, w, fi, iX, aE, iY, iZ, bT, bU int32
	var fj, fk, fl, fm, fn, ak, aF, fo, fp, fq, fr, fs, ft, fu, fv, G int32
	var H, I, J, K, fw, fx, aG, aH, aI, aJ, bV, aK, aL, fy, L, N int32
	var O, P, Q, R, fz, fA, aM, aN, aO, aP, aQ, r, s, t, u, v int32
	var fB, fC, fD, aR, fE, i, j, k, l, fF, aS, aT, aU, aV, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, S, T, U, fO, fP, al, aa, fQ, fR, a4 int32
	var fS, fT, a5, fU, fV, a6, fW, fX, a7, fY, fZ, a8, f0, f1, aW, a9 int32
	var i0, i1, i2, ba, f2, f3, bb, f4, f5, bc, f6, f7, bd, f8, f9, be int32
	var ga, gb, gc, aX int32
	var gd, i3, i4, i5, bW int64
	var i6 float64
	_, _, _, _, _ = gj, gu, g4, h5, i2
	bX = 0
	ge = m.G0
	b = ge - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gd
	bf = m.G1
	i3 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i5
	if l3 == bX {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto k
	}
	if aY == 0 {
		goto O
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + 41798
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 30434
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aZ+123345, b+16)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto u
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f4 {
		goto u
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f5
	if f5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		goto v
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f6 {
		goto v
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f7
	if f7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == 0 {
		goto w
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f8 {
		goto w
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f9
	if f9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
w:
	be = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if be == 0 {
		goto x
	}
	ga = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ga {
		goto x
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gb
	if gb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	gc = m.G1
	Fn388(m, gc+41787, 6441, gc+2422)
	a = m.M
	aX = 0
m:
	m.G0 = b + 144
	return aX
k:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba == 0 {
		goto l
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f2 {
		goto l
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f3
	if f3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 41798
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9 + 30434
	i0 = m.G10
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, a9+123345, b+48)
	a = m.M
	goto k
aS:
	aW = ac + 2
	goto d
aT:
	aW = ac + 3
	goto d
n:
	ce = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[22])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[23])))
	if cf < 1 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if gt != 12 {
		goto T
	}
	cg = m.G1
	ch = cf + -1
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[23]))) = ch
	am = *(*int32)(unsafe.Add(a, uint32(cg+900452+ch<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	gu = m.Env.PyObject_Init(m, am, a0)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	e = am
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bv
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
aV:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
aW:
	cp = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[2])))
	bw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[25])))
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bw, gz)
	a = m.M
	if an == 0 {
		goto aX
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cq {
		x = an
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cq + 1
	x = an
U:
	gD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gE = m.G43
	if gD == gE {
		goto aY
	}
	ae = 0
	ao = x
	cx = b + 84
	cy = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = Fn399(m, ao, cx, cy)
	a = m.M
	if ae == 0 {
		goto y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
V:
	if af == 0 {
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = m.G9
	gG = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[26])))
	if cD == gF {
		goto a0
	}
	gH = m.G28
	if cD != gH {
		goto a1
	}
a0:
	gI = Fn782(m, d, cE)
	a = m.M
	f = gI
a2:
	if f != 0 {
		goto a3
	}
	aR = 6461
o:
	fE = 0
	i = c
	j = fE
	k = fE
	l = aR
a:
	fF = m.G1
	Fn388(m, fF+41787, l, fF+2422)
	a = m.M
	aS = i
	aT = j
	aU = 0
	aV = k
a4:
	fG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	if f == 0 {
		goto A
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fI {
		goto A
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fJ
	if fJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if aT == 0 {
		goto B
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fK {
		goto B
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fL
	if fL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	if aV == 0 {
		S = e
		T = aS
		U = aU
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fM {
		S = e
		T = aS
		U = aU
		goto e
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN
	if fN != 0 {
		S = e
		T = aS
		U = aU
		goto e
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	S = e
	T = aS
	U = aU
e:
	fO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fO {
		al = S
		aa = U
		goto C
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fP
	if fP != 0 {
		al = S
		aa = U
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	al = S
	aa = U
C:
	fQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fQ {
		goto X
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fR
	if fR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 == 0 {
		goto D
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fS {
		goto D
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fT
	if fT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a5 == 0 {
		goto E
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto E
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fV
	if fV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 == 0 {
		goto F
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fW {
		goto F
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fX
	if fX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a7 == 0 {
		goto G
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fY {
		goto G
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fZ
	if fZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a8 == 0 {
		aX = aa
		goto m
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f0 {
		aX = aa
		goto m
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f1
	if f1 != 0 {
		aX = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aX = aa
	goto m
Y:
	b9 = (1 - l2) & 3
	if b9 == 0 {
		bu = l2
		goto a5
	}
	bs = b + 112 + l2<<2
	ca = b9
	bt = l2
a6:
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gm == 0 {
		aW = bt
		goto d
	}
	cb = bt + 1
	cc = ca + -1
	if cc != 0 {
		bs = bs + 4
		ca = cc
		bt = cb
		goto a6
	}
	bu = cb
a5:
	if uint32(l2+-2) < 3 {
		goto n
	}
	ab = b + 112 + bu<<2
	ac = bu
a7:
	gn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gn == 0 {
		aW = ac
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gp != 0 {
		goto a8
	}
	aW = ac + 1
	goto d
aP:
	br = 0
	gk = m.G1
	gl = Fn524(m, l3, bY, b+80, br, b+112, l2, aY, gk+41798, br)
	a = m.M
	if gl < br {
		goto k
	}
	goto Y
O:
	if l2 != 5 {
		goto aR
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b6 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b7 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b8 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b8 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	goto n
P:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b3 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b3 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = 0
	gf = m.G1
	gg = Fn524(m, l3, bY, b+80, bl, b+112, l2, aY, gf+41798, bl)
	a = m.M
	if gg < bl {
		goto k
	}
	if 4 < uint32(l2) {
		goto n
	}
	goto Y
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	goto P
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b1 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	goto Q
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b0 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	goto R
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bZ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bZ + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bg
	goto S
a8:
	gq = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gq == 0 {
		goto aS
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gr == 0 {
		goto aT
	}
	cd = ac + 4
	if cd != 5 {
		ab = ab + 16
		ac = cd
		goto a7
	}
	goto n
T:
	gv = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	ci = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, a0, 0)
	a = m.M
	if ci != 0 {
		e = ci
		goto aU
	}
	gw = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < cj {
		goto bj
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = cj + 1
bj:
	ck = m.G1
	Fn388(m, ck+41787, 6441, ck+2422)
	a = m.M
	cl = 0
	cm = m.G5
	if c != 0 {
		S = cm
		T = c
		U = cl
		goto e
	}
	al = cm
	aa = cl
	goto C
Z:
	i = c
	j = fD
	k = 0
	l = 6462
	goto a
aa:
	if cI == 0 {
		goto f
	}
	gO = m.G31
	if f == gO {
		goto ab
	}
	gP = m.G30
	if f == gP {
		goto ab
	}
	gQ = m.G5
	if f != gQ {
		goto bk
	}
ab:
	gR = m.G31
	cL = base.B2i32(f == gR)
bl:
	if cL == 0 {
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cM + 1
bm:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cN + 1
bn:
	bz = 6464
	cO = m.Env.PyObject_Size(m, V)
	a = m.M
	if cO != -1 {
		goto bo
	}
	cP = 0
	L = V
	N = c
	O = cP
	P = f
	Q = cP
	R = bz
g:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fz {
		aM = L
		aN = N
		aO = O
		aP = Q
		aQ = R
		goto H
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		aM = L
		aN = N
		aO = O
		aP = Q
		aQ = R
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aM = L
	aN = N
	aO = O
	aP = Q
	aQ = R
H:
	if aM == 0 {
		i = aN
		j = aO
		k = aP
		l = aQ
		goto a
	}
	r = aM
	s = aN
	t = aO
	u = aP
	v = aQ
b:
	fB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fB {
		i = s
		j = t
		k = u
		l = v
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fC
	if fC != 0 {
		i = s
		j = t
		k = u
		l = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = s
	j = t
	k = u
	l = v
	goto a
z:
	cH = m.G1
	Fn388(m, cH+41787, 6459, cH+2422)
	a = m.M
	S = e
	T = c
	U = 0
	goto e
aX:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bp
	}
	gA = m.G11
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cr, gB)
	a = m.M
	if gC == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cs = Fn410(m, bw)
	a = m.M
	if cs == 0 {
		goto z
	}
	x = cs
	goto U
aY:
	bx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	by = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
bq:
	cu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cu + 1
br:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	ae = by
	ao = bx
	cx = b + 80
	cy = 3
	goto aZ
a1:
	gJ = m.Env.PyObject_GetItem(m, d, cE)
	a = m.M
	f = gJ
	goto a2
a3:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gK = m.G31
	if ap == gK {
		goto ad
	}
	gL = m.G30
	if ap == gL {
		goto ad
	}
	gM = m.G5
	if ap != gM {
		goto bs
	}
ad:
	gN = m.G31
	cI = base.B2i32(ap == gN)
	goto aa
bs:
	cF = 0
	cG = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if cF <= cG {
		cI = cG
		goto aa
	}
	fD = cF
	goto Z
h:
	fy = 0
	L = fy
	N = c
	O = aK
	P = f
	Q = fy
	R = aL
	goto g
f:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	he = m.G31
	if av == he {
		goto ae
	}
	hf = m.G30
	if av == hf {
		goto ae
	}
	hg = m.G5
	if av != hg {
		goto bt
	}
ae:
	hh = m.G31
	dq = base.B2i32(av == hh)
bu:
	if dq != 0 {
		goto af
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hi = m.G9
	hj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[27])))
	if dr == hi {
		goto bv
	}
	hk = m.G28
	if dr != hk {
		goto bw
	}
bv:
	hl = Fn782(m, d, ds)
	a = m.M
	p = hl
bx:
	if p != 0 {
		goto by
	}
	aR = 6466
	goto o
bk:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cK < cJ {
		fD = cJ
		goto Z
	}
	cL = cK
	goto bl
bo:
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	aq = m.Env.PyLong_FromSsize_t(m, cO)
	a = m.M
	if aq == 0 {
		aK = 0
		aL = bz
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bA = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gT
	cS = b + 80 | 4
	gU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[29])))
	gV = m.G53
	bB = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	if gU != bB {
		goto bz
	}
	cT = 24
bA:
	gY = m.G53
	cU = *(*int32)(unsafe.Add(a, uint32(gY+cT)))
	if cU == 0 {
		goto ah
	}
	gZ = m.G53
	g0 = m.T0[cU].(func(*base.Module, int32, int32, int32, int32) int32)(m, gZ, cS, -2147483645, 0)
	a = m.M
	o = g0
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	ar = 0
	if o == ar {
		aK = ar
		aL = bz
		goto h
	}
	cX = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[30])))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[31])))
	if cY < 1 {
		goto aj
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if g3 != 28 {
		goto aj
	}
	cZ = m.G1
	c0 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[31]))) = c0
	W = *(*int32)(unsafe.Add(a, uint32(cZ+900452+c0<<2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 0
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(W))) = bW
	g4 = m.Env.PyObject_Init(m, W, a1)
	a = m.M
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	C = W
bC:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = e
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c6 + 1
bE:
	g6 = m.G2
	as = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	g8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[35])))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[36])))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[37])))
	at = Fn793(m, g7, g6+88, g8, C, g9, ha, hb)
	a = m.M
	if at == 0 {
		au = C
		goto I
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto al
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	db = m.Env.PyObject_VectorcallMethod(m, hd, b+80, int32(-2147483646), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
an:
	if db != 0 {
		goto bF
	}
	dg = 0
	i = c
	j = dg
	k = dg
	l = 6463
	goto a
ah:
	g1 = m.G53
	g2 = m.Env.PyObject_VectorcallDict(m, g1, cS, int32(-2147483645), int32(0))
	a = m.M
	o = g2
	goto bB
bz:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+85)))
	if gW&8 == 0 {
		goto ah
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	cT = gX
	goto bA
bF:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = db
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dm {
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dn
	if dn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto f
I:
	a2 = 6463
	dh = m.G1
	Fn388(m, dh+32829, a2, dh+2422)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto ao
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		aK = ar
		aL = a2
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if dl != 0 {
		aK = ar
		aL = a2
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aK = ar
	aL = a2
	goto h
aj:
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)+152))
	c1 = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, a1, 0)
	a = m.M
	if c1 != 0 {
		C = c1
		goto bC
	}
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		au = c2
		goto I
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	au = c4
	goto I
bt:
	do = 0
	dp = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if do <= dp {
		dq = dp
		goto bu
	}
	i = c
	j = do
	k = 0
	l = 6466
	goto a
p:
	bV = 0
	if aI == bV {
		aM = aG
		aN = c
		aO = aH
		aP = bV
		aQ = aJ
		goto H
	}
	L = aG
	N = c
	O = aH
	P = aI
	Q = bV
	R = aJ
	goto g
c:
	fw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fw {
		aG = G
		aH = I
		aI = J
		aJ = K
		goto p
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fx
	if fx != 0 {
		aG = G
		aH = I
		aI = J
		aJ = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aG = G
	aH = I
	aI = J
	aJ = K
	goto p
i:
	eY = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2])))
	bP = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[39])))
	iM = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iL, bP, iM)
	a = m.M
	if aA == 0 {
		goto bG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eZ {
		B = aA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ + 1
	B = aA
ap:
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iR = m.G43
	if iQ == iR {
		goto bH
	}
	aj = 0
	aB = B
	e6 = -2147483645
	e7 = b + 80 | 4
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aC = Fn399(m, aB, e7, e6)
	a = m.M
	if aj == 0 {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	fa = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fa {
		goto aq
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fb
	if fb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	if aC == 0 {
		goto K
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto ar
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	fe = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[2])))
	bS = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[40])))
	iT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iS, bS, iT)
	a = m.M
	if aD == 0 {
		goto bJ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ff {
		w = aD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ff + 1
	w = aD
as:
	fi = 0
	iX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = Fn590(m, aC, iX, fi)
	a = m.M
	if aE != 0 {
		goto bK
	}
	L = fi
	N = aC
	O = g
	P = w
	Q = A
	R = 6481
	goto g
bL:
	iI = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[7])))
	eX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eX {
		A = bO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eX + 1
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[7])))
	A = iK
	goto i
bM:
	F = Fn626(m, z, ah, 0)
	a = m.M
	if F != 0 {
		goto bN
	}
	G = 0
	H = z
	I = g
	J = ah
	K = bK
	goto c
L:
	eK = 0
	G = eK
	H = bL
	I = bM
	J = eK
	K = bN
	goto c
q:
	hx = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[7])))
	if ad == dG {
		goto bO
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hy = m.G36
	if dH != hy {
		goto bP
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bE = (hz ^ -1) & 1
at:
	if bE != 0 {
		goto au
	}
bO:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hC = m.G9
	hD = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[41])))
	if dK == hC {
		goto bQ
	}
	hE = m.G28
	if dK != hE {
		goto bR
	}
bQ:
	hF = Fn782(m, d, dL)
	a = m.M
	D = hF
bS:
	if D != 0 {
		goto bT
	}
	aR = 6469
	goto o
af:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hr = m.G9
	hs = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[42])))
	if dy == hr {
		goto bU
	}
	ht = m.G28
	if dy != ht {
		goto bV
	}
bU:
	hu = Fn782(m, d, dz)
	a = m.M
	X = hu
bW:
	if X != 0 {
		goto bX
	}
	aR = 6467
	goto o
bw:
	hm = m.Env.PyObject_GetItem(m, d, ds)
	a = m.M
	p = hm
	goto bx
by:
	hn = m.G31
	if p == hn {
		goto av
	}
	ho = m.G30
	if p == ho {
		goto av
	}
	hp = m.G5
	if p != hp {
		goto bY
	}
av:
	hq = m.G31
	dv = base.B2i32(p == hq)
bZ:
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto aw
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	if dv == 0 {
		goto q
	}
	goto af
bY:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dt <= du {
		dv = du
		goto bZ
	}
	bL = p
	bM = dt
	bN = 6466
	goto L
bV:
	hv = m.Env.PyObject_GetItem(m, d, dz)
	a = m.M
	X = hv
	goto bW
bX:
	dA = 0
	hw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dB = Fn590(m, X, hw, dA)
	a = m.M
	if dB == 0 {
		bL = X
		bM = dA
		bN = 6467
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto ax
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dB
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto q
j:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	if az == 0 {
		goto r
	}
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(e)+8))
	it = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[43])))
	eu = m.Env.PyNumber_InPlaceAdd(m, is, it)
	a = m.M
	if eu != 0 {
		goto b0
	}
	i = c
	j = g
	k = 0
	l = 6473
	goto a
az:
	az = 1
	goto j
b1:
	r = D
	s = c
	t = 0
	u = dN
	v = 6469
	goto b
s:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h7 = m.G9
	h8 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[41])))
	if ei == h7 {
		goto b2
	}
	h9 = m.G28
	if ei != h9 {
		goto b3
	}
b2:
	ia = Fn782(m, d, ej)
	a = m.M
	h = ia
b4:
	if h != 0 {
		goto b5
	}
	i = c
	j = g
	k = 0
	l = 6472
	goto a
au:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto b6
	}
	aR = 6470
	goto o
bP:
	hA = m.G35
	if dH == hA {
		i6 = *(*float64)(unsafe.Add(a, uint32(ad)+8))
		bE = base.F64_ne(i6, float64(0))
		goto at
	}
	dI = 0
	hB = m.Env.PyObject_RichCompare(m, ad, dG, int32(3))
	a = m.M
	dJ = Fn423(m, hB)
	a = m.M
	if dI <= dJ {
		bE = dJ
		goto at
	}
	i = c
	j = dI
	k = 0
	l = 6469
	goto a
bR:
	hG = m.Env.PyObject_GetItem(m, d, dL)
	a = m.M
	D = hG
	goto bS
bT:
	hH = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[44])))
	if D != dM {
		goto b7
	}
	dP = 0
b8:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	if dP != 0 {
		g = 0
		goto s
	}
	goto au
b7:
	dN = 0
	dO = m.Env.PyUnicode_Contains(m, dM, D)
	a = m.M
	if dO < dN {
		goto b1
	}
	dP = base.B2i32(dO != 1)
	goto b8
b6:
	dS = 0
	aw = 6470
	hI = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[45])))
	hJ = m.Env.PyDict_SetItem(m, n, dT, dT)
	a = m.M
	if !(dS <= hJ) {
		r = n
		s = c
		t = 0
		u = dS
		v = aw
		goto b
	}
	dU = 0
	hK = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[46])))
	hL = m.Env.PyDict_SetItem(m, n, dV, dV)
	a = m.M
	if !(dU <= hL) {
		r = n
		s = c
		t = 0
		u = dU
		v = aw
		goto b
	}
	dW = 0
	dX = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[47])))
	hN = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[45])))
	hO = m.Env.PyDict_SetItem(m, n, hM, hN)
	a = m.M
	if !(dW <= hO) {
		r = n
		s = c
		t = 0
		u = dW
		v = aw
		goto b
	}
	bF = 0
	dY = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[48])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[46])))
	hR = m.Env.PyDict_SetItem(m, n, hP, hQ)
	a = m.M
	if !(bF <= hR) {
		r = n
		s = c
		t = 0
		u = bF
		v = aw
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hS = m.G9
	hT = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[41])))
	if dZ == hS {
		goto b9
	}
	hU = m.G28
	if dZ != hU {
		goto ca
	}
b9:
	hV = Fn782(m, d, d0)
	a = m.M
	Y = hV
cb:
	if Y != 0 {
		goto cc
	}
	r = n
	s = c
	t = 0
	u = bF
	v = aw
	goto b
ca:
	hW = m.Env.PyObject_GetItem(m, d, d0)
	a = m.M
	Y = hW
	goto cb
cc:
	E = Fn782(m, n, Y)
	a = m.M
	if E == 0 {
		d1 = 0
		G = n
		H = Y
		I = d1
		J = d1
		K = 6470
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aB:
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	hX = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[49])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d6 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	d7 = 0
	y = m.Env.PyObject_VectorcallMethod(m, hZ, b+80, int32(-2147483645), d7)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d8 {
		goto aD
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d9
	if d9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aD:
	if y == 0 {
		i = c
		j = E
		k = d7
		l = 6471
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h0 = m.G17
	if ea == h0 {
		goto ce
	}
	h1 = m.G5
	if y != h1 {
		eb = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(ea)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = eb + 30500
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h2
		h3 = m.G10
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, eb+30205, b)
		a = m.M
		aG = 0
		aH = E
		aI = y
		aJ = 6471
		goto p
	}
ce:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ec = m.Env.PyNumber_InPlaceAdd(m, h6, y)
	a = m.M
	if ec == 0 {
		ed = 0
		L = ed
		N = c
		O = E
		P = y
		Q = ed
		R = 6471
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ee {
		goto aE
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ef
	if ef != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ec
	eg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eg {
		g = E
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eh
	if eh != 0 {
		g = E
		goto s
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	g = E
	goto s
b3:
	ib = m.Env.PyObject_GetItem(m, d, ej)
	a = m.M
	h = ib
	goto b4
b5:
	ic = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[43])))
	if h == ek {
		goto az
	}
	bH = 0
	id = m.G5
	if h == id {
		az = bH
		goto j
	}
	ie = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ig = m.G17
	if ie != ig {
		goto cf
	}
	ih = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ih != 1 {
		az = bH
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bI = ax & 32
	el = int32(uint32(ax)>>2) & 7
	if el == 1 {
		goto cg
	}
	if el != 2 {
		goto ch
	}
	if bI == 0 {
		goto ci
	}
	if ax&64 != 0 {
		goto cj
	}
	em = 28
ck:
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(h+em))))
	ay = ii
t:
	if ay == 37 {
		goto az
	}
	az = bH
	goto j
cf:
	eq = 0
	iq = m.Env.PyObject_RichCompare(m, h, ek, int32(2))
	a = m.M
	er = Fn423(m, iq)
	a = m.M
	if eq <= er {
		az = er
		goto j
	}
	G = 0
	H = h
	I = g
	J = eq
	K = 6472
	goto c
ch:
	if bI == 0 {
		goto cl
	}
	if ax&64 != 0 {
		goto cm
	}
	eo = 28
cn:
	ep = h + eo
co:
	ip = *(*int32)(unsafe.Add(a, uint32(ep)))
	ay = ip
	goto t
ci:
	im = *(*int32)(unsafe.Add(a, uint32(h)+28))
	in = int32(*(*uint16)(unsafe.Add(a, uint32(im))))
	ay = in
	goto t
cg:
	if bI == 0 {
		goto cp
	}
	if ax&64 != 0 {
		goto cq
	}
	en = 28
cr:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(h+en))))
	ay = ij
	goto t
cj:
	em = 20
	goto ck
cp:
	ik = *(*int32)(unsafe.Add(a, uint32(h)+28))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	ay = il
	goto t
cq:
	en = 20
	goto cr
cl:
	io = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ep = io
	goto co
cm:
	eo = 20
	goto cn
r:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G9
	iv = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[51])))
	if ex == iu {
		goto cs
	}
	iw = m.G28
	if ex != iw {
		goto ct
	}
cs:
	ix = Fn782(m, d, ey)
	a = m.M
	q = ix
cu:
	if q != 0 {
		goto cv
	}
	i = c
	j = g
	k = 0
	l = 6475
	goto a
b0:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto r
ct:
	iy = m.Env.PyObject_GetItem(m, d, ey)
	a = m.M
	q = iy
	goto cu
cv:
	iz = m.G31
	if q == iz {
		goto aF
	}
	iA = m.G30
	if q == iA {
		goto aF
	}
	iB = m.G5
	if q != iB {
		goto cw
	}
aF:
	iC = m.G31
	eB = base.B2i32(q == iC)
cx:
	eC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eC {
		goto aG
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eD
	if eD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	if eB == 0 {
		goto bL
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iD = m.G9
	iE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[52])))
	if eE == iD {
		goto cy
	}
	iF = m.G28
	if eE != iF {
		goto cz
	}
cy:
	iG = Fn782(m, d, eF)
	a = m.M
	z = iG
cA:
	if z != 0 {
		goto cB
	}
	i = c
	j = g
	k = 0
	l = 6476
	goto a
cw:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ez <= eA {
		eB = eA
		goto cx
	}
	G = 0
	H = q
	I = g
	J = ez
	K = 6475
	goto c
cz:
	iH = m.Env.PyObject_GetItem(m, d, eF)
	a = m.M
	z = iH
	goto cA
cB:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eG + 1
cC:
	bK = 6476
	eH = m.Env.PyObject_Size(m, Z)
	a = m.M
	if eH == -1 {
		G = 0
		H = z
		I = g
		J = Z
		K = bK
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	ah = m.Env.PyLong_FromSsize_t(m, eH)
	a = m.M
	if ah != 0 {
		goto bM
	}
	bL = z
	bM = g
	bN = bK
	goto L
bN:
	eL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	eP = 0
	eQ = 6476
	eR = m.Env.PyObject_Size(m, af)
	a = m.M
	if eR == -1 {
		r = F
		s = c
		t = g
		u = eP
		v = eQ
		goto b
	}
	ai = m.Env.PyLong_FromSsize_t(m, eR)
	a = m.M
	if ai == 0 {
		r = F
		s = c
		t = g
		u = eP
		v = eQ
		goto b
	}
	eS = 0
	a3 = Fn626(m, F, ai, eS)
	a = m.M
	if a3 == 0 {
		L = F
		N = c
		O = g
		P = ai
		Q = eS
		R = 6476
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eT {
		goto aK
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eU
	if eU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eV {
		A = a3
		goto i
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eW
	if eW != 0 {
		A = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	A = a3
	goto i
K:
	i = c
	j = g
	k = A
	l = 6479
	goto a
bG:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto cD
	}
	iN = m.G11
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, e0, iO)
	a = m.M
	if iP == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	e1 = Fn410(m, bP)
	a = m.M
	if e1 == 0 {
		goto K
	}
	B = e1
	goto ap
bH:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e2 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = e2 + 1
cE:
	e3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < e3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e3 + 1
cF:
	e4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e4 {
		goto aL
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e5
	if e5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	aj = bR
	aB = bQ
	e6 = 4
	e7 = b + 80
	goto bI
M:
	i = aC
	j = g
	k = A
	l = 6481
	goto a
bJ:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto cG
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, fg, iV)
	a = m.M
	if iW == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	fh = Fn410(m, bS)
	a = m.M
	if fh == 0 {
		goto M
	}
	w = fh
	goto as
bK:
	iY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iZ = m.G43
	if iY == iZ {
		goto cH
	}
	fn = b + 80 | 4
	ak = 0
	aF = w
	fo = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	fp = Fn399(m, aF, fn, fo)
	a = m.M
	if ak == 0 {
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fq {
		goto N
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fr
	if fr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	fs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fs {
		goto aM
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ft
	if ft != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		goto aN
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fv
	if fv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	if fp == 0 {
		goto M
	}
	aS = aC
	aT = g
	aU = fp
	aV = A
	goto a4
cH:
	bT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
cJ:
	fk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fk {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fk + 1
cK:
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fl {
		goto aO
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fm
	if fm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	fn = b + 80
	ak = bU
	aF = bT
	fo = 4
	goto cI
}
func Fn8803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, gK, b, cp, bt, bu, cq, bv, cr, bw, gL, gM, cs, gN, ct, gO int32
	var cu, aZ, gP, bx, gQ, by, cv, bz, cw, gR, cx, gS, cy, a0, gT, gU int32
	var gV, L, r, cz, a1, cA, P, gW, bA, Q, gX, cB, bB, cC, bC, cD int32
	var gY, N, A, B, gZ, cE, g0, cF, g1, g2, am, cG, a2, cH, cI, g3 int32
	var g4, cJ, g5, cK, g6, g7, an, cL, cM, g8, g9, cN, ha, cO, a3, cP int32
	var cQ, cR, cS, hb, cT, hc, cU, cV, hd, cW, he, cX, hf, hg, t, cY int32
	var cZ, hh, hi, c0, bD, hj, c1, c2, hk, hl, hm, hn, ho, hp, hq, hr int32
	var c3, c4, hs, d, c5, c6, c7, ht, c8, hu, c9, hv, hw, u, da, db int32
	var hx, hy, dc, bE, hz, dd, de, hA, hB, hC, hD, hE, hF, hG, hH, df int32
	var dg, hI, e, dh, di, dj, hJ, dk, hK, dl, hL, hM, f, hN, dm, hO int32
	var dn, hP, hQ, g, bF, bG, bH, do, dp, dq, dr, ds, dt, du, dv, hR int32
	var bI, hS, ay, dw, dx, hT, hU, hV, dy, C, dz, hW, hX, ao, bJ, dA int32
	var dB, dC, hY, hZ, h0, h1, h2, h3, h4, h5, dD, dE, h6, ap, dF, O int32
	var h7, h8, a4, R, dG, dH, dI, dJ, h9, dK, bK, ia, dL, dM, S, dN int32
	var az, aA, dO, c, dP, dQ, dR, dS, dT, dU, dV, dW, aq, dX, dY, dZ int32
	var d0, d1, ib, ic, id, ie, z, d2, d3, bL, ig, ih, J, d4, bM, d5 int32
	var d6, d7, d8, bN, ii, bO, d9, ij, aB, ik, F, ea, eb, ec, ed, ee int32
	var a5, il, im, ef, eg, bP, eh, ei, ej, ek, in, io, ip, iq, el, em int32
	var en, eo, ep, ir, is, it, iu, iv, bQ, eq, er, es, et, eu, ev, ew int32
	var iw, bR, ix, aC, ex, ey, iy, iz, iA, ez, v, eA, eB, eC, eD, iB int32
	var iC, iD, iE, w, a6, eE, bS, iF, iG, ar, eF, bT, eG, eH, eI, eJ int32
	var eK, D, eL, eM, eN, eO, bU, iH, iI, aD, eP, bV, eQ, eR, eS, eT int32
	var iJ, iK, aE, aF, eU, eV, bW, bX, eW, eX, T, a7, aG, a8, eY, eZ int32
	var e0, e1, e2, iL, bY, e3, iM, iN, s, e4, e5, e6, e7, iO, iP, iQ int32
	var iR, x, e8, e9, bZ, iS, iT, as, fa, b0, fb, fc, fd, E, fe, ff int32
	var fg, b1, iU, iV, U, fh, b2, fi, fj, fk, a9, aH, K, ba, fl, b3 int32
	var fm, G, fn, b4, iW, iX, at, fo, b5, fp, fq, fr, fs, H, ft, fu int32
	var fv, b6, iY, iZ, aI, fw, b7, fx, fy, fz, i0, i1, fA, V, bb, y int32
	var bc, fB, fC, fD, fE, fF, i2, i3, bd, fG, fH, fI, fJ, i4, i5, i6 int32
	var fK, fL, au, av, aw, fM, fN, fO, W, X, be, bf, bg, bh, b8, Y int32
	var Z, ax, aa, ab, ac, ad, fP, fQ, fR, fS, aJ, fT, fU, b9, fV, fW int32
	var aK, aL, aM, fX, ca, cb, fY, fZ, f0, f1, bi, bj, cc, cd, ce, bk int32
	var i7, i8, i9, bl, f2, f3, f4, ja, f5, jb, jc, aN, aO, h, i, j int32
	var k, l, n, o, p, q, f6, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, f7, f8, ae, af, ag, ah, ai int32
	var aj, ak, al, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, I, bm, gq, gr, bn, gs, gt, bo, gu, gv, gw, bp, jd int32
	var je, jf, bq, gx, gy, br, gz, gA, bs, gB, gC, gD, aY int32
	var jg, jh, ji, jj, gE, gF, jk, jl, gG, gH, jm, jn, gI, gJ int64
	var jo, jp, jq float64
	_, _, _ = gV, iv, jf
	co = 0
	gK = m.G0
	b = gK - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	cp = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jh
	if l3 == co {
		goto V
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto o
	}
	if bt == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0 + 11271
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0 + 30434
	gT = m.G10
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, a0+123345, b+16)
	a = m.M
h:
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto p
	}
	gz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gz {
		goto p
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gA
	if gA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bs == 0 {
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gB {
		goto q
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gC
	if gC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
q:
	gD = m.G1
	Fn8628(m, gD+11267, 385, gD+775)
	a = m.M
	aY = 0
i:
	m.G0 = b + 128
	return aY
o:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		goto h
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gx {
		goto h
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gy
	if gy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp + 11271
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp + 30434
	jd = m.G10
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, bp+123345, b+48)
	a = m.M
	goto o
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	cA = b + 84
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(P)+92))
	bA = gW
aQ:
	Q = *(*int32)(unsafe.Add(a, uint32(bA)))
	if Q == 0 {
		goto aR
	}
	gX = m.G5
	if Q != gX {
		goto aS
	}
aR:
	cB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cB != 0 {
		bA = cB
		goto aQ
	}
	bB = 0
	N = bB
	A = bB
	B = bB
aT:
	gZ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[55])))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if cF == 0 {
		goto aU
	}
	g1 = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, r, cE)
	a = m.M
	am = g1
aV:
	cG = 395
	a2 = 0
	if am == a2 {
		ca = cG
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	g3 = m.G5
	if am == g3 {
		goto aW
	}
	g4 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[56])))
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cK == 0 {
		goto aX
	}
	g6 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, r, cJ)
	a = m.M
	an = g6
aY:
	if an == 0 {
		ca = cG
		goto r
	}
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cM
	if cM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aa:
	g8 = m.G5
	if an != g8 {
		goto aZ
	}
aW:
	g9 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < cN {
		goto a0
	}
	ha = m.G5
	*(*int32)(unsafe.Add(a, uint32(ha))) = cN + 1
a0:
	cO = *(*int32)(unsafe.Add(a, uint32(P)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = N
	if a3 == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	hb = m.G5
	if A == 0 {
		I = hb
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	hc = m.G5
	if 1073741823 < cT {
		I = hc
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cU
	cV = m.G5
	if cU == 0 {
		gn = cV
		gp = A
		goto ab
	}
	I = cV
c:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto u
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gq {
		goto u
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gr
	if gr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bn == 0 {
		goto v
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gs {
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gt
	if gt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo == 0 {
		aY = I
		goto i
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gu {
		aY = I
		goto i
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gv
	if gv != 0 {
		aY = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aY = I
	goto i
V:
	if l2 != 2 {
		goto aP
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cv + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cw + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	gR = m.G30
	cx = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < cx {
		goto a3
	}
	gS = m.G30
	*(*int32)(unsafe.Add(a, uint32(gS))) = cx + 1
a3:
	cy = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	L = cy
	goto j
W:
	bw = 0
	gL = m.G1
	gM = Fn8746(m, l3, l1+l2<<2, b+80, bw, b+96, l2, bt, gL+11271, bw)
	a = m.M
	if gM < bw {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cs != 0 {
		aZ = cs
		goto a4
	}
	gN = m.G30
	ct = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < ct {
		goto a5
	}
	gO = m.G30
	*(*int32)(unsafe.Add(a, uint32(gO))) = ct + 1
a5:
	cu = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu
	aZ = cu
a4:
	if 1 < uint32(l2) {
		L = aZ
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gP == 0 {
		gw = l2
		goto Y
	}
	bx = l2 + 1
	if bx == 2 {
		L = aZ
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b+96+bx<<2)))
	if gQ == 0 {
		gw = bx
		goto Y
	}
	L = aZ
	goto j
X:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cr + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	goto W
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	goto X
aS:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC + 1
a8:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cD {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cD + 1
a9:
	gY = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	N = Q
	A = gY
	B = bC
	goto aT
aU:
	g2 = m.Env.PyObject_GetAttr(m, r, cE)
	a = m.M
	am = g2
	goto aV
ab:
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	I = gn
	goto c
k:
	if af == 0 {
		goto w
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f9 {
		goto w
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ga
	if ga != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gb {
		goto x
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gc
	if gc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gd {
		goto y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ge
	if ge != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto z
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	if al == 0 {
		goto A
	}
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		goto A
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gi
	if gi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gj {
		goto B
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gk
	if gk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if ah == 0 {
		I = ag
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gl {
		I = ag
		goto c
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gm
	if gm != 0 {
		I = ag
		goto c
	}
	gn = ag
	gp = ah
	goto ab
C:
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ae = aP
	af = aQ
	ag = aR
	ah = aS
	ai = aT
	aj = aU
	ak = aV
	al = aW
	goto k
ac:
	if cn == 0 {
		ae = cf
		af = cg
		ag = ch
		ah = ci
		ai = cj
		aj = ck
		ak = cl
		al = cm
		goto k
	}
	aP = cf
	aQ = cg
	aR = ch
	aS = ci
	aT = cj
	aU = ck
	aV = cl
	aW = cm
	aX = cn
	goto C
a:
	f6 = m.G1
	Fn8628(m, f6+11267, n, f6+775)
	a = m.M
	cf = h
	cg = i
	ch = 0
	ci = j
	cj = k
	ck = l
	cl = o
	cm = p
	cn = q
	goto ac
D:
	Fn8602(m, cd)
	a = m.M
	Fn8602(m, ce)
	a = m.M
	i7 = m.G4
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = Fn8780(m, P, i8)
	a = m.M
	if i9 == 0 {
		goto ba
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)+88))
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = f2
	if bl == f2 {
		goto E
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f3 {
		goto E
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f4
	if f4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
E:
	ja = m.G5
	f5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < f5 {
		goto bb
	}
	jb = m.G5
	*(*int32)(unsafe.Add(a, uint32(jb))) = f5 + 1
bb:
	Fn8782(m, P, B, N, A)
	a = m.M
	jc = m.G5
	aN = 0
	cf = aN
	cg = bi
	ch = jc
	ci = aN
	cj = bj
	ck = aN
	cl = aN
	cm = aN
	cn = bk
	goto ac
ad:
	bi = fY
	bj = a2
	cc = fZ
	cd = f0
	ce = f1
	bk = 0
	goto D
r:
	cb = 0
	fY = cb
	fZ = ca
	f0 = cb
	f1 = cb
	goto ad
aZ:
	hd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[57])))
	he = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if cX == 0 {
		goto bc
	}
	hf = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, r, cW)
	a = m.M
	t = hf
bd:
	cY = 397
	if t == 0 {
		ca = cY
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hh = m.G36
	hi = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[58])))
	if cZ != hh {
		goto be
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bD&1 == 0 {
		goto bf
	}
	hj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	d = hj
d:
	if d != 0 {
		goto bg
	}
	c5 = 0
	fY = c5
	fZ = cY
	f0 = t
	f1 = c5
	goto ad
aX:
	g7 = m.Env.PyObject_GetAttr(m, r, cJ)
	a = m.M
	an = g7
	goto aY
bc:
	hg = m.Env.PyObject_GetAttr(m, r, cW)
	a = m.M
	t = hg
	goto bd
bh:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c1 != 0 {
		goto bi
	}
	c4 = c3
bj:
	hs = m.Env.PyLong_FromLong(m, c4+-1)
	a = m.M
	d = hs
	goto d
be:
	hp = m.G35
	if cZ != hp {
		goto bk
	}
	jo = *(*float64)(unsafe.Add(a, uint32(t)+8))
	hq = m.Env.PyFloat_FromDouble(m, base.F64_add(jo, float64(-1)))
	a = m.M
	d = hq
	goto d
bf:
	c1 = bD & 2
	c2 = int32(uint32(bD) >> 3)
	if c2 == 1 {
		goto bh
	}
	if c2 != 2 {
		goto bl
	}
	ji = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	jj = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	gE = ji<<30 | jj
	if c1 != 0 {
		goto bm
	}
	gF = gE
bn:
	hk = m.Env.PyLong_FromLongLong(m, gF+-1)
	a = m.M
	d = hk
	goto d
bl:
	hl = m.G36
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, t, c0)
	a = m.M
	d = ho
	goto d
bm:
	gF = 0 - gE
	goto bn
bk:
	hr = m.Env.PyNumber_Subtract(m, t, c0)
	a = m.M
	d = hr
	goto d
bi:
	c4 = 0 - c3
	goto bj
bg:
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	ht = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[55])))
	hu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if c9 == 0 {
		goto bo
	}
	hv = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, r, c8)
	a = m.M
	u = hv
bp:
	da = 398
	if u != 0 {
		goto bq
	}
	bF = 0
	bG = a2
	bH = da
af:
	do = 0
	bi = bF
	bj = bG
	cc = bH
	cd = do
	ce = do
	bk = d
	goto D
bo:
	hw = m.Env.PyObject_GetAttr(m, r, c8)
	a = m.M
	u = hw
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if B == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if N == 0 {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dr {
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ds
	if ds != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if A == 0 {
		goto H
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	dv = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[59])))
	bI = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[60])))
	hS = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bI, hS)
	a = m.M
	if ay == 0 {
		goto bs
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		C = ay
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw + 1
	C = ay
ag:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hW = m.G36
	hX = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[58])))
	if dz != hW {
		goto bt
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ&1 == 0 {
		goto bu
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dA {
		O = ao
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA + 1
	O = ao
ah:
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h8 = m.G43
	if h7 != h8 {
		goto bv
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dG + 1
bw:
	dH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dH {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dH + 1
bx:
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		goto ai
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	h9 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[61])))
	if dK == 0 {
		goto by
	}
	dM = 2
	S = dK
	dN = b + 80
	az = R
	aA = a4
bz:
	dO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dO {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dO + 1
bA:
	c = m.Env.PyObject_Vectorcall(m, aA, dN, dM, S)
	a = m.M
	if az == 0 {
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto aj
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dV {
		goto al
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dW
	if dW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
al:
	if c == 0 {
		goto J
	}
	aq = 0
	dX = Fn8761(m, e, d)
	a = m.M
	if aq <= dX {
		goto bB
	}
	b9 = 405
am:
	fV = 0
	h = c
	i = e
	j = fV
	k = f
	l = aq
	n = b9
	o = g
	p = fV
	q = d
	goto a
bq:
	db = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hx = m.G36
	hy = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[58])))
	if db != hx {
		goto bC
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bE&1 == 0 {
		goto bD
	}
	hz = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = hz
e:
	if e != 0 {
		goto bE
	}
	dh = 0
	bi = dh
	bj = a2
	cc = da
	cd = dh
	ce = u
	bk = d
	goto D
bF:
	df = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dd != 0 {
		goto bG
	}
	dg = df
bH:
	hI = m.Env.PyLong_FromLong(m, dg+-1)
	a = m.M
	e = hI
	goto e
bC:
	hF = m.G35
	if db != hF {
		goto bI
	}
	jp = *(*float64)(unsafe.Add(a, uint32(u)+8))
	hG = m.Env.PyFloat_FromDouble(m, base.F64_add(jp, float64(-1)))
	a = m.M
	e = hG
	goto e
bD:
	dd = bE & 2
	de = int32(uint32(bE) >> 3)
	if de == 1 {
		goto bF
	}
	if de != 2 {
		goto bJ
	}
	jk = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	gG = jk<<30 | jl
	if dd != 0 {
		goto bK
	}
	gH = gG
bL:
	hA = m.Env.PyLong_FromLongLong(m, gH+-1)
	a = m.M
	e = hA
	goto e
bJ:
	hB = m.G36
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+48))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hE = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, u, dc)
	a = m.M
	e = hE
	goto e
bK:
	gH = 0 - gG
	goto bL
bI:
	hH = m.Env.PyNumber_Subtract(m, u, dc)
	a = m.M
	e = hH
	goto e
bG:
	dg = 0 - df
	goto bH
bE:
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		goto an
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	hJ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[62])))
	hK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dl == 0 {
		goto bM
	}
	hL = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, r, dk)
	a = m.M
	f = hL
bN:
	if f != 0 {
		goto bO
	}
	bF = e
	bG = 0
	bH = 399
	goto af
bM:
	hM = m.Env.PyObject_GetAttr(m, r, dk)
	a = m.M
	f = hM
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	hN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[56])))
	hO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if dn == 0 {
		goto bP
	}
	hP = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, r, dm)
	a = m.M
	g = hP
bQ:
	if g != 0 {
		goto br
	}
	bF = e
	bG = f
	bH = 400
	goto af
bP:
	hQ = m.Env.PyObject_GetAttr(m, r, dm)
	a = m.M
	g = hQ
	goto bQ
f:
	fX = 0
	h = aK
	i = e
	j = fX
	k = f
	l = fX
	n = aL
	o = g
	p = aM
	q = d
	goto a
J:
	fW = 0
	aK = fW
	aL = 404
	aM = fW
	goto f
bs:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bR
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dx, hU)
	a = m.M
	if hV == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dy = Fn8635(m, bI)
	a = m.M
	if dy == 0 {
		goto J
	}
	C = dy
	goto ag
ao:
	b9 = 409
	goto am
l:
	fP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fP {
		goto ap
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fQ
	if fQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ap:
	if Z == 0 {
		goto K
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto K
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	aJ = 0
	if aa == aJ {
		h = Y
		i = e
		j = aJ
		k = f
		l = ab
		n = ac
		o = g
		p = ad
		q = d
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fT {
		h = Y
		i = e
		j = aJ
		k = f
		l = ab
		n = ac
		o = g
		p = ad
		q = d
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fU
	if fU != 0 {
		h = Y
		i = e
		j = aJ
		k = f
		l = ab
		n = ac
		o = g
		p = ad
		q = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	h = Y
	i = e
	j = aJ
	k = f
	l = ab
	n = ac
	o = g
	p = ad
	q = d
	goto a
m:
	b8 = 0
	Y = be
	Z = b8
	ax = bf
	aa = b8
	ab = b8
	ac = bg
	ad = bh
	goto l
g:
	if ap != 0 {
		O = ap
		goto ah
	}
	dF = 0
	be = dF
	bf = C
	bg = 404
	bh = dF
	goto m
bS:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dB != 0 {
		goto bT
	}
	dE = dD
bU:
	h6 = m.Env.PyLong_FromLong(m, dE+1)
	a = m.M
	ap = h6
	goto g
bt:
	h3 = m.G35
	if dz != h3 {
		goto bV
	}
	jq = *(*float64)(unsafe.Add(a, uint32(e)+8))
	h4 = m.Env.PyFloat_FromDouble(m, base.F64_add(jq, float64(1)))
	a = m.M
	ap = h4
	goto g
bu:
	dB = bJ & 2
	dC = int32(uint32(bJ) >> 3)
	if dC == 1 {
		goto bS
	}
	if dC != 2 {
		goto bW
	}
	jm = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	jn = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	gI = jm<<30 | jn
	if dB != 0 {
		goto bX
	}
	gJ = gI
bY:
	hY = m.Env.PyLong_FromLongLong(m, gJ+1)
	a = m.M
	ap = hY
	goto g
bW:
	hZ = m.G36
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+48))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	ap = h2
	goto g
bX:
	gJ = 0 - gI
	goto bY
bV:
	h5 = m.Env.PyNumber_Add(m, e, ao)
	a = m.M
	ap = h5
	goto g
bT:
	dE = 0 - dD
	goto bU
b:
	h = W
	i = e
	j = aI
	k = f
	l = K
	n = X
	o = g
	p = s
	q = d
	goto a
bZ:
	if 1073741823 < bc {
		W = c
		X = bb
		goto b
	}
	fO = bc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fO
	if fO != 0 {
		W = c
		X = bb
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	W = c
	X = bb
	goto b
n:
	fM = *(*int32)(unsafe.Add(a, uint32(au)))
	if fM <= 1073741823 {
		goto b0
	}
	h = c
	i = e
	j = 0
	k = f
	l = aq
	n = av
	o = g
	p = aw
	q = d
	goto a
aq:
	if ev == 0 {
		goto b1
	}
	ew = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[59])))
	bR = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[63])))
	ix = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iw, bR, ix)
	a = m.M
	if aC == 0 {
		goto b2
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		v = aC
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex + 1
	v = aC
ar:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+52))
	eC = *(*int32)(unsafe.Add(a, uint32(eA)+56))
	if eC == 0 {
		goto as
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if eD == 0 {
		goto as
	}
	iB = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	w = iB
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	a6 = 409
	if w != 0 {
		goto b3
	}
	be = c
	bf = v
	bg = a6
	bh = 0
	goto m
au:
	Y = eq
	Z = O
	ax = er
	aa = 0
	ab = es
	ac = et
	ad = eu
	goto l
b4:
	bQ = 0
	eq = bQ
	er = C
	es = bQ
	et = 404
	eu = bQ
	goto au
av:
	ir = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ir
	is = m.G1
	it = m.G10
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, is+81690, b)
	a = m.M
	au = J
	av = 406
	aw = 0
	goto n
by:
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		goto aw
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eo
	if eo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	ep = 0
	eq = 0
	er = a4
	es = ep
	et = 404
	eu = ep
	goto au
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	ia = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[61])))
	if dL == bK {
		goto b4
	}
	dM = -2147483647
	S = dL
	dN = cA
	az = bK
	aA = C
	goto bz
bB:
	if dX == 0 {
		goto b5
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+52))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if d0 == 0 {
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if d1 == 0 {
		goto ax
	}
	ib = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	z = ib
ay:
	d2 = 406
	if z == 0 {
		b9 = d2
		goto am
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
b6:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	J = m.Env.PyObject_VectorcallMethod(m, ih, b+80, int32(-2147483647), bL)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto L
	}
	bM = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		d6 = bM
		goto b7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d5 {
		goto L
	}
	d6 = d5
b7:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if J == 0 {
		aK = c
		aL = d2
		aM = bL
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	if bN == 0 {
		goto av
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if ii == 0 {
		goto av
	}
	bO = 0
	d9 = 406
	ij = m.G5
	aB = m.Env.PySlice_New(m, f, g, ij)
	a = m.M
	if aB == bO {
		au = J
		av = d9
		aw = bO
		goto n
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	F = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, J, aB)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	if F == 0 {
		au = J
		av = d9
		aw = bO
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ec {
		goto aA
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ed
	if ed != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	ee = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ee + 1
b8:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	ef = m.Env.PyObject_VectorcallMethod(m, im, b+80, int32(-2147483647), a5)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eg {
		goto M
	}
	bP = eg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		ei = bP
		goto b9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto M
	}
	ei = eh
b9:
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ej
	if ej != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if ef == 0 {
		goto ca
	}
	ek = 0
	aP = c
	aQ = e
	aR = ef
	aS = ek
	aT = f
	aU = ek
	aV = g
	aW = a5
	aX = d
	goto C
b5:
	in = m.G31
	if L == in {
		goto aB
	}
	io = m.G30
	if L == io {
		goto aB
	}
	ip = m.G5
	if L != ip {
		goto cb
	}
aB:
	iq = m.G31
	ev = base.B2i32(L == iq)
	goto aq
ax:
	if dZ == 0 {
		goto cc
	}
	ic = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	if ic != 0 {
		id = Fn8804(m, c, d)
		a = m.M
		z = id
		goto ay
	}
cc:
	ie = Fn8805(m, c, d)
	a = m.M
	z = ie
	goto ay
ca:
	aK = c
	aL = 406
	aM = a5
	goto f
cb:
	el = 0
	em = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if el <= em {
		ev = em
		goto aq
	}
	aK = c
	aL = 408
	aM = el
	goto f
N:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+52))
	e6 = *(*int32)(unsafe.Add(a, uint32(e4)+56))
	if e6 == 0 {
		goto aC
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if e7 == 0 {
		goto aC
	}
	iO = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	x = iO
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	e8 = 413
	if x != 0 {
		goto cd
	}
	h = c
	i = e
	j = 0
	k = f
	l = aq
	n = e8
	o = g
	p = s
	q = d
	goto a
b1:
	iL = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[66])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e3 {
		s = bY
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e3 + 1
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[66])))
	s = iN
	goto N
b2:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto ce
	}
	iy = m.G11
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, ey, iz)
	a = m.M
	if iA == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ez = Fn8635(m, bR)
	a = m.M
	if ez == 0 {
		goto ao
	}
	v = ez
	goto ar
as:
	if eB == 0 {
		goto cf
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	if iC != 0 {
		iD = Fn8804(m, c, d)
		a = m.M
		w = iD
		goto at
	}
cf:
	iE = Fn8805(m, c, d)
	a = m.M
	w = iE
	goto at
b3:
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eE {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eE + 1
cg:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	ar = m.Env.PyObject_VectorcallMethod(m, iG, b+80, int32(-2147483647), bS)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto O
	}
	bT = eF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		eH = bT
		goto ch
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto O
	}
	eH = eG
ch:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eJ
	if ar == eJ {
		be = c
		bf = v
		bg = a6
		bh = bS
		goto m
	}
	eK = 0
	D = Fn8806(m, ar, eK, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	if D == 0 {
		eL = 0
		Y = c
		Z = eL
		ax = v
		aa = ar
		ab = eL
		ac = a6
		ad = eK
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eO + 1
ci:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aD = m.Env.PyObject_VectorcallMethod(m, iI, b+80, int32(-2147483647), bU)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto P
	}
	bV = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		eR = bV
		goto cj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eQ {
		goto P
	}
	eR = eQ
cj:
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eT
	if aD == eT {
		be = c
		bf = v
		bg = a6
		bh = bU
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iK = m.G43
	if iJ == iK {
		goto ck
	}
	T = v
	a7 = cA
	aG = 0
	a8 = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	eY = Fn8626(m, T, a7, a8, 0)
	a = m.M
	Fn8602(m, aG)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	if eY != 0 {
		s = eY
		goto N
	}
	aK = c
	aL = 409
	aM = 0
	goto f
ck:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eU {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eU + 1
cl:
	eV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eV {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eV + 1
cm:
	bW = 2
	bX = b + 80
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		T = aE
		a7 = bX
		aG = aF
		a8 = bW
		goto Q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eX
	if eX != 0 {
		T = aE
		a7 = bX
		aG = aF
		a8 = bW
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	T = aE
	a7 = bX
	aG = aF
	a8 = bW
	goto Q
aC:
	if e5 == 0 {
		goto cn
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	if iP != 0 {
		iQ = Fn8804(m, c, d)
		a = m.M
		x = iQ
		goto aD
	}
cn:
	iR = Fn8805(m, c, d)
	a = m.M
	x = iR
	goto aD
cd:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e9 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e9 + 1
co:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	as = m.Env.PyObject_VectorcallMethod(m, iT, b+80, int32(-2147483647), bZ)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto R
	}
	b0 = fa + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		fc = b0
		goto cp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb
cp:
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fd
	if fd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if as == 0 {
		h = c
		i = e
		j = bZ
		k = f
		l = 0
		n = e8
		o = g
		p = s
		q = d
		goto a
	}
	E = Fn8806(m, as, b+120, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if E == 0 {
		au = as
		av = 413
		aw = s
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fe {
		goto aH
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ff
	if ff != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aH:
	fg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fg {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fg + 1
cq:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	U = m.Env.PyObject_VectorcallMethod(m, iV, b+80, int32(-2147483647), b1)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto S
	}
	b2 = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		fj = b2
		goto cr
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fi {
		goto S
	}
	fj = fi
cr:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	a9 = 413
	if U == 0 {
		h = c
		i = e
		j = 0
		k = f
		l = b1
		n = a9
		o = g
		p = s
		q = d
		goto a
	}
	aH = 0
	K = Fn8762(m, s, U, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if K == aH {
		goto cs
	}
	if 1073741823 < ba {
		goto aI
	}
	fl = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fl
	if fl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	fm = 414
	G = Fn8807(m, c, e)
	a = m.M
	if G == b3 {
		h = c
		i = e
		j = b3
		k = f
		l = K
		n = fm
		o = g
		p = s
		q = d
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fn {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fn + 1
ct:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	at = m.Env.PyObject_VectorcallMethod(m, iX, b+80, int32(-2147483647), b4)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fo {
		goto T
	}
	b5 = fo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		fq = b5
		goto cu
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fp {
		goto T
	}
	fq = fp
cu:
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	if fr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	if at == 0 {
		h = c
		i = e
		j = b4
		k = f
		l = K
		n = fm
		o = g
		p = s
		q = d
		goto a
	}
	fs = 0
	H = Fn8806(m, at, fs, b+116)
	a = m.M
	if H != 0 {
		goto cv
	}
	Y = c
	Z = 0
	ax = at
	aa = fs
	ab = K
	ac = 414
	ad = s
	goto l
cs:
	if ba <= 1073741823 {
		goto cw
	}
	h = c
	i = e
	j = aH
	k = f
	l = 0
	n = a9
	o = g
	p = s
	q = d
	goto a
cv:
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto aJ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fu
	if fu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	fv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fv {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fv + 1
cx:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aI = m.Env.PyObject_VectorcallMethod(m, iZ, b+80, int32(-2147483647), b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	fw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fw {
		goto U
	}
	b7 = fw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b7
	if b7 != 0 {
		fy = b7
		goto cy
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fx {
		goto U
	}
	fy = fx
cy:
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fz
	if fz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if aI == 0 {
		h = c
		i = e
		j = b6
		k = f
		l = K
		n = 414
		o = g
		p = s
		q = d
		goto a
	}
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[58])))
	fA = 0
	V = Fn8786(m, d, i1, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	bb = 415
	if V == fA {
		W = c
		X = bb
		goto b
	}
	y = Fn8806(m, c, b+112, b+124)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if y == 0 {
		goto bZ
	}
	if 1073741823 < bc {
		goto aK
	}
	fB = bc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fB
	if fB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aL
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fE {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fE + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	fF = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	bd = m.Env.PyObject_VectorcallMethod(m, i3, b+80, int32(-2147483645), int32(0))
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fG {
		goto aM
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fH
	if fH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if bd == 0 {
		W = y
		X = 417
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fI {
		goto aN
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fJ
	if fJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aN:
	i4 = Fn8808(m, y, aI)
	a = m.M
	if i4 == -1 {
		W = y
		X = 418
		goto b
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[66])))
	fK = m.Env.PyUnicode_Join(m, i6, y)
	a = m.M
	if fK != 0 {
		aP = y
		aQ = e
		aR = fK
		aS = aI
		aT = f
		aU = K
		aV = g
		aW = s
		aX = d
		goto C
	}
	W = y
	X = 419
	goto b
cw:
	fL = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fL
	if fL != 0 {
		h = c
		i = e
		j = aH
		k = f
		l = 0
		n = a9
		o = g
		p = s
		q = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	h = c
	i = e
	j = aH
	k = f
	l = 0
	n = a9
	o = g
	p = s
	q = d
	goto a
b0:
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fN
	if fN != 0 {
		h = c
		i = e
		j = 0
		k = f
		l = aq
		n = av
		o = g
		p = aw
		q = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	h = c
	i = e
	j = 0
	k = f
	l = aq
	n = av
	o = g
	p = aw
	q = d
	goto a
ba:
	Fn8782(m, P, B, N, A)
	a = m.M
	aO = 0
	h = aO
	i = bi
	j = aO
	k = bj
	l = aO
	n = cc
	o = aO
	p = aO
	q = bk
	goto a
}
func Fn9352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, gB, b, c, gC, gD, ch, bw, gE, gF, gG, gH, ci, bx, gI, cj int32
	var gJ, gK, gL, gM, ck, cl, gN, cm, by, gO, cn, gP, gQ, S, co, cp int32
	var cq, gR, cr, cs, gS, ae, ct, bz, gT, gU, bA, cu, cv, cw, cx, gV int32
	var bB, gW, ax, cy, cz, gX, gY, gZ, cA, w, g0, cB, g1, cC, g2, g3 int32
	var h, aT, aU, cD, cE, g4, cF, bC, g5, cG, g6, g7, L, cH, aV, cI int32
	var bD, cJ, g8, cK, g9, ha, bE, bF, cL, cM, cN, cO, T, af, cP, cQ int32
	var hb, ay, cR, hc, cS, cT, cU, cV, bG, cW, cX, bH, cY, cZ, c0, c1 int32
	var ag, bI, c2, c3, c4, c5, c6, bJ, hd, he, az, c7, c8, c9, hf, hg int32
	var N, hh, da, hi, db, hj, hk, s, dc, dd, hl, hm, aW, bK, de, df int32
	var dg, dh, aA, di, bL, dj, hn, aB, dk, dl, dm, ho, hp, ah, hq, hr int32
	var x, hs, ht, aX, bM, dn, do, dp, dq, aC, dr, bN, ds, dt, ai, du int32
	var dv, dw, dx, dy, dz, dA, hu, hv, hw, hx, hy, hz, hA, bO, hB, aj int32
	var dB, dC, dD, dE, bP, bQ, aY, dF, ak, bR, dG, dH, hC, bS, U, hD int32
	var dI, bT, dJ, bU, dK, hE, aZ, a0, a1, hF, dL, bV, dM, dN, hG, hH int32
	var hI, a2, dO, dP, hJ, hK, hL, dQ, dR, dS, dT, al, aD, am, an, ao int32
	var dU, hM, hN, hO, aE, aF, dV, dW, dX, dY, dZ, d0, d1, hP, d2, hQ int32
	var hR, hS, hT, hU, d3, hV, hW, hX, hY, hZ, h0, h1, d4, a3, bW, bX int32
	var bY, d5, t, aG, ap, O, P, h2, h3, h4, h5, h6, bZ, d6, d7, h7 int32
	var h8, h9, ia, b0, aq, y, z, d8, a4, d9, ea, eb, ec, ed, ee, ef int32
	var a5, eg, eh, ei, a6, ej, ek, el, a7, em, en, eo, a8, ep, eq, er int32
	var es, et, eu, ev, ib, ew, ic, id, ex, ey, aH, aI, aJ, aK, ez, eA int32
	var eB, eC, eD, eE, eF, eG, d, ie, eH, ig, eI, ih, ii, ij, eJ, ik int32
	var il, im, in, V, eK, eL, eM, eN, eO, b1, io, ip, iq, ir, a9, eP int32
	var eQ, b2, b3, eR, W, eS, b4, is, it, aL, eT, eU, eV, eW, ba, eX int32
	var eY, bb, eZ, e0, bc, e1, e2, bd, e3, e4, e5, be, e6, e7, e8, bf int32
	var e9, fa, u, fb, iu, bg, X, Q, iv, fc, iw, ix, iy, iz, iA, b5 int32
	var fd, b6, fe, iB, ff, b7, fg, iC, iD, b8, bh, iE, b9, iF, aM, fh int32
	var fi, iG, iH, iI, fj, A, iJ, fk, iK, fl, iL, iM, i, bi, fm, fn int32
	var fo, Y, ca, iN, fp, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, aN, R, fq, i0, i1, i2, fr, ar, fs, ft, i3, i4, cb, cc, fu int32
	var fv, fw, fx, as, Z, fy, fz, i5, i6, fA, i7, aa, fB, bj, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, bk, fK, fL, i8, fM, cd, i9, fN, ja, jb int32
	var e, fO, ce, fP, jc, jd, ab, fQ, je, jf, bl, fR, fS, fT, fU, fV int32
	var fW, cf, fX, fY, jg, jh, ji, jj, jk, jl, fZ, f0, jm, aO, aP, bm int32
	var bn, bo, f1, B, v, C, f, D, E, F, G, f2, bp, jn, bq, br int32
	var f3, f4, f5, f6, aQ, f7, f8, aR, aS, f9, ga, gb, gc, gd, ge, j int32
	var k, l, g, n, o, p, q, r, bs, gf, gg, gh, gi, gj, gk, gl int32
	var gm, ac, at, H, I, au, J, bt, gn, gp, bu, gq, gr, gs, gt, gu int32
	var gv, jo, gw, ad, av, aw, jp, gx, gy int32
	var gz, cg, bv, gA int64
	K = 0
	gB = m.G0
	b = gB - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gC {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	default:
		gx = b
		gy = K
	}
aZ:
	m.G0 = gx + 64
	return gy
h:
	jp = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	gx = aw
	gy = jp
	goto aZ
d:
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = -1
	Fn8975(m, ad)
	a = m.M
	aw = av
	goto h
e:
	bt = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if bt == 0 {
		goto q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gn {
		goto q
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gp
	if gp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if bu == 0 {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gq {
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gr
	if gr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
r:
	if I == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if J == 0 {
		goto t
	}
	gu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	jo = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if jo == 0 {
		ad = ac
		av = H
		goto d
	}
	gw = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, gw+33834, au, gw+967)
	a = m.M
	ad = ac
	av = H
	goto d
b:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if bs == 0 {
		goto u
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gf {
		goto u
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gg
	if gg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gh {
		goto v
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gi
	if gi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	gj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gj {
		goto w
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gk
	if gk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if r == 0 {
		ac = j
		at = k
		H = g
		I = n
		au = o
		J = q
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gl {
		ac = j
		at = k
		H = g
		I = n
		au = o
		J = q
		goto e
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gm
	if gm != 0 {
		ac = j
		at = k
		H = g
		I = n
		au = o
		J = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ac = j
	at = k
	H = g
	I = n
	au = o
	J = q
	goto e
U:
	ge = 0
	j = l0
	k = l1
	l = ge
	g = b
	n = ga
	o = gb
	p = ge
	q = gc
	r = gd
	goto b
i:
	f9 = 0
	ga = aR
	gb = aS
	gc = f9
	gd = f9
	goto U
V:
	aR = 0
	aS = 611
	goto i
f:
	f2 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(f2)))
	jn = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f2))) = jn
	bq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	br = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bp == 0 {
		goto x
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f3 {
		goto x
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f4
	if f4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
x:
	if br == 0 {
		goto y
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f5 {
		goto y
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f6
	if f6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
y:
	aQ = 0
	if bq == aQ {
		j = B
		k = v
		l = C
		g = f
		n = D
		o = E
		p = F
		q = G
		r = aQ
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f7 {
		j = B
		k = v
		l = C
		g = f
		n = D
		o = E
		p = F
		q = G
		r = aQ
		goto b
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f8
	if f8 != 0 {
		j = B
		k = v
		l = C
		g = f
		n = D
		o = E
		p = F
		q = G
		r = aQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	j = B
	k = v
	l = C
	g = f
	n = D
	o = E
	p = F
	q = G
	r = aQ
	goto b
m:
	f1 = 0
	B = l0
	v = l1
	C = f1
	f = b
	D = bm
	E = bn
	F = f1
	G = bo
	goto f
j:
	bm = 0
	bn = aO
	bo = aP
	goto m
W:
	bm = 0
	bn = 617
	bo = u
	goto m
k:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < f0 {
		ad = l0
		av = b
		goto d
	}
	jm = m.G5
	*(*int32)(unsafe.Add(a, uint32(jm))) = f0 + 1
	ad = l0
	av = b
	goto d
a:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bd == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e3 {
		goto z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e4
	if e4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be == e5 {
		goto A
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto A
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
A:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bf == e8 {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iu = m.G77
	bg = 614
	if fb == u {
		aO = bg
		aP = u
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(iu)))
	if X == Q {
		goto C
	}
	iv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(iv)+84))
	if fc&67108864 == 0 {
		goto a0
	}
	iw = Fn8965(m, X, Q)
	a = m.M
	b8 = iw
X:
	if b8 == 0 {
		aO = bg
		aP = u
		goto j
	}
C:
	bh = m.G1
	Fn8947(m, bh+33800, 614, bh+967)
	a = m.M
	Fn8948(m, l1, b+48, b+52, b+56)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[69])))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[70])))
	iF = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iE, b9, iF)
	a = m.M
	if aM == 0 {
		goto a1
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fh {
		A = aM
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh + 1
	A = aM
Y:
	iJ = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[71])))
	iK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fl == 0 {
		goto a2
	}
	iL = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, A, fk)
	a = m.M
	i = iL
a3:
	bi = 617
	if i != 0 {
		goto a4
	}
	fm = 0
	B = l0
	v = l1
	C = A
	f = b
	D = fm
	E = bi
	F = fm
	G = u
	goto f
l:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	eS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eS + 1
a5:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	aL = m.Env.PyObject_VectorcallMethod(m, it, b, int32(-2147483647), b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	eT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eT {
		goto Z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eU
	if eU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if aL != 0 {
		goto a6
	}
	bm = b4
	bn = 622
	bo = 0
	goto m
aa:
	if 1073741823 < b3 {
		goto l
	}
	eR = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eR
	if eR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto l
c:
	if d == 0 {
		goto l
	}
	ie = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[73])))
	ig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ig)+64))
	if eI != 0 {
		goto a7
	}
	ih = m.Env.PyObject_Call(m, d, eH, int32(0))
	a = m.M
	V = ih
ab:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto ac
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if V == 0 {
		goto a
	}
	eM = Fn9287(m, l0, V, b+60)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto ad
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	if eM == 1 {
		goto a8
	}
	if eM != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b1
	b3 = io
	goto aa
ae:
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	d = eF
	goto c
af:
	if aK == 0 {
		goto D
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ez {
		goto D
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eA
	if eA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	if aH == 0 {
		goto E
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eB {
		goto E
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eC
	if eC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	if aJ == 0 {
		d = aI
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		d = aI
		goto c
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		d = aI
		goto c
	}
	eF = aI
	eG = aJ
	goto ae
aY:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gA
	ib = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ew
	ic = *(*int32)(unsafe.Add(a, uint32(c)+32))
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ic
	if l2 == ew {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ex {
		goto l
	}
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ey
	b2 = l2
	b3 = ey
	goto aa
a9:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 == 0 {
		goto F
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eg {
		goto F
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eh
	if eh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 == ei {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ej {
		goto G
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ek
	if ek != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a7 == el {
		goto H
	}
	em = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < em {
		goto H
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = en
	if en != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
H:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aG
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	if a8 == ep {
		goto I
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eq {
		goto I
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = er
	if er != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
I:
	if P == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if O == 0 {
		d = ap
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eu {
		d = ap
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ev
	if ev != 0 {
		d = ap
		goto c
	}
	eF = ap
	eG = O
	goto ae
ag:
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	goto a
g:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aq
	if a4 == 0 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
K:
	if z == 0 {
		goto L
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto L
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if y == 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto a
	}
	ef = y
	goto ag
M:
	h2 = m.G31
	if t == h2 {
		goto ah
	}
	h3 = m.G30
	if t == h3 {
		goto ah
	}
	h4 = m.G5
	if t != h4 {
		goto ba
	}
ah:
	h5 = m.G31
	bZ = base.B2i32(t == h5)
bb:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto ai
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d7
	if d7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	if bZ < 0 {
		aq = aG
		y = O
		z = P
		goto g
	}
	if bZ != 0 {
		goto a9
	}
	h7 = m.Env.PyThreadState_Get(m)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8992(m, h7, h8, h9, ia)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	aq = aG
	y = O
	z = P
	goto g
aX:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	hY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h0
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	bW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	bX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	bY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bv
	if l2 == a3 {
		aq = bX
		y = bY
		z = bW
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d5 {
		t = l2
		aG = bX
		ap = d4
		O = bY
		P = bW
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d5 + 1
	t = l2
	aG = bX
	ap = d4
	O = bY
	P = bW
	goto M
aj:
	ao = 0
	Fn8899(m, ao)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	Fn8899(m, ao)
	a = m.M
	dU = m.G1
	Fn8947(m, dU+33800, 615, dU+967)
	a = m.M
	Fn8948(m, l1, b+56, b+52, b+48)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b))) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hO
	aE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aE == ao {
		aq = al
		y = am
		z = an
		goto g
	}
	aF = Fn8998(m, aD, aE, 0)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dV {
		goto ak
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dW
	if dW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	if aF == 0 {
		aq = al
		y = am
		z = an
		goto g
	}
	dZ = Fn9287(m, l0, aF, b+60)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d0 {
		goto am
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d1
	if d1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
am:
	if dZ == 1 {
		goto bc
	}
	if dZ != 0 {
		aq = al
		y = am
		z = an
		goto g
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d2
	t = hP
	aG = al
	ap = d2
	O = am
	P = an
	goto M
aW:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cg
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cg
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hK
	if l2 != 0 {
		aH = dT
		aI = dR
		aJ = dS
		aK = dQ
		goto af
	}
	al = dT
	aD = dR
	am = dS
	an = dQ
	goto aj
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bS = hC
bd:
	U = *(*int32)(unsafe.Add(a, uint32(bS)))
	if U == 0 {
		goto be
	}
	hD = m.G5
	if U != hD {
		goto bf
	}
be:
	dI = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if dI != 0 {
		bS = dI
		goto bd
	}
	bT = 0
	aZ = bT
	a0 = bT
	a1 = bT
bg:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = Fn9287(m, l0, hF, b+60)
	a = m.M
	if dL == 1 {
		goto bh
	}
	if dL != 0 {
		al = aZ
		aD = ak
		am = a0
		an = a1
		goto aj
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aH = aZ
	aI = ak
	aJ = a0
	aK = a1
	goto af
ap:
	if 1073741823 < bQ {
		ak = aY
		goto n
	}
	dF = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dF
	if dF != 0 {
		ak = aY
		goto n
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	ak = aY
	goto n
bi:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dD {
		ak = bO
		goto n
	}
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dE
	bP = l2
	bQ = dE
	aY = bO
	goto ap
o:
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC == 0 {
		ef = aj
		goto ag
	}
	goto a
aV:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = gz
	bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hB
	if l2 != 0 {
		goto bi
	}
	aj = bO
	goto o
aU:
	gD = m.G5
	if l2 == gD {
		goto bj
	}
	ch = 600
	bw = 0
	if l2 == bw {
		aR = bw
		aS = ch
		goto i
	}
	gE = m.G1
	gF = m.G10
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	m.Env.PyErr_SetString(m, gG, gE+78268)
	a = m.M
	aR = bw
	aS = ch
	goto i
bj:
	gH = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[74])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if cj == 0 {
		goto bk
	}
	gJ = m.G31
	gK = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, bx, ci, gJ)
	a = m.M
	ck = gK
bl:
	cl = 0
	if cl <= ck {
		goto bm
	}
	aR = cl
	aS = 607
	goto i
bk:
	gL = m.G31
	gM = m.Env.PyObject_SetAttr(m, bx, ci, gL)
	a = m.M
	ck = gM
	goto bl
bm:
	gN = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[75])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(by)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cn == 0 {
		goto bn
	}
	gP = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, by, cm)
	a = m.M
	S = gP
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	if S != 0 {
		goto bp
	}
	co = 0
	ac = l0
	at = l1
	H = b
	I = co
	au = 608
	J = co
	goto e
bn:
	gQ = m.Env.PyObject_GetAttr(m, by, cm)
	a = m.M
	S = gQ
	goto bo
bp:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto aq
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	gR = m.G5
	if S != gR {
		goto bq
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < cs {
		ad = l0
		av = b
		goto d
	}
	gS = m.G5
	*(*int32)(unsafe.Add(a, uint32(gS))) = cs + 1
	ad = l0
	av = b
	goto d
bq:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct + 1
br:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	bA = m.Env.PyObject_VectorcallMethod(m, gU, b, int32(-2147483647), bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto ar
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	if bA == 0 {
		aR = bz
		aS = 610
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[69])))
	bB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[77])))
	gW = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bB, gW)
	a = m.M
	if ax == cw {
		goto bs
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cy {
		w = ax
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cy + 1
	w = ax
as:
	g0 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[78])))
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cC == 0 {
		goto bt
	}
	g2 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, w, cB)
	a = m.M
	h = g2
bu:
	aT = 611
	if h != 0 {
		goto bv
	}
	aU = 0
	j = l0
	k = l1
	l = aU
	g = b
	n = aU
	o = aT
	p = w
	q = aU
	r = aU
	goto b
bs:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bw
	}
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cz, gY)
	a = m.M
	if gZ == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cA = Fn8967(m, bB)
	a = m.M
	if cA == 0 {
		goto V
	}
	w = cA
	goto as
bt:
	g3 = m.Env.PyObject_GetAttr(m, w, cB)
	a = m.M
	h = g3
	goto bu
bv:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto at
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	g4 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[79])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cG == 0 {
		goto bx
	}
	g6 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, bC, cF)
	a = m.M
	L = g6
by:
	cH = 0
	if L != 0 {
		goto bz
	}
	ga = cH
	gb = aT
	gc = 0
	gd = h
	goto U
bx:
	g7 = m.Env.PyObject_GetAttr(m, bC, cF)
	a = m.M
	L = g7
	goto by
bz:
	aV = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	if aV == 0 {
		cI = 0
		j = l0
		k = l1
		l = cI
		g = b
		n = cH
		o = aT
		p = L
		q = cI
		r = h
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cJ {
		cK = bD
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cJ + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = g8
bA:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = cK
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ha = m.G43
	if g9 == ha {
		goto bB
	}
	T = 0
	af = h
	cP = b + 4
	cQ = -2147483648
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	hb = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	if ay == 0 {
		c2 = T
		c3 = L
		c4 = af
		goto bD
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cR + 1
bE:
	hc = m.Env.PyObject_Vectorcall(m, af, cP, cQ, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hc
	if T == 0 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto au
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cW {
		goto av
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = cX
	if cX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cY {
		goto aw
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = cZ
	if cZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto ax
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c1
	if c1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ag != 0 {
		goto bF
	}
	bI = 0
	c2 = bI
	c3 = bI
	c4 = bI
bD:
	c5 = 0
	j = l0
	k = l1
	l = c2
	g = b
	n = c5
	o = aT
	p = c3
	q = c5
	r = c4
	goto b
bB:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cL {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cL + 1
bG:
	cM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cM + 1
bH:
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto ay
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	T = bF
	af = bE
	cP = b
	cQ = 1
	goto bC
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6 + 1
bI:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[81])))
	az = m.Env.PyObject_VectorcallMethod(m, he, b, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	Fn8899(m, ag)
	a = m.M
	if az == 0 {
		ac = l0
		at = l1
		H = b
		I = bJ
		au = 612
		J = 0
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c7 {
		goto az
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c8
	if c8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c9
	Fn8945(m, l1, b+44, b+40, b+36)
	a = m.M
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[82])))
	N = Fn8951(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	if N == c9 {
		goto a
	}
	hh = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[83])))
	hi = *(*int32)(unsafe.Add(a, uint32(N)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if db == 0 {
		goto bJ
	}
	hj = m.T0[db].(func(*base.Module, int32, int32) int32)(m, N, da)
	a = m.M
	s = hj
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s == 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dc {
		goto aA
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dd
	if dd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hm = m.G43
	if hl == hm {
		goto bL
	}
	aA = s
	di = b + 4
	bL = 0
	dj = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	hn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hn
	aB = Fn8957(m, aA, di, dj, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn8899(m, bL)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto aB
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	if aB == dm {
		goto a
	}
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[84])))
	ah = Fn9353(m, aB, hp)
	a = m.M
	if ah == 0 {
		goto a
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[85])))
	x = Fn9353(m, aB, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	if x == 0 {
		aj = ah
		goto o
	}
	hs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ht = m.G43
	if hs == ht {
		goto bN
	}
	aC = x
	dr = b + 4
	bN = 0
	ds = -2147483648
bO:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	ai = Fn8957(m, aC, dr, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	Fn8899(m, bN)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < du {
		goto aC
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dv
	if dv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aC:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	if ai == dw {
		aj = ah
		goto o
	}
	dx = Fn9287(m, l0, ai, b+60)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dy {
		goto aD
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz
	if dz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if dx == 1 {
		goto bP
	}
	if dx != 0 {
		aj = ah
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(dA)))
	bP = dA
	bQ = hu
	aY = ah
	goto ap
bJ:
	hk = m.Env.PyObject_GetAttr(m, N, da)
	a = m.M
	s = hk
	goto bK
bL:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < de {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = de + 1
bQ:
	df = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < df {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = df + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto aE
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	aA = aW
	di = b
	bL = bK
	dj = 2
	goto bM
bN:
	aX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dn {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dn + 1
bS:
	do = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < do {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = do + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dp {
		goto aF
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dq
	if dq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	aC = aX
	dr = b
	bN = bM
	ds = 1
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	hv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ah
	hx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hx
	Fn8985(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aw = b
	goto h
bf:
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dJ + 1
bU:
	bU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dK + 1
bV:
	hE = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	aZ = U
	a0 = hE
	a1 = bU
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	hG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hI
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a2 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aw = b
	goto h
bc:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hU
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d3
	hV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aw = b
	goto h
ba:
	h6 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bZ = h6
	goto bb
a7:
	ii = m.G1
	ij = m.Env.Py_EnterRecursiveCall(m, ii+19374)
	a = m.M
	if ij != 0 {
		goto aG
	}
	eJ = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, d, eH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eJ != 0 {
		V = eJ
		goto ab
	}
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik != 0 {
		goto aG
	}
	il = m.G1
	im = m.G12
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	m.Env.PyErr_SetString(m, in, il+55649)
	a = m.M
aG:
	V = 0
	goto ab
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ir
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eP {
		goto P
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ
	if eQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aw = b
	goto h
a6:
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto aH
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aH:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba == 0 {
		goto Q
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eX {
		goto Q
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eY
	if eY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb == 0 {
		goto R
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
R:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bc == 0 {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e1 {
		goto k
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e2
	if e2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto k
a0:
	ix = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+84))
	if -1 < iy {
		goto p
	}
	if -1 < fc {
		goto p
	}
	iz = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if iz&1073741824 == 0 {
		goto p
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if iA&64 == 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+172))
	if b5 == 0 {
		goto bW
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if fd < 1 {
		aO = bg
		aP = u
		goto j
	}
	b6 = b5 + 16
	fe = fd
bX:
	iB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iB == Q {
		goto C
	}
	ff = fe + -1
	if ff == 0 {
		aO = bg
		aP = u
		goto j
	}
	b6 = b6 + 4
	fe = ff
	goto bX
p:
	iD = m.Env.PyErr_GivenExceptionMatches(m, X, Q)
	a = m.M
	b8 = iD
	goto X
bW:
	b7 = X
bY:
	if b7 == 0 {
		goto bZ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if fg != Q {
		b7 = fg
		goto bY
	}
	goto C
bZ:
	iC = m.G14
	b8 = base.B2i32(Q == iC)
	goto X
a1:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto b0
	}
	iG = m.G11
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, fi, iH)
	a = m.M
	if iI == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	fj = Fn8967(m, b9)
	a = m.M
	if fj == 0 {
		goto W
	}
	A = fj
	goto Y
a2:
	iM = m.Env.PyObject_GetAttr(m, A, fk)
	a = m.M
	i = iM
	goto a3
a4:
	fn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iN = m.G17
	if ca != iN {
		goto b1
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fp {
		R = Y
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fp + 1
	iO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = iO
S:
	if aN != 0 {
		R = aN
		goto aJ
	}
	bm = i
	bn = 618
	bo = u
	goto m
aJ:
	fq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ar = Fn9300(m, b+24, 3, i2+67, fr<<25>>31+int32(uint32(fr)>>2)&7)
	a = m.M
	if ar != 0 {
		goto b2
	}
	B = l0
	v = l1
	C = R
	f = b
	D = i
	E = bi
	F = 0
	G = u
	goto f
b1:
	iP = m.G36
	if ca == iP {
		iQ = m.G36
		iR = *(*int32)(unsafe.Add(a, uint32(iQ)+44))
		iS = m.T0[iR].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		aN = iS
		goto S
	}
	iT = m.G35
	if ca == iT {
		iU = m.G35
		iV = *(*int32)(unsafe.Add(a, uint32(iU)+44))
		iW = m.T0[iV].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		aN = iW
		goto S
	}
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[88])))
	iZ = m.Env.PyObject_Format(m, Y, iY)
	a = m.M
	aN = iZ
	goto S
b2:
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto aK
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	i3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i4 = m.G43
	if i3 == i4 {
		goto b3
	}
	as = i
	Z = 0
	fy = b | 4
	fz = -2147483646
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	i5 = m.G16
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i6
	fA = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i7
	aa = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[90])))
	if aa != 0 {
		goto b5
	}
	B = l0
	v = l1
	C = 0
	f = b
	D = as
	E = bi
	F = Z
	G = ar
	goto f
b3:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fu {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fu + 1
b6:
	fv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fv {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fv + 1
b7:
	fw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fw {
		goto aL
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fx
	if fx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aL:
	as = cb
	Z = cc
	fy = b
	fz = 3
	goto b4
b5:
	fB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fB {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fB + 1
b8:
	bj = m.Env.PyObject_Vectorcall(m, as, fy, fz, aa)
	a = m.M
	if Z == 0 {
		goto T
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fC {
		goto T
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fD
	if fD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto aM
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto aN
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	fI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fI {
		goto aO
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fJ
	if fJ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	if bj == 0 {
		bk = 0
		B = l0
		v = l1
		C = bk
		f = b
		D = bk
		E = bi
		F = bk
		G = bk
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fK {
		goto aP
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fL
	if fL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aP:
	i8 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[75])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if fN == 0 {
		goto b9
	}
	ja = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, cd, fM)
	a = m.M
	e = ja
ca:
	fO = 620
	ce = 0
	if e == ce {
		aO = fO
		aP = ce
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fP {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fP + 1
cb:
	jc = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jc
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	jd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[91])))
	if ab == 0 {
		cf = e
		goto cc
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fQ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fQ + 1
cd:
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[92])))
	bl = m.Env.PyObject_VectorcallMethod(m, jf, b, int32(-2147483647), ab)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fR {
		goto aQ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fS
	if fS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aQ:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fT {
		goto aR
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU
	if fU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	fV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fV {
		goto aS
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fW
	if fW != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aS:
	if bl != 0 {
		goto ce
	}
	cf = 0
cc:
	B = l0
	v = l1
	C = cf
	f = b
	D = cf
	E = fO
	F = 0
	G = ce
	goto f
b9:
	jb = m.Env.PyObject_GetAttr(m, cd, fM)
	a = m.M
	e = jb
	goto ca
ce:
	fX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8899(m, jg)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8899(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8899(m, ji)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8949(m, l1, jj, jk, jl)
	a = m.M
	goto k
}
func Fn10624(m *base.Module, l0 int32) int32 {
	a := m.M
	var fx, e, fy, bI, fz, fA, fB, bJ, bK, aM, a4, bL, bM, bN, bO, bP int32
	var bQ, a5, fC, fD, fE, fF, a6, bR, a7, bS, fG, bT, a8, fH, bU, fI int32
	var bV, bW, bX, bY, bZ, b0, b1, a9, u, am, b2, b3, ba, fJ, fK, Y int32
	var aN, L, fL, fM, b4, b5, fN, b6, b7, bb, an, fO, fP, bc, aO, bd int32
	var be, aP, aQ, bf, bg, aR, bh, fQ, fR, b8, b9, aS, fS, aT, ca, cb int32
	var fT, cc, cd, bi, aU, ce, fU, cf, cg, bj, bk, ch, ci, cj, ck, cl int32
	var bl, cm, fV, fW, fX, cn, aV, fY, co, cp, fZ, cq, f0, cr, ao, cs int32
	var ct, cu, cv, f1, f2, bm, f3, f4, f5, cw, cx, cy, cz, cA, cB, cC int32
	var f6, f7, f8, f9, ga, bn, gb, gc, gd, ge, bo, gf, gg, cD, gh, gi int32
	var z, bp, gj, gk, gl, gm, w, bq, gn, gp, gq, gr, gs, gt, aW, Z int32
	var cE, cF, gu, gv, gw, cG, cH, ap, gx, gy, aa, cI, gz, gA, gB, cJ int32
	var cK, aq, gC, gD, ab, cL, gE, gF, gG, cM, cN, ar, gH, gI, ac, cO int32
	var gJ, gK, gL, cP, cQ, as, gM, gN, ad, cR, gO, gP, gQ, cS, cT, ae int32
	var gR, gS, af, cU, gT, gU, gV, cV, cW, br, gW, gX, cX, gY, N, cY int32
	var gZ, cZ, ag, c0, g0, g1, g2, c1, c2, c3, c4, bs, g3, g4, c5, g5 int32
	var O, c6, g6, c7, ah, c8, g7, g8, g9, c9, da, db, dc, bt, ha, hb int32
	var dd, hc, P, de, hd, df, ai, dg, he, hf, hg, dh, di, dj, dk, bu int32
	var hh, hi, dl, hj, Q, dm, hk, dn, aj, do, hl, hm, hn, dp, dq, dr int32
	var ds, bv, ho, hp, dt, hq, R, du, hr, dv, ak, dw, hs, ht, hu, dx int32
	var dy, dz, dA, hv, hw, D, hx, dB, hy, dC, hz, hA, S, dD, dE, o int32
	var dF, dG, dH, dI, aX, p, dJ, dK, v, dL, dM, hB, dN, i, hC, hD int32
	var dO, dP, hE, hF, dQ, dR, dS, hG, hH, dT, hI, hJ, dU, dV, dW, hK int32
	var hL, dX, hM, hN, dY, dZ, d0, hO, hP, d1, hQ, hR, T, hS, d2, hT int32
	var hU, hV, d3, d4, d5, d6, d7, d8, d9, ea, eb, aY, hW, ec, hX, hY int32
	var b, x, ed, bw, hZ, h0, h1, h2, ee, h3, h4, h5, h6, at, h7, h8 int32
	var h9, ia, A, ib, au, ic, id, ie, ef, ig, ih, eg, eh, ei, bx, ej int32
	var av, ii, ij, ik, il, E, im, in, io, ip, ek, iq, ir, el, em, en int32
	var by, eo, aw, is, it, iu, iv, F, iw, ix, iy, iz, ep, iA, iB, eq int32
	var er, es, bz, et, ax, iC, iD, iE, iF, G, iG, iH, iI, iJ, eu, iK int32
	var iL, ev, ew, ex, bA, ey, ay, iM, iN, iO, iP, H, iQ, iR, iS, iT int32
	var ez, iU, iV, eA, eB, eC, bB, B, iW, iX, iY, iZ, az, eD, i0, i1 int32
	var i2, i3, C, i4, aA, i5, i6, i7, eE, i8, i9, eF, eG, eH, eI, eJ int32
	var aB, ja, jb, jc, jd, I, je, jf, jg, jh, eK, ji, jj, eL, eM, eN int32
	var eO, eP, aC, jk, jl, jm, jn, J, jo, jp, jq, jr, eQ, js, jt, eR int32
	var eS, eT, eU, eV, ju, jv, jw, U, jx, eW, eX, jy, jz, jA, eY, eZ int32
	var e0, e1, y, e2, bC, jB, jC, jD, jE, e3, jF, jG, jH, jI, bD, aD int32
	var jJ, jK, jL, jM, K, jN, aE, e4, e5, jO, jP, jQ, e6, e7, e8, aF int32
	var jR, jS, jT, jU, V, jV, e9, jW, jX, jY, fa, fb, al, fc, fd, jZ int32
	var j0, j1, fe, ff, aG, aH, fg, q, r, s, t, aZ, aI, a0, a1, a2 int32
	var fh, fi, j, k, l, n, fj, fk, aJ, aK, aL, f, g, h, fl, fm int32
	var W, X, fn, fo, fp, j2, j3, j4, bE, bF, fq, fr, c, d, j5, fs int32
	var j6, j7, bG, ft, a3, j8, fu, fv, j9, ka, kb, kc, kd, ke, fw, bH int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = fG, hS, ib, im, iw, iG, iQ, i4, je, jo, jx, jN, jV
	fx = m.G0
	e = fx - 256
	m.G0 = e
	fy = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[93])))
	if bI == 0 {
		goto ae
	}
	if bI != l0 {
		goto af
	}
	bH = 0
n:
	m.G0 = e + 256
	return bH
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ + 1
ag:
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[93]))) = l0
	aM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[94]))) = aM
	a4 = 0
	if aM != 0 {
		goto ah
	}
	c = a4
	d = 1
a:
	j5 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[93])))
	if fs == 0 {
		goto ai
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[94])))
	if c^1|base.B2i32(j7 == 0) != 0 {
		a3 = fs
		goto aj
	}
	bG = m.G1
	Fn10638(m, bG+23850, d, bG+1175)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[93])))
	if ft == 0 {
		goto f
	}
	a3 = ft
aj:
	j8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[93]))) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fu {
		goto f
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fv
	if fv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
f:
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[93])))
	if ke != 0 {
		goto ak
	}
	fw = -1
al:
	bH = fw
	goto n
af:
	fz = m.G1
	fA = m.G6
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+118615)
	a = m.M
	bH = -1
	goto n
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bL + 1
am:
	bM = m.G1
	bN = m.Env.PyImport_AddModuleRef(m, bM+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[95]))) = bN
	if bN == 0 {
		c = a4
		d = 1
		goto a
	}
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[96]))) = bP
	if bP == 0 {
		c = a4
		d = 1
		goto a
	}
	bQ = 0
	a5 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[93])))
	fD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[95])))
	fE = m.Env.PyObject_SetAttrString(m, fC, a5+104650, fD)
	a = m.M
	if !(bQ <= fE) {
		c = bQ
		d = 1
		goto a
	}
	fF = m.G7
	a6 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if a6&-65536 == 51314688 {
		goto an
	}
	bR = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(a6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(a6)>>(uint(bR)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a7 + 23855
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a7 + 61061
	bS = e + 48
	fG = m.Env.PyOS_snprintf(m, bS, int32(200), a7+91543, e+bR)
	a = m.M
	bT = 1
	a8 = 0
	fH = m.Env.PyErr_WarnEx(m, a8, bS, bT)
	a = m.M
	if fH < a8 {
		c = a8
		d = bT
		goto a
	}
an:
	bU = 0
	fI = m.G1
	bV = m.Env.PyTuple_New(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[97]))) = bV
	if bV == 0 {
		c = bU
		d = 1
		goto a
	}
	bW = 0
	bX = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, bX+123923, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[98]))) = bY
	if bY == 0 {
		c = bW
		d = 1
		goto a
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyUnicode_FromStringAndSize(m, b0+123923, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[99]))) = b1
	if b1 == 0 {
		c = bZ
		d = 1
		goto a
	}
	a9 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, a9, int32(3307))
	a = m.M
	if u == a9 {
		c = a9
		d = 1
		goto a
	}
	am = u + 16
	b2 = 0
	b3 = b2
	ba = b2
ao:
	fJ = m.G1
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ+501488+ba))))
	Y = b3
	aN = fK | 65280
	L = ba + 1
ap:
	if aN&1 == 0 {
		goto aq
	}
	fL = m.G1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+501488+L))))
	*(*uint8)(unsafe.Add(a, uint32(am+Y))) = uint8(fM)
	b4 = 1
	aP = Y + b4
	aQ = L + b4
ar:
	if 3307 <= uint32(aP) {
		goto as
	}
	if aN&512 == 0 {
		b3 = aP
		ba = aQ
		goto ao
	}
	Y = aP
	aN = int32(uint32(aN) >> 1)
	L = aQ
	goto ap
as:
	if aQ != 2330 {
		goto at
	}
	bf = 0
	bg = bf
	aR = bf
	bh = bf
au:
	fQ = m.G1
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+500880+aR))))
	b8 = fR & 1023
	b9 = 0
	aS = m.Env.PyUnicode_DecodeUTF8(m, am+bg, b8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aS
	if aS == b9 {
		aT = aS
		goto o
	}
	if uint32(bh) < 14 {
		aT = aS
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aT = fS
o:
	if aT != 0 {
		goto av
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	c = 0
	d = 1
	goto a
aq:
	b5 = L + 2
	fN = m.G1
	b6 = fN + 501488 + L
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	bb = b7 & 255
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b6+1))))
	if b7 <= -1 {
		goto aw
	}
	bc = b5
	aO = an
	bd = bb
q:
	be = aO + 3
	if be == 0 {
		goto ax
	}
	base.MemoryCopy(m, am+Y, am+(Y-(bd+aO))+-3, be)
ax:
	aP = be + Y
	aQ = bc
	goto ar
aw:
	if !(base.I32_extend8_s(an) < 0) {
		bc = b5
		aO = an & 31
		bd = an<<2&384 + bb
		goto q
	}
	fO = m.G1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+501488+L+2))))
	bc = L + 3
	aO = fP
	bd = an<<7&16256 + bb
	goto q
at:
	j2 = m.G1
	j3 = m.G6
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	m.Env.PyErr_SetString(m, j4, j2+89834)
	a = m.M
	bE = 0
	bF = 1
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		c = bE
		d = bF
		goto a
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fr
	if fr != 0 {
		c = bE
		d = bF
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = bE
	d = bF
	goto a
ay:
	bi = cc
	aU = -48
az:
	ce = m.G1
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(ce+501440+aU+48))))
	cf = fU & 511
	cg = m.Env.PyBytes_FromStringAndSize(m, am+bi, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce+977460+aU+756))) = cg
	if cg != 0 {
		goto aA
	}
	bj = 0
	bk = 1
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		c = bj
		d = bk
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		c = bj
		d = bk
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = bj
	d = bk
	goto a
av:
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(fT+977460+aR+160))) = aT
	cc = bg + b8
	cd = bh + 1
	if cd != 137 {
		bg = cc
		aR = aR + 4
		bh = cd
		goto au
	}
	goto ay
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bl = 160
aC:
	cm = 1
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV+977460+bl)))
	fX = m.Env.PyObject_Hash(m, fW)
	a = m.M
	if fX == -1 {
		goto aD
	}
	cn = bl + 4
	if cn != 756 {
		bl = cn
		goto aC
	}
	aV = 0
	fY = m.G1
	co = m.Env.PyLong_FromLong(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[100]))) = co
	if co == aV {
		c = aV
		d = cm
		goto a
	}
	cp = 1
	fZ = m.G1
	cq = m.Env.PyLong_FromLong(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[101]))) = cq
	if cq == 0 {
		c = aV
		d = cp
		goto a
	}
	f0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = f0
	cr = 1
	ao = m.Env.PyTuple_Pack(m, cr, e)
	a = m.M
	if ao == 0 {
		goto aE
	}
	cs = m.G1
	ct = Fn10625(m, 0, cs+836032, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[102]))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cu {
		bm = ct
		goto aF
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cv
	if cv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[102])))
	bm = f2
aF:
	if bm != 0 {
		cw = bm
		goto s
	}
aE:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto aH
	}
	c = 1
	d = cr
	goto a
aA:
	cj = aU + 4
	if cj != 0 {
		bi = bi + cf
		aU = cj
		goto az
	}
	goto aB
e:
	fp = 1
	c = fp
	d = fp
	goto a
h:
	if X == 0 {
		c = w
		d = W
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fn {
		c = w
		d = W
		goto a
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fo
	if fo != 0 {
		c = w
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	c = w
	d = W
	goto a
b:
	fl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fl {
		W = f
		X = h
		goto h
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fm
	if fm != 0 {
		W = f
		X = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	W = f
	X = h
	goto h
i:
	if aK == 0 {
		W = aJ
		X = aL
		goto h
	}
	f = aJ
	g = aK
	h = aL
	goto b
c:
	fj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fj {
		aJ = j
		aK = l
		aL = n
		goto i
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fk
	if fk != 0 {
		aJ = j
		aK = l
		aL = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aJ = j
	aK = l
	aL = n
	goto i
j:
	fh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fh {
		goto t
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fi
	if fi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	if a0 == 0 {
		aJ = aZ
		aK = a1
		aL = a2
		goto i
	}
	j = aZ
	k = a0
	l = a1
	n = a2
	goto c
d:
	aZ = q
	aI = r
	a0 = s
	a1 = t
	a2 = 0
	goto j
g:
	fg = 0
	q = aG
	r = aH
	s = fg
	t = fg
	goto d
aD:
	c = 0
	d = cm
	goto a
s:
	cx = m.G1
	cy = 0
	cz = Fn10625(m, cw, cx+836120, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[103]))) = cz
	if cz == cy {
		goto aI
	}
	cA = m.G1
	cB = 0
	cC = Fn10625(m, cB, cA+836140, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[104]))) = cC
	if cC != 0 {
		goto aJ
	}
aI:
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto e
	}
aJ:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 != 0 {
		goto e
	}
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 != 0 {
		goto e
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[105])))
	if ga == 0 {
		goto aK
	}
	bn = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[93])))
	gc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[106])))
	gd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[107])))
	ge = m.Env.PyObject_SetAttr(m, gb, gc, gd)
	a = m.M
	if ge < 0 {
		goto e
	}
aK:
	bo = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bo == 0 {
		goto e
	}
	gf = m.G1
	gg = m.Env.PyDict_GetItemString(m, bo, gf+23855)
	a = m.M
	if gg != 0 {
		goto aL
	}
	cD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[93])))
	gi = m.Env.PyDict_SetItemString(m, bo, cD+23855, gh)
	a = m.M
	if gi < 0 {
		goto e
	}
aL:
	z = m.G1
	bp = m.G9
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[109]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111]))) = z + 978164
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112]))) = z + 978076
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[113]))) = z + 978036
	gj = Fn10626(m)
	a = m.M
	if gj < 0 {
		goto e
	}
	gk = Fn10627(m)
	a = m.M
	if gk < 0 {
		goto e
	}
	gl = Fn10628(m)
	a = m.M
	if gl < 0 {
		goto e
	}
	gm = Fn10629(m)
	a = m.M
	if gm < 0 {
		goto e
	}
	w = 1
	bq = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[94])))
	gp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[115])))
	gr = m.Env.PyDict_SetItem(m, gn, gp, gq)
	a = m.M
	if 0 <= gr {
		goto aM
	}
	c = w
	d = 1
	goto a
aH:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[102])))
	cw = f5
	goto s
aM:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[116])))
	aW = 0
	Z = Fn10630(m, gt, aW, aW, aW, aW)
	a = m.M
	if Z == 0 {
		c = w
		d = 3
		goto a
	}
	cE = 0
	cF = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[94])))
	gv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[116])))
	gw = m.Env.PyDict_SetItem(m, gu, gv, Z)
	a = m.M
	if !(cE <= gw) {
		q = 3
		r = Z
		s = cE
		t = 0
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	ap = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[117])))
	aa = Fn10630(m, gy, ap, ap, ap, ap)
	a = m.M
	if aa == 0 {
		c = w
		d = 4
		goto a
	}
	cI = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[94])))
	gA = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[117])))
	gB = m.Env.PyDict_SetItem(m, gz, gA, aa)
	a = m.M
	if !(0 <= gB) {
		q = 4
		r = aa
		s = ap
		t = 0
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto v
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	aq = 0
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[118])))
	ab = Fn10630(m, gD, aq, aq, aq, aq)
	a = m.M
	if ab == 0 {
		c = w
		d = 5
		goto a
	}
	cL = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[94])))
	gF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[118])))
	gG = m.Env.PyDict_SetItem(m, gE, gF, ab)
	a = m.M
	if !(0 <= gG) {
		q = 5
		r = ab
		s = aq
		t = 0
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto w
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	ar = 0
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[119])))
	ac = Fn10630(m, gI, ar, ar, ar, ar)
	a = m.M
	if ac == 0 {
		c = w
		d = 6
		goto a
	}
	cO = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[94])))
	gK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[119])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, ac)
	a = m.M
	if !(0 <= gL) {
		q = 6
		r = ac
		s = ar
		t = 0
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	as = 0
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[120])))
	ad = Fn10630(m, gN, as, as, as, as)
	a = m.M
	if ad == 0 {
		c = w
		d = 7
		goto a
	}
	cR = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[94])))
	gP = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[120])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, ad)
	a = m.M
	if !(0 <= gQ) {
		q = 7
		r = ad
		s = as
		t = 0
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cT
	if cT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	ae = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[121])))
	af = Fn10630(m, gS, ae, ae, ae, ae)
	a = m.M
	if af == 0 {
		c = w
		d = 8
		goto a
	}
	cU = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[94])))
	gU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[121])))
	gV = m.Env.PyDict_SetItem(m, gT, gU, af)
	a = m.M
	if !(0 <= gV) {
		q = 8
		r = af
		s = ae
		t = 0
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cV {
		goto z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cW
	if cW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	br = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[123])))
	cX = 1
	gY = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[124])))
	N = Fn10630(m, gX, e+48, cX, gY, cX)
	a = m.M
	if N == 0 {
		c = 1
		d = 9
		goto a
	}
	cY = 9
	gZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[122])))
	ag = Fn10631(m, N, cZ)
	a = m.M
	if ag == 0 {
		q = cY
		r = N
		s = ae
		t = 0
		goto d
	}
	c0 = 0
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[94])))
	g2 = m.Env.PyDict_SetItem(m, g1, cZ, ag)
	a = m.M
	if !(c0 <= g2) {
		q = cY
		r = N
		s = ag
		t = c0
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	bs = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[123])))
	c5 = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[124])))
	O = Fn10630(m, g4, e+48, c5, g5, c5)
	a = m.M
	if O == 0 {
		c = 1
		d = 10
		goto a
	}
	c6 = 10
	g6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[125])))
	ah = Fn10631(m, O, c7)
	a = m.M
	if ah == 0 {
		aG = c6
		aH = O
		goto g
	}
	c8 = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[94])))
	g9 = m.Env.PyDict_SetItem(m, g8, c7, ah)
	a = m.M
	if g9 < c8 {
		q = c6
		r = O
		s = ah
		t = c8
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	bt = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[123])))
	dd = 1
	hc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[124])))
	P = Fn10630(m, hb, e+48, dd, hc, dd)
	a = m.M
	if P == 0 {
		c = 1
		d = 11
		goto a
	}
	de = 11
	hd = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[126])))
	ai = Fn10631(m, P, df)
	a = m.M
	if ai == 0 {
		aG = de
		aH = P
		goto g
	}
	dg = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[94])))
	hg = m.Env.PyDict_SetItem(m, hf, df, ai)
	a = m.M
	if hg < dg {
		q = de
		r = P
		s = ai
		t = dg
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	bu = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[123])))
	dl = 1
	hj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[124])))
	Q = Fn10630(m, hi, e+48, dl, hj, dl)
	a = m.M
	if Q == 0 {
		c = 1
		d = 12
		goto a
	}
	dm = 12
	hk = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[127])))
	aj = Fn10631(m, Q, dn)
	a = m.M
	if aj == 0 {
		aG = dm
		aH = Q
		goto g
	}
	do = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[94])))
	hn = m.Env.PyDict_SetItem(m, hm, dn, aj)
	a = m.M
	if hn < do {
		q = dm
		r = Q
		s = aj
		t = do
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto G
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dq
	if dq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	dr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	bv = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123])))
	dt = 1
	hq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[124])))
	R = Fn10630(m, hp, e+48, dt, hq, dt)
	a = m.M
	if R == 0 {
		c = 1
		d = 13
		goto a
	}
	du = 13
	hr = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[128])))
	ak = Fn10631(m, R, dv)
	a = m.M
	if ak == 0 {
		aG = du
		aH = R
		goto g
	}
	dw = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[94])))
	hu = m.Env.PyDict_SetItem(m, ht, dv, ak)
	a = m.M
	if hu < dw {
		q = du
		r = R
		s = ak
		t = dw
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dz {
		goto J
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dA
	if dA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[117])))
	D = Fn10632(m, hw)
	a = m.M
	if D == 0 {
		c = 1
		d = 15
		goto a
	}
	hx = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[129])))
	hy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if dC == 0 {
		goto aN
	}
	hz = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, D, dB)
	a = m.M
	S = hz
aO:
	if S != 0 {
		goto aP
	}
	aG = 15
	aH = D
	goto g
aN:
	hA = m.Env.PyObject_GetAttr(m, D, dB)
	a = m.M
	S = hA
	goto aO
aP:
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		goto K
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = S
	o = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if o == 0 {
		dF = 0
		j = 15
		k = S
		l = dF
		n = dF
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dI + 1
aQ:
	aX = 15
	p = Fn10633(m, o)
	a = m.M
	if p == 0 {
		q = aX
		r = o
		s = o
		t = 0
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto M
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dK
	if dK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	v = Fn10634(m, p)
	a = m.M
	if v == 0 {
		q = aX
		r = o
		s = 0
		t = p
		goto d
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[130])))
	hB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[131])))
	dN = 0
	i = Fn10635(m, v, p, dM, dM, hB, dN)
	a = m.M
	if i == dN {
		q = aX
		r = o
		s = v
		t = p
		goto d
	}
	if p == o {
		goto aR
	}
	hC = m.G1
	hD = m.Env.PyDict_SetItemString(m, i, hC+104743, o)
	a = m.M
	if hD < 0 {
		aZ = aX
		aI = o
		a0 = v
		a1 = p
		a2 = i
		goto j
	}
aR:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto N
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	hE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hF = m.G9
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[132])))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[133])))
	if hE != hF {
		goto aS
	}
	hG = m.Env.PyDict_SetItem(m, i, dS, dR)
	a = m.M
	dT = hG
aT:
	if 0 <= dT {
		goto aU
	}
	j = 16
	k = v
	l = p
	n = i
	goto c
aS:
	hH = m.Env.PyObject_SetItem(m, i, dS, dR)
	a = m.M
	dT = hH
	goto aT
aU:
	hI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hJ = m.G9
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[134])))
	dW = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[135])))
	if hI != hJ {
		goto aV
	}
	hK = m.Env.PyDict_SetItem(m, i, dW, dV)
	a = m.M
	dX = hK
aW:
	if 0 <= dX {
		goto aX
	}
	j = 17
	k = v
	l = p
	n = i
	goto c
aV:
	hL = m.Env.PyObject_SetItem(m, i, dW, dV)
	a = m.M
	dX = hL
	goto aW
aX:
	hM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hN = m.G9
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[136])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[137])))
	if hM != hN {
		goto aY
	}
	hO = m.Env.PyDict_SetItem(m, i, d0, dZ)
	a = m.M
	d1 = hO
aZ:
	if 0 <= d1 {
		goto a0
	}
	j = 18
	k = v
	l = p
	n = i
	goto c
aY:
	hP = m.Env.PyObject_SetItem(m, i, d0, dZ)
	a = m.M
	d1 = hP
	goto aZ
a0:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[130])))
	T = Fn10636(m, v, hR, p, i)
	a = m.M
	if T == 0 {
		j = 15
		k = v
		l = p
		n = i
		goto c
	}
	hS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	d2 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[94])))
	hU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[130])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, T)
	a = m.M
	if !(0 <= hV) {
		aZ = 15
		aI = T
		a0 = v
		a1 = p
		a2 = i
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d3 {
		goto O
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d4
	if d4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	d5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	d7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d7 {
		goto Q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d8
	if d8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	eb = 0
	aY = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[97])))
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[138])))
	hX = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[131])))
	hY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[139])))
	b = Fn10635(m, eb, hW, ec, ec, hX, hY)
	a = m.M
	if b == 0 {
		c = 1
		d = 21
		goto a
	}
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		f = 50
		g = b
		h = eb
		goto b
	}
	ed = 0
	bw = 50
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[140])))
	h1 = m.G5
	h2 = m.Env.PyDict_SetItem(m, x, h0, h1)
	a = m.M
	if h2 < ed {
		j = bw
		k = x
		l = b
		n = ed
		goto c
	}
	ee = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[141])))
	h5 = m.G5
	h6 = m.Env.PyDict_SetItem(m, x, h4, h5)
	a = m.M
	if h6 < ee {
		j = bw
		k = x
		l = b
		n = ee
		goto c
	}
	at = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[142])))
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[131])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[94])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[143])))
	A = Fn10637(m, at+835872, 0, h7, h8, h9, ia)
	a = m.M
	if A == 0 {
		j = bw
		k = x
		l = b
		n = 0
		goto c
	}
	ib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = x
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
	if au == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+4))
	id = m.G9
	ie = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[144])))
	if ic != id {
		goto a1
	}
	ig = m.Env.PyDict_SetItem(m, b, ef, A)
	a = m.M
	eg = ig
a2:
	if 0 <= eg {
		goto a3
	}
	f = 50
	g = b
	h = A
	goto b
a1:
	ih = m.Env.PyObject_SetItem(m, b, ef, A)
	a = m.M
	eg = ih
	goto a2
a3:
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto S
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	bx = 0
	ej = 59
	av = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[145])))
	ij = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[131])))
	ik = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	il = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[146])))
	E = Fn10637(m, av+835888, bx, ii, ij, ik, il)
	a = m.M
	if E == bx {
		f = ej
		g = b
		h = bx
		goto b
	}
	im = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+4))
	io = m.G9
	ip = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[147])))
	if in != io {
		goto a4
	}
	iq = m.Env.PyDict_SetItem(m, b, ek, E)
	a = m.M
	el = iq
a5:
	if 0 <= el {
		goto a6
	}
	f = ej
	g = b
	h = E
	goto b
a4:
	ir = m.Env.PyObject_SetItem(m, b, ek, E)
	a = m.M
	el = ir
	goto a5
a6:
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto T
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	by = 0
	eo = 63
	aw = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[148])))
	it = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[131])))
	iu = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	iv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[149])))
	F = Fn10637(m, aw+835904, by, is, it, iu, iv)
	a = m.M
	if F == by {
		f = eo
		g = b
		h = by
		goto b
	}
	iw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iy = m.G9
	iz = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[150])))
	if ix != iy {
		goto a7
	}
	iA = m.Env.PyDict_SetItem(m, b, ep, F)
	a = m.M
	eq = iA
a8:
	if 0 <= eq {
		goto a9
	}
	f = eo
	g = b
	h = F
	goto b
a7:
	iB = m.Env.PyObject_SetItem(m, b, ep, F)
	a = m.M
	eq = iB
	goto a8
a9:
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < er {
		goto U
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	if es != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	bz = 0
	et = 66
	ax = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[151])))
	iD = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[131])))
	iE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[94])))
	iF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
	G = Fn10637(m, ax+835920, bz, iC, iD, iE, iF)
	a = m.M
	if G == bz {
		f = et
		g = b
		h = bz
		goto b
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iI = m.G9
	iJ = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[153])))
	if iH != iI {
		goto ba
	}
	iK = m.Env.PyDict_SetItem(m, b, eu, G)
	a = m.M
	ev = iK
bb:
	if 0 <= ev {
		goto bc
	}
	f = et
	g = b
	h = G
	goto b
ba:
	iL = m.Env.PyObject_SetItem(m, b, eu, G)
	a = m.M
	ev = iL
	goto bb
bc:
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	bA = 0
	ey = 83
	ay = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[154])))
	iN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	iO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	iP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[155])))
	H = Fn10637(m, ay+835936, bA, iM, iN, iO, iP)
	a = m.M
	if H == bA {
		f = ey
		g = b
		h = bA
		goto b
	}
	iQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iS = m.G9
	iT = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[156])))
	if iR != iS {
		goto bd
	}
	iU = m.Env.PyDict_SetItem(m, b, ez, H)
	a = m.M
	eA = iU
be:
	if 0 <= eA {
		goto bf
	}
	f = ey
	g = b
	h = H
	goto b
bd:
	iV = m.Env.PyObject_SetItem(m, b, ez, H)
	a = m.M
	eA = iV
	goto be
bf:
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eB {
		goto W
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eC
	if eC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	bB = 88
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		f = bB
		g = b
		h = 0
		goto b
	}
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[157])))
	iY = m.G5
	iZ = m.Env.PyDict_SetItem(m, B, iX, iY)
	a = m.M
	if iZ < 0 {
		f = bB
		g = b
		h = B
		goto b
	}
	az = m.G1
	eD = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[158])))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[131])))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[94])))
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[159])))
	C = Fn10637(m, az+835952, eD, i0, i1, i2, i3)
	a = m.M
	if C == eD {
		f = bB
		g = b
		h = B
		goto b
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+68)) = B
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
	if aA == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i6 = m.G9
	i7 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[160])))
	if i5 != i6 {
		goto bg
	}
	i8 = m.Env.PyDict_SetItem(m, b, eE, C)
	a = m.M
	eF = i8
bh:
	eG = 0
	if eG <= eF {
		goto bi
	}
	j = 88
	k = C
	l = b
	n = eG
	goto c
bg:
	i9 = m.Env.PyObject_SetItem(m, b, eE, C)
	a = m.M
	eF = i9
	goto bh
bi:
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eH {
		goto X
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eI
	if eI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	eJ = 0
	aB = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[161])))
	jb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	jc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[94])))
	jd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[162])))
	I = Fn10637(m, aB+835968, eJ, ja, jb, jc, jd)
	a = m.M
	if I == 0 {
		f = 141
		g = b
		h = eJ
		goto b
	}
	je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jg = m.G9
	jh = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[163])))
	if jf != jg {
		goto bj
	}
	ji = m.Env.PyDict_SetItem(m, b, eK, I)
	a = m.M
	eL = ji
bk:
	eM = 0
	if eM <= eL {
		goto bl
	}
	j = 141
	k = I
	l = b
	n = eM
	goto c
bj:
	jj = m.Env.PyObject_SetItem(m, b, eK, I)
	a = m.M
	eL = jj
	goto bk
bl:
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eN {
		goto Y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	if eO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	eP = 0
	aC = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[164])))
	jl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[131])))
	jm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[94])))
	jn = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[165])))
	J = Fn10637(m, aC+835984, eP, jk, jl, jm, jn)
	a = m.M
	if J == 0 {
		f = 160
		g = b
		h = eP
		goto b
	}
	jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G9
	jr = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[166])))
	if jp != jq {
		goto bm
	}
	js = m.Env.PyDict_SetItem(m, b, eQ, J)
	a = m.M
	eR = js
bn:
	eS = 0
	if eS <= eR {
		goto bo
	}
	j = 160
	k = J
	l = b
	n = eS
	goto c
bm:
	jt = m.Env.PyObject_SetItem(m, b, eQ, J)
	a = m.M
	eR = jt
	goto bn
bo:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eT {
		goto Z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eU
	if eU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	eV = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[97])))
	jv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[138])))
	jw = m.G8
	U = Fn10636(m, jw, jv, ju, b)
	a = m.M
	if U == 0 {
		f = 21
		g = b
		h = 0
		goto b
	}
	jx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	eW = 0
	eX = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[94])))
	jz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[138])))
	jA = m.Env.PyDict_SetItem(m, jy, jz, U)
	a = m.M
	if !(eW <= jA) {
		j = 21
		k = U
		l = b
		n = eW
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eY {
		goto aa
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eZ
	if eZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e0 {
		goto ab
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if e1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ab:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = 1
		d = 170
		goto a
	}
	e2 = 0
	bC = 170
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[140])))
	jD = m.G5
	jE = m.Env.PyDict_SetItem(m, y, jC, jD)
	a = m.M
	if jE < e2 {
		f = bC
		g = y
		h = e2
		goto b
	}
	e3 = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[141])))
	jH = m.G5
	jI = m.Env.PyDict_SetItem(m, y, jG, jH)
	a = m.M
	if jI < e3 {
		f = bC
		g = y
		h = e3
		goto b
	}
	bD = 0
	aD = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[160])))
	jK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[131])))
	jL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	jM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[167])))
	K = Fn10637(m, aD+836000, bD, jJ, jK, jL, jM)
	a = m.M
	if K == bD {
		f = bC
		g = y
		h = bD
		goto b
	}
	jN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = y
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
	if aE == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	e4 = 0
	e5 = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[94])))
	jP = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[160])))
	jQ = m.Env.PyDict_SetItem(m, jO, jP, K)
	a = m.M
	if !(e4 <= jQ) {
		j = 170
		k = K
		l = e4
		n = 0
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e6 {
		goto ac
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e7
	if e7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	e8 = 0
	aF = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[168])))
	jS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[131])))
	jT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[94])))
	jU = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[169])))
	V = Fn10637(m, aF+836016, e8, jR, jS, jT, jU)
	a = m.M
	if V == 0 {
		c = 1
		d = 208
		goto a
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e9 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[94])))
	jX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[168])))
	jY = m.Env.PyDict_SetItem(m, jW, jX, V)
	a = m.M
	if !(0 <= jY) {
		j = 208
		k = V
		l = e8
		n = 0
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto ad
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto e
	}
	fc = 0
	fd = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[94])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[170])))
	j1 = m.Env.PyDict_SetItem(m, jZ, j0, al)
	a = m.M
	if !(fc <= j1) {
		j = 1
		k = al
		l = fc
		n = 0
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto f
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ff
	if ff != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
ai:
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 != 0 {
		goto f
	}
	ka = m.G1
	kb = m.G3
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	m.Env.PyErr_SetString(m, kc, ka+23850)
	a = m.M
	goto f
ak:
	fw = 0
	goto al
}
func Fn12609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, fX, b, c, fY, fZ, bm, bY, f0, f1, f2, f3, f4, bZ, f5, f6 int32
	var f7, al, f8, f9, am, ga, gb, gc, gd, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, ge, aO, gf, gg, gh, gi, L, aP, N, b8, b9, gj, aQ, gk, gl int32
	var gm, gn, O, aR, P, ca, cb, gp, gq, aS, gr, gs, gt, gu, Q, aT int32
	var R, cc, cd, gv, gw, aU, gx, gy, gz, gA, S, aV, T, ce, cf, gB int32
	var gC, an, gD, aW, gE, gF, gG, gH, U, aX, V, cg, ch, ci, gI, bn int32
	var gJ, ao, cj, ck, gK, gL, gM, cl, bo, gN, W, gO, gP, gQ, gR, X int32
	var cm, aY, cn, co, cp, gS, cq, gT, cr, gU, gV, x, bp, bq, cs, gW int32
	var br, gX, ap, ct, cu, gY, gZ, g0, bs, cv, y, g1, cw, g2, cx, g3 int32
	var g4, z, cy, cz, bt, cA, cB, cC, cD, cE, g5, cF, bu, g6, cG, g7 int32
	var g8, A, cH, g9, bv, ha, aq, cI, cJ, hb, hc, hd, cK, bw, cL, B int32
	var he, cM, hf, cN, hg, hh, C, cO, cP, cQ, aZ, cR, cS, cT, cU, cV int32
	var cW, cX, hi, hj, ar, hk, hl, hm, bx, Y, cY, hn, ho, hp, cZ, as int32
	var c0, c1, c2, c3, at, hq, hr, au, c4, c5, av, hs, ht, Z, c6, c7 int32
	var a0, aa, c8, c9, aw, a1, da, D, hu, db, hv, dc, hw, hx, q, dd int32
	var de, hy, hz, by, bz, df, dg, dh, di, ax, ab, dj, dk, hA, dl, hB int32
	var dm, dn, do, dp, dq, bA, dr, ds, dt, du, hC, bB, hD, ay, dv, dw int32
	var hE, hF, hG, dx, r, hH, dy, hI, dz, hJ, hK, p, v, dA, dB, dC int32
	var hL, bC, hM, az, dD, dE, hN, hO, hP, dF, s, hQ, dG, hR, dH, hS int32
	var hT, t, dI, dJ, dK, hU, bD, hV, aA, dL, dM, hW, hX, hY, dN, u int32
	var hZ, dO, h0, dP, h1, h2, E, dQ, dR, h3, h4, a2, bE, dS, dT, dU int32
	var dV, ac, aB, dW, dX, h5, h6, dY, bF, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, bG, bH, d8, d9, h7, bI, F, h8, ea, bJ, eb, bK, ec, h9 int32
	var ad, ae, af, G, ed, ia, ib, ic, aC, ee, ef, eg, eh, H, ei, id int32
	var ie, ig, ih, ag, ej, ek, el, em, en, eo, ep, bL, eq, er, aD, aE int32
	var aF, es, et, eu, ev, ew, ex, a3, ey, ez, a4, I, a5, J, a6, eA int32
	var eB, eC, ah, eD, eE, ii, ij, a7, eF, eG, eH, eI, eJ, ai, a8, a9 int32
	var ik, il, ba, eK, eL, eM, eN, eO, eP, bM, aG, eQ, bb, eR, eS, eT int32
	var eU, aH, eV, eW, K, eX, im, in, io, ip, iq, ir, is, w, eY, it int32
	var iu, aj, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bc, e9, fa, fb int32
	var g, fc, iv, iw, fd, fe, aI, ff, ix, fg, bN, fh, fi, aJ, iy, iz int32
	var iA, iB, bO, fj, fk, fl, iC, iD, iE, aK, fm, bP, fn, bQ, fo, fp int32
	var aL, aM, fq, fr, l, bd, fs, ft, bR, iF, bS, be, bT, fu, fv, fw int32
	var bU, iG, fx, fy, iH, iI, iJ, fz, iK, iL, fA, fB, bf, bg, fC, aN int32
	var bV, fD, iM, fE, bW, fF, iN, fG, bX, bh, fH, fI, fJ, h, j, n int32
	var o, d, e, f, bi, fK, fL, fM, fN, i, k, bj, fO, fP, fQ, fR int32
	var bk, fS, fT, iO, fU, bl, iP, fV, fW int32
	_, _, _, _ = il, iB, iE, iJ
	ak = 0
	fX = m.G0
	b = fX - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fY {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	default:
		fV = b
		fW = ak
	}
aN:
	m.G0 = fV + 96
	return fW
i:
	iP = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	fV = bl
	fW = iP
	goto aN
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12456(m, l0)
	a = m.M
	bl = b
	goto i
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj == 0 {
		goto k
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fO {
		goto k
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fP
	if fP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fQ {
		goto l
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fR
	if fR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bk == 0 {
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fS {
		goto m
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fT
	if fT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iO == 0 {
		goto j
	}
	fU = m.G1
	Fn12601(m)
	a = m.M
	Fn12445(m, fU+50400, k, fU+903)
	a = m.M
	goto j
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
n:
	if d == 0 {
		i = e
		k = f
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fM {
		i = e
		k = f
		goto c
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fN
	if fN != 0 {
		i = e
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	k = f
	goto c
d:
	d = 0
	e = n
	f = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	i = h
	k = j
	goto c
D:
	d = 0
	e = fJ
	f = 249
	goto a
E:
	fJ = 0
	goto D
F:
	fI = 0
	d = fI
	e = fI
	f = 250
	goto a
f:
	fH = 0
	d = fH
	e = fH
	f = bh
	goto a
o:
	d = 0
	e = bX
	f = 267
	goto a
p:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iv = m.G21
	if fc == iv {
		goto aO
	}
	iw = m.G20
	if fc != iw {
		goto aP
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fd != 2 {
		aJ = fd
		goto G
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ff {
		fg = fe
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ff + 1
	ix = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fg = ix
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	bN = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(bN)))
	if fh <= 1073741823 {
		bQ = bN
		fo = aI
		fp = fh
		goto H
	}
	aL = bN
	aM = aI
I:
	fq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fq {
		bf = aL
		bg = aM
		goto q
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fr
	if fr != 0 {
		bf = aL
		bg = aM
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = aL
	bg = aM
q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fC
	aN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	if aN != 0 {
		goto aR
	}
	d = 0
	e = fC
	f = 271
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	im = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = im
	in = *(*int32)(unsafe.Add(a, uint32(c)+16))
	io = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	ir = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ir
	is = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	if w == 0 {
		e4 = K
		goto aT
	}
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eY + 1
aU:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[172])))
	aj = m.Env.PyObject_VectorcallMethod(m, iu, b+48, int32(-2147483643), w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	if aj != 0 {
		goto aV
	}
	e4 = e3
aT:
	d = 0
	e = e4
	f = 267
	goto a
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eA {
		goto r
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eB
	if eB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	eC = m.G1
	Fn12445(m, eC+50357, a4, eC+903)
	a = m.M
	Fn12582(m, l1, b+88, b+84, b+80)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eD + 1
aW:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	a7 = m.Env.PyObject_VectorcallMethod(m, ij, b+48, int32(-2147483647), eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		goto L
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	if a7 != 0 {
		goto aX
	}
	aG = 255
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = a5
	if bb == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	aH = 0
	if J == aH {
		n = aH
		o = aG
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eV {
		n = aH
		o = aG
		goto d
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eW
	if eW != 0 {
		n = aH
		o = aG
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = 0
	e = aH
	f = aG
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ey {
		goto u
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ez
	if ez != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bl = b
	goto i
M:
	if aD == 0 {
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	if aE == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	if aF == 0 {
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ew {
		goto e
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ex
	if ex != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b6 == 0 {
		goto a0
	}
	ge = m.G5
	if b7 != ge {
		goto O
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gg
	gh = m.G25
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	L = Fn12434(m, gi, b+52, -2147483647, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	aP = 232
	if L == aO {
		i = aO
		k = aP
		goto c
	}
	N = 0
	Fn12435(m, L, N, N, N)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		h = N
		j = aP
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		h = N
		j = aP
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = N
	j = aP
	goto b
aM:
	if l2 != 0 {
		goto a1
	}
	bX = 0
	goto o
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	if l2 != 0 {
		aD = b3
		aE = b2
		aF = b4
		goto M
	}
	a4 = 253
	I = b3
	a5 = b2
	J = b4
	goto g
aK:
	fZ = m.G5
	if l2 == fZ {
		goto a2
	}
	bm = 0
	bY = 223
	if l2 == bm {
		n = bm
		o = bY
		goto d
	}
	f0 = m.G1
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+78268)
	a = m.M
	n = bm
	o = bY
	goto d
a2:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[175])))
	if f4 == 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f5 = m.G5
	if bZ == f5 {
		goto P
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+87)))
	if f7&16 == 0 {
		al = 0
		f8 = m.G23
		f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
		Fn12435(m, f9, al, al, al)
		a = m.M
		d = al
		e = al
		f = 229
		goto a
	}
P:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ga = m.G31
	if am == ga {
		goto Q
	}
	gb = m.G30
	if am == gb {
		goto Q
	}
	gc = m.G5
	if am != gc {
		goto a3
	}
Q:
	gd = m.G31
	b6 = base.B2i32(am == gd)
	goto N
a3:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if b0 <= b1 {
		b6 = b1
		goto N
	}
	d = 0
	e = b0
	f = 230
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b5 {
		g = l2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b5 + 1
	g = l2
	goto p
O:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gB == gC {
		goto a4
	}
	gD = m.G5
	if an == gD {
		goto a5
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	gG = m.G25
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	U = Fn12434(m, gH, b+52, -2147483647, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aX = 246
	if U == aW {
		i = aW
		k = aX
		goto c
	}
	V = 0
	Fn12435(m, U, V, V, V)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		h = V
		j = aX
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		h = V
		j = aX
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	h = V
	j = aX
	goto b
a0:
	gj = m.G5
	if b7 == gj {
		goto a6
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gl
	gm = m.G25
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	O = Fn12434(m, gn, b+52, -2147483647, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	aR = 236
	if O == aQ {
		i = aQ
		k = aR
		goto c
	}
	P = 0
	Fn12435(m, O, P, P, P)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		h = P
		j = aR
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		h = P
		j = aR
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = P
	j = aR
	goto b
a6:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gq = m.G5
	if gp == gq {
		goto a7
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gs
	gt = m.G25
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	Q = Fn12434(m, gu, b+52, -2147483647, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	aT = 238
	if Q == aS {
		i = aS
		k = aT
		goto c
	}
	R = 0
	Fn12435(m, Q, R, R, R)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		h = R
		j = aT
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		h = R
		j = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = R
	j = aT
	goto b
a7:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gw = m.G5
	if gv == gw {
		goto O
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gy
	gz = m.G25
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	S = Fn12434(m, gA, b+52, -2147483647, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	aV = 241
	if S == aU {
		i = aU
		k = aV
		goto c
	}
	T = 0
	Fn12435(m, S, T, T, T)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		h = T
		j = aV
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		h = T
		j = aV
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = T
	j = aV
	goto b
R:
	hu = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[180])))
	hv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dc == 0 {
		goto a8
	}
	hw = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, D, db)
	a = m.M
	q = hw
a9:
	if q == 0 {
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto S
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = de
	if de != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hz = m.G43
	if hy == hz {
		goto ba
	}
	ax = q
	ab = 0
	dj = b + 52
	dk = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hA
	dl = 0
	hB = Fn12434(m, ax, dj, dk, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hB
	if ab == dl {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto T
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dq != 0 {
		goto bc
	}
	i = 0
	k = 249
	goto c
a4:
	gN = m.G5
	if an != gN {
		goto bd
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP
	gQ = m.G25
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	X = Fn12434(m, gR, b+52, -2147483647, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Fn12417(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	cm = 260
	if X == W {
		n = W
		o = cm
		goto d
	}
	aY = 0
	Fn12435(m, X, aY, aY, aY)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	d = cp
	e = aY
	f = cm
	goto a
a5:
	ci = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[182])))
	bn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[183])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bn, gJ)
	a = m.M
	if ao == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	D = ao
	goto R
be:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto V
	}
	gK = m.G11
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, ck, gL)
	a = m.M
	if gM != 0 {
		goto bg
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	fJ = cl
	goto D
V:
	bo = Fn12448(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	if bo != 0 {
		D = bo
		goto R
	}
	goto E
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
bd:
	gS = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[184])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cr == 0 {
		goto bh
	}
	gU = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, an, cq)
	a = m.M
	x = gU
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	bp = 0
	bq = 261
	if x == bp {
		n = bp
		o = bq
		goto d
	}
	cs = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[182])))
	br = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[185])))
	gX = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gW, br, gX)
	a = m.M
	if ap == 0 {
		goto bj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ct {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ct + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	y = ap
bl:
	g1 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[186])))
	g2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if cx == 0 {
		goto bm
	}
	g3 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, y, cw)
	a = m.M
	z = g3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z != 0 {
		goto bo
	}
	i = 0
	k = 261
	goto c
bh:
	gV = m.Env.PyObject_GetAttr(m, an, cq)
	a = m.M
	x = gV
	goto bi
W:
	d = 0
	e = da
	f = 264
	goto a
X:
	da = 0
	goto W
h:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	d = 0
	e = aw
	f = a1
	goto a
bj:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto Y
	}
	gY = m.G11
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, cu, gZ)
	a = m.M
	if g0 != 0 {
		goto bp
	}
	aw = 0
	a1 = bq
	goto h
Y:
	bs = Fn12448(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	cv = 0
	if bs == cv {
		d = cv
		e = bp
		f = bq
		goto a
	}
	y = bs
	goto bl
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bm:
	g4 = m.Env.PyObject_GetAttr(m, y, cw)
	a = m.M
	z = g4
	goto bn
bo:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	cA = Fn12610(m, x, z)
	a = m.M
	if !(bt <= cA) {
		d = 0
		e = bt
		f = 261
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cD {
		goto ab
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	if cA != 0 {
		goto ac
	}
	g5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[187])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cG == 0 {
		goto bq
	}
	g7 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, bu, cF)
	a = m.M
	A = g7
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	if A != 0 {
		goto bs
	}
	i = 0
	k = 262
	goto c
ad:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[188])))
	au = m.Env.PyUnicode_Concat(m, hr, at)
	a = m.M
	if au == 0 {
		goto X
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	hs = m.G25
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	Z = Fn12434(m, ht, b+52, -2147483647, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	a0 = 263
	if Z == 0 {
		n = av
		o = a0
		goto d
	}
	aa = 0
	Fn12435(m, Z, aa, aa, aa)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		aw = aa
		a1 = a0
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		aw = aa
		a1 = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aw = aa
	a1 = a0
	goto h
bt:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY + 1
bu:
	hn = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	cZ = 0
	as = m.Env.PyObject_VectorcallMethod(m, hp, b+48, int32(-2147483646), cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto ag
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c1
	if c1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if as != 0 {
		goto bv
	}
	d = 0
	e = cZ
	f = 265
	goto a
ac:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = m.Env.PyObject_Repr(m, hj)
	a = m.M
	if ar != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	da = cX
	goto W
bq:
	g8 = m.Env.PyObject_GetAttr(m, bu, cF)
	a = m.M
	A = g8
	goto br
bs:
	cH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[182])))
	bv = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[185])))
	ha = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bv, ha)
	a = m.M
	if aq == 0 {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	B = aq
bz:
	he = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[190])))
	hf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if cN == 0 {
		goto bA
	}
	hg = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, B, cM)
	a = m.M
	C = hg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	cO = 262
	if C == 0 {
		bh = cO
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	cR = Fn12610(m, A, C)
	a = m.M
	if cR < aZ {
		d = aZ
		e = aZ
		f = cO
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	if cR == cW {
		goto bt
	}
	goto ac
bx:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ak
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cJ, hc)
	a = m.M
	if hd != 0 {
		goto bC
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = cK
bD:
	d = 0
	e = cL
	f = 262
	goto a
ak:
	bw = Fn12448(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	if bw != 0 {
		B = bw
		goto bz
	}
	cL = 0
	goto bD
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bA:
	hh = m.Env.PyObject_GetAttr(m, B, cM)
	a = m.M
	C = hh
	goto bB
bw:
	hk = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[191])))
	hl = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hm = m.G17
	if hl == hm {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
		at = ar
		goto ad
	}
	bx = Fn12577(m, ar, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	if bx != 0 {
		at = bx
		goto ad
	}
	goto X
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto e
a8:
	hx = m.Env.PyObject_GetAttr(m, D, db)
	a = m.M
	q = hx
	goto a9
ba:
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < df {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = df + 1
bE:
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dg {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dg + 1
bF:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ax = by
	ab = bz
	dj = b + 48
	dk = 2
	goto bb
bc:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dr {
		goto an
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ds
	if ds != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
an:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dt
	du = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[182])))
	bB = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[185])))
	hD = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bB, hD)
	a = m.M
	if ay == dt {
		goto bG
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		r = ay
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dv + 1
	r = ay
ao:
	hH = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[185])))
	hI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dz == 0 {
		goto bH
	}
	hJ = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, r, dy)
	a = m.M
	p = hJ
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	v = 250
	if p != 0 {
		goto bJ
	}
	d = r
	e = 0
	f = v
	goto a
bG:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bK
	}
	hE = m.G11
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dw, hF)
	a = m.M
	if hG == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dx = Fn12448(m, bB)
	a = m.M
	if dx == 0 {
		goto F
	}
	r = dx
	goto ao
bH:
	hK = m.Env.PyObject_GetAttr(m, r, dy)
	a = m.M
	p = hK
	goto bI
bJ:
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto ap
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dC = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[182])))
	bC = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[185])))
	hM = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bC, hM)
	a = m.M
	if az == 0 {
		goto bL
	}
	dD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dD {
		s = az
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dD + 1
	s = az
aq:
	hQ = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[186])))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dH == 0 {
		goto bM
	}
	hS = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, s, dG)
	a = m.M
	t = hS
bN:
	if t != 0 {
		goto bO
	}
	d = s
	e = 0
	f = v
	goto a
bL:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bP
	}
	hN = m.G11
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dE, hO)
	a = m.M
	if hP == 0 {
		bh = v
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dF = Fn12448(m, bC)
	a = m.M
	if dF == 0 {
		bh = v
		goto f
	}
	s = dF
	goto aq
bM:
	hT = m.Env.PyObject_GetAttr(m, s, dG)
	a = m.M
	t = hT
	goto bN
bO:
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto ar
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	dK = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[182])))
	bD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[185])))
	hV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hU, bD, hV)
	a = m.M
	if aA == 0 {
		goto bQ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		u = aA
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dL + 1
	u = aA
as:
	hZ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[190])))
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dP == 0 {
		goto bR
	}
	h1 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, u, dO)
	a = m.M
	E = h1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if E == 0 {
		d = u
		e = t
		f = v
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	h3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h4 = m.G43
	if h3 == h4 {
		goto bT
	}
	ac = 0
	aB = p
	dW = b + 48 | 4
	dX = -2147483645
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h6
	dY = 0
	bF = Fn12434(m, aB, dW, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	if ac == dY {
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	if bF == bG {
		d = bG
		e = d5
		f = v
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ax:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bI = h7
bV:
	F = *(*int32)(unsafe.Add(a, uint32(bI)))
	if F == 0 {
		goto bW
	}
	h8 = m.G5
	if F != h8 {
		goto bX
	}
bW:
	ea = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if ea != 0 {
		bI = ea
		goto bV
	}
	bJ = 0
	ad = bJ
	ae = bJ
	af = bJ
bY:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	ed = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ed {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ed + 1
bZ:
	ia = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ia
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	aC = m.Env.PyObject_VectorcallMethod(m, ic, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	if aC != 0 {
		goto b0
	}
	a4 = 252
	I = ad
	a5 = ae
	J = af
	goto g
bQ:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b1
	}
	hW = m.G11
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dM, hX)
	a = m.M
	if hY == 0 {
		n = t
		o = v
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	dN = Fn12448(m, bD)
	a = m.M
	if dN == 0 {
		n = t
		o = v
		goto d
	}
	u = dN
	goto as
bR:
	h2 = m.Env.PyObject_GetAttr(m, u, dO)
	a = m.M
	E = h2
	goto bS
bT:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
b2:
	dT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dT {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dT + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto az
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	ac = bE
	aB = a2
	dW = b + 48
	dX = 4
	goto bU
bX:
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eb + 1
b4:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ec {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ec + 1
b5:
	h9 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	ad = bK
	ae = F
	af = h9
	goto bY
b0:
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		goto aA
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ei + 1
b6:
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	ag = m.Env.PyObject_VectorcallMethod(m, ih, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ej = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ej {
		goto aB
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ek
	if ek != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	em = 253
	if ag == el {
		a4 = em
		I = ad
		a5 = ae
		J = af
		goto g
	}
	en = Fn12600(m, l0, ag, b+92)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if en == 1 {
		goto aZ
	}
	if en != 0 {
		a4 = em
		I = ad
		a5 = ae
		J = af
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aD = ad
	aE = ae
	aF = af
	goto M
aX:
	eH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	eJ = m.Env.PyThreadState_Get(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == 0 {
		goto aF
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if ik == ai {
		goto aF
	}
	il = m.Env.PyException_SetTraceback(m, a9, ai)
	a = m.M
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(eJ)+88))
	*(*int32)(unsafe.Add(a, uint32(eJ)+88)) = a9
	if ba == 0 {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eK {
		goto z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eL
	if eL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		goto A
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eN
	if eN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eO {
		goto B
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eP
	if eP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	aG = 256
	goto aY
aV:
	e5 = Fn12600(m, l0, aj, b+92)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aG:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e8
	if e5 == 1 {
		goto b7
	}
	if e5 != 0 {
		bX = e8
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = fb
	goto p
b7:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e9 {
		goto C
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fa
	if fa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bl = b
	goto i
aP:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bd = 267
	if l == 0 {
		bh = bd
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	iF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(iF)+112))
	be = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if be == bR {
		fu = bR
		goto b8
	}
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if bT != 0 {
		goto b9
	}
	fu = 1
b8:
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aI
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	iG = Fn12603(m)
	a = m.M
	if iG != 0 {
		n = bU
		o = bd
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	fx = m.G1
	if be != 0 {
		goto ca
	}
	fy = 30434
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fx + fy
	iH = m.G25
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, fx+59554, b+32)
	a = m.M
	d = 0
	e = bU
	f = bd
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fp + 1
	aL = bQ
	aM = fo
	goto I
cc:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fm + 1
cd:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741824 <= fn {
		aL = bP
		aM = aK
		goto I
	}
	bQ = bP
	fo = aK
	fp = fn
	goto H
G:
	if aJ < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iy = m.G1
	iz = m.G25
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+123429, b)
	a = m.M
	bX = 0
	goto o
aO:
	fi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fi == 2 {
		goto cc
	}
	aJ = fi
	goto G
ce:
	bO = 0
	fj = 267
	if aJ < bO {
		n = bO
		o = fj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	fk = m.G1
	if aJ == 1 {
		goto cf
	}
	fl = 30434
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk + fl
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, fk+59554, b+16)
	a = m.M
	d = 0
	e = bO
	f = fj
	goto a
cf:
	fl = 123923
	goto cg
b9:
	fz = 0
	iK = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	iL = Fn12606(m, iK)
	a = m.M
	if iL < fz {
		d = fz
		e = bT
		f = bd
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto aJ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bf = bT
	bg = be
	goto q
ca:
	fy = 123923
	goto cb
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fD {
		fE = bV
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fD + 1
	iM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fE = iM
ch:
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = fE
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fF {
		fG = bW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fF + 1
	iN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fG = iN
ci:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto j
}
func Fn12808(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn12809(m)
	return a
}
func Fn13508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, eW, b, k, bN, bO, eX, a9, eY, S, bP, bQ, eZ, e0, e1, bR int32
	var v, e2, bS, e3, bT, e4, e5, s, aC, bU, bV, e6, e7, aD, T, bW int32
	var bX, bY, bZ, e8, e9, b0, fa, ba, fb, b1, b2, z, U, V, b3, b4 int32
	var q, b5, b6, b7, b8, b9, ca, cb, cc, fc, fd, cd, ce, cf, aE, cg int32
	var fe, ch, ci, cj, ck, ff, bb, aF, aG, aH, cl, d, aI, W, cm, e int32
	var l, f, fg, fh, cn, fi, bc, co, bd, cp, be, cq, bf, cr, cs, fj int32
	var fk, fl, ct, cu, cv, cw, g, x, cx, fm, fn, cy, cz, aJ, cA, fo int32
	var cB, bg, cC, cD, X, fp, fq, fr, fs, bh, cE, cF, cG, ft, fu, fv int32
	var aK, cH, bi, cI, cJ, cK, bj, Y, Z, cL, cM, o, cN, cO, fw, bk int32
	var A, aa, fx, fy, cP, cQ, cR, cS, cT, i, j, cU, cV, cW, cX, w int32
	var fz, bl, B, fA, cY, bm, cZ, bn, c0, fB, C, n, p, c1, fC, bo int32
	var fD, ab, c2, c3, fE, fF, fG, c4, t, fH, fI, aL, D, c5, c6, c7 int32
	var c8, fJ, c9, bp, fK, da, ac, db, ad, E, dc, dd, r, de, df, dg int32
	var dh, di, dj, dk, aM, dl, fL, fM, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, aN, dy, dz, dA, y, dB, ae, dC, af, dD, c, u int32
	var dE, fN, bq, fO, ag, dF, dG, fP, fQ, fR, dH, h, fS, fT, fU, fV int32
	var dI, fW, dJ, br, dK, dL, bs, dM, fX, dN, bt, dO, fY, ah, dP, bu int32
	var bv, dQ, fZ, dR, bw, R, f0, f1, f2, aO, bx, dS, by, dT, f3, dU int32
	var bz, dV, f4, dW, ai, bA, f5, aP, dX, dY, f6, f7, aQ, dZ, d0, d1 int32
	var d2, d3, d4, bB, aR, d5, d6, d7, d8, aS, d9, ea, eb, ec, ed, ee int32
	var bC, ef, eg, aT, eh, ei, ej, ek, el, aU, em, en, bD, bE, bF, bG int32
	var eo, aV, ep, eq, er, es, et, eu, ev, ew, ex, f8, ey, ez, f9, ga int32
	var gb, bH, bI, aj, ak, al, am, an, ao, ap, eA, eB, F, G, H, I int32
	var J, K, aW, aX, aY, aZ, a0, a1, eC, eD, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, eE, eF, a2, a3, a4, L, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, bJ, eP, eQ, gc, a5, a6, bK, a7, bL, a8, eR, N, O int32
	var P, Q, eS, eT, eU, eV, aA, aB int32
	_, _, _, _ = fs, fv, f7, gb
	bM = 0
	eW = m.G0
	b = eW - 64
	m.G0 = b
	k = m.Env.PyList_New(m, bM)
	a = m.M
	if k != 0 {
		goto au
	}
	bN = m.G1
	Fn13446(m, bN+55541, 71, bN+2870)
	a = m.M
	aA = b
	aB = bM
g:
	m.G0 = aA + 64
	return aB
au:
	bO = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[194])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[195])))
	eY = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a9, eY)
	a = m.M
	if S == 0 {
		goto av
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		v = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bP + 1
	v = S
J:
	e2 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[196])))
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bT == 0 {
		goto aw
	}
	e4 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, v, bS)
	a = m.M
	s = e4
ax:
	if s != 0 {
		goto ay
	}
	aC = 0
	aW = v
	aX = aC
	aY = 72
	aZ = aC
	a0 = aC
	a1 = aC
az:
	eC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eC {
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		goto k
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eD
	if eD != 0 {
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aq = aX
	ar = aY
	as = aZ
	at = a0
	au = a1
k:
	if aq == 0 {
		a2 = ar
		a3 = as
		a4 = at
		L = au
		goto l
	}
	av = aq
	aw = ar
	ax = as
	ay = at
	az = au
K:
	eE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eE {
		a2 = aw
		a3 = ax
		a4 = ay
		L = az
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eF
	if eF != 0 {
		a2 = aw
		a3 = ax
		a4 = ay
		L = az
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	a2 = aw
	a3 = ax
	a4 = ay
	L = az
l:
	if L == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	eI = b
	eJ = k
	eK = a3
	eL = a2
	eM = a4
aA:
	eN = m.G1
	Fn13446(m, eN+55541, eL, eN+2870)
	a = m.M
	eO = eI
	bJ = eJ
	eP = eK
	eQ = eM
aB:
	gc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	a5 = eO
	a6 = 0
	bK = bJ
	a7 = eP
	bL = gc
	a8 = eQ
aC:
	if 1073741823 < bL {
		N = a5
		O = a6
		P = a7
		Q = a8
		goto n
	}
	eR = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eR
	if eR != 0 {
		N = a5
		O = a6
		P = a7
		Q = a8
		goto n
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	N = a5
	O = a6
	P = a7
	Q = a8
n:
	if P == 0 {
		goto o
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eS {
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eT
	if eT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if Q == 0 {
		aA = N
		aB = O
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		aA = N
		aB = O
		goto g
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	if eV != 0 {
		aA = N
		aB = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aA = N
	aB = O
	goto g
c:
	if F == 0 {
		aq = G
		ar = H
		as = I
		at = J
		au = K
		goto k
	}
	aW = F
	aX = G
	aY = H
	aZ = I
	a0 = J
	a1 = K
	goto az
p:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		F = ak
		G = al
		H = am
		I = an
		J = ao
		K = ap
		goto c
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		F = ak
		G = al
		H = am
		I = an
		J = ao
		K = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	F = ak
	G = al
	H = am
	I = an
	J = ao
	K = ap
	goto c
q:
	aj = g
	ak = 0
	al = d
	am = bH
	an = e
	ao = f
	ap = bI
	goto p
L:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	f8 = Fn13510(m)
	a = m.M
	if f8 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ev
	ey = m.G1
	if A != 0 {
		goto aE
	}
	ez = 30434
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey + ez
	f9 = m.G25
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, ey+59554, b+32)
	a = m.M
aD:
	F = A
	G = d
	H = 72
	I = e
	J = f
	K = 0
	goto c
N:
	eo = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = C
	if aV == 0 {
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ep {
		goto r
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eq
	if eq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		goto s
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto t
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if bD == 0 {
		F = bE
		G = d
		H = bF
		I = i
		J = j
		K = bG
		goto c
	}
	aj = bD
	ak = bE
	al = d
	am = bF
	an = i
	ao = j
	ap = bG
	goto p
O:
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < em {
		goto P
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = en
	if en != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	F = eh
	G = el
	H = 72
	I = ei
	J = ej
	K = ek
	goto c
aG:
	aT = 0
	eh = aT
	ei = aT
	ej = aT
	ek = aT
	el = aD
	aU = T
	goto O
Q:
	ef = m.G1
	Fn13446(m, ef+55541, 72, ef+2870)
	a = m.M
	eg = 0
	eO = b
	bJ = k
	eP = eg
	eQ = eg
	goto aB
av:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aH
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bQ, e0)
	a = m.M
	if e1 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bR = Fn13448(m, a9)
	a = m.M
	if bR == 0 {
		goto Q
	}
	v = bR
	goto J
aw:
	e5 = m.Env.PyObject_GetAttr(m, v, bS)
	a = m.M
	s = e5
	goto ax
ay:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e7 = m.G43
	if e6 != e7 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
aK:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	e8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	e9 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[197])))
	if b0 == 0 {
		goto aG
	}
	b2 = b + 52
	z = b0
	U = aD
	V = T
	b3 = 1
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b4 + 1
aM:
	q = m.Env.PyObject_Vectorcall(m, U, b2, b3, z)
	a = m.M
	if V == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	if q != 0 {
		goto aN
	}
	cb = 0
	eI = b
	eJ = k
	eK = cb
	eL = 72
	eM = cb
	goto aA
aO:
	bC = 0
	av = s
	aw = 72
	ax = bC
	ay = bC
	az = bC
	goto K
aI:
	fa = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	fb = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[197])))
	if b1 == ba {
		goto aO
	}
	b2 = b + 56
	z = b1
	U = s
	V = ba
	b3 = -2147483648
	goto aL
aN:
	cc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G20
	if cc == fc {
		goto aP
	}
	fd = m.G21
	if cc != fd {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if cd <= 1073741823 {
		goto aR
	}
	d = q
	aI = 0
	W = 0
v:
	cm = 0
	e = cm
	l = aI
	f = cm
b:
	if W != 0 {
		goto aS
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fg != fh {
		goto aT
	}
	if cn <= l {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(fi+l<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	if co < 1073741824 {
		be = bc
		cq = co
		goto V
	}
	bf = bc
W:
	g = bf
	x = l + 1
aU:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fm = m.G21
	if cx == fm {
		goto aV
	}
	fn = m.G20
	if cx != fn {
		goto aW
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		X = cy
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cA {
		cB = cz
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cA + 1
	fo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fo
aX:
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cC <= 1073741823 {
		cJ = cC
		cK = aJ
		bj = bg
		goto Y
	}
	Y = aJ
	Z = bg
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		i = Y
		j = Z
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cR = g
		cS = Y
		cT = Z
		goto aa
	}
	i = Y
	j = Z
i:
	if e == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto w
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bl = fz
aY:
	B = *(*int32)(unsafe.Add(a, uint32(bl)))
	if B == 0 {
		goto aZ
	}
	fA = m.G5
	if B != fA {
		goto a0
	}
aZ:
	cY = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cY != 0 {
		bl = cY
		goto aY
	}
	bm = 0
	C = bm
	n = bm
	p = bm
a1:
	c1 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[194])))
	bo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[198])))
	fD = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bo, fD)
	a = m.M
	if ab == 0 {
		goto a2
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c2 {
		t = ab
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2 + 1
	t = ab
ab:
	fH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fI = m.G43
	if fH != fI {
		goto a3
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c5 + 1
a4:
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c6 + 1
a5:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		goto ac
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	fJ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[199])))
	if c9 == 0 {
		goto a6
	}
	ac = aL
	db = b + 52
	ad = D
	E = c9
	dc = 2
a7:
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dd + 1
a8:
	r = m.Env.PyObject_Vectorcall(m, ac, db, dc, E)
	a = m.M
	if ad == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dj
	if dj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	if r == 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dk <= aM {
		goto af
	}
	if aM <= dk>>1 {
		goto af
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aM + 1
	fL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(fL+aM<<2))) = r
ba:
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		goto ag
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	if n == 0 {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto A
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if p == 0 {
		e = i
		l = x
		f = j
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		e = i
		l = x
		f = j
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		e = i
		l = x
		f = j
		goto b
	}
bb:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = i
	l = x
	f = j
	goto b
ah:
	if 1073741823 < bb {
		d = aF
		aI = aG
		W = aH
		goto v
	}
	cl = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		d = aF
		aI = aG
		W = aH
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = aF
	aI = aG
	W = aH
	goto v
aQ:
	aE = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aE != 0 {
		goto bc
	}
	cg = 0
	ci = cg
	cj = cg
bd:
	ck = 0
	aj = q
	ak = ck
	al = ci
	am = 72
	an = 0
	ao = cj
	ap = ck
	goto p
aR:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	cf = 0
	bb = ce
	aF = q
	aG = cf
	aH = cf
	goto ah
be:
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	bb = ff
	aF = aE
	aG = -1
	aH = ch
	goto ah
bc:
	fe = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if ch != 0 {
		goto be
	}
	ci = aE
	cj = 0
	goto bd
h:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if cv <= 1073741823 {
		goto bf
	}
	N = b
	O = k
	P = e
	Q = f
	goto n
aS:
	cr = m.T0[W].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cr != 0 {
		g = cr
		x = l
		goto aU
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto h
	}
	fj = m.G22
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn13506(m, cs, fk)
	a = m.M
	if fl != 0 {
		goto bg
	}
	av = d
	aw = 72
	ax = e
	ay = f
	az = 0
	goto K
V:
	*(*int32)(unsafe.Add(a, uint32(be))) = cq + 1
	bf = be
	goto W
aT:
	if cn <= l {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cp {
		bf = bd
		goto W
	}
	be = bd
	cq = cp
	goto V
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bf:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	a5 = b
	a6 = k
	bK = k
	a7 = e
	bL = cw
	a8 = f
	goto aC
aa:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	i = cS
	j = cT
	goto i
bh:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	fw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	A = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if A != 0 {
		goto bi
	}
	ev = 0
	goto L
ak:
	bH = 72
	bI = 0
	goto q
aW:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bh
	}
	goto ak
Y:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cJ + 1
	Y = cK
	Z = bj
	goto Z
bj:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cH + 1
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cI {
		Y = aK
		Z = bi
		goto Z
	}
	cJ = cI
	cK = aK
	bj = bi
	goto Y
X:
	if X < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fp = m.G1
	fq = m.G25
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, fp+123429, b)
	a = m.M
	goto ak
aV:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto bj
	}
	X = cD
	goto X
bl:
	bh = 0
	cE = 72
	if X < bh {
		bH = cE
		bI = bh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cF = m.G1
	if X != 0 {
		goto bm
	}
	cG = 30434
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + cG
	ft = m.G25
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, cF+59554, b+16)
	a = m.M
	bH = cE
	bI = bh
	goto q
bm:
	cG = 123923
	goto bn
bi:
	aa = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aa == 0 {
		ev = 1
		goto L
	}
	fx = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fy = Fn13509(m, fx)
	a = m.M
	if !(0 <= fy) {
		eh = A
		ei = e
		ej = f
		ek = o
		el = d
		aU = aa
		goto O
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cP {
		i = A
		j = aa
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ
	if cQ != 0 {
		i = A
		j = aa
		goto i
	}
	cR = o
	cS = A
	cT = aa
	goto aa
a0:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ + 1
bo:
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c0 + 1
bp:
	fB = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	n = bn
	p = fB
	goto a1
a:
	y = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = 0
	if y != 0 {
		goto bq
	}
	dB = 0
	c = dB
	u = dB
B:
	dE = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[194])))
	bq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[200])))
	fO = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bq, fO)
	a = m.M
	if ag == 0 {
		goto br
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dF {
		h = ag
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dF + 1
	h = ag
al:
	if c == h {
		aP = 1
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+84))
	if -1 < fT {
		goto C
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fU&64 == 0 {
		goto C
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(fV)+84))
	if -1 < dI {
		goto am
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if fW&64 == 0 {
		goto am
	}
	dJ = 1
	if c == h {
		ah = dJ
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if br == 0 {
		goto bs
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if dL < 1 {
		ah = dK
		goto d
	}
	bs = br + 16
	dM = dL
bt:
	fX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fX == h {
		goto bu
	}
	dN = dM + -1
	if dN == 0 {
		ah = dK
		goto d
	}
	bs = bs + 4
	dM = dN
	goto bt
a2:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bv
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, c3, fF)
	a = m.M
	if fG == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	c4 = Fn13448(m, bo)
	a = m.M
	if c4 == 0 {
		goto a
	}
	t = c4
	goto ab
an:
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	goto a
ao:
	dy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dz
	if dz != 0 {
		goto a
	}
	dA = aN
	goto an
a6:
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	aN = aL
	goto ao
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	fK = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[199])))
	if da == bp {
		aN = t
		goto ao
	}
	ac = t
	db = b + 56
	ad = bp
	E = da
	dc = -2147483647
	goto a7
bw:
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dv
	if dv == 0 {
		dA = r
		goto an
	}
	goto a
af:
	fM = m.Env.PyList_Append(m, k, r)
	a = m.M
	if fM == -1 {
		goto bw
	}
	goto ba
bq:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dC + 1
bx:
	af = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if af == 0 {
		c = ae
		u = 0
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		c = ae
		u = af
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dD + 1
	c = ae
	u = af
	goto B
br:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto by
	}
	fP = m.G11
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, dG, fQ)
	a = m.M
	if fR == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dH = Fn13448(m, bq)
	a = m.M
	if dH != 0 {
		h = dH
		goto al
	}
bz:
	bD = c
	bE = y
	bF = 75
	bG = u
	goto N
j:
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
	if y == 0 {
		goto ar
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if f6 == u {
		goto ar
	}
	f7 = m.Env.PyException_SetTraceback(m, y, u)
	a = m.M
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = y
	if aQ == 0 {
		goto D
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto F
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if aP != 0 {
		goto bA
	}
	bB = 0
	bD = bB
	bE = bB
	bF = 74
	bG = bB
	goto N
C:
	f5 = m.Env.PyErr_GivenExceptionMatches(m, c, h)
	a = m.M
	aP = f5
	goto j
am:
	if dI&67108864 == 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bu {
		goto bB
	}
	bA = 0
as:
	aP = bA
	goto j
at:
	aP = dP
	goto j
d:
	dP = ah
	goto at
bs:
	bt = c
bC:
	if bt == 0 {
		goto bD
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dO != h {
		bt = dO
		goto bC
	}
	ah = dJ
	goto d
bu:
	dP = 1
	goto at
bD:
	fY = m.G14
	ah = base.B2i32(h == fY)
	goto d
bB:
	bv = h + 16
	dQ = bu
bE:
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if c == fZ {
		goto bF
	}
	dR = dQ + -1
	if dR != 0 {
		bv = bv + 4
		dQ = dR
		goto bE
	}
	bw = 0
bG:
	R = *(*int32)(unsafe.Add(a, uint32(h+16+bw<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+84))
	if -1 < f1 {
		goto e
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if f2&64 == 0 {
		goto e
	}
	aO = 1
	if c == R {
		ai = aO
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bx == 0 {
		goto bH
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dS < 1 {
		goto e
	}
	by = bx + 16
	dT = dS
bI:
	f3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if f3 == R {
		ai = aO
		goto f
	}
	dU = dT + -1
	if dU == 0 {
		goto e
	}
	by = by + 4
	dT = dU
	goto bI
bF:
	bA = 1
	goto as
f:
	bA = ai
	goto as
bJ:
	ai = 0
	goto f
e:
	dW = bw + 1
	if dW != bu {
		bw = dW
		goto bG
	}
	goto bJ
bH:
	bz = c
bK:
	if bz == 0 {
		goto bL
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dV != R {
		bz = dV
		goto bK
	}
	ai = aO
	goto f
bL:
	f4 = m.G14
	if R == f4 {
		ai = aO
		goto f
	}
	goto e
bA:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+88))
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = d5
	if aR == d5 {
		goto G
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = C
	if aS == 0 {
		goto H
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d9 {
		goto H
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ea
	if ea != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eb {
		goto I
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ec
	if ec != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	if p == 0 {
		e = i
		l = x
		f = j
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		e = i
		l = x
		f = j
		goto b
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		e = i
		l = x
		f = j
		goto b
	}
	goto bb
aE:
	ez = 123923
	goto aF
}
func Fn13766(m *base.Module) int32 {
	a := m.M
	var b3, b, aA, c, ae, b4, b5, b6, b7, b8, aB, w, b9, ca, cb, cc int32
	var cd, ce, aC, q, cf, cg, ch, ci, cj, ck, cl, cm, aD, F, cn, co int32
	var cp, cq, cr, cs, aE, x, ct, cu, cv, cw, cx, cy, cz, aF, G, cA int32
	var cB, cC, cD, cE, cF, aG, r, cG, cH, cI, cJ, cK, cL, cM, cN, aH int32
	var H, cO, cP, cQ, cR, cS, cT, aI, s, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, aJ, I, c2, c3, c4, c5, c6, c7, aK, af, c8, c9, da, db, dc int32
	var aL, k, dd, de, df, dg, dh, di, dj, dk, dl, aM, J, dm, dn, do int32
	var dp, dq, dr, aN, K, ds, dt, du, dv, dw, dx, aO, ag, dy, dz, dA int32
	var dB, dC, aP, L, dD, dE, dF, dG, dH, dI, aQ, y, dJ, dK, dL, dM int32
	var dN, dO, dP, aR, z, dQ, dR, dS, dT, dU, dV, dW, aS, A, dX, dY int32
	var dZ, d0, d1, d2, d3, aT, i, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, aU, ah, ee, ef, eg, eh, ei, aV, ai, ej, ek, el, em, en, aW int32
	var d, eo, ep, eq, er, es, aX, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var aY, B, eC, eD, eE, eF, eG, eH, eI, aZ, aj, eJ, eK, eL, eM, eN int32
	var a0, N, eO, eP, eQ, eR, eS, eT, a1, ak, eU, eV, eW, eX, eY, a2 int32
	var C, eZ, e0, e1, e2, e3, e4, a3, O, e5, e6, e7, e8, e9, fa, a4 int32
	var P, fb, fc, fd, fe, ff, fg, a5, al, fh, fi, fj, fk, fl, a6, f int32
	var fm, fn, fo, a7, a8, a9, ba, fp, fq, fr, fs, bb, am, ft, fu, fv int32
	var fw, fx, bc, g, fy, fz, fA, bd, be, bf, bg, fB, fC, fD, fE, bh int32
	var l, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bi, an, fO, fP, fQ, fR int32
	var fS, bj, ao, fT, fU, fV, fW, fX, bk, n, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, bl, Q, f7, bm, f8, f9, ga, gb, bn, R, gc, bo, gd int32
	var ge, gf, gg, bp, S, gh, gi, gj, gk, gl, gm, bq, ap, gn, gp, gq int32
	var gr, gs, br, T, gt, gu, gv, gw, gx, gy, bs, U, gz, gA, gB, gC int32
	var gD, gE, bt, V, gF, gG, gH, gI, gJ, gK, bu, aq, gL, gM, gN, gO int32
	var gP, bv, D, gQ, gR, gS, gT, gU, gV, bw, W, gW, gX, gY, gZ, g0 int32
	var g1, bx, ar, g2, g3, g4, g5, g6, by, o, g7, g8, g9, ha, hb, hc int32
	var hd, he, bz, h, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, bA int32
	var t, hq, hr, hs, bB, ht, hu, hv, hw, bC, as, hx, hy, hz, hA, hB int32
	var bD, X, hC, hD, hE, hF, hG, hH, bE, Y, hI, hJ, hK, hL, hM, bF int32
	var j, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, bG, u, hX, bH, hY int32
	var hZ, h0, h1, h2, h3, bI, E, h4, h5, h6, h7, h8, h9, ia, bJ, at int32
	var ib, ic, id, ie, ig, bK, e, ih, ii, ij, ik, il, bL, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, bM, au, iw, ix, iy, iz, iA, bN, v int32
	var iB, iC, iD, bO, iE, iF, iG, iH, bP, Z, iI, iJ, iK, iL, iM, bQ int32
	var p, iN, iO, iP, iQ, iR, iS, iT, iU, iV, bR, aa, iW, iX, iY, iZ int32
	var i0, i1, bS, av, i2, i3, i4, i5, i6, bT, ab, i7, i8, i9, ja, jb int32
	var jc, bU, ac, jd, je, jf, jg, jh, ji, bV, aw, jj, jk, jl, jm, jn int32
	var bW, ad, jo, jp, jq, jr, js, jt, bX, bY, bZ, ay, b0, az, b1, b2 int32
	var ax int32
	var ju, jv, jw, jx, jy, jz, jA int64
	b3 = m.G0
	b = b3 - 352
	m.G0 = b
	aA = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ax = aA
		goto b
	}
	ae = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[203])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[204])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[205])))
	aB = Fn13807(m, b+284, b+288, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[206]))) = aB
	if aB == 0 {
		goto a
	}
	w = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b9
	ju = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = ju
	ca = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	aC = Fn13807(m, b+280, b+288, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212]))) = aC
	if aC == 0 {
		goto a
	}
	q = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218])))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	aD = Fn13807(m, b+276, b+288, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220]))) = aD
	if aD == 0 {
		goto a
	}
	F = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[222])))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[219])))
	aE = Fn13807(m, b+272, b+288, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	cy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	aF = Fn13807(m, b+268, b+288, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[227]))) = aF
	if aF == 0 {
		goto a
	}
	G = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[203])))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[229])))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[230])))
	aG = Fn13807(m, b+264, b+288, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[231]))) = aG
	if aG == 0 {
		goto a
	}
	r = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	aH = Fn13807(m, b+260, b+288, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[233]))) = aH
	if aH == 0 {
		goto a
	}
	H = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[203])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[222])))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[219])))
	aI = Fn13807(m, b+256, b+288, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[235]))) = aI
	if aI == 0 {
		goto a
	}
	s = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[203])))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[225])))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
	aJ = Fn13807(m, b+252, b+288, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237]))) = aJ
	if aJ == 0 {
		goto a
	}
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[229])))
	c7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[219])))
	aK = Fn13807(m, b+248, b+288, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[239]))) = aK
	if aK == 0 {
		goto a
	}
	af = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[203])))
	db = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[205])))
	aL = Fn13807(m, b+244, b+288, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[241]))) = aL
	if aL == 0 {
		goto a
	}
	k = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = de
	df = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	aM = Fn13807(m, b+240, b+288, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[245]))) = aM
	if aM == 0 {
		goto a
	}
	J = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[203])))
	dq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[247])))
	dr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[248])))
	aN = Fn13807(m, b+236, b+288, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[249]))) = aN
	if aN == 0 {
		goto a
	}
	K = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[203])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[247])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	aO = Fn13807(m, b+232, b+288, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252]))) = aO
	if aO == 0 {
		goto a
	}
	ag = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[203])))
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[204])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[205])))
	aP = Fn13807(m, b+228, b+288, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[254]))) = aP
	if aP == 0 {
		goto a
	}
	L = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[203])))
	dH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[210])))
	dI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[205])))
	aQ = Fn13807(m, b+224, b+288, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[257]))) = aQ
	if aQ == 0 {
		goto a
	}
	y = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261])))
	aR = Fn13807(m, b+220, b+288, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[262]))) = aR
	if aR == 0 {
		goto a
	}
	z = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[267])))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	aS = Fn13807(m, b+216, b+288, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[269]))) = aS
	if aS == 0 {
		goto a
	}
	A = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[260])))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[271])))
	aT = Fn13807(m, b+212, b+288, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[272]))) = aT
	if aT == 0 {
		goto a
	}
	i = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	ec = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	ed = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	aU = Fn13807(m, b+208, b+288, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280]))) = aU
	if aU == 0 {
		goto a
	}
	ah = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[203])))
	eh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[282])))
	ei = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[205])))
	aV = Fn13807(m, b+204, b+288, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[283]))) = aV
	if aV == 0 {
		goto a
	}
	ai = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[203])))
	em = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[204])))
	en = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[205])))
	aW = Fn13807(m, b+200, b+288, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[285]))) = aW
	if aW == 0 {
		goto a
	}
	d = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = es
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aX
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ev
	jv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jv
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	aY = Fn13807(m, b+196, b+288, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295]))) = aY
	if aY == 0 {
		goto a
	}
	B = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
	eH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	eI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268])))
	aZ = Fn13807(m, b+192, b+288, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[297]))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[203])))
	eM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[204])))
	eN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[205])))
	a0 = Fn13807(m, b+188, b+288, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[299]))) = a0
	if a0 == 0 {
		goto a
	}
	N = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[203])))
	eS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210])))
	eT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[205])))
	a1 = Fn13807(m, b+184, b+288, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[302]))) = a1
	if a1 == 0 {
		goto a
	}
	ak = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[203])))
	eX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[304])))
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[305])))
	a2 = Fn13807(m, b+180, b+288, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[306]))) = a2
	if a2 == 0 {
		goto a
	}
	C = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eZ
	jw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = jw
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[308])))
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[309])))
	a3 = Fn13807(m, b+176, b+288, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[310]))) = a3
	if a3 == 0 {
		goto a
	}
	O = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[203])))
	e9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[313])))
	fa = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[314])))
	a4 = Fn13807(m, b+172, b+288, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[315]))) = a4
	if a4 == 0 {
		goto a
	}
	P = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[203])))
	ff = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[313])))
	fg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[317])))
	a5 = Fn13807(m, b+168, b+288, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[318]))) = a5
	if a5 == 0 {
		goto a
	}
	al = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[203])))
	fk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[320])))
	fl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[321])))
	a6 = Fn13807(m, b+164, b+288, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[322]))) = a6
	if a6 == 0 {
		goto a
	}
	f = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fo
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ba
	fp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326])))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327])))
	bb = Fn13807(m, b+160, b+288, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[328]))) = bb
	if bb == 0 {
		goto a
	}
	am = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[203])))
	fw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[320])))
	fx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[309])))
	bc = Fn13807(m, b+156, b+288, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[330]))) = bc
	if bc == 0 {
		goto a
	}
	g = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fA
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bg
	fB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	fD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	fE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[332])))
	bh = Fn13807(m, b+152, b+288, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[333]))) = bh
	if bh == 0 {
		goto a
	}
	l = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	fM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[336])))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[337])))
	bi = Fn13807(m, b+148, b+288, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[338]))) = bi
	if bi == 0 {
		goto a
	}
	an = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[203])))
	fR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[320])))
	fS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[340])))
	bj = Fn13807(m, b+144, b+288, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[341]))) = bj
	if bj == 0 {
		goto a
	}
	ao = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[203])))
	fW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[304])))
	fX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[343])))
	bk = Fn13807(m, b+140, b+288, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[344]))) = bk
	if bk == 0 {
		goto a
	}
	n = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308])))
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[346])))
	bl = Fn13807(m, b+136, b+288, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[347]))) = bl
	if bl == 0 {
		goto a
	}
	Q = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f7
	bm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bm
	f8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[203])))
	ga = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[349])))
	gb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[350])))
	bn = Fn13807(m, b+132, b+288, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[351]))) = bn
	if bn == 0 {
		goto a
	}
	R = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gc
	bo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bo
	gd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[203])))
	gf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[353])))
	gg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[350])))
	bp = Fn13807(m, b+128, b+288, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[354]))) = bp
	if bp == 0 {
		goto a
	}
	S = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[203])))
	gl = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[336])))
	gm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[357])))
	bq = Fn13807(m, b+124, b+288, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[358]))) = bq
	if bq == 0 {
		goto a
	}
	ap = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[203])))
	gr = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[304])))
	gs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[360])))
	br = Fn13807(m, b+120, b+288, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[361]))) = br
	if br == 0 {
		goto a
	}
	T = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[203])))
	gx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[308])))
	gy = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[363])))
	bs = Fn13807(m, b+116, b+288, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[364]))) = bs
	if bs == 0 {
		goto a
	}
	U = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[203])))
	gD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[336])))
	gE = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[357])))
	bt = Fn13807(m, b+112, b+288, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[366]))) = bt
	if bt == 0 {
		goto a
	}
	V = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[203])))
	gJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[336])))
	gK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[369])))
	bu = Fn13807(m, b+108, b+288, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[370]))) = bu
	if bu == 0 {
		goto a
	}
	aq = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[203])))
	gO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[304])))
	gP = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[372])))
	bv = Fn13807(m, b+104, b+288, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[373]))) = bv
	if bv == 0 {
		goto a
	}
	D = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gR
	jx = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jx
	gS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[203])))
	gU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[308])))
	gV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[377])))
	bw = Fn13807(m, b+100, b+288, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[378]))) = bw
	if bw == 0 {
		goto a
	}
	W = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[203])))
	g0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[336])))
	g1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[381])))
	bx = Fn13807(m, b+96, b+288, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[382]))) = bx
	if bx == 0 {
		goto a
	}
	ar = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[203])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[304])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[211])))
	by = Fn13807(m, b+92, b+288, g4, g5, g6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[384]))) = by
	if by == 0 {
		goto a
	}
	o = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g8
	jy = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jy
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	hd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	he = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[388])))
	bz = Fn13807(m, b+88, b+288, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[389]))) = bz
	if bz == 0 {
		goto a
	}
	h = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	hn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[396])))
	ho = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[397])))
	hp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hp
	bA = Fn13807(m, b+84, b+288, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399]))) = bA
	if bA == 0 {
		goto a
	}
	t = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hs
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bB
	ht = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203])))
	hv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[402])))
	hw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[403])))
	bC = Fn13807(m, b+80, b+288, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[404]))) = bC
	if bC == 0 {
		goto a
	}
	as = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[203])))
	hA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[336])))
	hB = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[406])))
	bD = Fn13807(m, b+76, b+288, hz, hA, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[407]))) = bD
	if bD == 0 {
		goto a
	}
	X = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[203])))
	hG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[410])))
	hH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[411])))
	bE = Fn13807(m, b+72, b+288, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[412]))) = bE
	if bE == 0 {
		goto a
	}
	Y = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hI
	jz = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = jz
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[203])))
	hL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[415])))
	hM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[416])))
	bF = Fn13807(m, b+68, b+288, hK, hL, hM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[417]))) = bF
	if bF == 0 {
		goto a
	}
	j = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[419])))
	hW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[420])))
	bG = Fn13807(m, b+64, b+288, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[421]))) = bG
	if bG == 0 {
		goto a
	}
	u = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hX
	bH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bH
	hY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203])))
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[423])))
	bI = Fn13807(m, b+60, b+288, h2, bH, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[424]))) = bI
	if bI == 0 {
		goto a
	}
	E = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	h9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[426])))
	ia = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[427])))
	bJ = Fn13807(m, b+56, b+288, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[428]))) = bJ
	if bJ == 0 {
		goto a
	}
	at = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[203])))
	ie = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[304])))
	ig = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[430])))
	bK = Fn13807(m, b+52, b+288, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[431]))) = bK
	if bK == 0 {
		goto a
	}
	e = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = il
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bL
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = is
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	iv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[433])))
	bM = Fn13807(m, b+48, b+288, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[434]))) = bM
	if bM == 0 {
		goto a
	}
	au = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[203])))
	iz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[436])))
	iA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[437])))
	bN = Fn13807(m, b+44, b+288, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[438]))) = bN
	if bN == 0 {
		goto a
	}
	v = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iD
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bO
	iE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	iG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[440])))
	iH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[441])))
	bP = Fn13807(m, b+40, b+288, iF, iG, iH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[442]))) = bP
	if bP == 0 {
		goto a
	}
	Z = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iI
	jA = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = jA
	iJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[203])))
	iL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[444])))
	iM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[445])))
	bQ = Fn13807(m, b+36, b+288, iK, iL, iM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[446]))) = bQ
	if bQ == 0 {
		goto a
	}
	p = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	iU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[448])))
	iV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[449])))
	bR = Fn13807(m, b+32, b+288, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[450]))) = bR
	if bR == 0 {
		goto a
	}
	aa = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[203])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[336])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[453])))
	bS = Fn13807(m, b+28, b+288, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[454]))) = bS
	if bS == 0 {
		goto a
	}
	av = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[203])))
	i5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[304])))
	i6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[360])))
	bT = Fn13807(m, b+24, b+288, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[456]))) = bT
	if bT == 0 {
		goto a
	}
	ab = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[203])))
	jb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[308])))
	jc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[211])))
	bU = Fn13807(m, b+20, b+288, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[458]))) = bU
	if bU == 0 {
		goto a
	}
	ac = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[203])))
	jh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[336])))
	ji = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[461])))
	bV = Fn13807(m, b+16, b+288, jg, jh, ji, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[462]))) = bV
	if bV == 0 {
		goto a
	}
	aw = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[203])))
	jm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[304])))
	jn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[464])))
	bW = Fn13807(m, b+12, b+288, jl, jm, jn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[465]))) = bW
	if bW == 0 {
		goto a
	}
	ad = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[203])))
	js = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[308])))
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[467])))
	bX = Fn13807(m, b+8, b+288, jr, js, jt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[468]))) = bX
	if bX == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		ax = 0
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	ay = 0
	if bZ == ay {
		b2 = ay
		goto c
	}
	ax = ay
b:
	m.G0 = b + 352
	return ax
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = b2
	goto b
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		ax = aA
		goto b
	}
	az = -1
	b1 = b0 + az
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		ax = az
		goto b
	}
	b2 = az
	goto c
}
