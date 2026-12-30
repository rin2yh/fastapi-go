//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p50"
	"unsafe"
)

func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc + 67509
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc + 24710
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bc+98279, b+16)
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
	Fn393(m, hL+67490, 2676, hL+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS + 67509
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS + 24710
	kC = m.G10
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bS+98279, b+48)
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
	Fn393(m, ho+67490, p, ho+1936)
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
	hX = Fn529(m, l3, cV, b+96, b3, b+80, l2, bb, hW+67509, b3)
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
	hS = Fn529(m, l3, cV, b+96, bZ, b+80, l2, bb, hR+67509, bZ)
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
	dn = Fn404(m, aw, dl, dm)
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
	f = Fn404(m, O, bj, bk)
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
	ak = Fn649(m, K, L)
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
	dg = Fn415(m, b9)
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
	dy = Fn415(m, cc)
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
	dH = Fn404(m, ay, dF, dG)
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
	dR = Fn579(m, H, i)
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
	dX = Fn415(m, cf)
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
	ah = Fn399(m, I, i, ch)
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
	aB = Fn595(m, D, ai, ci)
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
	eo = Fn404(m, aC, em, en)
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
	u = Fn399(m, ak, i, eK)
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
	eN = Fn405(m, u, i8)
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
	eR = Fn415(m, cn)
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
	e9 = Fn404(m, aE, e8, e7)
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
		jH = Fn539(m, z, b8)
		a = m.M
		e = jH
		goto aT
	}
cM:
	jI = Fn540(m, z, b8)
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
	jZ = m.Env.PyErr_Format(m, jY, jW+67404, b)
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
	f1 = Fn428(m, j7)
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
	gu = Fn415(m, cD)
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
	gD = Fn404(m, aL, gB, gC)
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
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 70717
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 24710
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 5792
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
	iD = m.Env.PyErr_Format(m, iC, aq+98279, b)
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
	Fn393(m, iq+70698, 3445, iq+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 70717
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 24710
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+98279, b+160)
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
	a8 = Fn404(m, as, d5, d6)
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
	Fn393(m, h1+70698, b5, h1+1936)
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
	it = Fn529(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+70717, co)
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
	dT = aq + 6863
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
	d0 = Fn415(m, ct)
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
	eh = Fn415(m, cw)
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
	eW = Fn415(m, cB)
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
	Fn373(m, ad)
	a = m.M
	Fn373(m, ae)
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
	k3 = Fn558(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 24710
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+49421, b+144)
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
	kZ = Fn558(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 24710
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+49421, b+80)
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
	jA = m.Env.PyErr_Format(m, jz, jx+98363, b+112)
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
	fm = 24710
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+49421, b+128)
	a = m.M
	bm = h
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 98896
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
	jG = Fn561(m, jF)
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
	Fn373(m, L)
	a = m.M
	Fn373(m, N)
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
	jV = Fn445(m, fU, jU)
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
	v = Fn387(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[8])))
	g = Fn765(m, fZ+772520, P, j0)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+24481, b+96)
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
	gf = Fn404(m, aB, gd, gc)
	a = m.M
	Fn373(m, cY)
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
	km = m.Env.PyErr_Format(m, kl, kj+98363, b+48)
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
	gu = 24710
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+49421, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 98896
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
	ks = Fn561(m, kr)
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
	kR = m.Env.PyErr_Format(m, kQ, kO+98679, b+32)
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
	hl = 98896
	goto ch
cd:
	hu = 98896
	goto ce
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jV = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 13646
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 24710
	hV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	ds = aV + 5792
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
	hY = m.Env.PyErr_Format(m, hX, aV+98279, b)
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
	Fn393(m, hL+13627, 3771, hL+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8 + 13646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8 + 24710
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, b8+98279, b+32)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[16])))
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
	dJ = Fn404(m, aX, dG, dH)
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
	Fn393(m, hk+13627, r, hk+1936)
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
	hO = Fn529(m, l3, l1+l2<<2, b+80, ch, b+64, l2, cd, hN+13646, ch)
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
	ds = aV + 6863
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
	id = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[3])))
	co = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[17])))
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
	J = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[18])))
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
	dB = Fn415(m, cm)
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
	cp = Fn415(m, co)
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[26])))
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
	em = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[7])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[10])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[3])))
	cs = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[20])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[21])))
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
	er = Fn428(m, iB)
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
	eB = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[27])))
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
	ct = Fn415(m, cs)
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
	eJ = Fn563(m, v, w)
	a = m.M
	if eJ < eI {
		goto am
	}
	if eJ == 0 {
		goto bX
	}
	iN = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[27])))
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
	eN = Fn603(m, w, L)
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
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[4])))
	C = Fn387(m, i2)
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
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[20])))
	at = Fn387(m, iU)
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[28])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[21])))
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
	fp = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[9])))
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
	fk = Fn404(m, a0, fi, fj)
	a = m.M
	Fn373(m, cx)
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
	fr = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[27])))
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
	f = Fn631(m, N, T, fv)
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[10])))
	fA = Fn407(m, f, jg)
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[8])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[10])))
	fQ = Fn781(m, h, jm)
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
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[10])))
	fH = Fn405(m, f, jk)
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
	a2 = Fn595(m, U, i, fB)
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
	a3 = Fn632(m, i, V, V, b+100, V, V, V, V)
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
	cA = Fn632(m, k, W, W, W, b+108, W, W, W)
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[5])))
	x = Fn387(m, jv)
	a = m.M
	if x == gb {
		goto aK
	}
	jw = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[6])))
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
	fR = Fn544(m, h)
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
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[8])))
	X = Fn730(m, jp, fR)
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
	fV = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[27])))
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
	cB = Fn632(m, E, Y, Y, b+104, Y, Y, Y, Y)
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
	jA = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[29])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[8])))
	gn = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gn {
		A = cF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gn + 1
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[8])))
	A = jI
e:
	jJ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[7])))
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
	cI = Fn404(m, a7, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cI
	Fn373(m, cH)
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
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1986(m, ad)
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
	Fn2290(m)
	a = m.M
	Fn1958(m, gw+29727, au, gw+1003)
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
	iu = m.G70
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
	iw = Fn1976(m, X, Q)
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
	Fn1958(m, bh+29693, 614, bh+1003)
	a = m.M
	Fn1959(m, l1, b+48, b+52, b+56)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30])))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[32])))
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
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[33])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[34])))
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
	eM = Fn2298(m, l0, V, b+60)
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
	Fn2003(m, h7, h8, h9, ia)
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
	Fn1910(m, ao)
	a = m.M
	Fn1910(m, ao)
	a = m.M
	Fn1910(m, ao)
	a = m.M
	Fn1910(m, ao)
	a = m.M
	Fn1910(m, ao)
	a = m.M
	dU = m.G1
	Fn1958(m, dU+29693, 615, dU+1003)
	a = m.M
	Fn1959(m, l1, b+56, b+52, b+48)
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
	aF = Fn2009(m, aD, aE, 0)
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
	dZ = Fn2298(m, l0, aF, b+60)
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
	dL = Fn2298(m, l0, hF, b+60)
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
	m.Env.PyErr_SetString(m, gG, gE+64609)
	a = m.M
	aR = bw
	aS = ch
	goto i
bj:
	gH = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[35])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[36])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[37])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[30])))
	bB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[38])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[39])))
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
	cA = Fn1978(m, bB)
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
	cF = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[40])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[41])))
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[42])))
	az = m.Env.PyObject_VectorcallMethod(m, he, b, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	Fn1910(m, ag)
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
	Fn1956(m, l1, b+44, b+40, b+36)
	a = m.M
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[43])))
	N = Fn1962(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	if N == c9 {
		goto a
	}
	hh = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[44])))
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
	aB = Fn1968(m, aA, di, dj, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn1910(m, bL)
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[45])))
	ah = Fn2364(m, aB, hp)
	a = m.M
	if ah == 0 {
		goto a
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[46])))
	x = Fn2364(m, aB, hr)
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
	ai = Fn1968(m, aC, dr, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	Fn1910(m, bN)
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
	dx = Fn2298(m, l0, ai, b+60)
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
	Fn1996(m, l0+16)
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
	ij = m.Env.Py_EnterRecursiveCall(m, ii+15237)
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
	m.Env.PyErr_SetString(m, in, il+46857)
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
	fj = Fn1978(m, b9)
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
	i0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ar = Fn2311(m, b+24, 3, i2+67, fr<<25>>31+int32(uint32(fr)>>2)&7)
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[49])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i7
	aa = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[51])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[36])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[52])))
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
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[53])))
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
	Fn1910(m, jg)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1910(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1910(m, ji)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1960(m, l1, jj, jk, jl)
	a = m.M
	goto k
}
func Fn3635(m *base.Module, l0 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[54]))) = l0
	aM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[55]))) = aM
	a4 = 0
	if aM != 0 {
		goto ah
	}
	c = a4
	d = 1
a:
	j5 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[54])))
	if fs == 0 {
		goto ai
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[55])))
	if c^1|base.B2i32(j7 == 0) != 0 {
		a3 = fs
		goto aj
	}
	bG = m.G1
	Fn3649(m, bG+19843, d, bG+1173)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[54])))
	if ft == 0 {
		goto f
	}
	a3 = ft
aj:
	j8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[54]))) = 0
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[54])))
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
	m.Env.PyErr_SetString(m, fB, fz+94462)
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
	bN = m.Env.PyImport_AddModuleRef(m, bM+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[56]))) = bN
	if bN == 0 {
		c = a4
		d = 1
		goto a
	}
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[57]))) = bP
	if bP == 0 {
		c = a4
		d = 1
		goto a
	}
	bQ = 0
	a5 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[54])))
	fD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[56])))
	fE = m.Env.PyObject_SetAttrString(m, fC, a5+83040, fD)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a7 + 19848
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a7 + 50801
	bS = e + 48
	fG = m.Env.PyOS_snprintf(m, bS, int32(200), a7+74492, e+bR)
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
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[58]))) = bV
	if bV == 0 {
		c = bU
		d = 1
		goto a
	}
	bW = 0
	bX = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, bX+98896, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[59]))) = bY
	if bY == 0 {
		c = bW
		d = 1
		goto a
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyUnicode_FromStringAndSize(m, b0+98896, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[60]))) = b1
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
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ+324336+ba))))
	Y = b3
	aN = fK | 65280
	L = ba + 1
ap:
	if aN&1 == 0 {
		goto aq
	}
	fL = m.G1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+324336+L))))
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
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+323728+aR))))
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
	b6 = fN + 324336 + L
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
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+324336+L+2))))
	bc = L + 3
	aO = fP
	bd = an<<7&16256 + bb
	goto q
at:
	j2 = m.G1
	j3 = m.G6
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	m.Env.PyErr_SetString(m, j4, j2+73750)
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
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(ce+324288+aU+48))))
	cf = fU & 511
	cg = m.Env.PyBytes_FromStringAndSize(m, am+bi, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce+801524+aU+756))) = cg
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
	*(*int32)(unsafe.Add(a, uint32(fT+801524+aR+160))) = aT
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
	fW = *(*int32)(unsafe.Add(a, uint32(fV+801524+bl)))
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
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[61]))) = co
	if co == aV {
		c = aV
		d = cm
		goto a
	}
	cp = 1
	fZ = m.G1
	cq = m.Env.PyLong_FromLong(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[62]))) = cq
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
	ct = Fn3636(m, 0, cs+670368, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[63]))) = ct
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[63])))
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
	cz = Fn3636(m, cw, cx+670456, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[64]))) = cz
	if cz == cy {
		goto aI
	}
	cA = m.G1
	cB = 0
	cC = Fn3636(m, cB, cA+670476, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[65]))) = cC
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[66])))
	if ga == 0 {
		goto aK
	}
	bn = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[54])))
	gc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[67])))
	gd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[68])))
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
	gg = m.Env.PyDict_GetItemString(m, bo, gf+19848)
	a = m.M
	if gg != 0 {
		goto aL
	}
	cD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[54])))
	gi = m.Env.PyDict_SetItemString(m, bo, cD+19848, gh)
	a = m.M
	if gi < 0 {
		goto e
	}
aL:
	z = m.G1
	bp = m.G9
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72]))) = z + 802228
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73]))) = z + 802140
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74]))) = z + 802100
	gj = Fn3637(m)
	a = m.M
	if gj < 0 {
		goto e
	}
	gk = Fn3638(m)
	a = m.M
	if gk < 0 {
		goto e
	}
	gl = Fn3639(m)
	a = m.M
	if gl < 0 {
		goto e
	}
	gm = Fn3640(m)
	a = m.M
	if gm < 0 {
		goto e
	}
	w = 1
	bq = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[55])))
	gp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[75])))
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[76])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[63])))
	cw = f5
	goto s
aM:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[77])))
	aW = 0
	Z = Fn3641(m, gt, aW, aW, aW, aW)
	a = m.M
	if Z == 0 {
		c = w
		d = 3
		goto a
	}
	cE = 0
	cF = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[55])))
	gv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[77])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[78])))
	aa = Fn3641(m, gy, ap, ap, ap, ap)
	a = m.M
	if aa == 0 {
		c = w
		d = 4
		goto a
	}
	cI = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[55])))
	gA = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[78])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[79])))
	ab = Fn3641(m, gD, aq, aq, aq, aq)
	a = m.M
	if ab == 0 {
		c = w
		d = 5
		goto a
	}
	cL = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[55])))
	gF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[79])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[80])))
	ac = Fn3641(m, gI, ar, ar, ar, ar)
	a = m.M
	if ac == 0 {
		c = w
		d = 6
		goto a
	}
	cO = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[55])))
	gK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[80])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[81])))
	ad = Fn3641(m, gN, as, as, as, as)
	a = m.M
	if ad == 0 {
		c = w
		d = 7
		goto a
	}
	cR = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[55])))
	gP = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[81])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[82])))
	af = Fn3641(m, gS, ae, ae, ae, ae)
	a = m.M
	if af == 0 {
		c = w
		d = 8
		goto a
	}
	cU = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[55])))
	gU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[82])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[84])))
	cX = 1
	gY = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[85])))
	N = Fn3641(m, gX, e+48, cX, gY, cX)
	a = m.M
	if N == 0 {
		c = 1
		d = 9
		goto a
	}
	cY = 9
	gZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[83])))
	ag = Fn3642(m, N, cZ)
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
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[55])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[84])))
	c5 = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[85])))
	O = Fn3641(m, g4, e+48, c5, g5, c5)
	a = m.M
	if O == 0 {
		c = 1
		d = 10
		goto a
	}
	c6 = 10
	g6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[86])))
	ah = Fn3642(m, O, c7)
	a = m.M
	if ah == 0 {
		aG = c6
		aH = O
		goto g
	}
	c8 = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[55])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[84])))
	dd = 1
	hc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[85])))
	P = Fn3641(m, hb, e+48, dd, hc, dd)
	a = m.M
	if P == 0 {
		c = 1
		d = 11
		goto a
	}
	de = 11
	hd = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[87])))
	ai = Fn3642(m, P, df)
	a = m.M
	if ai == 0 {
		aG = de
		aH = P
		goto g
	}
	dg = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[55])))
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
	hh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[84])))
	dl = 1
	hj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[85])))
	Q = Fn3641(m, hi, e+48, dl, hj, dl)
	a = m.M
	if Q == 0 {
		c = 1
		d = 12
		goto a
	}
	dm = 12
	hk = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[88])))
	aj = Fn3642(m, Q, dn)
	a = m.M
	if aj == 0 {
		aG = dm
		aH = Q
		goto g
	}
	do = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[55])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[84])))
	dt = 1
	hq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[85])))
	R = Fn3641(m, hp, e+48, dt, hq, dt)
	a = m.M
	if R == 0 {
		c = 1
		d = 13
		goto a
	}
	du = 13
	hr = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[89])))
	ak = Fn3642(m, R, dv)
	a = m.M
	if ak == 0 {
		aG = du
		aH = R
		goto g
	}
	dw = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[55])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[78])))
	D = Fn3643(m, hw)
	a = m.M
	if D == 0 {
		c = 1
		d = 15
		goto a
	}
	hx = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[90])))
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
	p = Fn3644(m, o)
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
	v = Fn3645(m, p)
	a = m.M
	if v == 0 {
		q = aX
		r = o
		s = 0
		t = p
		goto d
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[91])))
	hB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[92])))
	dN = 0
	i = Fn3646(m, v, p, dM, dM, hB, dN)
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
	hD = m.Env.PyDict_SetItemString(m, i, hC+83216, o)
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[93])))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[94])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[95])))
	dW = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[96])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[97])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[98])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[91])))
	T = Fn3647(m, v, hR, p, i)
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
	hT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[55])))
	hU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[91])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[58])))
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[99])))
	hX = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[92])))
	hY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[100])))
	b = Fn3646(m, eb, hW, ec, ec, hX, hY)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[101])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[102])))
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
	h7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[103])))
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[92])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[55])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[104])))
	A = Fn3648(m, at+670208, 0, h7, h8, h9, ia)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[105])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[106])))
	ij = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[92])))
	ik = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[55])))
	il = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[107])))
	E = Fn3648(m, av+670224, bx, ii, ij, ik, il)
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
	ek = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[108])))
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
	is = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[109])))
	it = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[92])))
	iu = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[55])))
	iv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[110])))
	F = Fn3648(m, aw+670240, by, is, it, iu, iv)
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
	ep = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[111])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[112])))
	iD = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[92])))
	iE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	iF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[113])))
	G = Fn3648(m, ax+670256, bz, iC, iD, iE, iF)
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
	eu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[114])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[115])))
	iN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	iO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[55])))
	iP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
	H = Fn3648(m, ay+670272, bA, iM, iN, iO, iP)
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
	ez = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[117])))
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
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[118])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[119])))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[92])))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[55])))
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	C = Fn3648(m, az+670288, eD, i0, i1, i2, i3)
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
	eE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[121])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[122])))
	jb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[92])))
	jc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[55])))
	jd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[123])))
	I = Fn3648(m, aB+670304, eJ, ja, jb, jc, jd)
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
	eK = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[124])))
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
	jk = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[125])))
	jl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[92])))
	jm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[55])))
	jn = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[126])))
	J = Fn3648(m, aC+670320, eP, jk, jl, jm, jn)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[127])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[58])))
	jv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[99])))
	jw = m.G8
	U = Fn3647(m, jw, jv, ju, b)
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
	jy = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[55])))
	jz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[99])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[101])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[102])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[121])))
	jK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
	jL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[55])))
	jM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[128])))
	K = Fn3648(m, aD+670336, bD, jJ, jK, jL, jM)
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
	jO = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[55])))
	jP = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[121])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[129])))
	jS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[92])))
	jT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[55])))
	jU = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[130])))
	V = Fn3648(m, aF+670352, e8, jR, jS, jT, jU)
	a = m.M
	if V == 0 {
		c = 1
		d = 208
		goto a
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e9 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[55])))
	jX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[129])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[55])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[131])))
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
	m.Env.PyErr_SetString(m, kc, ka+19843)
	a = m.M
	goto f
ak:
	fw = 0
	goto al
}
func Fn5804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cG, b, aD, am, an, aE, ao, aF, cH, cI, aG, cJ, aH, cK, aI int32
	var ap, aJ, cL, O, aK, aq, cM, P, cN, cO, cP, Q, aL, aM, R, aN int32
	var ar, as, aO, cQ, aP, cR, aQ, aR, cS, S, aS, r, h, l, aT, aU int32
	var cT, cU, cV, cW, v, cX, aV, aW, aX, cY, cZ, c0, T, aY, aZ, U int32
	var a0, a1, a2, a3, a4, a5, c1, at, c2, z, a6, a7, c3, c4, c5, a8 int32
	var n, c6, c7, au, av, a9, ba, bb, bc, bd, w, A, be, c, bf, bg int32
	var bh, bi, bj, bk, c8, c9, bl, B, da, bm, bn, bo, bp, bq, g, aw int32
	var ax, db, br, x, bs, bt, bu, y, bv, bw, bx, dc, dd, q, de, by int32
	var df, bz, dg, dh, o, bA, bB, di, dj, ay, az, bC, bD, bE, bF, C int32
	var aA, bG, bH, dk, dl, D, bI, bJ, bK, bL, bM, bN, bO, bP, dm, bQ int32
	var dn, s, bR, do, dp, V, bS, bT, bU, bV, bW, bX, i, j, bY, dq int32
	var aB, dr, E, bZ, b0, ds, dt, du, b1, p, dv, b2, dw, b3, dx, dy int32
	var k, b4, b5, dz, dA, W, t, b6, b7, b8, b9, dB, ca, aC, dC, cb int32
	var F, u, G, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, X, cm, cn int32
	var co, cp, cq, Y, Z, aa, ab, cr, cs, H, I, J, K, ct, cu, ac int32
	var ad, ae, af, d, e, f, cv, ag, ah, L, cw, cx, cy, cz, ai, cA int32
	var cB, aj, cC, cD, ak, cE, cF, N int32
	var dD, dE int64
	_, _, _ = cP, cX, c0
	al = 0
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	if l3 == al {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto f
	}
	if am == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 68749
	cX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aV = v + 5792
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto Z
	}
	aW = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto ab
	}
	aX = v + 24710
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, v+98279, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	a2 = m.G1
	Fn5725(m, a2+68742, 287, a2+2436)
	a = m.M
	N = 0
c:
	m.G0 = b + 96
	return N
t:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	cy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cy {
		goto v
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cz
	if cz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		N = L
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cE {
		N = L
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cF
	if cF != 0 {
		N = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	N = L
	goto c
a:
	cv = m.G1
	Fn5725(m, cv+68742, f, cv+2436)
	a = m.M
	ag = d
	ah = e
	L = 0
	goto t
w:
	if a4 != 0 {
		i = l
		j = h
		goto d
	}
	a5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[134])))
	at = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[135])))
	c2 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c1, at, c2)
	a = m.M
	if z == 0 {
		goto ad
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		n = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
	n = z
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G43
	if c6 == c7 {
		goto ae
	}
	bd = b + 68
	w = 0
	A = n
	be = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	c = Fn5724(m, A, bd, be)
	a = m.M
	if w == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if c == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+87)))
	if c9&8 != 0 {
		g = h
		goto ag
	}
	bl = 303
	B = m.Env.PyMemoryView_FromObject(m, h)
	a = m.M
	if B == 0 {
		d = c
		e = h
		f = bl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	da = m.G37
	bm = Fn5724(m, da, b+68, -2147483647)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if bm == 0 {
		d = c
		e = h
		f = bl
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	g = bm
ag:
	aw = -6
ah:
	ax = 305
	db = m.G1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(db+409328+aw+6))))
	x = m.Env.PyLong_FromLong(m, br)
	a = m.M
	if x == 0 {
		d = c
		e = g
		f = ax
		goto a
	}
	bs = m.Env.PySequence_Contains(m, c, x)
	a = m.M
	if bs < 0 {
		X = x
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if bs != 1 {
		goto E
	}
	y = m.Env.PyLong_FromLong(m, br)
	a = m.M
	if y == 0 {
		d = c
		e = g
		f = ax
		goto a
	}
	bv = m.Env.PySequence_Contains(m, g, y)
	a = m.M
	if bv < 0 {
		X = y
		goto C
	}
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bv != 0 {
		goto E
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[136])))
	q = Fn5718(m, dd)
	a = m.M
	if q != 0 {
		goto ai
	}
	d = c
	e = g
	f = 306
	goto a
aj:
	a3 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto w
	}
	d = l
	e = h
	f = 300
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
al:
	cT = m.G31
	if r == cT {
		goto G
	}
	cU = m.G30
	if r == cU {
		goto G
	}
	cV = m.G5
	if r != cV {
		goto aj
	}
G:
	cW = m.G31
	a4 = base.B2i32(r == cW)
	goto w
q:
	switch l2 + -1 {
	case 0:
		ar = al
		goto H
	case 1:
		goto am
	default:
		goto W
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
r:
	cH = m.G1
	cI = Fn5771(m, l3, l1+l2<<2, b+64, b+80, l2, am, cH+68749)
	a = m.M
	if cI < 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aG != 0 {
		ap = aG
		goto an
	}
	cJ = m.G30
	aH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aH {
		goto ao
	}
	cK = m.G30
	*(*int32)(unsafe.Add(a, uint32(cK))) = aH + 1
ao:
	aI = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	ap = aI
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ != 0 {
		aq = aJ
		goto ap
	}
	cL = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[137])))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	aq = O
ap:
	if l2 != 0 {
		r = ap
		h = aq
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM != 0 {
		r = ap
		h = aq
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 68749
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 98896
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, P+98279, b+32)
	a = m.M
	goto f
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aF + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	goto r
V:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	goto s
H:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if ar != 0 {
		aR = ar
		goto au
	}
	cQ = m.G30
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aP {
		goto av
	}
	cR = m.G30
	*(*int32)(unsafe.Add(a, uint32(cR))) = aP + 1
av:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = aQ
au:
	cS = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[137])))
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aS + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	r = aR
	h = S
	goto m
am:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	ar = R
	goto H
X:
	aV = v + 6863
	goto Y
Z:
	aW = 1
	goto aa
ab:
	aX = v + 98896
	goto ac
l:
	d = l
	e = h
	f = 301
	goto a
n:
	d = i
	e = j
	f = 308
	goto a
e:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	d = ac
	e = ae
	f = af
	goto a
o:
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		d = H
		e = J
		f = K
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		d = H
		e = J
		f = K
		goto a
	}
	ac = H
	ad = I
	ae = J
	af = K
	goto e
ay:
	H = i
	I = k
	J = j
	K = 308
	goto o
I:
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		d = Y
		e = aa
		f = ab
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		d = Y
		e = aa
		f = ab
		goto a
	}
	ac = Y
	ad = Z
	ae = aa
	af = ab
	goto e
az:
	Y = c
	Z = c
	aa = g
	ab = 307
	goto I
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto J
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	H = i
	I = W
	J = j
	K = 308
	goto o
C:
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		d = c
		e = g
		f = ax
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	co = 305
	if cn == 0 {
		ac = c
		ad = X
		ae = g
		af = co
		goto e
	}
	d = c
	e = g
	f = co
	goto a
d:
	bY = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[134])))
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[136])))
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aB, dr)
	a = m.M
	if E == 0 {
		goto aB
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		p = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ + 1
	p = E
K:
	dv = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[138])))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if b3 == 0 {
		goto aC
	}
	dx = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	k = dx
aD:
	if k != 0 {
		goto aE
	}
	Y = i
	Z = p
	aa = j
	ab = 308
	goto I
ad:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aF
	}
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a7, c4)
	a = m.M
	if c5 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	a8 = Fn5731(m, at)
	a = m.M
	if a8 == 0 {
		goto l
	}
	n = a8
	goto x
ae:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
aG:
	ba = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ba {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ba + 1
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bd = b + 64
	w = av
	A = au
	be = 2
	goto af
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aJ:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bQ = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[140])))
	if s == 0 {
		goto az
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bR + 1
aK:
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[141])))
	V = m.Env.PyObject_VectorcallMethod(m, dp, b+64, int32(-2147483646), s)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if V != 0 {
		goto aL
	}
	d = c
	e = g
	f = 307
	goto a
E:
	bO = aw + 1
	if bO != 0 {
		aw = bO
		goto ah
	}
	goto aI
ai:
	de = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[142])))
	df = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bz == 0 {
		goto aM
	}
	dg = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, q, by)
	a = m.M
	o = dg
aN:
	if o != 0 {
		goto aO
	}
	H = c
	I = q
	J = g
	K = 306
	goto o
aM:
	dh = m.Env.PyObject_GetAttr(m, q, by)
	a = m.M
	o = dh
	goto aN
aO:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	di = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = m.G43
	if di == dj {
		goto aP
	}
	C = o
	aA = 0
	bG = -2147483647
	bH = b + 68
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	D = Fn5724(m, C, bH, bG)
	a = m.M
	Fn5707(m, aA)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	bK = 306
	if D == 0 {
		d = c
		e = g
		f = bK
		goto a
	}
	Fn5774(m, D, 0)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		d = c
		e = g
		f = bK
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	bN = 306
	if bM == 0 {
		ac = c
		ad = D
		ae = g
		af = bN
		goto e
	}
	d = c
	e = g
	f = bN
	goto a
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bC + 1
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bD + 1
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	C = ay
	aA = az
	bG = 2
	bH = b + 64
	goto aQ
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		i = V
		j = g
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		i = V
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = V
	j = g
	goto d
aB:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aT
	}
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, b0, dt)
	a = m.M
	if du == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	b1 = Fn5731(m, aB)
	a = m.M
	if b1 == 0 {
		goto n
	}
	p = b1
	goto K
aC:
	dy = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	k = dy
	goto aD
aE:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dA = m.G43
	if dz != dA {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dB = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[144])))
	if ca == 0 {
		goto aA
	}
	F = t
	u = ca
	G = W
	cc = 2
	cd = b + 64
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ce + 1
aY:
	cf = m.Env.PyObject_Vectorcall(m, G, cd, cc, u)
	a = m.M
	if F == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if cf == 0 {
		goto n
	}
	ag = i
	ah = j
	L = cf
	goto t
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	dC = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[144])))
	if cb == aC {
		goto ay
	}
	F = aC
	u = cb
	G = k
	cc = -2147483647
	cd = b + 68
	goto aX
}
func Fn6558(m *base.Module, l0 int32) int32 {
	a := m.M
	var aE, fF, b, fG, bG, fH, fI, fJ, bH, bI, aF, E, bJ, bK, bL, bM int32
	var bN, bO, aX, fK, fL, fM, fN, aY, aZ, bP, fO, a0, fP, a1, fQ, bQ int32
	var a2, bR, bS, a3, bT, bU, a4, o, al, bV, bW, a5, fR, fS, aa, aG int32
	var N, fT, fU, bX, bY, fV, bZ, b0, a6, am, fW, fX, a7, aH, a8, a9 int32
	var aI, aJ, ba, aK, bb, bc, fY, b1, b2, aL, fZ, aM, b3, b4, f0, b5 int32
	var b6, f1, F, b7, f2, b8, f3, b9, f4, ca, f5, cb, f6, cc, f7, cd int32
	var f8, ce, cf, cg, bd, f9, ga, gb, ch, aN, gc, ci, gd, cj, ge, ck int32
	var ab, gf, gg, cl, an, cm, cn, co, cp, gh, gi, cq, gj, gk, gl, gm int32
	var cr, be, gn, gp, gq, gr, cs, bf, gs, gt, ct, cu, gu, gv, bg, gw int32
	var cv, gx, cw, cx, cy, gy, gz, cz, aO, gA, gB, gC, cA, gD, bh, gE int32
	var gF, gG, i, cB, aP, p, cC, cD, cE, O, bi, cF, gH, gI, u, gJ int32
	var gK, cG, cH, gL, gM, P, gN, cI, gO, gP, gQ, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, aQ, gR, cS, gS, gT, h, cT, ao, gU, gV, gW, gX int32
	var G, gY, gZ, g0, g1, cU, g2, g3, cV, cW, cX, cY, cZ, ap, g4, g5 int32
	var g6, g7, H, g8, g9, ha, hb, c0, hc, hd, c1, c2, c3, c4, c5, aq int32
	var he, hf, hg, hh, I, hi, hj, hk, hl, c6, hm, hn, c7, c8, c9, da int32
	var db, ho, hp, hq, Q, hr, dc, ac, dd, hs, ht, hu, de, df, dg, dh int32
	var di, aR, hv, dj, hw, hx, c, hy, hz, dk, dl, dm, hA, hB, dn, bj int32
	var hC, hD, ad, do, ar, hE, hF, hG, hH, J, hI, hJ, bk, dp, R, dq int32
	var dr, ds, dt, du, hK, hL, hM, dv, hN, hO, dw, dx, dy, dz, hP, hQ int32
	var S, hR, hS, hT, dA, hU, hV, dB, dC, dD, dE, dF, hW, hX, dG, dH int32
	var dI, hY, hZ, dJ, dK, dL, as, h0, h1, h2, h3, T, h4, dM, h5, h6 int32
	var h7, dN, dO, dP, at, h8, h9, ia, ib, K, ic, id, ie, ig, dQ, ih int32
	var ii, dR, dS, dT, dU, dV, ij, ik, il, U, im, dW, k, dX, in, io int32
	var ip, dY, dZ, d0, d1, iq, au, d2, bl, ir, is, av, it, iu, bm, ae int32
	var d3, d4, d5, d6, iv, iw, ix, d7, d8, d9, iy, iz, af, ea, eb, iA int32
	var iB, iC, ec, ed, ee, iD, iE, ag, ef, eg, iF, iG, iH, eh, ei, ej int32
	var ek, j, iI, iJ, ah, el, bn, iK, iL, iM, em, en, iN, iO, ai, eo int32
	var iP, iQ, iR, ep, eq, iS, iT, aj, er, iU, iV, iW, es, et, eu, ev int32
	var iX, iY, iZ, ew, ex, v, ey, i0, i1, V, ez, i2, eA, i3, i4, i5 int32
	var i6, i7, L, eB, eC, eD, i8, i9, ja, eE, bo, jb, eF, eG, eH, bp int32
	var bq, eI, eJ, jc, jd, br, eK, je, jf, jg, eL, eM, eN, bs, jh, eO int32
	var eP, eQ, bt, ji, eR, eS, eT, aw, eU, jj, jk, jl, eV, eW, eX, bu int32
	var ax, jm, jn, jo, jp, W, jq, eY, eZ, jr, js, jt, e0, e1, e2, bv int32
	var ay, ju, jv, jw, jx, X, jy, e3, e4, jz, jA, jB, e5, e6, ak, e7 int32
	var e8, jC, jD, jE, e9, fa, fb, az, aA, fc, bw, jF, fd, fe, ff, bx int32
	var jG, fg, fh, by, r, s, t, q, fi, fj, bz, bA, Y, aB, aC, bB int32
	var fk, fl, fm, fn, fo, jH, jI, jJ, bC, fp, fq, fr, aD, l, n, w int32
	var x, y, d, e, f, g, aS, fs, ft, z, A, B, C, fu, fv, aT int32
	var Z, aU, fw, fx, aV, fy, fz, jK, fA, jL, jM, bD, fB, aW, jN, fC int32
	var fD, jO, jP, jQ, jR, D, jS, jT, fE, bE, bF int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = fO, gN, gY, g8, hi, hr, hI, h4, ic, im, i5, jq, jy
	aE = 0
	fF = m.G0
	b = fF - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	fG = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[145])))
	if bG == aE {
		goto ao
	}
	if bG == l0 {
		bE = b
		bF = aE
		goto r
	}
	fH = m.G1
	fI = m.G6
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+96437)
	a = m.M
	bE = b
	bF = -1
r:
	m.G0 = bE + 288
	return bF
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bH + 1
ap:
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[145]))) = l0
	aF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[146]))) = aF
	E = 1
	if aF == 0 {
		aD = E
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bJ + 1
aq:
	bK = m.G1
	bL = m.Env.PyImport_AddModuleRef(m, bK+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[147]))) = bL
	if bL == 0 {
		aD = E
		goto i
	}
	bM = m.G1
	bN = m.Env.PyImport_AddModuleRef(m, bM+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[148]))) = bN
	if bN == 0 {
		aD = E
		goto i
	}
	bO = 0
	aX = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145])))
	fL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[147])))
	fM = m.Env.PyObject_SetAttrString(m, fK, aX+83040, fL)
	a = m.M
	if fM < bO {
		l = bO
		n = E
		goto b
	}
	fN = m.G7
	aY = *(*int32)(unsafe.Add(a, uint32(fN)))
	if aY&-65536 == 51314688 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(aY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(aY)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ + 36932
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 50801
	bP = b + 80
	fO = m.Env.PyOS_snprintf(m, bP, int32(200), aZ+74492, b+32)
	a = m.M
	a0 = 0
	fP = m.Env.PyErr_WarnEx(m, a0, bP, int32(1))
	a = m.M
	if a0 <= fP {
		goto s
	}
	aB = a0
	aC = 0
j:
	d = aB
	e = aC
	f = 0
	g = 1
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS == 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fs {
		goto l
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ft
	if ft != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
l:
	if e == 0 {
		aT = d
		Z = f
		aU = g
		goto m
	}
	z = d
	A = e
	B = f
	C = g
h:
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fu {
		aT = z
		Z = B
		aU = C
		goto m
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fv
	if fv != 0 {
		aT = z
		Z = B
		aU = C
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aT = z
	Z = B
	aU = C
m:
	if Z == 0 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fw {
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fx
	if fx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aV == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
o:
	jK = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[145])))
	if fA == 0 {
		goto ar
	}
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[146])))
	if aT^1|base.B2i32(jM == 0) != 0 {
		aW = fA
		goto as
	}
	bD = m.G1
	Fn6573(m, bD+36927, aU, bD+1816)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[145])))
	if fB == 0 {
		D = b
		goto e
	}
	aW = fB
as:
	jN = m.G1
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[145]))) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fC {
		D = b
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fD
	if fD != 0 {
		D = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	D = b
e:
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[145])))
	if jT != 0 {
		goto at
	}
	fE = -1
au:
	bE = D
	bF = fE
	goto r
c:
	d = w
	e = x
	f = 0
	g = y
	goto a
b:
	w = l
	x = 0
	y = n
	goto c
i:
	l = 0
	n = aD
	goto b
k:
	l = 0
	n = 1
	goto b
t:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = 0
	n = fr
	goto b
av:
	jH = m.G1
	jI = m.G6
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	m.Env.PyErr_SetString(m, jJ, jH+73750)
	a = m.M
	bC = 1
	fp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fp {
		l = 0
		n = bC
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fq
	if fq != 0 {
		l = 0
		n = bC
		goto b
	}
	fr = bC
	goto t
u:
	w = 0
	x = fn
	y = fo
	goto c
f:
	bB = 1
	fk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fk {
		l = 0
		n = bB
		goto b
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fl
	fm = 0
	if fl == fm {
		fr = bB
		goto t
	}
	fn = fm
	fo = bB
	goto u
s:
	a1 = 0
	fQ = m.G1
	bQ = m.Env.PyTuple_New(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[149]))) = bQ
	if bQ == a1 {
		l = a1
		n = E
		goto b
	}
	a2 = 0
	bR = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, bR+98896, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[150]))) = bS
	if bS == a2 {
		l = a2
		n = E
		goto b
	}
	a3 = 0
	bT = m.G1
	bU = m.Env.PyUnicode_FromStringAndSize(m, bT+98896, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[151]))) = bU
	if bU == a3 {
		l = a3
		n = E
		goto b
	}
	a4 = 0
	o = m.Env.PyBytes_FromStringAndSize(m, a4, int32(1720))
	a = m.M
	if o == a4 {
		l = a4
		n = E
		goto b
	}
	al = o + 16
	bV = 0
	bW = bV
	a5 = bV
aw:
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+441712+a5))))
	aa = bW
	aG = fS | 65280
	N = a5 + 1
ax:
	if aG&1 == 0 {
		goto ay
	}
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+441712+N))))
	*(*uint8)(unsafe.Add(a, uint32(al+aa))) = uint8(fU)
	bX = 1
	aI = aa + bX
	aJ = N + bX
az:
	if 1720 <= uint32(aI) {
		goto aA
	}
	if aG&512 == 0 {
		bW = aI
		a5 = aJ
		goto aw
	}
	aa = aI
	aG = int32(uint32(aG) >> 1)
	N = aJ
	goto ax
aA:
	if aJ != 1233 {
		goto av
	}
	ba = 0
	aK = ba
	bb = ba
	bc = ba
aB:
	fY = m.G1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(fY+441392+aK))))
	b2 = 0
	aL = m.Env.PyUnicode_DecodeUTF8(m, al+bb, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	if aL == b2 {
		aM = aL
		goto v
	}
	if uint32(bc) < 12 {
		aM = aL
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aM = fZ
v:
	if aM != 0 {
		goto aC
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto k
ay:
	bY = N + 2
	fV = m.G1
	bZ = fV + 441712 + N
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	a6 = b0 & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+1))))
	if b0 <= -1 {
		goto aD
	}
	a7 = bY
	aH = am
	a8 = a6
w:
	a9 = aH + 3
	if a9 == 0 {
		goto aE
	}
	base.MemoryCopy(m, al+aa, al+(aa-(a8+aH))+-3, a9)
aE:
	aI = a9 + aa
	aJ = a7
	goto az
aD:
	if !(base.I32_extend8_s(am) < 0) {
		a7 = bY
		aH = am & 31
		a8 = am<<2&384 + a6
		goto w
	}
	fW = m.G1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+441712+N+2))))
	a7 = N + 3
	aH = fX
	a8 = am<<7&16256 + a6
	goto w
aF:
	f1 = m.G1
	F = al + b5
	b7 = m.Env.PyBytes_FromStringAndSize(m, F, int32(90))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[152]))) = b7
	if b7 == 0 {
		goto f
	}
	f2 = m.G1
	b8 = m.Env.PyBytes_FromStringAndSize(m, F+90, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[153]))) = b8
	if b8 == 0 {
		goto f
	}
	f3 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, F+133, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[154]))) = b9
	if b9 == 0 {
		goto f
	}
	f4 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, F+162, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[155]))) = ca
	if ca == 0 {
		goto f
	}
	f5 = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, F+197, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[156]))) = cb
	if cb == 0 {
		goto f
	}
	f6 = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, F+226, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[157]))) = cc
	if cc == 0 {
		goto f
	}
	f7 = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, F+249, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[158]))) = cd
	if cd == 0 {
		goto f
	}
	f8 = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, F+268, int32(90))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[159]))) = ce
	if ce == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bd = 120
aG:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9+824484+bd)))
	gb = m.Env.PyObject_Hash(m, ga)
	a = m.M
	if gb == -1 {
		goto k
	}
	ch = bd + 4
	if ch != 464 {
		bd = ch
		goto aG
	}
	aN = 1
	gc = m.G1
	ci = m.Env.PyLong_FromLong(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[160]))) = ci
	if ci == 0 {
		aD = aN
		goto i
	}
	gd = m.G1
	cj = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[161]))) = cj
	if cj == 0 {
		aD = aN
		goto i
	}
	ge = m.G1
	ck = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[162]))) = ck
	ab = 0
	if ck == ab {
		fn = ab
		fo = aN
		goto u
	}
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf != 0 {
		Y = ab
		goto g
	}
	gg = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gg
	cl = 1
	an = m.Env.PyTuple_Pack(m, cl, b+16)
	a = m.M
	if an == 0 {
		goto aH
	}
	cm = m.G1
	cn = Fn6559(m, 0, cm+715824, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[163]))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < co {
		cq = cn
		goto aI
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cp
	if cp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aJ:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[163])))
	cq = gi
aI:
	if cq != 0 {
		goto aK
	}
aH:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj != 0 {
		aB = cl
		aC = ab
		goto j
	}
aK:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		Y = ab
		goto g
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[164])))
	if gm == 0 {
		goto y
	}
	cr = 0
	be = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[145])))
	gp = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[165])))
	gq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[166])))
	gr = m.Env.PyObject_SetAttr(m, gn, gp, gq)
	a = m.M
	if cr <= gr {
		goto y
	}
	cs = 1
	d = cs
	e = 0
	f = cr
	g = cs
	goto a
aC:
	f0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f0+824484+aK+120))) = aM
	b5 = bb + b1
	b6 = bc + 1
	if b6 != 78 {
		aK = aK + 4
		bb = b5
		bc = b6
		goto aB
	}
	goto aF
g:
	aB = 1
	aC = Y
	goto j
y:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		Y = ab
		goto g
	}
	gs = m.G1
	gt = m.Env.PyDict_GetItemString(m, bf, gs+36932)
	a = m.M
	if gt != 0 {
		goto aL
	}
	ct = 0
	cu = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[145])))
	gv = m.Env.PyDict_SetItemString(m, bf, cu+36932, gu)
	a = m.M
	if gv < ct {
		Y = ct
		goto g
	}
aL:
	bg = 0
	gw = Fn6560(m)
	a = m.M
	if gw < bg {
		Y = bg
		goto g
	}
	cv = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	cw = 1
	cx = m.Env.PyTuple_FromArray(m, b+80, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[168]))) = cx
	if cx == 0 {
		aB = cw
		aC = bg
		goto j
	}
	cy = 0
	gy = Fn6561(m)
	a = m.M
	if gy < cy {
		Y = cy
		goto g
	}
	gz = m.G1
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[169]))) = cz
	aO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if aO < 1073741824 {
		goto aM
	}
	gA = m.G1
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[170]))) = gB
z:
	bh = 0
	gE = Fn6562(m)
	a = m.M
	if gE < bh {
		Y = bh
		goto g
	}
	gF = m.G11
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gG
	i = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if i != 0 {
		goto aN
	}
	w = 1
	x = bh
	y = 4
	goto c
aM:
	gC = m.G1
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[170]))) = cA
	*(*int32)(unsafe.Add(a, uint32(cA))) = aO + 1
	if aO == 1073741823 {
		goto z
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = aO + 2
	goto z
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cB + 1
aO:
	aP = 4
	p = Fn6563(m, i)
	a = m.M
	if p != 0 {
		goto aP
	}
	cC = 0
	r = cC
	s = cC
	t = aP
	q = i
d:
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		goto A
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	d = 1
	e = r
	f = s
	g = t
	goto a
p:
	z = 1
	A = bz
	B = 0
	C = bA
	goto h
aP:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	O = Fn6564(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	if O == 0 {
		r = p
		s = 0
		t = aP
		q = i
		goto d
	}
	bi = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[171])))
	gH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[172])))
	gI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[173])))
	u = Fn6565(m, O, p, cF, cF, gH, gI)
	a = m.M
	if u == 0 {
		r = p
		s = 0
		t = aP
		q = i
		goto d
	}
	if p == i {
		goto aQ
	}
	gJ = m.G1
	gK = m.Env.PyDict_SetItemString(m, u, gJ+83216, i)
	a = m.M
	if gK < 0 {
		r = p
		s = u
		t = aP
		q = i
		goto d
	}
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[171])))
	P = Fn6566(m, O, gM, p, u)
	a = m.M
	if P == 0 {
		d = 1
		e = p
		f = u
		g = 4
		goto a
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	cI = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[146])))
	gP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[171])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, P)
	a = m.M
	if !(0 <= gQ) {
		r = p
		s = u
		t = 4
		q = P
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto F
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	aQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[149])))
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[174])))
	gS = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[172])))
	gT = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[175])))
	h = Fn6565(m, 0, gR, cS, cS, gS, gT)
	a = m.M
	if h == 0 {
		d = 1
		e = 0
		f = cP
		g = 8
		goto a
	}
	cT = 0
	ao = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[176])))
	gV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[172])))
	gW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[146])))
	gX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[177])))
	G = Fn6567(m, ao+715696, cT, gU, gV, gW, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	if G == 0 {
		z = 1
		A = h
		B = cT
		C = 15
		goto h
	}
	gY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g0 = m.G9
	g1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[178])))
	if gZ != g0 {
		goto aR
	}
	g2 = m.Env.PyDict_SetItem(m, h, cU, G)
	a = m.M
	cV = g2
aS:
	cW = 0
	if cW <= cV {
		goto aT
	}
	d = 1
	e = h
	f = cW
	g = 15
	goto a
aR:
	g3 = m.Env.PyObject_SetItem(m, h, cU, G)
	a = m.M
	cV = g3
	goto aS
aT:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	cZ = 0
	ap = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[172])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[146])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	H = Fn6567(m, ap+715712, cZ, g4, g5, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	if H == 0 {
		z = 1
		A = h
		B = cZ
		C = 20
		goto h
	}
	g8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ha = m.G9
	hb = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[181])))
	if g9 != ha {
		goto aU
	}
	hc = m.Env.PyDict_SetItem(m, h, c0, H)
	a = m.M
	c1 = hc
aV:
	c2 = 0
	if c2 <= c1 {
		goto aW
	}
	d = 1
	e = h
	f = c2
	g = 20
	goto a
aU:
	hd = m.Env.PyObject_SetItem(m, h, c0, H)
	a = m.M
	c1 = hd
	goto aV
aW:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	c5 = 0
	aq = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[182])))
	hf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[172])))
	hg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[146])))
	hh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[183])))
	I = Fn6567(m, aq+715728, c5, he, hf, hg, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	if I == 0 {
		z = 1
		A = h
		B = c5
		C = 25
		goto h
	}
	hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hk = m.G9
	hl = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[184])))
	if hj != hk {
		goto aX
	}
	hm = m.Env.PyDict_SetItem(m, h, c6, I)
	a = m.M
	c7 = hm
aY:
	c8 = 0
	if c8 <= c7 {
		goto aZ
	}
	d = 1
	e = h
	f = c8
	g = 25
	goto a
aX:
	hn = m.Env.PyObject_SetItem(m, h, c6, I)
	a = m.M
	c7 = hn
	goto aY
aZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto J
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = da
	if da != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	db = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[149])))
	hp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[174])))
	hq = m.G8
	Q = Fn6566(m, hq, hp, ho, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	if Q == 0 {
		bz = h
		bA = 8
		goto p
	}
	hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	dc = 0
	ac = 1
	dd = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[146])))
	ht = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[174])))
	hu = m.Env.PyDict_SetItem(m, hs, ht, Q)
	a = m.M
	if !(dc <= hu) {
		d = ac
		e = h
		f = dc
		g = 8
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto K
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	aR = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[149])))
	dj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[185])))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[172])))
	hx = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[186])))
	c = Fn6565(m, 0, hv, dj, dj, hw, hx)
	a = m.M
	if c == 0 {
		d = ac
		e = 0
		f = dg
		g = 32
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = m.G9
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[149])))
	dm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[187])))
	if hy != hz {
		goto a0
	}
	hA = m.Env.PyDict_SetItem(m, c, dm, dl)
	a = m.M
	dn = hA
a1:
	bj = 0
	if bj <= dn {
		goto a2
	}
	d = ac
	e = c
	f = bj
	g = 39
	goto a
a0:
	hB = m.Env.PyObject_SetItem(m, c, dm, dl)
	a = m.M
	dn = hB
	goto a1
a2:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[174])))
	ad = Fn6568(m, hD)
	a = m.M
	if ad == 0 {
		d = ac
		e = c
		f = bj
		g = 41
		goto a
	}
	do = 0
	ar = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[188])))
	hF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[172])))
	hG = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[146])))
	hH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[189])))
	J = Fn6567(m, ar+715744, do, hE, hF, hG, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	if J == 0 {
		r = c
		s = do
		t = 41
		q = ad
		goto d
	}
	hI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	hJ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = bk
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	R = Fn6569(m, ad, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ds {
		goto N
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dt
	if dt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	du = 41
	if R == 0 {
		w = ac
		x = c
		y = du
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G9
	hM = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[190])))
	if hK != hL {
		goto a4
	}
	hN = m.Env.PyDict_SetItem(m, c, dv, R)
	a = m.M
	dw = hN
a5:
	dx = 0
	if dw < dx {
		d = ac
		e = c
		f = dx
		g = du
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[165])))
	S = Fn6568(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	if S != 0 {
		goto a6
	}
	bz = c
	bA = 61
	goto p
a4:
	hO = m.Env.PyObject_SetItem(m, c, dv, R)
	a = m.M
	dw = hO
	goto a5
a6:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hS = m.G9
	hT = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[191])))
	if hR != hS {
		goto a7
	}
	hU = m.Env.PyDict_SetItem(m, c, dA, S)
	a = m.M
	dB = hU
a8:
	dC = 0
	dD = 1
	if dC <= dB {
		goto a9
	}
	d = dD
	e = c
	f = dC
	g = 61
	goto a
a7:
	hV = m.Env.PyObject_SetItem(m, c, dA, S)
	a = m.M
	dB = hV
	goto a8
a9:
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dE {
		goto P
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dF
	if dF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hX = m.G9
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[167])))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[192])))
	if hW != hX {
		goto ba
	}
	hY = m.Env.PyDict_SetItem(m, c, dI, dH)
	a = m.M
	dJ = hY
bb:
	dK = 0
	if dK <= dJ {
		goto bc
	}
	d = dD
	e = c
	f = dK
	g = 62
	goto a
ba:
	hZ = m.Env.PyObject_SetItem(m, c, dI, dH)
	a = m.M
	dJ = hZ
	goto bb
bc:
	dL = 1
	as = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[193])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[172])))
	h2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[146])))
	h3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[194])))
	T = Fn6567(m, as+715760, dL, h0, h1, h2, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	if T == 0 {
		z = dL
		A = c
		B = 0
		C = 64
		goto h
	}
	h4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	dM = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[195])))
	h7 = Fn6570(m, c, h6, T)
	a = m.M
	if !(dM <= h7) {
		d = 1
		e = c
		f = dM
		g = 64
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto Q
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	dP = 0
	at = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[196])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[172])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[146])))
	ib = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[197])))
	K = Fn6567(m, at+715776, dP, h8, h9, ia, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		z = 1
		A = c
		B = dP
		C = 67
		goto h
	}
	ic = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = m.G9
	ig = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[198])))
	if id != ie {
		goto bd
	}
	ih = m.Env.PyDict_SetItem(m, c, dQ, K)
	a = m.M
	dR = ih
be:
	dS = 0
	if dS <= dR {
		goto bf
	}
	d = 1
	e = c
	f = dS
	g = 67
	goto a
bd:
	ii = m.Env.PyObject_SetItem(m, c, dQ, K)
	a = m.M
	dR = ii
	goto be
bf:
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	dV = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[149])))
	ik = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[185])))
	il = m.G8
	U = Fn6566(m, il, ik, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	if U == 0 {
		bz = c
		bA = 32
		goto p
	}
	im = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	dW = 0
	k = 1
	dX = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[146])))
	io = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[185])))
	ip = m.Env.PyDict_SetItem(m, in, io, U)
	a = m.M
	if !(dW <= ip) {
		d = k
		e = c
		f = dW
		g = 32
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		goto S
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ
	if dZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	iq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d2 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = d2 + 1
bg:
	bl = 72
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[185])))
	av = Fn6568(m, is)
	a = m.M
	if av == 0 {
		l = k
		n = bl
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bm = 0
	ae = m.Env.PyObject_VectorcallMethod(m, iu, b+80, int32(-2147483646), bm)
	a = m.M
	Fn6557(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto U
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
U:
	if ae == 0 {
		w = k
		x = bm
		y = bl
		goto c
	}
	d5 = 0
	d6 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[146])))
	iw = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[167])))
	ix = m.Env.PyDict_SetItem(m, iv, iw, ae)
	a = m.M
	if !(d5 <= ix) {
		d = k
		e = ae
		f = d5
		g = bl
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d9 = 73
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[199])))
	af = Fn6569(m, iz, b+84, -2147483648)
	a = m.M
	if af == 0 {
		l = k
		n = d9
		goto b
	}
	ea = 0
	eb = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[146])))
	iB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[200])))
	iC = m.Env.PyDict_SetItem(m, iA, iB, af)
	a = m.M
	if iC < ea {
		d = k
		e = af
		f = ea
		g = d9
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ee = 74
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[199])))
	ag = Fn6569(m, iE, b+84, -2147483648)
	a = m.M
	if ag == 0 {
		l = k
		n = ee
		goto b
	}
	ef = 0
	eg = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[146])))
	iG = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[201])))
	iH = m.Env.PyDict_SetItem(m, iF, iG, ag)
	a = m.M
	if iH < ef {
		d = k
		e = ag
		f = ef
		g = ee
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	ej = 77
	ek = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		d = k
		e = 0
		f = ek
		g = ej
		goto a
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[201])))
	ah = Fn6568(m, iJ)
	a = m.M
	if ah == 0 {
		d = k
		e = j
		f = ek
		g = ej
		goto a
	}
	el = 0
	bn = 77
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[160])))
	iM = m.Env.PyDict_SetItem(m, j, ah, iL)
	a = m.M
	if iM < el {
		r = j
		s = el
		t = bn
		q = ah
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < em {
		goto Y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = en
	if en != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[200])))
	ai = Fn6568(m, iO)
	a = m.M
	if ai == 0 {
		w = k
		x = j
		y = 78
		goto c
	}
	eo = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[161])))
	iR = m.Env.PyDict_SetItem(m, j, ai, iQ)
	a = m.M
	if iR < eo {
		r = j
		s = eo
		t = bn
		q = ai
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ep {
		goto Z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eq
	if eq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[167])))
	aj = Fn6568(m, iT)
	a = m.M
	if aj == 0 {
		w = k
		x = j
		y = 79
		goto c
	}
	er = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[162])))
	iW = m.Env.PyDict_SetItem(m, j, aj, iV)
	a = m.M
	if iW < er {
		r = j
		s = er
		t = bn
		q = aj
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	eu = 0
	ev = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[146])))
	iY = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[202])))
	iZ = m.Env.PyDict_SetItem(m, iX, iY, j)
	a = m.M
	if !(eu <= iZ) {
		d = k
		e = j
		f = eu
		g = 76
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bh
	}
	az = 81
	aA = 0
q:
	fc = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[169])))
	jF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[169]))) = jF
	fd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fd {
		goto ac
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fe
	if fe != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	ff = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[170])))
	jG = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[170]))) = jG
	fg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fg {
		goto ad
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fh
	if fh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	by = 0
	if aA == by {
		d = k
		e = v
		f = by
		g = az
		goto a
	}
	r = v
	s = by
	t = az
	q = aA
	goto d
bh:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[202])))
	V = Fn6568(m, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	ez = 82
	if V == ey {
		goto ae
	}
	i2 = m.G5
	if V != i2 {
		goto bi
	}
	eA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eA + 20833
	i3 = m.G4
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, eA+98539, b)
	a = m.M
ae:
	az = ez
	aA = 0
	goto q
bi:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[203])))
	L = Fn6571(m, V, i7, b+68, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if L == 0 {
		goto ae
	}
	eB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
bj:
	ja = Fn6572(m, L, i9, b+80, b+72, b+76, i8)
	a = m.M
	switch ja + 1 {
	case 0:
		az = ez
		aA = L
		goto q
	case 1:
		goto bk
	default:
	}
	eE = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[169])))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[169]))) = jb
	eF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eF {
		goto ag
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eG
	if eG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ag:
	eH = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[170])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[170]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eI {
		br = bq
		goto ah
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eJ
	if eJ != 0 {
		br = bq
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[170])))
	br = jd
ah:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eK
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[169])))
	jg = m.Env.PyDict_SetItem(m, v, br, jf)
	a = m.M
	if jg == eK {
		goto bj
	}
	az = 81
	aA = L
	goto q
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eL {
		goto ai
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eM
	if eM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	eN = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[169])))
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[169]))) = jh
	eO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eO {
		goto aj
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eP
	if eP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	eQ = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[170])))
	ji = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[170]))) = ji
	eR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eR {
		goto ak
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eS
	if eS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ak:
	eT = 0
	aw = 1
	eU = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[146])))
	jk = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[204])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, v)
	a = m.M
	if !(eT <= jl) {
		d = aw
		e = v
		f = eT
		g = 81
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		goto al
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eW
	if eW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	eX = 85
	bu = 0
	ax = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[205])))
	jn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[172])))
	jo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[146])))
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[206])))
	W = Fn6567(m, ax+715792, bu, jm, jn, jo, jp)
	a = m.M
	if W == bu {
		w = aw
		x = bu
		y = eX
		goto c
	}
	jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	eY = 0
	eZ = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[146])))
	js = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[205])))
	jt = m.Env.PyDict_SetItem(m, jr, js, W)
	a = m.M
	if !(eY <= jt) {
		d = aw
		e = W
		f = eY
		g = eX
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e1
	if e1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	e2 = 94
	bv = 0
	ay = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[207])))
	jv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[172])))
	jw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[146])))
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[208])))
	X = Fn6567(m, ay+715808, bv, ju, jv, jw, jx)
	a = m.M
	if X == bv {
		w = aw
		x = bv
		y = e2
		goto c
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	e3 = 0
	e4 = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[146])))
	jA = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[207])))
	jB = m.Env.PyDict_SetItem(m, jz, jA, X)
	a = m.M
	if !(e3 <= jB) {
		d = aw
		e = X
		f = e3
		g = e2
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto an
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e6
	if e6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		aB = 1
		aC = 0
		goto j
	}
	e7 = 0
	e8 = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[146])))
	jD = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[209])))
	jE = m.Env.PyDict_SetItem(m, jC, jD, ak)
	a = m.M
	if !(e7 <= jE) {
		e9 = 1
		d = e9
		e = ak
		f = e7
		g = e9
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fa {
		D = b
		goto e
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fb
	if fb != 0 {
		D = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	D = b
	goto e
ar:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO != 0 {
		D = b
		goto e
	}
	jP = m.G1
	jQ = m.G3
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	m.Env.PyErr_SetString(m, jR, jP+36927)
	a = m.M
	D = b
	goto e
at:
	fE = 0
	goto au
}
func Fn9882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, gJ, b, cu, by, bz, cv, bA, cw, bB, cx, bC, gK, gL, cy, gM int32
	var cz, gN, cA, bD, cB, gO, cC, gP, cD, bE, gQ, a4, gR, gS, gT, a5 int32
	var cE, cF, a6, cG, cH, a7, cI, bF, bG, bH, cJ, gU, cK, gV, cL, bI int32
	var gW, cM, gX, cN, c, v, d, bJ, cO, cP, gY, gZ, cQ, cR, Q, g0 int32
	var cS, cT, cU, g1, g2, g3, a8, cV, cW, a9, cX, cY, cZ, g4, g5, c0 int32
	var g6, R, c1, c2, c3, c4, g7, bK, g8, ay, c5, c6, g9, ha, hb, hc int32
	var hd, c7, az, he, bL, A, hf, c8, bM, c9, bN, da, hg, B, e, f int32
	var db, dc, hh, hi, S, dd, de, df, hj, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, hk, hl, hm, hn, dp, T, ho, dq, hp, bO, bP, C, w, hq int32
	var dr, hr, hs, ht, hu, hv, bQ, hw, ds, bR, dt, hx, du, bS, dv, hy int32
	var hz, bT, bU, hA, x, dw, dx, dy, hB, bV, hC, aA, dz, dA, hD, hE int32
	var hF, hG, hH, dB, hI, dC, dD, dE, dF, dG, dH, n, hJ, dI, hK, dJ int32
	var hL, hM, o, hN, dK, dL, dM, hO, hP, bW, bX, dN, dO, dP, dQ, aB int32
	var dR, U, dS, dT, hQ, hR, p, dU, dV, dW, dX, hS, ba, dY, dZ, d0 int32
	var d1, bY, bb, hT, hU, hV, hW, d2, q, d3, bc, hX, hY, hZ, h0, d4 int32
	var y, d5, h1, d6, h2, h3, d7, d8, d9, ea, eb, aC, ec, ed, ee, ef int32
	var bZ, eg, eh, b0, ei, ej, b1, ek, el, em, bd, en, eo, ep, eq, er int32
	var es, et, h4, eu, ev, ew, V, W, X, Y, Z, aa, be, bf, ex, aD int32
	var aE, aF, aG, aH, aI, aJ, ey, bg, ez, eA, eB, eC, aK, eD, eE, eF int32
	var b2, eG, h5, z, bh, h6, eH, h7, eI, h8, h9, r, ia, eJ, eK, ib int32
	var ic, ab, aL, eL, eM, b3, b4, eN, eO, D, bi, bj, bk, id, ie, eP int32
	var eQ, ig, s, ih, ii, ij, ik, il, eR, eS, eT, eU, eV, aM, eW, aN int32
	var bl, im, aO, eX, in, io, ip, iq, b5, ir, is, it, iu, iv, eY, j int32
	var iw, aP, eZ, ix, iy, iz, iA, b6, iB, E, e0, iC, e1, iD, iE, e2 int32
	var e3, e4, e5, e6, b7, e7, e8, e9, fa, fb, F, fc, iF, b8, iG, aQ int32
	var fd, fe, iH, iI, iJ, iK, iL, ff, b9, fg, fh, t, iM, fi, iN, fj int32
	var iO, iP, G, iQ, aR, fk, fl, bm, iR, H, fm, fn, iS, aS, fo, iT int32
	var iU, iV, iW, ca, iX, ac, ad, ae, af, fp, I, fq, fr, cb, iY, iZ int32
	var fs, i0, i1, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, i2, g int32
	var h, i, cc, ag, ah, ai, aj, ak, al, am, an, fE, u, i3, fF, i4 int32
	var fG, i5, i6, k, i7, bn, fH, fI, i8, fJ, J, i9, cd, ao, fK, fL int32
	var fM, fN, ap, ja, jb, jc, bo, ce, fO, fP, fQ, fR, aT, fS, aq, fT int32
	var aU, fU, fV, fW, fX, fY, fZ, f0, f1, aV, f2, f3, jd, f4, f5, je int32
	var aW, f6, jf, jg, jh, ji, cf, jj, K, jk, aX, f7, jl, jm, jn, jo int32
	var cg, jp, L, f8, jq, f9, jr, js, ga, gb, gc, gd, ge, ch, gf, gg int32
	var gh, gi, gj, bp, bq, aY, jt, aZ, a0, ci, cj, ck, cl, gk, cm, cn int32
	var co, cp, cq, ar, cr, as, cs, ct, br, at, au, bs, gl, gm, gn, gp int32
	var gq, gr, bt, gs, gt, gu, gv, bu, gw, gx, gy, gz, ju, jv, av, N int32
	var O, aw, gA, l, ax, P, gB, gC, bv, gD, gE, bw, gF, gG, bx, gH int32
	var gI, a1, a2 int32
	var jw, jx int64
	_, _, _ = gT, g0, g3
	a3 = 0
	gJ = m.G0
	b = gJ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jx
	if l3 == a3 {
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by < 0 {
		goto n
	}
	if by == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto aY
	default:
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 44633
	g0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a0
	}
	cS = Q + 5792
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 1 {
		goto a2
	}
	cT = 3
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	if l2 < 1 {
		goto a4
	}
	cU = Q + 24710
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, Q+98279, b)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a8 == 0 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cV {
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cW
	if cW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	cZ = m.G1
	Fn9771(m, cZ+44619, 39, cZ+2156)
	a = m.M
	a1 = b
	a2 = 0
h:
	m.G0 = a1 + 112
	return a2
i:
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto V
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gC
	if gC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if bv == 0 {
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gD {
		goto q
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gE
	if gE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if bw == 0 {
		goto r
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gF {
		goto r
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gG
	if gG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bx == 0 {
		a1 = l
		a2 = P
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gH {
		a1 = l
		a2 = P
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gI
	if gI != 0 {
		a1 = l
		a2 = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	a1 = l
	a2 = P
	goto h
e:
	if 1073741823 < av {
		l = b
		ax = N
		P = O
		goto i
	}
	gA = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gA
	if gA != 0 {
		l = b
		ax = N
		P = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	l = b
	ax = N
	P = O
	goto i
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bs == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gl {
		goto t
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gm
	if gm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	if au == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if ar == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bt == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gs {
		goto w
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gt
	if gt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	gu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gu {
		goto x
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gv
	if gv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bu == 0 {
		goto y
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gw {
		goto y
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gx
	if gx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	gy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gy {
		goto z
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gz
	if gz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	ju = m.G1
	Fn9771(m, ju+44619, ct, cs)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(br)))
	av = jv
	N = cr
	O = 0
	aw = br
	goto e
A:
	ar = cm
	cr = c
	as = cn
	cs = co
	ct = cp
	br = R
	at = cq
	au = 0
	goto s
B:
	gk = 0
	cm = gk
	cn = cj
	co = ck
	cp = cl
	cq = gk
	goto A
f:
	ci = 0
	ar = ci
	cr = aU
	as = aZ
	cs = a0
	ct = 56
	br = R
	at = ci
	au = ci
	goto s
j:
	jt = *(*int32)(unsafe.Add(a, uint32(aY)))
	av = jt
	N = bp
	O = bq
	aw = aY
	goto e
C:
	i3 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[212])))
	i4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if fG == 0 {
		goto a6
	}
	i5 = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, u, fF)
	a = m.M
	k = i5
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	i7 = m.G1
	bn = 55
	if k != 0 {
		goto a8
	}
	fK = u
	fL = 0
	fM = i7 + 2156
a9:
	cm = fK
	cn = fL
	co = fM
	cp = bn
	cq = 0
	goto A
W:
	cj = 0
	ck = fE
	cl = 55
	goto B
b:
	ar = ag
	cr = ah
	as = aj
	cs = ak
	ct = al
	br = ai
	at = am
	au = an
	goto s
a:
	cc = 0
	ag = cc
	ah = c
	ai = d
	aj = g
	ak = h
	al = i
	am = cc
	an = cc
	goto b
X:
	if eF != 0 {
		goto Y
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	eG = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[213])))
	z = Fn9762(m, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	bh = 66
	if z != 0 {
		goto ba
	}
	g = b2
	h = eG + 2156
	i = bh
	goto a
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = B
	if bg == 0 {
		goto D
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ez {
		goto D
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eA
	if eA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto E
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aK = 0
	if f == aK {
		ag = aK
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		al = aH
		am = aI
		an = aJ
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eD {
		ag = aK
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		al = aH
		am = aI
		an = aJ
		goto b
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	if eE != 0 {
		ag = aK
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		al = aH
		am = aI
		an = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ag = aK
	ah = aD
	ai = aE
	aj = aF
	ak = aG
	al = aH
	am = aI
	an = aJ
	goto b
k:
	ex = 0
	aD = c
	aE = d
	aF = T
	aG = be
	aH = bf
	aI = ex
	aJ = ex
	goto Z
aa:
	be = bP
	bf = bO
	goto k
c:
	aD = V
	aE = x
	aF = W
	aG = X
	aH = Y
	aI = Z
	aJ = aa
	goto Z
F:
	hJ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[212])))
	hK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dJ == 0 {
		goto bb
	}
	hL = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, n, dI)
	a = m.M
	o = hL
bc:
	hN = m.G1
	dK = 62
	if o != 0 {
		goto bd
	}
	V = c
	W = T
	X = hN + 2156
	Y = dK
	Z = 0
	aa = n
	goto c
ab:
	dH = 0
	V = c
	W = T
	X = dG
	Y = 62
	Z = dH
	aa = dH
	goto c
ac:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if dE <= 1073741823 {
		goto be
	}
	l = b
	ax = c
	P = d
	goto i
bf:
	if cR < 1 {
		goto ac
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+87)))
	if g5&4 == 0 {
		goto bg
	}
	c0 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[214])))
	R = m.Env.PyNumber_InPlaceAdd(m, d, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	if R != 0 {
		goto bh
	}
	g = cQ
	h = c0 + 2156
	i = 54
	goto a
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bj:
	gY = m.G5
	if c == gY {
		goto ac
	}
	gZ = m.G1
	cQ = 0
	cR = m.Env.PyObject_Size(m, c)
	a = m.M
	if cR != -1 {
		goto bf
	}
	g = cQ
	h = gZ + 2156
	i = 48
	goto a
R:
	switch l2 + -1 {
	case 0:
		bF = 0
		bG = a3
		goto ad
	case 1:
		cH = a3
		goto ae
	case 2:
		goto bk
	default:
		goto aZ
	}
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a5 == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
S:
	bC = 0
	gK = m.G1
	gL = Fn9873(m, l3, l1+l2<<2, b+80, bC, b+64, l2, by, gK+44633, bC)
	a = m.M
	if gL < bC {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cy != 0 {
		bD = cy
		goto bl
	}
	gM = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cz {
		goto bm
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cz + 1
bm:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	bD = cA
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cB != 0 {
		bE = cB
		goto bn
	}
	gO = m.G31
	cC = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < cC {
		goto bo
	}
	gP = m.G31
	*(*int32)(unsafe.Add(a, uint32(gP))) = cC + 1
bo:
	cD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	bE = cD
bn:
	if l2 != 0 {
		c = bD
		v = bE
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if gQ != 0 {
		c = bD
		v = bE
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 44633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 98896
	gR = m.G10
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, a4+98279, b+32)
	a = m.M
	goto n
T:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cx + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	goto S
U:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cw + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	goto T
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cv + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto U
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cJ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	if bF != 0 {
		bI = bF
		goto bt
	}
	gU = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < cK {
		goto bu
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = cK + 1
bu:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	bI = cL
bt:
	if bG != 0 {
		c = bI
		v = bG
		goto l
	}
	gW = m.G31
	cM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < cM {
		goto bv
	}
	gX = m.G31
	*(*int32)(unsafe.Add(a, uint32(gX))) = cM + 1
bv:
	cN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	c = bI
	v = cN
	goto l
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cI {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cI + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	bF = a7
	bG = cH
	goto ad
bk:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cG + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	cH = a6
	goto ae
a0:
	cS = Q + 6863
	goto a1
a2:
	cT = 1
	goto a3
a4:
	cU = Q + 98896
	goto a5
bg:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bL = he
by:
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	if A == 0 {
		goto bz
	}
	hf = m.G5
	if A != hf {
		goto bA
	}
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if c8 != 0 {
		bL = c8
		goto by
	}
	bM = 0
	B = bM
	e = bM
	f = bM
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bC:
	dc = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	S = m.Env.PyObject_VectorcallMethod(m, hi, b+80, int32(-2147483646), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	hj = m.G1
	if S == df {
		goto bD
	}
	dg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	if e == di {
		goto G
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto G
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if B == 0 {
		goto H
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto H
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if f == 0 {
		goto I
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto I
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	hk = m.G31
	if v == hk {
		goto ah
	}
	hl = m.G30
	if v == hl {
		goto ah
	}
	hm = m.G5
	if v != hm {
		goto bE
	}
ah:
	hn = m.G31
	eF = base.B2i32(v == hn)
	goto X
bh:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto ai
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c3
	c4 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[217])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[218])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bK, g8)
	a = m.M
	if ay == c3 {
		goto bF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c5 {
		u = ay
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5 + 1
	u = ay
	goto C
bF:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto aj
	}
	g9 = m.G1
	ha = m.G11
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc != 0 {
		goto bG
	}
	fE = g9 + 2156
	goto W
aj:
	hd = m.G1
	c7 = Fn9774(m, bK)
	a = m.M
	if c7 != 0 {
		u = c7
		goto C
	}
	fE = hd + 2156
	goto W
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bA:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c9 + 1
bH:
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < da {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = da + 1
bI:
	hg = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	e = bN
	f = hg
	goto bB
bE:
	hI = m.G1
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dC <= dD {
		eF = dD
		goto X
	}
	g = dC
	h = hI + 2156
	i = 66
	goto a
bD:
	dp = 59
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	ho = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(az)+88))
	hp = m.G85
	if dq == 0 {
		be = ho + 2156
		bf = dp
		goto k
	}
	if S != 0 {
		goto bJ
	}
	bO = 59
bK:
	if S != 0 {
		goto bL
	}
	bP = hj + 2156
bM:
	C = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	w = *(*int32)(unsafe.Add(a, uint32(hp)))
	if C == w {
		goto J
	}
	hq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hq)+84))
	if dr&67108864 == 0 {
		goto bN
	}
	hr = Fn9883(m, C, w)
	a = m.M
	bT = hr
ak:
	if bT == 0 {
		goto aa
	}
J:
	bU = m.G1
	Fn9771(m, bU+44619, bO, bP)
	a = m.M
	Fn9884(m, az, b+100, b+104, b+108)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[214])))
	x = m.Env.PyNumber_InPlaceAdd(m, d, hA)
	a = m.M
	if x != 0 {
		goto bO
	}
	be = bU + 2156
	bf = 61
	goto k
bJ:
	bO = 0
	goto bK
bL:
	bP = 0
	goto bM
bN:
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+84))
	if -1 < ht {
		goto m
	}
	if -1 < dr {
		goto m
	}
	hu = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if hu&1073741824 == 0 {
		goto m
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if hv&64 == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bQ == 0 {
		goto bP
	}
	hw = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if 1 <= ds {
		goto bQ
	}
	be = hw + 2156
	bf = dp
	goto k
m:
	hz = m.Env.PyErr_GivenExceptionMatches(m, C, w)
	a = m.M
	bT = hz
	goto ak
bP:
	bS = C
bR:
	if bS == 0 {
		goto bS
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bS)+128))
	if dv != w {
		bS = dv
		goto bR
	}
	goto J
bQ:
	bR = bQ + 16
	dt = ds
bT:
	hx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hx == w {
		goto J
	}
	du = dt + -1
	if du != 0 {
		bR = bR + 4
		dt = du
		goto bT
	}
	goto aa
bS:
	hy = m.G14
	bT = base.B2i32(w == hy)
	goto ak
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	dy = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[217])))
	bV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[218])))
	hC = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bV, hC)
	a = m.M
	if aA == 0 {
		goto bU
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dz {
		n = aA
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz + 1
	n = aA
	goto F
bU:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto am
	}
	hD = m.G1
	hE = m.G11
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dA, hF)
	a = m.M
	if hG != 0 {
		goto bV
	}
	dG = hD + 2156
	goto ab
am:
	hH = m.G1
	dB = Fn9774(m, bV)
	a = m.M
	if dB != 0 {
		n = dB
		goto F
	}
	dG = hH + 2156
	goto ab
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
be:
	dF = dE + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	av = dF
	N = c
	O = d
	aw = d
	goto e
bb:
	hM = m.Env.PyObject_GetAttr(m, n, dI)
	a = m.M
	o = hM
	goto bc
bd:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto an
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	hO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hP = m.G43
	if hO == hP {
		goto bW
	}
	aB = o
	dR = -2147483645
	U = 0
	dS = b + 80 | 4
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	dT = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hR
	p = Fn9763(m, aB, dS, dR)
	a = m.M
	if U == 0 {
		goto K
	}
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dW {
		goto ao
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dX
	if dX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	hS = m.G1
	ba = 0
	if p != 0 {
		goto bY
	}
	dY = 0
	V = c
	W = dY
	X = hS + 2156
	Y = dK
	Z = dY
	aa = ba
	goto c
bW:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dN {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dN + 1
bZ:
	dO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dO {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dO + 1
b0:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	aB = bW
	dR = 4
	U = bX
	dS = b + 80
	goto bX
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto aq
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	d1 = m.G1
	bY = 63
	bb = m.Env.PyObject_Str(m, x)
	a = m.M
	if bb != 0 {
		goto b1
	}
	ev = d1 + 2156
b2:
	ew = 0
	V = p
	W = ew
	X = ev
	Y = bY
	Z = ew
	aa = ba
	goto c
b1:
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[221])))
	hU = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hV = m.G17
	if hU == hV {
		q = bb
		goto ar
	}
	hW = m.G1
	d2 = Fn9885(m, bb, hT)
	a = m.M
	if d2 != 0 {
		q = d2
		goto ar
	}
	ev = hW + 2156
	goto b2
ar:
	d3 = m.G1
	bc = m.Env.PyObject_Str(m, p)
	a = m.M
	if bc != 0 {
		goto b3
	}
	eu = d3 + 2156
b4:
	V = p
	W = 0
	X = eu
	Y = bY
	Z = q
	aa = ba
	goto c
b3:
	hX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[221])))
	hY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hZ = m.G17
	if hY == hZ {
		y = bc
		goto as
	}
	h0 = m.G1
	d4 = Fn9885(m, bc, hX)
	a = m.M
	if d4 != 0 {
		y = d4
		goto as
	}
	eu = h0 + 2156
	goto b4
as:
	d5 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	h2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d8 = 25
	d9 = 31
	ea = 2
	eb = 7
	aC = Fn9886(m, b+80, 3, h2+h3+1, d7<<(uint(d8)%32)>>(uint(d9)%32)+int32(uint32(d7)>>(uint(ea)%32))&eb|(d6<<(uint(d8)%32)>>(uint(d9)%32)+int32(uint32(d6)>>(uint(ea)%32))&eb))
	a = m.M
	if aC == 0 {
		V = p
		W = y
		X = d5 + 2156
		Y = bY
		Z = q
		aa = ba
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ei = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ek = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ax:
	em = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = B
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = en
	if bd == en {
		goto L
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eo {
		goto L
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ep
	if ep != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eq {
		goto M
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	if er != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		bp = p
		bq = aC
		aY = x
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		bp = p
		bq = aC
		aY = x
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = et
	if et != 0 {
		bp = p
		bq = aC
		aY = x
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(x)))
	av = h4
	N = p
	O = aC
	aw = x
	goto e
ay:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	av = i2
	N = c
	O = fD
	aw = d
	goto e
az:
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fq {
		goto aA
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fr
	if fr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	cb = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	fs = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fu = 25
	fv = 31
	fw = 2
	fx = 7
	fy = Fn9886(m, b+80, 4, i0+i1+3, ft<<(uint(fu)%32)>>(uint(fv)%32)+int32(uint32(ft)>>(uint(fw)%32))&fx|(fs<<(uint(fu)%32)>>(uint(fv)%32)+int32(uint32(fs)>>(uint(fw)%32))&fx))
	a = m.M
	if fy != 0 {
		goto b5
	}
	g = bm
	h = cb + 2156
	i = aR
	goto a
d:
	fp = 0
	ag = ac
	ah = c
	ai = d
	aj = ad
	ak = ae
	al = af
	am = fp
	an = fp
	goto b
N:
	iM = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[225])))
	iN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if fj == 0 {
		goto b6
	}
	iO = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, t, fi)
	a = m.M
	G = iO
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	iQ = m.G1
	aR = 67
	if G != 0 {
		goto b8
	}
	ac = t
	ad = 0
	ae = iQ + 2156
	af = aR
	goto d
aB:
	g = fg
	h = fh
	i = 67
	goto a
O:
	fg = 0
	fh = b9
	goto aB
aC:
	fc = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[217])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[218])))
	iG = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iF, b8, iG)
	a = m.M
	if aQ == 0 {
		goto b9
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fd {
		t = aQ
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fd + 1
	t = aQ
	goto N
ca:
	is = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[221])))
	it = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	iu = m.G17
	if it == iu {
		j = bl
		goto aD
	}
	iv = m.G1
	eY = Fn9885(m, bl, is)
	a = m.M
	if eY != 0 {
		j = eY
		goto aD
	}
	g = aM
	h = iv + 2156
	i = aN
	goto a
Y:
	im = m.G1
	aO = m.Env.PyObject_Str(m, d)
	a = m.M
	if aO != 0 {
		goto cb
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	in = m.G1
	fg = eX
	fh = in + 2156
	goto aB
ba:
	h6 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[226])))
	h7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if eI == 0 {
		goto cc
	}
	h8 = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, z, eH)
	a = m.M
	r = h8
cd:
	ia = m.G1
	if r != 0 {
		goto ce
	}
	g = b2
	h = ia + 2156
	i = bh
	goto a
cc:
	h9 = m.Env.PyObject_GetAttr(m, z, eH)
	a = m.M
	r = h9
	goto cd
ce:
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ic = m.G43
	if ib == ic {
		goto cf
	}
	D = r
	bi = 0
	bj = -2147483647
	bk = b + 84
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	id = Fn9763(m, D, bk, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9747(m, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	ig = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s != 0 {
		goto cg
	}
	g = 0
	h = ig + 2156
	i = bh
	goto a
cf:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eL + 1
ch:
	eM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eM {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM + 1
ci:
	b3 = 2
	b4 = b + 80
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		D = aL
		bi = ab
		bj = b3
		bk = b4
		goto P
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eO
	if eO != 0 {
		D = aL
		bi = ab
		bj = b3
		bk = b4
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = aL
	bi = ab
	bj = b3
	bk = b4
	goto P
cg:
	ih = m.G31
	if s == ih {
		goto aG
	}
	ii = m.G30
	if s == ii {
		goto aG
	}
	ij = m.G5
	if s != ij {
		goto cj
	}
aG:
	ik = m.G31
	eT = base.B2i32(s == ik)
ck:
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	if eT != 0 {
		goto Y
	}
	eW = m.G1
	aN = 69
	bl = m.Env.PyObject_Str(m, d)
	a = m.M
	if bl != 0 {
		goto ca
	}
	g = aM
	h = eW + 2156
	i = aN
	goto a
cj:
	il = m.G1
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if eR <= eS {
		eT = eS
		goto ck
	}
	g = eR
	h = il + 2156
	i = bh
	goto a
cb:
	io = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[221])))
	ip = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iq = m.G17
	if ip == iq {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
		F = aO
		goto aC
	}
	b5 = Fn9885(m, aO, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	ir = m.G1
	if b5 != 0 {
		F = b5
		goto aC
	}
	b9 = ir + 2156
	goto O
aD:
	iw = m.G1
	aP = m.Env.PyObject_Str(m, c)
	a = m.M
	if aP == 0 {
		eZ = 0
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
		ix = m.G1
		ac = j
		ad = eZ
		ae = ix + 2156
		af = aN
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[221])))
	iz = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	iA = m.G17
	if iz != iA {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	E = aP
cm:
	e0 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	iD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e3 = 25
	e4 = 31
	e5 = 2
	e6 = 7
	b7 = Fn9886(m, b+80, 3, iD+iE+1, e2<<(uint(e3)%32)>>(uint(e4)%32)+int32(uint32(e2)>>(uint(e5)%32))&e6|(e1<<(uint(e3)%32)>>(uint(e4)%32)+int32(uint32(e1)>>(uint(e5)%32))&e6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	if b7 != 0 {
		goto cn
	}
	ac = j
	ad = aM
	ae = e0 + 2156
	af = aN
	goto d
cl:
	b6 = Fn9885(m, aP, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	iB = m.G1
	if b6 != 0 {
		E = b6
		goto cm
	}
	ac = j
	ad = aM
	ae = iB + 2156
	af = aN
	goto d
cn:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e7 {
		goto aI
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e8
	if e8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	e9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	fD = b7
	goto ay
b9:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto aK
	}
	iH = m.G1
	iI = m.G11
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, fe, iJ)
	a = m.M
	if iK != 0 {
		goto co
	}
	b9 = iH + 2156
	goto O
aK:
	iL = m.G1
	ff = Fn9774(m, b8)
	a = m.M
	if ff != 0 {
		t = ff
		goto N
	}
	b9 = iL + 2156
	goto O
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b6:
	iP = m.Env.PyObject_GetAttr(m, t, fi)
	a = m.M
	G = iP
	goto b7
b8:
	fk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	iR = m.G1
	H = Fn9763(m, G, b+84, -2147483647)
	a = m.M
	if H == 0 {
		g = bm
		h = iR + 2156
		i = aR
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fm {
		goto aM
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fn
	if fn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	iS = m.G1
	aS = m.Env.PyObject_Str(m, H)
	a = m.M
	if aS == 0 {
		fo = 0
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = fo
		iT = m.G1
		ac = H
		ad = fo
		ae = iT + 2156
		af = aR
		goto d
	}
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[221])))
	iV = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	iW = m.G17
	if iV == iW {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
		I = aS
		goto az
	}
	ca = Fn9885(m, aS, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	iX = m.G1
	if ca != 0 {
		I = ca
		goto az
	}
	ac = H
	ad = bm
	ae = iX + 2156
	af = aR
	goto d
b5:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto aN
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fB {
		goto aO
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fC
	if fC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fD = fy
	goto ay
a6:
	i6 = m.Env.PyObject_GetAttr(m, u, fF)
	a = m.M
	k = i6
	goto a7
cp:
	fN = 0
	ap = Fn9887(m, c, 1, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	ja = m.G1
	if ap != 0 {
		goto cq
	}
	cm = J
	cn = fN
	co = ja + 2156
	cp = bn
	cq = ao
	goto A
a8:
	fH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fH {
		goto aP
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fI
	if fI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	i8 = m.G1
	fJ = 0
	J = Fn9887(m, c, 2, fJ)
	a = m.M
	if J == 0 {
		cj = fJ
		ck = i8 + 2156
		cl = bn
		goto B
	}
	i9 = m.G1
	cd = 0
	ao = Fn9887(m, c, cd, cd)
	a = m.M
	if ao != 0 {
		goto cp
	}
	fK = J
	fL = cd
	fM = i9 + 2156
	goto a9
cq:
	jb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jc = m.G43
	if jb == jc {
		goto cr
	}
	aT = k
	fS = b + 80 | 4
	aq = 0
	fT = -2147483645
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	aU = Fn9763(m, aT, fS, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	if aq == 0 {
		goto Q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fU {
		goto Q
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fV
	if fV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	fW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	fY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aR:
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f0 {
		goto aS
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f1
	if f1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aS:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	f2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f2 {
		goto aT
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f3
	if f3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jd = m.G1
	if aU != 0 {
		goto ct
	}
	cj = aV
	ck = jd + 2156
	cl = bn
	goto B
cr:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fO + 1
cu:
	fP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fP {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fP + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	fQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	aT = bo
	fS = b + 80
	aq = ce
	fT = 4
	goto cs
ct:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto aV
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	je = m.G1
	aW = m.Env.PyObject_Str(m, R)
	a = m.M
	if aW == 0 {
		f6 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = f6
		jf = m.G1
		aZ = f6
		a0 = jf + 2156
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[221])))
	jh = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ji = m.G17
	if jh != ji {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	K = aW
cx:
	jk = m.G1
	aX = m.Env.PyObject_Str(m, aU)
	a = m.M
	if aX != 0 {
		goto cy
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f7
	jl = m.G1
	aZ = f7
	a0 = jl + 2156
	goto f
cw:
	cf = Fn9885(m, aW, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	jj = m.G1
	if cf != 0 {
		K = cf
		goto cx
	}
	aZ = aV
	a0 = jj + 2156
	goto f
cy:
	jm = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[221])))
	jn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	jo = m.G17
	if jn != jo {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	L = aX
cA:
	f8 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	f9 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	jr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	js = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gb = 25
	gc = 31
	gd = 2
	ge = 7
	ch = Fn9886(m, b+80, 3, jr+js+1, ga<<(uint(gb)%32)>>(uint(gc)%32)+int32(uint32(ga)>>(uint(gd)%32))&ge|(f9<<(uint(gb)%32)>>(uint(gc)%32)+int32(uint32(f9)>>(uint(gd)%32))&ge))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	if ch != 0 {
		goto cB
	}
	aZ = aV
	a0 = f8 + 2156
	goto f
cz:
	cg = Fn9885(m, aX, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	jp = m.G1
	if cg != 0 {
		L = cg
		goto cA
	}
	aZ = aV
	a0 = jp + 2156
	goto f
cB:
	gf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gf {
		goto aW
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gg
	if gg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gh {
		goto aX
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gi
	if gi != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gj
	bp = aU
	bq = ch
	aY = R
	goto j
}
