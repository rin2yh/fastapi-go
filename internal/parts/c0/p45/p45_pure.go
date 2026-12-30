//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p44"
	"unsafe"
)

func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc + 81475
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc + 30144
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bc+122397, b+16)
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
	Fn388(m, hL+81456, 2676, hL+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS + 81475
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS + 30144
	kC = m.G10
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bS+122397, b+48)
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
	Fn388(m, ho+81456, p, ho+2351)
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
	hX = Fn524(m, l3, cV, b+96, b3, b+80, l2, bb, hW+81475, b3)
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
	hS = Fn524(m, l3, cV, b+96, bZ, b+80, l2, bb, hR+81475, bZ)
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
	dn = Fn399(m, aw, dl, dm)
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
	f = Fn399(m, O, bj, bk)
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
	ak = Fn644(m, K, L)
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
	dg = Fn410(m, b9)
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
	dy = Fn410(m, cc)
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
	dH = Fn399(m, ay, dF, dG)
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
	dR = Fn574(m, H, i)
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
	dX = Fn410(m, cf)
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
	ah = Fn394(m, I, i, ch)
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
	aB = Fn590(m, D, ai, ci)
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
	eo = Fn399(m, aC, em, en)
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
	u = Fn394(m, ak, i, eK)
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
	eN = Fn400(m, u, i8)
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
	eR = Fn410(m, cn)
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
	e9 = Fn399(m, aE, e8, e7)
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
		jH = Fn534(m, z, b8)
		a = m.M
		e = jH
		goto aT
	}
cM:
	jI = Fn535(m, z, b8)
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
	jZ = m.Env.PyErr_Format(m, jY, jW+81188, b)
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
	f1 = Fn423(m, j7)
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
	gu = Fn410(m, cD)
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
	gD = Fn399(m, aL, gB, gC)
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
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 85813
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30144
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6181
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
	iD = m.Env.PyErr_Format(m, iC, aq+122397, b)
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
	Fn388(m, iq+85794, 3445, iq+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 85813
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30144
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+122397, b+160)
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
	a8 = Fn399(m, as, d5, d6)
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
	Fn388(m, h1+85794, b5, h1+2351)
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
	it = Fn524(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+85813, co)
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
	dT = aq + 7131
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
	d0 = Fn410(m, ct)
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
	eh = Fn410(m, cw)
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
	eW = Fn410(m, cB)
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
	Fn368(m, ad)
	a = m.M
	Fn368(m, ae)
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
	k3 = Fn553(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 30144
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+59132, b+144)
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
	kZ = Fn553(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 30144
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+59132, b+80)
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
	jA = m.Env.PyErr_Format(m, jz, jx+122481, b+112)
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
	fm = 30144
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+59132, b+128)
	a = m.M
	bm = h
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 122975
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
	jG = Fn556(m, jF)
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
	Fn368(m, L)
	a = m.M
	Fn368(m, N)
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
	jV = Fn440(m, fU, jU)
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
	v = Fn382(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[8])))
	g = Fn760(m, fZ+888680, P, j0)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30210
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+29915, b+96)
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
	gf = Fn399(m, aB, gd, gc)
	a = m.M
	Fn368(m, cY)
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
	km = m.Env.PyErr_Format(m, kl, kj+122481, b+48)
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
	gu = 30144
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+59132, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 122975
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
	ks = Fn556(m, kr)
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
	kR = m.Env.PyErr_Format(m, kQ, kO+122758, b+32)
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
	hl = 122975
	goto ch
cd:
	hu = 122975
	goto ce
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	if l1 != 0 {
		a = l1 + 4
	} else {
		a = 0
	}
	b = m.Env.PyObject_Vectorcall(m, l0, a, l2-base.B2i32(l2 != 0), l3)
	return b
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 35009
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30144
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6181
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
	iD = m.Env.PyErr_Format(m, iC, aq+122397, b)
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
	Fn388(m, iq+34990, 3475, iq+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 35009
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30144
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+122397, b+160)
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
	a8 = Fn399(m, as, d5, d6)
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
	Fn388(m, h1+34990, b5, h1+2351)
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
	it = Fn524(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+35009, co)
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
	dT = aq + 7131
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
	d0 = Fn410(m, ct)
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
	eh = Fn410(m, cw)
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
	eW = Fn410(m, cB)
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
	Fn368(m, ad)
	a = m.M
	Fn368(m, ae)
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
	k3 = Fn553(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 30144
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+59132, b+144)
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
	kZ = Fn553(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 30144
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+59132, b+80)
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
	jA = m.Env.PyErr_Format(m, jz, jx+122481, b+112)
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
	fm = 30144
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+59132, b+128)
	a = m.M
	bm = i
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 122975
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
	jG = Fn556(m, jF)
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
	Fn368(m, L)
	a = m.M
	Fn368(m, N)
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
	jV = Fn440(m, fU, jU)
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
	v = Fn382(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[8])))
	h = Fn760(m, fZ+888680, P, j0)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30210
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+29915, b+96)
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
	gf = Fn399(m, aB, gd, gc)
	a = m.M
	Fn368(m, cY)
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
	km = m.Env.PyErr_Format(m, kl, kj+122481, b+48)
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
	gu = 30144
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+59132, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 122975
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
	ks = Fn556(m, kr)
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
	kR = m.Env.PyErr_Format(m, kQ, kO+122758, b+32)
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
	hl = 122975
	goto ch
cd:
	hu = 122975
	goto ce
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 33376
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30144
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6181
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
	iD = m.Env.PyErr_Format(m, iC, aq+122397, b)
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
	Fn388(m, iq+33357, 3495, iq+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 33376
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30144
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+122397, b+160)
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
	a8 = Fn399(m, as, d5, d6)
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
	Fn388(m, h1+33357, b5, h1+2351)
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
	it = Fn524(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+33376, co)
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
	dT = aq + 7131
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
	d0 = Fn410(m, ct)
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
	eh = Fn410(m, cw)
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
	eW = Fn410(m, cB)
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
	Fn368(m, ad)
	a = m.M
	Fn368(m, ae)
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
	k3 = Fn553(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 30144
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+59132, b+144)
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
	kZ = Fn553(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 30144
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+59132, b+80)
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
	jA = m.Env.PyErr_Format(m, jz, jx+122481, b+112)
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
	fm = 30144
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+59132, b+128)
	a = m.M
	bm = i
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 122975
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
	jG = Fn556(m, jF)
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
	Fn368(m, L)
	a = m.M
	Fn368(m, N)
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
	jV = Fn440(m, fU, jU)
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
	v = Fn382(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[8])))
	h = Fn760(m, fZ+888680, P, j0)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30210
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+29915, b+96)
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
	gf = Fn399(m, aB, gd, gc)
	a = m.M
	Fn368(m, cY)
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
	km = m.Env.PyErr_Format(m, kl, kj+122481, b+48)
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
	gu = 30144
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+59132, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 122975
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
	ks = Fn556(m, kr)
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
	kR = m.Env.PyErr_Format(m, kQ, kO+122758, b+32)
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
	hl = 122975
	goto ch
cd:
	hu = 122975
	goto ce
}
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 14325
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 30144
	hV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	ds = aV + 6181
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
	hY = m.Env.PyErr_Format(m, hX, aV+122397, b)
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
	Fn388(m, hL+14306, 3771, hL+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8 + 14325
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8 + 30144
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, b8+122397, b+32)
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
	Fn388(m, hk+14306, r, hk+2351)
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
	hO = Fn524(m, l3, l1+l2<<2, b+80, ch, b+64, l2, cd, hN+14325, ch)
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
	ds = aV + 7131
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
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[4])))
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
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[20])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[10])))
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
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[10])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[5])))
	x = Fn382(m, jv)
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
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[8])))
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
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cA, b, cB, af, ag, aK, ah, cC, cD, v, T, cE, cF, cG, U int32
	var aL, c, cH, aM, cI, aN, cJ, V, cK, cL, cM, aO, aP, cN, y, aQ int32
	var aR, D, cO, cP, aS, cQ, aT, cR, cS, e, aU, aV, aW, W, cT, aX int32
	var cU, aY, cV, cW, d, ai, cX, cY, cZ, c0, aZ, a0, a1, aj, a2, c1 int32
	var ak, c2, E, a3, a4, c3, c4, c5, a5, o, c6, c7, al, am, a6, a7 int32
	var a8, a9, F, z, ba, bb, f, bc, bd, be, bf, bg, bh, c8, an, c9 int32
	var G, bi, bj, da, db, dc, bk, p, dd, bl, de, bm, df, dg, q, bn int32
	var bo, bp, dh, di, ao, ap, bq, br, bs, bt, bu, u, n, bv, bw, dj int32
	var w, bx, r, by, bz, bA, bB, bC, bD, aq, bE, dk, bF, dl, bG, dm int32
	var dn, x, X, bH, bI, do, dp, bJ, H, bK, bL, bM, dq, ar, dr, I int32
	var bN, bO, ds, dt, du, bP, s, dv, bQ, dw, bR, dx, dy, t, bS, bT int32
	var dz, dA, as, at, bU, bV, bW, bX, A, J, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, au, K, av, aw, dB, b7, dC, b8, dD, dE, b9, ax, ay int32
	var az, aA, aB, dF, ca, dG, cb, dH, dI, aC, cc, Y, cd, ce, cf, cg int32
	var ch, Z, ci, aa, ab, ac, ad, cj, ck, aD, aE, aF, aG, B, C, aH int32
	var aI, cl, g, h, i, j, k, l, cm, L, N, O, P, Q, R, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, ae, cx, cy, cz, S int32
	var dJ int64
	_, _ = cG, cM
	aJ = 0
	cA = m.G0
	b = cA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	cB = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	if l3 == aJ {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 104389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 122975
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, V+122397, b)
	a = m.M
b:
	cz = m.G1
	Fn1370(m, cz+104364, 278, cz+2711)
	a = m.M
	S = 0
d:
	m.G0 = b + 80
	return S
t:
	if y != 0 {
		goto R
	}
	aV = 0
	aW = 282
S:
	W = 0
	g = W
	h = aV
	i = W
	j = W
	k = aW
	l = W
a:
	cm = m.G1
	Fn1370(m, cm+104364, k, cm+2711)
	a = m.M
	L = g
	N = h
	O = i
	P = j
	Q = 0
	R = l
T:
	if P == 0 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
e:
	if L == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	if O == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	if R == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	if N == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		S = Q
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		S = Q
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy
	if cy != 0 {
		S = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = Q
	goto d
U:
	cN = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	y = cN
	goto t
V:
	if v == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
j:
	cH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[31])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aN == 0 {
		goto U
	}
	cJ = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	y = cJ
	goto t
r:
	if l2 != 1 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aL {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aL + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	c = U
	goto j
s:
	ah = 0
	cC = m.G1
	cD = Fn1495(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, cC+104389, ah)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cD < ah {
		goto V
	}
	if l2 != 0 {
		c = v
		goto j
	}
	if v != 0 {
		c = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 104389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 122975
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+122397, b+32)
	a = m.M
	goto b
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto s
k:
	cl = 0
	g = d
	h = aH
	i = cl
	j = e
	k = aI
	l = cl
	goto a
u:
	aH = 0
	aI = 287
	goto k
c:
	g = d
	h = B
	i = f
	j = e
	k = C
	l = 0
	goto a
v:
	B = bg
	C = 288
	goto c
l:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	g = d
	h = aE
	i = f
	j = e
	k = aF
	l = aG
	goto a
w:
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		g = d
		h = ab
		i = f
		j = e
		k = ac
		l = ad
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		g = d
		h = ab
		i = f
		j = e
		k = ac
		l = ad
		goto a
	}
	aD = aa
	aE = ab
	aF = ac
	aG = ad
	goto l
m:
	g = d
	h = H
	i = f
	j = e
	k = 290
	l = x
	goto a
Y:
	g = d
	h = aw
	i = au
	j = K
	k = 292
	l = av
	goto a
Z:
	if n == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if cg <= 1073741823 {
		goto aa
	}
	B = 0
	C = 288
	goto c
ab:
	if 1073741823 < X {
		B = aq
		C = bE
		goto c
	}
	cc = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	Y = 0
	cd = 288
	if cc == Y {
		aD = r
		aE = Y
		aF = cd
		aG = Y
		goto l
	}
	B = Y
	C = cd
	goto c
x:
	dF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[31])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if cb == 0 {
		goto ac
	}
	dH = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	aC = dH
ad:
	if aC == 0 {
		goto ae
	}
	L = ax
	N = ay
	O = az
	P = aA
	Q = aC
	R = aB
	goto T
af:
	cT = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[33])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aY == 0 {
		goto ag
	}
	cV = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	d = cV
ah:
	if d != 0 {
		goto ai
	}
	ai = 0
	g = ai
	h = aU
	i = ai
	j = e
	k = 284
	l = ai
	goto a
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	D = 0
	cO = m.G5
	if y != cO {
		ax = D
		ay = D
		az = D
		aA = D
		aB = D
		goto x
	}
	cP = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[32])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aT == 0 {
		goto aj
	}
	cR = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	e = cR
ak:
	aU = 0
	if e != 0 {
		goto af
	}
	aV = aU
	aW = 283
	goto S
aj:
	cS = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	e = cS
	goto ak
ag:
	cW = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	d = cW
	goto ah
ai:
	cX = m.G31
	if d == cX {
		goto z
	}
	cY = m.G30
	if d == cY {
		goto z
	}
	cZ = m.G5
	if d != cZ {
		goto al
	}
z:
	c0 = m.G31
	a1 = base.B2i32(d == c0)
am:
	if a1 != 0 {
		goto an
	}
	aj = 0
	au = aj
	K = e
	av = aj
	aw = aj
ao:
	dB = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[31])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if b8 == 0 {
		goto ap
	}
	dD = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, K)
	a = m.M
	b9 = dD
aq:
	if b9 < 0 {
		goto Y
	}
	ax = d
	ay = aw
	az = au
	aA = K
	aB = av
	goto x
al:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aZ <= a0 {
		a1 = a0
		goto am
	}
	aH = aZ
	aI = 286
	goto k
an:
	a2 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[34])))
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if E == 0 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		o = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a3 + 1
	o = E
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c7 = m.G43
	if c6 == c7 {
		goto as
	}
	F = o
	z = 0
	ba = b + 68
	bb = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	f = Fn1362(m, F, ba, bb)
	a = m.M
	if z == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	bg = 0
	if f != 0 {
		goto au
	}
	aH = bg
	aI = 287
	goto k
ar:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto av
	}
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a4, c4)
	a = m.M
	if c5 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a5 = Fn1373(m, ak)
	a = m.M
	if a5 == 0 {
		goto u
	}
	o = a5
	goto A
as:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	F = al
	z = am
	ba = b + 64
	bb = 2
	goto at
au:
	bh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[34])))
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[36])))
	c9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c8, an, c9)
	a = m.M
	if G == 0 {
		goto ay
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		p = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
	p = G
D:
	dd = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[37])))
	de = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bm == 0 {
		goto az
	}
	df = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, p, bl)
	a = m.M
	q = df
aA:
	if q != 0 {
		goto aB
	}
	bn = 0
	aa = p
	ab = bn
	ac = 288
	ad = bn
	goto w
ay:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aC
	}
	da = m.G11
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bj, db)
	a = m.M
	if dc == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bk = Fn1373(m, an)
	a = m.M
	if bk == 0 {
		goto v
	}
	p = bk
	goto D
az:
	dg = m.Env.PyObject_GetAttr(m, p, bl)
	a = m.M
	q = dg
	goto aA
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	dh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	di = m.G43
	if dh == di {
		goto aD
	}
	bu = b + 68
	u = q
	n = 0
	bv = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bw = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	w = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[39])))
	if w == 0 {
		goto Z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bx + 1
aF:
	r = m.Env.PyObject_Vectorcall(m, u, bu, bv, w)
	a = m.M
	if n == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	aq = 0
	bE = 288
	if r == aq {
		B = aq
		C = bE
		goto c
	}
	dk = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[40])))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bG == 0 {
		goto aG
	}
	dm = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, r, bF)
	a = m.M
	x = dm
aH:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if x == 0 {
		goto ab
	}
	if 1073741823 < X {
		goto H
	}
	bH = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bJ = 0
	H = m.Env.PyObject_VectorcallMethod(m, dp, b+64, int32(-2147483646), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if H != 0 {
		goto aJ
	}
	g = d
	h = bJ
	i = f
	j = e
	k = 289
	l = x
	goto a
aD:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq + 1
aK:
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < br {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = br + 1
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bu = b + 64
	u = ao
	n = ap
	bv = 2
	goto aE
aG:
	dn = m.Env.PyObject_GetAttr(m, r, bF)
	a = m.M
	x = dn
	goto aH
aJ:
	bM = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[36])))
	dr = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ar, dr)
	a = m.M
	if I == 0 {
		goto aM
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		s = I
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bN + 1
	s = I
K:
	dv = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[42])))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bR == 0 {
		goto aN
	}
	dx = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, s, bQ)
	a = m.M
	t = dx
aO:
	if t != 0 {
		goto aP
	}
	aa = s
	ab = H
	ac = 290
	ad = x
	goto w
aM:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aQ
	}
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bO, dt)
	a = m.M
	if du == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bP = Fn1373(m, ar)
	a = m.M
	if bP == 0 {
		goto m
	}
	s = bP
	goto K
aN:
	dy = m.Env.PyObject_GetAttr(m, s, bQ)
	a = m.M
	t = dy
	goto aO
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dA = m.G43
	if dz == dA {
		goto aR
	}
	A = 0
	J = t
	bY = b + 68
	bZ = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	b0 = Fn1362(m, J, bY, bZ)
	a = m.M
	if A == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if b0 == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	au = f
	K = b0
	av = x
	aw = H
	goto ao
aR:
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bU + 1
aT:
	bV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bV + 1
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	A = at
	J = as
	bY = b + 64
	bZ = 2
	goto aS
ap:
	dE = m.Env.PyObject_SetAttr(m, c, b7, K)
	a = m.M
	b9 = dE
	goto aq
ac:
	dI = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	aC = dI
	goto ad
ae:
	g = ax
	h = ay
	i = az
	j = aA
	k = 294
	l = aB
	goto a
aa:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	Z = 0
	ci = 288
	if ch == Z {
		aD = u
		aE = Z
		aF = ci
		aG = Z
		goto l
	}
	B = Z
	C = ci
	goto c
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
	bI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43]))) = l0
	aM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[44]))) = aM
	a4 = 0
	if aM != 0 {
		goto ah
	}
	c = a4
	d = 1
a:
	j5 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[43])))
	if fs == 0 {
		goto ai
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[44])))
	if c^1|base.B2i32(j7 == 0) != 0 {
		a3 = fs
		goto aj
	}
	bG = m.G1
	Fn10638(m, bG+23596, d, bG+1126)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[43])))
	if ft == 0 {
		goto f
	}
	a3 = ft
aj:
	j8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[43]))) = 0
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[43])))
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
	m.Env.PyErr_SetString(m, fB, fz+117912)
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
	bN = m.Env.PyImport_AddModuleRef(m, bM+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[45]))) = bN
	if bN == 0 {
		c = a4
		d = 1
		goto a
	}
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[46]))) = bP
	if bP == 0 {
		c = a4
		d = 1
		goto a
	}
	bQ = 0
	a5 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[43])))
	fD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[45])))
	fE = m.Env.PyObject_SetAttrString(m, fC, a5+104043, fD)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a7 + 23601
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a7 + 60639
	bS = e + 48
	fG = m.Env.PyOS_snprintf(m, bS, int32(200), a7+90976, e+bR)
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
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[47]))) = bV
	if bV == 0 {
		c = bU
		d = 1
		goto a
	}
	bW = 0
	bX = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, bX+122975, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[48]))) = bY
	if bY == 0 {
		c = bW
		d = 1
		goto a
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyUnicode_FromStringAndSize(m, b0+122975, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[49]))) = b1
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
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ+500528+ba))))
	Y = b3
	aN = fK | 65280
	L = ba + 1
ap:
	if aN&1 == 0 {
		goto aq
	}
	fL = m.G1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+500528+L))))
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
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(fQ+499920+aR))))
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
	b6 = fN + 500528 + L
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
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+500528+L+2))))
	bc = L + 3
	aO = fP
	bd = an<<7&16256 + bb
	goto q
at:
	j2 = m.G1
	j3 = m.G6
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	m.Env.PyErr_SetString(m, j4, j2+89267)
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
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(ce+500480+aU+48))))
	cf = fU & 511
	cg = m.Env.PyBytes_FromStringAndSize(m, am+bi, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce+965556+aU+756))) = cg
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
	*(*int32)(unsafe.Add(a, uint32(fT+965556+aR+160))) = aT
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
	fW = *(*int32)(unsafe.Add(a, uint32(fV+965556+bl)))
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
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[50]))) = co
	if co == aV {
		c = aV
		d = cm
		goto a
	}
	cp = 1
	fZ = m.G1
	cq = m.Env.PyLong_FromLong(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[51]))) = cq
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
	ct = Fn10625(m, 0, cs+826704, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[52]))) = ct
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[52])))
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
	cz = Fn10625(m, cw, cx+826792, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[53]))) = cz
	if cz == cy {
		goto aI
	}
	cA = m.G1
	cB = 0
	cC = Fn10625(m, cB, cA+826812, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[54]))) = cC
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[55])))
	if ga == 0 {
		goto aK
	}
	bn = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[43])))
	gc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[56])))
	gd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[57])))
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
	gg = m.Env.PyDict_GetItemString(m, bo, gf+23601)
	a = m.M
	if gg != 0 {
		goto aL
	}
	cD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[43])))
	gi = m.Env.PyDict_SetItemString(m, bo, cD+23601, gh)
	a = m.M
	if gi < 0 {
		goto e
	}
aL:
	z = m.G1
	bp = m.G9
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60]))) = bp
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61]))) = z + 966260
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62]))) = z + 966172
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63]))) = z + 966132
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
	gn = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[44])))
	gp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[64])))
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[65])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[52])))
	cw = f5
	goto s
aM:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[66])))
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
	gu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[44])))
	gv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[66])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[67])))
	aa = Fn10630(m, gy, ap, ap, ap, ap)
	a = m.M
	if aa == 0 {
		c = w
		d = 4
		goto a
	}
	cI = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[44])))
	gA = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[67])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[68])))
	ab = Fn10630(m, gD, aq, aq, aq, aq)
	a = m.M
	if ab == 0 {
		c = w
		d = 5
		goto a
	}
	cL = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[44])))
	gF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[68])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[69])))
	ac = Fn10630(m, gI, ar, ar, ar, ar)
	a = m.M
	if ac == 0 {
		c = w
		d = 6
		goto a
	}
	cO = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[44])))
	gK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[69])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[70])))
	ad = Fn10630(m, gN, as, as, as, as)
	a = m.M
	if ad == 0 {
		c = w
		d = 7
		goto a
	}
	cR = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[44])))
	gP = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[70])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[71])))
	af = Fn10630(m, gS, ae, ae, ae, ae)
	a = m.M
	if af == 0 {
		c = w
		d = 8
		goto a
	}
	cU = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[44])))
	gU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[71])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[73])))
	cX = 1
	gY = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[74])))
	N = Fn10630(m, gX, e+48, cX, gY, cX)
	a = m.M
	if N == 0 {
		c = 1
		d = 9
		goto a
	}
	cY = 9
	gZ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[72])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[44])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[73])))
	c5 = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[74])))
	O = Fn10630(m, g4, e+48, c5, g5, c5)
	a = m.M
	if O == 0 {
		c = 1
		d = 10
		goto a
	}
	c6 = 10
	g6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[75])))
	ah = Fn10631(m, O, c7)
	a = m.M
	if ah == 0 {
		aG = c6
		aH = O
		goto g
	}
	c8 = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[44])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[73])))
	dd = 1
	hc = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[74])))
	P = Fn10630(m, hb, e+48, dd, hc, dd)
	a = m.M
	if P == 0 {
		c = 1
		d = 11
		goto a
	}
	de = 11
	hd = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[76])))
	ai = Fn10631(m, P, df)
	a = m.M
	if ai == 0 {
		aG = de
		aH = P
		goto g
	}
	dg = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[44])))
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
	hh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[73])))
	dl = 1
	hj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[74])))
	Q = Fn10630(m, hi, e+48, dl, hj, dl)
	a = m.M
	if Q == 0 {
		c = 1
		d = 12
		goto a
	}
	dm = 12
	hk = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[77])))
	aj = Fn10631(m, Q, dn)
	a = m.M
	if aj == 0 {
		aG = dm
		aH = Q
		goto g
	}
	do = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[44])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[73])))
	dt = 1
	hq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[74])))
	R = Fn10630(m, hp, e+48, dt, hq, dt)
	a = m.M
	if R == 0 {
		c = 1
		d = 13
		goto a
	}
	du = 13
	hr = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[78])))
	ak = Fn10631(m, R, dv)
	a = m.M
	if ak == 0 {
		aG = du
		aH = R
		goto g
	}
	dw = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[44])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[67])))
	D = Fn10632(m, hw)
	a = m.M
	if D == 0 {
		c = 1
		d = 15
		goto a
	}
	hx = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[79])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[80])))
	hB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[81])))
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
	hD = m.Env.PyDict_SetItemString(m, i, hC+104136, o)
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[82])))
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[83])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[84])))
	dW = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[85])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[86])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[87])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[80])))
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
	hT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[44])))
	hU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[80])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[47])))
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[88])))
	hX = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[81])))
	hY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[89])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[90])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[91])))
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
	h7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[92])))
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[81])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[44])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[93])))
	A = Fn10637(m, at+826544, 0, h7, h8, h9, ia)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[94])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	ij = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[81])))
	ik = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	il = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[96])))
	E = Fn10637(m, av+826560, bx, ii, ij, ik, il)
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
	ek = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[97])))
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
	is = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[98])))
	it = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[81])))
	iu = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	iv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	F = Fn10637(m, aw+826576, by, is, it, iu, iv)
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
	ep = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[100])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[101])))
	iD = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[81])))
	iE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[44])))
	iF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[102])))
	G = Fn10637(m, ax+826592, bz, iC, iD, iE, iF)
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
	eu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[103])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	iN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[81])))
	iO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[44])))
	iP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
	H = Fn10637(m, ay+826608, bA, iM, iN, iO, iP)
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
	ez = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[106])))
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
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[107])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[81])))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[109])))
	C = Fn10637(m, az+826624, eD, i0, i1, i2, i3)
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
	eE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[110])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[111])))
	jb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[81])))
	jc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[44])))
	jd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[112])))
	I = Fn10637(m, aB+826640, eJ, ja, jb, jc, jd)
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
	eK = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[113])))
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
	jk = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[114])))
	jl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[81])))
	jm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[44])))
	jn = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[115])))
	J = Fn10637(m, aC+826656, eP, jk, jl, jm, jn)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[116])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[47])))
	jv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[88])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[44])))
	jz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[88])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[90])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[91])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	jK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	jL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[44])))
	jM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[117])))
	K = Fn10637(m, aD+826672, bD, jJ, jK, jL, jM)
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
	jO = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[44])))
	jP = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[110])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[118])))
	jS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[81])))
	jT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[44])))
	jU = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	V = Fn10637(m, aF+826688, e8, jR, jS, jT, jU)
	a = m.M
	if V == 0 {
		c = 1
		d = 208
		goto a
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e9 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[44])))
	jX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[118])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[44])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[120])))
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
	m.Env.PyErr_SetString(m, kc, ka+23596)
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
	Fn12445(m, fU+50046, k, fU+854)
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
	w = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[121])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[122])))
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
	Fn12445(m, eC+50003, a4, eC+854)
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
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[123])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[124])))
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
	m.Env.PyErr_SetString(m, f2, f0+77816)
	a = m.M
	n = bm
	o = bY
	goto d
a2:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[125])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[126])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[127])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[128])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[129])))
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
	db = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[130])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[131])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[132])))
	bn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[133])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[134])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[132])))
	br = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[135])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[136])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[137])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[138])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[139])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[132])))
	bv = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[135])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[140])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[141])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[132])))
	bB = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[135])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[135])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[132])))
	bC = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[135])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[136])))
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
	hU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[132])))
	bD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[135])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[140])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[142])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[139])))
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[143])))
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
	fy = 30144
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fx + fy
	iH = m.G25
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, fx+59132, b+32)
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
	iB = m.Env.PyErr_Format(m, iA, iy+122481, b)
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
	fl = 30144
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk + fl
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, fk+59132, b+16)
	a = m.M
	d = 0
	e = bO
	f = fj
	goto a
cf:
	fl = 122975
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
	fy = 122975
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
