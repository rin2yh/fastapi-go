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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc + 81977
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc + 30434
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bc+123345, b+16)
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
	Fn388(m, hL+81958, 2676, hL+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS + 81977
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS + 30434
	kC = m.G10
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bS+123345, b+48)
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
	Fn388(m, ho+81958, p, ho+2422)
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
	hX = Fn524(m, l3, cV, b+96, b3, b+80, l2, bb, hW+81977, b3)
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
	hS = Fn524(m, l3, cV, b+96, bZ, b+80, l2, bb, hR+81977, bZ)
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
	jZ = m.Env.PyErr_Format(m, jY, jW+81690, b)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 86380
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30434
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6331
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
	iD = m.Env.PyErr_Format(m, iC, aq+123345, b)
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
	Fn388(m, iq+86361, 3445, iq+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 86380
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30434
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+123345, b+160)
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
	Fn388(m, h1+86361, b5, h1+2422)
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
	it = Fn524(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+86380, co)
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
	dT = aq + 7301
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
	hu = 30434
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+59554, b+144)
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
	hl = 30434
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+59554, b+80)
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
	jA = m.Env.PyErr_Format(m, jz, jx+123429, b+112)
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
	fm = 30434
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+59554, b+128)
	a = m.M
	bm = h
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 123923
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
	g = Fn760(m, fZ+900584, P, j0)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30500
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+30205, b+96)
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
	km = m.Env.PyErr_Format(m, kl, kj+123429, b+48)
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
	gu = 30434
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+59554, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 123923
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
	kR = m.Env.PyErr_Format(m, kQ, kO+123706, b+32)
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
	hl = 123923
	goto ch
cd:
	hu = 123923
	goto ce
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 35342
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30434
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6331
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
	iD = m.Env.PyErr_Format(m, iC, aq+123345, b)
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
	Fn388(m, iq+35323, 3475, iq+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 35342
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30434
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+123345, b+160)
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
	Fn388(m, h1+35323, b5, h1+2422)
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
	it = Fn524(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+35342, co)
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
	dT = aq + 7301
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
	hu = 30434
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+59554, b+144)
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
	hl = 30434
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+59554, b+80)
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
	jA = m.Env.PyErr_Format(m, jz, jx+123429, b+112)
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
	fm = 30434
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+59554, b+128)
	a = m.M
	bm = i
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 123923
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
	h = Fn760(m, fZ+900584, P, j0)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30500
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+30205, b+96)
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
	km = m.Env.PyErr_Format(m, kl, kj+123429, b+48)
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
	gu = 30434
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+59554, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 123923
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
	kR = m.Env.PyErr_Format(m, kQ, kO+123706, b+32)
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
	hl = 123923
	goto ch
cd:
	hu = 123923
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 33666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 30434
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 6331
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
	iD = m.Env.PyErr_Format(m, iC, aq+123345, b)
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
	Fn388(m, iq+33647, 3495, iq+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 33666
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 30434
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+123345, b+160)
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
	Fn388(m, h1+33647, b5, h1+2422)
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
	it = Fn524(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+33666, co)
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
	dT = aq + 7301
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
	hu = 30434
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+59554, b+144)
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
	hl = 30434
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+59554, b+80)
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
	jA = m.Env.PyErr_Format(m, jz, jx+123429, b+112)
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
	fm = 30434
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+59554, b+128)
	a = m.M
	bm = i
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 123923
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
	h = Fn760(m, fZ+900584, P, j0)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 30500
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+30205, b+96)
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
	km = m.Env.PyErr_Format(m, kl, kj+123429, b+48)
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
	gu = 30434
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+59554, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 123923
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
	kR = m.Env.PyErr_Format(m, kQ, kO+123706, b+32)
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
	hl = 123923
	goto ch
cd:
	hu = 123923
	goto ce
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, n, bn, fn, aW, aX, bo, aY, bp, aZ, fo, fp, bq, fq, br, fr int32
	var bs, a0, fs, aI, ft, fu, fv, aJ, bt, bu, aK, bv, a1, a2, bw, fw int32
	var bx, fx, by, f, an, bz, bA, fy, a3, fz, ao, bB, Y, fA, bC, bD int32
	var bE, fB, fC, fD, aL, bF, bG, bH, bI, fE, fF, fG, bJ, y, fH, bK int32
	var fI, bL, fJ, fK, A, aM, bM, fL, fM, a4, a5, bN, bO, bP, bQ, bR int32
	var Z, ap, bS, d, bT, bU, bV, bW, a6, fN, fO, fP, fQ, a7, aq, bX int32
	var fR, fS, ar, bY, bZ, fT, a8, b0, fU, b1, b2, S, b3, b4, b5, fV int32
	var fW, b, b6, b7, b8, fX, fY, b9, fZ, f0, f1, e, ca, cb, f2, f3 int32
	var cc, f4, f5, f6, c, cd, f7, f8, ce, f9, ga, gb, aa, cf, cg, gc int32
	var gd, ge, F, ch, gf, gg, gh, ci, cj, ck, gi, gj, cl, gk, gl, gm int32
	var v, gn, gp, gq, gr, cm, cn, co, B, cp, cq, cr, cs, gs, gt, gu int32
	var as, gv, gw, at, ct, cu, cv, cw, cx, cy, cz, gx, gy, gz, gA, au int32
	var gB, gC, av, cA, cB, gD, cC, cD, cE, gE, cF, cG, cH, cI, a9, gF int32
	var gG, cJ, aw, cK, gH, ba, cL, gI, gJ, C, gK, gL, gM, cM, cN, cO int32
	var gN, gO, gP, gQ, cP, cQ, cR, gR, bb, cS, gS, gT, D, gU, gV, gW int32
	var cT, cU, cV, cW, gX, gY, cX, gZ, g0, g1, ab, cY, cZ, g2, c0, g3 int32
	var g4, g5, c1, g6, g7, c2, g8, g9, ha, q, hb, hc, hd, he, c3, c4 int32
	var T, c5, hf, bc, c6, hg, hh, r, hi, hj, c7, c8, c9, hk, bd, aN int32
	var da, G, hl, hm, hn, db, dc, dd, ho, hp, de, hq, hr, hs, ac, df int32
	var dg, ht, dh, hu, hv, di, hw, hx, hy, w, hz, hA, dj, dk, dl, hB int32
	var be, aO, dm, H, hC, hD, hE, dn, do, dp, hF, hG, dq, hH, hI, hJ int32
	var x, hK, dr, ds, hL, hM, hN, hO, dt, aP, du, dv, dw, hP, hQ, dx int32
	var hR, hS, hT, ad, dy, dz, dA, hU, dB, hV, hW, dC, hX, hY, hZ, I int32
	var h0, dD, dE, dF, dG, dH, dI, h1, h2, h3, dJ, h4, h5, dK, h6, h7 int32
	var h8, p, h9, dL, bf, ia, ib, ic, id, ax, bg, dM, dN, ie, dO, ig int32
	var ih, ii, ij, ik, dP, il, dQ, im, ay, in, dR, dS, az, dT, dU, dV int32
	var io, ip, iq, ir, dW, is, bh, it, aA, dX, dY, iu, iv, iw, ix, iy int32
	var dZ, d0, iz, iA, d1, iB, iC, iD, ae, d2, d3, iE, d4, iF, iG, iH int32
	var J, iI, bi, d5, iJ, iK, d6, d7, iL, bj, d8, iM, iN, iO, d9, ea int32
	var iP, iQ, iR, eb, ec, ed, iS, iT, iU, z, iV, ee, iW, ef, iX, iY int32
	var E, aQ, eg, iZ, i0, bk, bl, eh, ei, ej, ek, af, aB, el, em, en int32
	var eo, ep, eq, er, es, i1, i2, et, i3, eu, i4, o, ev, i5, i6, ew int32
	var i7, i8, i9, ag, ex, ey, ja, jb, jc, aC, jd, je, aD, ez, eA, eB int32
	var eC, eD, eE, eF, eG, jf, jg, eH, jh, ji, jj, U, jk, jl, jm, eI int32
	var eJ, eK, jn, jo, eL, jp, jq, jr, V, js, jt, ju, eM, eN, eO, jv int32
	var jw, eP, jx, jy, jz, W, jA, jB, jC, eQ, eR, X, eS, jD, jE, eT int32
	var jF, jG, jH, ah, eU, eV, jI, eW, jJ, jK, jL, eX, s, t, u, eY int32
	var eZ, jM, e0, e1, e2, aE, aF, e3, e4, K, L, N, O, P, Q, R int32
	var aR, aS, aT, e5, e6, bm, g, h, i, j, k, l, e7, ai, aj, ak int32
	var aG, al, am, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aU, fi, fj int32
	var aV, fk, fl, aH int32
	var jN int64
	var jO float64
	_, _, _ = fv, fA, fD
	fm = m.G0
	n = fm - 80
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = 0
	bn = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = fn
	jN = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = jN
	if l3 == 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto n
	}
	if aW == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 40141
	fA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	bC = Y + 6331
aE:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bC
	if l2 < 1 {
		goto aF
	}
	bD = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bD
	if l2 < 1 {
		goto aH
	}
	bE = Y + 30434
aI:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bE
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, Y+123345, n)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if aL == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	bH = m.G1
	Fn388(m, bH+40130, 6261, bH+2422)
	a = m.M
	aH = 0
h:
	m.G0 = n + 80
	return aH
p:
	if ai == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if am == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	fg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fg {
		goto K
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aU == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if aV == 0 {
		aH = aj
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fk {
		aH = aj
		goto h
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fl
	if fl != 0 {
		aH = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aH = aj
	goto h
a:
	e7 = m.G1
	Fn388(m, e7+40130, l, e7+2422)
	a = m.M
	ai = g
	aj = 0
	ak = h
	aG = i
	al = j
	am = k
	goto p
L:
	bm = 0
	g = bm
	h = bm
	i = f
	j = e6
	k = bm
	l = 6280
	goto a
v:
	e6 = 0
	goto L
w:
	fH = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[29])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if bL == 0 {
		goto aJ
	}
	fJ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, y, bK)
	a = m.M
	A = fJ
aK:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if A == 0 {
		goto aL
	}
	if 1073741823 < aM {
		goto M
	}
	bM = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fM = m.G43
	if fL == fM {
		goto aM
	}
	bR = n + 60
	Z = 0
	ap = A
	bS = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = Z
	d = Fn399(m, ap, bR, bS)
	a = m.M
	if Z == 0 {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto x
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	bV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	a6 = 0
	if d == a6 {
		e6 = a6
		goto L
	}
	fN = m.G5
	if d != fN {
		goto aO
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[30])))
	fQ = m.G5
	a7 = 6282
	aq = m.Env.PyNumber_Add(m, fP, an)
	a = m.M
	if aq == 0 {
		aR = fQ
		aS = a6
		aT = a7
		goto i
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = bX
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = aq
	fR = m.G25
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	ar = Fn399(m, fS, n+60, -2147483647)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	fT = m.G5
	if ar == 0 {
		aR = fT
		aS = bX
		aT = a7
		goto i
	}
	a8 = 0
	Fn401(m, ar, a8, a8)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	fU = m.G5
	if 1073741823 < b0 {
		aR = fU
		aS = a8
		aT = a7
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b1
	b2 = m.G5
	S = 0
	b3 = 6282
	if b1 == S {
		K = b2
		L = ar
		N = S
		O = f
		P = S
		Q = S
		R = b3
		goto c
	}
	g = b2
	h = S
	i = f
	j = S
	k = S
	l = b3
	goto a
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aQ
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, bI, fF)
	a = m.M
	if fG == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bJ = Fn410(m, a3)
	a = m.M
	if bJ == 0 {
		goto v
	}
	y = bJ
	goto w
j:
	an = *(*int32)(unsafe.Add(a, uint32(n)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
aR:
	bA = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[28])))
	fz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a3, fz)
	a = m.M
	if ao == 0 {
		goto aP
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		y = ao
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
	y = ao
	goto w
H:
	switch l2 + -1 {
	case 0:
		a1 = 0
		goto P
	case 1:
		goto aS
	default:
		goto aC
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aJ == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto g
I:
	aZ = 0
	fo = m.G1
	fp = Fn524(m, l3, l1+l2<<2, n+56, aZ, n+72, l2, aW, fo+40141, aZ)
	a = m.M
	if fp < aZ {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if bq != 0 {
		a0 = bq
		goto aT
	}
	fq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < br {
		goto aU
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = br + 1
aU:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = bs
	a0 = bs
aT:
	if l2 != 0 {
		f = a0
		goto j
	}
	fs = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if fs != 0 {
		f = a0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aI + 40141
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aI + 7301
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aI + 123923
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aI+123345, n+32)
	a = m.M
	goto n
J:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bp {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bp + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = aY
	goto I
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bo {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bo + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aX
	goto J
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bw + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = a2
	if a1 != 0 {
		f = a1
		goto j
	}
	fw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < bx {
		goto aY
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = bx + 1
aY:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = by
	f = by
	goto j
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bv + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aK
	a1 = aK
	goto P
aD:
	bC = Y + 7301
	goto aE
aF:
	bD = 1
	goto aG
aH:
	bE = Y + 123923
	goto aI
aJ:
	fK = m.Env.PyObject_GetAttr(m, y, bK)
	a = m.M
	A = fK
	goto aK
i:
	e5 = 0
	g = aR
	h = e5
	i = f
	j = aS
	k = e5
	l = aT
	goto a
c:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	g = K
	h = N
	i = O
	j = P
	k = Q
	l = R
	goto a
y:
	e3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e3 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = aF
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e4
	if e4 != 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = aF
		goto a
	}
	K = d
	L = aE
	N = b
	O = f
	P = c
	Q = e
	R = aF
	goto c
a0:
	jM = m.G5
	if aQ <= 1073741823 {
		goto a1
	}
	g = d
	h = b
	i = jM
	j = c
	k = e
	l = 6326
	goto a
b:
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eY {
		g = d
		h = b
		i = t
		j = c
		k = e
		l = u
		goto a
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eZ
	if eZ == 0 {
		K = d
		L = s
		N = b
		O = t
		P = c
		Q = e
		R = u
		goto c
	}
	g = d
	h = b
	i = t
	j = c
	k = e
	l = u
	goto a
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if cq == 0 {
		goto a2
	}
	gs = m.G5
	if e == gs {
		goto a3
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[31])))
	as = m.Env.PyNumber_Add(m, gu, an)
	a = m.M
	if as != 0 {
		goto a4
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6295
	goto a
aL:
	if 1073741823 < aM {
		goto v
	}
	co = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	B = 0
	cp = 6280
	if co == B {
		K = B
		L = y
		N = B
		O = f
		P = B
		Q = B
		R = cp
		goto c
	}
	g = B
	h = B
	i = f
	j = B
	k = B
	l = cp
	goto a
aM:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bN + 1
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
a6:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	bR = n + 56
	Z = a5
	ap = a4
	bS = 2
	goto aN
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a7:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = b5
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = d
	b = m.Env.PyObject_VectorcallMethod(m, fW, n+56, int32(-2147483647), b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	if b == 0 {
		aR = d
		aS = 0
		aT = 6285
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fX = m.G9
	fY = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[33])))
	if b8 == fX {
		goto a8
	}
	fZ = m.G28
	if b8 != fZ {
		goto a9
	}
a8:
	f0 = Fn782(m, b, b9)
	a = m.M
	e = f0
ba:
	if e != 0 {
		goto bb
	}
	ca = 0
	g = d
	h = b
	i = f
	j = ca
	k = ca
	l = 6289
	goto a
a9:
	f1 = m.Env.PyObject_GetItem(m, b, b9)
	a = m.M
	e = f1
	goto ba
bb:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f2 = m.G9
	f3 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[34])))
	if cb == f2 {
		goto bc
	}
	f4 = m.G28
	if cb != f4 {
		goto bd
	}
bc:
	f5 = Fn782(m, b, cc)
	a = m.M
	c = f5
be:
	if c != 0 {
		goto bf
	}
	g = d
	h = b
	i = f
	j = 0
	k = e
	l = 6290
	goto a
bd:
	f6 = m.Env.PyObject_GetItem(m, b, cc)
	a = m.M
	c = f6
	goto be
bf:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f7 = m.G9
	f8 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[35])))
	if cd == f7 {
		goto bg
	}
	f9 = m.G28
	if cd != f9 {
		goto bh
	}
bg:
	ga = Fn782(m, b, ce)
	a = m.M
	aa = ga
bi:
	if aa != 0 {
		goto bj
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6291
	goto a
bh:
	gb = m.Env.PyObject_GetItem(m, b, ce)
	a = m.M
	aa = gb
	goto bi
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	gc = m.G5
	gd = m.G31
	ge = m.G30
	if aa == gc {
		goto bk
	}
	F = gd
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ch + 1
bm:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[35])))
	gh = m.Env.PyObject_SetItem(m, b, gg, F)
	a = m.M
	if 0 <= gh {
		goto bn
	}
	s = F
	t = f
	u = 6291
	goto b
bk:
	F = ge
	goto bl
bn:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gi = m.G9
	gj = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[35])))
	if ck == gi {
		goto bo
	}
	gk = m.G28
	if ck != gk {
		goto bp
	}
bo:
	gl = Fn782(m, b, cl)
	a = m.M
	v = gl
bq:
	if v != 0 {
		goto br
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6292
	goto a
bp:
	gm = m.Env.PyObject_GetItem(m, b, cl)
	a = m.M
	v = gm
	goto bq
br:
	gn = m.G31
	if v == gn {
		goto W
	}
	gp = m.G30
	if v == gp {
		goto W
	}
	gq = m.G5
	if v != gq {
		goto bs
	}
W:
	gr = m.G31
	cq = base.B2i32(v == gr)
	goto Q
bs:
	cm = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cm {
		cq = cm
		goto Q
	}
	cn = 6292
	if v != 0 {
		s = v
		t = f
		u = cn
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cn
	goto a
d:
	if aw == 0 {
		goto bt
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		C = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
	C = e
z:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[33])))
	gM = m.Env.PyObject_SetItem(m, b, gL, C)
	a = m.M
	if 0 <= gM {
		goto bu
	}
	cM = 6299
	if C != 0 {
		s = C
		t = f
		u = cM
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cM
	goto a
a2:
	cI = m.G31
	a9 = base.B2i32(e == cI)
	if e == cI {
		aw = a9
		goto d
	}
	gF = m.G30
	if e == gF {
		aw = a9
		goto d
	}
	gG = m.G5
	if e == gG {
		aw = a9
		goto d
	}
	cJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cJ {
		aw = cJ
		goto d
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6299
	goto a
a3:
	gx = m.G5
	if c == gx {
		aw = 0
		goto d
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[36])))
	gA = m.G5
	au = m.Env.PyNumber_Add(m, gz, an)
	a = m.M
	if au != 0 {
		goto bv
	}
	g = d
	h = b
	i = f
	j = c
	k = gA
	l = 6298
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = as
	gv = m.G25
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	at = Fn399(m, gw, n+60, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	cv = 6294
	if at == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = cv
		goto a
	}
	cw = 0
	Fn401(m, at, cw, cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cx {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = cv
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cy
	cz = 6294
	if cy == 0 {
		K = d
		L = at
		N = b
		O = f
		P = c
		Q = e
		R = cz
		goto c
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cz
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = au
	gB = m.G25
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	av = Fn399(m, gC, n+60, -2147483647)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	gD = m.G5
	cC = 6297
	if av == 0 {
		g = d
		h = b
		i = f
		j = c
		k = gD
		l = cC
		goto a
	}
	cD = 0
	Fn401(m, av, cD, cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(av)))
	gE = m.G5
	if 1073741823 < cE {
		g = d
		h = b
		i = f
		j = c
		k = gE
		l = cC
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cF
	cG = m.G5
	cH = 6297
	if cF == 0 {
		K = d
		L = av
		N = b
		O = f
		P = c
		Q = cG
		R = cH
		goto c
	}
	g = d
	h = b
	i = f
	j = c
	k = cG
	l = cH
	goto a
bt:
	gH = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[37])))
	cL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cL {
		C = ba
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cL + 1
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[37])))
	C = gJ
	goto z
bu:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	gN = m.G31
	if c == gN {
		goto aa
	}
	gO = m.G30
	if c == gO {
		goto aa
	}
	gP = m.G5
	if c != gP {
		goto bw
	}
aa:
	gQ = m.G31
	cQ = base.B2i32(c == gQ)
bx:
	if cQ == 0 {
		goto by
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		D = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
	D = c
A:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[34])))
	gW = m.Env.PyObject_SetItem(m, b, gV, D)
	a = m.M
	if 0 <= gW {
		goto bz
	}
	cT = 6303
	if D != 0 {
		s = D
		t = f
		u = cT
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cT
	goto a
bw:
	cP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= cP {
		cQ = cP
		goto bx
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6303
	goto a
by:
	gR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[38])))
	cS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cS {
		D = bb
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cS + 1
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[38])))
	D = gT
	goto A
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gX = m.G9
	gY = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[39])))
	if cW == gX {
		goto bA
	}
	gZ = m.G28
	if cW != gZ {
		goto bB
	}
bA:
	g0 = Fn782(m, b, cX)
	a = m.M
	ab = g0
bC:
	if ab != 0 {
		goto bD
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6306
	goto a
bB:
	g1 = m.Env.PyObject_GetItem(m, b, cX)
	a = m.M
	ab = g1
	goto bC
bD:
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	g2 = m.G5
	if ab != g2 {
		goto bE
	}
	c0 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[39])))
	g4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[40])))
	g5 = m.Env.PyObject_SetItem(m, b, g3, g4)
	a = m.M
	if !(0 <= g5) {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6307
		goto a
	}
bE:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g6 = m.G9
	g7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[41])))
	if c1 == g6 {
		goto bF
	}
	g8 = m.G28
	if c1 != g8 {
		goto bG
	}
bF:
	g9 = Fn782(m, b, c2)
	a = m.M
	q = g9
bH:
	if q != 0 {
		goto bI
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6310
	goto a
bG:
	ha = m.Env.PyObject_GetItem(m, b, c2)
	a = m.M
	q = ha
	goto bH
bI:
	hb = m.G31
	if q == hb {
		goto ad
	}
	hc = m.G30
	if q == hc {
		goto ad
	}
	hd = m.G5
	if q != hd {
		goto bJ
	}
ad:
	he = m.G31
	c4 = base.B2i32(q == he)
bK:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if c4 != 0 {
		goto bL
	}
	if 1073741823 < T {
		goto ae
	}
	c5 = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	hf = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[8])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c6 {
		r = bc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c6 + 1
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[8])))
	r = hh
e:
	hi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hj = m.G36
	if hi != hj {
		goto bM
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c7 <= 1073741823 {
		goto bN
	}
	G = r
B:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[41])))
	hn = m.Env.PyObject_SetItem(m, b, hm, G)
	a = m.M
	if 0 <= hn {
		goto bO
	}
	aE = G
	aF = 6310
	goto y
bJ:
	c3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= c3 {
		c4 = c3
		goto bK
	}
	aE = q
	aF = 6310
	goto y
bL:
	if 1073741823 < T {
		r = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	if T == 1073741823 {
		r = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = q
	goto e
af:
	if 1073741823 < bd {
		G = aN
		goto B
	}
	da = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		G = aN
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = aN
	goto B
bM:
	c9 = m.Env.PyNumber_Long(m, r)
	a = m.M
	if c9 != 0 {
		goto bP
	}
	s = r
	t = f
	u = 6310
	goto b
bN:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	bd = c8
	aN = r
	goto af
bP:
	hk = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = hk
	aN = c9
	goto af
bO:
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G9
	hp = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[42])))
	if dd == ho {
		goto bQ
	}
	hq = m.G28
	if dd != hq {
		goto bR
	}
bQ:
	hr = Fn782(m, b, de)
	a = m.M
	ac = hr
bS:
	if ac != 0 {
		goto bT
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6311
	goto a
bR:
	hs = m.Env.PyObject_GetItem(m, b, de)
	a = m.M
	ac = hs
	goto bS
bT:
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	ht = m.G5
	if ac == ht {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hu = m.G9
	hv = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[42])))
	if dh == hu {
		goto bU
	}
	hw = m.G28
	if dh != hw {
		goto bV
	}
bU:
	hx = Fn782(m, b, di)
	a = m.M
	w = hx
bW:
	if w != 0 {
		goto bX
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6312
	goto a
k:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hF = m.G9
	hG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[42])))
	if dp == hF {
		goto bY
	}
	hH = m.G28
	if dp != hH {
		goto bZ
	}
bY:
	hI = Fn782(m, b, dq)
	a = m.M
	x = hI
b0:
	if x != 0 {
		goto b1
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6316
	goto a
bV:
	hy = m.Env.PyObject_GetItem(m, b, di)
	a = m.M
	w = hy
	goto bW
bX:
	hz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hA = m.G36
	if hz != hA {
		goto b2
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if dj <= 1073741823 {
		goto b3
	}
	H = w
C:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[42])))
	hE = m.Env.PyObject_SetItem(m, b, hD, H)
	a = m.M
	if 0 <= hE {
		goto b4
	}
	s = H
	t = f
	u = 6312
	goto b
ai:
	if 1073741823 < be {
		H = aO
		goto C
	}
	dm = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		H = aO
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	H = aO
	goto C
b2:
	dl = m.Env.PyNumber_Long(m, w)
	a = m.M
	if dl != 0 {
		goto b5
	}
	aE = w
	aF = 6312
	goto y
b3:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	be = dk
	aO = w
	goto ai
b5:
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	be = hB
	aO = dl
	goto ai
b4:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto k
bZ:
	hJ = m.Env.PyObject_GetItem(m, b, dq)
	a = m.M
	x = hJ
	goto b0
b1:
	hK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[10])))
	if x != dr {
		goto b6
	}
	aP = 1
D:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if aP == 0 {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hP = m.G9
	hQ = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[43])))
	if dw == hP {
		goto b7
	}
	hR = m.G28
	if dw != hR {
		goto b8
	}
b7:
	hS = Fn782(m, b, dx)
	a = m.M
	ad = hS
b9:
	dy = 6317
	if ad == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = dy
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		goto ak
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	hU = m.G5
	if ad == hU {
		goto ca
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hV = m.G9
	hW = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[43])))
	if dB == hV {
		goto cb
	}
	hX = m.G28
	if dB != hX {
		goto cc
	}
cb:
	hY = Fn782(m, b, dC)
	a = m.M
	I = hY
cd:
	if I == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = dy
		goto a
	}
	h0 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[44])))
	if I != dD {
		goto ce
	}
	dF = 0
cf:
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto al
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	if dF != 0 {
		goto E
	}
ca:
	dI = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[42])))
	h2 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[12])))
	h3 = m.Env.PyObject_SetItem(m, b, h1, h2)
	a = m.M
	if 0 <= h3 {
		goto E
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6318
	goto a
b6:
	ds = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hL = m.G36
	if ds == hL {
		hM = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aP = hM & 1
		goto D
	}
	hN = m.G35
	if ds == hN {
		jO = *(*float64)(unsafe.Add(a, uint32(x)+8))
		aP = base.F64_eq(jO, float64(0))
		goto D
	}
	hO = m.Env.PyObject_RichCompare(m, x, dr, int32(2))
	a = m.M
	dt = Fn423(m, hO)
	a = m.M
	if 0 <= dt {
		aP = dt
		goto D
	}
	s = x
	t = f
	u = 6316
	goto b
f:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto am
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if az == 0 {
		goto cg
	}
	dV = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[43])))
	ip = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[45])))
	iq = m.Env.PyObject_SetItem(m, b, io, ip)
	a = m.M
	if 0 <= iq {
		goto ch
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6324
	goto a
an:
	az = 1
	goto f
ci:
	s = I
	t = f
	u = 6317
	goto b
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h4 = m.G9
	h5 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[43])))
	if dJ == h4 {
		goto cj
	}
	h6 = m.G28
	if dJ != h6 {
		goto ck
	}
cj:
	h7 = Fn782(m, b, dK)
	a = m.M
	p = h7
cl:
	if p != 0 {
		goto cm
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6322
	goto a
b8:
	hT = m.Env.PyObject_GetItem(m, b, dx)
	a = m.M
	ad = hT
	goto b9
cc:
	hZ = m.Env.PyObject_GetItem(m, b, dC)
	a = m.M
	I = hZ
	goto cd
ce:
	dE = m.Env.PyUnicode_Contains(m, dD, I)
	a = m.M
	if dE < 0 {
		goto ci
	}
	dF = base.B2i32(dE != 1)
	goto cf
ck:
	h8 = m.Env.PyObject_GetItem(m, b, dK)
	a = m.M
	p = h8
	goto cl
cm:
	h9 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[46])))
	if p == dL {
		goto an
	}
	bf = 0
	ia = m.G5
	if p == ia {
		az = bf
		goto f
	}
	ib = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ic = m.G17
	if ib != ic {
		goto cn
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if id != 1 {
		az = bf
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bg = ax & 32
	dM = int32(uint32(ax)>>2) & 7
	if dM == 1 {
		goto co
	}
	if dM != 2 {
		goto cp
	}
	if bg == 0 {
		goto cq
	}
	if ax&64 != 0 {
		goto cr
	}
	dN = 28
cs:
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(p+dN))))
	ay = ie
l:
	if ay == 110 {
		goto an
	}
	az = bf
	goto f
cn:
	in = m.Env.PyObject_RichCompare(m, p, dL, int32(2))
	a = m.M
	dR = Fn423(m, in)
	a = m.M
	if 0 <= dR {
		az = dR
		goto f
	}
	dS = 6322
	if p != 0 {
		s = p
		t = f
		u = dS
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = dS
	goto a
cp:
	if bg == 0 {
		goto ct
	}
	if ax&64 != 0 {
		goto cu
	}
	dP = 28
cv:
	dQ = p + dP
cw:
	im = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ay = im
	goto l
cq:
	ij = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(ij))))
	ay = ik
	goto l
co:
	if bg == 0 {
		goto cx
	}
	if ax&64 != 0 {
		goto cy
	}
	dO = 28
cz:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(p+dO))))
	ay = ig
	goto l
cr:
	dN = 20
	goto cs
cx:
	ih = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	ay = ii
	goto l
cy:
	dO = 20
	goto cz
ct:
	il = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dQ = il
	goto cw
cu:
	dP = 20
	goto cv
m:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G9
	jE = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[47])))
	if eS == jD {
		goto cA
	}
	jF = m.G28
	if eS != jF {
		goto cB
	}
cA:
	jG = Fn782(m, b, eT)
	a = m.M
	ah = jG
cC:
	if ah != 0 {
		goto cD
	}
	g = d
	h = b
	i = X
	j = c
	k = e
	l = 6339
	goto a
ao:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G9
	i6 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[48])))
	if ev == i5 {
		goto cE
	}
	i7 = m.G28
	if ev != i7 {
		goto cF
	}
cE:
	i8 = Fn782(m, b, ew)
	a = m.M
	ag = i8
cG:
	if ag != 0 {
		goto cH
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6327
	goto a
F:
	iV = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[49])))
	iW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if ef == 0 {
		goto cI
	}
	iX = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, z, ee)
	a = m.M
	E = iX
cJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if E == 0 {
		goto a0
	}
	if 1073741823 < aQ {
		goto ap
	}
	eg = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eg
	if eg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	iZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i0 = m.G43
	if iZ == i0 {
		goto cK
	}
	af = 0
	aB = E
	el = n + 60
	em = -2147483648
cL:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = en
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = af
	eo = Fn399(m, aB, el, em)
	a = m.M
	if af == en {
		goto G
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ep {
		goto G
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto aq
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = es
	if es != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	i1 = m.G5
	if eo != 0 {
		goto cM
	}
	g = d
	h = b
	i = i1
	j = c
	k = e
	l = 6326
	goto a
cg:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iz = m.G9
	iA = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[48])))
	if d0 == iz {
		goto cN
	}
	iB = m.G28
	if d0 != iB {
		goto cO
	}
cN:
	iC = Fn782(m, b, d1)
	a = m.M
	ae = iC
cP:
	if ae != 0 {
		goto cQ
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6334
	goto a
ch:
	ir = m.G5
	if f != ir {
		o = f
		goto ao
	}
	dW = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[50])))
	it = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, is, bh, it)
	a = m.M
	if aA == 0 {
		goto cR
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		z = aA
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX + 1
	z = aA
	goto F
cR:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ar
	}
	iu = m.G11
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.G5
	ix = m.Env.PyErr_GivenExceptionMatches(m, dY, iv)
	a = m.M
	if ix != 0 {
		goto cS
	}
	g = d
	h = b
	i = iw
	j = c
	k = e
	l = 6326
	goto a
ar:
	iy = m.G5
	dZ = Fn410(m, bh)
	a = m.M
	if dZ != 0 {
		z = dZ
		goto F
	}
	g = d
	h = b
	i = iy
	j = c
	k = e
	l = 6326
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
cO:
	iD = m.Env.PyObject_GetItem(m, b, d1)
	a = m.M
	ae = iD
	goto cP
cQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
as:
	iE = m.G5
	if ae != iE {
		goto cT
	}
	d4 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[48])))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[25])))
	iH = m.Env.PyObject_SetItem(m, b, iF, iG)
	a = m.M
	if !(0 <= iH) {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6335
		goto a
	}
cT:
	J = m.Env.PyList_New(m, int32(2))
	a = m.M
	if J == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6336
		goto a
	}
	iI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[51])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d5 {
		d6 = bi
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d5 + 1
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[51])))
	d6 = iK
cU:
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6
	iL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[10])))
	d8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d8 {
		d9 = bj
		ea = d7
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = d8 + 1
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[10])))
	iO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d9 = iN
	ea = iO
cV:
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = d9
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[52])))
	iR = m.Env.PyObject_SetItem(m, b, iQ, J)
	a = m.M
	if !(0 <= iR) {
		s = J
		t = f
		u = 6336
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto at
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ec
	if ec != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
at:
	ed = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[53])))
	iT = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[54])))
	iU = m.Env.PyObject_SetItem(m, b, iS, iT)
	a = m.M
	if 0 <= iU {
		X = f
		goto m
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6337
	goto a
cI:
	iY = m.Env.PyObject_GetAttr(m, z, ee)
	a = m.M
	E = iY
	goto cJ
cK:
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eh {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eh + 1
cW:
	ei = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ei {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ei + 1
cX:
	ej = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	af = bl
	aB = bk
	el = n + 56
	em = 1
	goto cL
cM:
	i2 = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < et {
		goto av
	}
	i3 = m.G5
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = eu
	if eu != 0 {
		goto av
	}
	i4 = m.G5
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
av:
	o = eo
	goto ao
cF:
	i9 = m.Env.PyObject_GetItem(m, b, ew)
	a = m.M
	ag = i9
	goto cG
cH:
	ex = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ex {
		goto aw
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ey
	if ey != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	ja = m.G5
	if ag == ja {
		goto cY
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[55])))
	aC = m.Env.PyNumber_Add(m, jc, an)
	a = m.M
	if aC != 0 {
		goto cZ
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6329
	goto a
cY:
	eG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jf = m.G9
	jg = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[48])))
	if eG == jf {
		goto c0
	}
	jh = m.G28
	if eG != jh {
		goto c1
	}
c0:
	ji = Fn782(m, o, eH)
	a = m.M
	U = ji
c2:
	if U != 0 {
		goto c3
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6330
	goto a
cZ:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = aC
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	aD = Fn399(m, je, n+60, -2147483647)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ez {
		goto ax
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eA
	if eA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	eB = 6328
	if aD == 0 {
		g = d
		h = b
		i = o
		j = c
		k = e
		l = eB
		goto a
	}
	eC = 0
	Fn401(m, aD, eC, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		g = d
		h = b
		i = o
		j = c
		k = e
		l = eB
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eE
	eF = 6328
	if eE == 0 {
		K = d
		L = aD
		N = b
		O = o
		P = c
		Q = e
		R = eF
		goto c
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = eF
	goto a
c1:
	jj = m.Env.PyObject_GetItem(m, o, eH)
	a = m.M
	U = jj
	goto c2
c3:
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[48])))
	jm = m.Env.PyObject_SetItem(m, b, jl, U)
	a = m.M
	if !(0 <= jm) {
		s = U
		t = o
		u = 6330
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ay:
	eK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jn = m.G9
	jo = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[52])))
	if eK == jn {
		goto c4
	}
	jp = m.G28
	if eK != jp {
		goto c5
	}
c4:
	jq = Fn782(m, o, eL)
	a = m.M
	V = jq
c6:
	if V != 0 {
		goto c7
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6331
	goto a
c5:
	jr = m.Env.PyObject_GetItem(m, o, eL)
	a = m.M
	V = jr
	goto c6
c7:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[52])))
	ju = m.Env.PyObject_SetItem(m, b, jt, V)
	a = m.M
	if !(0 <= ju) {
		s = V
		t = o
		u = 6331
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eM {
		goto az
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eN
	if eN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
az:
	eO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jv = m.G9
	jw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[53])))
	if eO == jv {
		goto c8
	}
	jx = m.G28
	if eO != jx {
		goto c9
	}
c8:
	jy = Fn782(m, o, eP)
	a = m.M
	W = jy
da:
	if W != 0 {
		goto db
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6332
	goto a
c9:
	jz = m.Env.PyObject_GetItem(m, o, eP)
	a = m.M
	W = jz
	goto da
db:
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[53])))
	jC = m.Env.PyObject_SetItem(m, b, jB, W)
	a = m.M
	if !(0 <= jC) {
		s = W
		t = o
		u = 6332
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eQ {
		X = o
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eR
	if eR != 0 {
		X = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = o
	goto m
cB:
	jH = m.Env.PyObject_GetItem(m, b, eT)
	a = m.M
	ah = jH
	goto cC
cD:
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eU {
		goto aA
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eV
	if eV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aA:
	jI = m.G5
	if ah != jI {
		goto dc
	}
	eW = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[47])))
	jK = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[25])))
	jL = m.Env.PyObject_SetItem(m, b, jJ, jK)
	a = m.M
	if !(0 <= jL) {
		g = d
		h = b
		i = X
		j = c
		k = e
		l = 6340
		goto a
	}
dc:
	eX = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(eX <= 1073741823) {
		ai = d
		aj = b
		ak = b
		aG = X
		al = c
		am = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eX + 1
	ai = d
	aj = b
	ak = b
	aG = X
	al = c
	am = e
	goto p
a1:
	e0 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e0
	e1 = m.G5
	e2 = 6326
	if e0 != 0 {
		g = d
		h = b
		i = e1
		j = c
		k = e
		l = e2
		goto a
	}
	K = d
	L = z
	N = b
	O = e1
	P = c
	Q = e
	R = e2
	goto c
}
func Fn4887(m *base.Module, l0 int32) int32 {
	a := m.M
	var f1, b, f2, bU, f3, f4, f5, bV, bW, a3, bh, bX, bY, bZ, b0, b1 int32
	var b2, bi, f6, f7, f8, f9, bj, b3, bk, b4, ga, b5, bl, gb, b6, gc int32
	var b7, b8, b9, ca, cb, cc, cd, bm, o, aD, ce, cf, bn, gd, ge, ao int32
	var a4, W, gf, gg, cg, ch, gh, ci, cj, bo, aE, gi, gj, bp, a5, bq int32
	var br, a6, a7, bs, a8, bt, bu, gk, ck, cl, a9, gl, ba, cm, cn, gm int32
	var co, cp, gn, ap, cq, gp, cr, gq, cs, gr, ct, gs, cu, gt, cv, cw int32
	var cx, bv, bw, bx, gu, gv, gw, cy, gx, cz, gy, cA, gz, gA, cB, aF int32
	var cC, cD, cE, cF, gB, gC, cG, gD, gE, gF, gG, by, gH, gI, gJ, gK int32
	var bz, gL, gM, cH, gN, gO, gP, gQ, gR, gS, O, gT, gU, gV, bb, aq int32
	var cI, cJ, gW, gX, gY, cK, cL, cM, bA, gZ, D, cN, cO, bc, cP, ar int32
	var cQ, g0, g1, g2, cR, cS, as, cT, g3, g4, g5, cU, cV, cW, cX, aG int32
	var g6, g7, g8, g9, bB, ha, j, bd, cY, cZ, c0, P, c1, at, c2, hb int32
	var hc, hd, c3, c4, au, c5, he, hf, hg, c6, c7, av, c8, hh, hi, hj int32
	var c9, da, aw, db, hk, hl, hm, dc, dd, de, df, bC, hn, ho, dg, hp int32
	var X, dh, hq, di, ax, dj, hr, hs, ht, dk, dl, dm, dn, hu, hv, Q int32
	var hw, do, hx, dp, hy, hz, Y, dq, dr, bD, hA, hB, hC, ds, dt, du int32
	var dv, hD, bE, hE, Z, hF, dw, ay, dx, hG, hH, hI, dy, dz, dA, dB int32
	var dC, hJ, hK, aH, hL, hM, az, dD, dE, dF, dG, hN, hO, hP, dH, dI int32
	var dJ, hQ, hR, aI, hS, hT, aA, dK, dL, dM, dN, hU, hV, hW, dO, dP int32
	var dQ, hX, hY, aJ, hZ, h0, aB, dR, dS, dT, dU, h1, h2, h3, dV, dW int32
	var F, dX, dY, dZ, h4, h5, h6, d0, aK, h7, h8, h9, ia, R, d1, ib int32
	var aL, d2, d3, ic, id, ie, d4, d5, bF, ig, ih, ii, k, d6, z, G int32
	var d7, d8, ij, ik, il, aM, im, in, io, ip, H, iq, ir, aN, aa, d9 int32
	var ea, is, it, iu, eb, iv, iw, ec, ed, ee, ef, ix, iy, S, iz, eg int32
	var eh, ei, ej, iA, iB, iC, ek, el, em, en, bG, iD, iE, iF, c, be int32
	var I, eo, ep, iG, iH, iI, eq, aO, iJ, iK, iL, iM, ab, iN, aP, er int32
	var iO, iP, ac, es, et, iQ, iR, iS, eu, iT, iU, ev, ew, ex, ey, iV int32
	var iW, J, bf, C, K, L, N, ez, eA, eB, iX, iY, iZ, eC, eD, i0 int32
	var i1, i2, bH, aQ, i3, i4, i5, i6, ad, i7, aR, ae, eE, eF, eG, eH int32
	var i8, i9, ja, eI, jb, jc, eJ, eK, eL, eM, eN, af, jd, je, E, eO int32
	var eP, eQ, p, eR, eS, jf, jg, jh, eT, eU, ji, jj, jk, eV, eW, jl int32
	var jm, jn, eX, aS, jo, jp, jq, jr, ag, js, aT, ah, eY, eZ, e0, e1 int32
	var jt, ju, jv, e2, jw, jx, e3, e4, e5, e6, bI, e7, jy, jz, A, l int32
	var e8, aU, e9, jA, jB, jC, fa, fb, jD, jE, jF, fc, fd, jG, jH, jI int32
	var aV, jJ, jK, jL, jM, B, jN, jO, jP, fe, ff, jQ, jR, fg, jS, jT int32
	var aW, ai, fh, fi, fj, fk, jU, jV, jW, fl, jX, jY, fm, fn, fo, fp int32
	var fq, jZ, j0, aj, j1, fr, fs, j2, j3, j4, ft, fu, fv, fw, aC, fx int32
	var fy, j5, j6, j7, fz, fA, fB, T, U, V, fC, aX, aY, aZ, a0, a1 int32
	var f, g, h, i, fD, fE, a2, q, r, s, n, t, fF, fG, bJ, bK int32
	var bL, bM, bN, u, v, w, x, y, fH, fI, ak, al, am, an, fJ, fK int32
	var fL, fM, fN, fO, fP, bO, bP, fQ, fR, j8, j9, ka, bQ, bR, fS, fT int32
	var fU, fV, d, e, kb, fW, kc, kd, bS, fX, bg, ke, fY, fZ, kf, kg int32
	var kh, ki, kj, kk, f0, bT int32
	var kl int64
	_, _, _, _, _, _, _, _, _, _ = ga, ib, iq, ir, iz, iN, i7, js, jN, j1
	f1 = m.G0
	b = f1 - 256
	m.G0 = b
	f2 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[56])))
	if bU == 0 {
		goto au
	}
	if bU != l0 {
		goto av
	}
	bT = 0
v:
	m.G0 = b + 256
	return bT
au:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV + 1
aw:
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[56]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[57]))) = a3
	bh = 0
	if a3 != 0 {
		goto ax
	}
	d = bh
	e = 1
a:
	kb = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[56])))
	if fW == 0 {
		goto ay
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[57])))
	if d^1|base.B2i32(kd == 0) != 0 {
		bg = fW
		goto az
	}
	bS = m.G1
	Fn4905(m, bS+30436, e, bS+2080)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[56])))
	if fX == 0 {
		goto f
	}
	bg = fX
az:
	ke = m.G1
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[56]))) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fY {
		goto f
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fZ
	if fZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
f:
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[56])))
	if kk != 0 {
		goto aA
	}
	f0 = -1
aB:
	bT = f0
	goto v
av:
	f3 = m.G1
	f4 = m.G6
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	m.Env.PyErr_SetString(m, f5, f3+120835)
	a = m.M
	bT = -1
	goto v
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bX + 1
aC:
	bY = m.G1
	bZ = m.Env.PyImport_AddModuleRef(m, bY+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[58]))) = bZ
	if bZ == 0 {
		d = bh
		e = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[59]))) = b1
	if b1 == 0 {
		d = bh
		e = 1
		goto a
	}
	b2 = 0
	bi = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[58])))
	f8 = m.Env.PyObject_SetAttrString(m, f6, bi+104650, f7)
	a = m.M
	if !(b2 <= f8) {
		d = b2
		e = 1
		goto a
	}
	f9 = m.G7
	bj = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bj&-65536 == 51314688 {
		goto aD
	}
	b3 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bj) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bj)>>(uint(b3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk + 30441
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk + 61061
	b4 = b + 48
	ga = m.Env.PyOS_snprintf(m, b4, int32(200), bk+91543, b+b3)
	a = m.M
	b5 = 1
	bl = 0
	gb = m.Env.PyErr_WarnEx(m, bl, b4, b5)
	a = m.M
	if gb < bl {
		d = bl
		e = b5
		goto a
	}
aD:
	b6 = 0
	gc = m.G1
	b7 = m.Env.PyTuple_New(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[60]))) = b7
	if b7 == 0 {
		d = b6
		e = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+123923, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[61]))) = ca
	if ca == 0 {
		d = b8
		e = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+123923, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[62]))) = cd
	if cd == 0 {
		d = cb
		e = 1
		goto a
	}
	bm = 0
	o = m.Env.PyBytes_FromStringAndSize(m, bm, int32(1303))
	a = m.M
	if o == bm {
		d = bm
		e = 1
		goto a
	}
	aD = o + 16
	ce = 0
	cf = ce
	bn = ce
aE:
	gd = m.G1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+349664+bn))))
	ao = cf
	a4 = ge | 65280
	W = bn + 1
aF:
	if a4&1 == 0 {
		goto aG
	}
	gf = m.G1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+349664+W))))
	*(*uint8)(unsafe.Add(a, uint32(aD+ao))) = uint8(gg)
	cg = 1
	a6 = ao + cg
	a7 = W + cg
aH:
	if 1303 <= uint32(a6) {
		goto aI
	}
	if a4&512 == 0 {
		cf = a6
		bn = a7
		goto aE
	}
	ao = a6
	a4 = int32(uint32(a4) >> 1)
	W = a7
	goto aF
aI:
	if a7 != 939 {
		goto aJ
	}
	bs = 0
	a8 = bs
	bt = bs
	bu = bs
aK:
	gk = m.G1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(gk+349344+a8))))
	cl = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aD+bt, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	if a9 == cl {
		ba = a9
		goto w
	}
	if uint32(bu) < 15 {
		ba = a9
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = gl
w:
	if ba != 0 {
		goto aL
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto x
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	d = 0
	e = 1
	goto a
aG:
	ch = W + 2
	gh = m.G1
	ci = gh + 349664 + W
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bo = cj & 255
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aM
	}
	bp = ch
	a5 = aE
	bq = bo
y:
	br = a5 + 3
	if br == 0 {
		goto aN
	}
	base.MemoryCopy(m, aD+ao, aD+(ao-(bq+a5))+-3, br)
aN:
	a6 = br + ao
	a7 = bp
	goto aH
aM:
	if !(base.I32_extend8_s(aE) < 0) {
		bp = ch
		a5 = aE & 31
		bq = aE<<2&384 + bo
		goto y
	}
	gi = m.G1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi+349664+W+2))))
	bp = W + 3
	a5 = gj
	bq = aE<<7&16256 + bo
	goto y
z:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = fU
	e = fV
	goto a
aJ:
	j8 = m.G1
	j9 = m.G6
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	m.Env.PyErr_SetString(m, ka, j8+89834)
	a = m.M
	bQ = 0
	bR = 1
	fS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fS {
		d = bQ
		e = bR
		goto a
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fT
	if fT != 0 {
		d = bQ
		e = bR
		goto a
	}
	fU = bQ
	fV = bR
	goto z
aO:
	gn = m.G1
	ap = aD + co
	cq = m.Env.PyBytes_FromStringAndSize(m, ap, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[63]))) = cq
	if cq == 0 {
		goto i
	}
	gp = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, ap+7, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[64]))) = cr
	if cr == 0 {
		goto i
	}
	gq = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, ap+72, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[65]))) = cs
	if cs == 0 {
		goto i
	}
	gr = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, ap+81, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[66]))) = ct
	if ct == 0 {
		goto i
	}
	gs = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, ap+93, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[67]))) = cu
	if cu == 0 {
		goto i
	}
	gt = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, ap+105, int32(97))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[68]))) = cv
	if cv == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bv = 140
aP:
	bw = 0
	bx = 1
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu+936340+bv)))
	gw = m.Env.PyObject_Hash(m, gv)
	a = m.M
	if gw == -1 {
		d = bw
		e = bx
		goto a
	}
	cy = bv + 4
	if cy != 480 {
		bv = cy
		goto aP
	}
	gx = m.G1
	cz = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[69]))) = cz
	if cz == 0 {
		d = bw
		e = bx
		goto a
	}
	gy = m.G1
	cA = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[70]))) = cA
	if cA == 0 {
		d = bw
		e = bx
		goto a
	}
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz != 0 {
		goto d
	}
	gA = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	cB = 1
	aF = m.Env.PyTuple_Pack(m, cB, b)
	a = m.M
	if aF == 0 {
		goto aQ
	}
	cC = m.G1
	cD = Fn4888(m, 0, cC+733152, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[71]))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cE {
		cG = cD
		goto aR
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cF
	if cF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aS:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[71])))
	cG = gC
aR:
	if cG != 0 {
		goto B
	}
aQ:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto B
	}
	d = 1
	e = cB
	goto a
aL:
	gm = m.G1
	*(*int32)(unsafe.Add(a, uint32(gm+936340+a8+140))) = ba
	co = bt + ck
	cp = bu + 1
	if cp != 79 {
		a8 = a8 + 4
		bt = co
		bu = cp
		goto aK
	}
	goto aO
i:
	bO = 0
	bP = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fQ {
		d = bO
		e = bP
		goto a
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fR
	if fR == 0 {
		fU = bO
		fV = bP
		goto z
	}
	d = bO
	e = bP
	goto a
d:
	fP = 1
	d = fP
	e = fP
	goto a
B:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		goto d
	}
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[72])))
	if gG == 0 {
		goto aT
	}
	by = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[56])))
	gI = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[73])))
	gJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[74])))
	gK = m.Env.PyObject_SetAttr(m, gH, gI, gJ)
	a = m.M
	if gK < 0 {
		goto d
	}
aT:
	bz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bz == 0 {
		goto d
	}
	gL = m.G1
	gM = m.Env.PyDict_GetItemString(m, bz, gL+30441)
	a = m.M
	if gM != 0 {
		goto aU
	}
	cH = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[56])))
	gO = m.Env.PyDict_SetItemString(m, bz, cH+30441, gN)
	a = m.M
	if gO < 0 {
		goto d
	}
aU:
	gP = Fn4889(m)
	a = m.M
	if gP < 0 {
		goto d
	}
	gQ = Fn4890(m)
	a = m.M
	if gQ < 0 {
		goto d
	}
	gR = Fn4891(m)
	a = m.M
	if gR < 0 {
		goto d
	}
	gS = Fn4892(m)
	a = m.M
	if gS < 0 {
		goto d
	}
	O = 1
	gT = Fn4893(m)
	a = m.M
	if !(0 <= gT) {
		d = O
		e = 1
		goto a
	}
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[75])))
	bb = 0
	aq = Fn4894(m, gV, bb, bb, bb, bb)
	a = m.M
	if aq == 0 {
		d = O
		e = 3
		goto a
	}
	cI = 0
	cJ = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[57])))
	gX = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[75])))
	gY = m.Env.PyDict_SetItem(m, gW, gX, aq)
	a = m.M
	if cI <= gY {
		goto aV
	}
	aZ = aq
	a0 = 3
	a1 = cI
k:
	f = aZ
	g = a0
	h = a1
	i = 0
b:
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto C
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	a2 = 0
	if i == a2 {
		bJ = g
		bK = h
		bL = a2
		bM = a2
		goto aW
	}
	q = g
	r = h
	s = a2
	n = i
	t = a2
c:
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto D
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fG
	if fG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bJ = q
	bK = r
	bL = s
	bM = t
aW:
	bN = 0
	if bK == bN {
		ak = bJ
		al = bN
		am = bL
		an = bM
		goto m
	}
	u = bJ
	v = bK
	w = bN
	x = bL
	y = bM
e:
	fH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fH {
		ak = u
		al = w
		am = x
		an = y
		goto m
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fI
	if fI != 0 {
		ak = u
		al = w
		am = x
		an = y
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ak = u
	al = w
	am = x
	an = y
m:
	if an == 0 {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fJ {
		goto n
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fK
	if fK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fL {
		goto o
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fM
	if fM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if al == 0 {
		d = O
		e = ak
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fN {
		d = O
		e = ak
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fO
	if fO != 0 {
		d = O
		e = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = O
	e = ak
	goto a
aV:
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cK {
		goto E
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL
	if cL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	cM = m.G1
	kl = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kl
	bA = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[77])))
	D = Fn4894(m, gZ, b+48, 2, bA, bA)
	a = m.M
	if D == 0 {
		d = O
		e = 4
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[78])))
	bc = 4
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[76])))
	ar = Fn4895(m, D, cP)
	a = m.M
	if ar == 0 {
		aZ = D
		a0 = bc
		a1 = bA
		goto k
	}
	cQ = 0
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[57])))
	g2 = m.Env.PyDict_SetItem(m, g1, cP, ar)
	a = m.M
	if g2 < cQ {
		f = D
		g = bc
		h = cQ
		i = ar
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	as = Fn4895(m, D, cO)
	a = m.M
	if as == 0 {
		aX = D
		aY = bc
		goto j
	}
	cT = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[57])))
	g5 = m.Env.PyDict_SetItem(m, g4, cO, as)
	a = m.M
	if g5 < cT {
		f = D
		g = bc
		h = cT
		i = as
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto G
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	aG = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g9
	bB = 0
	ha = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[83])))
	j = Fn4894(m, ha, b+48, 4, bB, bB)
	a = m.M
	if j != 0 {
		goto aX
	}
	d = O
	e = 5
	goto a
j:
	aZ = aX
	a0 = aY
	a1 = 0
	goto k
aX:
	bd = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[82])))
	cZ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[81])))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[80])))
	P = 5
	c1 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[79])))
	at = Fn4895(m, j, c1)
	a = m.M
	if at == 0 {
		aZ = j
		a0 = P
		a1 = bB
		goto k
	}
	c2 = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[57])))
	hd = m.Env.PyDict_SetItem(m, hc, c1, at)
	a = m.M
	if hd < c2 {
		f = j
		g = P
		h = c2
		i = at
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	au = Fn4895(m, j, c0)
	a = m.M
	if au == 0 {
		aX = j
		aY = P
		goto j
	}
	c5 = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[57])))
	hg = m.Env.PyDict_SetItem(m, hf, c0, au)
	a = m.M
	if hg < c5 {
		f = j
		g = P
		h = c5
		i = au
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	av = Fn4895(m, j, cZ)
	a = m.M
	if av == 0 {
		aX = j
		aY = P
		goto j
	}
	c8 = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[57])))
	hj = m.Env.PyDict_SetItem(m, hi, cZ, av)
	a = m.M
	if hj < c8 {
		f = j
		g = P
		h = c8
		i = av
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	aw = Fn4895(m, j, cY)
	a = m.M
	if aw == 0 {
		aX = j
		aY = P
		goto j
	}
	db = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[57])))
	hm = m.Env.PyDict_SetItem(m, hl, cY, aw)
	a = m.M
	if hm < db {
		f = j
		g = P
		h = db
		i = aw
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto M
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	bC = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[85])))
	dg = 1
	hp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[86])))
	X = Fn4894(m, ho, b+48, dg, hp, dg)
	a = m.M
	if X == 0 {
		d = 1
		e = 7
		goto a
	}
	dh = 7
	hq = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[84])))
	ax = Fn4895(m, X, di)
	a = m.M
	if ax == 0 {
		aX = X
		aY = dh
		goto j
	}
	dj = 0
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[57])))
	ht = m.Env.PyDict_SetItem(m, hs, di, ax)
	a = m.M
	if ht < dj {
		f = X
		g = dh
		h = dj
		i = ax
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dm {
		goto O
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dn
	if dn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[75])))
	Q = Fn4896(m, hv)
	a = m.M
	if Q == 0 {
		d = 1
		e = 9
		goto a
	}
	hw = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[87])))
	hx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dp == 0 {
		goto aY
	}
	hy = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, Q, do)
	a = m.M
	Y = hy
aZ:
	if Y != 0 {
		goto a0
	}
	aZ = Q
	a0 = 9
	a1 = 0
	goto k
aY:
	hz = m.Env.PyObject_GetAttr(m, Q, do)
	a = m.M
	Y = hz
	goto aZ
a0:
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	bD = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[88])))
	hC = m.Env.PyObject_RichCompare(m, Y, hB, bD)
	a = m.M
	ds = Fn4897(m, hC)
	a = m.M
	if bD <= ds {
		goto a1
	}
	K = 9
	L = bD
	N = Y
g:
	ez = 0
	q = K
	r = L
	s = ez
	n = N
	t = ez
	goto c
h:
	fC = 0
	u = T
	v = U
	w = V
	x = fC
	y = fC
	goto e
Q:
	T = fB
	U = c
	V = 0
	goto h
R:
	T = 61
	U = c
	V = 0
	goto h
a2:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto a3
	}
	u = af
	v = c
	w = E
	x = eN
	y = 0
	goto e
S:
	eQ = 0
	u = eO
	v = c
	w = eQ
	x = eP
	y = eQ
	goto e
a4:
	eA = 0
	eB = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[89])))
	iY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[90])))
	iZ = m.Env.PyDict_SetItem(m, C, iX, iY)
	a = m.M
	if iZ < eA {
		q = bf
		r = c
		s = eA
		n = J
		t = C
		goto c
	}
	eC = 0
	eD = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[91])))
	i1 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[90])))
	i2 = m.Env.PyDict_SetItem(m, C, i0, i1)
	a = m.M
	if i2 < eC {
		q = bf
		r = c
		s = eC
		n = J
		t = C
		goto c
	}
	bH = 0
	aQ = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[92])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[93])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
	i6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[94])))
	ad = Fn4899(m, aQ+733104, bH, i3, i4, i5, i6)
	a = m.M
	if ad == bH {
		q = bf
		r = c
		s = bH
		n = J
		t = C
		goto c
	}
	i7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = C
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
	if aR == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = Fn4898(m, J, b+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eE {
		goto T
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eF
	if eF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	if ae == 0 {
		goto R
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i9 = m.G9
	ja = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[95])))
	if i8 != i9 {
		goto a5
	}
	jb = m.Env.PyDict_SetItem(m, c, eI, ae)
	a = m.M
	eJ = jb
a6:
	eK = 0
	if eK <= eJ {
		goto a7
	}
	f = ae
	g = 61
	h = c
	i = eK
	goto b
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dt {
		goto V
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = du
	if du != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if ds == 0 {
		goto l
	}
	dv = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	bE = 0
	hE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[97])))
	Z = Fn4894(m, hE, b+48, 1, bE, bE)
	a = m.M
	if Z != 0 {
		goto a8
	}
	d = 1
	e = 10
	goto a
l:
	dC = 12
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[80])))
	aH = Fn4896(m, hK)
	a = m.M
	if aH != 0 {
		goto a9
	}
	d = 1
	e = dC
	goto a
a8:
	hF = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[96])))
	ay = Fn4895(m, Z, dw)
	a = m.M
	if ay == 0 {
		K = 10
		L = bE
		N = Z
		goto g
	}
	dx = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[57])))
	hI = m.Env.PyDict_SetItem(m, hH, dw, ay)
	a = m.M
	if !(dx <= hI) {
		f = ay
		g = 10
		h = dx
		i = Z
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		goto l
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dB
	if dB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto l
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hM
	az = Fn4898(m, aH, b+52, -2147483647)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dD {
		goto X
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dE
	if dE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
X:
	if az == 0 {
		d = 1
		e = dC
		goto a
	}
	dF = 0
	dG = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[57])))
	hO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[90])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, az)
	a = m.M
	if !(dF <= hP) {
		K = 12
		L = dF
		N = az
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		goto Y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	if dI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Y:
	dJ = 13
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[80])))
	aI = Fn4896(m, hR)
	a = m.M
	if aI == 0 {
		d = 1
		e = dJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hT
	aA = Fn4898(m, aI, b+52, -2147483647)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dK {
		goto Z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dL
	if dL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	if aA == 0 {
		d = 1
		e = dJ
		goto a
	}
	dM = 0
	dN = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[57])))
	hV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[98])))
	hW = m.Env.PyDict_SetItem(m, hU, hV, aA)
	a = m.M
	if !(dM <= hW) {
		K = 13
		L = dM
		N = aA
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto aa
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	dQ = 14
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[96])))
	aJ = Fn4896(m, hY)
	a = m.M
	if aJ == 0 {
		d = 1
		e = dQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	aB = Fn4898(m, aJ, b+52, -2147483647)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dR {
		goto ab
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dS
	if dS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	if aB == 0 {
		d = 1
		e = dQ
		goto a
	}
	dT = 0
	dU = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[57])))
	h2 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[99])))
	h3 = m.Env.PyDict_SetItem(m, h1, h2, aB)
	a = m.M
	if !(dT <= h3) {
		K = 14
		L = dT
		N = aB
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		goto ac
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		d = 1
		e = 17
		goto a
	}
	dX = 0
	dY = 17
	dZ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[91])))
	h5 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[79])))
	h6 = m.Env.PyDict_SetItem(m, F, h4, h5)
	a = m.M
	if h6 < dX {
		K = dY
		L = dX
		N = F
		goto g
	}
	d0 = 0
	aK = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[100])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[93])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[57])))
	ia = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[101])))
	R = Fn4899(m, aK+733056, d0, h7, h8, h9, ia)
	a = m.M
	if R == 0 {
		d1 = 0
		q = dY
		r = d1
		s = d1
		n = F
		t = d0
		goto c
	}
	ib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = F
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
	if aL == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	d2 = 0
	d3 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[57])))
	id = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[100])))
	ie = m.Env.PyDict_SetItem(m, ic, id, R)
	a = m.M
	if !(d2 <= ie) {
		T = 17
		U = R
		V = d2
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d4 {
		goto ad
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d5
	if d5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	bF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[102])))
	ih = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[93])))
	ii = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[103])))
	k = Fn4900(m, ig, ih, ii)
	a = m.M
	if k == 0 {
		d = 1
		e = 22
		goto a
	}
	d6 = 0
	z = m.Env.PyList_New(m, d6)
	a = m.M
	if z == 0 {
		T = 22
		U = k
		V = d6
		goto h
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		K = 29
		L = k
		N = z
		goto g
	}
	d7 = 29
	d8 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[91])))
	ik = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[104])))
	il = m.Env.PyDict_SetItem(m, G, ij, ik)
	a = m.M
	if il < 0 {
		f = G
		g = d7
		h = k
		i = z
		goto b
	}
	aM = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[105])))
	in = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[93])))
	io = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[57])))
	ip = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[106])))
	H = Fn4899(m, aM+733072, 2, im, in, io, ip)
	a = m.M
	if H == 0 {
		f = G
		g = d7
		h = k
		i = z
		goto b
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	ir = m.Env.PyList_Append(m, z, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	aa = Fn4901(m, H)
	a = m.M
	if aa == 0 {
		q = 29
		r = k
		s = 0
		n = z
		t = H
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto ae
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	is = *(*int32)(unsafe.Add(a, uint32(k)+4))
	it = m.G9
	iu = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[107])))
	if is != it {
		goto ba
	}
	iv = m.Env.PyDict_SetItem(m, k, eb, aa)
	a = m.M
	ec = iv
bb:
	if 0 <= ec {
		goto bc
	}
	f = aa
	g = 29
	h = k
	i = z
	goto b
ba:
	iw = m.Env.PyObject_SetItem(m, k, eb, aa)
	a = m.M
	ec = iw
	goto bb
bc:
	ed = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ed {
		goto af
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ee
	if ee != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	ef = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[102])))
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[60])))
	S = Fn4902(m, ix, iy, k)
	a = m.M
	if S == 0 {
		K = 22
		L = k
		N = z
		goto g
	}
	iz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	Fn4903(m, z, S)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	ei = 0
	ej = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[57])))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[102])))
	iC = m.Env.PyDict_SetItem(m, iA, iB, S)
	a = m.M
	if !(ei <= iC) {
		f = S
		g = 22
		h = k
		i = ei
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto ah
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto ai
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	bG = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[108])))
	iE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[93])))
	iF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[109])))
	c = Fn4900(m, iD, iE, iF)
	a = m.M
	if c == 0 {
		d = 1
		e = 45
		goto a
	}
	be = 48
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		fB = be
		goto Q
	}
	eo = 0
	ep = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[91])))
	iH = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[110])))
	iI = m.Env.PyDict_SetItem(m, I, iG, iH)
	a = m.M
	if !(eo <= iI) {
		u = be
		v = c
		w = eo
		x = 0
		y = I
		goto e
	}
	eq = 0
	aO = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[111])))
	iK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[93])))
	iL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[57])))
	iM = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[112])))
	ab = Fn4899(m, aO+733088, eq, iJ, iK, iL, iM)
	a = m.M
	if ab == 0 {
		u = be
		v = c
		w = eq
		x = 0
		y = I
		goto e
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = I
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = Fn4898(m, iP, b+52, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < es {
		goto aj
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = et
	if et != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	if ac == 0 {
		eO = be
		eP = er
		goto S
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iR = m.G9
	iS = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[114])))
	if iQ != iR {
		goto bd
	}
	iT = m.Env.PyDict_SetItem(m, c, eu, ac)
	a = m.M
	ev = iT
be:
	ew = 0
	if ew <= ev {
		goto bf
	}
	f = ac
	g = 48
	h = c
	i = ew
	goto b
bd:
	iU = m.Env.PyObject_SetItem(m, c, eu, ac)
	a = m.M
	ev = iU
	goto be
bf:
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto ak
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[82])))
	J = Fn4896(m, iW)
	a = m.M
	if J == 0 {
		goto R
	}
	bf = 61
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto a4
	}
	K = bf
	L = c
	N = J
	goto g
a5:
	jc = m.Env.PyObject_SetItem(m, c, eI, ae)
	a = m.M
	eJ = jc
	goto a6
a7:
	eL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eL {
		goto al
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eM
	if eM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	eN = 0
	af = 64
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[82])))
	E = Fn4896(m, je)
	a = m.M
	if E != 0 {
		goto a2
	}
	eO = af
	eP = eN
	goto S
a3:
	eR = 0
	eS = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[89])))
	jg = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[90])))
	jh = m.Env.PyDict_SetItem(m, p, jf, jg)
	a = m.M
	if !(eR <= jh) {
		u = af
		v = c
		w = E
		x = p
		y = eR
		goto e
	}
	eT = 0
	eU = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[115])))
	jj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[98])))
	jk = m.Env.PyDict_SetItem(m, p, ji, jj)
	a = m.M
	if !(eT <= jk) {
		u = af
		v = c
		w = E
		x = p
		y = eT
		goto e
	}
	eV = 0
	eW = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[91])))
	jm = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[116])))
	jn = m.Env.PyDict_SetItem(m, p, jl, jm)
	a = m.M
	if !(eV <= jn) {
		u = af
		v = c
		w = E
		x = p
		y = eV
		goto e
	}
	eX = 0
	aS = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[92])))
	jp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[93])))
	jq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[57])))
	jr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[117])))
	ag = Fn4899(m, aS+733120, eX, jo, jp, jq, jr)
	a = m.M
	if ag == 0 {
		u = af
		v = c
		w = E
		x = p
		y = eX
		goto e
	}
	js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
	if aT == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = Fn4898(m, E, b+52, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eY {
		goto am
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eZ
	if eZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e0 {
		goto an
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e1
	if e1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	if ah == 0 {
		fB = af
		goto Q
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = m.G9
	jv = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[95])))
	if jt != ju {
		goto bg
	}
	jw = m.Env.PyDict_SetItem(m, c, e2, ah)
	a = m.M
	e3 = jw
bh:
	e4 = 0
	if e4 <= e3 {
		goto bi
	}
	f = ah
	g = 64
	h = c
	i = e4
	goto b
bg:
	jx = m.Env.PyObject_SetItem(m, c, e2, ah)
	a = m.M
	e3 = jx
	goto bh
bi:
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e5 {
		goto ao
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e6
	if e6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	bI = 0
	e7 = 67
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[81])))
	A = Fn4896(m, jz)
	a = m.M
	if A == bI {
		T = e7
		U = c
		V = bI
		goto h
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		u = e7
		v = c
		w = bI
		x = 0
		y = A
		goto e
	}
	e8 = 0
	aU = 67
	e9 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[89])))
	jB = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[79])))
	jC = m.Env.PyDict_SetItem(m, l, jA, jB)
	a = m.M
	if jC < e8 {
		q = aU
		r = c
		s = e8
		n = l
		t = A
		goto c
	}
	fa = 0
	fb = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[115])))
	jE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[118])))
	jF = m.Env.PyDict_SetItem(m, l, jD, jE)
	a = m.M
	if jF < fa {
		q = aU
		r = c
		s = fa
		n = l
		t = A
		goto c
	}
	fc = 0
	fd = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[91])))
	jH = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[118])))
	jI = m.Env.PyDict_SetItem(m, l, jG, jH)
	a = m.M
	if jI < fc {
		q = aU
		r = c
		s = fc
		n = l
		t = A
		goto c
	}
	aV = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[92])))
	jK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[93])))
	jL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[57])))
	jM = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[119])))
	B = Fn4899(m, aV+733136, 0, jJ, jK, jL, jM)
	a = m.M
	if B == 0 {
		q = aU
		r = c
		s = 0
		n = l
		t = A
		goto c
	}
	jN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[120])))
	fe = 0
	ff = m.Env.PyObject_CallObject(m, jP, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = ff
	if ff == fe {
		q = aU
		r = c
		s = B
		n = l
		t = A
		goto c
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[99])))
	fg = Fn4896(m, jR)
	a = m.M
	if fg == 0 {
		q = 68
		r = c
		s = B
		n = l
		t = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = l
	jS = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(jS)+8)) = fg
	jT = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = jT + 3062
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aW + 1
	if aW == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ai = Fn4898(m, A, b+52, -2147483647)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto aq
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	if ai == 0 {
		T = 67
		U = c
		V = 0
		goto h
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jV = m.G9
	jW = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[95])))
	if jU != jV {
		goto bj
	}
	jX = m.Env.PyDict_SetItem(m, c, fl, ai)
	a = m.M
	fm = jX
bk:
	fn = 0
	if fn <= fm {
		goto bl
	}
	f = ai
	g = 67
	h = c
	i = fn
	goto b
bj:
	jY = m.Env.PyObject_SetItem(m, c, fl, ai)
	a = m.M
	fm = jY
	goto bk
bl:
	fo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fo {
		goto ar
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fp
	if fp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ar:
	fq = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[108])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[60])))
	aj = Fn4902(m, jZ, j0, c)
	a = m.M
	if aj == 0 {
		T = 45
		U = c
		V = 0
		goto h
	}
	j1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	fr = 0
	fs = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[57])))
	j3 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[108])))
	j4 = m.Env.PyDict_SetItem(m, j2, j3, aj)
	a = m.M
	if !(fr <= j4) {
		f = aj
		g = 45
		h = c
		i = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ft {
		goto as
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fu
	if fu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto at
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		goto d
	}
	fx = 0
	fy = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[57])))
	j6 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[121])))
	j7 = m.Env.PyDict_SetItem(m, j5, j6, aC)
	a = m.M
	if !(fx <= j7) {
		T = 1
		U = aC
		V = fx
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fz {
		goto f
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fA
	if fA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto f
ay:
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf != 0 {
		goto f
	}
	kg = m.G1
	kh = m.G3
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetString(m, ki, kg+30436)
	a = m.M
	goto f
aA:
	f0 = 0
	goto aB
}
func Fn7136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, bF, b, c, bG, bH, al, bI, bJ, bK, am, an, bL, T, bM, v int32
	var ao, ap, bN, bO, bP, aq, k, w, ar, x, bQ, as, bR, bS, bT, bU int32
	var bV, at, au, av, aw, j, bW, bX, U, V, ax, ay, az, aA, aB, y int32
	var aC, r, bY, g, aD, aE, aF, aG, bZ, p, b0, aH, aI, aJ, aK, b1 int32
	var b2, b3, b4, b5, aL, b6, W, G, aM, H, I, J, aN, aO, aP, X int32
	var Y, f, Z, h, K, aQ, s, z, aR, aS, aT, b7, b8, b9, aa, aU int32
	var ca, l, cb, cc, L, aV, aW, aX, A, cd, aY, ce, cf, cg, ch, ci int32
	var B, C, aZ, a0, ab, ac, a1, a2, n, q, N, O, cj, D, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, ck, P, bb, bc, cl, cm, cn, co, bd, ad int32
	var be, bf, ae, bg, cp, bh, cq, bi, Q, R, S, bj, bk, d, e, bl int32
	var bm, t, bn, bo, cr, af, cs, ct, o, cu, cv, ag, ah, bp, bq, br int32
	var bs, bt, E, bu, ai, F, bv, bw, bx, by, bz, aj, bA, bB, bC, bD int32
	var cw, i, cx, bE, cy, ak int32
	_ = b5
	u = 0
	bF = m.G0
	b = bF - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bG {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	default:
		ak = u
	}
p:
	m.G0 = b + 16
	return ak
d:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = cy
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto d
b:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == 0 {
		goto e
	}
	Fn7095(m, 1)
	a = m.M
	bE = m.G1
	Fn6832(m, bE+79821, i, bE+1506)
	a = m.M
	goto e
K:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto d
c:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		goto e
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = bD + 1
	goto e
f:
	m.Env.PyErr_Clear(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cr != 0 {
		goto c
	}
	af = 318
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[122])))
	o = Fn6822(m, ct)
	a = m.M
	if o == 0 {
		i = af
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = m.G43
	if cu == cv {
		goto L
	}
	bt = b + 8
	E = o
	bu = -2147483648
	ai = 0
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	F = Fn6824(m, E, bt, bu)
	a = m.M
	Fn6787(m, ai)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if F == 0 {
		i = af
		goto b
	}
	bx = Fn7091(m, l0, F, b+12)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if bx == 1 {
		goto K
	}
	if bx != 0 {
		i = af
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
a:
	if e == 0 {
		i = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		i = d
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	goto b
t:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		d = R
		e = S
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		d = R
		e = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	d = R
	e = S
	goto a
i:
	h = X
	K = Y
	aQ = Z
j:
	switch K {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	cl = m.G31
	if h == cl {
		goto u
	}
	cm = m.G30
	if h == cm {
		goto u
	}
	cn = m.G5
	if h != cn {
		goto P
	}
u:
	co = m.G31
	ad = base.B2i32(h == co)
Q:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if ad != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		bh = ae
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = cp
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	cq = Fn7113(m, bh)
	a = m.M
	ak = cq
	goto p
w:
	X = aN
	Y = 0
	f = aO
	Z = aP
	goto i
g:
	aN = H
	aO = I
	aP = J
	goto w
k:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = m.G43
	if bW == bX {
		goto U
	}
	aB = b + 8
	y = j
	aC = -2147483647
	r = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	g = Fn6824(m, y, aB, aC)
	a = m.M
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if g != 0 {
		goto W
	}
	i = 309
	goto b
X:
	X = l2
	Y = 1
	f = k
	Z = u
	goto i
J:
	if l2 != 0 {
		goto c
	}
	i = 318
	goto b
I:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		H = l2
		I = aw
		J = u
		goto g
	}
	d = 315
	e = aw
	goto a
H:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto Y
	}
	d = 310
	e = au
	goto a
G:
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto Z
	}
	w = 309
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == 0 {
		d = w
		e = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if x == 0 {
		d = w
		e = k
		goto a
	}
	bQ = m.G63
	as = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if x == as {
		t = k
		goto f
	}
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.G29
	if x == bS {
		d = w
		e = k
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if x == bU {
		d = w
		e = k
		goto a
	}
	bV = Fn6869(m, x, as)
	a = m.M
	if bV == 0 {
		d = w
		e = k
		goto a
	}
	t = k
	goto f
F:
	bH = m.G5
	if l2 == bH {
		goto aa
	}
	al = 302
	if l2 == 0 {
		i = al
		goto b
	}
	bI = m.G1
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+34428)
	a = m.M
	i = al
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	an = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[123])))
	T = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[124])))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bL, T, bM)
	a = m.M
	if v == am {
		goto ab
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		j = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	j = v
	goto k
ab:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto y
	}
	bN = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, ap, bO)
	a = m.M
	if bP != 0 {
		goto ac
	}
	i = 309
	goto b
y:
	aq = Fn6835(m, T)
	a = m.M
	if aq != 0 {
		j = aq
		goto k
	}
	i = 309
	goto b
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Z:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
ad:
	goto X
Y:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = av + 1
ae:
	X = l2
	Y = 2
	f = au
	Z = u
	goto i
U:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
af:
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ag:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aB = b + 4
	y = U
	aC = 2
	r = V
	goto V
W:
	bZ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[125])))
	if p != b0 {
		goto ah
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH <= 1073741823 {
		goto ai
	}
	aN = g
	aO = g
	aP = p
	goto w
A:
	if 1073741823 < W {
		H = g
		I = G
		J = p
		goto g
	}
	aM = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		H = g
		I = G
		J = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = g
	I = G
	J = p
	goto g
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if aJ == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK != 0 {
		goto ak
	}
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	b2 = m.G1
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, b2+30297, b)
	a = m.M
al:
	Q = g
	R = 309
	S = 0
	goto t
ai:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	W = aI
	G = g
	goto A
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	W = b6
	G = aL
	goto A
ak:
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aL != 0 {
		goto am
	}
	goto al
an:
	h = ck
	K = 2
	goto j
R:
	K = 0
	aQ = ad
	goto j
ao:
	bi = 310
	if h == 0 {
		d = bi
		e = f
		goto a
	}
	Q = h
	R = bi
	S = f
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	D = Fn6824(m, q, O, N)
	a = m.M
	if n == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	a7 = 310
	if D == 0 {
		d = a7
		e = f
		goto a
	}
	a8 = Fn7091(m, l0, D, b+12)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if a8 == 1 {
		goto ap
	}
	if a8 != 0 {
		d = a7
		e = f
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto an
aq:
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
as:
	ab = 2
	ac = b + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		n = C
		q = B
		N = ab
		O = ac
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		n = C
		q = B
		N = ab
		O = ac
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = C
	q = B
	N = ab
	O = ac
	goto h
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aX == 0 {
		d = s
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if A == 0 {
		d = s
		e = f
		goto a
	}
	cd = m.G63
	aY = *(*int32)(unsafe.Add(a, uint32(cd)))
	if A == aY {
		t = f
		goto f
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.G29
	if A == cf {
		d = s
		e = f
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if A == ch {
		d = s
		e = f
		goto a
	}
	ci = Fn6869(m, A, aY)
	a = m.M
	if ci != 0 {
		t = f
		goto f
	}
	d = s
	e = f
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	Fn6787(m, b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 == 0 {
		goto S
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aU {
		l = aa
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = ca
av:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cc = m.G43
	if cb == cc {
		goto aq
	}
	n = 0
	q = l
	N = -2147483647
	O = b + 8
	goto h
N:
	s = 309
	z = Fn7112(m, f)
	a = m.M
	if z == 0 {
		d = s
		e = f
		goto a
	}
	aR = Fn7091(m, l0, z, b+12)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if aR == 1 {
		goto au
	}
	if aR != 0 {
		goto at
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = b7
	K = 1
	goto j
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
P:
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bd < 0 {
		goto ao
	}
	ad = bd
	goto Q
L:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bp {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp + 1
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
ax:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bt = b + 4
	E = ag
	bu = 1
	ai = ah
	goto M
}
func Fn11952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i5, b, dI, dJ, i6, cn, aE, i7, i8, am, i9, dK, ja, dL, bJ, jb int32
	var jc, jd, dM, dN, dO, dP, dQ, dR, je, dS, bK, dT, bL, dU, jf, dV int32
	var dW, N, jg, co, jh, dX, dY, dZ, d0, d1, c, d2, d3, ji, jj, bM int32
	var jk, p, d4, d5, jl, jm, jn, d6, r, jo, d7, jp, d8, jq, jr, s int32
	var t, d9, ea, js, jt, cp, cq, eb, ec, ed, ee, aF, an, ef, eg, cr int32
	var o, eh, ei, ej, ek, el, cs, ju, jv, u, em, en, eo, ep, aG, ao int32
	var jw, jx, bN, eq, er, es, et, eu, ev, ct, ew, jy, ex, ey, jz, jA int32
	var jB, ez, v, jC, eA, jD, eB, jE, jF, w, F, eC, eD, jG, jH, cu int32
	var cv, eE, eF, eG, eH, aH, ap, eI, eJ, cw, l, eK, eL, eM, eN, eO int32
	var jI, eP, jJ, cx, jK, aI, eQ, eR, jL, jM, jN, eS, x, jO, jP, cy int32
	var cz, eT, eU, eV, eW, aJ, aq, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, i, e8, aK, jQ, jR, jS, jT, f, e9, jU, jV, cA, aL, fa int32
	var jW, fb, jX, h, fc, fd, jY, cB, fe, jZ, j0, ff, j1, cC, fg, j2 int32
	var j3, fh, fi, e, j4, fj, j5, j6, cD, fk, fl, j7, fm, cE, cF, j int32
	var aM, y, cG, fn, g, fo, fp, fq, fr, fs, ft, j8, cH, j9, aN, fu int32
	var fv, ka, kb, kc, fw, z, kd, ke, cI, cJ, fx, fy, fz, fA, ar, O int32
	var fB, fC, kf, P, fD, d, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, kg, fP, kh, cK, ki, aO, fQ, fR, kj, kk, kl, km, kn, fS, A int32
	var ko, fT, kp, fU, kq, kr, B, fV, ks, cL, fW, fX, kt, ku, cM, cN int32
	var fY, fZ, f0, f1, aP, f2, as, f3, f4, bO, f5, f6, f7, f8, kv, kw int32
	var f9, kx, ga, ky, k, kz, gb, kA, gc, kB, kC, kD, kE, gd, ge, G int32
	var gf, kF, kG, at, cO, gg, gh, gi, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR, aQ, kS, kT, gj, gk, kU, kV, gl, gm, gn, gp, gq, kW int32
	var au, cP, cQ, gr, gs, Q, kX, gt, gu, kY, kZ, q, gv, gw, gx, k0 int32
	var k1, k2, k3, gy, gz, gA, gB, gC, gD, bP, gE, k4, k5, k6, gF, k7 int32
	var cR, k8, aR, gG, gH, k9, la, lb, gI, C, lc, gJ, ld, gK, le, lf int32
	var D, gL, gM, gN, lg, lh, cS, cT, gO, gP, gQ, gR, aS, av, gS, gT int32
	var gU, bQ, gV, gW, gX, gY, gZ, g0, g1, li, lj, bR, g2, g3, g4, g5 int32
	var n, H, aT, g6, bS, g7, lk, ll, g8, lm, ln, aU, aV, cU, aw, g9 int32
	var ha, lo, cV, lp, aW, hb, hc, lq, lr, ls, hd, E, lt, lu, cW, cX int32
	var he, hf, hg, hh, hi, ax, hj, R, lv, lw, S, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, cY, hw, hx, cZ, hy, hz, lx, hA, aX int32
	var hB, c0, ly, ay, hC, hD, hE, c1, bT, hF, hG, hH, lz, lA, hI, c2 int32
	var hJ, c3, hK, lB, hL, az, aA, hM, hN, c4, c5, hO, hP, hQ, bU, bV int32
	var bW, hR, hS, hT, hU, c6, c7, c8, c9, da, db, dc, dd, de, hV, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, hW, hX, hY, hZ, h0, h1 int32
	var bX, h2, h3, h4, h5, h6, h7, h8, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, a9, h9, ia, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var ib, ic, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, id, ie, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, ig, ih, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, ii, bI, ij, ik, I, J, K, L, il, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, dp, dq, dr, ds, dt, du, dv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, iJ, iK, aB, af, ag, aC, ah, aD, ai, aj, ak, al, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, ck, iZ, i0, i1, i2 int32
	var cl, cm int32
	var lC, dH, lD, lE, i3, i4 int64
	var lF float64
	_, _ = jd, jg
	i5 = m.G0
	b = i5 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dI + 1
a0:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i6 = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(i6)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lC
	if l2 == 0 {
		goto N
	}
	cn = m.Env.PyDict_Size(m, l2)
	a = m.M
	if cn <= -1 {
		goto b
	}
	if cn == 0 {
		goto N
	}
	aE = 0
	i7 = m.G1
	i8 = Fn11866(m, l2, aE, b+48, aE, b+44, aE, cn, i7+40698, aE)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i8 < aE {
		goto a1
	}
	if am != 0 {
		bK = am
		goto a2
	}
	i9 = m.G30
	dK = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741824 <= dK {
		goto O
	}
	dR = dK
a3:
	je = m.G30
	*(*int32)(unsafe.Add(a, uint32(je))) = dR + 1
O:
	dS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS
	bK = dS
a2:
	dT = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[127])))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[128])))
	if dU < 1 {
		goto P
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if jf != 28 {
		goto P
	}
	dV = m.G1
	dW = dU + -1
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[128]))) = dW
	N = *(*int32)(unsafe.Add(a, uint32(dV+985988+dW<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 0
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(N))) = dH
	jg = m.Env.PyObject_Init(m, N, bL)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	c = N
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bK
	d2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d2 + 1
a5:
	d3 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[129])))
	bM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[130])))
	jk = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, jj, bM, jk)
	a = m.M
	if ji != 0 {
		goto a6
	}
	if p == 0 {
		goto a7
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		r = p
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d4 + 1
	r = p
Q:
	jo = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[131])))
	jp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d8 == 0 {
		goto a8
	}
	jq = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, r, d7)
	a = m.M
	s = jq
a9:
	if s != 0 {
		goto ba
	}
	t = 0
	bY = t
	bZ = t
	b0 = t
	b1 = r
	b2 = t
	b3 = 827
	b4 = t
	b5 = t
	b6 = t
	b7 = t
	b8 = t
bb:
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		ba = bY
		bb = bZ
		bc = b0
		bd = b2
		be = b3
		bf = b4
		bg = b5
		bh = b6
		bi = b7
		bj = b8
		goto l
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ic
	if ic != 0 {
		ba = bY
		bb = bZ
		bc = b0
		bd = b2
		be = b3
		bf = b4
		bg = b5
		bh = b6
		bi = b7
		bj = b8
		goto l
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	ba = bY
	bb = bZ
	bc = b0
	bd = b2
	be = b3
	bf = b4
	bg = b5
	bh = b6
	bi = b7
	bj = b8
l:
	if bc == 0 {
		T = l1
		U = ba
		V = b
		W = c
		X = bb
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	bk = l1
	bl = ba
	bm = b
	bn = c
	bo = bb
	bp = bc
	bq = bd
	br = be
	bs = bf
	bt = bg
	bu = bh
	bv = bi
	bw = bj
R:
	id = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < id {
		T = bk
		U = bl
		V = bm
		W = bn
		X = bo
		Y = bq
		Z = br
		aa = bs
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ie
	if ie != 0 {
		T = bk
		U = bl
		V = bm
		W = bn
		X = bo
		Y = bq
		Z = br
		aa = bs
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	T = bk
	U = bl
	V = bm
	W = bn
	X = bo
	Y = bq
	Z = br
	aa = bs
	ab = bt
	ac = bu
	ad = bv
	ae = bw
m:
	if ae == 0 {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ig {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ih
	if ih != 0 {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bx = T
	by = U
	bz = V
	bA = W
	bB = X
	bC = Y
	bD = Z
	bE = aa
	bF = ab
	bG = ac
	bH = ad
g:
	ix = bx
	iy = by
	iz = bz
	iA = bA
	iB = bB
	iC = bH
	iD = bC
	iE = bD
	iF = bE
	iG = bG
	iH = bF
bc:
	iI = m.G1
	Fn11698(m, iI+40684, iE, iI+1714)
	a = m.M
	dw = ix
	dx = iy
	dy = iz
	dz = iA
	dA = iB
	dB = 0
	dC = iC
	dD = iD
	dE = iF
	dF = iG
	dG = iH
bd:
	if dD == 0 {
		aB = dw
		af = dx
		ag = dy
		aC = dz
		ah = dA
		aD = dB
		ai = dC
		aj = dE
		ak = dF
		al = dG
		goto n
	}
	b9 = dw
	ca = dx
	cb = dy
	cc = dz
	cd = dA
	ce = dB
	cf = dC
	cg = dD
	ch = dE
	ci = dF
	cj = dG
be:
	iJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iJ {
		aB = b9
		af = ca
		ag = cb
		aC = cc
		ah = cd
		aD = ce
		ai = cf
		aj = ch
		ak = ci
		al = cj
		goto n
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iK
	if iK != 0 {
		aB = b9
		af = ca
		ag = cb
		aC = cc
		ah = cd
		aD = ce
		ai = cf
		aj = ch
		ak = ci
		al = cj
		goto n
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aB = b9
	af = ca
	ag = cb
	aC = cc
	ah = cd
	aD = ce
	ai = cf
	aj = ch
	ak = ci
	al = cj
n:
	if aj == 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iL {
		goto o
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iM
	if iM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if al == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ai == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	if ah == 0 {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iT {
		goto s
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iU
	if iU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if af == 0 {
		goto t
	}
	iV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iV {
		goto t
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iW
	if iW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	iX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iX {
		goto S
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iY
	if iY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	if ck == 0 {
		goto u
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iZ {
		goto u
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = i0
	if i0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i1 {
		cl = ag
		cm = aD
		goto v
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i2
	if i2 != 0 {
		cl = ag
		cm = aD
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	cl = ag
	cm = aD
v:
	m.G0 = cl + 64
	return cm
b:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dO {
		goto T
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP
	if dP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
T:
	dQ = m.G1
	Fn11698(m, dQ+40684, 796, dQ+1714)
	a = m.M
	cl = b
	cm = 0
	goto v
a1:
	if am == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dM {
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dN
	if dN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto b
N:
	if dJ < 0 {
		goto bf
	}
	ja = m.G30
	dL = *(*int32)(unsafe.Add(a, uint32(ja)))
	if dL < 1073741824 {
		dR = dL
		goto a3
	}
	goto O
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 40698
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ + 30434
	jb = m.G10
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, bJ+123345, b)
	a = m.M
	goto b
w:
	iw = 0
	ix = l1
	iy = iw
	iz = b
	iA = dp
	iB = iw
	iC = dq
	iD = dr
	iE = ds
	iF = dt
	iG = du
	iH = dv
	goto bc
U:
	dp = iq
	dq = 0
	dr = ir
	ds = is
	dt = it
	du = iu
	dv = iv
	goto w
V:
	iq = il
	ir = im
	is = in
	it = io
	iu = 0
	iv = ip
	goto U
a:
	il = I
	im = J
	in = K
	io = L
	ip = 0
	goto V
P:
	co = 0
	jh = *(*int32)(unsafe.Add(a, uint32(bL)+152))
	dX = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, bL, co)
	a = m.M
	if dX != 0 {
		c = dX
		goto a4
	}
	dY = 796
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if !(d0 <= 1073741823) {
		I = dZ
		J = co
		K = dY
		L = 0
		goto a
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	I = d1
	J = co
	K = dY
	L = 0
	goto a
W:
	ik = 0
	I = c
	J = ik
	K = ij
	L = ik
	goto a
x:
	ij = 827
	goto W
X:
	bI = 0
	b9 = l1
	ca = bI
	cb = b
	cc = c
	cd = bI
	ce = ii
	cf = bI
	cg = o
	ch = 0
	ci = bI
	cj = bI
	goto be
Y:
	ij = 832
	goto W
Z:
	I = c
	J = l
	K = 834
	L = eO
	goto a
a6:
	if p == 0 {
		goto bg
	}
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		v = p
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ex + 1
	v = p
aa:
	jC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[132])))
	jD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if eB == 0 {
		goto bh
	}
	jE = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, v, eA)
	a = m.M
	w = jE
bi:
	if w != 0 {
		goto bj
	}
	F = 0
	bk = l1
	bl = F
	bm = b
	bn = c
	bo = F
	bp = v
	bq = F
	br = 832
	bs = F
	bt = F
	bu = F
	bv = F
	bw = F
	goto R
a7:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bk
	}
	jl = m.G11
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, d5, jm)
	a = m.M
	if jn == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	d6 = Fn11701(m, bM)
	a = m.M
	if d6 == 0 {
		goto x
	}
	r = d6
	goto Q
a8:
	jr = m.Env.PyObject_GetAttr(m, r, d7)
	a = m.M
	s = jr
	goto a9
ba:
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d9 {
		goto ab
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ea
	if ea != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	js = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jt = m.G43
	if js == jt {
		goto bl
	}
	aF = s
	an = 0
	ef = b + 52
	eg = -2147483648
bm:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	o = Fn11686(m, aF, ef, eg, cr)
	a = m.M
	if an == cr {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	ej = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ej {
		goto ac
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ek
	if ek != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	if o == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < el {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = el + 1
bn:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	u = m.Env.PyObject_VectorcallMethod(m, jv, b+48, int32(-2147483647), cs)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto ad
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if u != 0 {
		goto bo
	}
	I = c
	J = o
	K = 828
	L = cs
	goto a
bl:
	cp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eb + 1
bp:
	ec = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ec {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ec + 1
bq:
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto ae
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	aF = cp
	an = cq
	ef = b + 48
	eg = 1
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eo + 1
br:
	ep = 0
	aG = m.Env.PyList_New(m, ep)
	a = m.M
	if aG == 0 {
		ao = 0
		bk = l1
		bl = ao
		bm = b
		bn = c
		bo = ao
		bp = u
		bq = o
		br = 829
		bs = ao
		bt = ao
		bu = ao
		bv = ao
		bw = ep
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	bN = m.Env.PyObject_VectorcallMethod(m, jx, b+48, int32(-2147483646), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto af
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	es = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < es {
		goto ag
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = et
	if et != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	if bN == 0 {
		I = c
		J = o
		K = 829
		L = 0
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eu {
		goto ah
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ev
	if ev != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ew {
		ii = ct
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ew + 1
	jy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ii = jy
	goto X
bg:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bs
	}
	jz = m.G11
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, ey, jA)
	a = m.M
	if jB == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ez = Fn11701(m, bM)
	a = m.M
	if ez == 0 {
		goto Y
	}
	v = ez
	goto aa
bh:
	jF = m.Env.PyObject_GetAttr(m, v, eA)
	a = m.M
	w = jF
	goto bi
bj:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	jG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jH = m.G43
	if jG == jH {
		goto bt
	}
	aH = w
	ap = 0
	eI = b + 52
	eJ = -2147483648
bu:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	l = Fn11686(m, aH, eI, eJ, cw)
	a = m.M
	if ap == cw {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eK {
		goto z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eL
	if eL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eN
	if eN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aj:
	eO = 0
	if l != 0 {
		goto bv
	}
	I = c
	J = 0
	K = 832
	L = eO
	goto a
bt:
	cu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eE {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eE + 1
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eF + 1
bx:
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto ak
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eH
	if eH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	aH = cu
	ap = cv
	eI = b + 48
	eJ = 1
	goto bu
bv:
	jI = m.G5
	if l == jI {
		goto by
	}
	eP = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[129])))
	cx = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[135])))
	jK = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cx, jK)
	a = m.M
	if aI == 0 {
		goto bz
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eQ {
		x = aI
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eQ + 1
	x = aI
al:
	jO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jP = m.G43
	if jO == jP {
		goto bA
	}
	aJ = x
	aq = 0
	eX = b + 52
	eY = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	eZ = 0
	e0 = Fn11686(m, aJ, eX, eY, eZ)
	a = m.M
	if aq == eZ {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if e0 != 0 {
		i = e0
		goto B
	}
	I = c
	J = l
	K = 834
	L = 0
	goto a
B:
	e8 = 0
	aK = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[136])))
	jR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[137])))
	jS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[129])))
	jT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[138])))
	f = Fn11687(m, aK+858832, e8, jQ, c, jR, jS, jT)
	a = m.M
	if f != 0 {
		goto bC
	}
	il = c
	im = l
	in = 838
	io = i
	ip = e8
	goto V
by:
	e5 = m.G5
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < e6 {
		i = e5
		goto B
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = e6 + 1
	i = e7
	goto B
bz:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto bD
	}
	jL = m.G11
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, eR, jM)
	a = m.M
	if jN == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	eS = Fn11701(m, cx)
	a = m.M
	if eS == 0 {
		goto Z
	}
	x = eS
	goto al
bA:
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eT + 1
bE:
	eU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eU + 1
bF:
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eV {
		goto an
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eW
	if eW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	aJ = cy
	aq = cz
	eX = b + 48
	eY = 2
	goto bB
bC:
	e9 = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[139])))
	cA = m.Env.PyObject_CallObject(m, jV, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cA
	if cA != 0 {
		goto bG
	}
	aL = 0
	c6 = aL
	c7 = aL
	c8 = l
	c9 = 838
	da = f
	db = aL
	dc = aL
	dd = e9
	de = aL
ao:
	hV = 0
	aY = c6
	aZ = c7
	a0 = hV
	a1 = hV
	a2 = c8
	a3 = c9
	a4 = da
	a5 = db
	a6 = dc
	a7 = dd
	a8 = de
h:
	hW = aY
	hX = aZ
	hY = a0
	hZ = a1
	h0 = a2
	h1 = a3
	bX = a4
	h2 = a5
	h3 = a6
	h4 = 0
	h5 = a7
	h6 = a8
bH:
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h7 {
		goto ap
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h8
	if h8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ap:
	df = hW
	dg = hX
	dh = hY
	di = hZ
	dj = h0
	dk = h1
	dl = h5
	dm = h2
	dn = h3
	do = h4
	a9 = h6
bI:
	if a9 == 0 {
		goto C
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < h9 {
		goto C
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ia
	if ia != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
C:
	if di == 0 {
		ba = df
		bb = dg
		bc = dh
		bd = dj
		be = dk
		bf = i
		bg = dl
		bh = dm
		bi = dn
		bj = do
		goto l
	}
	bY = df
	bZ = dg
	b0 = dh
	b1 = di
	b2 = dj
	b3 = dk
	b4 = i
	b5 = dl
	b6 = dm
	b7 = dn
	b8 = do
	goto bb
bG:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		fb = cA
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fa + 1
	jW = *(*int32)(unsafe.Add(a, uint32(f)+56))
	fb = jW
bJ:
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = i
	jX = m.G2
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = jX + 7253
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		iq = c
		ir = l
		is = 899
		it = i
		iu = 0
		iv = f
		goto U
	}
	fc = 0
	fd = m.Env.PyList_New(m, fc)
	a = m.M
	if fd == 0 {
		dp = c
		dq = fc
		dr = l
		ds = 900
		dt = i
		du = h
		dv = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fd
	jY = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[140])))
	fe = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fe {
		ff = cB
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fe + 1
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[140])))
	ff = j0
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ff
	j1 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[140])))
	fg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fg {
		fh = cC
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fg + 1
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[140])))
	fh = j3
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fh
	fi = 0
	e = m.Env.PyList_New(m, fi)
	a = m.M
	if e == 0 {
		dp = c
		dq = fi
		dr = l
		ds = 903
		dt = i
		du = h
		dv = f
		goto w
	}
	j4 = m.G5
	fj = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < fj {
		goto bM
	}
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j5))) = fj + 1
bM:
	j6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j6
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cD {
		fl = cD
		goto bN
	}
	fk = cD + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fk
	fl = fk
bN:
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j7 {
		goto bO
	}
	fm = 0
	aU = fm
	aV = fm
	cU = fl
	aw = l
bP:
	if 1073741823 < cU {
		goto aq
	}
	g9 = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g9
	if g9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aq:
	ha = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[129])))
	cV = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[141])))
	lp = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cV, lp)
	a = m.M
	if aW == 0 {
		goto bQ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hb {
		E = aW
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hb + 1
	E = aW
ar:
	lt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lu = m.G43
	if lt == lu {
		goto bR
	}
	hi = -2147483647
	ax = E
	hj = b + 52
	R = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	lv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lv
	lw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[142])))
	if S == 0 {
		ht = ax
		hu = R
		goto bT
	}
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hk + 1
bU:
	hl = m.Env.PyObject_Vectorcall(m, ax, hj, hi, S)
	a = m.M
	if R == 0 {
		goto D
	}
	hm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hm {
		goto D
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hn
	if hn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	ho = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ho {
		goto as
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hp
	if hp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	hq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hq {
		goto at
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hr
	if hr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	if hl != 0 {
		goto bV
	}
	hs = 0
	ht = hs
	hu = hs
bT:
	hv = 0
	df = aU
	dg = aV
	dh = hv
	di = hv
	dj = aw
	dk = 931
	dl = f
	dm = h
	dn = e
	do = ht
	a9 = hu
	goto bI
au:
	c6 = hR
	c7 = g
	c8 = hS
	c9 = hT
	da = l1
	db = h
	dc = e
	dd = f
	de = hU
	goto ao
i:
	hR = bU
	hS = bV
	hT = bW
	hU = fr
	goto au
av:
	bU = j
	bV = y
	bW = 907
	goto i
aw:
	hR = d
	hS = hO
	hT = hP
	hU = hQ
	goto au
E:
	hO = c4
	hP = c5
	hQ = 0
	goto aw
ax:
	c4 = hN
	c5 = 909
	goto E
c:
	hM = 0
	aY = d
	aZ = g
	a0 = hM
	a1 = az
	a2 = k
	a3 = aA
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = hM
	goto h
ay:
	az = Q
	aA = 922
	goto c
bO:
	cE = b + 52
	cF = 0
	j = cF
	aM = cF
	y = l
	cG = l1 + 16
	fn = cF
bW:
	g = *(*int32)(unsafe.Add(a, uint32(cG)))
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fo {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fo + 1
bX:
	if aM == 0 {
		goto F
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fp {
		goto F
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fq
	if fq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	fr = 0
	fs = m.Env.PyDict_Contains(m, h, g)
	a = m.M
	if fr <= fs {
		goto bY
	}
	bU = j
	bV = y
	bW = 906
	goto i
bZ:
	ln = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = n
	aV = g
	cU = ln
	aw = H
	goto bP
bY:
	if fs != 0 {
		goto b0
	}
	ft = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[129])))
	cH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[143])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j8, cH, j9)
	a = m.M
	if aN == 0 {
		goto b1
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		z = aN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
	z = aN
az:
	kd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ke = m.G43
	if kd == ke {
		goto b2
	}
	ar = z
	O = 0
	fB = cE
	fC = -2147483647
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	kf = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[142])))
	if P == 0 {
		fL = ar
		fM = O
		goto b4
	}
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fD {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fD + 1
b5:
	d = m.Env.PyObject_Vectorcall(m, ar, fB, fC, P)
	a = m.M
	if O == 0 {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto G
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fF
	if fF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fG {
		goto aA
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto aB
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if d != 0 {
		goto b6
	}
	fK = 0
	fL = fK
	fM = fK
b4:
	aY = j
	aZ = g
	a0 = fL
	a1 = fM
	a2 = y
	a3 = 907
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = 0
	goto h
d:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if g6 <= bS {
		goto aC
	}
	if bS <= g6>>1 {
		goto aC
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g7 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g7 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bS + 1
	lk = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(lk+bS<<2))) = n
b8:
	g8 = fn + 1
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g8 < lm {
		j = n
		aM = g
		y = H
		cG = cG + 4
		fn = g8
		goto bW
	}
	goto bZ
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	gr = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gr {
		goto aD
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gs
	if gs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aD:
	Q = 0
	kX = m.Env.PyDict_SetItem(m, h, g, d)
	a = m.M
	if Q <= kX {
		goto b9
	}
	az = Q
	aA = 917
	goto c
e:
	if au != 0 {
		cP = au
		goto H
	}
	c4 = k
	c5 = 916
	goto E
ca:
	gp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if gh != 0 {
		goto cb
	}
	gq = gp
cc:
	kW = m.Env.PyLong_FromLong(m, gq+1)
	a = m.M
	au = kW
	goto e
b0:
	kP = m.Env.PyDict_GetItemRef(m, h, g, b+48)
	a = m.M
	if kP != 0 {
		goto f
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+87)))
	if kR&4 == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aQ = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if aQ == 0 {
		goto f
	}
	kS = m.G54
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetObject(m, kT, aQ)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gj {
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gk
	if gk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
f:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gl != 0 {
		goto ce
	}
	bU = j
	bV = y
	bW = 927
	goto i
b1:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cf
	}
	ka = m.G11
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fv, kb)
	a = m.M
	if kc == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fw = Fn11701(m, cH)
	a = m.M
	if fw == 0 {
		goto av
	}
	z = fw
	goto az
b2:
	cI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fx {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fx + 1
cg:
	fy = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fy + 1
ch:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto aE
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fA
	if fA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	ar = cI
	O = cJ
	fB = b + 48
	fC = 2
	goto b3
b6:
	if j == 0 {
		goto I
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto I
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	kg = m.G5
	if y != kg {
		k = y
		goto j
	}
	fP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[129])))
	cK = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[144])))
	ki = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cK, ki)
	a = m.M
	if aO == 0 {
		goto ci
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fQ {
		A = aO
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fQ + 1
	A = aO
aF:
	ko = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[145])))
	kp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fU == 0 {
		goto cj
	}
	kq = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, A, fT)
	a = m.M
	B = kq
ck:
	fV = 909
	ks = m.G5
	if B != 0 {
		goto cl
	}
	cL = 0
	hW = d
	hX = g
	hY = cL
	hZ = cL
	h0 = ks
	h1 = fV
	bX = l1
	h2 = h
	h3 = e
	h4 = A
	h5 = f
	h6 = cL
	goto bH
j:
	if d == g {
		goto aG
	}
	kz = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[146])))
	kA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(kA)+76))
	if gc == 0 {
		goto cm
	}
	kB = m.G30
	kC = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, d, gb, kB)
	a = m.M
	gd = kC
cn:
	ge = 0
	if ge <= gd {
		goto aG
	}
	az = ge
	aA = 915
	goto c
ci:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto co
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.G5
	km = m.Env.PyErr_GivenExceptionMatches(m, fR, kk)
	a = m.M
	if km == 0 {
		hN = kl
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	kn = m.G5
	fS = Fn11701(m, cK)
	a = m.M
	if fS == 0 {
		hN = kn
		goto ax
	}
	A = fS
	goto aF
cj:
	kr = m.Env.PyObject_GetAttr(m, A, fT)
	a = m.M
	B = kr
	goto ck
cl:
	fW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fW {
		goto aH
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fX
	if fX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aH:
	kt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ku = m.G43
	if kt == ku {
		goto cp
	}
	aP = B
	f2 = cE
	as = 0
	f3 = -2147483647
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	f4 = 0
	bO = Fn11686(m, aP, f2, f3, f4)
	a = m.M
	if as == f4 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	f7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f7 {
		goto aI
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f8
	if f8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aI:
	kv = m.G5
	if bO != 0 {
		goto cr
	}
	hO = kv
	hP = fV
	hQ = 0
	goto aw
cp:
	cM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fY {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fY + 1
cs:
	fZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fZ + 1
ct:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	aP = cM
	f2 = b + 48
	as = cN
	f3 = 2
	goto cq
cr:
	kw = m.G5
	f9 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < f9 {
		k = bO
		goto j
	}
	kx = m.G5
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = ga
	if ga != 0 {
		k = bO
		goto j
	}
	ky = m.G5
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
	k = bO
	goto j
aG:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kF = m.G36
	kG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[147])))
	if gf != kF {
		goto cu
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cO&1 == 0 {
		goto cv
	}
	gg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gg {
		cP = at
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gg + 1
	cP = at
	goto H
cm:
	kD = m.G30
	kE = m.Env.PyObject_SetAttr(m, d, gb, kD)
	a = m.M
	gd = kE
	goto cn
cu:
	kM = m.G35
	if gf != kM {
		goto cw
	}
	lF = *(*float64)(unsafe.Add(a, uint32(G)+8))
	kN = m.Env.PyFloat_FromDouble(m, base.F64_add(lF, float64(1)))
	a = m.M
	au = kN
	goto e
cv:
	gh = cO & 2
	gi = int32(uint32(cO) >> 3)
	if gi == 1 {
		goto ca
	}
	if gi != 2 {
		goto cx
	}
	lD = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	lE = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	i3 = lD<<30 | lE
	if gh != 0 {
		goto cy
	}
	i4 = i3
cz:
	kH = m.Env.PyLong_FromLongLong(m, i4+1)
	a = m.M
	au = kH
	goto e
cx:
	kI = m.G36
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+48))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, G, at)
	a = m.M
	au = kL
	goto e
cy:
	i4 = 0 - i3
	goto cz
cw:
	kO = m.Env.PyNumber_InPlaceAdd(m, G, at)
	a = m.M
	au = kO
	goto e
cd:
	kU = m.G54
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	m.Env.PyErr_SetObject(m, kV, g)
	a = m.M
	goto f
ce:
	if j == 0 {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gm {
		goto K
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gn
	if gn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	n = gl
	H = y
	goto d
cb:
	gq = 0 - gp
	goto cc
b9:
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gt + 1
cA:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gu
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	q = m.Env.PyObject_VectorcallMethod(m, kZ, b+48, int32(-2147483647), gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		goto aK
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	if gw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	gx = 918
	if q == 0 {
		az = Q
		aA = gx
		goto c
	}
	k0 = m.G31
	if q == k0 {
		goto aL
	}
	k1 = m.G30
	if q == k1 {
		goto aL
	}
	k2 = m.G5
	if q != k2 {
		goto cB
	}
aL:
	k3 = m.G31
	gA = base.B2i32(q == k3)
cC:
	gB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gB {
		goto aM
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gC
	if gC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if gA == 0 {
		goto cD
	}
	gD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gD <= bP {
		goto aN
	}
	if bP <= gD>>1 {
		goto aN
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gE {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gE + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bP + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k4+bP<<2))) = d
	n = d
	H = k
	goto d
cB:
	gy = 0
	gz = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gy <= gz {
		gA = gz
		goto cC
	}
	aY = d
	aZ = g
	a0 = gy
	a1 = 0
	a2 = k
	a3 = gx
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = q
	goto h
cD:
	k6 = m.G5
	if i == k6 {
		goto k
	}
	gF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[129])))
	cR = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[144])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cR, k8)
	a = m.M
	if aR == 0 {
		goto cF
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gG {
		C = aR
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gG + 1
	C = aR
aO:
	lc = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[149])))
	ld = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gK == 0 {
		goto cG
	}
	le = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, C, gJ)
	a = m.M
	D = le
cH:
	gL = 922
	if D != 0 {
		goto cI
	}
	aY = d
	aZ = g
	a0 = C
	a1 = Q
	a2 = k
	a3 = gL
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = 0
	goto h
aN:
	k5 = m.Env.PyList_Append(m, e, d)
	a = m.M
	if k5 != -1 {
		n = d
		H = k
		goto d
	}
	az = Q
	aA = 919
	goto c
k:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g1 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	bR = m.Env.PyObject_VectorcallMethod(m, lj, b+48, int32(-2147483646), int32(0))
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g2 {
		goto aP
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g3
	if g3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	if bR != 0 {
		goto cK
	}
	az = Q
	aA = 923
	goto c
cF:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto cL
	}
	k9 = m.G11
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gH, la)
	a = m.M
	if lb == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gI = Fn11701(m, cR)
	a = m.M
	if gI == 0 {
		goto ay
	}
	C = gI
	goto aO
cG:
	lf = m.Env.PyObject_GetAttr(m, C, gJ)
	a = m.M
	D = lf
	goto cH
cI:
	gM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gM {
		goto aQ
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gN
	if gN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	lg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lh = m.G43
	if lg == lh {
		goto cM
	}
	aS = D
	av = 0
	gS = -2147483646
	gT = cE
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	gU = 0
	bQ = Fn11686(m, aS, gT, gS, gU)
	a = m.M
	if av == gU {
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gV {
		goto L
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	gX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gX {
		goto aR
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gY
	if gY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	if bQ == 0 {
		c4 = k
		c5 = gL
		goto E
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto k
cM:
	cS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gO {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gO + 1
cO:
	gP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gP {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gP + 1
cP:
	gQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gQ {
		goto aS
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gR
	if gR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aS:
	aS = cS
	av = cT
	gS = 3
	gT = b + 48
	goto cN
cK:
	g4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if !(g4 <= 1073741823) {
		n = d
		H = k
		goto d
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g5
	if g5 != 0 {
		n = d
		H = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	n = d
	H = k
	goto d
aC:
	ll = m.Env.PyList_Append(m, aT, n)
	a = m.M
	if ll != -1 {
		goto b8
	}
	bU = n
	bV = H
	bW = 929
	goto i
aT:
	bx = l1
	by = aU
	bz = b
	bA = c
	bB = aV
	bC = aw
	bD = 931
	bE = i
	bF = f
	bG = h
	bH = e
	goto g
bQ:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto cQ
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, hc, lr)
	a = m.M
	if ls == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	hd = Fn11701(m, cV)
	a = m.M
	if hd == 0 {
		goto aT
	}
	E = hd
	goto ar
bR:
	cW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	he = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < he {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = he + 1
cR:
	hf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hf {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hf + 1
cS:
	hg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hg {
		goto aU
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hh
	if hh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aU:
	hi = 2
	ax = cW
	hj = b + 48
	R = cX
	goto bS
bV:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hl
	hw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hw {
		goto aV
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hx
	if hx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aV:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		hz = cZ
		goto cT
	}
	hy = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hy
	hz = hy
cT:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if lx < 1 {
		hI = aU
		c2 = hz
		goto aW
	}
	hA = 0
	aX = aU
	hB = hA
	c0 = hA
cU:
	ly = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ly+c0)))
	hC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = hC + 1
cV:
	if aX == 0 {
		goto M
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hD {
		goto M
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hE
	if hE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	bT = Fn11686(m, f, b+52, -2147483647, c1)
	a = m.M
	if bT != 0 {
		goto cW
	}
	c6 = ay
	c7 = aV
	c8 = aw
	c9 = 938
	da = e
	db = h
	dc = e
	dd = f
	de = c1
	goto ao
aW:
	if 1073741823 < c2 {
		goto aX
	}
	hJ = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hJ
	if hJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aX:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hK {
		hL = c3
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hK + 1
	lB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hL = lB
cX:
	dw = l1
	dx = hI
	dy = b
	dz = c
	dA = aV
	dB = hL
	dC = e
	dD = aw
	dE = i
	dF = h
	dG = f
	goto bd
aY:
	lA = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = ay
	c2 = lA
	goto aW
cW:
	hF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hF {
		goto aZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hG
	if hG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aZ:
	hH = hB + 1
	lz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hH < lz {
		aX = ay
		hB = hH
		c0 = c0 + 4
		goto cU
	}
	goto aY
	goto aY
}
