//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p45"
	"unsafe"
)

func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, hQ, b, cU, bb, cV, bW, cW, bX, cX, bY, cY, bZ, hR, hS, b0 int32
	var cZ, b1, c0, b2, c1, bc, hT, hU, hV, b3, hW, hX, c2, c3, b4, b5 int32
	var hY, b6, b7, ac, ad, hZ, h0, h1, h2, c4, c, c5, b8, i, h3, c6 int32
	var h4, c7, h5, h6, t, h7, h8, h9, ia, c8, c9, da, db, dc, dd, ib int32
	var b9, ic, av, de, df, id, ie, ig, dg, C, ih, ii, ca, cb, dh, di int32
	var dj, dk, ae, aw, dl, dm, dn, do, dp, dq, dr, ij, ik, il, im, ds int32
	var dt, du, dv, in, cc, io, ax, dw, dx, ip, iq, ir, dy, x, is, dz int32
	var it, dA, iu, iv, af, bd, iw, ix, cd, ce, dB, dC, dD, dE, ag, dF int32
	var dG, ay, iy, iz, dH, dI, dJ, dK, dL, dM, dN, iA, dO, iB, dP, iC int32
	var iD, H, dQ, dR, dS, dT, dU, iE, cf, iF, az, dV, dW, iG, iH, iI int32
	var dX, r, iJ, dY, iK, dZ, iL, iM, E, d0, iN, d1, iO, d2, iP, iQ int32
	var D, d3, cg, iR, d4, iS, d5, iT, iU, I, d6, d7, d8, d9, ch, ah int32
	var ea, eb, iV, iW, ai, aA, ec, ed, ci, aB, ee, ef, eg, eh, iX, iY int32
	var cj, ck, ei, ej, ek, el, em, aj, aC, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, iZ, ex, i0, ey, i1, i2, J, ez, eA, eB, K, i3, eC int32
	var i4, eD, i5, i6, L, eE, eF, be, bf, bg, bh, ak, cl, eG, eH, eI int32
	var eJ, eK, u, cm, eL, eM, bi, i7, i8, eN, eO, i9, cn, ja, aD, eP int32
	var eQ, jb, jc, jd, eR, v, je, eS, jf, eT, jg, jh, N, eU, eV, eW int32
	var eX, ji, jj, eY, co, jk, eZ, e0, jl, jm, jn, jo, jp, jq, jr, js int32
	var e1, e2, jt, y, cp, ju, jv, cq, cr, e3, e4, e5, e6, aE, e7, al int32
	var e8, jw, jx, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, jy, cs int32
	var fk, jz, jA, fl, fm, fn, d, g, jB, fo, jC, fp, jD, jE, z, fq int32
	var fr, fs, ft, jF, jG, jH, jI, e, fu, fv, fw, fx, fy, aF, fz, fA int32
	var fB, jJ, jK, aG, aH, fC, fD, ct, cu, fE, fF, F, O, bj, bk, f int32
	var fG, fH, fI, fJ, fK, jL, fL, jM, fM, jN, jO, A, fN, cv, jP, cw int32
	var fO, fP, aI, jQ, j, fQ, fR, fS, fT, jR, jS, jT, jU, fU, fV, cx int32
	var jV, jW, jX, jY, jZ, fW, P, fX, j0, cy, fY, j1, j2, h, j3, fZ int32
	var f0, j4, j5, j6, j7, f1, j8, cz, j9, ka, f2, kb, kc, Q, f3, kd int32
	var ke, f4, w, am, cA, f5, f6, f7, kf, kg, kh, ki, kj, kk, kl, km int32
	var f8, f9, kn, an, ao, ga, gb, gc, gd, ge, gf, gg, gh, aJ, s, gi int32
	var gj, ko, kp, gk, gl, gm, cB, kq, cC, bl, gn, ap, gp, gq, G, gr int32
	var kr, cD, ks, aK, gs, gt, kt, ku, kv, gu, B, kw, gv, kx, gw, ky int32
	var kz, aq, kA, kB, cE, cF, gx, gy, gz, gA, ar, gB, gC, aL, gD, gE int32
	var gF, gG, gH, gI, gJ, R, S, T, U, V, W, X, gK, gL, bm, bn int32
	var bo, bp, gM, gN, gO, gP, gQ, gR, gS, gT, bq, br, aM, bs, bt, bu int32
	var bv, bw, bx, gU, gV, Y, gW, gX, gY, gZ, g0, g1, g2, g3, g4, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, aN, cO, cP, g5, g6, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var g7, g8, aY, aZ, Z, a0, a1, a2, a3, a4, aa, g9, ha, hb, hc, bI int32
	var bJ, bK, bL, bM, bN, bO, hd, he, hf, hg, hh, hi, hj, hk, hl, as int32
	var hm, hn, cQ, k, l, n, o, p, q, ho, cR, a5, cS, a6, a7, a8 int32
	var hp, hq, hr, hs, ht, hu, hv, hw, at, au, hx, hy, ab, bP, hz, hA int32
	var bQ, hB, hC, bR, hD, hE, a9, bS, kC, kD, kE, bT, hF, hG, bU, hH int32
	var hI, bV, hJ, hK, hL, ba int32
	var kF, kG, kH, kI, hM, hN, kJ, kK, hO, hP int64
	var kL, kM, kN float64
	_, _, _ = hV, jZ, kE
	cT = 0
	hQ = m.G0
	b = hQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cU = m.G1
	kF = *(*int64)(unsafe.Add(a, uint32(cU)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kG
	if l3 == cT {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb < 0 {
		goto h
	}
	if bb == 0 {
		goto S
	}
	cV = l1 + l2<<2
	switch l2 {
	case 0:
		goto a5
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc + 82963
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc + 30796
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bc+124823, b+16)
	a = m.M
i:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bU == 0 {
		goto o
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hH {
		goto o
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hI
	if hI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
o:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bV == 0 {
		goto p
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hJ {
		goto p
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hK
	if hK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
p:
	hL = m.G1
	Fn389(m, hL+82944, 2676, hL+2451)
	a = m.M
	ba = 0
j:
	m.G0 = b + 112
	return ba
h:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bT == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hF {
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hG
	if hG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS + 82963
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS + 30796
	kC = m.G10
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bS+124823, b+48)
	a = m.M
	goto h
a8:
	a9 = ad + 2
	goto b
a9:
	a9 = ad + 3
	goto b
ba:
	a9 = l2 + b5
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h3 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[2])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if c7 == 0 {
		goto bc
	}
	h5 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	t = h5
bd:
	if t != 0 {
		goto be
	}
	as = 2687
c:
	hm = 0
	hn = as
bf:
	cQ = 0
	k = c
	l = hm
	n = cQ
	o = cQ
	p = hn
	q = cQ
a:
	ho = m.G1
	Fn389(m, ho+82944, p, ho+2451)
	a = m.M
	cR = k
	a5 = l
	cS = 0
	a6 = n
	a7 = o
	a8 = q
bg:
	if a6 == 0 {
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hp {
		goto q
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hq
	if hq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	if a5 == 0 {
		goto r
	}
	hr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hr {
		goto r
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hs
	if hs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	if a8 == 0 {
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ht {
		goto s
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hu
	if hu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
s:
	if a7 == 0 {
		goto t
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hv {
		goto t
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hw
	if hw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	if cR == 0 {
		ab = cS
		goto u
	}
	at = cR
	au = cS
v:
	hx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hx {
		ab = au
		goto u
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hy
	if hy != 0 {
		ab = au
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ab = au
u:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP == 0 {
		goto w
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hz {
		goto w
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hA
	if hA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bQ == 0 {
		goto x
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hB {
		goto x
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hC
	if hC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
x:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bR == 0 {
		ba = ab
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hD {
		ba = ab
		goto j
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hE
	if hE != 0 {
		ba = ab
		goto j
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	ba = ab
	goto j
V:
	c2 = 3
	c3 = l2 & c2
	if c3 == c2 {
		b7 = l2
		goto bh
	}
	b4 = b + 80 + l2<<2
	b5 = 0
bi:
	hY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hY == 0 {
		goto ba
	}
	b6 = b5 + 1
	if c3^b6 != 3 {
		b4 = b4 + 4
		b5 = b6
		goto bi
	}
	b7 = l2 + b6
bh:
	if uint32(l2) < 3 {
		goto k
	}
	ac = b + 80 + b7<<2
	ad = b7
bj:
	hZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hZ == 0 {
		a9 = ad
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if h0 != 0 {
		goto bk
	}
	a9 = ad + 1
	goto b
a5:
	b3 = 0
	hW = m.G1
	hX = Fn526(m, l3, cV, b+96, b3, b+80, l2, bb, hW+82963, b3)
	a = m.M
	if hX < b3 {
		goto h
	}
	goto V
S:
	if l2 != 3 {
		goto a7
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cZ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c1 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	goto k
T:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cY + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = 0
	hR = m.G1
	hS = Fn526(m, l3, cV, b+96, bZ, b+80, l2, bb, hR+82963, bZ)
	a = m.M
	if hS < bZ {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto V
U:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	goto T
a6:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	goto U
bk:
	h1 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if h1 == 0 {
		goto a8
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if h2 == 0 {
		goto a9
	}
	c4 = ad + 4
	if c4 != 3 {
		ac = ac + 16
		ad = c4
		goto bj
	}
	goto k
bc:
	h6 = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	t = h6
	goto bd
be:
	h7 = m.G31
	if t == h7 {
		goto W
	}
	h8 = m.G30
	if t == h8 {
		goto W
	}
	h9 = m.G5
	if t != h9 {
		goto br
	}
W:
	ia = m.G31
	da = base.B2i32(t == ia)
bs:
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto X
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	if da == 0 {
		goto bt
	}
	dd = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[4])))
	ic = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, ib, b9, ic)
	a = m.M
	if av == 0 {
		goto bu
	}
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < de {
		C = av
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = de + 1
	C = av
Y:
	ih = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ii = m.G43
	if ih == ii {
		goto bv
	}
	ae = 0
	aw = C
	dl = b + 100
	dm = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	dn = Fn400(m, aw, dl, dm)
	a = m.M
	if ae == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	dq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dq {
		goto Z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr
	if dr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Z:
	if dn != 0 {
		at = c
		au = dn
		goto v
	}
aa:
	as = 2688
	goto c
z:
	as = 2690
	goto c
A:
	as = 2694
	goto c
ab:
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
	k = hf
	l = hg
	n = hh
	o = hi
	p = hj
	q = hl
	goto a
ac:
	hd = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hd {
		k = bI
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bO
		goto a
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = he
	if he != 0 {
		k = bI
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bO
		goto a
	}
	hf = bI
	hg = bJ
	hh = bK
	hi = bL
	hj = bM
	hk = bN
	hl = bO
	goto ab
l:
	if aa == 0 {
		goto B
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g9 {
		goto B
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ha
	if ha != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if Z == 0 {
		goto C
	}
	hb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hb {
		goto C
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hc
	if hc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if a3 == 0 {
		k = aY
		l = aZ
		n = a0
		o = a1
		p = a2
		q = a4
		goto a
	}
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	goto ac
D:
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		aY = aO
		aZ = aP
		Z = aR
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		aa = aX
		goto l
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		aY = aO
		aZ = aP
		Z = aR
		a0 = aS
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		aa = aX
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aY = aO
	aZ = aP
	Z = aR
	a0 = aS
	a1 = aT
	a2 = aU
	a3 = aV
	a4 = aW
	aa = aX
	goto l
E:
	if bA == 0 {
		aY = by
		aZ = bz
		Z = bB
		a0 = bC
		a1 = bD
		a2 = bE
		a3 = bF
		a4 = bG
		aa = bH
		goto l
	}
	aO = by
	aP = bz
	aQ = bA
	aR = bB
	aS = bC
	aT = bD
	aU = bE
	aV = bF
	aW = bG
	aX = bH
	goto D
F:
	g5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g5 {
		goto ad
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = g6
	if g6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ad:
	by = cG
	bz = cH
	bA = cJ
	bB = cI
	bC = cK
	bD = cL
	bE = cM
	bF = cP
	bG = cN
	bH = cO
	goto E
ae:
	g4 = 0
	cG = c
	cH = gZ
	cI = g0
	cJ = r
	cK = g4
	cL = g1
	cM = d3
	cN = g2
	aN = E
	cO = g3
	cP = g4
	goto F
af:
	gY = 0
	gZ = gW
	g0 = gX
	g1 = gY
	g2 = gY
	g3 = D
	goto ae
ag:
	as = 2699
	goto c
G:
	gU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gU {
		goto ah
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gV
	if gV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	Y = 0
	if bx == Y {
		by = bq
		bz = br
		bA = bs
		bB = Y
		bC = bt
		bD = bu
		bE = bv
		bF = Y
		bG = bw
		bH = Y
		goto E
	}
	cG = bq
	cH = br
	cI = Y
	cJ = bs
	cK = bt
	cL = bu
	cM = bv
	cN = bw
	aN = bx
	cO = Y
	cP = Y
	goto F
ai:
	bq = c
	br = gN
	aM = gO
	bs = gP
	bt = 0
	bu = gQ
	bv = gR
	bw = gS
	bx = gT
	goto G
m:
	gM = 0
	k = bm
	l = bn
	n = bo
	o = gM
	p = bp
	q = gM
	goto a
aj:
	bm = c
	bn = bi
	bo = u
	bp = 2701
	goto m
H:
	k = d
	l = e
	n = g
	o = G
	p = 2708
	q = f
	goto a
d:
	gK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gK {
		k = R
		l = S
		n = T
		o = U
		p = V
		q = X
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gL
	if gL != 0 {
		k = R
		l = S
		n = T
		o = U
		p = V
		q = X
		goto a
	}
	hf = R
	hg = S
	hh = T
	hi = U
	hj = V
	hk = W
	hl = X
	goto ab
e:
	gr = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[3])))
	cD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[5])))
	ks = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cD, ks)
	a = m.M
	if aK == 0 {
		goto bx
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gs {
		B = aK
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gs + 1
	B = aK
ak:
	kw = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[6])))
	kx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if gw == 0 {
		goto by
	}
	ky = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, d, gv)
	a = m.M
	aq = ky
bz:
	if aq != 0 {
		goto bA
	}
	R = d
	S = e
	T = g
	U = G
	V = 2708
	W = B
	X = f
	goto d
I:
	gi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gi {
		goto al
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gj
	if gj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
al:
	ko = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kp = m.G17
	if ko != kp {
		goto bB
	}
	gk = *(*int32)(unsafe.Add(a, uint32(s)))
	if gk <= 1073741823 {
		goto bC
	}
	ap = s
J:
	gp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gp {
		G = ap
		goto e
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gq
	if gq != 0 {
		G = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	G = ap
	goto e
am:
	gh = 0
	bq = ga
	br = gb
	aM = gc
	bs = gh
	bt = gd
	bu = ge
	bv = gf
	bw = gg
	bx = gh
	goto G
bD:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto an
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fA
	if fA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fB {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fB + 1
bE:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jK = m.G43
	if jJ == jK {
		goto bF
	}
	F = 0
	O = e
	bj = b + 100
	bk = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	f = Fn400(m, O, bj, bk)
	a = m.M
	if F == 0 {
		goto L
	}
	fG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fG {
		goto L
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fH
	if fH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	fI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fI {
		goto ao
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fJ
	if fJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	fK = 0
	if f != 0 {
		goto bG
	}
	k = d
	l = e
	n = g
	o = fK
	p = 2704
	q = 0
	goto a
ap:
	aF = 0
	aO = fu
	aP = aF
	aQ = fv
	aR = aF
	aS = fw
	aT = aF
	aU = fx
	aV = fy
	aW = aF
	aX = aF
	goto D
bH:
	ak = Fn646(m, K, L)
	a = m.M
	if ak != 0 {
		goto bI
	}
	cl = 0
	gN = eF
	gO = K
	gP = L
	gQ = cl
	gR = eE
	gS = cl
	gT = cl
	goto ai
n:
	bh = 0
	gN = be
	gO = bf
	gP = bh
	gQ = bh
	gR = bg
	gS = bh
	gT = bh
	goto ai
br:
	c8 = 0
	c9 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if c8 <= c9 {
		da = c9
		goto bs
	}
	be = c8
	bf = t
	bg = 2687
	goto n
bt:
	ij = m.G31
	if c == ij {
		goto aq
	}
	ik = m.G30
	if c == ik {
		goto aq
	}
	il = m.G5
	if c != il {
		goto bJ
	}
aq:
	im = m.G31
	du = base.B2i32(c == im)
bK:
	if du != 0 {
		goto bL
	}
	dv = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[3])))
	cc = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[5])))
	io = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, in, cc, io)
	a = m.M
	if ax == 0 {
		goto bM
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		x = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dw + 1
	x = ax
ar:
	is = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[6])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dA == 0 {
		goto bN
	}
	iu = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	af = iu
bO:
	if af != 0 {
		goto bP
	}
	bd = 0
	R = c
	S = bd
	T = bd
	U = bd
	V = 2690
	W = x
	X = bd
	goto d
bu:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bQ
	}
	id = m.G11
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, df, ie)
	a = m.M
	if ig == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dg = Fn411(m, b9)
	a = m.M
	if dg == 0 {
		goto aa
	}
	C = dg
	goto Y
bv:
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dh {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dh + 1
bR:
	di = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < di {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = di + 1
bS:
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dj {
		goto as
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	if dk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	ae = cb
	aw = ca
	dl = b + 96
	dm = 2
	goto bw
bJ:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ds <= dt {
		du = dt
		goto bK
	}
	hm = ds
	hn = 2689
	goto bf
bL:
	iA = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[7])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dP == 0 {
		goto bT
	}
	iC = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	H = iC
bU:
	if H != 0 {
		goto bV
	}
	as = 2692
	goto c
bM:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bW
	}
	ip = m.G11
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dx, iq)
	a = m.M
	if ir == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dy = Fn411(m, cc)
	a = m.M
	if dy == 0 {
		goto z
	}
	x = dy
	goto ar
bN:
	iv = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	af = iv
	goto bO
bP:
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ix = m.G43
	if iw == ix {
		goto bX
	}
	ag = 0
	dF = b + 96 | 4
	dG = -2147483645
	ay = x
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iz
	dH = Fn400(m, ay, dF, dG)
	a = m.M
	if ag == 0 {
		goto M
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dI {
		goto M
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dJ
	if dJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	dK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dK {
		goto at
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dL
	if dL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	dM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dM {
		goto au
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dN
	if dN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	if dH == 0 {
		goto z
	}
	at = c
	au = dH
	goto v
bX:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dB {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dB + 1
bZ:
	dC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dC {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dC + 1
b0:
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	ag = ce
	dF = b + 96
	dG = 4
	ay = cd
	goto bY
bT:
	iD = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	H = iD
	goto bU
bV:
	dQ = 0
	dR = Fn576(m, H, i)
	a = m.M
	if !(dQ <= dR) {
		be = dQ
		bf = H
		bg = 2692
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto aw
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	if dR == 0 {
		goto b1
	}
	dU = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[3])))
	cf = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[5])))
	iF = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iE, cf, iF)
	a = m.M
	if az == 0 {
		goto b2
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dV {
		r = az
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dV + 1
	r = az
ax:
	iJ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[6])))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dZ == 0 {
		goto b3
	}
	iL = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	E = iL
b4:
	if E != 0 {
		goto b5
	}
	d0 = 0
	fu = c
	fv = r
	fw = d0
	fx = 2694
	fy = d0
	goto ap
b1:
	iZ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[9])))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if ey == 0 {
		goto b6
	}
	i1 = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, c, ex)
	a = m.M
	J = i1
b7:
	if J == 0 {
		goto ag
	}
	ez = m.Env.PyObject_Size(m, J)
	a = m.M
	if ez != -1 {
		goto b8
	}
	be = 0
	bf = J
	bg = 2699
	goto n
b2:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto b9
	}
	iG = m.G11
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, dW, iH)
	a = m.M
	if iI == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dX = Fn411(m, cf)
	a = m.M
	if dX == 0 {
		goto A
	}
	r = dX
	goto ax
b3:
	iM = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	E = iM
	goto b4
b5:
	iN = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[9])))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if d2 == 0 {
		goto ca
	}
	iP = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, c, d1)
	a = m.M
	D = iP
cb:
	d3 = 2695
	if D != 0 {
		goto cc
	}
	cg = 0
	d7 = cg
	d8 = cg
	d9 = cg
cd:
	gZ = 0
	g0 = 0
	g1 = d7
	g2 = d8
	g3 = d9
	goto ae
ca:
	iQ = m.Env.PyObject_GetAttr(m, c, d1)
	a = m.M
	D = iQ
	goto cb
ce:
	ch = 0
	ah = Fn395(m, I, i, ch)
	a = m.M
	if ah == ch {
		gW = ch
		gX = I
		goto af
	}
	ea = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ea {
		goto ay
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eb
	if eb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[8])))
	ai = m.Env.PyNumber_Multiply(m, iW, ah)
	a = m.M
	if ai != 0 {
		goto cf
	}
	aA = 0
	cG = c
	cH = aA
	cI = aA
	cJ = r
	cK = aA
	cL = aA
	cM = d3
	cN = aA
	aN = E
	cO = D
	cP = ah
	goto F
cc:
	iR = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[7])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if d5 == 0 {
		goto cg
	}
	iT = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	I = iT
ch:
	if I != 0 {
		goto ce
	}
	d6 = 0
	d7 = d6
	d8 = d6
	d9 = D
	goto cd
cg:
	iU = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	I = iU
	goto ch
cf:
	ec = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ec {
		goto az
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ed
	if ed != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	ci = 0
	aB = Fn592(m, D, ai, ci)
	a = m.M
	if aB == ci {
		gW = ci
		gX = ai
		goto af
	}
	ee = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ee {
		goto aA
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ef
	if ef != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	eg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	iX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iY = m.G43
	if iX == iY {
		goto ci
	}
	em = b + 96 | 4
	aj = 0
	aC = r
	en = -2147483645
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	eo = Fn400(m, aC, em, en)
	a = m.M
	if aj == 0 {
		goto N
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto N
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	ev = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ev {
		goto aE
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ew
	if ew != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	if eo == 0 {
		goto A
	}
	at = c
	au = eo
	goto v
ci:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ei {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ei + 1
ck:
	ej = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ej {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ej + 1
cl:
	ek = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aF:
	em = b + 96
	aj = ck
	aC = cj
	en = 4
	goto cj
b6:
	i2 = m.Env.PyObject_GetAttr(m, c, ex)
	a = m.M
	J = i2
	goto b7
b8:
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eA {
		goto aG
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eB
	if eB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	K = m.Env.PyLong_FromSsize_t(m, ez)
	a = m.M
	if K == 0 {
		goto ag
	}
	i3 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[7])))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eD == 0 {
		goto cm
	}
	i5 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, eC)
	a = m.M
	L = i5
cn:
	eE = 2699
	eF = 0
	if L != 0 {
		goto bH
	}
	be = eF
	bf = K
	bg = eE
	goto n
cm:
	i6 = m.Env.PyObject_GetAttr(m, c, eC)
	a = m.M
	L = i6
	goto cn
bI:
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eG {
		goto aH
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eH
	if eH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	eI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	eK = 0
	u = Fn395(m, ak, i, eK)
	a = m.M
	if u == 0 {
		cm = 0
		bI = c
		bJ = eK
		bK = cm
		bL = cm
		bM = 2699
		bN = ak
		bO = cm
		goto ac
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto aJ
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aJ:
	bi = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[10])))
	eN = Fn401(m, u, i8)
	a = m.M
	if !(bi <= eN) {
		bm = c
		bn = bi
		bo = u
		bp = 2700
		goto m
	}
	if eN == 0 {
		d = c
		g = u
		goto aK
	}
	eO = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[3])))
	cn = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[5])))
	ja = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cn, ja)
	a = m.M
	if aD == 0 {
		goto co
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eP {
		v = aD
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eP + 1
	v = aD
aL:
	je = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[6])))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eT == 0 {
		goto cp
	}
	jg = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, eS)
	a = m.M
	N = jg
cq:
	eU = 2701
	eV = 0
	if N != 0 {
		goto cr
	}
	eW = 0
	ga = c
	gb = eW
	gc = v
	gd = u
	ge = eW
	gf = eU
	gg = eV
	goto am
aK:
	jB = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[11])))
	jC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fp == 0 {
		goto cs
	}
	jD = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, d, fo)
	a = m.M
	z = jD
ct:
	if z != 0 {
		goto cu
	}
	bm = d
	bn = bi
	bo = g
	bp = 2703
	goto m
co:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto cv
	}
	jb = m.G11
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, eQ, jc)
	a = m.M
	if jd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eR = Fn411(m, cn)
	a = m.M
	if eR == 0 {
		goto aj
	}
	v = eR
	goto aL
cp:
	jh = m.Env.PyObject_GetAttr(m, c, eS)
	a = m.M
	N = jh
	goto cq
cr:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ji = m.G36
	jj = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[12])))
	if eX != ji {
		goto cw
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if co&1 == 0 {
		goto cx
	}
	jk = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	y = jk
f:
	if y != 0 {
		goto cy
	}
	cp = 0
	bq = c
	br = cp
	aM = v
	bs = cp
	bt = u
	bu = cp
	bv = eU
	bw = eV
	bx = N
	goto G
cz:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eZ != 0 {
		goto cA
	}
	e2 = e1
cB:
	jt = m.Env.PyLong_FromLong(m, e2+-1)
	a = m.M
	y = jt
	goto f
cw:
	jq = m.G35
	if eX != jq {
		goto cC
	}
	kL = *(*float64)(unsafe.Add(a, uint32(i)+8))
	jr = m.Env.PyFloat_FromDouble(m, base.F64_add(kL, float64(-1)))
	a = m.M
	y = jr
	goto f
cx:
	eZ = co & 2
	e0 = int32(uint32(co) >> 3)
	if e0 == 1 {
		goto cz
	}
	if e0 != 2 {
		goto cD
	}
	kH = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	kI = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	hM = kH<<30 | kI
	if eZ != 0 {
		goto cE
	}
	hN = hM
cF:
	jl = m.Env.PyLong_FromLongLong(m, hN+-1)
	a = m.M
	y = jl
	goto f
cD:
	jm = m.G36
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+48))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	jp = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, i, eY)
	a = m.M
	y = jp
	goto f
cE:
	hN = 0 - hM
	goto cF
cC:
	js = m.Env.PyNumber_Subtract(m, i, eY)
	a = m.M
	y = js
	goto f
cA:
	e2 = 0 - e1
	goto cB
cy:
	ju = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jv = m.G43
	if ju == jv {
		goto cG
	}
	aE = v
	e7 = -2147483645
	al = 0
	e8 = b + 96 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jx
	e9 = Fn400(m, aE, e8, e7)
	a = m.M
	if al == 0 {
		goto O
	}
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fa {
		goto O
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fb
	if fb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	fc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fc {
		goto aM
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fd
	if fd != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aM:
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto aN
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ff
	if ff != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aN:
	fg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fg {
		goto aO
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aO:
	if e9 != 0 {
		goto cI
	}
	bm = c
	bn = 0
	bo = u
	bp = 2701
	goto m
cG:
	cq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < e3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = e3 + 1
cJ:
	e4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e4 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e4 + 1
cK:
	e5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e5 {
		goto aP
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e6
	if e6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aP:
	aE = cq
	e7 = 4
	al = cr
	e8 = b + 96
	goto cH
cI:
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto aQ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	if fj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	jy = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[10])))
	fk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fk {
		fl = cs
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fk + 1
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[10])))
	fl = jA
cL:
	fm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aR:
	d = e9
	g = fl
	goto aK
cs:
	jE = m.Env.PyObject_GetAttr(m, d, fo)
	a = m.M
	z = jE
	goto ct
cu:
	fq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+52))
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+56))
	if fs == 0 {
		goto aS
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if ft == 0 {
		goto aS
	}
	jF = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, z, b8)
	a = m.M
	e = jF
aT:
	if e != 0 {
		goto bD
	}
	fu = d
	fv = z
	fw = g
	fx = 2703
	fy = 0
	goto ap
aS:
	if fr == 0 {
		goto cM
	}
	jG = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	if jG != 0 {
		jH = Fn536(m, z, b8)
		a = m.M
		e = jH
		goto aT
	}
cM:
	jI = Fn537(m, z, b8)
	a = m.M
	e = jI
	goto aT
bF:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fC {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fC + 1
cN:
	fD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fD {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fD + 1
cO:
	ct = 3
	cu = b + 96
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		F = aH
		O = aG
		bj = cu
		bk = ct
		goto K
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fF
	if fF != 0 {
		F = aH
		O = aG
		bj = cu
		bk = ct
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = aH
	O = aG
	bj = cu
	bk = ct
	goto K
bG:
	jL = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[9])))
	jM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if fM == 0 {
		goto cP
	}
	jN = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, d, fL)
	a = m.M
	A = jN
cQ:
	if A != 0 {
		goto cR
	}
	k = d
	l = e
	n = g
	o = fK
	p = 2705
	q = f
	goto a
cP:
	jO = m.Env.PyObject_GetAttr(m, d, fL)
	a = m.M
	A = jO
	goto cQ
cR:
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fN)+56))
	if cv == 0 {
		goto aU
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if jP == 0 {
		goto aU
	}
	cw = 0
	fO = 2705
	fP = m.G5
	aI = m.Env.PySlice_New(m, fP, g, fP)
	a = m.M
	if aI == cw {
		R = d
		S = e
		T = g
		U = cw
		V = fO
		W = A
		X = f
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	j = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, A, aI)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fQ {
		goto aV
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fR
	if fR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	if j == 0 {
		R = d
		S = e
		T = g
		U = cw
		V = fO
		W = A
		X = f
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		goto aW
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aW:
	jR = m.G31
	if j == jR {
		goto aX
	}
	jS = m.G30
	if j == jS {
		goto aX
	}
	jT = m.G5
	if j != jT {
		goto cS
	}
aX:
	jU = m.G31
	fW = base.B2i32(j == jU)
cT:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if fW != 0 {
		goto cU
	}
	if 1073741823 < P {
		goto aY
	}
	fX = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fX
	if fX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	j0 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[8])))
	fY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fY {
		h = cy
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fY + 1
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[8])))
	h = j2
aZ:
	j3 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[12])))
	if f == fZ {
		goto a0
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j4 = m.G36
	if f0 != j4 {
		goto cV
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j5&-6 == 8 {
		goto cW
	}
	G = h
	goto e
aU:
	jV = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jV
	jW = m.G1
	jX = m.G10
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_Format(m, jY, jW+82676, b)
	a = m.M
	R = d
	S = e
	T = g
	U = 0
	V = 2705
	W = A
	X = f
	goto d
cS:
	fU = 0
	fV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fU <= fV {
		fW = fV
		goto cT
	}
	cx = 0
	by = d
	bz = e
	bA = j
	bB = cx
	bC = g
	bD = fU
	bE = 2705
	bF = cx
	bG = f
	bH = cx
	goto E
cU:
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	if P == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	h = j
	goto aZ
a0:
	j9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ka = m.G36
	if j9 != ka {
		goto cX
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f2 + 1
cY:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[12])))
	w = h
	am = kc
cZ:
	cA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cA&1 == 0 {
		goto c0
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f5 {
		aJ = w
		s = am
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = f5 + 1
	aJ = w
	s = am
	goto I
Q:
	if cz != 0 {
		goto a0
	}
	G = h
	goto e
cW:
	j8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = base.B2i32(j8 == 1)
	goto Q
cV:
	j6 = m.G35
	if f0 == j6 {
		kM = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cz = base.F64_eq(kM, float64(1))
		goto Q
	}
	j7 = m.Env.PyObject_RichCompare(m, f, fZ, int32(2))
	a = m.M
	f1 = Fn424(m, j7)
	a = m.M
	if 0 <= f1 {
		cz = f1
		goto Q
	}
	k = d
	l = e
	n = g
	o = h
	p = 2706
	q = f
	goto a
g:
	if ao != 0 {
		aJ = an
		s = ao
		goto I
	}
	ga = d
	gb = e
	gc = an
	gd = g
	ge = h
	gf = 2707
	gg = f
	goto am
c1:
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if f6 != 0 {
		goto c2
	}
	f9 = f8
c3:
	kn = m.Env.PyLong_FromLong(m, f9+1)
	a = m.M
	an = w
	ao = kn
	goto g
c4:
	kk = m.G35
	if f3 != kk {
		goto c5
	}
	kN = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	kl = m.Env.PyFloat_FromDouble(m, base.F64_add(kN, float64(1)))
	a = m.M
	an = Q
	ao = kl
	goto g
cX:
	Q = m.Env.PyNumber_Long(m, h)
	a = m.M
	if Q == 0 {
		k = d
		l = e
		n = g
		o = h
		p = 2707
		q = f
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kd = m.G36
	ke = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[12])))
	if f3 != kd {
		goto c4
	}
	w = Q
	am = f4
	goto cZ
c0:
	f6 = cA & 2
	f7 = int32(uint32(cA) >> 3)
	if f7 == 1 {
		goto c1
	}
	if f7 != 2 {
		goto c6
	}
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(w)+16)))
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(w)+12)))
	hO = kJ<<30 | kK
	if f6 != 0 {
		goto c7
	}
	hP = hO
c8:
	kf = m.Env.PyLong_FromLongLong(m, hP+1)
	a = m.M
	an = w
	ao = kf
	goto g
c6:
	kg = m.G36
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+48))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, w, am)
	a = m.M
	an = w
	ao = kj
	goto g
c7:
	hP = 0 - hO
	goto c8
c5:
	km = m.Env.PyNumber_Add(m, Q, f4)
	a = m.M
	an = Q
	ao = km
	goto g
c2:
	f9 = 0 - f8
	goto c3
a1:
	if 1073741823 < cC {
		ap = bl
		goto J
	}
	gn = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gn
	if gn != 0 {
		ap = bl
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ap = bl
	goto J
bB:
	gm = m.Env.PyObject_Str(m, s)
	a = m.M
	if gm != 0 {
		goto c9
	}
	cB = 0
	aO = d
	aP = e
	aQ = s
	aR = cB
	aS = g
	aT = h
	aU = 2707
	aV = cB
	aW = f
	aX = cB
	goto D
bC:
	gl = gk + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gl
	cC = gl
	bl = s
	goto a1
c9:
	kq = *(*int32)(unsafe.Add(a, uint32(s)))
	cC = kq
	bl = gm
	goto a1
bx:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto da
	}
	kt = m.G11
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, gt, ku)
	a = m.M
	if kv == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gu = Fn411(m, cD)
	a = m.M
	if gu == 0 {
		goto H
	}
	B = gu
	goto ak
by:
	kz = m.Env.PyObject_GetAttr(m, d, gv)
	a = m.M
	aq = kz
	goto bz
bA:
	kA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kB = m.G43
	if kA == kB {
		goto db
	}
	ar = 0
	gB = b + 96 | 4
	gC = -2147483645
	aL = B
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	gD = Fn400(m, aL, gB, gC)
	a = m.M
	if ar == 0 {
		goto R
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto R
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	gG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gG {
		goto a2
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gH
	if gH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a2:
	gI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gI {
		goto a3
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gJ
	if gJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	if gD == 0 {
		goto H
	}
	cR = d
	a5 = e
	cS = gD
	a6 = g
	a7 = G
	a8 = f
	goto bg
db:
	cE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gx {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gx + 1
dd:
	gy = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gy {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gy + 1
de:
	gz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gz {
		goto a4
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gA
	if gA != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	ar = cF
	gB = b + 96
	gC = 4
	aL = cE
	goto dc
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, ir, b, dH, ck, cl, dI, cm, dJ, cn, dK, co, is, it, dL, iu int32
	var dM, iv, dN, a6, iw, cp, ix, a7, dO, cq, cr, dP, cs, dQ, iy, dR int32
	var iz, dS, aq, iA, dT, dU, iB, iC, iD, F, z, dV, i, dW, iE, dX int32
	var iF, ct, iG, ar, dY, dZ, iH, iI, iJ, iK, iL, d0, A, iM, iN, cu int32
	var cv, d1, d2, d3, d4, U, d5, as, d6, d7, a8, d8, d9, ea, eb, iO int32
	var iP, ec, iQ, ed, iR, d, ee, iS, cw, iT, at, ef, eg, iU, iV, iW int32
	var eh, B, iX, iY, cx, cy, ei, ej, ek, el, V, H, em, en, iZ, i0 int32
	var I, eo, e, ep, eq, er, es, et, eu, ev, ew, ex, W, ey, ez, eA int32
	var cz, i1, i2, w, eB, eC, eD, i3, i4, i5, i6, eE, eF, eG, eH, eI int32
	var eJ, cA, i7, i8, x, eK, eL, eM, i9, ja, jb, jc, eN, eO, eP, eQ int32
	var eR, eS, eT, jd, cB, je, au, eU, eV, jf, jg, jh, eW, X, ji, jj int32
	var eX, eY, eZ, e0, e1, e2, jk, e3, jl, e4, jm, jn, J, av, jo, e5 int32
	var jp, e6, jq, jr, Y, cC, js, jt, h, e7, e8, e9, fa, fb, fc, fd int32
	var ju, jv, fe, ff, a9, fg, jw, fh, cD, fi, fj, aw, jx, jy, jz, jA int32
	var cE, fk, fl, fm, jB, jC, jD, ba, fn, cF, fo, fp, fq, cG, ax, ay int32
	var fr, fs, q, ft, fu, fv, jE, cH, K, az, fw, jF, jG, fx, fy, fz int32
	var fA, fB, r, s, C, t, fC, fD, bb, cI, jH, jI, jJ, fE, fF, jK int32
	var jL, p, bc, fG, jM, jN, fH, fI, fJ, bd, cJ, jO, fK, fL, cK, cL int32
	var cM, cN, fM, jP, cO, be, bf, bg, fN, l, bh, aA, fO, L, N, O int32
	var jQ, jR, fP, jS, cP, fQ, cQ, fR, fS, cR, cS, fT, fU, jT, jU, jV int32
	var cT, fV, fW, jW, jX, P, fX, fY, jY, jZ, v, fZ, j0, g, f0, j1 int32
	var f1, j2, j3, j4, j5, cU, j6, j7, j8, j9, f2, f3, f4, f5, Q, f6 int32
	var ka, cV, f7, kb, kc, D, kd, ke, cW, cX, f8, f9, ga, gb, gc, cY int32
	var aB, gd, kf, ge, gf, gg, gh, gi, gj, j, gk, gl, kg, kh, gm, gn int32
	var bi, gp, ki, gq, cZ, gr, gs, aC, kj, kk, kl, km, c0, gt, gu, kn int32
	var ko, kp, bj, gv, c1, gw, gx, gy, c2, aD, aE, gz, gA, u, gB, gC int32
	var kq, c3, R, aF, gD, kr, ks, gE, gF, gG, gH, gI, n, o, gJ, gK int32
	var gL, gM, kt, ku, gN, gO, k, kv, kw, gP, gQ, c, kx, ky, gR, kz int32
	var gS, gT, gU, kA, gV, gW, kB, kC, gX, kD, gY, gZ, kE, kF, g0, g1 int32
	var kG, g2, kH, g3, kI, g4, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, f, c4, g5, g6, g7, g8, g9, kU, kV, ha, hb, hc, c5, kW, c6 int32
	var bk, hd, E, kX, c7, kY, c8, he, hf, bl, hg, c9, bm, bn, bo, bp int32
	var aG, hh, hi, hj, kZ, hk, hl, k0, k1, k2, hm, hn, ho, bq, hp, da int32
	var db, dc, dd, Z, aa, ab, ac, ad, ae, af, hq, hr, hs, k3, ht, hu int32
	var k4, k5, k6, aH, br, de, df, dg, dh, di, dj, dk, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, ag, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, hG, hH, bs, hI, hJ, hK, hL, hM, hN, hO, hP, du, dv, hQ, dw int32
	var dx, dy, dz, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, hR, hS, ah, ai, aj, G, ak, al, am int32
	var an, ao, hT, hU, bD, bE, bF, bG, bH, bI, bJ, bK, hV, hW, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var hX, hY, bU, bV, bW, bX, bY, bZ, b0, S, hZ, h0, dA, dB, dC, b1 int32
	var b2, b3, b4, b5, b6, b7, h1, dD, dE, dF, dG, a1, a2, a3, h2, h3 int32
	var h4, h5, h6, h7, b8, b9, ca, cb, h8, h9, T, ap, y, ia, ib, cc int32
	var ic, id, cd, ie, ig, ce, ih, ii, ij, cf, k7, k8, k9, cg, ik, il int32
	var ch, im, in, ci, io, ip, iq, a4, a5 int32
	var la, lb int64
	_, _, _, _, _, _, _, _, _, _, _ = iA, iD, jA, jD, j5, km, kp, kR, k2, k6, k9
	cj = 0
	ir = m.G0
	b = ir - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	dH = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lb
	if l3 == cj {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck < 0 {
		goto o
	}
	if ck == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 87366
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30796
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6360
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	if l2 < 2 {
		goto be
	}
	dU = 3
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	iB = m.G10
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, aq+124823, b)
	a = m.M
e:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ch == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ci == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
q:
	iq = m.G1
	Fn389(m, iq+87347, 3445, iq+2451)
	a = m.M
	a4 = 0
	a5 = b
f:
	m.G0 = a5 + 224
	return a4
o:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cg == 0 {
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ik {
		goto e
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = il
	if il != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 87366
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30796
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+124823, b+160)
	a = m.M
	goto o
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dV + 1
bg:
	i = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dW + 1
bh:
	iE = m.G5
	if F != iE {
		d = F
		goto r
	}
	dX = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[3])))
	ct = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[16])))
	iG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ct, iG)
	a = m.M
	if ar == 0 {
		goto bi
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dY {
		A = ar
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY + 1
	A = ar
U:
	iM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iN = m.G43
	if iM == iN {
		goto bj
	}
	U = 0
	d5 = b + 212
	as = A
	d6 = -2147483648
bk:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = U
	a8 = Fn400(m, as, d5, d6)
	a = m.M
	if U == d7 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	iO = m.G5
	if a8 == 0 {
		dB = iO
		goto t
	}
	iP = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < ec {
		d = a8
		goto r
	}
	iQ = m.G5
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ed
	if ed != 0 {
		d = a8
		goto r
	}
	iR = m.G5
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	d = a8
r:
	ee = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[3])))
	cw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[17])))
	iT = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iS, cw, iT)
	a = m.M
	if at == 0 {
		goto bl
	}
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		B = at
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ef + 1
	B = at
W:
	iX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iY = m.G43
	if iX == iY {
		goto bm
	}
	V = B
	H = 0
	em = b + 212
	en = -2147483647
bn:
	iZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = H
	i0 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[18])))
	if I == 0 {
		ew = V
		ex = H
		goto bo
	}
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eo + 1
bp:
	e = m.Env.PyObject_Vectorcall(m, V, em, en, I)
	a = m.M
	if H == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		goto Y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	if e != 0 {
		goto bq
	}
	ev = 0
	ew = ev
	ex = ev
bo:
	W = 0
	aI = W
	aJ = ew
	aK = z
	aL = W
	aM = ex
	aN = W
	aO = 3453
	aP = W
	aQ = W
	aR = W
v:
	if aJ == 0 {
		ah = aI
		ai = aK
		aj = aL
		G = aM
		ak = aN
		al = aO
		am = aP
		an = aQ
		ao = aR
		goto g
	}
	bt = aI
	bu = aJ
	bv = aK
	bw = aL
	bx = aM
	by = aN
	bz = aO
	bA = aP
	bB = aQ
	bC = aR
br:
	hR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hR {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hS
	if hS != 0 {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ah = bt
	ai = bv
	aj = bw
	G = bx
	ak = by
	al = bz
	am = bA
	an = bB
	ao = bC
g:
	if G == 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hT {
		goto w
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if ah == 0 {
		aS = ai
		aT = b
		aU = d
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto x
	}
	bD = ah
	bE = ai
	bF = aj
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
bs:
	hV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hV {
		aS = bE
		aT = b
		aU = d
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hW
	if hW != 0 {
		aS = bE
		aT = b
		aU = d
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aS = bE
	aT = b
	aU = d
	aV = bF
	aW = bG
	aX = bH
	aY = bI
	aZ = bJ
	a0 = bK
x:
	if aV == 0 {
		bU = aS
		bV = aT
		bW = aU
		bX = aW
		bY = aX
		bZ = aY
		b0 = aZ
		S = a0
		goto y
	}
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
bt:
	hX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hX {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hY
	if hY != 0 {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bU = bL
	bV = bM
	bW = bN
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	S = bT
y:
	if S == 0 {
		goto z
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hZ {
		goto z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h0
	if h0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b1 = bW
	b2 = bU
	b3 = bV
	b4 = bX
	b5 = bY
	b6 = bZ
	b7 = b0
A:
	h1 = m.G1
	Fn389(m, h1+87347, b5, h1+2451)
	a = m.M
	dD = 0
	dE = b1
	dF = b2
	dG = b3
	a1 = b4
	a2 = b6
	a3 = b7
bu:
	if a2 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h2 {
		goto B
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h3
	if h3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h4 {
		goto C
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5
	if h5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h6 {
		goto D
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h7
	if h7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if dF == 0 {
		T = dD
		ap = dE
		y = dG
		goto E
	}
	b8 = dD
	b9 = dE
	ca = dF
	cb = dG
bv:
	h8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h8 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h9
	if h9 != 0 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	T = b8
	ap = b9
	y = cb
E:
	ia = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ia {
		goto Z
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ib
	if ib != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if cc == 0 {
		goto F
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ic {
		goto F
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = id
	if id != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if cd == 0 {
		goto G
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ie {
		goto G
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ig
	if ig != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if ce == 0 {
		a4 = T
		a5 = y
		goto f
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ih {
		a4 = T
		a5 = y
		goto f
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ii
	if ii != 0 {
		a4 = T
		a5 = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	a4 = T
	a5 = y
	goto f
P:
	switch l2 + -2 {
	case 0:
		cq = cj
		goto aa
	case 1:
		goto bw
	default:
		goto bb
	}
Q:
	co = 0
	is = m.G1
	it = Fn526(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+87366, co)
	a = m.M
	if it < co {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dL != 0 {
		a6 = dL
		goto bx
	}
	iu = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < dM {
		goto by
	}
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(iv))) = dM + 1
by:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dN
	a6 = dN
bx:
	if 1 < uint32(l2) {
		F = a6
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if iw == 0 {
		ij = l2
		goto T
	}
	cp = l2 + 1
	if cp == 2 {
		F = a6
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b+192+cp<<2)))
	if ix == 0 {
		ij = cp
		goto T
	}
	F = a6
	goto b
R:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dK {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dK + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	goto Q
S:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dJ + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	goto R
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dI + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cl
	goto S
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dQ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dQ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	if cq != 0 {
		F = cq
		goto b
	}
	iy = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < dR {
		goto bE
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = dR + 1
bE:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	F = dS
	goto b
bw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	cq = a7
	goto aa
bc:
	dT = aq + 7330
	goto bd
be:
	dU = 2
	goto bf
t:
	dC = 0
	b1 = dB
	b2 = z
	b3 = b
	b4 = dC
	b5 = 3451
	b6 = dC
	b7 = dC
	goto A
bi:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bG
	}
	iH = m.G11
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.G5
	iK = m.Env.PyErr_GivenExceptionMatches(m, dZ, iI)
	a = m.M
	if iK == 0 {
		dB = iJ
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	iL = m.G5
	d0 = Fn411(m, ct)
	a = m.M
	if d0 == 0 {
		dB = iL
		goto t
	}
	A = d0
	goto U
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d2 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d2 + 1
bI:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto ab
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	U = cv
	d5 = b + 208
	as = cu
	d6 = 1
	goto bk
ac:
	dA = 0
	b1 = d
	b2 = z
	b3 = b
	b4 = dA
	b5 = 3453
	b6 = dA
	b7 = dA
	goto A
bl:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bJ
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eg, iV)
	a = m.M
	if iW == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	eh = Fn411(m, cw)
	a = m.M
	if eh == 0 {
		goto ac
	}
	B = eh
	goto W
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ei {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ei + 1
bK:
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ej {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ej + 1
bL:
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	V = cx
	H = cy
	em = b + 208
	en = 2
	goto bn
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eA + 1
bM:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	w = m.Env.PyObject_VectorcallMethod(m, i2, b+208, int32(-2147483647), cz)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	eD = 3455
	if w == 0 {
		du = cz
		dv = eD
		goto H
	}
	i3 = m.G31
	if w == i3 {
		goto ag
	}
	i4 = m.G30
	if w == i4 {
		goto ag
	}
	i5 = m.G5
	if w != i5 {
		goto bN
	}
ag:
	i6 = m.G31
	eG = base.B2i32(w == i6)
bO:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if eG == 0 {
		goto ai
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ + 1
bP:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	x = m.Env.PyObject_VectorcallMethod(m, i8, b+208, int32(-2147483647), cA)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	if x != 0 {
		goto bQ
	}
	eM = 0
	dw = eM
	dx = eD
	dy = eM
	dz = cA
ak:
	b1 = d
	b2 = e
	b3 = b
	b4 = dw
	b5 = dx
	b6 = dy
	b7 = dz
	goto A
H:
	hQ = 0
	dw = du
	dx = dv
	dy = hQ
	dz = hQ
	goto ak
al:
	hO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hO {
		goto am
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hP
	if hP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
am:
	aI = hG
	aJ = hH
	aK = e
	aL = hI
	aM = hJ
	aN = 0
	aO = hK
	aP = hL
	aQ = hM
	aR = hN
	goto v
an:
	if dn != 0 {
		hG = dl
		hH = dm
		bs = dn
		hI = do
		hJ = dp
		hK = dq
		hL = dr
		hM = ds
		hN = dt
		goto al
	}
	aI = dl
	aJ = dm
	aK = e
	aL = do
	aM = dp
	aN = 0
	aO = dq
	aP = dr
	aQ = ds
	aR = dt
	goto v
ao:
	ag = 0
	dl = ag
	dm = ag
	dn = hE
	do = hF
	dp = ag
	dq = 3455
	dr = ag
	ds = ag
	dt = ag
	goto an
bN:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eF < eE {
		hE = w
		hF = eE
		goto ao
	}
	eG = eF
	goto bO
ap:
	bt = hv
	bu = hw
	bv = e
	bw = hx
	bx = hy
	by = hz
	bz = hA
	bA = hB
	bB = hC
	bC = hD
	goto br
I:
	dk = 0
	hv = de
	hw = df
	hx = dg
	hy = dh
	hz = dk
	hA = di
	hB = dk
	hC = dk
	hD = dj
	goto ap
aq:
	br = 0
	de = br
	df = d
	dg = br
	dh = br
	di = 3456
	dj = br
	goto I
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e2 + 1
bS:
	jk = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[9])))
	jl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e4 == 0 {
		goto bT
	}
	jm = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, i, e3)
	a = m.M
	J = jm
bU:
	if J != 0 {
		goto bV
	}
	av = 0
	bD = i
	bE = e
	bF = av
	bG = av
	bH = 3459
	bI = av
	bJ = av
	bK = av
	goto bs
ai:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eS + 1
bW:
	eT = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[3])))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[20])))
	je = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cB, je)
	a = m.M
	if au == 0 {
		goto bX
	}
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		X = au
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eU + 1
	X = au
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	eX = m.Env.PyObject_VectorcallMethod(m, jj, b+208, int32(-2147483646), int32(0))
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto as
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto at
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if eX == 0 {
		goto bY
	}
	b8 = eX
	b9 = d
	ca = e
	cb = b
	goto bv
bQ:
	i9 = m.G31
	if x == i9 {
		goto au
	}
	ja = m.G30
	if x == ja {
		goto au
	}
	jb = m.G5
	if x != jb {
		goto bZ
	}
au:
	jc = m.G31
	eP = base.B2i32(x == jc)
b0:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto av
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	if eP != 0 {
		goto bR
	}
	goto ai
bZ:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eO < eN {
		hE = x
		hF = eN
		goto ao
	}
	eP = eO
	goto b0
bX:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto b1
	}
	jf = m.G11
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, eV, jg)
	a = m.M
	if jh == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eW = Fn411(m, cB)
	a = m.M
	if eW == 0 {
		goto aq
	}
	X = eW
	goto ar
bY:
	du = 0
	dv = 3456
	goto H
bT:
	jn = m.Env.PyObject_GetAttr(m, i, e3)
	a = m.M
	J = jn
	goto bU
bV:
	jo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[9])))
	jp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if e6 == 0 {
		goto b2
	}
	jq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, e, e5)
	a = m.M
	Y = jq
b3:
	if Y != 0 {
		goto b4
	}
	cC = 0
	de = i
	df = J
	dg = cC
	dh = cC
	di = 3459
	dj = cC
	goto I
b2:
	jr = m.Env.PyObject_GetAttr(m, e, e5)
	a = m.M
	Y = jr
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	h = m.Env.PyObject_VectorcallMethod(m, jt, b+208, int32(-2147483644), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e7 {
		goto aw
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e8
	if e8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ay:
	if h == 0 {
		du = 0
		dv = 3459
		goto H
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ju = m.G21
	if fd == ju {
		goto b5
	}
	jv = m.G20
	if fd != jv {
		goto b6
	}
	fe = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fe != 2 {
		aw = fe
		goto az
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fg {
		fh = ff
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fg + 1
	jw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fh = jw
b7:
	cD = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fi <= 1073741823 {
		fp = fi
		fq = a9
		cG = cD
		goto aA
	}
	ax = a9
	ay = cD
aB:
	fr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fr {
		r = ax
		s = ay
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fs
	if fs == 0 {
		fz = h
		fA = ax
		fB = ay
		goto aC
	}
	r = ax
	s = ay
h:
	C = 0
	t = m.Env.PyList_New(m, C)
	a = m.M
	if t == C {
		Z = C
		aa = C
		ab = C
		ac = C
		ad = C
		ae = C
		af = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fC = b + 212
	fD = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[24])))
	if cI != jH {
		goto b8
	}
	fE = 24
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bb+fE)))
	if fF == 0 {
		goto aD
	}
	jK = m.T0[fF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bb, fC, -2147483646, 0)
	a = m.M
	p = jK
ca:
	if p != 0 {
		goto cb
	}
	bc = 0
	cK = bc
	cL = bc
	cM = bc
	cN = bc
aE:
	fM = 0
	Z = cK
	aa = cL
	ab = 0
	ac = cM
	ad = fM
	ae = fM
	af = cN
c:
	Fn369(m, ad)
	a = m.M
	Fn369(m, ae)
	a = m.M
	dl = Z
	dm = aa
	dn = t
	do = ab
	dp = ac
	dq = 3462
	dr = r
	ds = s
	dt = af
	goto an
aF:
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hr {
		goto aG
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	k3 = Fn555(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 30796
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+60307, b+144)
	a = m.M
cc:
	aH = 0
	ah = aH
	ai = e
	aj = 0
	G = K
	ak = aH
	al = 3459
	am = aH
	an = aH
	ao = aH
	goto g
J:
	Z = da
	aa = db
	ab = dc
	ac = l
	ad = L
	ae = N
	af = dd
	goto c
i:
	hp = 0
	da = hp
	db = j
	dc = bq
	dd = hp
	goto J
aH:
	da = hm
	db = 0
	dc = hn
	dd = ho
	goto J
aI:
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto aJ
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	kZ = Fn555(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 30796
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+60307, b+80)
	a = m.M
cf:
	hm = R
	hn = 0
	ho = 0
	goto aH
j:
	aG = 0
	hG = aG
	hH = aG
	bs = bm
	hI = aG
	hJ = aG
	hK = bn
	hL = bo
	hM = bp
	hN = aG
	goto al
aC:
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	r = fA
	s = fB
	goto h
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aK:
	jE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	K = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if K != 0 {
		goto cj
	}
	hq = 0
	goto aF
aL:
	ft = 0
	bm = h
	bn = 3459
	bo = ft
	bp = ft
	goto j
b6:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q != 0 {
		goto ci
	}
	goto aL
aA:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fp + 1
	ax = fq
	ay = cG
	goto aB
ck:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn + 1
cl:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= fo {
		ax = ba
		ay = cF
		goto aB
	}
	fp = fo
	fq = ba
	cG = cF
	goto aA
az:
	if aw < 3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	jx = m.G1
	jy = m.G25
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, jx+124907, b+112)
	a = m.M
	goto aL
b5:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fj == 2 {
		goto ck
	}
	aw = fj
	goto az
cm:
	cE = 0
	fk = 3459
	if !(cE <= aw) {
		bm = h
		bn = fk
		bo = cE
		bp = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	fl = m.G1
	if aw == 1 {
		goto cn
	}
	fm = 30796
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+60307, b+128)
	a = m.M
	bm = h
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 125401
	goto co
cj:
	az = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if az == 0 {
		hq = 1
		goto aF
	}
	fw = 0
	jF = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jG = Fn558(m, jF)
	a = m.M
	if !(fw <= jG) {
		de = q
		df = az
		dg = fw
		dh = K
		di = 3459
		dj = 0
		goto I
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fx {
		r = K
		s = az
		goto h
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fy
	if fy != 0 {
		r = K
		s = az
		goto h
	}
	fz = q
	fA = K
	fB = az
	goto aC
aD:
	jL = m.Env.PyObject_VectorcallDict(m, bb, fC, int32(-2147483646), int32(0))
	a = m.M
	p = jL
	goto ca
b8:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+85)))
	if jI&8 == 0 {
		goto aD
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cI)+28))
	fE = jJ
	goto b9
k:
	fO = 0
	L = fO
	N = fO
	O = bh
cp:
	if aA != 0 {
		goto cq
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G20
	fP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jQ != jR {
		goto cr
	}
	if fP <= O {
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(jS+O<<2)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fQ < 1073741824 {
		fS = fQ
		cR = cP
		goto aM
	}
	cS = cP
aN:
	j = cS
	gk = O + 1
cs:
	gl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kg = m.G21
	if gl == kg {
		goto ct
	}
	kh = m.G20
	if gl != kh {
		goto cu
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gm != 2 {
		aC = gm
		goto aO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gp {
		gq = gn
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp + 1
	ki = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gq = ki
cv:
	cZ = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gr <= 1073741823 {
		gx = gr
		gy = bi
		c2 = cZ
		goto aP
	}
	aD = bi
	aE = cZ
aQ:
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gz {
		n = aD
		o = aE
		goto m
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gA
	if gA == 0 {
		gG = j
		gH = aD
		gI = aE
		goto aR
	}
	n = aD
	o = aE
m:
	if L == 0 {
		goto K
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto K
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	if N == 0 {
		goto L
	}
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gL {
		goto L
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ku = m.G36
	if kt != ku {
		goto cw
	}
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gN {
		k = n
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gN + 1
	k = n
aS:
	kv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kw = m.G36
	if kv != kw {
		goto cx
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		c = o
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gP + 1
	c = o
aT:
	kx = m.G5
	if k == kx {
		goto cy
	}
	ky = m.G5
	if c == ky {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(gR) {
		goto cz
	}
	kz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gS = kz * (1 - gR&3)
	if gS != 0 {
		goto cA
	}
	gT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gT {
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gT + 1
	f = k
a:
	if f != 0 {
		goto cB
	}
	c4 = c
aU:
	g5 = 0
	Z = g5
	aa = k
	ab = c4
	ac = l
	ad = n
	ae = o
	af = g5
	goto c
aV:
	if 1073741823 < cO {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	fN = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = be
	bh = bf
	aA = bg
	goto k
cC:
	jP = *(*int32)(unsafe.Add(a, uint32(p)))
	cO = jP
	be = bd
	bf = -1
	bg = fK
	goto aV
cb:
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jM = m.G20
	if fG == jM {
		goto cD
	}
	jN = m.G21
	if fG != jN {
		goto cE
	}
cD:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if fH <= 1073741823 {
		goto cF
	}
	l = p
	bh = 0
	aA = 0
	goto k
cE:
	bd = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bd != 0 {
		goto cG
	}
	cJ = 0
	cK = cJ
	cL = p
	cM = cJ
	cN = cJ
	goto aE
cF:
	fI = fH + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	fJ = 0
	cO = fI
	be = p
	bf = fJ
	bg = fJ
	goto aV
cG:
	jO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jO)+112))
	if fK != 0 {
		goto cC
	}
	fL = 0
	cK = fL
	cL = p
	cM = bd
	cN = fL
	goto aE
cH:
	c9 = 0
	Z = c9
	aa = c9
	ab = hg
	ac = l
	ad = n
	ae = o
	af = c9
	goto c
l:
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto aW
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	Fn369(m, L)
	a = m.M
	Fn369(m, N)
	a = m.M
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[25])))
	P = m.Env.PyUnicode_Join(m, jX, t)
	a = m.M
	if P != 0 {
		goto cI
	}
	bm = t
	bn = 3462
	bo = r
	bp = s
	goto j
cq:
	fT = m.T0[aA].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if fT != 0 {
		j = fT
		gk = O
		goto cs
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto l
	}
	jT = m.G22
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = Fn441(m, fU, jU)
	a = m.M
	if jV != 0 {
		goto cJ
	}
	cT = 0
	hm = cT
	hn = cT
	ho = cT
	goto aH
aM:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fS + 1
	cS = cR
	goto aN
cr:
	if fP <= O {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l+16+O<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fR {
		cS = cQ
		goto aN
	}
	fS = fR
	cR = cQ
	goto aM
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cI:
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		goto aX
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fY
	if fY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[5])))
	v = Fn383(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[8])))
	g = Fn762(m, fZ+916632, P, j0)
	a = m.M
	if g != 0 {
		goto cK
	}
	bL = e
	bM = b
	bN = d
	bO = v
	bP = P
	bQ = 3463
	bR = r
	bS = s
	bT = 0
	goto bt
aY:
	dw = P
	dx = 3463
	dy = r
	dz = s
	goto ak
cK:
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j1 = m.G17
	if f0 != j1 {
		f1 = m.G1
		j2 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+30561, b+96)
		a = m.M
		cU = 0
		hv = cU
		hw = g
		hx = v
		hy = cU
		hz = P
		hA = 3463
		hB = r
		hC = s
		hD = cU
		goto ap
	}
	j6 = m.G31
	if g == j6 {
		goto aZ
	}
	j7 = m.G30
	if g == j7 {
		goto aZ
	}
	j8 = m.G5
	if g != j8 {
		goto cL
	}
aZ:
	j9 = m.G31
	f5 = base.B2i32(g == j9)
cM:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if f5 != 0 {
		goto cN
	}
	if 1073741823 < Q {
		goto a0
	}
	f6 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f6
	if f6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	ka = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[8])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f7 {
		D = cV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = f7 + 1
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[8])))
	D = kc
d:
	kd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ke = m.G43
	if kd == ke {
		goto cO
	}
	gc = -2147483645
	cY = 0
	aB = v
	gd = b + 208 | 4
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	kf = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	gf = Fn400(m, aB, gd, gc)
	a = m.M
	Fn369(m, cY)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a2:
	if gf == 0 {
		goto aY
	}
	dD = gf
	dE = d
	dF = e
	dG = b
	a1 = P
	a2 = r
	a3 = s
	goto bu
cL:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if f2 <= f3 {
		f5 = f3
		goto cM
	}
	f4 = 0
	aI = f4
	aJ = g
	aK = e
	aL = v
	aM = f2
	aN = P
	aO = 3463
	aP = r
	aQ = s
	aR = f4
	goto v
cN:
	if 1073741823 < Q {
		D = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	if Q == 1073741823 {
		D = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		D = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = g
	goto d
cO:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < f8 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = f8 + 1
cQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < f9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = f9 + 1
cR:
	ga = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ga {
		goto a3
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gb
	if gb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	gc = 4
	cY = cX
	aB = cW
	gd = b + 208
	goto cP
aR:
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	n = gH
	o = gI
	goto m
cu:
	u = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if u != 0 {
		goto cS
	}
	bq = 0
	goto i
aP:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gx + 1
	aD = gy
	aE = c2
	goto aQ
cT:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gv {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gv + 1
cU:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gw {
		aD = bj
		aE = c1
		goto aQ
	}
	gx = gw
	gy = bj
	c2 = c1
	goto aP
aO:
	if aC < 3 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kj = m.G1
	kk = m.G25
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, kj+124907, b+48)
	a = m.M
	bq = 0
	goto i
ct:
	gs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gs == 2 {
		goto cT
	}
	aC = gs
	goto aO
cV:
	c0 = 0
	if aC < c0 {
		bq = c0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	gt = m.G1
	if aC == 1 {
		goto cW
	}
	gu = 30796
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+60307, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 125401
	goto cX
cS:
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto a4
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	kq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(kq)+112))
	R = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if R == 0 {
		hh = 0
		goto aI
	}
	aF = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aF == 0 {
		hh = 1
		goto aI
	}
	gD = 0
	kr = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ks = Fn558(m, kr)
	a = m.M
	if !(gD <= ks) {
		da = R
		db = gD
		dc = aF
		dd = u
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gE {
		n = R
		o = aF
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gF
	if gF != 0 {
		n = R
		o = aF
		goto m
	}
	gG = u
	gH = R
	gI = aF
	goto aR
a5:
	goto cH
cw:
	gO = m.Env.PyNumber_Long(m, n)
	a = m.M
	if gO != 0 {
		k = gO
		goto aS
	}
	hg = 0
	goto a5
cB:
	g6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a6:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto a7
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g9
	if g9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	kU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kV = m.G17
	if kU != kV {
		goto cY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(f)))
	if ha <= 1073741823 {
		goto cZ
	}
	E = f
N:
	kX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kX <= c7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c7 + 1
	kY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(kY+c7<<2))) = E
	bl = 0
O:
	if bl == 0 {
		L = n
		N = o
		O = gk
		goto cp
	}
	hg = E
	goto a5
cx:
	gQ = m.Env.PyNumber_Long(m, o)
	a = m.M
	if gQ != 0 {
		c = gQ
		goto aT
	}
	c4 = 0
	goto aU
cy:
	kS = m.G5
	kT = m.Env.PyNumber_And(m, kS, c)
	a = m.M
	f = kT
	goto a
M:
	kF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kF)+48))
	if g0 == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+52))
	if g1 == 0 {
		goto n
	}
	kG = m.G41
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, k, c)
	a = m.M
	if kG != g2 {
		f = g2
		goto a
	}
	kH = m.G41
	g3 = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < g3 {
		goto n
	}
	kI = m.G41
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = g4
	if g4 != 0 {
		goto n
	}
	kJ = m.G41
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 38
	kK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kL
	kO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 208
	kP = m.G10
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+125184, b+32)
	a = m.M
	c4 = c
	goto aU
a8:
	kD = m.G36
	gY = *(*int32)(unsafe.Add(a, uint32(kD)+48))
	if gY == 0 {
		goto M
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+52))
	if gZ == 0 {
		goto M
	}
	kE = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, k, c)
	a = m.M
	f = kE
	goto a
cz:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if kC&1 == 0 {
		goto a8
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gX {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gX + 1
	f = c
	goto a
cA:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(gU) {
		goto a8
	}
	kA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gV = kA * (1 - gU&3)
	if gV != 0 {
		goto c1
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gW + 1
	f = c
	goto a
c1:
	kB = m.Env.PyLong_FromSsize_t(m, gV&gS)
	a = m.M
	f = kB
	goto a
a9:
	if 1073741823 < c6 {
		E = bk
		goto N
	}
	hd = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hd
	if hd != 0 {
		E = bk
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = bk
	goto N
cY:
	hc = m.Env.PyObject_Str(m, f)
	a = m.M
	if hc != 0 {
		goto c2
	}
	c5 = 0
	Z = f
	aa = c5
	ab = c5
	ac = l
	ad = n
	ae = o
	af = c5
	goto c
cZ:
	hb = ha + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hb
	c6 = hb
	bk = f
	goto a9
c2:
	kW = *(*int32)(unsafe.Add(a, uint32(f)))
	c6 = kW
	bk = hc
	goto a9
c0:
	c8 = m.Env.PyList_Append(m, t, E)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < he {
		bl = c8
		goto O
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hf
	if hf != 0 {
		bl = c8
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = c8
	goto O
cg:
	hl = 125401
	goto ch
cd:
	hu = 125401
	goto ce
}
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, ir, b, dH, ck, cl, dI, cm, dJ, cn, dK, co, is, it, dL, iu int32
	var dM, iv, dN, a6, iw, cp, ix, a7, dO, cq, cr, dP, cs, dQ, iy, dR int32
	var iz, dS, aq, iA, dT, dU, iB, iC, iD, F, z, dV, j, dW, iE, dX int32
	var iF, ct, iG, ar, dY, dZ, iH, iI, iJ, iK, iL, d0, A, iM, iN, cu int32
	var cv, d1, d2, d3, d4, U, d5, as, d6, d7, a8, d8, d9, ea, eb, iO int32
	var iP, ec, iQ, ed, iR, c, ee, iS, cw, iT, at, ef, eg, iU, iV, iW int32
	var eh, B, iX, iY, cx, cy, ei, ej, ek, el, V, H, em, en, iZ, i0 int32
	var I, eo, d, ep, eq, er, es, et, eu, ev, ew, ex, W, ey, ez, eA int32
	var cz, i1, i2, w, eB, eC, eD, i3, i4, i5, i6, eE, eF, eG, eH, eI int32
	var eJ, cA, i7, i8, x, eK, eL, eM, i9, ja, jb, jc, eN, eO, eP, eQ int32
	var eR, eS, eT, jd, cB, je, au, eU, eV, jf, jg, jh, eW, X, ji, jj int32
	var eX, eY, eZ, e0, e1, e2, jk, e3, jl, e4, jm, jn, J, av, jo, e5 int32
	var jp, e6, jq, jr, Y, cC, js, jt, i, e7, e8, e9, fa, fb, fc, fd int32
	var ju, jv, fe, ff, a9, fg, jw, fh, cD, fi, fj, aw, jx, jy, jz, jA int32
	var cE, fk, fl, fm, jB, jC, jD, ba, fn, cF, fo, fp, fq, cG, ax, ay int32
	var fr, fs, q, ft, fu, fv, jE, cH, K, az, fw, jF, jG, fx, fy, fz int32
	var fA, fB, r, s, C, t, fC, fD, bb, cI, jH, jI, jJ, fE, fF, jK int32
	var jL, p, bc, fG, jM, jN, fH, fI, fJ, bd, cJ, jO, fK, fL, cK, cL int32
	var cM, cN, fM, jP, cO, be, bf, bg, fN, l, bh, aA, fO, L, N, O int32
	var jQ, jR, fP, jS, cP, fQ, cQ, fR, fS, cR, cS, fT, fU, jT, jU, jV int32
	var cT, fV, fW, jW, jX, P, fX, fY, jY, jZ, v, fZ, j0, h, f0, j1 int32
	var f1, j2, j3, j4, j5, cU, j6, j7, j8, j9, f2, f3, f4, f5, Q, f6 int32
	var ka, cV, f7, kb, kc, D, kd, ke, cW, cX, f8, f9, ga, gb, gc, cY int32
	var aB, gd, kf, ge, gf, gg, gh, gi, gj, k, gk, gl, kg, kh, gm, gn int32
	var bi, gp, ki, gq, cZ, gr, gs, aC, kj, kk, kl, km, c0, gt, gu, kn int32
	var ko, kp, bj, gv, c1, gw, gx, gy, c2, aD, aE, gz, gA, u, gB, gC int32
	var kq, c3, R, aF, gD, kr, ks, gE, gF, gG, gH, gI, n, o, gJ, gK int32
	var gL, gM, kt, ku, gN, gO, e, kv, kw, gP, gQ, f, kx, ky, gR, kz int32
	var gS, gT, gU, kA, gV, gW, kB, kC, gX, kD, gY, gZ, kE, kF, g0, g1 int32
	var kG, g2, kH, g3, kI, g4, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, g, c4, g5, g6, g7, g8, g9, kU, kV, ha, hb, hc, c5, kW, c6 int32
	var bk, hd, E, kX, c7, kY, c8, he, hf, bl, hg, c9, bm, bn, bo, bp int32
	var aG, hh, hi, hj, kZ, hk, hl, k0, k1, k2, hm, hn, ho, bq, hp, da int32
	var db, dc, dd, Z, aa, ab, ac, ad, ae, af, hq, hr, hs, k3, ht, hu int32
	var k4, k5, k6, aH, br, de, df, dg, dh, di, dj, dk, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, ag, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, hG, hH, bs, hI, hJ, hK, hL, hM, hN, hO, hP, du, dv, hQ, dw int32
	var dx, dy, dz, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, hR, hS, ah, ai, aj, G, ak, al, am int32
	var an, ao, hT, hU, bD, bE, bF, bG, bH, bI, bJ, bK, hV, hW, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var hX, hY, bU, bV, bW, bX, bY, bZ, b0, S, hZ, h0, dA, dB, dC, b1 int32
	var b2, b3, b4, b5, b6, b7, h1, dD, dE, dF, dG, a1, a2, a3, h2, h3 int32
	var h4, h5, h6, h7, b8, b9, ca, cb, h8, h9, T, ap, y, ia, ib, cc int32
	var ic, id, cd, ie, ig, ce, ih, ii, ij, cf, k7, k8, k9, cg, ik, il int32
	var ch, im, in, ci, io, ip, iq, a4, a5 int32
	var la, lb int64
	_, _, _, _, _, _, _, _, _, _, _ = iA, iD, jA, jD, j5, km, kp, kR, k2, k6, k9
	cj = 0
	ir = m.G0
	b = ir - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	dH = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lb
	if l3 == cj {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck < 0 {
		goto o
	}
	if ck == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 35704
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30796
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6360
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	if l2 < 2 {
		goto be
	}
	dU = 3
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	iB = m.G10
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, aq+124823, b)
	a = m.M
e:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ch == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ci == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
q:
	iq = m.G1
	Fn389(m, iq+35685, 3475, iq+2451)
	a = m.M
	a4 = 0
	a5 = b
f:
	m.G0 = a5 + 224
	return a4
o:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cg == 0 {
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ik {
		goto e
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = il
	if il != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 35704
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30796
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+124823, b+160)
	a = m.M
	goto o
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dV + 1
bg:
	j = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dW + 1
bh:
	iE = m.G5
	if F != iE {
		c = F
		goto r
	}
	dX = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[3])))
	ct = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[16])))
	iG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ct, iG)
	a = m.M
	if ar == 0 {
		goto bi
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dY {
		A = ar
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY + 1
	A = ar
U:
	iM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iN = m.G43
	if iM == iN {
		goto bj
	}
	U = 0
	d5 = b + 212
	as = A
	d6 = -2147483648
bk:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = U
	a8 = Fn400(m, as, d5, d6)
	a = m.M
	if U == d7 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	iO = m.G5
	if a8 == 0 {
		dB = iO
		goto t
	}
	iP = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < ec {
		c = a8
		goto r
	}
	iQ = m.G5
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ed
	if ed != 0 {
		c = a8
		goto r
	}
	iR = m.G5
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	c = a8
r:
	ee = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[3])))
	cw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[17])))
	iT = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iS, cw, iT)
	a = m.M
	if at == 0 {
		goto bl
	}
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		B = at
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ef + 1
	B = at
W:
	iX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iY = m.G43
	if iX == iY {
		goto bm
	}
	V = B
	H = 0
	em = b + 212
	en = -2147483647
bn:
	iZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = H
	i0 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[18])))
	if I == 0 {
		ew = V
		ex = H
		goto bo
	}
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eo + 1
bp:
	d = m.Env.PyObject_Vectorcall(m, V, em, en, I)
	a = m.M
	if H == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		goto Y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	if d != 0 {
		goto bq
	}
	ev = 0
	ew = ev
	ex = ev
bo:
	W = 0
	aI = W
	aJ = ew
	aK = z
	aL = W
	aM = ex
	aN = W
	aO = 3483
	aP = W
	aQ = W
	aR = W
v:
	if aJ == 0 {
		ah = aI
		ai = aK
		aj = aL
		G = aM
		ak = aN
		al = aO
		am = aP
		an = aQ
		ao = aR
		goto g
	}
	bt = aI
	bu = aJ
	bv = aK
	bw = aL
	bx = aM
	by = aN
	bz = aO
	bA = aP
	bB = aQ
	bC = aR
br:
	hR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hR {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hS
	if hS != 0 {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ah = bt
	ai = bv
	aj = bw
	G = bx
	ak = by
	al = bz
	am = bA
	an = bB
	ao = bC
g:
	if G == 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hT {
		goto w
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if ah == 0 {
		aS = ai
		aT = b
		aU = c
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto x
	}
	bD = ah
	bE = ai
	bF = aj
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
bs:
	hV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hV {
		aS = bE
		aT = b
		aU = c
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hW
	if hW != 0 {
		aS = bE
		aT = b
		aU = c
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aS = bE
	aT = b
	aU = c
	aV = bF
	aW = bG
	aX = bH
	aY = bI
	aZ = bJ
	a0 = bK
x:
	if aV == 0 {
		bU = aS
		bV = aT
		bW = aU
		bX = aW
		bY = aX
		bZ = aY
		b0 = aZ
		S = a0
		goto y
	}
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
bt:
	hX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hX {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hY
	if hY != 0 {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bU = bL
	bV = bM
	bW = bN
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	S = bT
y:
	if S == 0 {
		goto z
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hZ {
		goto z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h0
	if h0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b1 = bW
	b2 = bU
	b3 = bV
	b4 = bX
	b5 = bY
	b6 = bZ
	b7 = b0
A:
	h1 = m.G1
	Fn389(m, h1+35685, b5, h1+2451)
	a = m.M
	dD = 0
	dE = b1
	dF = b2
	dG = b3
	a1 = b4
	a2 = b6
	a3 = b7
bu:
	if a2 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h2 {
		goto B
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h3
	if h3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h4 {
		goto C
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5
	if h5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h6 {
		goto D
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h7
	if h7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if dF == 0 {
		T = dD
		ap = dE
		y = dG
		goto E
	}
	b8 = dD
	b9 = dE
	ca = dF
	cb = dG
bv:
	h8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h8 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h9
	if h9 != 0 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	T = b8
	ap = b9
	y = cb
E:
	ia = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ia {
		goto Z
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ib
	if ib != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if cc == 0 {
		goto F
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ic {
		goto F
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = id
	if id != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if cd == 0 {
		goto G
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ie {
		goto G
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ig
	if ig != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if ce == 0 {
		a4 = T
		a5 = y
		goto f
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ih {
		a4 = T
		a5 = y
		goto f
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ii
	if ii != 0 {
		a4 = T
		a5 = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	a4 = T
	a5 = y
	goto f
P:
	switch l2 + -2 {
	case 0:
		cq = cj
		goto aa
	case 1:
		goto bw
	default:
		goto bb
	}
Q:
	co = 0
	is = m.G1
	it = Fn526(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+35704, co)
	a = m.M
	if it < co {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dL != 0 {
		a6 = dL
		goto bx
	}
	iu = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < dM {
		goto by
	}
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(iv))) = dM + 1
by:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dN
	a6 = dN
bx:
	if 1 < uint32(l2) {
		F = a6
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if iw == 0 {
		ij = l2
		goto T
	}
	cp = l2 + 1
	if cp == 2 {
		F = a6
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b+192+cp<<2)))
	if ix == 0 {
		ij = cp
		goto T
	}
	F = a6
	goto b
R:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dK {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dK + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	goto Q
S:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dJ + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	goto R
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dI + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cl
	goto S
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dQ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dQ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	if cq != 0 {
		F = cq
		goto b
	}
	iy = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < dR {
		goto bE
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = dR + 1
bE:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	F = dS
	goto b
bw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	cq = a7
	goto aa
bc:
	dT = aq + 7330
	goto bd
be:
	dU = 2
	goto bf
t:
	dC = 0
	b1 = dB
	b2 = z
	b3 = b
	b4 = dC
	b5 = 3481
	b6 = dC
	b7 = dC
	goto A
bi:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bG
	}
	iH = m.G11
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.G5
	iK = m.Env.PyErr_GivenExceptionMatches(m, dZ, iI)
	a = m.M
	if iK == 0 {
		dB = iJ
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	iL = m.G5
	d0 = Fn411(m, ct)
	a = m.M
	if d0 == 0 {
		dB = iL
		goto t
	}
	A = d0
	goto U
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d2 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d2 + 1
bI:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto ab
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	U = cv
	d5 = b + 208
	as = cu
	d6 = 1
	goto bk
ac:
	dA = 0
	b1 = c
	b2 = z
	b3 = b
	b4 = dA
	b5 = 3483
	b6 = dA
	b7 = dA
	goto A
bl:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bJ
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eg, iV)
	a = m.M
	if iW == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	eh = Fn411(m, cw)
	a = m.M
	if eh == 0 {
		goto ac
	}
	B = eh
	goto W
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ei {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ei + 1
bK:
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ej {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ej + 1
bL:
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	V = cx
	H = cy
	em = b + 208
	en = 2
	goto bn
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eA + 1
bM:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	w = m.Env.PyObject_VectorcallMethod(m, i2, b+208, int32(-2147483647), cz)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eD = 3485
	if w == 0 {
		du = cz
		dv = eD
		goto H
	}
	i3 = m.G31
	if w == i3 {
		goto ag
	}
	i4 = m.G30
	if w == i4 {
		goto ag
	}
	i5 = m.G5
	if w != i5 {
		goto bN
	}
ag:
	i6 = m.G31
	eG = base.B2i32(w == i6)
bO:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if eG == 0 {
		goto ai
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ + 1
bP:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	x = m.Env.PyObject_VectorcallMethod(m, i8, b+208, int32(-2147483647), cA)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if x != 0 {
		goto bQ
	}
	eM = 0
	dw = eM
	dx = eD
	dy = eM
	dz = cA
ak:
	b1 = c
	b2 = d
	b3 = b
	b4 = dw
	b5 = dx
	b6 = dy
	b7 = dz
	goto A
H:
	hQ = 0
	dw = du
	dx = dv
	dy = hQ
	dz = hQ
	goto ak
al:
	hO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hO {
		goto am
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hP
	if hP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
am:
	aI = hG
	aJ = hH
	aK = d
	aL = hI
	aM = hJ
	aN = 0
	aO = hK
	aP = hL
	aQ = hM
	aR = hN
	goto v
an:
	if dn != 0 {
		hG = dl
		hH = dm
		bs = dn
		hI = do
		hJ = dp
		hK = dq
		hL = dr
		hM = ds
		hN = dt
		goto al
	}
	aI = dl
	aJ = dm
	aK = d
	aL = do
	aM = dp
	aN = 0
	aO = dq
	aP = dr
	aQ = ds
	aR = dt
	goto v
ao:
	ag = 0
	dl = ag
	dm = ag
	dn = hE
	do = hF
	dp = ag
	dq = 3485
	dr = ag
	ds = ag
	dt = ag
	goto an
bN:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eF < eE {
		hE = w
		hF = eE
		goto ao
	}
	eG = eF
	goto bO
ap:
	bt = hv
	bu = hw
	bv = d
	bw = hx
	bx = hy
	by = hz
	bz = hA
	bA = hB
	bB = hC
	bC = hD
	goto br
I:
	dk = 0
	hv = de
	hw = df
	hx = dg
	hy = dh
	hz = dk
	hA = di
	hB = dk
	hC = dk
	hD = dj
	goto ap
aq:
	br = 0
	de = br
	df = c
	dg = br
	dh = br
	di = 3486
	dj = br
	goto I
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e2 + 1
bS:
	jk = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[9])))
	jl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e4 == 0 {
		goto bT
	}
	jm = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, j, e3)
	a = m.M
	J = jm
bU:
	if J != 0 {
		goto bV
	}
	av = 0
	bD = j
	bE = d
	bF = av
	bG = av
	bH = 3489
	bI = av
	bJ = av
	bK = av
	goto bs
ai:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eS + 1
bW:
	eT = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[3])))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[20])))
	je = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cB, je)
	a = m.M
	if au == 0 {
		goto bX
	}
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		X = au
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eU + 1
	X = au
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	eX = m.Env.PyObject_VectorcallMethod(m, jj, b+208, int32(-2147483646), int32(0))
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto as
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto at
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if eX == 0 {
		goto bY
	}
	b8 = eX
	b9 = c
	ca = d
	cb = b
	goto bv
bQ:
	i9 = m.G31
	if x == i9 {
		goto au
	}
	ja = m.G30
	if x == ja {
		goto au
	}
	jb = m.G5
	if x != jb {
		goto bZ
	}
au:
	jc = m.G31
	eP = base.B2i32(x == jc)
b0:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto av
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	if eP != 0 {
		goto bR
	}
	goto ai
bZ:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eO < eN {
		hE = x
		hF = eN
		goto ao
	}
	eP = eO
	goto b0
bX:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto b1
	}
	jf = m.G11
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, eV, jg)
	a = m.M
	if jh == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eW = Fn411(m, cB)
	a = m.M
	if eW == 0 {
		goto aq
	}
	X = eW
	goto ar
bY:
	du = 0
	dv = 3486
	goto H
bT:
	jn = m.Env.PyObject_GetAttr(m, j, e3)
	a = m.M
	J = jn
	goto bU
bV:
	jo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[9])))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if e6 == 0 {
		goto b2
	}
	jq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, d, e5)
	a = m.M
	Y = jq
b3:
	if Y != 0 {
		goto b4
	}
	cC = 0
	de = j
	df = J
	dg = cC
	dh = cC
	di = 3489
	dj = cC
	goto I
b2:
	jr = m.Env.PyObject_GetAttr(m, d, e5)
	a = m.M
	Y = jr
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	i = m.Env.PyObject_VectorcallMethod(m, jt, b+208, int32(-2147483644), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e7 {
		goto aw
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e8
	if e8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ay:
	if i == 0 {
		du = 0
		dv = 3489
		goto H
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ju = m.G21
	if fd == ju {
		goto b5
	}
	jv = m.G20
	if fd != jv {
		goto b6
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fe != 2 {
		aw = fe
		goto az
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fg {
		fh = ff
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fg + 1
	jw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fh = jw
b7:
	cD = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fi <= 1073741823 {
		fp = fi
		fq = a9
		cG = cD
		goto aA
	}
	ax = a9
	ay = cD
aB:
	fr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fr {
		r = ax
		s = ay
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fs
	if fs == 0 {
		fz = i
		fA = ax
		fB = ay
		goto aC
	}
	r = ax
	s = ay
h:
	C = 0
	t = m.Env.PyList_New(m, C)
	a = m.M
	if t == C {
		Z = C
		aa = C
		ab = C
		ac = C
		ad = C
		ae = C
		af = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fC = b + 212
	fD = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[24])))
	if cI != jH {
		goto b8
	}
	fE = 24
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bb+fE)))
	if fF == 0 {
		goto aD
	}
	jK = m.T0[fF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bb, fC, -2147483646, 0)
	a = m.M
	p = jK
ca:
	if p != 0 {
		goto cb
	}
	bc = 0
	cK = bc
	cL = bc
	cM = bc
	cN = bc
aE:
	fM = 0
	Z = cK
	aa = cL
	ab = 0
	ac = cM
	ad = fM
	ae = fM
	af = cN
c:
	Fn369(m, ad)
	a = m.M
	Fn369(m, ae)
	a = m.M
	dl = Z
	dm = aa
	dn = t
	do = ab
	dp = ac
	dq = 3492
	dr = r
	ds = s
	dt = af
	goto an
aF:
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hr {
		goto aG
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	k3 = Fn555(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 30796
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+60307, b+144)
	a = m.M
cc:
	aH = 0
	ah = aH
	ai = d
	aj = 0
	G = K
	ak = aH
	al = 3489
	am = aH
	an = aH
	ao = aH
	goto g
J:
	Z = da
	aa = db
	ab = dc
	ac = l
	ad = L
	ae = N
	af = dd
	goto c
i:
	hp = 0
	da = hp
	db = k
	dc = bq
	dd = hp
	goto J
aH:
	da = hm
	db = 0
	dc = hn
	dd = ho
	goto J
aI:
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto aJ
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	kZ = Fn555(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 30796
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+60307, b+80)
	a = m.M
cf:
	hm = R
	hn = 0
	ho = 0
	goto aH
j:
	aG = 0
	hG = aG
	hH = aG
	bs = bm
	hI = aG
	hJ = aG
	hK = bn
	hL = bo
	hM = bp
	hN = aG
	goto al
aC:
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	r = fA
	s = fB
	goto h
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	jE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	K = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if K != 0 {
		goto cj
	}
	hq = 0
	goto aF
aL:
	ft = 0
	bm = i
	bn = 3489
	bo = ft
	bp = ft
	goto j
b6:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto ci
	}
	goto aL
aA:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fp + 1
	ax = fq
	ay = cG
	goto aB
ck:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn + 1
cl:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= fo {
		ax = ba
		ay = cF
		goto aB
	}
	fp = fo
	fq = ba
	cG = cF
	goto aA
az:
	if aw < 3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	jx = m.G1
	jy = m.G25
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, jx+124907, b+112)
	a = m.M
	goto aL
b5:
	fj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fj == 2 {
		goto ck
	}
	aw = fj
	goto az
cm:
	cE = 0
	fk = 3489
	if !(cE <= aw) {
		bm = i
		bn = fk
		bo = cE
		bp = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	fl = m.G1
	if aw == 1 {
		goto cn
	}
	fm = 30796
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+60307, b+128)
	a = m.M
	bm = i
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 125401
	goto co
cj:
	az = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if az == 0 {
		hq = 1
		goto aF
	}
	fw = 0
	jF = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jG = Fn558(m, jF)
	a = m.M
	if !(fw <= jG) {
		de = q
		df = az
		dg = fw
		dh = K
		di = 3489
		dj = 0
		goto I
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fx {
		r = K
		s = az
		goto h
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fy
	if fy != 0 {
		r = K
		s = az
		goto h
	}
	fz = q
	fA = K
	fB = az
	goto aC
aD:
	jL = m.Env.PyObject_VectorcallDict(m, bb, fC, int32(-2147483646), int32(0))
	a = m.M
	p = jL
	goto ca
b8:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+85)))
	if jI&8 == 0 {
		goto aD
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cI)+28))
	fE = jJ
	goto b9
k:
	fO = 0
	L = fO
	N = fO
	O = bh
cp:
	if aA != 0 {
		goto cq
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G20
	fP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jQ != jR {
		goto cr
	}
	if fP <= O {
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(jS+O<<2)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fQ < 1073741824 {
		fS = fQ
		cR = cP
		goto aM
	}
	cS = cP
aN:
	k = cS
	gk = O + 1
cs:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kg = m.G21
	if gl == kg {
		goto ct
	}
	kh = m.G20
	if gl != kh {
		goto cu
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gm != 2 {
		aC = gm
		goto aO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gp {
		gq = gn
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp + 1
	ki = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gq = ki
cv:
	cZ = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gr <= 1073741823 {
		gx = gr
		gy = bi
		c2 = cZ
		goto aP
	}
	aD = bi
	aE = cZ
aQ:
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		n = aD
		o = aE
		goto m
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gA
	if gA == 0 {
		gG = k
		gH = aD
		gI = aE
		goto aR
	}
	n = aD
	o = aE
m:
	if L == 0 {
		goto K
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto K
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	if N == 0 {
		goto L
	}
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gL {
		goto L
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ku = m.G36
	if kt != ku {
		goto cw
	}
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gN {
		e = n
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gN + 1
	e = n
aS:
	kv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kw = m.G36
	if kv != kw {
		goto cx
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		f = o
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gP + 1
	f = o
aT:
	kx = m.G5
	if e == kx {
		goto cy
	}
	ky = m.G5
	if f == ky {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(gR) {
		goto cz
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gS = kz * (1 - gR&3)
	if gS != 0 {
		goto cA
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gT {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gT + 1
	g = f
a:
	if g != 0 {
		goto cB
	}
	c4 = f
aU:
	g5 = 0
	Z = g5
	aa = e
	ab = c4
	ac = l
	ad = n
	ae = o
	af = g5
	goto c
aV:
	if 1073741823 < cO {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	fN = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = be
	bh = bf
	aA = bg
	goto k
cC:
	jP = *(*int32)(unsafe.Add(a, uint32(p)))
	cO = jP
	be = bd
	bf = -1
	bg = fK
	goto aV
cb:
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jM = m.G20
	if fG == jM {
		goto cD
	}
	jN = m.G21
	if fG != jN {
		goto cE
	}
cD:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if fH <= 1073741823 {
		goto cF
	}
	l = p
	bh = 0
	aA = 0
	goto k
cE:
	bd = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bd != 0 {
		goto cG
	}
	cJ = 0
	cK = cJ
	cL = p
	cM = cJ
	cN = cJ
	goto aE
cF:
	fI = fH + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	fJ = 0
	cO = fI
	be = p
	bf = fJ
	bg = fJ
	goto aV
cG:
	jO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jO)+112))
	if fK != 0 {
		goto cC
	}
	fL = 0
	cK = fL
	cL = p
	cM = bd
	cN = fL
	goto aE
cH:
	c9 = 0
	Z = c9
	aa = c9
	ab = hg
	ac = l
	ad = n
	ae = o
	af = c9
	goto c
l:
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto aW
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	Fn369(m, L)
	a = m.M
	Fn369(m, N)
	a = m.M
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[25])))
	P = m.Env.PyUnicode_Join(m, jX, t)
	a = m.M
	if P != 0 {
		goto cI
	}
	bm = t
	bn = 3492
	bo = r
	bp = s
	goto j
cq:
	fT = m.T0[aA].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if fT != 0 {
		k = fT
		gk = O
		goto cs
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto l
	}
	jT = m.G22
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = Fn441(m, fU, jU)
	a = m.M
	if jV != 0 {
		goto cJ
	}
	cT = 0
	hm = cT
	hn = cT
	ho = cT
	goto aH
aM:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fS + 1
	cS = cR
	goto aN
cr:
	if fP <= O {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l+16+O<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fR {
		cS = cQ
		goto aN
	}
	fS = fR
	cR = cQ
	goto aM
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cI:
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		goto aX
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fY
	if fY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[5])))
	v = Fn383(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[8])))
	h = Fn762(m, fZ+916632, P, j0)
	a = m.M
	if h != 0 {
		goto cK
	}
	bL = d
	bM = b
	bN = c
	bO = v
	bP = P
	bQ = 3493
	bR = r
	bS = s
	bT = 0
	goto bt
aY:
	dw = P
	dx = 3493
	dy = r
	dz = s
	goto ak
cK:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j1 = m.G17
	if f0 != j1 {
		f1 = m.G1
		j2 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+30561, b+96)
		a = m.M
		cU = 0
		hv = cU
		hw = h
		hx = v
		hy = cU
		hz = P
		hA = 3493
		hB = r
		hC = s
		hD = cU
		goto ap
	}
	j6 = m.G31
	if h == j6 {
		goto aZ
	}
	j7 = m.G30
	if h == j7 {
		goto aZ
	}
	j8 = m.G5
	if h != j8 {
		goto cL
	}
aZ:
	j9 = m.G31
	f5 = base.B2i32(h == j9)
cM:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if f5 != 0 {
		goto cN
	}
	if 1073741823 < Q {
		goto a0
	}
	f6 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	ka = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[8])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f7 {
		D = cV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = f7 + 1
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[8])))
	D = kc
d:
	kd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ke = m.G43
	if kd == ke {
		goto cO
	}
	gc = -2147483645
	cY = 0
	aB = v
	gd = b + 208 | 4
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	kf = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	gf = Fn400(m, aB, gd, gc)
	a = m.M
	Fn369(m, cY)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a2:
	if gf == 0 {
		goto aY
	}
	dD = gf
	dE = c
	dF = d
	dG = b
	a1 = P
	a2 = r
	a3 = s
	goto bu
cL:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if f2 <= f3 {
		f5 = f3
		goto cM
	}
	f4 = 0
	aI = f4
	aJ = h
	aK = d
	aL = v
	aM = f2
	aN = P
	aO = 3493
	aP = r
	aQ = s
	aR = f4
	goto v
cN:
	if 1073741823 < Q {
		D = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	if Q == 1073741823 {
		D = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		D = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = h
	goto d
cO:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < f8 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = f8 + 1
cQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < f9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = f9 + 1
cR:
	ga = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ga {
		goto a3
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gb
	if gb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	gc = 4
	cY = cX
	aB = cW
	gd = b + 208
	goto cP
aR:
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	n = gH
	o = gI
	goto m
cu:
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u != 0 {
		goto cS
	}
	bq = 0
	goto i
aP:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gx + 1
	aD = gy
	aE = c2
	goto aQ
cT:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gv {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gv + 1
cU:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gw {
		aD = bj
		aE = c1
		goto aQ
	}
	gx = gw
	gy = bj
	c2 = c1
	goto aP
aO:
	if aC < 3 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kj = m.G1
	kk = m.G25
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, kj+124907, b+48)
	a = m.M
	bq = 0
	goto i
ct:
	gs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gs == 2 {
		goto cT
	}
	aC = gs
	goto aO
cV:
	c0 = 0
	if aC < c0 {
		bq = c0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	gt = m.G1
	if aC == 1 {
		goto cW
	}
	gu = 30796
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+60307, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 125401
	goto cX
cS:
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gB {
		goto a4
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gC
	if gC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	kq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(kq)+112))
	R = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if R == 0 {
		hh = 0
		goto aI
	}
	aF = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aF == 0 {
		hh = 1
		goto aI
	}
	gD = 0
	kr = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ks = Fn558(m, kr)
	a = m.M
	if !(gD <= ks) {
		da = R
		db = gD
		dc = aF
		dd = u
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gE {
		n = R
		o = aF
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gF
	if gF != 0 {
		n = R
		o = aF
		goto m
	}
	gG = u
	gH = R
	gI = aF
	goto aR
a5:
	goto cH
cw:
	gO = m.Env.PyNumber_Long(m, n)
	a = m.M
	if gO != 0 {
		e = gO
		goto aS
	}
	hg = 0
	goto a5
cB:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g8 {
		goto a7
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g9
	if g9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	kU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kV = m.G17
	if kU != kV {
		goto cY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	if ha <= 1073741823 {
		goto cZ
	}
	E = g
N:
	kX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kX <= c7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c7 + 1
	kY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(kY+c7<<2))) = E
	bl = 0
O:
	if bl == 0 {
		L = n
		N = o
		O = gk
		goto cp
	}
	hg = E
	goto a5
cx:
	gQ = m.Env.PyNumber_Long(m, o)
	a = m.M
	if gQ != 0 {
		f = gQ
		goto aT
	}
	c4 = 0
	goto aU
cy:
	kS = m.G5
	kT = m.Env.PyNumber_Or(m, kS, f)
	a = m.M
	g = kT
	goto a
M:
	kF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kF)+48))
	if g0 == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+60))
	if g1 == 0 {
		goto n
	}
	kG = m.G41
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if kG != g2 {
		g = g2
		goto a
	}
	kH = m.G41
	g3 = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < g3 {
		goto n
	}
	kI = m.G41
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = g4
	if g4 != 0 {
		goto n
	}
	kJ = m.G41
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 124
	kK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kL
	kO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 208
	kP = m.G10
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+125184, b+32)
	a = m.M
	c4 = f
	goto aU
a8:
	kD = m.G36
	gY = *(*int32)(unsafe.Add(a, uint32(kD)+48))
	if gY == 0 {
		goto M
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+60))
	if gZ == 0 {
		goto M
	}
	kE = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	g = kE
	goto a
cz:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kC&1 == 0 {
		goto a8
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gX {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gX + 1
	g = e
	goto a
cA:
	gU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(gU) {
		goto a8
	}
	kA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gV = kA * (1 - gU&3)
	if gV != 0 {
		goto c1
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gW {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gW + 1
	g = e
	goto a
c1:
	kB = m.Env.PyLong_FromSsize_t(m, gV|gS)
	a = m.M
	g = kB
	goto a
a9:
	if 1073741823 < c6 {
		E = bk
		goto N
	}
	hd = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hd
	if hd != 0 {
		E = bk
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = bk
	goto N
cY:
	hc = m.Env.PyObject_Str(m, g)
	a = m.M
	if hc != 0 {
		goto c2
	}
	c5 = 0
	Z = g
	aa = c5
	ab = c5
	ac = l
	ad = n
	ae = o
	af = c5
	goto c
cZ:
	hb = ha + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = hb
	c6 = hb
	bk = g
	goto a9
c2:
	kW = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = kW
	bk = hc
	goto a9
c0:
	c8 = m.Env.PyList_Append(m, t, E)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < he {
		bl = c8
		goto O
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hf
	if hf != 0 {
		bl = c8
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = c8
	goto O
cg:
	hl = 125401
	goto ch
cd:
	hu = 125401
	goto ce
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, ir, b, dH, ck, cl, dI, cm, dJ, cn, dK, co, is, it, dL, iu int32
	var dM, iv, dN, a6, iw, cp, ix, a7, dO, cq, cr, dP, cs, dQ, iy, dR int32
	var iz, dS, aq, iA, dT, dU, iB, iC, iD, F, z, dV, j, dW, iE, dX int32
	var iF, ct, iG, ar, dY, dZ, iH, iI, iJ, iK, iL, d0, A, iM, iN, cu int32
	var cv, d1, d2, d3, d4, U, d5, as, d6, d7, a8, d8, d9, ea, eb, iO int32
	var iP, ec, iQ, ed, iR, c, ee, iS, cw, iT, at, ef, eg, iU, iV, iW int32
	var eh, B, iX, iY, cx, cy, ei, ej, ek, el, V, H, em, en, iZ, i0 int32
	var I, eo, d, ep, eq, er, es, et, eu, ev, ew, ex, W, ey, ez, eA int32
	var cz, i1, i2, w, eB, eC, eD, i3, i4, i5, i6, eE, eF, eG, eH, eI int32
	var eJ, cA, i7, i8, x, eK, eL, eM, i9, ja, jb, jc, eN, eO, eP, eQ int32
	var eR, eS, eT, jd, cB, je, au, eU, eV, jf, jg, jh, eW, X, ji, jj int32
	var eX, eY, eZ, e0, e1, e2, jk, e3, jl, e4, jm, jn, J, av, jo, e5 int32
	var jp, e6, jq, jr, Y, cC, js, jt, i, e7, e8, e9, fa, fb, fc, fd int32
	var ju, jv, fe, ff, a9, fg, jw, fh, cD, fi, fj, aw, jx, jy, jz, jA int32
	var cE, fk, fl, fm, jB, jC, jD, ba, fn, cF, fo, fp, fq, cG, ax, ay int32
	var fr, fs, q, ft, fu, fv, jE, cH, K, az, fw, jF, jG, fx, fy, fz int32
	var fA, fB, r, s, C, t, fC, fD, bb, cI, jH, jI, jJ, fE, fF, jK int32
	var jL, p, bc, fG, jM, jN, fH, fI, fJ, bd, cJ, jO, fK, fL, cK, cL int32
	var cM, cN, fM, jP, cO, be, bf, bg, fN, l, bh, aA, fO, L, N, O int32
	var jQ, jR, fP, jS, cP, fQ, cQ, fR, fS, cR, cS, fT, fU, jT, jU, jV int32
	var cT, fV, fW, jW, jX, P, fX, fY, jY, jZ, v, fZ, j0, h, f0, j1 int32
	var f1, j2, j3, j4, j5, cU, j6, j7, j8, j9, f2, f3, f4, f5, Q, f6 int32
	var ka, cV, f7, kb, kc, D, kd, ke, cW, cX, f8, f9, ga, gb, gc, cY int32
	var aB, gd, kf, ge, gf, gg, gh, gi, gj, k, gk, gl, kg, kh, gm, gn int32
	var bi, gp, ki, gq, cZ, gr, gs, aC, kj, kk, kl, km, c0, gt, gu, kn int32
	var ko, kp, bj, gv, c1, gw, gx, gy, c2, aD, aE, gz, gA, u, gB, gC int32
	var kq, c3, R, aF, gD, kr, ks, gE, gF, gG, gH, gI, n, o, gJ, gK int32
	var gL, gM, kt, ku, gN, gO, e, kv, kw, gP, gQ, f, kx, ky, gR, kz int32
	var gS, gT, gU, kA, gV, gW, kB, kC, gX, kD, gY, gZ, kE, kF, g0, g1 int32
	var kG, g2, kH, g3, kI, g4, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, g, c4, g5, g6, g7, g8, g9, kU, kV, ha, hb, hc, c5, kW, c6 int32
	var bk, hd, E, kX, c7, kY, c8, he, hf, bl, hg, c9, bm, bn, bo, bp int32
	var aG, hh, hi, hj, kZ, hk, hl, k0, k1, k2, hm, hn, ho, bq, hp, da int32
	var db, dc, dd, Z, aa, ab, ac, ad, ae, af, hq, hr, hs, k3, ht, hu int32
	var k4, k5, k6, aH, br, de, df, dg, dh, di, dj, dk, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, ag, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, hG, hH, bs, hI, hJ, hK, hL, hM, hN, hO, hP, du, dv, hQ, dw int32
	var dx, dy, dz, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, hR, hS, ah, ai, aj, G, ak, al, am int32
	var an, ao, hT, hU, bD, bE, bF, bG, bH, bI, bJ, bK, hV, hW, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var hX, hY, bU, bV, bW, bX, bY, bZ, b0, S, hZ, h0, dA, dB, dC, b1 int32
	var b2, b3, b4, b5, b6, b7, h1, dD, dE, dF, dG, a1, a2, a3, h2, h3 int32
	var h4, h5, h6, h7, b8, b9, ca, cb, h8, h9, T, ap, y, ia, ib, cc int32
	var ic, id, cd, ie, ig, ce, ih, ii, ij, cf, k7, k8, k9, cg, ik, il int32
	var ch, im, in, ci, io, ip, iq, a4, a5 int32
	var la, lb int64
	_, _, _, _, _, _, _, _, _, _, _ = iA, iD, jA, jD, j5, km, kp, kR, k2, k6, k9
	cj = 0
	ir = m.G0
	b = ir - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	dH = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lb
	if l3 == cj {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck < 0 {
		goto o
	}
	if ck == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 34028
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30796
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6360
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	if l2 < 2 {
		goto be
	}
	dU = 3
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	iB = m.G10
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, aq+124823, b)
	a = m.M
e:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ch == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ci == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
q:
	iq = m.G1
	Fn389(m, iq+34009, 3495, iq+2451)
	a = m.M
	a4 = 0
	a5 = b
f:
	m.G0 = a5 + 224
	return a4
o:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cg == 0 {
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ik {
		goto e
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = il
	if il != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 34028
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30796
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+124823, b+160)
	a = m.M
	goto o
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dV + 1
bg:
	j = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dW + 1
bh:
	iE = m.G5
	if F != iE {
		c = F
		goto r
	}
	dX = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[3])))
	ct = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[16])))
	iG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ct, iG)
	a = m.M
	if ar == 0 {
		goto bi
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dY {
		A = ar
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY + 1
	A = ar
U:
	iM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iN = m.G43
	if iM == iN {
		goto bj
	}
	U = 0
	d5 = b + 212
	as = A
	d6 = -2147483648
bk:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = U
	a8 = Fn400(m, as, d5, d6)
	a = m.M
	if U == d7 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	iO = m.G5
	if a8 == 0 {
		dB = iO
		goto t
	}
	iP = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < ec {
		c = a8
		goto r
	}
	iQ = m.G5
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ed
	if ed != 0 {
		c = a8
		goto r
	}
	iR = m.G5
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	c = a8
r:
	ee = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[3])))
	cw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[17])))
	iT = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iS, cw, iT)
	a = m.M
	if at == 0 {
		goto bl
	}
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		B = at
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ef + 1
	B = at
W:
	iX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iY = m.G43
	if iX == iY {
		goto bm
	}
	V = B
	H = 0
	em = b + 212
	en = -2147483647
bn:
	iZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = H
	i0 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[18])))
	if I == 0 {
		ew = V
		ex = H
		goto bo
	}
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eo + 1
bp:
	d = m.Env.PyObject_Vectorcall(m, V, em, en, I)
	a = m.M
	if H == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		goto Y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	if d != 0 {
		goto bq
	}
	ev = 0
	ew = ev
	ex = ev
bo:
	W = 0
	aI = W
	aJ = ew
	aK = z
	aL = W
	aM = ex
	aN = W
	aO = 3503
	aP = W
	aQ = W
	aR = W
v:
	if aJ == 0 {
		ah = aI
		ai = aK
		aj = aL
		G = aM
		ak = aN
		al = aO
		am = aP
		an = aQ
		ao = aR
		goto g
	}
	bt = aI
	bu = aJ
	bv = aK
	bw = aL
	bx = aM
	by = aN
	bz = aO
	bA = aP
	bB = aQ
	bC = aR
br:
	hR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hR {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hS
	if hS != 0 {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ah = bt
	ai = bv
	aj = bw
	G = bx
	ak = by
	al = bz
	am = bA
	an = bB
	ao = bC
g:
	if G == 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hT {
		goto w
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if ah == 0 {
		aS = ai
		aT = b
		aU = c
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto x
	}
	bD = ah
	bE = ai
	bF = aj
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
bs:
	hV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hV {
		aS = bE
		aT = b
		aU = c
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hW
	if hW != 0 {
		aS = bE
		aT = b
		aU = c
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aS = bE
	aT = b
	aU = c
	aV = bF
	aW = bG
	aX = bH
	aY = bI
	aZ = bJ
	a0 = bK
x:
	if aV == 0 {
		bU = aS
		bV = aT
		bW = aU
		bX = aW
		bY = aX
		bZ = aY
		b0 = aZ
		S = a0
		goto y
	}
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
bt:
	hX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hX {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hY
	if hY != 0 {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bU = bL
	bV = bM
	bW = bN
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	S = bT
y:
	if S == 0 {
		goto z
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hZ {
		goto z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h0
	if h0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b1 = bW
	b2 = bU
	b3 = bV
	b4 = bX
	b5 = bY
	b6 = bZ
	b7 = b0
A:
	h1 = m.G1
	Fn389(m, h1+34009, b5, h1+2451)
	a = m.M
	dD = 0
	dE = b1
	dF = b2
	dG = b3
	a1 = b4
	a2 = b6
	a3 = b7
bu:
	if a2 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h2 {
		goto B
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h3
	if h3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h4 {
		goto C
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5
	if h5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h6 {
		goto D
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h7
	if h7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if dF == 0 {
		T = dD
		ap = dE
		y = dG
		goto E
	}
	b8 = dD
	b9 = dE
	ca = dF
	cb = dG
bv:
	h8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h8 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h9
	if h9 != 0 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	T = b8
	ap = b9
	y = cb
E:
	ia = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ia {
		goto Z
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ib
	if ib != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if cc == 0 {
		goto F
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ic {
		goto F
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = id
	if id != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if cd == 0 {
		goto G
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ie {
		goto G
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ig
	if ig != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if ce == 0 {
		a4 = T
		a5 = y
		goto f
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ih {
		a4 = T
		a5 = y
		goto f
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ii
	if ii != 0 {
		a4 = T
		a5 = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	a4 = T
	a5 = y
	goto f
P:
	switch l2 + -2 {
	case 0:
		cq = cj
		goto aa
	case 1:
		goto bw
	default:
		goto bb
	}
Q:
	co = 0
	is = m.G1
	it = Fn526(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+34028, co)
	a = m.M
	if it < co {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dL != 0 {
		a6 = dL
		goto bx
	}
	iu = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < dM {
		goto by
	}
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(iv))) = dM + 1
by:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dN
	a6 = dN
bx:
	if 1 < uint32(l2) {
		F = a6
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if iw == 0 {
		ij = l2
		goto T
	}
	cp = l2 + 1
	if cp == 2 {
		F = a6
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b+192+cp<<2)))
	if ix == 0 {
		ij = cp
		goto T
	}
	F = a6
	goto b
R:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dK {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dK + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	goto Q
S:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dJ + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	goto R
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dI + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cl
	goto S
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dQ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dQ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	if cq != 0 {
		F = cq
		goto b
	}
	iy = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < dR {
		goto bE
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = dR + 1
bE:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	F = dS
	goto b
bw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	cq = a7
	goto aa
bc:
	dT = aq + 7330
	goto bd
be:
	dU = 2
	goto bf
t:
	dC = 0
	b1 = dB
	b2 = z
	b3 = b
	b4 = dC
	b5 = 3501
	b6 = dC
	b7 = dC
	goto A
bi:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bG
	}
	iH = m.G11
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.G5
	iK = m.Env.PyErr_GivenExceptionMatches(m, dZ, iI)
	a = m.M
	if iK == 0 {
		dB = iJ
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	iL = m.G5
	d0 = Fn411(m, ct)
	a = m.M
	if d0 == 0 {
		dB = iL
		goto t
	}
	A = d0
	goto U
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d2 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d2 + 1
bI:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto ab
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	U = cv
	d5 = b + 208
	as = cu
	d6 = 1
	goto bk
ac:
	dA = 0
	b1 = c
	b2 = z
	b3 = b
	b4 = dA
	b5 = 3503
	b6 = dA
	b7 = dA
	goto A
bl:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bJ
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eg, iV)
	a = m.M
	if iW == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	eh = Fn411(m, cw)
	a = m.M
	if eh == 0 {
		goto ac
	}
	B = eh
	goto W
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ei {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ei + 1
bK:
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ej {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ej + 1
bL:
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	V = cx
	H = cy
	em = b + 208
	en = 2
	goto bn
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eA + 1
bM:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	w = m.Env.PyObject_VectorcallMethod(m, i2, b+208, int32(-2147483647), cz)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eD = 3505
	if w == 0 {
		du = cz
		dv = eD
		goto H
	}
	i3 = m.G31
	if w == i3 {
		goto ag
	}
	i4 = m.G30
	if w == i4 {
		goto ag
	}
	i5 = m.G5
	if w != i5 {
		goto bN
	}
ag:
	i6 = m.G31
	eG = base.B2i32(w == i6)
bO:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if eG == 0 {
		goto ai
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ + 1
bP:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	x = m.Env.PyObject_VectorcallMethod(m, i8, b+208, int32(-2147483647), cA)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if x != 0 {
		goto bQ
	}
	eM = 0
	dw = eM
	dx = eD
	dy = eM
	dz = cA
ak:
	b1 = c
	b2 = d
	b3 = b
	b4 = dw
	b5 = dx
	b6 = dy
	b7 = dz
	goto A
H:
	hQ = 0
	dw = du
	dx = dv
	dy = hQ
	dz = hQ
	goto ak
al:
	hO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hO {
		goto am
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hP
	if hP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
am:
	aI = hG
	aJ = hH
	aK = d
	aL = hI
	aM = hJ
	aN = 0
	aO = hK
	aP = hL
	aQ = hM
	aR = hN
	goto v
an:
	if dn != 0 {
		hG = dl
		hH = dm
		bs = dn
		hI = do
		hJ = dp
		hK = dq
		hL = dr
		hM = ds
		hN = dt
		goto al
	}
	aI = dl
	aJ = dm
	aK = d
	aL = do
	aM = dp
	aN = 0
	aO = dq
	aP = dr
	aQ = ds
	aR = dt
	goto v
ao:
	ag = 0
	dl = ag
	dm = ag
	dn = hE
	do = hF
	dp = ag
	dq = 3505
	dr = ag
	ds = ag
	dt = ag
	goto an
bN:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eF < eE {
		hE = w
		hF = eE
		goto ao
	}
	eG = eF
	goto bO
ap:
	bt = hv
	bu = hw
	bv = d
	bw = hx
	bx = hy
	by = hz
	bz = hA
	bA = hB
	bB = hC
	bC = hD
	goto br
I:
	dk = 0
	hv = de
	hw = df
	hx = dg
	hy = dh
	hz = dk
	hA = di
	hB = dk
	hC = dk
	hD = dj
	goto ap
aq:
	br = 0
	de = br
	df = c
	dg = br
	dh = br
	di = 3506
	dj = br
	goto I
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e2 + 1
bS:
	jk = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[9])))
	jl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e4 == 0 {
		goto bT
	}
	jm = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, j, e3)
	a = m.M
	J = jm
bU:
	if J != 0 {
		goto bV
	}
	av = 0
	bD = j
	bE = d
	bF = av
	bG = av
	bH = 3509
	bI = av
	bJ = av
	bK = av
	goto bs
ai:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eS + 1
bW:
	eT = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[3])))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[20])))
	je = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cB, je)
	a = m.M
	if au == 0 {
		goto bX
	}
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		X = au
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eU + 1
	X = au
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	eX = m.Env.PyObject_VectorcallMethod(m, jj, b+208, int32(-2147483646), int32(0))
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto as
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto at
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if eX == 0 {
		goto bY
	}
	b8 = eX
	b9 = c
	ca = d
	cb = b
	goto bv
bQ:
	i9 = m.G31
	if x == i9 {
		goto au
	}
	ja = m.G30
	if x == ja {
		goto au
	}
	jb = m.G5
	if x != jb {
		goto bZ
	}
au:
	jc = m.G31
	eP = base.B2i32(x == jc)
b0:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto av
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	if eP != 0 {
		goto bR
	}
	goto ai
bZ:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eO < eN {
		hE = x
		hF = eN
		goto ao
	}
	eP = eO
	goto b0
bX:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto b1
	}
	jf = m.G11
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, eV, jg)
	a = m.M
	if jh == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eW = Fn411(m, cB)
	a = m.M
	if eW == 0 {
		goto aq
	}
	X = eW
	goto ar
bY:
	du = 0
	dv = 3506
	goto H
bT:
	jn = m.Env.PyObject_GetAttr(m, j, e3)
	a = m.M
	J = jn
	goto bU
bV:
	jo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[9])))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if e6 == 0 {
		goto b2
	}
	jq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, d, e5)
	a = m.M
	Y = jq
b3:
	if Y != 0 {
		goto b4
	}
	cC = 0
	de = j
	df = J
	dg = cC
	dh = cC
	di = 3509
	dj = cC
	goto I
b2:
	jr = m.Env.PyObject_GetAttr(m, d, e5)
	a = m.M
	Y = jr
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	i = m.Env.PyObject_VectorcallMethod(m, jt, b+208, int32(-2147483644), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e7 {
		goto aw
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e8
	if e8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ay:
	if i == 0 {
		du = 0
		dv = 3509
		goto H
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ju = m.G21
	if fd == ju {
		goto b5
	}
	jv = m.G20
	if fd != jv {
		goto b6
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fe != 2 {
		aw = fe
		goto az
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fg {
		fh = ff
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fg + 1
	jw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fh = jw
b7:
	cD = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fi <= 1073741823 {
		fp = fi
		fq = a9
		cG = cD
		goto aA
	}
	ax = a9
	ay = cD
aB:
	fr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fr {
		r = ax
		s = ay
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fs
	if fs == 0 {
		fz = i
		fA = ax
		fB = ay
		goto aC
	}
	r = ax
	s = ay
h:
	C = 0
	t = m.Env.PyList_New(m, C)
	a = m.M
	if t == C {
		Z = C
		aa = C
		ab = C
		ac = C
		ad = C
		ae = C
		af = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fC = b + 212
	fD = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[24])))
	if cI != jH {
		goto b8
	}
	fE = 24
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bb+fE)))
	if fF == 0 {
		goto aD
	}
	jK = m.T0[fF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bb, fC, -2147483646, 0)
	a = m.M
	p = jK
ca:
	if p != 0 {
		goto cb
	}
	bc = 0
	cK = bc
	cL = bc
	cM = bc
	cN = bc
aE:
	fM = 0
	Z = cK
	aa = cL
	ab = 0
	ac = cM
	ad = fM
	ae = fM
	af = cN
c:
	Fn369(m, ad)
	a = m.M
	Fn369(m, ae)
	a = m.M
	dl = Z
	dm = aa
	dn = t
	do = ab
	dp = ac
	dq = 3512
	dr = r
	ds = s
	dt = af
	goto an
aF:
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hr {
		goto aG
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	k3 = Fn555(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 30796
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+60307, b+144)
	a = m.M
cc:
	aH = 0
	ah = aH
	ai = d
	aj = 0
	G = K
	ak = aH
	al = 3509
	am = aH
	an = aH
	ao = aH
	goto g
J:
	Z = da
	aa = db
	ab = dc
	ac = l
	ad = L
	ae = N
	af = dd
	goto c
i:
	hp = 0
	da = hp
	db = k
	dc = bq
	dd = hp
	goto J
aH:
	da = hm
	db = 0
	dc = hn
	dd = ho
	goto J
aI:
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto aJ
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	kZ = Fn555(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 30796
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+60307, b+80)
	a = m.M
cf:
	hm = R
	hn = 0
	ho = 0
	goto aH
j:
	aG = 0
	hG = aG
	hH = aG
	bs = bm
	hI = aG
	hJ = aG
	hK = bn
	hL = bo
	hM = bp
	hN = aG
	goto al
aC:
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	r = fA
	s = fB
	goto h
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	jE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	K = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if K != 0 {
		goto cj
	}
	hq = 0
	goto aF
aL:
	ft = 0
	bm = i
	bn = 3509
	bo = ft
	bp = ft
	goto j
b6:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto ci
	}
	goto aL
aA:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fp + 1
	ax = fq
	ay = cG
	goto aB
ck:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn + 1
cl:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= fo {
		ax = ba
		ay = cF
		goto aB
	}
	fp = fo
	fq = ba
	cG = cF
	goto aA
az:
	if aw < 3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	jx = m.G1
	jy = m.G25
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, jx+124907, b+112)
	a = m.M
	goto aL
b5:
	fj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fj == 2 {
		goto ck
	}
	aw = fj
	goto az
cm:
	cE = 0
	fk = 3509
	if !(cE <= aw) {
		bm = i
		bn = fk
		bo = cE
		bp = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	fl = m.G1
	if aw == 1 {
		goto cn
	}
	fm = 30796
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+60307, b+128)
	a = m.M
	bm = i
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 125401
	goto co
cj:
	az = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if az == 0 {
		hq = 1
		goto aF
	}
	fw = 0
	jF = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jG = Fn558(m, jF)
	a = m.M
	if !(fw <= jG) {
		de = q
		df = az
		dg = fw
		dh = K
		di = 3509
		dj = 0
		goto I
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fx {
		r = K
		s = az
		goto h
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fy
	if fy != 0 {
		r = K
		s = az
		goto h
	}
	fz = q
	fA = K
	fB = az
	goto aC
aD:
	jL = m.Env.PyObject_VectorcallDict(m, bb, fC, int32(-2147483646), int32(0))
	a = m.M
	p = jL
	goto ca
b8:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+85)))
	if jI&8 == 0 {
		goto aD
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cI)+28))
	fE = jJ
	goto b9
k:
	fO = 0
	L = fO
	N = fO
	O = bh
cp:
	if aA != 0 {
		goto cq
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G20
	fP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jQ != jR {
		goto cr
	}
	if fP <= O {
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(jS+O<<2)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fQ < 1073741824 {
		fS = fQ
		cR = cP
		goto aM
	}
	cS = cP
aN:
	k = cS
	gk = O + 1
cs:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kg = m.G21
	if gl == kg {
		goto ct
	}
	kh = m.G20
	if gl != kh {
		goto cu
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gm != 2 {
		aC = gm
		goto aO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gp {
		gq = gn
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp + 1
	ki = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gq = ki
cv:
	cZ = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gr <= 1073741823 {
		gx = gr
		gy = bi
		c2 = cZ
		goto aP
	}
	aD = bi
	aE = cZ
aQ:
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		n = aD
		o = aE
		goto m
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gA
	if gA == 0 {
		gG = k
		gH = aD
		gI = aE
		goto aR
	}
	n = aD
	o = aE
m:
	if L == 0 {
		goto K
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto K
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	if N == 0 {
		goto L
	}
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gL {
		goto L
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ku = m.G36
	if kt != ku {
		goto cw
	}
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gN {
		e = n
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gN + 1
	e = n
aS:
	kv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kw = m.G36
	if kv != kw {
		goto cx
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		f = o
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gP + 1
	f = o
aT:
	kx = m.G5
	if e == kx {
		goto cy
	}
	ky = m.G5
	if f == ky {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(gR) {
		goto cz
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gS = kz * (1 - gR&3)
	if gS != 0 {
		goto cA
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gT {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gT + 1
	g = f
a:
	if g != 0 {
		goto cB
	}
	c4 = f
aU:
	g5 = 0
	Z = g5
	aa = e
	ab = c4
	ac = l
	ad = n
	ae = o
	af = g5
	goto c
aV:
	if 1073741823 < cO {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	fN = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = be
	bh = bf
	aA = bg
	goto k
cC:
	jP = *(*int32)(unsafe.Add(a, uint32(p)))
	cO = jP
	be = bd
	bf = -1
	bg = fK
	goto aV
cb:
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jM = m.G20
	if fG == jM {
		goto cD
	}
	jN = m.G21
	if fG != jN {
		goto cE
	}
cD:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if fH <= 1073741823 {
		goto cF
	}
	l = p
	bh = 0
	aA = 0
	goto k
cE:
	bd = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bd != 0 {
		goto cG
	}
	cJ = 0
	cK = cJ
	cL = p
	cM = cJ
	cN = cJ
	goto aE
cF:
	fI = fH + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	fJ = 0
	cO = fI
	be = p
	bf = fJ
	bg = fJ
	goto aV
cG:
	jO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jO)+112))
	if fK != 0 {
		goto cC
	}
	fL = 0
	cK = fL
	cL = p
	cM = bd
	cN = fL
	goto aE
cH:
	c9 = 0
	Z = c9
	aa = c9
	ab = hg
	ac = l
	ad = n
	ae = o
	af = c9
	goto c
l:
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto aW
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	Fn369(m, L)
	a = m.M
	Fn369(m, N)
	a = m.M
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[25])))
	P = m.Env.PyUnicode_Join(m, jX, t)
	a = m.M
	if P != 0 {
		goto cI
	}
	bm = t
	bn = 3512
	bo = r
	bp = s
	goto j
cq:
	fT = m.T0[aA].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if fT != 0 {
		k = fT
		gk = O
		goto cs
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto l
	}
	jT = m.G22
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = Fn441(m, fU, jU)
	a = m.M
	if jV != 0 {
		goto cJ
	}
	cT = 0
	hm = cT
	hn = cT
	ho = cT
	goto aH
aM:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fS + 1
	cS = cR
	goto aN
cr:
	if fP <= O {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l+16+O<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fR {
		cS = cQ
		goto aN
	}
	fS = fR
	cR = cQ
	goto aM
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cI:
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		goto aX
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fY
	if fY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[5])))
	v = Fn383(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[8])))
	h = Fn762(m, fZ+916632, P, j0)
	a = m.M
	if h != 0 {
		goto cK
	}
	bL = d
	bM = b
	bN = c
	bO = v
	bP = P
	bQ = 3513
	bR = r
	bS = s
	bT = 0
	goto bt
aY:
	dw = P
	dx = 3513
	dy = r
	dz = s
	goto ak
cK:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j1 = m.G17
	if f0 != j1 {
		f1 = m.G1
		j2 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+30561, b+96)
		a = m.M
		cU = 0
		hv = cU
		hw = h
		hx = v
		hy = cU
		hz = P
		hA = 3513
		hB = r
		hC = s
		hD = cU
		goto ap
	}
	j6 = m.G31
	if h == j6 {
		goto aZ
	}
	j7 = m.G30
	if h == j7 {
		goto aZ
	}
	j8 = m.G5
	if h != j8 {
		goto cL
	}
aZ:
	j9 = m.G31
	f5 = base.B2i32(h == j9)
cM:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if f5 != 0 {
		goto cN
	}
	if 1073741823 < Q {
		goto a0
	}
	f6 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	ka = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[8])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f7 {
		D = cV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = f7 + 1
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[8])))
	D = kc
d:
	kd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ke = m.G43
	if kd == ke {
		goto cO
	}
	gc = -2147483645
	cY = 0
	aB = v
	gd = b + 208 | 4
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	kf = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	gf = Fn400(m, aB, gd, gc)
	a = m.M
	Fn369(m, cY)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a2:
	if gf == 0 {
		goto aY
	}
	dD = gf
	dE = c
	dF = d
	dG = b
	a1 = P
	a2 = r
	a3 = s
	goto bu
cL:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if f2 <= f3 {
		f5 = f3
		goto cM
	}
	f4 = 0
	aI = f4
	aJ = h
	aK = d
	aL = v
	aM = f2
	aN = P
	aO = 3513
	aP = r
	aQ = s
	aR = f4
	goto v
cN:
	if 1073741823 < Q {
		D = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	if Q == 1073741823 {
		D = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		D = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = h
	goto d
cO:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < f8 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = f8 + 1
cQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < f9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = f9 + 1
cR:
	ga = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ga {
		goto a3
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gb
	if gb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	gc = 4
	cY = cX
	aB = cW
	gd = b + 208
	goto cP
aR:
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	n = gH
	o = gI
	goto m
cu:
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u != 0 {
		goto cS
	}
	bq = 0
	goto i
aP:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gx + 1
	aD = gy
	aE = c2
	goto aQ
cT:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gv {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gv + 1
cU:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gw {
		aD = bj
		aE = c1
		goto aQ
	}
	gx = gw
	gy = bj
	c2 = c1
	goto aP
aO:
	if aC < 3 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kj = m.G1
	kk = m.G25
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, kj+124907, b+48)
	a = m.M
	bq = 0
	goto i
ct:
	gs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gs == 2 {
		goto cT
	}
	aC = gs
	goto aO
cV:
	c0 = 0
	if aC < c0 {
		bq = c0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	gt = m.G1
	if aC == 1 {
		goto cW
	}
	gu = 30796
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+60307, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 125401
	goto cX
cS:
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gB {
		goto a4
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gC
	if gC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	kq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(kq)+112))
	R = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if R == 0 {
		hh = 0
		goto aI
	}
	aF = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aF == 0 {
		hh = 1
		goto aI
	}
	gD = 0
	kr = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ks = Fn558(m, kr)
	a = m.M
	if !(gD <= ks) {
		da = R
		db = gD
		dc = aF
		dd = u
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gE {
		n = R
		o = aF
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gF
	if gF != 0 {
		n = R
		o = aF
		goto m
	}
	gG = u
	gH = R
	gI = aF
	goto aR
a5:
	goto cH
cw:
	gO = m.Env.PyNumber_Long(m, n)
	a = m.M
	if gO != 0 {
		e = gO
		goto aS
	}
	hg = 0
	goto a5
cB:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g8 {
		goto a7
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g9
	if g9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	kU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kV = m.G17
	if kU != kV {
		goto cY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	if ha <= 1073741823 {
		goto cZ
	}
	E = g
N:
	kX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kX <= c7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c7 + 1
	kY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(kY+c7<<2))) = E
	bl = 0
O:
	if bl == 0 {
		L = n
		N = o
		O = gk
		goto cp
	}
	hg = E
	goto a5
cx:
	gQ = m.Env.PyNumber_Long(m, o)
	a = m.M
	if gQ != 0 {
		f = gQ
		goto aT
	}
	c4 = 0
	goto aU
cy:
	kS = m.G5
	kT = m.Env.PyNumber_Xor(m, kS, f)
	a = m.M
	g = kT
	goto a
M:
	kF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kF)+48))
	if g0 == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+56))
	if g1 == 0 {
		goto n
	}
	kG = m.G41
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if kG != g2 {
		g = g2
		goto a
	}
	kH = m.G41
	g3 = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < g3 {
		goto n
	}
	kI = m.G41
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = g4
	if g4 != 0 {
		goto n
	}
	kJ = m.G41
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 94
	kK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kL
	kO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 208
	kP = m.G10
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+125184, b+32)
	a = m.M
	c4 = f
	goto aU
a8:
	kD = m.G36
	gY = *(*int32)(unsafe.Add(a, uint32(kD)+48))
	if gY == 0 {
		goto M
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+56))
	if gZ == 0 {
		goto M
	}
	kE = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	g = kE
	goto a
cz:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kC&1 == 0 {
		goto a8
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gX {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gX + 1
	g = e
	goto a
cA:
	gU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(gU) {
		goto a8
	}
	kA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gV = kA * (1 - gU&3)
	if gV != 0 {
		goto c1
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gW {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gW + 1
	g = e
	goto a
c1:
	kB = m.Env.PyLong_FromSsize_t(m, gV^gS)
	a = m.M
	g = kB
	goto a
a9:
	if 1073741823 < c6 {
		E = bk
		goto N
	}
	hd = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hd
	if hd != 0 {
		E = bk
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = bk
	goto N
cY:
	hc = m.Env.PyObject_Str(m, g)
	a = m.M
	if hc != 0 {
		goto c2
	}
	c5 = 0
	Z = g
	aa = c5
	ab = c5
	ac = l
	ad = n
	ae = o
	af = c5
	goto c
cZ:
	hb = ha + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = hb
	c6 = hb
	bk = g
	goto a9
c2:
	kW = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = kW
	bk = hc
	goto a9
c0:
	c8 = m.Env.PyList_Append(m, t, E)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < he {
		bl = c8
		goto O
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hf
	if hf != 0 {
		bl = c8
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = c8
	goto O
cg:
	hl = 125401
	goto ch
cd:
	hu = 125401
	goto ce
}
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i3 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + 42274
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 30796
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aZ+124823, b+16)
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
	Fn389(m, gc+42263, 6441, gc+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 42274
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9 + 30796
	i0 = m.G10
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, a9+124823, b+48)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[29])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[30])))
	if cf < 1 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if gt != 12 {
		goto T
	}
	cg = m.G1
	ch = cf + -1
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[30]))) = ch
	am = *(*int32)(unsafe.Add(a, uint32(cg+916500+ch<<2)+uint32(_consts[31])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[32])))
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
	af = Fn400(m, ao, cx, cy)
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
	cE = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[33])))
	if cD == gF {
		goto a0
	}
	gH = m.G28
	if cD != gH {
		goto a1
	}
a0:
	gI = Fn784(m, d, cE)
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
	Fn389(m, fF+42263, l, fF+2451)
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
	gl = Fn526(m, l3, bY, b+80, br, b+112, l2, aY, gk+42274, br)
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
	gg = Fn526(m, l3, bY, b+80, bl, b+112, l2, aY, gf+42274, bl)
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
	Fn389(m, ck+42263, 6441, ck+2451)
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
	Fn389(m, cH+42263, 6459, cH+2451)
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
	cs = Fn411(m, bw)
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
	ds = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[34])))
	if dr == hi {
		goto bv
	}
	hk = m.G28
	if dr != hk {
		goto bw
	}
bv:
	hl = Fn784(m, d, ds)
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
	gS = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gT
	cS = b + 80 | 4
	gU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[24])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[36])))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[37])))
	if cY < 1 {
		goto aj
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if g3 != 28 {
		goto aj
	}
	cZ = m.G1
	c0 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[37]))) = c0
	W = *(*int32)(unsafe.Add(a, uint32(cZ+916500+c0<<2)+uint32(_consts[38])))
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
	g7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39])))
	g8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[40])))
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[41])))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[42])))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	at = Fn795(m, g7, g6+89, g8, C, g9, ha, hb)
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[44])))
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
	Fn389(m, dh+33191, a2, dh+2451)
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
	iL = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[3])))
	bP = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[45])))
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
	aC = Fn400(m, aB, e7, e6)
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
	iS = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[46])))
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
	aE = Fn592(m, aC, iX, fi)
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
	bO = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[10])))
	eX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eX {
		A = bO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eX + 1
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[10])))
	A = iK
	goto i
bM:
	F = Fn628(m, z, ah, 0)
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
	dG = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[10])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[47])))
	if dK == hC {
		goto bQ
	}
	hE = m.G28
	if dK != hE {
		goto bR
	}
bQ:
	hF = Fn784(m, d, dL)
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
	dz = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[48])))
	if dy == hr {
		goto bU
	}
	ht = m.G28
	if dy != ht {
		goto bV
	}
bU:
	hu = Fn784(m, d, dz)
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
	dB = Fn592(m, X, hw, dA)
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
	it = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[49])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[47])))
	if ei == h7 {
		goto b2
	}
	h9 = m.G28
	if ei != h9 {
		goto b3
	}
b2:
	ia = Fn784(m, d, ej)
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
	dJ = Fn424(m, hB)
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
	dM = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[50])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[51])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[52])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[53])))
	hN = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[51])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[54])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[52])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[47])))
	if dZ == hS {
		goto b9
	}
	hU = m.G28
	if dZ != hU {
		goto ca
	}
b9:
	hV = Fn784(m, d, d0)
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
	E = Fn784(m, n, Y)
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
	ag = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[55])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d6 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[56])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = eb + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h2
		h3 = m.G10
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, eb+30561, b)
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
	ek = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[49])))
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
	er = Fn424(m, iq)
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
	ey = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[57])))
	if ex == iu {
		goto cs
	}
	iw = m.G28
	if ex != iw {
		goto ct
	}
cs:
	ix = Fn784(m, d, ey)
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
	eF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[58])))
	if eE == iD {
		goto cy
	}
	iF = m.G28
	if eE != iF {
		goto cz
	}
cy:
	iG = Fn784(m, d, eF)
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
	a3 = Fn628(m, F, ai, eS)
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
	e1 = Fn411(m, bP)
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
	fh = Fn411(m, bS)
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
	fp = Fn400(m, aF, fn, fo)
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
func Fn9599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9221(m, ad)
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
	Fn9526(m)
	a = m.M
	Fn9193(m, gw+34196, au, gw+967)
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
	iu = m.G71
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
	iw = Fn9211(m, X, Q)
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
	Fn9193(m, bh+34162, 614, bh+967)
	a = m.M
	Fn9194(m, l1, b+48, b+52, b+56)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[59])))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[60])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[61])))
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
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[62])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[63])))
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
	eM = Fn9534(m, l0, V, b+60)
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
	Fn9238(m, h7, h8, h9, ia)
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
	Fn9145(m, ao)
	a = m.M
	Fn9145(m, ao)
	a = m.M
	Fn9145(m, ao)
	a = m.M
	Fn9145(m, ao)
	a = m.M
	Fn9145(m, ao)
	a = m.M
	dU = m.G1
	Fn9193(m, dU+34162, 615, dU+967)
	a = m.M
	Fn9194(m, l1, b+56, b+52, b+48)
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
	aF = Fn9244(m, aD, aE, 0)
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
	dZ = Fn9534(m, l0, aF, b+60)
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
	dL = Fn9534(m, l0, hF, b+60)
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
	m.Env.PyErr_SetString(m, gG, gE+79133)
	a = m.M
	aR = bw
	aS = ch
	goto i
bj:
	gH = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[64])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[65])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[66])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[59])))
	bB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[67])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[68])))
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
	cA = Fn9213(m, bB)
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
	cF = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[69])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[70])))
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[71])))
	az = m.Env.PyObject_VectorcallMethod(m, he, b, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9145(m, ag)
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
	Fn9191(m, l1, b+44, b+40, b+36)
	a = m.M
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[72])))
	N = Fn9197(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	if N == c9 {
		goto a
	}
	hh = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[73])))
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
	aB = Fn9203(m, aA, di, dj, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn9145(m, bL)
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[74])))
	ah = Fn9600(m, aB, hp)
	a = m.M
	if ah == 0 {
		goto a
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[75])))
	x = Fn9600(m, aB, hr)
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
	ai = Fn9203(m, aC, dr, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	Fn9145(m, bN)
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
	dx = Fn9534(m, l0, ai, b+60)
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
	Fn9231(m, l0+16)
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
	ij = m.Env.Py_EnterRecursiveCall(m, ii+19531)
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
	m.Env.PyErr_SetString(m, in, il+56327)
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
	fj = Fn9213(m, b9)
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
	i0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ar = Fn9547(m, b+24, 3, i2+67, fr<<25>>31+int32(uint32(fr)>>2)&7)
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[78])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i7
	aa = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[80])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[65])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[81])))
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
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[82])))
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
	Fn9145(m, jg)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9145(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9145(m, ji)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9195(m, l1, jj, jk, jl)
	a = m.M
	goto k
}
func Fn10874(m *base.Module, l0 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[83])))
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
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[83]))) = l0
	aM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[84]))) = aM
	a4 = 0
	if aM != 0 {
		goto ah
	}
	c = a4
	d = 1
a:
	j5 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[83])))
	if fs == 0 {
		goto ai
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[84])))
	if c^1|base.B2i32(j7 == 0) != 0 {
		a3 = fs
		goto aj
	}
	bG = m.G1
	Fn10888(m, bG+24182, d, bG+1175)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[83])))
	if ft == 0 {
		goto f
	}
	a3 = ft
aj:
	j8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[83]))) = 0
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[83])))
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
	m.Env.PyErr_SetString(m, fB, fz+120093)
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
	bN = m.Env.PyImport_AddModuleRef(m, bM+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[85]))) = bN
	if bN == 0 {
		c = a4
		d = 1
		goto a
	}
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[86]))) = bP
	if bP == 0 {
		c = a4
		d = 1
		goto a
	}
	bQ = 0
	a5 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[83])))
	fD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	fE = m.Env.PyObject_SetAttrString(m, fC, a5+106005, fD)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a7 + 24187
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a7 + 61814
	bS = e + 48
	fG = m.Env.PyOS_snprintf(m, bS, int32(200), a7+92658, e+bR)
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
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[87]))) = bV
	if bV == 0 {
		c = bU
		d = 1
		goto a
	}
	bW = 0
	bX = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, bX+125401, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[88]))) = bY
	if bY == 0 {
		c = bW
		d = 1
		goto a
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyUnicode_FromStringAndSize(m, b0+125401, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[89]))) = b1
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
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ+512608+ba))))
	Y = b3
	aN = fK | 65280
	L = ba + 1
ap:
	if aN&1 == 0 {
		goto aq
	}
	fL = m.G1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+512608+L))))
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
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+512000+aR))))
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
	b6 = fN + 512608 + L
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
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+512608+L+2))))
	bc = L + 3
	aO = fP
	bd = an<<7&16256 + bb
	goto q
at:
	j2 = m.G1
	j3 = m.G6
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	m.Env.PyErr_SetString(m, j4, j2+90949)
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
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(ce+512560+aU+48))))
	cf = fU & 511
	cg = m.Env.PyBytes_FromStringAndSize(m, am+bi, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce+994980+aU+756))) = cg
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
	*(*int32)(unsafe.Add(a, uint32(fT+994980+aR+160))) = aT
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
	fW = *(*int32)(unsafe.Add(a, uint32(fV+994980+bl)))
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
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[90]))) = co
	if co == aV {
		c = aV
		d = cm
		goto a
	}
	cp = 1
	fZ = m.G1
	cq = m.Env.PyLong_FromLong(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[91]))) = cq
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
	ct = Fn10875(m, 0, cs+851840, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[92]))) = ct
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[92])))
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
	cz = Fn10875(m, cw, cx+851928, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[93]))) = cz
	if cz == cy {
		goto aI
	}
	cA = m.G1
	cB = 0
	cC = Fn10875(m, cB, cA+851948, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[94]))) = cC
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[95])))
	if ga == 0 {
		goto aK
	}
	bn = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[83])))
	gc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[96])))
	gd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[97])))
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
	gg = m.Env.PyDict_GetItemString(m, bo, gf+24187)
	a = m.M
	if gg != 0 {
		goto aL
	}
	cD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[83])))
	gi = m.Env.PyDict_SetItemString(m, bo, cD+24187, gh)
	a = m.M
	if gi < 0 {
		goto e
	}
aL:
	z = m.G1
	bp = m.G9
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101]))) = z + 995684
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102]))) = z + 995596
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103]))) = z + 995556
	gj = Fn10876(m)
	a = m.M
	if gj < 0 {
		goto e
	}
	gk = Fn10877(m)
	a = m.M
	if gk < 0 {
		goto e
	}
	gl = Fn10878(m)
	a = m.M
	if gl < 0 {
		goto e
	}
	gm = Fn10879(m)
	a = m.M
	if gm < 0 {
		goto e
	}
	w = 1
	bq = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
	gp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[92])))
	cw = f5
	goto s
aM:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[106])))
	aW = 0
	Z = Fn10880(m, gt, aW, aW, aW, aW)
	a = m.M
	if Z == 0 {
		c = w
		d = 3
		goto a
	}
	cE = 0
	cF = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[84])))
	gv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[106])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[107])))
	aa = Fn10880(m, gy, ap, ap, ap, ap)
	a = m.M
	if aa == 0 {
		c = w
		d = 4
		goto a
	}
	cI = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[84])))
	gA = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[107])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[108])))
	ab = Fn10880(m, gD, aq, aq, aq, aq)
	a = m.M
	if ab == 0 {
		c = w
		d = 5
		goto a
	}
	cL = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[84])))
	gF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[108])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[109])))
	ac = Fn10880(m, gI, ar, ar, ar, ar)
	a = m.M
	if ac == 0 {
		c = w
		d = 6
		goto a
	}
	cO = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[84])))
	gK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[109])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[110])))
	ad = Fn10880(m, gN, as, as, as, as)
	a = m.M
	if ad == 0 {
		c = w
		d = 7
		goto a
	}
	cR = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[84])))
	gP = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[110])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[111])))
	af = Fn10880(m, gS, ae, ae, ae, ae)
	a = m.M
	if af == 0 {
		c = w
		d = 8
		goto a
	}
	cU = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[84])))
	gU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[111])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[113])))
	cX = 1
	gY = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[114])))
	N = Fn10880(m, gX, e+48, cX, gY, cX)
	a = m.M
	if N == 0 {
		c = 1
		d = 9
		goto a
	}
	cY = 9
	gZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[112])))
	ag = Fn10881(m, N, cZ)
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
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[84])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[113])))
	c5 = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[114])))
	O = Fn10880(m, g4, e+48, c5, g5, c5)
	a = m.M
	if O == 0 {
		c = 1
		d = 10
		goto a
	}
	c6 = 10
	g6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[115])))
	ah = Fn10881(m, O, c7)
	a = m.M
	if ah == 0 {
		aG = c6
		aH = O
		goto g
	}
	c8 = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[84])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[113])))
	dd = 1
	hc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[114])))
	P = Fn10880(m, hb, e+48, dd, hc, dd)
	a = m.M
	if P == 0 {
		c = 1
		d = 11
		goto a
	}
	de = 11
	hd = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[116])))
	ai = Fn10881(m, P, df)
	a = m.M
	if ai == 0 {
		aG = de
		aH = P
		goto g
	}
	dg = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[84])))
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
	hh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[113])))
	dl = 1
	hj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[114])))
	Q = Fn10880(m, hi, e+48, dl, hj, dl)
	a = m.M
	if Q == 0 {
		c = 1
		d = 12
		goto a
	}
	dm = 12
	hk = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[117])))
	aj = Fn10881(m, Q, dn)
	a = m.M
	if aj == 0 {
		aG = dm
		aH = Q
		goto g
	}
	do = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[84])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[113])))
	dt = 1
	hq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[114])))
	R = Fn10880(m, hp, e+48, dt, hq, dt)
	a = m.M
	if R == 0 {
		c = 1
		d = 13
		goto a
	}
	du = 13
	hr = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[118])))
	ak = Fn10881(m, R, dv)
	a = m.M
	if ak == 0 {
		aG = du
		aH = R
		goto g
	}
	dw = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[84])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[107])))
	D = Fn10882(m, hw)
	a = m.M
	if D == 0 {
		c = 1
		d = 15
		goto a
	}
	hx = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[119])))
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
	p = Fn10883(m, o)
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
	v = Fn10884(m, p)
	a = m.M
	if v == 0 {
		q = aX
		r = o
		s = 0
		t = p
		goto d
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[120])))
	hB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[121])))
	dN = 0
	i = Fn10885(m, v, p, dM, dM, hB, dN)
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
	hD = m.Env.PyDict_SetItemString(m, i, hC+106098, o)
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[122])))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[123])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[124])))
	dW = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[125])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[126])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[127])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[120])))
	T = Fn10886(m, v, hR, p, i)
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
	hT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[84])))
	hU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[120])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[87])))
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[128])))
	hX = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[121])))
	hY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[129])))
	b = Fn10885(m, eb, hW, ec, ec, hX, hY)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[130])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[131])))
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
	h7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[132])))
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[84])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[133])))
	A = Fn10887(m, at+851680, 0, h7, h8, h9, ia)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[134])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[135])))
	ij = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[121])))
	ik = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[84])))
	il = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[136])))
	E = Fn10887(m, av+851696, bx, ii, ij, ik, il)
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
	ek = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[137])))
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
	is = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[138])))
	it = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[121])))
	iu = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[84])))
	iv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[139])))
	F = Fn10887(m, aw+851712, by, is, it, iu, iv)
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
	ep = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[140])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[141])))
	iD = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[121])))
	iE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[84])))
	iF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[142])))
	G = Fn10887(m, ax+851728, bz, iC, iD, iE, iF)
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
	eu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[143])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144])))
	iN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[121])))
	iO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[84])))
	iP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[145])))
	H = Fn10887(m, ay+851744, bA, iM, iN, iO, iP)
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
	ez = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[146])))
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
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[147])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[148])))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[149])))
	C = Fn10887(m, az+851760, eD, i0, i1, i2, i3)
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
	eE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[150])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[151])))
	jb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[121])))
	jc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[84])))
	jd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[152])))
	I = Fn10887(m, aB+851776, eJ, ja, jb, jc, jd)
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
	eK = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[153])))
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
	jk = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[154])))
	jl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[121])))
	jm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[84])))
	jn = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[155])))
	J = Fn10887(m, aC+851792, eP, jk, jl, jm, jn)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[156])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[87])))
	jv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[128])))
	jw = m.G8
	U = Fn10886(m, jw, jv, ju, b)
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
	jy = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[84])))
	jz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[128])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[130])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[131])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[150])))
	jK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[121])))
	jL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[84])))
	jM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[157])))
	K = Fn10887(m, aD+851808, bD, jJ, jK, jL, jM)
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
	jO = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[84])))
	jP = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[150])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[158])))
	jS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[121])))
	jT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[84])))
	jU = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[159])))
	V = Fn10887(m, aF+851824, e8, jR, jS, jT, jU)
	a = m.M
	if V == 0 {
		c = 1
		d = 208
		goto a
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e9 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[84])))
	jX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[158])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[84])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[160])))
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
	m.Env.PyErr_SetString(m, kc, ka+24182)
	a = m.M
	goto f
ak:
	fw = 0
	goto al
}
func Fn14402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, cK, b, a3, Z, a4, az, a5, aA, a6, aB, a7, aC, cL, cM, aD int32
	var a8, aE, a9, aF, ba, aa, cN, cO, cP, aG, cQ, cR, bb, bc, aH, aI int32
	var cS, aJ, aK, x, y, cT, cU, cV, cW, bd, ab, z, cX, aL, cY, cZ int32
	var be, c0, h, bf, bg, c1, c2, c, G, d, H, bh, bi, aM, bj, c3 int32
	var g, bk, bl, n, c4, aN, o, c5, bm, aO, bn, aP, bo, c6, e, p int32
	var f, bp, c7, c8, I, J, bq, br, aQ, aR, bs, bt, j, ac, ad, q int32
	var A, bu, bv, bw, bx, c9, by, bz, bA, bB, bC, bD, bE, da, db, K int32
	var dc, r, k, dd, bF, de, df, dg, dh, di, aS, bG, aT, bH, dj, bI int32
	var aU, bJ, dk, dl, aV, dm, ae, bK, af, bL, bM, bN, bO, ag, bP, bQ int32
	var bR, bS, ah, bT, bU, bV, ai, bW, bX, bY, bZ, L, N, aj, b0, b1 int32
	var O, P, b2, b3, aW, aX, b4, b5, l, s, ak, al, b6, b7, b8, b9 int32
	var ca, dn, do, cb, cc, dp, cd, ce, am, aY, aZ, a0, a1, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, Q, R, S, T, U, V, dq, B, C int32
	var D, E, F, an, ao, ap, aq, ar, cp, cq, i, t, u, v, w, cr int32
	var cs, ct, cu, cv, cw, as, cx, cy, at, cz, cA, au, cB, cC, W, av int32
	var dr, ds, dt, aw, cD, cE, ax, cF, cG, ay, cH, cI, cJ, X, Y int32
	var du, dv int64
	_, _ = cP, dt
	a2 = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a3 = m.G1
	du = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	if l3 == a2 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto b
	}
	if Z == 0 {
		goto F
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 58038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 30796
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aa+124823, b)
	a = m.M
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cF {
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG
	if cG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
k:
	cJ = m.G1
	Fn14065(m, cJ+58027, 534, cJ+2827)
	a = m.M
	X = b
	Y = 0
d:
	m.G0 = X + 96
	return Y
b:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 58038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 30796
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+124823, b+32)
	a = m.M
	goto b
U:
	W = y + 2
	goto a
V:
	W = y + 3
	goto a
W:
	W = l2 + aI
	goto a
e:
	ab = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	be = 536
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[165])))
	h = Fn14054(m, c0, b+64, 2)
	a = m.M
	if h != 0 {
		goto X
	}
	bf = 0
	aY = bf
	aZ = ab + 2827
	a0 = bf
	a1 = be
I:
	ck = aY
	cl = aZ
	cm = a0
	cn = a1
	co = 0
Y:
	Q = ck
	R = cl
	S = cm
	T = 0
	U = cn
	V = co
f:
	dq = m.G1
	Fn14065(m, dq+58027, U, R)
	a = m.M
	B = Q
	C = S
	D = T
	E = V
	F = 0
g:
	if B == 0 {
		i = b
		t = C
		u = D
		v = E
		w = F
		goto l
	}
	an = B
	ao = C
	ap = D
	aq = E
	ar = F
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		i = b
		t = ao
		u = ap
		v = aq
		w = ar
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		i = b
		t = ao
		u = ap
		v = aq
		w = ar
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	i = b
	t = ao
	u = ap
	v = aq
	w = ar
l:
	if t == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if v == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if as == 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cx {
		goto p
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cy
	if cy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if at == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if au == 0 {
		X = i
		Y = w
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		X = i
		Y = w
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		X = i
		Y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	X = i
	Y = w
	goto d
J:
	bb = 3
	bc = l2 & bb
	if bc == bb {
		aK = l2
		goto aa
	}
	aH = b + 80 + l2<<2
	aI = 0
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cS == 0 {
		goto W
	}
	aJ = aI + 1
	if bc^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto ab
	}
	aK = l2 + aJ
aa:
	if uint32(l2) < 3 {
		goto e
	}
	x = b + 80 + aK<<2
	y = aK
ac:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if cT == 0 {
		W = y
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cU != 0 {
		goto ad
	}
	W = y + 1
	goto a
R:
	aG = 0
	cQ = m.G1
	cR = Fn14322(m, l3, a4, b+64, aG, b+80, l2, Z, cQ+58038, aG)
	a = m.M
	if cR < aG {
		goto b
	}
	goto J
F:
	if l2 != 3 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	goto e
G:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = 0
	cL = m.G1
	cM = Fn14322(m, l3, a4, b+64, aC, b+80, l2, Z, cL+58038, aC)
	a = m.M
	if cM < aC {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto J
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a6 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a6 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	goto G
S:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a5 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a5 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	goto H
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cV == 0 {
		goto U
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cW == 0 {
		goto V
	}
	bd = y + 4
	if bd != 3 {
		x = x + 16
		y = bd
		goto ac
	}
	goto e
K:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	ck = c
	cl = cg
	cm = ch
	cn = ci
	co = cj
	goto Y
X:
	bg = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[164])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[163])))
	c = Fn14055(m, h, c2)
	a = m.M
	if c == 0 {
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	d = Fn14055(m, h, c1)
	a = m.M
	if d == 0 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	if H == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bj {
		g = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bj + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	g = c3
ak:
	if h != 0 {
		goto al
	}
	bk = 536
am:
	bl = b + 68
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aN = c4
an:
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	if o == 0 {
		goto ao
	}
	c5 = m.G5
	if o != c5 {
		goto ap
	}
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bm != 0 {
		aN = bm
		goto an
	}
	aO = 0
	e = aO
	p = aO
	f = aO
aq:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = m.G43
	if c7 == c8 {
		goto as
	}
	j = 0
	ac = bl
	ad = -2147483646
	q = c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	A = Fn14063(m, q, ac, ad)
	a = m.M
	if j == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	c9 = m.G1
	if A == 0 {
		goto at
	}
	if f == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
au:
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G43
	if da == db {
		goto av
	}
	l = 0
	s = d
	ak = -2147483646
	al = bl
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	b6 = Fn14063(m, s, al, ak)
	a = m.M
	if l == 0 {
		goto z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dn = m.G1
	if b6 == 0 {
		goto aw
	}
	an = c
	ao = d
	ap = A
	aq = g
	ar = b6
	goto Z
L:
	do = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if cb <= 1073741823 {
		goto ax
	}
	aY = c
	aZ = do + 2827
	a0 = 0
	a1 = be
	goto I
al:
	bk = 0
	goto am
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bn + 1
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bo + 1
az:
	c6 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	e = c6
	p = o
	f = aP
	goto aq
as:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bq + 1
aA:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = br + 1
aB:
	aQ = 3
	aR = b + 64
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		j = J
		ac = aR
		ad = aQ
		q = I
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		j = J
		ac = aR
		ad = aQ
		q = I
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = J
	ac = aR
	ad = aQ
	q = I
	goto t
av:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
aC:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b3 + 1
aD:
	aW = 3
	aX = b + 64
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		l = P
		s = O
		ak = aW
		al = aX
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		l = P
		s = O
		ak = aW
		al = aX
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = P
	s = O
	ak = aW
	al = aX
	goto y
at:
	K = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dc = m.G4
	if K == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	if r != k {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	af = K
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = p
	if ag == 0 {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ah = 0
	if e != 0 {
		goto aH
	}
	B = c
	C = d
	D = ah
	E = g
	F = z
	goto g
h:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = p
	if ai == 0 {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if A != 0 {
		goto aI
	}
	L = 539
aJ:
	if A != 0 {
		goto aK
	}
	N = c9 + 2827
aL:
	aj = 0
	if e == aj {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	cf = e
	cg = N
	ch = d
	ci = L
	cj = g
	goto K
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if bF&67108864 == 0 {
		goto aM
	}
	de = Fn14368(m, r, k)
	a = m.M
	aV = de
P:
	if aV == 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+88))
	ae = dm
Q:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bK
	if ae == bK {
		goto A
	}
	af = ae
	goto aF
aM:
	df = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	if -1 < dg {
		goto i
	}
	if -1 < bF {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if dh&1073741824 == 0 {
		goto i
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if di&64 == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if aS == 0 {
		goto aN
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if bG < 1 {
		goto h
	}
	aT = aS + 16
	bH = bG
aO:
	dj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dj == k {
		ae = K
		goto Q
	}
	bI = bH + -1
	if bI == 0 {
		goto h
	}
	aT = aT + 4
	bH = bI
	goto aO
i:
	dl = m.Env.PyErr_GivenExceptionMatches(m, r, k)
	a = m.M
	aV = dl
	goto P
aN:
	aU = r
aP:
	if aU == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if bJ != k {
		aU = bJ
		goto aP
	}
	ae = K
	goto Q
aQ:
	dk = m.G14
	aV = base.B2i32(k == dk)
	goto P
aH:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(bT <= 1073741823) {
		B = c
		C = d
		D = ah
		E = g
		F = z
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		B = c
		C = d
		D = ah
		E = g
		F = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	B = c
	C = d
	D = ah
	E = g
	F = z
	goto g
aI:
	L = bk
	goto aJ
aK:
	N = 0
	goto aL
aw:
	Q = c
	R = dn + 2827
	S = d
	T = A
	U = 542
	V = g
	goto f
ax:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	dp = m.G1
	cd = dp + 2827
	ce = 536
	am = 0
	if cc == am {
		cf = h
		cg = cd
		ch = am
		ci = ce
		cj = am
		goto K
	}
	aY = c
	aZ = cd
	a0 = am
	a1 = ce
	goto I
}
