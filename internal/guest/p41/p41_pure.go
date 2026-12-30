//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40"
	"math"
	"unsafe"
)

func Fn2642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var gu, b, gv, gw, a4, gx, aG, cS, cT, gy, gz, gA, cU, cV, aH, cW int32
	var cX, gB, gC, bF, bG, bH, bI, bJ, gD, ae, af, I, J, K, L, N int32
	var O, l, n, o, p, R, q, r, P, f, cY, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, cZ, gV, gW, gX int32
	var gY, c0, gZ, g0, g1, g2, g3, g4, c1, g5, g6, g7, g8, g9, ha, c2 int32
	var hb, hc, hd, he, hf, hg, hh, hi, ai, bK, a5, a6, aI, bL, aJ, as int32
	var hj, bM, c3, c4, c5, bN, a7, bO, bP, bQ, a8, c6, a9, ba, bR, bb int32
	var bS, bT, bU, bc, c7, bd, be, bV, bf, bW, bX, bY, bg, c8, bh, bi int32
	var c9, bZ, b0, b1, hk, hl, da, hm, hn, X, ho, bj, hp, bk, hq, db int32
	var bl, hr, b2, aw, dc, dd, de, df, b3, dg, dh, di, b4, dj, dk, hs int32
	var aK, dl, b5, bm, ht, hu, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, hv, b6, aL, bn, dm, b7, aM, ag, aj, ak, al int32
	var dn, do, dp, dq, h, hw, b8, dr, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, aN, b9, hH, ds, ca, dt, hI, hJ, du, hK, H, Y, hL, bo int32
	var hM, bp, hN, dv, bq, hO, cb, ax, dw, dx, dy, dz, cc, dA, dB, dC int32
	var cd, dD, dE, hP, aO, dF, ce, U, hQ, hR, dG, hS, am, dH, hT, hU int32
	var dI, hV, hW, dJ, dK, hX, aP, hY, br, bs, hZ, h0, dL, at, dM, cf int32
	var dN, dO, dP, bt, h1, h2, cg, dQ, dR, dS, dT, dU, dV, ch, dW, h3 int32
	var dX, h4, bu, g, h5, dY, h6, aQ, dZ, d0, ci, d1, cj, h7, d2, h8 int32
	var h9, bv, an, ck, d3, ah, cl, ia, au, cm, d4, cn, d5, ib, d6, co int32
	var d7, cp, d8, cq, d9, ic, ea, cr, eb, id, ie, ay, ec, ao, ed, ig int32
	var ih, ii, ij, ee, ik, il, im, in, ef, eg, cs, eh, io, ip, iq, ir int32
	var ap, bw, is, ei, ej, ct, it, az, ek, iu, iv, iw, ix, el, iy, iz int32
	var iA, iB, iC, iD, aR, em, cu, iE, aA, en, iF, iG, iH, iI, eo, iJ int32
	var iK, iL, iM, iN, iO, aS, cv, iP, aB, ep, iQ, iR, iS, iT, eq, iU int32
	var iV, iW, iX, iY, iZ, aT, i0, c, er, es, i1, i2, et, cw, eu, cx int32
	var i3, ev, ew, i4, i5, i6, ex, i7, i8, i9, ey, ja, ez, bx, jb, jc int32
	var jd, je, jf, jg, cy, jh, ji, jj, by, eA, jk, jl, jm, jn, jo, eB int32
	var eC, jp, jq, bz, eD, jr, js, jt, ju, jv, eE, jw, bA, jx, jy, jz int32
	var jA, jB, d, jC, cz, jD, jE, jF, bB, eF, jG, jH, jI, jJ, jK, eG int32
	var eH, jL, jM, bC, eI, jN, jO, jP, jQ, jR, eJ, jS, bD, eK, jT, jU int32
	var jV, jW, jX, aU, eL, eM, eN, jY, eO, eP, av, eQ, eR, eS, eT, jZ int32
	var eU, eV, j0, eW, j1, e, j2, eX, j3, j4, eY, j5, Z, j6, eZ, j7 int32
	var e0, j8, e1, e2, cA, e3, e4, j9, ka, kb, e5, cB, kc, i, e6, kd int32
	var aq, cC, e7, e8, ke, kf, kg, kh, ki, e9, kj, kk, kl, km, fa, kn int32
	var ko, kp, kq, fb, kr, ks, kt, ku, aC, kv, kw, kx, fc, cD, fd, fe int32
	var ky, ff, fg, aa, aV, fh, fi, cE, fj, kz, fk, fl, kA, aW, fm, fn int32
	var kB, fo, kC, fp, kD, cF, fq, kE, kF, fr, kG, ar, kH, cG, kI, kJ int32
	var kK, fs, ft, kL, cH, fu, fv, fw, kM, fx, cI, kN, aX, kO, fy, fz int32
	var aD, kP, fA, fB, kQ, fC, kR, fD, fE, kS, fF, cJ, fG, fH, kT, aY int32
	var kU, cK, kV, aZ, kW, fI, fJ, aE, kX, fK, fL, kY, fM, kZ, fN, fO int32
	var k0, fP, cL, fQ, fR, k1, a0, cM, k2, k3, k4, fS, aF, k5, fT, cN int32
	var k6, k7, fU, k8, k9, la, ab, lb, cO, lc, ld, le, fV, fW, lf, fX int32
	var fY, lg, fZ, f0, lh, cP, a1, li, f1, f2, bE, f3, f4, f5, f6, cQ int32
	var cR, ac, ad, f7, f8, f9, ga, j, k, gb, gc, gd, ge, gf, S, V int32
	var Q, W, T, gg, lj, gh, lk, gi, a2, gj, gk, a3, gl, gm, gn, gp int32
	var gq, gr int32
	var gs, gt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gH, gL, gQ, gY, g4, ha, hg, hC, hR, hW, h9, ij, ix, iD, iI, iO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iT, iZ, jn, ju, jA, jJ, jQ, jW, ki, km, kq, ku, kS, k0, lf
	gu = m.G0
	b = gu - 272
	m.G0 = b
	if l1 == 0 {
		goto aj
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	gw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gx = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aG = 0
	gr = 252
	*(*int32)(unsafe.Add(a, uint32(b+gr))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+244))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+192))) = aG
	cS = b + 188
	*(*int32)(unsafe.Add(a, uint32(cS))) = gx
	*(*int32)(unsafe.Add(a, uint32(b+184))) = cS
	*(*uint8)(unsafe.Add(a, uint32(b+248))) = uint8(aG)
	*(*uint16)(unsafe.Add(a, uint32(b+256))) = uint16(aG)
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(b+228))) = gs
	*(*int64)(unsafe.Add(a, uint32(b+236))) = gs
	cT = b + 249
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	gz = gy&gr | 2
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gA
	cU = 0
	if cU < a4 {
		goto ak
	}
	cV = cU
al:
	bG = gv
	bH = gw
	bI = cV
	bJ = a4 >> 31 & (0 - a4)
am:
	gD = Fn4953(m, b+184)
	a = m.M
	if gD != 0 {
		goto an
	}
	ae = 0
	b6 = l2
	aL = l3
	bn = bG
	dm = bH
	b7 = bI
	aM = bJ
	ag = ae
	aj = ae
	ak = ae
	al = ae
	dn = ae
	do = ae
	dp = ae
	dq = ae
	h = ae
ao:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hw != 0 {
		goto ap
	}
	b8 = 0
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == b8 {
		goto aq
	}
	Fn4116(m, dr, 17016559)
	a = m.M
	j = b8
	k = h
c:
	gb = 0
	gc = gb
	gd = j
	ge = k
	gf = gb
ar:
	S = 0
	V = gc
	Q = gd
	W = ge
	T = gf
e:
	gg = 0
	lj = *(*int32)(unsafe.Add(a, _consts[1]))
	gh = *(*int32)(unsafe.Add(a, uint32(lj+88)))
	if gh == gg {
		gi = gg
		goto as
	}
	lk = *(*int32)(unsafe.Add(a, uint32(gh+4)))
	gi = lk
as:
	if gi != 0 {
		goto at
	}
	a3 = Q
n:
	if S == 0 {
		goto v
	}
	gl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gl {
		goto v
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gm
	if gm != 0 {
		goto v
	}
	Fn2144(m, S)
	a = m.M
v:
	Fn2365(m, W)
	a = m.M
	if T == 0 {
		goto w
	}
	gn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gn {
		goto w
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gp
	if gp != 0 {
		goto w
	}
	Fn2144(m, T)
	a = m.M
w:
	Fn2365(m, V)
	a = m.M
	m.G0 = b + 272
	return a3
aj:
	aH = 0
	gq = 252
	*(*int32)(unsafe.Add(a, uint32(b+gq))) = aH
	*(*int32)(unsafe.Add(a, uint32(b+244))) = aH
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 3
	cW = b + 188
	*(*int32)(unsafe.Add(a, uint32(cW))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+184))) = cW
	*(*uint8)(unsafe.Add(a, uint32(b+248))) = uint8(aH)
	*(*uint16)(unsafe.Add(a, uint32(b+256))) = uint16(aH)
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(b+228))) = gt
	*(*int64)(unsafe.Add(a, uint32(b+236))) = gt
	cX = b + 249
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	gC = gB&gq | 2
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(gC)
	bF = 0
	bG = bF
	bH = bF
	bI = aH
	bJ = bF
	goto am
ak:
	cV = a4
	goto al
N:
	ga = 0
	S = ga
	V = f7
	Q = f8
	W = ga
	T = f9
	goto e
f:
	f7 = ac
	f8 = ad
	f9 = 0
	goto N
x:
	f7 = 0
	f8 = c
	f9 = cR
	goto N
y:
	ac = 0
	ad = cQ
	goto f
z:
	if bn&256 == 0 {
		goto O
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dY = 0
	h6 = m.G0
	aQ = h6 - 16
	m.G0 = aQ
	dZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if dY < dZ {
		goto au
	}
	bv = 0
A:
	m.G0 = aQ + 16
	if 0 <= bv {
		goto O
	}
	S = g
	V = U
	Q = 0
	W = h
	T = H
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	dK = 1
	hX = m.G0
	aP = hX - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = b + 48
	hY = 0
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[3])))
	if bs == hY {
		goto av
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[3]))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4]))) = h0 + -1
	Fn2197(m, bs)
	a = m.M
	at = bs
aw:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = -1
	dM = dK
	cf = at + 16
	dN = 0
ax:
	dO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dO + 4
	dP = 1
	bt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dN&dP != 0 {
		cg = dP
		goto ay
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+85))))
	cg = int32(uint32(h2&64) >> 6)
ay:
	dQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(cf))) = bt
	dR = dM + -1
	if dR != 0 {
		dM = dR
		cf = cf + 4
		dN = cg
		goto ax
	}
	if cg == 0 {
		bu = at
		goto Q
	}
	dS = *(*int32)(unsafe.Add(a, _consts[2]))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+3836)))
	dU = dT + 4
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ch = at + -8
	*(*int32)(unsafe.Add(a, uint32(dV))) = ch
	dW = at + -4
	h3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dV | h3&3
	dX = dS + 3824
	h4 = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = h4 + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = dT
	*(*int32)(unsafe.Add(a, uint32(dU))) = ch
	bu = at
Q:
	m.G0 = aP + 16
	if bu == 0 {
		gc = U
		gd = aN
		ge = h
		gf = H
		goto ar
	}
	g = bu
	goto z
aA:
	hV = *(*int32)(unsafe.Add(a, _consts[1]))
	hW = Fn1132(m, hV)
	a = m.M
	cQ = 0
	goto y
an:
	af = 0
	I = l2
	J = l3
	K = bG
	L = bH
	N = bI
	O = bJ
	l = af
	n = af
	o = af
	p = af
	R = af
	q = af
	r = af
	P = af
	f = af
aB:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	switch cY + -48 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 52, 53, 54, 55, 56, 57, 58:
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	case 8:
		goto aE
	case 24:
		goto aF
	case 35:
		goto aG
	case 47:
		goto aH
	case 48:
		goto aI
	case 49:
		goto aJ
	case 50:
		goto aK
	case 51:
		goto aL
	case 59:
		goto aM
	case 60:
		goto aN
	default:
	}
	if cY != 65535 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	j = 0
	k = f
	goto c
aO:
	b6 = s
	aL = t
	bn = u
	dm = v
	b7 = w
	aM = x
	ag = y
	aj = z
	ak = A
	al = B
	dn = C
	do = D
	dp = E
	dq = F
	h = G
	goto ao
d:
	hv = Fn4953(m, b+184)
	a = m.M
	if hv != 0 {
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		l = y
		n = z
		o = A
		p = B
		R = C
		q = D
		r = E
		P = F
		f = G
		goto aB
	}
	goto aO
aP:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hu
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = f
	goto d
aE:
	X = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if X != 0 {
		goto aQ
	}
	Fn2365(m, f)
	a = m.M
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = 0
	goto d
aG:
	da = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if da != 0 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = da
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	if l1 == 0 {
		goto aR
	}
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = l1
	D = q
	E = r
	F = P
	G = f
	goto d
aF:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ai = hi
	bK = l
	a5 = n
	a6 = o
	aI = p
	bL = q
	aJ = r
aS:
	as = *(*int32)(unsafe.Add(a, uint32(ai)))
	if as == 0 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = bK
		z = a5
		A = a6
		B = aI
		C = R
		D = bL
		E = aJ
		F = P
		G = f
		goto d
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+12))))
	if hj&8 == 0 {
		c4 = bL
		c5 = aJ
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if bM < 0 {
		goto aU
	}
	if bM < aJ {
		goto aV
	}
	c3 = bM
aW:
	c4 = 1
	c5 = c3
aT:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if a7 == 0 {
		a9 = bN
		ba = a7
		goto B
	}
	if a7 != bN&255 {
		a9 = bN
		ba = a7
		goto B
	}
	bO = as + 1
	bP = 16964253
aX:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if a8 == 0 {
		a9 = bQ
		ba = a8
		goto B
	}
	c6 = 1
	if a8 == bQ&255 {
		bO = bO + c6
		bP = bP + c6
		goto aX
	}
	a9 = bQ
	ba = a8
B:
	if ba-a9&255 != 0 {
		goto aY
	}
	bZ = ai
	b0 = a6
	b1 = aI
R:
	ai = ai + 20
	bK = bK + 1
	a5 = bZ
	a6 = b0
	aI = b1
	bL = c4
	aJ = c5
	goto aS
aL:
	if l1 == 0 {
		goto aZ
	}
	hd = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hd
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[0]))
	hg = Fn4103(m, hf, 16960252, b+160)
	a = m.M
	j = he
	k = f
	goto c
aK:
	if l1 == 0 {
		goto a0
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g7
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ha = Fn4103(m, g9, 16960252, b+144)
	a = m.M
	j = g8
	k = f
	goto c
aJ:
	if l1 == 0 {
		goto a1
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g1
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	g4 = Fn4103(m, g3, 16960252, b+128)
	a = m.M
	j = g2
	k = f
	goto c
aI:
	if l1 == 0 {
		goto a2
	}
	gV = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gV
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	gY = Fn4103(m, gX, 16960252, b+112)
	a = m.M
	j = gW
	k = f
	goto c
aC:
	gT = *(*int32)(unsafe.Add(a, uint32(b+232)))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if int32(uint32(gT)>>17)&1 != 0 {
		goto a3
	}
	cZ = gU
a4:
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = cZ
	G = f
	goto d
aD:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = gS
	G = f
	goto d
aN:
	if l1 == 0 {
		goto a5
	}
	gN = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gN
	gO = 0
	gP = *(*int32)(unsafe.Add(a, _consts[0]))
	gQ = Fn4103(m, gP, 16960252, b+96)
	a = m.M
	j = gO
	k = f
	goto c
aM:
	if l1 == 0 {
		goto a6
	}
	gI = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	gL = Fn4103(m, gK, 16960252, b+80)
	a = m.M
	j = gJ
	k = f
	goto c
aH:
	if l1 == 0 {
		goto aP
	}
	gE = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gE
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[0]))
	gH = Fn4103(m, gG, 16960252, b+64)
	a = m.M
	j = gF
	k = f
	goto c
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = gM
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = f
	goto d
a5:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = I
	t = gR
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = f
	goto d
a3:
	cZ = P
	goto a4
a2:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 0 < c0 {
		s = I
		t = J
		u = K
		v = L
		w = c0
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, g0, 16908182)
	a = m.M
	j = gZ
	k = f
	goto c
a1:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 0 < c1 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = c1
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, g6, 16908215)
	a = m.M
	j = g5
	k = f
	goto c
a0:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 0 < c2 {
		s = I
		t = J
		u = K
		v = c2
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, hc, 16908150)
	a = m.M
	j = hb
	k = f
	goto c
aZ:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = I
	t = J
	u = hh
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = f
	goto d
aU:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, hl, 16908911)
	a = m.M
	j = hk
	k = f
	goto c
aV:
	c3 = aJ
	goto aW
aY:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bb == 0 {
		bd = bR
		be = bb
		goto C
	}
	if bb != bR&255 {
		bd = bR
		be = bb
		goto C
	}
	bS = as + 1
	bT = 16964272
a7:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if bc == 0 {
		bd = bU
		be = bc
		goto C
	}
	c7 = 1
	if bc == bU&255 {
		bS = bS + c7
		bT = bT + c7
		goto a7
	}
	bd = bU
	be = bc
C:
	if be-bd&255 == 0 {
		bZ = a5
		b0 = ai
		b1 = aI
		goto R
	}
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bf == 0 {
		bh = bV
		bi = bf
		goto D
	}
	if bf != bV&255 {
		bh = bV
		bi = bf
		goto D
	}
	bW = as + 1
	bX = 16964287
a8:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if bg == 0 {
		bh = bY
		bi = bg
		goto D
	}
	c8 = 1
	if bg == bY&255 {
		bW = bW + c8
		bX = bX + c8
		goto a8
	}
	bh = bY
	bi = bg
D:
	if bi-bh&255 != 0 {
		goto a9
	}
	c9 = ai
ba:
	bZ = a5
	b0 = a6
	b1 = c9
	goto R
a9:
	c9 = aI
	goto ba
aR:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, hn, 16960183)
	a = m.M
	j = hm
	k = f
	goto c
aQ:
	if X&3 == 0 {
		aw = X
		goto g
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ho != 0 {
		goto bb
	}
	dl = X - X
bc:
	b5 = dl + 1
	bm = Fn2362(m, b5)
	a = m.M
	if bm == 0 {
		goto aA
	}
	if b5 == 0 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = bm
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+264))
	base.MemoryCopy(m, bm, ht, b5)
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = bm
	goto d
h:
	dl = aK - X
	goto bc
g:
	dc = aw + -5
	dd = aw + -4
bd:
	de = 4
	df = dc + de
	b3 = dd + de
	dg = *(*int32)(unsafe.Add(a, uint32(b3)))
	dh = -2139062144
	if (16843008-dg|dg)&dh == dh {
		dc = df
		dd = b3
		goto bd
	}
	di = df
	b4 = b3
be:
	dj = 1
	dk = di + dj
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if hs != 0 {
		di = dk
		b4 = b4 + dj
		goto be
	}
	aK = dk
	goto h
bb:
	bj = X + 1
	if bj&3 == 0 {
		aw = bj
		goto g
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if hp == 0 {
		aK = bj
		goto h
	}
	bk = X + 2
	if bk&3 == 0 {
		aw = bk
		goto g
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if hq == 0 {
		aK = bk
		goto h
	}
	db = 3
	bl = X + db
	if bl&db == 0 {
		aw = bl
		goto g
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if hr == 0 {
		aK = bl
		goto h
	}
	b2 = X + 4
	if b2&3 != 0 {
		aK = b2
		goto h
	}
	aw = b2
	goto g
ap:
	hx = *(*int32)(unsafe.Add(a, uint32(b+240)))
	if int32(uint32(hx)>>0)&1 == 0 {
		goto S
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b+240)))
	if int32(uint32(hy)>>1)&1 == 0 {
		goto S
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	hC = Fn4103(m, hB, 16909011, b)
	a = m.M
	j = hA
	k = h
	goto c
aq:
	Fn4116(m, dr, 17017237)
	a = m.M
	j = b8
	k = h
	goto c
S:
	if do&1 == 0 {
		goto T
	}
	if aM != 0 {
		goto bf
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, hE, 16954421)
	a = m.M
	j = hD
	k = h
	goto c
T:
	aN = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	hH = Fn12685(m, b9)
	a = m.M
	ds = Fn12676(m, b9, 46, hH+1)
	a = m.M
	if ds != 0 {
		goto bg
	}
	ca = b9
bh:
	dt = Fn12685(m, ca)
	a = m.M
	if -1 < dt {
		goto bi
	}
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, hJ, 16900328)
	a = m.M
	H = hI
bj:
	if H == 0 {
		j = aN
		k = h
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Y&3 == 0 {
		ax = Y
		goto i
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if hL != 0 {
		goto bk
	}
	dF = Y - Y
bl:
	ce = dF + 1
	U = Fn2362(m, ce)
	a = m.M
	if U != 0 {
		goto bm
	}
	hQ = *(*int32)(unsafe.Add(a, _consts[1]))
	hR = Fn1132(m, hQ)
	a = m.M
	dG = 0
	S = dG
	V = dG
	Q = aN
	W = h
	T = H
	goto e
bf:
	if dp < aM {
		goto T
	}
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, hG, 17030833)
	a = m.M
	j = hF
	k = h
	goto c
bg:
	ca = ds + 1
	goto bh
bi:
	du = 0
	hK = Fn3050(m, ca, dt, 1, du, du)
	a = m.M
	H = hK
	goto bj
bm:
	if ce == 0 {
		goto bn
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	base.MemoryCopy(m, U, hS, ce)
bn:
	if l4 != 0 {
		goto bo
	}
	am = dq
bp:
	if am != 0 {
		goto bq
	}
	dJ = 20217688
	goto P
j:
	dF = aO - Y
	goto bl
i:
	dw = ax + -5
	dx = ax + -4
br:
	dy = 4
	dz = dw + dy
	cc = dx + dy
	dA = *(*int32)(unsafe.Add(a, uint32(cc)))
	dB = -2139062144
	if (16843008-dA|dA)&dB == dB {
		dw = dz
		dx = cc
		goto br
	}
	dC = dz
	cd = cc
bs:
	dD = 1
	dE = dC + dD
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if hP != 0 {
		dC = dE
		cd = cd + dD
		goto bs
	}
	aO = dE
	goto j
bk:
	bo = Y + 1
	if bo&3 == 0 {
		ax = bo
		goto i
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if hM == 0 {
		aO = bo
		goto j
	}
	bp = Y + 2
	if bp&3 == 0 {
		ax = bp
		goto i
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hN == 0 {
		aO = bp
		goto j
	}
	dv = 3
	bq = Y + dv
	if bq&dv == 0 {
		ax = bq
		goto i
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if hO == 0 {
		aO = bq
		goto j
	}
	cb = Y + 4
	if cb&3 != 0 {
		aO = cb
		goto j
	}
	ax = cb
	goto i
bq:
	dH = 4
	hT = *(*int32)(unsafe.Add(a, uint32(am+dH)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT+87))))
	if hU&dH == 0 {
		dJ = am
		goto P
	}
	dI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dI {
		g = am
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dI + 1
	g = am
	goto z
bo:
	am = l4
	goto bp
bt:
	bu = 0
	goto Q
av:
	dL = Fn4222(m, 20216096, dK)
	a = m.M
	if dL != 0 {
		at = dL
		goto aw
	}
	goto bt
O:
	an = Fn2644(m, g)
	a = m.M
	if an == 0 {
		S = g
		V = U
		Q = aN
		W = h
		T = H
		goto e
	}
	if b6 != 0 {
		goto bu
	}
	ck = 20217284
bv:
	d3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if d3 < 1 {
		ao = ck
		goto E
	}
	ah = ck
	cl = 0
bw:
	ia = *(*int32)(unsafe.Add(a, uint32(g+16+cl<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(ia+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if cm == 0 {
		goto bx
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	if d4 < 1 {
		goto F
	}
	cn = cm + 16
	d5 = d4
by:
	ib = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ib == au {
		ay = ah
		goto k
	}
	d6 = d5 + -1
	if d6 == 0 {
		goto F
	}
	cn = cn + 4
	d5 = d6
	goto by
au:
	d0 = -1
	ci = g + 16
	d1 = dZ - dY
bz:
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == 0 {
		bv = d0
		goto A
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cj+85))))
	if h7&1 == 0 {
		goto bA
	}
	d2 = d1 + -1
	if d2 != 0 {
		ci = ci + 4
		d1 = d2
		goto bz
	}
	bv = 0
	goto A
bA:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h5
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cj
	h8 = *(*int32)(unsafe.Add(a, _consts[16]))
	h9 = Fn4103(m, h8, 16985824, aQ)
	a = m.M
	bv = d0
	goto A
bu:
	ck = b6
	goto bv
bB:
	if ao == 0 {
		S = g
		V = U
		Q = aN
		W = h
		T = H
		goto e
	}
	ed = 0
	ig = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig+84)))
	if ih < ed {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	ii = *(*int32)(unsafe.Add(a, _consts[16]))
	ij = Fn4103(m, ii, 17022141, b+16)
	a = m.M
	S = g
	V = U
	Q = ed
	W = h
	T = H
	goto e
E:
	goto bB
bD:
	ao = ay
	goto E
k:
	ec = cl + 1
	if ec != d3 {
		ah = ay
		cl = ec
		goto bw
	}
	goto bD
F:
	cp = *(*int32)(unsafe.Add(a, uint32(au+172)))
	if cp == 0 {
		goto bE
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if d8 < 1 {
		goto G
	}
	cq = cp + 16
	d9 = d8
bF:
	ic = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ic == ah {
		goto U
	}
	ea = d9 + -1
	if ea == 0 {
		goto G
	}
	cq = cq + 4
	d9 = ea
	goto bF
bx:
	co = ah
bG:
	if co == au {
		ay = ah
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(co+128)))
	if d7 != 0 {
		co = d7
		goto bG
	}
	if au == 20217688 {
		ay = ah
		goto k
	}
	goto F
U:
	ay = au
	goto k
G:
	id = 0
	ie = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, ie, 16842600)
	a = m.M
	ao = id
	goto E
bE:
	cr = au
bH:
	if cr == ah {
		goto U
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cr+128)))
	if eb != 0 {
		cr = eb
		goto bH
	}
	if ah == 20217688 {
		ay = au
		goto k
	}
	goto G
bC:
	ee = *(*int32)(unsafe.Add(a, uint32(ao+156)))
	if ee == 0 {
		goto bI
	}
	ik = *(*int32)(unsafe.Add(a, _consts[17]))
	if ee != ik {
		il = 0
		im = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, im, 17016819)
		a = m.M
		S = g
		V = U
		Q = il
		W = h
		T = H
		goto e
	}
bI:
	if aM == 0 {
		ap = b7
		bw = b7
		goto H
	}
	in = *(*int32)(unsafe.Add(a, uint32(an+16)))
	ef = 15
	eg = -16
	cs = (in + ef) & eg
	eh = cs + (aM+ef)&eg
	io = *(*int32)(unsafe.Add(a, uint32(an+20)))
	if io == 0 {
		ap = cs
		bw = eh
		goto H
	}
	ip = *(*int32)(unsafe.Add(a, uint32(an+84)))
	if (ip|bn)&8388608 != 0 {
		ap = cs
		bw = eh
		goto H
	}
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ir, 17019026)
	a = m.M
	S = g
	V = U
	Q = iq
	W = h
	T = H
	goto e
H:
	if bw != 0 {
		ei = bw
		goto bJ
	}
	is = *(*int32)(unsafe.Add(a, uint32(an+16)))
	ei = is
bJ:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ej
	ct = b + 180
	it = m.G0
	az = it - 32
	m.G0 = az
	if aj != 0 {
		goto bK
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = ek
	aR = ek
o:
	m.G0 = az + 32
	if aR < 0 {
		S = g
		V = U
		Q = ej
		W = h
		T = H
		goto e
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = em
	cu = b + 176
	iE = m.G0
	aA = iE - 32
	m.G0 = aA
	if ak != 0 {
		goto bL
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = en
	aS = en
p:
	m.G0 = aA + 32
	if aS < 0 {
		S = g
		V = U
		Q = em
		W = h
		T = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cv = b + 172
	iP = m.G0
	aB = iP - 32
	m.G0 = aB
	if al != 0 {
		goto bM
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = ep
	aT = ep
q:
	m.G0 = aB + 32
	if 0 <= aT {
		goto bN
	}
	S = g
	V = U
	Q = 0
	W = h
	T = H
	goto e
bK:
	iu = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if iu != 19 {
		iv = *(*int32)(unsafe.Add(a, uint32(aj)))
		*(*int32)(unsafe.Add(a, uint32(az)+16)) = iv
		iw = *(*int32)(unsafe.Add(a, _consts[0]))
		ix = Fn4103(m, iw, 16972109, az+16)
		a = m.M
		aR = -1
		goto o
	}
	el = -1
	iy = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	switch iy + el {
	case 0:
		goto bO
	default:
	case 8:
		goto bP
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(az))) = iB
	iC = *(*int32)(unsafe.Add(a, _consts[0]))
	iD = Fn4103(m, iC, 17036840, az)
	a = m.M
	aR = el
	goto o
bP:
	iA = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = iA + ap
	aR = 0
	goto o
bO:
	iz = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = iz
	aR = 0
	goto o
bL:
	iF = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if iF != 19 {
		iG = *(*int32)(unsafe.Add(a, uint32(ak)))
		*(*int32)(unsafe.Add(a, uint32(aA)+16)) = iG
		iH = *(*int32)(unsafe.Add(a, _consts[0]))
		iI = Fn4103(m, iH, 16972109, aA+16)
		a = m.M
		aS = -1
		goto p
	}
	eo = -1
	iJ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	switch iJ + eo {
	case 0:
		goto bQ
	default:
	case 8:
		goto bR
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = iM
	iN = *(*int32)(unsafe.Add(a, _consts[0]))
	iO = Fn4103(m, iN, 17036840, aA)
	a = m.M
	aS = eo
	goto p
bR:
	iL = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = iL + ap
	aS = 0
	goto p
bQ:
	iK = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = iK
	aS = 0
	goto p
bN:
	i0 = *(*int32)(unsafe.Add(a, uint32(ao+152)))
	c = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, ao, ag)
	a = m.M
	if c != 0 {
		goto bS
	}
	S = g
	V = U
	Q = 0
	W = h
	T = H
	goto e
bM:
	iQ = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if iQ != 19 {
		iR = *(*int32)(unsafe.Add(a, uint32(al)))
		*(*int32)(unsafe.Add(a, uint32(aB)+16)) = iR
		iS = *(*int32)(unsafe.Add(a, _consts[0]))
		iT = Fn4103(m, iS, 16972109, aB+16)
		a = m.M
		aT = -1
		goto q
	}
	eq = -1
	iU = *(*int32)(unsafe.Add(a, uint32(al+12)))
	switch iU + eq {
	case 0:
		goto bT
	default:
	case 8:
		goto bU
	}
	iX = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = iX
	iY = *(*int32)(unsafe.Add(a, _consts[0]))
	iZ = Fn4103(m, iY, 17036840, aB)
	a = m.M
	aT = eq
	goto q
bU:
	iW = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = iW + ap
	aT = 0
	goto q
bT:
	iV = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = iV
	aT = 0
	goto q
bS:
	*(*int32)(unsafe.Add(a, uint32(c+84))) = bn | 512
	if aL == 0 {
		goto V
	}
	er = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < er {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = er + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = c + 424
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 372
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 384
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 228
	*(*int32)(unsafe.Add(a, uint32(c+40))) = c + 212
	*(*int32)(unsafe.Add(a, uint32(c+448))) = aL
	es = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < es {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = es + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c+128))) = an
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if i1&2 == 0 {
		goto W
	}
	i2 = Fn4217(m, g)
	a = m.M
	if i2 == 0 {
		goto X
	}
	et = g + -8
	cw = *(*int32)(unsafe.Add(a, uint32(et)))
	if cw == 0 {
		goto X
	}
	eu = -4
	cx = g + eu
	i3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	ev = i3 & eu
	*(*int32)(unsafe.Add(a, uint32(ev))) = cw
	ew = cw + 4
	i4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = i4&3 | ev
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(et))) = i5
	i6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ex = i6 + 3824
	i7 = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = i7 + -1
	i8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = i8 & 1
X:
	i9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i9 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1342177280
W:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = h
	*(*int32)(unsafe.Add(a, uint32(c+168))) = g
	ey = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ey {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ey + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(c+432))) = H
	*(*int32)(unsafe.Add(a, uint32(c+440))) = H
	*(*int32)(unsafe.Add(a, uint32(c+456))) = dn
	*(*int32)(unsafe.Add(a, uint32(c+452))) = U
	*(*int32)(unsafe.Add(a, uint32(c+12))) = U
	*(*int32)(unsafe.Add(a, uint32(c+20))) = dm
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ei
	if l1 == 0 {
		ez = l0
		goto bX
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ez = ja
bX:
	bx = b + 249
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	jc = jb & 254
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(b+184)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = ez
	je = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	jf = je & 253
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(jf)
	jg = Fn4953(m, b+184)
	a = m.M
	if jg == 0 {
		goto Y
	}
	if 0 < ag {
		goto Z
	}
bY:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	switch cy + -48 {
	case 0, 1, 8:
		goto I
	case 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto bZ
	case 24:
		goto b0
	default:
	}
	if cy == 65535 {
		cQ = c
		goto y
	}
bZ:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch cy&65535 + -5 {
	case 0:
		d = 376
		goto a
	case 1:
		goto b1
	case 2:
		goto b2
	case 3:
		goto b3
	case 4:
		goto b4
	case 5:
		goto b5
	case 6:
		goto b6
	case 7:
		goto b7
	case 8:
		goto b8
	case 9:
		goto b9
	case 10:
		goto ca
	case 11:
		goto cb
	case 12:
		goto cc
	case 13:
		goto cd
	case 14:
		goto ce
	case 15:
		goto cf
	case 16:
		goto cg
	case 17:
		goto ch
	case 18:
		goto ci
	case 19:
		goto cj
	case 20:
		goto ck
	case 21:
		goto cl
	case 22:
		goto cm
	case 23:
		goto cn
	case 24:
		goto co
	case 25:
		goto cp
	case 26:
		goto cq
	case 27:
		goto cr
	case 28:
		goto cs
	case 29:
		goto ct
	case 30:
		goto cu
	case 31:
		goto cv
	case 32:
		goto cw
	case 33:
		goto cx
	case 34:
		goto cy
	case 35:
		goto cz
	case 36:
		goto cA
	case 37:
		goto cB
	case 38:
		goto cC
	case 39:
		goto cD
	case 40:
		goto cE
	case 41:
		goto cF
	case 42:
		goto cG
	case 43:
		goto cH
	case 44:
		goto cI
	case 45:
		goto cJ
	case 46:
		goto cK
	case 47:
		goto cL
	case 48:
		goto cM
	case 49:
		goto cN
	case 50:
		goto cO
	case 51:
		goto cP
	case 52:
		goto cQ
	case 53:
		goto cR
	case 54:
		goto cS
	case 55:
		goto cT
	case 56:
		goto cU
	case 57:
		goto cV
	case 58:
		goto cW
	case 59:
		goto cX
	case 60:
		goto cY
	case 61:
		goto cZ
	case 62:
		goto c0
	case 63:
		goto c1
	case 64:
		goto c2
	case 65:
		goto c3
	case 66:
		goto c4
	case 67:
		goto c5
	case 68:
		goto c6
	case 69:
		goto c7
	case 70:
		goto c8
	case 71:
		goto c9
	case 72:
		goto da
	case 73:
		goto db
	case 74:
		goto dc
	case 75:
		goto dd
	case 76:
		goto de
	case 77:
		goto df
	default:
	case 83:
		goto dg
	case 84:
		goto dh
	case 85:
		goto di
	case 86:
		goto dj
	}
I:
	jC = Fn4953(m, b+184)
	a = m.M
	if jC != 0 {
		goto bY
	}
Y:
	eX = c + 24
	j3 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if j3 != 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = 1167
dk:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j4
	eY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c+104))) = eY
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c+144))) = j5
	Z = 0
	j6 = m.G0
	eZ = j6 - 16
	m.G0 = eZ
	j7 = Fn2667(m, c, 1, Z)
	a = m.M
	if j7 == Z {
		goto dl
	}
	cB = -1
aa:
	m.G0 = eZ + 16
	if cB < 0 {
		ac = Z
		ad = c
		goto f
	}
	kc = m.G0
	i = kc - 64
	m.G0 = i
	e6 = 1
	kd = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if kd != 135 {
		aC = e6
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cC = *(*int32)(unsafe.Add(a, uint32(c+128)))
	if cC == 0 {
		goto ab
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	if e7 <= aq {
		goto ab
	}
	e8 = 12
	ke = *(*int32)(unsafe.Add(a, uint32(cC+e8)))
	kf = *(*int32)(unsafe.Add(a, uint32(c+e8)))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = kf
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ke
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e7
	kg = 0
	kh = *(*int32)(unsafe.Add(a, _consts[16]))
	ki = Fn4103(m, kh, 17033386, i+48)
	a = m.M
	aC = kg
l:
	m.G0 = i + 64
	if aC == 0 {
		ac = Z
		ad = c
		goto f
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if kv&2 == 0 {
		goto dm
	}
	kw = *(*int32)(unsafe.Add(a, _consts[2]))
	kx = *(*int32)(unsafe.Add(a, uint32(c+180)))
	fc = kx + -1
	cD = kw + fc*28
	fd = cD + 91548
	if 10 < uint32(fc) {
		goto dn
	}
	fe = cD + 97240
do:
	ky = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[18])))
	if ky == c {
		goto dp
	}
	ff = fe
dq:
	fg = ff + 16
dr:
	aa = *(*int32)(unsafe.Add(a, uint32(fg)))
	aV = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if aV == 0 {
		fx = eY
		goto ds
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aV == 0 {
		goto m
	}
	fi = Fn12692(m, fh, 46)
	a = m.M
	if fi != 0 {
		goto dt
	}
	cE = fh
du:
	fj = Fn12685(m, cE)
	a = m.M
	kz = Fn12687(m, aV, cE, fj)
	a = m.M
	if kz != 0 {
		goto m
	}
	fk = 40
	fl = aV + fj
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if kA != fk {
		goto m
	}
	aW = fl
	fm = fk
dv:
	fn = fm & 255
	switch fn {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto r
	case 10:
		goto dw
	default:
	}
	if fn != 41 {
		goto r
	}
	kB = Fn12687(m, aW, 17063343, 6)
	a = m.M
	if kB != 0 {
		goto r
	}
	fo = aW + 6
	if fo != 0 {
		cF = fo
		goto dx
	}
m:
	cF = aV
dx:
	fq = Fn12685(m, cF)
	a = m.M
	if -1 < fq {
		goto dy
	}
	kE = 0
	kF = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, kF, 16900328)
	a = m.M
	ar = kE
dz:
	if ar == 0 {
		ac = Z
		ad = c
		goto f
	}
	kH = 20278032
	cG = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(cG+87))))
	if kI&32 != 0 {
		goto dA
	}
	if cG == 20193232 {
		goto dB
	}
	kJ = Fn2627(m, cG, 20193232)
	a = m.M
	if kJ == 0 {
		goto dC
	}
dB:
	kK = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, kK, 16792923)
	a = m.M
	cH = -1
ac:
	fu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fu {
		goto ad
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fv
	if fv != 0 {
		goto ad
	}
	Fn2144(m, ar)
	a = m.M
ad:
	fw = 0
	if cH < fw {
		cR = fw
		goto x
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fx = kM
ds:
	if fx == 0 {
		goto dD
	}
	cI = 20282104
	kN = m.G0
	aX = kN - 16
	m.G0 = aX
	kO = *(*int32)(unsafe.Add(a, _consts[19]))
	if kO != 20225472 {
		goto dE
	}
	fy = *(*int32)(unsafe.Add(a, _consts[20]))
	if fy != -1 {
		fH = fy
		goto ae
	}
dE:
	fz = Fn2165(m, cI)
	a = m.M
	if fz != -1 {
		fH = fz
		goto ae
	}
	aD = Fn4125(m)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	fA = *(*int32)(unsafe.Add(a, _consts[16]))
	if kP == fA {
		goto dF
	}
	Fn4105(m, aD)
	a = m.M
	aY = -1
s:
	m.G0 = aX + 16
	if aY < 0 {
		cR = 0
		goto x
	}
dD:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kU == 0 {
		goto dG
	}
	cK = 20277936
	kV = m.G0
	aZ = kV - 16
	m.G0 = aZ
	kW = *(*int32)(unsafe.Add(a, _consts[21]))
	if kW != 20225472 {
		goto dH
	}
	fI = *(*int32)(unsafe.Add(a, _consts[22]))
	if fI != -1 {
		fR = fI
		goto af
	}
dH:
	fJ = Fn2165(m, cK)
	a = m.M
	if fJ != -1 {
		fR = fJ
		goto af
	}
	aE = Fn4125(m)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	fK = *(*int32)(unsafe.Add(a, _consts[16]))
	if kX == fK {
		goto dI
	}
	Fn4105(m, aE)
	a = m.M
	a0 = -1
t:
	m.G0 = aZ + 16
	if a0 < 0 {
		cR = 0
		goto x
	}
dG:
	cM = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if cM == 20193232 {
		goto J
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cM+84)))
	if k2&536870912 != 0 {
		goto J
	}
	k3 = Fn2627(m, cM, 20193232)
	a = m.M
	if k3 != 0 {
		goto J
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	fS = -1
dJ:
	if fS != 0 {
		ac = Z
		ad = c
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	k5 = Fn12685(m, aF)
	a = m.M
	fT = Fn12676(m, aF, 46, k5+1)
	a = m.M
	if fT == 0 {
		goto dK
	}
	cN = fT - aF
	if -1 < cN {
		goto dL
	}
	k6 = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, k7, 16907809)
	a = m.M
	ab = k6
K:
	if ab == 0 {
		ac = Z
		ad = c
		goto f
	}
	lb = 20279936
	cO = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(cO+87))))
	if lc&32 != 0 {
		goto dM
	}
	if cO == 20193232 {
		goto dN
	}
	ld = Fn2627(m, cO, 20193232)
	a = m.M
	if ld == 0 {
		goto dO
	}
dN:
	le = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, le, 16792923)
	a = m.M
ag:
	fX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fX {
		ac = Z
		ad = c
		goto f
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fY
	if fY != 0 {
		ac = Z
		ad = c
		goto f
	}
	Fn2144(m, ab)
	a = m.M
	ac = Z
	ad = c
	goto f
Z:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	switch cz + -48 {
	case 0, 1, 8:
		goto u
	case 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto dP
	case 24:
		goto dQ
	default:
	}
	if cz == 65535 {
		cQ = c
		goto y
	}
dP:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch cz&65535 + -5 {
	case 0:
		e = 376
		goto b
	case 1:
		goto dR
	case 2:
		goto dS
	case 3:
		goto dT
	case 4:
		goto dU
	case 5:
		goto dV
	case 6:
		goto dW
	case 7:
		goto dX
	case 8:
		goto dY
	case 9:
		goto dZ
	case 10:
		goto d0
	case 11:
		goto d1
	case 12:
		goto d2
	case 13:
		goto d3
	case 14:
		goto d4
	case 15:
		goto d5
	case 16:
		goto d6
	case 17:
		goto d7
	case 18:
		goto d8
	case 19:
		goto d9
	case 20:
		goto ea
	case 21:
		goto eb
	case 22:
		goto ec
	case 23:
		goto ed
	case 24:
		goto ee
	case 25:
		goto ef
	case 26:
		goto eg
	case 27:
		goto eh
	case 28:
		goto ei
	case 29:
		goto ej
	case 30:
		goto ek
	case 31:
		goto el
	case 32:
		goto em
	case 33:
		goto en
	case 34:
		goto eo
	case 35:
		goto ep
	case 36:
		goto eq
	case 37:
		goto er
	case 38:
		goto es
	case 39:
		goto et
	case 40:
		goto eu
	case 41:
		goto ev
	case 42:
		goto ew
	case 43:
		goto ex
	case 44:
		goto ey
	case 45:
		goto ez
	case 46:
		goto eA
	case 47:
		goto eB
	case 48:
		goto eC
	case 49:
		goto eD
	case 50:
		goto eE
	case 51:
		goto eF
	case 52:
		goto eG
	case 53:
		goto eH
	case 54:
		goto eI
	case 55:
		goto eJ
	case 56:
		goto eK
	case 57:
		goto eL
	case 58:
		goto eM
	case 59:
		goto eN
	case 60:
		goto eO
	case 61:
		goto eP
	case 62:
		goto eQ
	case 63:
		goto eR
	case 64:
		goto eS
	case 65:
		goto eT
	case 66:
		goto eU
	case 67:
		goto eV
	case 68:
		goto eW
	case 69:
		goto eX
	case 70:
		goto eY
	case 71:
		goto eZ
	case 72:
		goto e0
	case 73:
		goto e1
	case 74:
		goto e2
	case 75:
		goto e3
	case 76:
		goto e4
	case 77:
		goto e5
	default:
	case 83:
		goto e6
	case 84:
		goto e7
	case 85:
		goto e8
	case 86:
		goto e9
	}
u:
	j2 = Fn4953(m, b+184)
	a = m.M
	if j2 != 0 {
		goto Z
	}
	goto Y
b0:
	jh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh+20)))
	jj = m.G0
	by = jj - 16
	m.G0 = by
	eA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(eA+86))))
	if jk&128 != 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[16]))
	jn = Fn4103(m, jm, 16991835, by)
	a = m.M
	eB = jl
fb:
	m.G0 = by + 16
	eC = ji * ag
	if eC == 0 {
		goto fc
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	base.MemoryCopy(m, eB, jp, eC)
fc:
	jq = m.G0
	bz = jq - 16
	m.G0 = bz
	eD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eD+86))))
	if jr&128 != 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c
	js = 0
	jt = *(*int32)(unsafe.Add(a, _consts[16]))
	ju = Fn4103(m, jt, 16991835, bz)
	a = m.M
	eE = js
fe:
	m.G0 = bz + 16
	*(*int32)(unsafe.Add(a, uint32(c+120))) = eE
	jw = m.G0
	bA = jw - 16
	m.G0 = bA
	jx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+86))))
	if jy&128 != 0 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c
	jz = *(*int32)(unsafe.Add(a, _consts[16]))
	jA = Fn4103(m, jz, 16991835, bA)
	a = m.M
ff:
	m.G0 = bA + 16
	goto I
fa:
	jo = *(*int32)(unsafe.Add(a, uint32(eA+16)))
	eB = c + jo
	goto fb
fd:
	jv = *(*int32)(unsafe.Add(a, uint32(eD+16)))
	eE = c + jv
	goto fe
a:
	*(*int32)(unsafe.Add(a, uint32(c+d))) = jB
	goto I
dj:
	d = 372
	goto a
di:
	d = 380
	goto a
dh:
	d = 428
	goto a
dg:
	d = 424
	goto a
df:
	d = 200
	goto a
de:
	d = 224
	goto a
dd:
	d = 196
	goto a
dc:
	d = 220
	goto a
db:
	d = 216
	goto a
da:
	d = 212
	goto a
c9:
	d = 368
	goto a
c8:
	d = 364
	goto a
c7:
	d = 160
	goto a
c6:
	d = 124
	goto a
c5:
	d = 120
	goto a
c4:
	d = 92
	goto a
c3:
	d = 68
	goto a
c2:
	d = 76
	goto a
c1:
	d = 36
	goto a
c0:
	d = 100
	goto a
cZ:
	d = 44
	goto a
cY:
	d = 156
	goto a
cX:
	d = 116
	goto a
cW:
	d = 112
	goto a
cV:
	d = 108
	goto a
cU:
	d = 164
	goto a
cT:
	d = 148
	goto a
cS:
	d = 60
	goto a
cR:
	d = 72
	goto a
cQ:
	d = 32
	goto a
cP:
	d = 88
	goto a
cO:
	d = 140
	goto a
cN:
	d = 136
	goto a
cM:
	d = 188
	goto a
cL:
	d = 24
	goto a
cK:
	d = 96
	goto a
cJ:
	d = 64
	goto a
cI:
	d = 168
	goto a
cH:
	d = 128
	goto a
cG:
	d = 152
	goto a
cF:
	d = 392
	goto a
cE:
	d = 384
	goto a
cD:
	d = 396
	goto a
cC:
	d = 420
	goto a
cB:
	d = 416
	goto a
cA:
	d = 412
	goto a
cz:
	d = 388
	goto a
cy:
	d = 404
	goto a
cx:
	d = 284
	goto a
cw:
	d = 348
	goto a
cv:
	d = 232
	goto a
cu:
	d = 276
	goto a
ct:
	d = 240
	goto a
cs:
	d = 248
	goto a
cr:
	d = 256
	goto a
cq:
	d = 288
	goto a
cp:
	d = 252
	goto a
co:
	d = 236
	goto a
cn:
	d = 272
	goto a
cm:
	d = 268
	goto a
cl:
	d = 292
	goto a
ck:
	d = 336
	goto a
cj:
	d = 356
	goto a
ci:
	d = 308
	goto a
ch:
	d = 328
	goto a
cg:
	d = 316
	goto a
cf:
	d = 320
	goto a
ce:
	d = 340
	goto a
cd:
	d = 312
	goto a
cc:
	d = 324
	goto a
cb:
	d = 352
	goto a
ca:
	d = 332
	goto a
b9:
	d = 304
	goto a
b8:
	d = 360
	goto a
b7:
	d = 344
	goto a
b6:
	d = 300
	goto a
b5:
	d = 244
	goto a
b4:
	d = 264
	goto a
b3:
	d = 280
	goto a
b2:
	d = 228
	goto a
b1:
	d = 260
	goto a
dQ:
	jD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD+20)))
	jF = m.G0
	bB = jF - 16
	m.G0 = bB
	eF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+86))))
	if jG&128 != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = c
	jH = 0
	jI = *(*int32)(unsafe.Add(a, _consts[16]))
	jJ = Fn4103(m, jI, 16991835, bB)
	a = m.M
	eG = jH
fh:
	m.G0 = bB + 16
	eH = jE * ag
	if eH == 0 {
		goto fi
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	base.MemoryCopy(m, eG, jL, eH)
fi:
	jM = m.G0
	bC = jM - 16
	m.G0 = bC
	eI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(eI+86))))
	if jN&128 != 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[16]))
	jQ = Fn4103(m, jP, 16991835, bC)
	a = m.M
	eJ = jO
fk:
	m.G0 = bC + 16
	*(*int32)(unsafe.Add(a, uint32(c+120))) = eJ
	jS = m.G0
	bD = jS - 16
	m.G0 = bD
	eK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(eK+86))))
	if jT&128 != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = c
	jU = 0
	jV = *(*int32)(unsafe.Add(a, _consts[16]))
	jW = Fn4103(m, jV, 16991835, bD)
	a = m.M
	aU = jU
fm:
	m.G0 = bD + 16
	if ag&1 != 0 {
		goto fn
	}
	eO = aU
	eP = ag
fo:
	if ag == 1 {
		goto u
	}
	av = eO + 28
	eQ = eP + 2
fp:
	eR = av + -16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS&8 == 0 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS & -9
	eT = av + -20
	jZ = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = jZ + ap
fq:
	eU = av + 4
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV&8 == 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV & -9
	j0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j0 + ap
fr:
	eW = eQ + -2
	if 2 < eW {
		av = av + 40
		eQ = eW
		goto fp
	}
	goto u
fg:
	jK = *(*int32)(unsafe.Add(a, uint32(eF+16)))
	eG = c + jK
	goto fh
fj:
	jR = *(*int32)(unsafe.Add(a, uint32(eI+16)))
	eJ = c + jR
	goto fk
fl:
	jX = *(*int32)(unsafe.Add(a, uint32(eK+16)))
	aU = c + jX
	goto fm
fn:
	eL = aU + 12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM&8 == 0 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM & -9
	eN = aU + 8
	jY = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = jY + ap
fs:
	eO = aU + 20
	eP = ag + -1
	goto fo
b:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = j1
	goto u
e9:
	e = 372
	goto b
e8:
	e = 380
	goto b
e7:
	e = 428
	goto b
e6:
	e = 424
	goto b
e5:
	e = 200
	goto b
e4:
	e = 224
	goto b
e3:
	e = 196
	goto b
e2:
	e = 220
	goto b
e1:
	e = 216
	goto b
e0:
	e = 212
	goto b
eZ:
	e = 368
	goto b
eY:
	e = 364
	goto b
eX:
	e = 160
	goto b
eW:
	e = 124
	goto b
eV:
	e = 120
	goto b
eU:
	e = 92
	goto b
eT:
	e = 68
	goto b
eS:
	e = 76
	goto b
eR:
	e = 36
	goto b
eQ:
	e = 100
	goto b
eP:
	e = 44
	goto b
eO:
	e = 156
	goto b
eN:
	e = 116
	goto b
eM:
	e = 112
	goto b
eL:
	e = 108
	goto b
eK:
	e = 164
	goto b
eJ:
	e = 148
	goto b
eI:
	e = 60
	goto b
eH:
	e = 72
	goto b
eG:
	e = 32
	goto b
eF:
	e = 88
	goto b
eE:
	e = 140
	goto b
eD:
	e = 136
	goto b
eC:
	e = 188
	goto b
eB:
	e = 24
	goto b
eA:
	e = 96
	goto b
ez:
	e = 64
	goto b
ey:
	e = 168
	goto b
ex:
	e = 128
	goto b
ew:
	e = 152
	goto b
ev:
	e = 392
	goto b
eu:
	e = 384
	goto b
et:
	e = 396
	goto b
es:
	e = 420
	goto b
er:
	e = 416
	goto b
eq:
	e = 412
	goto b
ep:
	e = 388
	goto b
eo:
	e = 404
	goto b
en:
	e = 284
	goto b
em:
	e = 348
	goto b
el:
	e = 232
	goto b
ek:
	e = 276
	goto b
ej:
	e = 240
	goto b
ei:
	e = 248
	goto b
eh:
	e = 256
	goto b
eg:
	e = 288
	goto b
ef:
	e = 252
	goto b
ee:
	e = 236
	goto b
ed:
	e = 272
	goto b
ec:
	e = 268
	goto b
eb:
	e = 292
	goto b
ea:
	e = 336
	goto b
d9:
	e = 356
	goto b
d8:
	e = 308
	goto b
d7:
	e = 328
	goto b
d6:
	e = 316
	goto b
d5:
	e = 320
	goto b
d4:
	e = 340
	goto b
d3:
	e = 312
	goto b
d2:
	e = 324
	goto b
d1:
	e = 352
	goto b
d0:
	e = 332
	goto b
dZ:
	e = 304
	goto b
dY:
	e = 360
	goto b
dX:
	e = 344
	goto b
dW:
	e = 300
	goto b
dV:
	e = 244
	goto b
dU:
	e = 264
	goto b
dT:
	e = 280
	goto b
dS:
	e = 228
	goto b
dR:
	e = 260
	goto b
dl:
	e0 = c + 84
	j8 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = j8 | 4096
	e1 = *(*int32)(unsafe.Add(a, uint32(c+168)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+8)))
	if e2 < 1 {
		goto ah
	}
	cA = e1 + 16
	e3 = e2
ft:
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	j9 = *(*int32)(unsafe.Add(a, uint32(e4+4)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9+84)))
	if -1 < ka {
		goto ai
	}
	kb = Fn2697(m, e4, c)
	a = m.M
	if 0 <= kb {
		goto ai
	}
	cB = -1
	goto aa
ah:
	cB = 0
	goto aa
ai:
	e5 = e3 + -1
	if e5 != 0 {
		cA = cA + 4
		e3 = e5
		goto ft
	}
	goto ah
ab:
	e9 = *(*int32)(unsafe.Add(a, uint32(c+104)))
	if !(e9+4 <= aq) {
		kj = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(i))) = e9
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = kj
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = aq
		kk = 0
		kl = *(*int32)(unsafe.Add(a, _consts[16]))
		km = Fn4103(m, kl, 17034349, i)
		a = m.M
		aC = kk
		goto l
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if !(fa+4 <= aq) {
		kn = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = fa
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = kn
		*(*int32)(unsafe.Add(a, uint32(i)+24)) = aq
		ko = 0
		kp = *(*int32)(unsafe.Add(a, _consts[16]))
		kq = Fn4103(m, kp, 17034421, i+16)
		a = m.M
		aC = ko
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if fb+4 <= aq {
		aC = e6
		goto l
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = fb
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = kr
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = aq
	ks = 0
	kt = *(*int32)(unsafe.Add(a, _consts[16]))
	ku = Fn4103(m, kt, 17034489, i+32)
	a = m.M
	aC = ks
	goto l
dm:
	fg = c + 132
	goto dr
dn:
	fe = fd
	goto do
dp:
	ff = fd
	goto dq
dt:
	cE = fi + 1
	goto du
r:
	fp = aW + 1
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	aW = fp
	fm = kD
	goto dv
dw:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(aW+1))))
	if kC == 10 {
		goto m
	}
	goto r
dy:
	fr = 0
	kG = Fn3050(m, cF, fq, 1, fr, fr)
	a = m.M
	ar = kG
	goto dz
dA:
	fs = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < fs {
		goto fu
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = fs + 1
fu:
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ft + 1
fv:
	kL = Fn1792(m, aa, kH, ar)
	a = m.M
	cH = kL
	goto ac
dC:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cH = -1
	goto ac
ae:
	kT = Fn1813(m, aa, cI, fH)
	a = m.M
	aY = kT
	goto s
dF:
	fB = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if fB != 20193232 {
		goto fw
	}
	fD = 17036955
	fE = fA
fx:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cI
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aD
	kS = Fn4103(m, fE, fD, aX)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fF {
		aY = -1
		goto s
	}
	cJ = -1
	fG = fF + cJ
	*(*int32)(unsafe.Add(a, uint32(aD))) = fG
	if fG != 0 {
		aY = cJ
		goto s
	}
	Fn2144(m, aD)
	a = m.M
	aY = cJ
	goto s
fw:
	kQ = Fn2627(m, fB, 20193232)
	a = m.M
	if kQ != 0 {
		goto fy
	}
	fC = 17036996
fz:
	kR = *(*int32)(unsafe.Add(a, _consts[16]))
	fD = fC
	fE = kR
	goto fx
fy:
	fC = 17036955
	goto fz
af:
	k1 = Fn1813(m, aa, cK, fR)
	a = m.M
	a0 = k1
	goto t
dI:
	fL = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if fL != 20193232 {
		goto fA
	}
	fN = 17036955
	fO = fK
fB:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cK
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aE
	k0 = Fn4103(m, fO, fN, aZ)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		a0 = -1
		goto t
	}
	cL = -1
	fQ = fP + cL
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		a0 = cL
		goto t
	}
	Fn2144(m, aE)
	a = m.M
	a0 = cL
	goto t
fA:
	kY = Fn2627(m, fL, 20193232)
	a = m.M
	if kY != 0 {
		goto fC
	}
	fM = 17036996
fD:
	kZ = *(*int32)(unsafe.Add(a, _consts[16]))
	fN = fM
	fO = kZ
	goto fB
fC:
	fM = 17036955
	goto fD
J:
	k4 = Fn1831(m, aa, 20279936)
	a = m.M
	fS = k4
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	lg = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[24]))
	f0 = b + 32
	lh = m.G0
	cP = lh - 16
	m.G0 = cP
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = f0
	a1 = Fn3064(m, 16913067, f0)
	a = m.M
	if a1 != 0 {
		goto fE
	}
L:
	m.G0 = cP + 16
	ac = lg
	ad = c
	goto f
dL:
	if aF != 0 {
		fU = 0
		k8 = Fn3050(m, aF, cN, 1, fU, fU)
		a = m.M
		ab = k8
		goto K
	}
	if cN == 0 {
		ab = 20275416
		goto K
	}
	k9 = 0
	la = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, la, 16907861)
	a = m.M
	ab = k9
	goto K
dM:
	fV = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < fV {
		goto fF
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = fV + 1
fF:
	fW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fW {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fW + 1
fG:
	lf = Fn1792(m, aa, lb, ab)
	a = m.M
	goto ag
dO:
	Fn4147(m, 16960634, 2799)
	a = m.M
	goto ag
fE:
	li = *(*int32)(unsafe.Add(a, _consts[26]))
	if fZ != 0 {
		goto fH
	}
	f1 = li
fI:
	f2 = 0
	bE = Fn3416(m, a1, f1, 1, f2, f2)
	a = m.M
	if bE != 0 {
		goto fJ
	}
M:
	f5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f5 {
		goto L
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f6
	if f6 != 0 {
		goto L
	}
	Fn2144(m, a1)
	a = m.M
	goto L
fJ:
	f3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f3 {
		goto M
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f4
	if f4 != 0 {
		goto M
	}
	Fn2144(m, bE)
	a = m.M
	goto M
fH:
	f1 = fZ
	goto fI
at:
	a2 = 0
	if Q == a2 {
		a3 = a2
		goto n
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gj {
		a3 = a2
		goto n
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gk
	if gk != 0 {
		a3 = a2
		goto n
	}
	Fn2144(m, Q)
	a = m.M
	a3 = a2
	goto n
}
func Fn2786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var eG, c, x, eH, eI, eJ, eK, eL, aJ, an, bp, y, z, eM, eN, U int32
	var bq, aK, eO, eP, eQ, eR, eS, J, eT, eU, eV, eW, aL, br, bs, bt int32
	var V, ao, bu, s, bv, bw, eX, aM, bx, by, eY, j, aN, eZ, K, e0 int32
	var e1, bz, aO, e2, W, L, e3, n, ap, e4, aP, bA, e5, e6, e7, bB int32
	var bC, aQ, bD, e8, e9, A, f, bE, bF, bG, bH, fa, fb, aR, fc, fd int32
	var bI, bJ, bK, aS, fe, ff, bL, bM, o, bN, p, bO, bP, bQ, bR, bS int32
	var fg, fh, aT, fi, fj, bT, bU, bV, bW, bX, fk, fl, aU, fm, fn, bY int32
	var bZ, b0, b1, b2, fo, b3, fp, b4, X, aV, aq, b5, B, C, fq, fr int32
	var Y, b6, aW, fs, ft, fu, fv, fw, N, fx, fy, fz, fA, aX, b7, b8 int32
	var b9, Z, ar, ca, t, cb, cc, fB, aY, cd, ce, fC, k, aZ, fD, O int32
	var fE, fF, cf, a0, fG, aa, P, fH, q, as, fI, a1, cg, fJ, fK, fL int32
	var ch, ci, a2, cj, fM, fN, D, E, ck, cl, cm, cn, co, fO, fP, a3 int32
	var fQ, fR, cp, cq, ab, fS, cr, fT, cs, d, e, ct, cu, fU, cv, fV int32
	var cw, cx, cy, cz, ac, cA, cB, i, fW, cC, cD, r, cE, cF, cG, cH int32
	var fX, at, au, fY, fZ, cI, Q, cJ, cK, cL, cM, a4, cN, f0, cO, f1 int32
	var a5, cP, F, f2, f3, av, aw, f4, f5, cQ, cR, a6, ad, cS, cT, cU int32
	var cV, cW, a7, cX, f6, cY, f7, ae, cZ, c0, a8, c1, c2, af, c3, c4 int32
	var c5, c6, a9, c7, c8, f8, c9, f9, ag, ga, ax, ay, gb, gc, da, G int32
	var db, ba, dc, dd, de, az, gd, ge, bb, df, dg, dh, di, dj, dk, bc int32
	var dl, gf, dm, gg, aA, dn, do, dp, dq, bd, dr, ds, dt, du, dv, dw int32
	var gh, gi, dx, ah, gj, gk, gl, dy, aB, gm, dz, gn, dA, dB, R, dC int32
	var gp, gq, ai, aC, dD, gr, gs, gt, H, gu, gv, gw, gx, gy, gz, gA int32
	var aD, dE, dF, u, dG, dH, aj, v, be, dI, dJ, dK, aE, aF, dL, bf int32
	var dM, bg, dN, dO, bh, dP, dQ, bi, dR, gB, dS, bj, dT, dU, S, g int32
	var h, w, dV, dW, bk, dX, dY, gC, gD, dZ, d0, d1, l, gE, gF, d2 int32
	var d3, ak, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bl, ef, eg int32
	var T, eh, ei, gG, al, gH, aG, aH, gI, gJ, ej, I, ek, bm, el, em int32
	var en, aI, gK, gL, bn, eo, ep, eq, er, es, et, bo, eu, gM, ev, gN int32
	var am, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eL, eR, e5, e6, e8, e9, fd, ff, fj, fn, fv, fJ, fK, fM, fN, fR
	_, _, _ = gh, gl, gz
	eG = m.G0
	c = eG - 160
	m.G0 = c
	if l1 < 2 {
		goto ah
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eH = *(*int32)(unsafe.Add(a, uint32(x+156)))
	if eH != 0 {
		goto ai
	}
	eI = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eI
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[16]))
	eL = Fn4103(m, eK, 16801473, c)
	a = m.M
	b = eJ
a:
	m.G0 = c + 160
	return b
b:
	w = Fn2703(m, l0, S)
	a = m.M
	if w != 0 {
		goto aj
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto r
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	if dW != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	bk = 0
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		b = bk
		goto a
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		b = bk
		goto a
	}
	Fn2144(m, h)
	a = m.M
	b = bk
	goto a
s:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dI + 1
ak:
	dJ = v + 16
	*(*int32)(unsafe.Add(a, uint32(dJ))) = be
	if aj < 1 {
		goto al
	}
	if aj == 1 {
		dP = 0
		goto am
	}
	dK = 20
	aE = d + dK
	aF = v + dK
	dL = 0
an:
	bf = *(*int32)(unsafe.Add(a, uint32(aE+-4)))
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	dN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = bg
	dO = 8
	bh = dL + 2
	if aj&2147483646 != bh {
		aE = aE + dO
		aF = aF + dO
		dL = bh
		goto an
	}
	if aj&1 == 0 {
		goto t
	}
	dP = bh
am:
	dQ = dP << 2
	bi = *(*int32)(unsafe.Add(a, uint32(d+16+dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dR + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(dJ+dQ+4))) = bi
t:
	bj = 0
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		S = bj
		g = r
		h = v
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		S = bj
		g = r
		h = v
		goto b
	}
	Fn2144(m, d)
	a = m.M
	S = bj
	g = r
	h = v
	goto b
ah:
	dy = Fn4353(m, 20287356)
	a = m.M
	if dy != 0 {
		R = dy
		goto ar
	}
	aB = 0
	gm = *(*int32)(unsafe.Add(a, _consts[1]))
	dz = *(*int32)(unsafe.Add(a, uint32(gm+88)))
	if dz == aB {
		dA = aB
		goto as
	}
	gn = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	dA = gn
as:
	if dA != 0 {
		b = aB
		goto a
	}
	dB = Fn4396(m, 20287356)
	a = m.M
	if dB == 0 {
		b = aB
		goto a
	}
	R = dB
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l0
	dC = c + 144
	gp = 0
	gq = m.G0
	ai = gq - 16
	m.G0 = ai
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == gp {
		goto at
	}
	H = Fn2166(m, R, 16785365)
	a = m.M
	if H != 0 {
		goto au
	}
	u = 0
f:
	m.G0 = ai + 16
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		b = u
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		b = u
		goto a
	}
	Fn2144(m, R)
	a = m.M
	b = u
	goto a
ai:
	aJ = 20278616
	an = c + 156
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(x+192)))
	z = bp + (y^2534827)&4095*12
	eM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	if eM != y {
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	if eN != aJ {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	if U != 0 {
		goto av
	}
	aK = 1
v:
	*(*int32)(unsafe.Add(a, uint32(an))) = aK
w:
	V = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if V == 1 {
		goto l
	}
	if V&1 == 0 {
		goto aw
	}
	ao = V & -2
	bu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bu {
		s = ao
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bu + 1
	s = ao
x:
	bv = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+136)))
	if bw != 0 {
		goto ax
	}
	j = s
	aN = bv
ay:
	eZ = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+85))))
	if e0&8 == eZ {
		goto az
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	bz = *(*int32)(unsafe.Add(a, uint32(j+e1)))
	if bz != 0 {
		goto aA
	}
az:
	aO = 0
	e2 = Fn850(m, K, j, aO, aO, aO)
	a = m.M
	f = e2
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto y
	}
	Fn2144(m, j)
	a = m.M
y:
	if f != 0 {
		goto aC
	}
	b = 0
	goto a
u:
	if y != 0 {
		J = y
		goto i
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(x+206))))
	if 999 < uint32(eO) {
		J = y
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, _consts[30]))
	if eP != 20225472 {
		J = y
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[31]))
	if 100 < eQ {
		J = y
		goto i
	}
	eR = Fn2617(m, bp, x)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(x+192)))
	J = eS
i:
	eT = Fn2632(m, x, aJ, an)
	a = m.M
	if -1 < eT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	goto w
av:
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(bq < 1073741824) {
		aK = U | 1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bq + 1
	aK = U
	goto v
aD:
	if J == 0 {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, _consts[30]))
	if eU != 20225472 {
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, _consts[31]))
	if 100 < eV {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29]))) = eW & -2
	aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < br {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = br + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27]))) = J
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28]))) = aJ
	bs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bt
	if bt != 0 {
		goto g
	}
	Fn2144(m, aL)
	a = m.M
g:
	goto w
m:
	ct = Fn4353(m, 20287356)
	a = m.M
	if ct != 0 {
		i = ct
		goto z
	}
	cu = 0
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = *(*int32)(unsafe.Add(a, uint32(fU+88)))
	if cv == cu {
		cw = cu
		goto aF
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = fV
aF:
	if cw != 0 {
		goto aG
	}
	cx = Fn4396(m, 20287356)
	a = m.M
	if cx != 0 {
		i = cx
		goto z
	}
aG:
	if d == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	ac = 0
	if e == ac {
		b = ac
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		b = ac
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		b = ac
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = ac
	goto a
l:
	b2 = 0
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*int32)(unsafe.Add(a, uint32(fo+88)))
	if b3 == b2 {
		b4 = b2
		goto aH
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	b4 = fp
aH:
	if b4 == 0 {
		goto aI
	}
	b = 0
	goto a
aw:
	if V == 0 {
		goto l
	}
	s = V
	goto x
ax:
	eX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, s, l0, eX)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto A
	}
	Fn2144(m, s)
	a = m.M
A:
	if aM == 0 {
		goto l
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	j = aM
	aN = eY
	goto ay
aA:
	W = 0
	L = m.T0[bz].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, W, W, W)
	a = m.M
	e3 = m.G0
	n = e3 - 64
	m.G0 = n
	ap = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if L != 0 {
		goto aJ
	}
	if ap == 0 {
		goto aK
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if e4 != 0 {
		A = 0
		goto c
	}
aK:
	aP = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == aP {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	e5 = Fn4108(m, K, bA, 16878702, n+16)
	a = m.M
	A = aP
c:
	m.G0 = n + 64
	f = A
	goto aB
aJ:
	if ap == 0 {
		A = L
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if e7 == 0 {
		A = L
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto B
	}
	Fn2144(m, L)
	a = m.M
B:
	aQ = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == aQ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = j
	e8 = Fn4133(m, K, bD, 16797469, n+48)
	a = m.M
	A = aQ
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	e6 = Fn4108(m, K, bA, 16878656, n)
	a = m.M
	A = aP
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = W
	e9 = Fn4133(m, K, bD, 16797426, n+32)
	a = m.M
	A = aQ
	goto c
aC:
	bG = 4
	bH = *(*int32)(unsafe.Add(a, uint32(f+bG)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if fa&bG != 0 {
		goto aN
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fb
	aR = 0
	fc = *(*int32)(unsafe.Add(a, _consts[16]))
	fd = Fn4103(m, fc, 17044392, c+80)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		b = aR
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		b = aR
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = aR
	goto a
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bK == 2 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bK
	aS = 0
	fe = *(*int32)(unsafe.Add(a, _consts[33]))
	ff = Fn4103(m, fe, 16937314, c+128)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		b = aS
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		b = aS
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = aS
	goto a
aO:
	o = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
aP:
	p = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bO + 1
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto C
	}
	Fn2144(m, f)
	a = m.M
C:
	bR = 4
	bS = *(*int32)(unsafe.Add(a, uint32(o+bR)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bS+87))))
	if fg&bR != 0 {
		goto aR
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fh
	aT = 0
	fi = *(*int32)(unsafe.Add(a, _consts[16]))
	fj = Fn4103(m, fi, 17044497, c+96)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto D
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto D
	}
	Fn2144(m, o)
	a = m.M
D:
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		b = aT
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		b = aT
		goto a
	}
	Fn2144(m, p)
	a = m.M
	b = aT
	goto a
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if fk&32 != 0 {
		d = o
		e = p
		goto m
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fl
	aU = 0
	fm = *(*int32)(unsafe.Add(a, _consts[16]))
	fn = Fn4103(m, fm, 17043247, c+112)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto E
	}
	Fn2144(m, o)
	a = m.M
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		b = aU
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		b = aU
		goto a
	}
	Fn2144(m, p)
	a = m.M
	b = aU
	goto a
aI:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = 20278580
	aq = c + 156
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(X+192)))
	C = b5 + (B^2534822)&4095*12
	fq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	if fq != B {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	if fr != aV {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	if Y != 0 {
		goto aS
	}
	aW = 1
G:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if Z == 1 {
		goto o
	}
	if Z&1 == 0 {
		goto aT
	}
	ar = Z & -2
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		t = ar
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca + 1
	t = ar
I:
	cb = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+136)))
	if cc != 0 {
		goto aU
	}
	k = t
	aZ = cb
aV:
	fD = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+85))))
	if fE&8 == fD {
		goto aW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	cf = *(*int32)(unsafe.Add(a, uint32(k+fF)))
	if cf != 0 {
		goto aX
	}
aW:
	a0 = 0
	fG = Fn850(m, O, k, a0, a0, a0)
	a = m.M
	E = fG
aY:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto J
	}
	Fn2144(m, k)
	a = m.M
J:
	if E != 0 {
		goto aZ
	}
	b = 0
	goto a
F:
	if B != 0 {
		N = B
		goto j
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(X+206))))
	if 999 < uint32(fs) {
		N = B
		goto j
	}
	ft = *(*int32)(unsafe.Add(a, _consts[34]))
	if ft != 20225472 {
		N = B
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, _consts[35]))
	if 100 < fu {
		N = B
		goto j
	}
	fv = Fn2617(m, b5, X)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(X+192)))
	N = fw
j:
	fx = Fn2632(m, X, aV, aq)
	a = m.M
	if -1 < fx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	goto H
aS:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if !(b6 < 1073741824) {
		aW = Y | 1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6 + 1
	aW = Y
	goto G
a0:
	if N == 0 {
		goto h
	}
	fy = *(*int32)(unsafe.Add(a, _consts[34]))
	if fy != 20225472 {
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, _consts[35]))
	if 100 < fz {
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29]))) = fA & -2
	aX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	b7 = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < b7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = b7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27]))) = N
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28]))) = aV
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = b9
	if b9 != 0 {
		goto h
	}
	Fn2144(m, aX)
	a = m.M
h:
	goto H
o:
	ab = 0
	fS = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(fS+88)))
	if cr == ab {
		cs = ab
		goto a2
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = fT
a2:
	if cs != 0 {
		b = ab
		goto a
	}
	d = ab
	e = ab
	goto m
aT:
	if Z == 0 {
		goto o
	}
	t = Z
	goto I
aU:
	fB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, t, l0, fB)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto K
	}
	Fn2144(m, t)
	a = m.M
K:
	if aY == 0 {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	k = aY
	aZ = fC
	goto aV
aX:
	aa = 0
	P = m.T0[cf].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, aa, aa, aa)
	a = m.M
	fH = m.G0
	q = fH - 64
	m.G0 = q
	as = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if P != 0 {
		goto a3
	}
	if as == 0 {
		goto a4
	}
	fI = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if fI != 0 {
		D = 0
		goto d
	}
a4:
	a1 = 0
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == a1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	fJ = Fn4108(m, O, cg, 16878702, q+16)
	a = m.M
	D = a1
d:
	m.G0 = q + 64
	E = D
	goto aY
a3:
	if as == 0 {
		D = P
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if fL == 0 {
		D = P
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto L
	}
	Fn2144(m, P)
	a = m.M
L:
	a2 = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == a2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = k
	fM = Fn4133(m, O, cj, 16797469, q+48)
	a = m.M
	D = a2
	goto d
a5:
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	fK = Fn4108(m, O, cg, 16878656, q)
	a = m.M
	D = a1
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aa
	fN = Fn4133(m, O, cj, 16797426, q+32)
	a = m.M
	D = a2
	goto d
aZ:
	cm = 0
	cn = 4
	co = *(*int32)(unsafe.Add(a, uint32(E+cn)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(co+87))))
	if fO&cn != cm {
		d = E
		e = cm
		goto m
	}
	fP = *(*int32)(unsafe.Add(a, uint32(co+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fP
	a3 = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[16]))
	fR = Fn4103(m, fQ, 17044446, c+64)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		b = a3
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		b = a3
		goto a
	}
	Fn2144(m, E)
	a = m.M
	b = a3
	goto a
z:
	if e == 0 {
		goto p
	}
	fW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if fW != 0 {
		goto a7
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	r = Fn2167(m, i, 20280148)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto M
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto M
	}
	Fn2144(m, i)
	a = m.M
M:
	if r != 0 {
		goto a8
	}
	if d != 0 {
		goto a9
	}
	b = 0
	goto a
a7:
	if d == 0 {
		goto ba
	}
	af = Fn2167(m, i, 20280180)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto N
	}
	Fn2144(m, i)
	a = m.M
N:
	if af != 0 {
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	if c6 != 0 {
		goto O
	}
	Fn2144(m, d)
	a = m.M
O:
	a9 = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		b = a9
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		b = a9
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = a9
	goto a
a8:
	if d != 0 {
		goto bc
	}
	fX = 0
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	if au == fX {
		goto bd
	}
	fY = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3]))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4]))) = fZ + -1
	Fn2197(m, au)
	a = m.M
	Q = au
be:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = -1
	base.MemoryFill(m, Q+16, int32(0), int32(4))
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+3836)))
	cL = cK + 4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a4 = Q + -8
	*(*int32)(unsafe.Add(a, uint32(cM))) = a4
	cN = Q + -4
	f0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM | f0&3
	cO = cJ + 3824
	f1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK
	*(*int32)(unsafe.Add(a, uint32(cL))) = a4
	a5 = Q
bf:
	if a5 == 0 {
		goto k
	}
	aj = 0
	v = a5
	goto s
a9:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cG <= 1073741823) {
		b = 0
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		b = 0
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = 0
	goto a
k:
	a8 = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		b = a8
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		b = a8
		goto a
	}
	Fn2144(m, r)
	a = m.M
	b = a8
	goto a
bc:
	cP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	F = cP + 1
	if F != 0 {
		goto bg
	}
	ae = 20309452
q:
	if ae != 0 {
		aj = cP
		v = ae
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
	goto k
bh:
	a5 = 0
	goto bf
bd:
	cI = Fn4222(m, 20216096, 1)
	a = m.M
	if cI != 0 {
		Q = cI
		goto be
	}
	goto bh
bg:
	if !(-1 < F) {
		Fn4147(m, 16960884, 40)
		a = m.M
		ae = 0
		goto q
	}
	if 20 < uint32(F) {
		goto bi
	}
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[2]))
	av = f3 + F<<3
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[37])))
	if aw == f2 {
		goto P
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[37]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[38]))) = f5 + -1
	Fn2197(m, aw)
	a = m.M
	a6 = aw
bj:
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = -1
	ad = a6
bk:
	cS = F << 2
	if cS == 0 {
		goto bl
	}
	base.MemoryFill(m, ad+16, int32(0), cS)
bl:
	cT = *(*int32)(unsafe.Add(a, _consts[2]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+3836)))
	cV = cU + 4
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a7 = ad + -8
	*(*int32)(unsafe.Add(a, uint32(cW))) = a7
	cX = ad + -4
	f6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW | f6&3
	cY = cT + 3824
	f7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cU
	*(*int32)(unsafe.Add(a, uint32(cV))) = a7
	ae = ad
	goto q
Q:
	ae = 0
	goto q
bm:
	cR = Fn4137(m)
	a = m.M
	if cR != 0 {
		ad = cR
		goto bk
	}
	goto Q
P:
	cQ = Fn4222(m, 20216096, F)
	a = m.M
	if cQ != 0 {
		a6 = cQ
		goto bj
	}
	goto Q
bi:
	if 536870907 < uint32(F) {
		goto bm
	}
	goto P
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto R
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		goto R
	}
	Fn2144(m, i)
	a = m.M
R:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto S
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto S
	}
	Fn2144(m, e)
	a = m.M
S:
	gh = 0
	gi = m.G0
	dx = 16
	ah = gi - dx
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = 16960828
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 8348
	gj = *(*int32)(unsafe.Add(a, _consts[1]))
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = Fn4108(m, gj, gk, 16879944, ah)
	a = m.M
	m.G0 = ah + dx
	b = 0
	goto a
bb:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f8
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	c9 = 3
	f9 = m.G0
	ag = f9 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = c + 48
	ga = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	if ay == ga {
		goto bn
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39]))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40]))) = gc + -1
	Fn2197(m, ay)
	a = m.M
	G = ay
bo:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	db = c9
	ba = G + 16
	dc = 0
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dd + 4
	de = 1
	az = *(*int32)(unsafe.Add(a, uint32(dd)))
	if dc&de != 0 {
		bb = de
		goto bq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(az+4)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+85))))
	bb = int32(uint32(ge&64) >> 6)
bq:
	df = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < df {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = df + 1
br:
	*(*int32)(unsafe.Add(a, uint32(ba))) = az
	dg = db + -1
	if dg != 0 {
		db = dg
		ba = ba + 4
		dc = bb
		goto bp
	}
	if bb == 0 {
		aA = G
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, _consts[2]))
	di = *(*int32)(unsafe.Add(a, uint32(dh+3836)))
	dj = di + 4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bc = G + -8
	*(*int32)(unsafe.Add(a, uint32(dk))) = bc
	dl = G + -4
	gf = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk | gf&3
	dm = dh + 3824
	gg = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = gg + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = di
	*(*int32)(unsafe.Add(a, uint32(dj))) = bc
	aA = G
T:
	m.G0 = ag + 16
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto U
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto U
	}
	Fn2144(m, d)
	a = m.M
U:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto V
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto V
	}
	Fn2144(m, e)
	a = m.M
V:
	if aA == 0 {
		goto bs
	}
	S = 0
	g = af
	h = aA
	goto b
bt:
	aA = 0
	goto T
bn:
	da = Fn4222(m, 20216096, c9)
	a = m.M
	if da != 0 {
		G = da
		goto bo
	}
	goto bt
bs:
	bd = 0
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		b = bd
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ds
	if ds != 0 {
		b = bd
		goto a
	}
	Fn2144(m, af)
	a = m.M
	b = bd
	goto a
at:
	dD = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if dD == 0 {
		goto bu
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	if gr != 0 {
		u = 0
		goto f
	}
bu:
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aC, gt, 16920368)
	a = m.M
	u = gs
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = dC
	gu = Fn2184(m, H)
	a = m.M
	if gu != 0 {
		goto bv
	}
	gv = *(*int32)(unsafe.Add(a, uint32(H+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+12)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = gw
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[16]))
	gz = Fn4108(m, aC, gy, 16927714, ai)
	a = m.M
	aD = gx
bw:
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		u = aD
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		u = aD
		goto f
	}
	Fn2144(m, H)
	a = m.M
	u = aD
	goto f
bv:
	gA = Fn868(m, aC, H, 16898118, dC)
	a = m.M
	aD = gA
	goto bw
al:
	if d != 0 {
		goto t
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(gB+84)))
	if dS&33554432 != 0 {
		S = 0
		g = r
		h = v
		goto b
	}
	S = int32(uint32(dS^-1)>>29) & 1
	g = r
	h = v
	goto b
aj:
	gC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC+87))))
	if gD&2 != 0 {
		goto bx
	}
	dZ = 20198636
	d0 = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < d0 {
		l = dZ
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = d0 + 1
	l = dZ
W:
	gE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+87))))
	if gF&32 != 0 {
		goto by
	}
	d2 = 20198636
	d3 = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < d3 {
		T = d2
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = d3 + 1
	T = d2
X:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	eh = 5
	ei = 16
	gG = m.G0
	al = gG - ei
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c + ei
	gH = 0
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[42])))
	if aH == gH {
		goto bz
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[42]))) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[43]))) = gJ + -1
	Fn2197(m, aH)
	a = m.M
	I = aH
bA:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	ek = eh
	bm = I + 16
	el = 0
bB:
	em = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = em + 4
	en = 1
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	if el&en != 0 {
		bn = en
		goto bC
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+85))))
	bn = int32(uint32(gL&64) >> 6)
bC:
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(bm))) = aI
	ep = ek + -1
	if ep != 0 {
		ek = ep
		bm = bm + 4
		el = bn
		goto bB
	}
	if bn == 0 {
		am = I
		goto Y
	}
	eq = *(*int32)(unsafe.Add(a, _consts[2]))
	er = *(*int32)(unsafe.Add(a, uint32(eq+3836)))
	es = er + 4
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bo = I + -8
	*(*int32)(unsafe.Add(a, uint32(et))) = bo
	eu = I + -4
	gM = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = et | gM&3
	ev = eq + 3824
	gN = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = gN + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = er
	*(*int32)(unsafe.Add(a, uint32(es))) = bo
	am = I
Y:
	m.G0 = al + 16
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto Z
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto Z
	}
	Fn2144(m, g)
	a = m.M
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto aa
	}
	Fn2144(m, h)
	a = m.M
aa:
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto ab
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto ab
	}
	Fn2144(m, w)
	a = m.M
ab:
	eC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eC {
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eD
	if eD != 0 {
		goto ac
	}
	Fn2144(m, l)
	a = m.M
ac:
	eE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eE {
		b = am
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eF
	if eF != 0 {
		b = am
		goto a
	}
	Fn2144(m, T)
	a = m.M
	b = am
	goto a
e:
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eb {
		goto ad
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ec
	if ec != 0 {
		goto ad
	}
	Fn2144(m, g)
	a = m.M
ad:
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ed {
		goto ae
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ee
	if ee != 0 {
		goto ae
	}
	Fn2144(m, h)
	a = m.M
ae:
	bl = 0
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		b = bl
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	if eg != 0 {
		b = bl
		goto a
	}
	Fn2144(m, w)
	a = m.M
	b = bl
	goto a
bx:
	d1 = Fn571(m, l0)
	a = m.M
	if d1 == 0 {
		goto e
	}
	l = d1
	goto W
by:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l0
	ak = Fn873(m, 20292616, c+156, -2147483647, 0)
	a = m.M
	if ak != 0 {
		goto bE
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d5
	if d5 != 0 {
		goto e
	}
bF:
	Fn2144(m, l)
	a = m.M
	goto e
bE:
	d6 = Fn571(m, ak)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto af
	}
	Fn2144(m, ak)
	a = m.M
af:
	if d6 != 0 {
		T = d6
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto e
	}
	goto bF
ag:
	am = 0
	goto Y
bz:
	ej = Fn4222(m, 20216096, eh)
	a = m.M
	if ej != 0 {
		I = ej
		goto bA
	}
	goto ag
	goto ag
}
func Fn4239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var eh, b, ei, ej, bm, z, ek, el, em, bn, en, eo, ep, eq, bo, A int32
	var er, es, et, bp, eu, bq, ev, O, ew, e, p, br, ex, ey, ez, bs int32
	var eA, B, v, bt, at, bu, bv, bw, bx, by, eB, eC, P, bz, bA, h int32
	var bB, Q, eD, bC, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, au int32
	var bD, bE, R, eP, eQ, eR, bF, eS, eT, C, av, aw, ax, bG, eU, eV int32
	var bH, bI, eW, S, bJ, bK, i, bL, T, eX, bM, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, ay, bN, bO, U, e9, fa, fb, bP, az, fc int32
	var fd, fe, bQ, bR, bS, f, D, aA, bT, aB, ff, bU, bV, V, bW, g int32
	var aC, fg, s, aD, fh, fi, fj, bX, bY, w, fk, bZ, b0, fl, b1, fm int32
	var b2, b3, fn, b4, b5, b6, fo, E, b7, b8, b9, W, X, aE, Y, ca int32
	var cb, j, cc, Z, fp, cd, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, aF, ce, cf, aa, fB, fC, fD, cg, ch, fE, ci, aG, aH, cj, aI int32
	var fF, aJ, ck, cl, cm, aK, cn, aL, F, co, cp, fG, cq, cr, aM, cs int32
	var ct, aN, cu, cv, fH, cw, cx, fI, cy, fJ, aO, cz, aP, cA, cB, cC int32
	var G, fK, cD, ab, H, cE, cF, cG, cH, aQ, aR, cI, cJ, cK, cL, cM int32
	var fL, d, fM, aS, fN, fO, q, cN, cO, fP, fQ, aT, t, cP, cQ, fR int32
	var fS, cR, cS, fT, fU, I, fV, cT, fW, cU, fX, ac, cV, cW, k, cX int32
	var ad, fY, cY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, aU, cZ int32
	var c0, ae, ga, gb, gc, c1, c2, gd, aV, aW, ge, aX, af, c3, c4, c5 int32
	var c6, gf, gg, gh, aY, c7, c8, gi, gj, ag, c9, da, l, db, ah, gk int32
	var dc, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, aZ, dd, de, ai int32
	var gx, gy, gz, df, dg, gA, dh, gB, aj, gC, gD, a0, di, dj, dk, a1 int32
	var a2, x, a3, gE, u, a4, gF, gG, gH, dl, dm, y, gI, dn, do, gJ int32
	var dp, gK, dq, dr, gL, ds, dt, du, gM, J, dv, dw, dx, ak, al, a5 int32
	var am, dy, dz, n, dA, an, gN, dB, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, a6, dC, dD, ao, gZ, g0, g1, dE, g2, dF, dG, dH, g3 int32
	var g4, dI, K, a7, r, a8, a9, dJ, g5, dK, dL, dM, ba, bb, L, dN int32
	var dO, g6, dP, dQ, bc, dR, dS, bd, dT, dU, g7, dV, dW, g8, dX, g9 int32
	var be, dY, bf, dZ, d0, d1, d2, ha, d3, hb, bg, d4, d5, ap, bh, bi int32
	var N, bj, d6, d7, bk, d8, d9, hc, hd, he, aq, ea, eb, o, ec, ar int32
	var hf, ed, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, bl, ee, ef int32
	var as, hr, hs, ht, eg, hu, hv, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ei, em, ep, et, ey, eC, eF, eI, eL, eO, eR, eU, eW, eZ, e2, e5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fb, fn, fr, fu, fx, fA, fD, fN, fP, fR, fT, fV, f0, f3, f6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f9, gc, gg, gj, gm, gq, gt, gw, gz, gD, gL, gP, gS, gV, gY, g1
	_, _, _, _, _, _, _ = hb, he, hh, hk, hn, hq, ht
	eh = m.G0
	b = eh - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	if l4 != 0 {
		goto O
	}
	ei = 0
	ej = m.G0
	bm = 16
	z = ej - bm
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = 16961155
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 2307
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	em = Fn4108(m, ek, el, 16879944, z)
	a = m.M
	m.G0 = z + bm
	c = 0
a:
	m.G0 = b + 880
	return c
O:
	if l3 == 0 {
		goto P
	}
	bn = 4
	en = *(*int32)(unsafe.Add(a, uint32(l3+bn)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en+87))))
	if eo&bn == 0 {
		ep = 0
		eq = m.G0
		bo = 16
		A = eq - bo
		m.G0 = A
		*(*int32)(unsafe.Add(a, uint32(A))) = 16961155
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = 2312
		er = *(*int32)(unsafe.Add(a, _consts[1]))
		es = *(*int32)(unsafe.Add(a, _consts[0]))
		et = Fn4108(m, er, es, 16879944, A)
		a = m.M
		m.G0 = A + bo
		c = 0
		goto a
	}
P:
	bp = l4 + 16
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if eu == 4 {
		goto Q
	}
	bq = 0
	ev = Fn4604(m, bp, 1784, l4)
	a = m.M
	if ev < bq {
		c = bq
		goto a
	}
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l4+36)))
	ew = *(*int32)(unsafe.Add(a, uint32(O+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	p = ew + e
	if p < 9 {
		goto n
	}
	if 268435455 < uint32(p) {
		goto R
	}
	br = Fn2362(m, p<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	if br != 0 {
		goto S
	}
R:
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	ey = Fn1132(m, ex)
	a = m.M
	c = 0
	goto a
n:
	if l2 == 0 {
		goto T
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	B = ez
	v = 0
o:
	bt = B + l1
	if bt <= p {
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if p == 1 {
		goto V
	}
	bu = 16859381
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bu
	if l1 != 0 {
		goto X
	}
	bv = 17052403
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	if at != 0 {
		goto Z
	}
	bw = 16880401
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	if at != 0 {
		goto ab
	}
	bx = 17063712
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = 0
	eB = *(*int32)(unsafe.Add(a, _consts[16]))
	eC = Fn4103(m, eB, 17029860, b)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P < 1 {
		goto p
	}
	bz = P & 3
	bA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(P) < 4 {
		bD = 0
		goto ad
	}
	h = bA
	bB = 0
ae:
	Q = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	bC = 4
	eE = *(*int32)(unsafe.Add(a, uint32(h+bC)))
	eF = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, Q, eD)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, Q, eG)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	eK = *(*int32)(unsafe.Add(a, uint32(h+20)))
	eL = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, Q, eJ)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(h+24)))
	eN = *(*int32)(unsafe.Add(a, uint32(h+28)))
	eO = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, Q, eM)
	a = m.M
	au = bB + bC
	if P&2147483644 != au {
		h = h + 32
		bB = au
		goto ae
	}
	if bz == 0 {
		goto p
	}
	bD = au
ad:
	bE = bz
	R = bA + bD<<3
af:
	eP = *(*int32)(unsafe.Add(a, uint32(R)))
	eQ = *(*int32)(unsafe.Add(a, uint32(R+4)))
	eR = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, 0, eP)
	a = m.M
	bF = bE + -1
	if bF != 0 {
		bE = bF
		R = R + 8
		goto af
	}
p:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eS == 0 {
		c = by
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2365(m, eT)
	a = m.M
	c = by
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	goto n
T:
	if l3 == 0 {
		bs = 0
		B = bs
		v = bs
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	B = eA
	v = l0 + l1<<2
	goto o
U:
	C = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	if l1 <= C {
		goto ag
	}
	av = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if av != 0 {
		goto ah
	}
	aw = 17063712
ai:
	if av != 0 {
		goto aj
	}
	ax = 16880401
ak:
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	if C != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	eU = Fn4103(m, bG, 16806315, b+32)
	a = m.M
am:
	S = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if S < 1 {
		goto q
	}
	bJ = S & 3
	bK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(S) < 4 {
		bN = 0
		goto an
	}
	i = bK
	bL = 0
ao:
	T = 0
	eX = *(*int32)(unsafe.Add(a, uint32(i)))
	bM = 4
	eY = *(*int32)(unsafe.Add(a, uint32(i+bM)))
	eZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, T, eX)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	e2 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, T, e0)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	e4 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	e5 = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, T, e3)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	e7 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	e8 = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, T, e6)
	a = m.M
	ay = bL + bM
	if S&2147483644 != ay {
		i = i + 32
		bL = ay
		goto ao
	}
	if bJ == 0 {
		goto q
	}
	bN = ay
an:
	bO = bJ
	U = bK + bN<<3
ap:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	fa = *(*int32)(unsafe.Add(a, uint32(U+4)))
	fb = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, 0, e9)
	a = m.M
	bP = bO + -1
	if bP != 0 {
		bO = bP
		U = U + 8
		goto ap
	}
q:
	az = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fc == az {
		c = az
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2365(m, fd)
	a = m.M
	c = az
	goto a
V:
	bu = 17063712
	goto W
X:
	bv = 17063712
	goto Y
Z:
	bw = at
	goto aa
ab:
	bx = 17040221
	goto ac
ag:
	fe = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fe
	if p < 1 {
		dj = B
		goto r
	}
	bQ = 16
	bR = l3 + bQ
	bS = O + bQ
	f = 0
	D = B
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bT != 124 {
		bU = aA
		bV = bT
		goto ar
	}
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aB
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bU = aB
	bV = ff
ar:
	if bV&255 != 36 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bU + 1
as:
	if l1 <= f {
		goto at
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+f<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	cG = D
	cH = V
av:
	aQ = Fn4232(m, cH, b+236, l5, b+240, b+368, 512, b+148)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ
	if cJ != 0 {
		goto s
	}
	Fn2144(m, aR)
	a = m.M
s:
	if aQ == 0 {
		a0 = cG
		goto t
	}
	cK = f + 1
	cL = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	cM = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	fL = m.G0
	d = fL - 576
	m.G0 = d
	fM = Fn4117(m)
	a = m.M
	if fM != 0 {
		goto aw
	}
	if cM != 0 {
		cT = cM
		goto ax
	}
	if cL != 0 {
		goto ay
	}
	q = d + 64
az:
	cN = d + 576
	cO = cN - q
	if cK == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cK
	fP = Fn4663(m, q, cO, 16937961, d+32)
	a = m.M
	fQ = Fn12685(m, q)
	a = m.M
	aT = 0
	t = q + fQ
aB:
	cP = *(*int32)(unsafe.Add(a, uint32(b+240+aT)))
	if cP < 1 {
		I = t
		goto c
	}
	cQ = t - (d + 64)
	if 219 < cQ {
		I = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cP + -1
	fR = Fn4663(m, t, 512-cQ, 16957083, d+16)
	a = m.M
	fS = Fn12685(m, t)
	a = m.M
	cR = t + fS
	cS = aT + 4
	if cS != 128 {
		aT = cS
		t = cR
		goto aB
	}
	I = cR
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	fV = Fn4663(m, I, cN-I, 16847812, d)
	a = m.M
	cT = d + 64
ax:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if fW == 40 {
		goto aC
	}
	cU = 20162216
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(cU)))
	Fn4116(m, fX, cT)
	a = m.M
aw:
	m.G0 = d + 576
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ac < 1 {
		goto u
	}
	cV = ac & 3
	cW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ac) < 4 {
		cZ = 0
		goto aE
	}
	k = cW
	cX = 0
aF:
	ad = 0
	fY = *(*int32)(unsafe.Add(a, uint32(k)))
	cY = 4
	fZ = *(*int32)(unsafe.Add(a, uint32(k+cY)))
	f0 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, ad, fY)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	f2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	f3 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, ad, f1)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	f6 = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, ad, f4)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	f8 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	f9 = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, ad, f7)
	a = m.M
	aU = cX + cY
	if ac&2147483644 != aU {
		k = k + 32
		cX = aU
		goto aF
	}
	if cV == 0 {
		goto u
	}
	cZ = aU
aE:
	c0 = cV
	ae = cW + cZ<<3
aG:
	ga = *(*int32)(unsafe.Add(a, uint32(ae)))
	gb = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	gc = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, 0, ga)
	a = m.M
	c1 = c0 + -1
	if c1 != 0 {
		c0 = c1
		ae = ae + 8
		goto aG
	}
u:
	c2 = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gd != 0 {
		aj = c2
		goto b
	}
	c = c2
	goto a
ah:
	aw = 17040221
	goto ai
aj:
	ax = av
	goto ak
al:
	eV = *(*int32)(unsafe.Add(a, uint32(l4+28)))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	if C == 1 {
		goto aH
	}
	bH = 16859381
aI:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	if eV < C {
		goto aJ
	}
	bI = 16783343
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	eW = Fn4103(m, bG, 17029911, b+48)
	a = m.M
	goto am
aH:
	bH = 17063712
	goto aI
aJ:
	bI = 16787910
	goto aK
r:
	if dj < 1 {
		goto aL
	}
	if l1 <= e {
		goto d
	}
	dk = O + 16
	if l2 == 0 {
		goto aM
	}
	a1 = dk
	a2 = e
aN:
	x = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = b + 144
	gE = m.G0
	u = gE - 16
	m.G0 = u
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if a4 == 20193232 {
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a4+84)))
	if gF&536870912 != 0 {
		goto e
	}
	gG = Fn2627(m, a4, 20193232)
	a = m.M
	if gG != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a5 = -1
v:
	m.G0 = u + 16
	if -1 < a5 {
		goto aO
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if am < 1 {
		goto w
	}
	dy = am & 3
	dz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(am) < 4 {
		dC = 0
		goto aP
	}
	n = dz
	dA = 0
aQ:
	an = 0
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	dB = 4
	gO = *(*int32)(unsafe.Add(a, uint32(n+dB)))
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, an, gN)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	gR = *(*int32)(unsafe.Add(a, uint32(n+12)))
	gS = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, an, gQ)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(n+16)))
	gU = *(*int32)(unsafe.Add(a, uint32(n+20)))
	gV = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, an, gT)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(n+24)))
	gX = *(*int32)(unsafe.Add(a, uint32(n+28)))
	gY = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, an, gW)
	a = m.M
	a6 = dA + dB
	if am&2147483644 != a6 {
		n = n + 32
		dA = a6
		goto aQ
	}
	if dy == 0 {
		goto w
	}
	dC = a6
aP:
	dD = dy
	ao = dz + dC<<3
aR:
	gZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	g0 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	g1 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, 0, gZ)
	a = m.M
	dE = dD + -1
	if dE != 0 {
		dD = dE
		ao = ao + 8
		goto aR
	}
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g2 != 0 {
		goto x
	}
y:
	c = 0
	goto a
aS:
	dj = a0
	goto r
t:
	di = f + 1
	if di != p {
		f = di
		D = a0
		goto aq
	}
	goto aS
aT:
	gD = Fn4236(m, b+236, l5)
	a = m.M
	a0 = aV
	goto t
b:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2365(m, gC)
	a = m.M
	c = aj
	goto a
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l4+28)))
	if aW <= f {
		goto aU
	}
	if e <= f {
		goto aV
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	*(*int32)(unsafe.Add(a, uint32(b+116))) = l1
	if e < aW {
		goto aW
	}
	af = aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	if af == 1 {
		goto aY
	}
	c3 = 16859381
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = c3
	if aX != 0 {
		goto a0
	}
	c4 = 16880401
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	if aX != 0 {
		goto a2
	}
	c5 = 17063712
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	if af < ge {
		goto a4
	}
	c6 = 16783343
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	gf = *(*int32)(unsafe.Add(a, _consts[16]))
	gg = Fn4103(m, gf, 17029911, b+96)
	a = m.M
a6:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ag < 1 {
		goto A
	}
	c9 = ag & 3
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ag) < 4 {
		dd = 0
		goto a7
	}
	l = da
	db = 0
a8:
	ah = 0
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	dc = 4
	gl = *(*int32)(unsafe.Add(a, uint32(l+dc)))
	gm = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, ah, gk)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l+8)))
	gp = *(*int32)(unsafe.Add(a, uint32(l+12)))
	gq = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, ah, gn)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(l+16)))
	gs = *(*int32)(unsafe.Add(a, uint32(l+20)))
	gt = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, ah, gr)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(l+24)))
	gv = *(*int32)(unsafe.Add(a, uint32(l+28)))
	gw = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, ah, gu)
	a = m.M
	aZ = db + dc
	if ag&2147483644 != aZ {
		l = l + 32
		db = aZ
		goto a8
	}
	if c9 == 0 {
		goto A
	}
	dd = aZ
a7:
	de = c9
	ai = da + dd<<3
a9:
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	gy = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	gz = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, 0, gx)
	a = m.M
	df = de + -1
	if df != 0 {
		de = df
		ai = ai + 8
		goto a9
	}
A:
	dg = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gA != 0 {
		aj = dg
		goto b
	}
	c = dg
	goto a
at:
	if f < e {
		goto B
	}
	if D == 0 {
		goto B
	}
	g = *(*int32)(unsafe.Add(a, uint32(bS+(f-e)<<2)))
	if l2 == 0 {
		goto ba
	}
	aC = b + 144
	fg = m.G0
	s = fg - 16
	m.G0 = s
	aD = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aD == 20193232 {
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	if fh&536870912 != 0 {
		goto f
	}
	fi = Fn2627(m, aD, 20193232)
	a = m.M
	if fi != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aE = -1
C:
	m.G0 = s + 16
	if -1 < aE {
		goto bb
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Y < 1 {
		goto D
	}
	ca = Y & 3
	cb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(Y) < 4 {
		ce = 0
		goto bc
	}
	j = cb
	cc = 0
bd:
	Z = 0
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = 4
	fq = *(*int32)(unsafe.Add(a, uint32(j+cd)))
	fr = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, Z, fp)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ft = *(*int32)(unsafe.Add(a, uint32(j+12)))
	fu = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, Z, fs)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(j+16)))
	fw = *(*int32)(unsafe.Add(a, uint32(j+20)))
	fx = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, Z, fv)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(j+24)))
	fz = *(*int32)(unsafe.Add(a, uint32(j+28)))
	fA = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, Z, fy)
	a = m.M
	aF = cc + cd
	if Y&2147483644 != aF {
		j = j + 32
		cc = aF
		goto bd
	}
	if ca == 0 {
		goto D
	}
	ce = aF
bc:
	cf = ca
	aa = cb + ce<<3
be:
	fB = *(*int32)(unsafe.Add(a, uint32(aa)))
	fC = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	fD = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, 0, fB)
	a = m.M
	cg = cf + -1
	if cg != 0 {
		cf = cg
		aa = aa + 8
		goto be
	}
D:
	ch = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fE != 0 {
		aj = ch
		goto b
	}
	c = ch
	goto a
g:
	cE = 0
	cF = D - base.B2i32(H != cE)
	if H == cE {
		aV = cF
		goto z
	}
	cG = cF
	cH = H
	goto av
E:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	H = ab
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	aV = D
	goto z
bb:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	H = fK
	goto g
ba:
	ci = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if aG < 1 {
		G = ci
		goto h
	}
	aH = bR
	cj = aG
	aI = v
bf:
	fF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fF != g {
		goto bg
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	ck = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ck < 1073741824 {
		cD = ck
		ab = aJ
		goto E
	}
	G = aJ
h:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	H = G
	goto g
f:
	fj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if fj != 20225472 {
		goto bh
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bX != -1 {
		b6 = bX
		goto F
	}
bh:
	bY = Fn2165(m, g)
	a = m.M
	if bY != -1 {
		b6 = bY
		goto F
	}
	w = Fn4125(m)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if fk == bZ {
		goto bi
	}
	Fn4105(m, w)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aE = -1
	goto C
F:
	fo = Fn1781(m, l2, g, b6, s+12)
	a = m.M
	if fo != -3 {
		goto bj
	}
	W = 0
	X = -1
j:
	*(*int32)(unsafe.Add(a, uint32(aC))) = W
	aE = X
	goto C
bi:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b0 != 20193232 {
		goto bk
	}
	b2 = 17036955
	b3 = bZ
bl:
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	fn = Fn4103(m, b3, b2, s)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
	goto i
bk:
	fl = Fn2627(m, b0, 20193232)
	a = m.M
	if fl != 0 {
		goto bm
	}
	b1 = 17036996
bn:
	fm = *(*int32)(unsafe.Add(a, _consts[16]))
	b2 = b1
	b3 = fm
	goto bl
bm:
	b1 = 17036955
	goto bn
bj:
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if E == 0 {
		b7 = 0
		W = b7
		X = b7
		goto j
	}
	b8 = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		W = E
		X = b8
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b9 + 1
	W = E
	X = b8
	goto j
bo:
	aK = bR
	cn = aG
	aL = v
bp:
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	if F != g {
		goto bq
	}
	cz = 1
br:
	if cz == 0 {
		goto bs
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aL)))
	cA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= cA {
		G = aP
		goto h
	}
	cD = cA
	ab = aP
	goto E
bg:
	cl = 4
	cm = cj + -1
	if cm != 0 {
		aH = aH + cl
		cj = cm
		aI = aI + cl
		goto bf
	}
	goto bo
bt:
	G = ci
	goto h
bs:
	cB = 4
	cC = cn + -1
	if cC != 0 {
		aK = aK + cB
		cn = cC
		aL = aL + cB
		goto bp
	}
	goto bt
bq:
	co = 0
	cp = 8
	fG = *(*int32)(unsafe.Add(a, uint32(g+cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(F+cp)))
	if fG != cq {
		aO = co
		goto G
	}
	cr = 16
	aM = *(*int32)(unsafe.Add(a, uint32(g+cr)))
	cs = 2
	ct = 7
	aN = *(*int32)(unsafe.Add(a, uint32(F+cr)))
	cu = int32(uint32(aN)>>(uint(cs)%32)) & ct
	if int32(uint32(aM)>>(uint(cs)%32))&ct != cu {
		aO = co
		goto G
	}
	if aN&32 == 0 {
		goto bu
	}
	if aN&64 != 0 {
		goto bv
	}
	cv = 28
bw:
	cw = F + cv
bx:
	if aM&32 == 0 {
		goto by
	}
	if aM&64 != 0 {
		goto bz
	}
	cx = 28
bA:
	cy = g + cx
bB:
	fJ = Fn12675(m, cw, cy, cu*cq)
	a = m.M
	aO = base.B2i32(fJ == 0)
G:
	cz = aO
	goto br
bu:
	fH = *(*int32)(unsafe.Add(a, uint32(F+28)))
	cw = fH
	goto bx
bv:
	cv = 20
	goto bw
by:
	fI = *(*int32)(unsafe.Add(a, uint32(g+28)))
	cy = fI
	goto bB
bz:
	cx = 20
	goto bA
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cL
	aS = d + 64
	fN = Fn4663(m, aS, 512, 17053347, d+48)
	a = m.M
	fO = Fn12685(m, aS)
	a = m.M
	q = aS + fO
	goto az
aA:
	fT = Fn4663(m, q, cO, 16792816, 0)
	a = m.M
	fU = Fn12685(m, q)
	a = m.M
	I = q + fU
	goto c
aC:
	cU = 20162616
	goto aD
aU:
	if aV != 0 {
		goto aT
	}
	dh = 1
	gB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gB == 0 {
		c = dh
		goto a
	}
	aj = dh
	goto b
aV:
	gh = *(*int32)(unsafe.Add(a, uint32(bS+(f-e)<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aY != 0 {
		goto bC
	}
	c7 = 16880401
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c7
	if aY != 0 {
		goto bE
	}
	c8 = 17063712
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f + 1
	gi = *(*int32)(unsafe.Add(a, _consts[16]))
	gj = Fn4103(m, gi, 17033860, b+128)
	a = m.M
	goto a6
aW:
	af = e
	goto aX
aY:
	c3 = 17063712
	goto aZ
a0:
	c4 = aX
	goto a1
a2:
	c5 = 17040221
	goto a3
a4:
	c6 = 16788966
	goto a5
bC:
	c7 = aY
	goto bD
bE:
	c8 = 17040221
	goto bF
x:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2365(m, hv)
	a = m.M
	goto y
k:
	d6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d6 {
		goto H
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d7
	if d7 != 0 {
		goto H
	}
	Fn2144(m, N)
	a = m.M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj + 1
	if bk != 0 {
		goto bG
	}
	d8 = 16880401
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	if bk != 0 {
		goto bI
	}
	d9 = 17063712
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d9
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[16]))
	he = Fn4103(m, hd, 17033324, b+80)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq < 1 {
		goto I
	}
	ea = aq & 3
	eb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(aq) < 4 {
		ee = hc
		goto bK
	}
	o = eb
	ec = 0
bL:
	ar = 0
	hf = *(*int32)(unsafe.Add(a, uint32(o)))
	ed = 4
	hg = *(*int32)(unsafe.Add(a, uint32(o+ed)))
	hh = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, ar, hf)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(o+8)))
	hj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	hk = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, ar, hi)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(o+16)))
	hm = *(*int32)(unsafe.Add(a, uint32(o+20)))
	hn = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, ar, hl)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(o+24)))
	hp = *(*int32)(unsafe.Add(a, uint32(o+28)))
	hq = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, ar, ho)
	a = m.M
	bl = ec + ed
	if aq&2147483644 != bl {
		o = o + 32
		ec = bl
		goto bL
	}
	if ea == 0 {
		goto I
	}
	ee = bl
bK:
	ef = ea
	as = eb + ee<<3
bM:
	hr = *(*int32)(unsafe.Add(a, uint32(as)))
	hs = *(*int32)(unsafe.Add(a, uint32(as+4)))
	ht = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, 0, hr)
	a = m.M
	eg = ef + -1
	if eg != 0 {
		ef = eg
		as = as + 8
		goto bM
	}
I:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hu == 0 {
		goto y
	}
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = r
	N = bh
	bj = K
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(ap))) = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
	bi = r
	N = ap
	bj = K
	goto k
bN:
	bg = *(*int32)(unsafe.Add(a, uint32(a9)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d4 {
		bh = bg
		goto J
	}
	d5 = d4
	ap = bg
	goto K
d:
	ha = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	Fn4242(m, l2, l3, O, ha)
	a = m.M
	d3 = 0
	hb = Fn4234(m, d3, b+148)
	a = m.M
	c = d3
	goto a
aM:
	dI = l3 + 16
	K = e
bO:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if a7 < 1 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(dk+(K-e)<<2)))
	a8 = dI
	a9 = v
	dJ = a7
bP:
	g5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if g5 == r {
		goto bN
	}
	dK = 4
	dL = dJ + -1
	if dL != 0 {
		a8 = a8 + dK
		a9 = a9 + dK
		dJ = dL
		goto bP
	}
	dM = a7
	ba = dI
	bb = v
bQ:
	L = *(*int32)(unsafe.Add(a, uint32(ba)))
	if L != r {
		goto bR
	}
	dY = 1
bS:
	if dY == 0 {
		goto bT
	}
	bf = *(*int32)(unsafe.Add(a, uint32(bb)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dZ < 1073741824 {
		d5 = dZ
		ap = bf
		goto K
	}
	bh = bf
	goto J
aL:
	dH = 1
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g3 == 0 {
		c = dH
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2365(m, g4)
	a = m.M
	c = dH
	goto a
aO:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dF == 0 {
		goto bU
	}
	bi = x
	N = dF
	bj = a2
	goto k
e:
	gH = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if gH != 20225472 {
		goto bV
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dl != -1 {
		du = dl
		goto M
	}
bV:
	dm = Fn2165(m, x)
	a = m.M
	if dm != -1 {
		du = dm
		goto M
	}
	y = Fn4125(m)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(y+4)))
	dn = *(*int32)(unsafe.Add(a, _consts[16]))
	if gI == dn {
		goto bW
	}
	Fn4105(m, y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a5 = -1
	goto v
M:
	gM = Fn1781(m, l2, x, du, u+12)
	a = m.M
	if gM != -3 {
		goto bX
	}
	ak = 0
	al = -1
m:
	*(*int32)(unsafe.Add(a, uint32(a3))) = ak
	a5 = al
	goto v
bW:
	do = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if do != 20193232 {
		goto bY
	}
	dq = 17036955
	dr = dn
bZ:
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = y
	gL = Fn4103(m, dr, dq, u)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		goto l
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		goto l
	}
	Fn2144(m, y)
	a = m.M
	goto l
bY:
	gJ = Fn2627(m, do, 20193232)
	a = m.M
	if gJ != 0 {
		goto b0
	}
	dp = 17036996
b1:
	gK = *(*int32)(unsafe.Add(a, _consts[16]))
	dq = dp
	dr = gK
	goto bZ
b0:
	dp = 17036955
	goto b1
bX:
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if J == 0 {
		dv = 0
		ak = dv
		al = dv
		goto m
	}
	dw = 1
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		ak = J
		al = dw
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dx + 1
	ak = J
	al = dw
	goto m
bU:
	dG = a2 + 1
	if l1 != dG {
		a1 = a1 + 4
		a2 = dG
		goto aN
	}
	goto d
L:
	d2 = K + 1
	if d2 != l1 {
		K = d2
		goto bO
	}
	goto d
bT:
	d0 = 4
	d1 = dM + -1
	if d1 != 0 {
		dM = d1
		ba = ba + d0
		bb = bb + d0
		goto bQ
	}
	goto L
bR:
	dN = 0
	dO = 8
	g6 = *(*int32)(unsafe.Add(a, uint32(r+dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(L+dO)))
	if g6 != dP {
		be = dN
		goto N
	}
	dQ = 16
	bc = *(*int32)(unsafe.Add(a, uint32(r+dQ)))
	dR = 2
	dS = 7
	bd = *(*int32)(unsafe.Add(a, uint32(L+dQ)))
	dT = int32(uint32(bd)>>(uint(dR)%32)) & dS
	if int32(uint32(bc)>>(uint(dR)%32))&dS != dT {
		be = dN
		goto N
	}
	if bd&32 == 0 {
		goto b2
	}
	if bd&64 != 0 {
		goto b3
	}
	dU = 28
b4:
	dV = L + dU
b5:
	if bc&32 == 0 {
		goto b6
	}
	if bc&64 != 0 {
		goto b7
	}
	dW = 28
b8:
	dX = r + dW
b9:
	g9 = Fn12675(m, dV, dX, dT*dP)
	a = m.M
	be = base.B2i32(g9 == 0)
N:
	dY = be
	goto bS
b2:
	g7 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	dV = g7
	goto b5
b3:
	dU = 20
	goto b4
b6:
	g8 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	dX = g8
	goto b9
b7:
	dW = 20
	goto b8
bG:
	d8 = bk
	goto bH
bI:
	d9 = 17040221
	goto bJ
}
func Fn4475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c2, b, c3, c4, O, c, c5, f, P, aS, A, c6, aT, aU, aV, B int32
	var aW, aX, c7, aY, c8, aZ, c9, da, db, Q, dc, dd, de, C, a0, a1 int32
	var a2, df, a3, dg, a4, a5, dh, di, a6, dj, a7, dk, dl, dm, a8, a9 int32
	var dn, do, ba, dp, bb, dq, dr, ds, bc, D, dt, bd, be, bf, j, bg int32
	var bh, du, bi, dv, bj, dw, dx, dy, dz, dA, bk, E, dB, dC, ae, bl int32
	var af, bm, ag, dD, bn, bo, dE, ah, ai, bp, bq, br, dF, bs, dG, bt int32
	var bu, dH, dI, bv, dJ, bw, dK, dL, dM, bx, by, dN, dO, bz, dP, bA int32
	var dQ, dR, dS, bB, dT, h, dU, k, bC, dV, dW, dX, aj, dY, dZ, d0 int32
	var d1, d2, bD, ak, bE, bF, d3, al, am, d4, an, bG, bH, bI, ao, bJ int32
	var bK, o, d5, d6, d7, d8, i, d9, l, bL, ea, eb, ec, ap, ed, ee int32
	var ef, eg, eh, bM, aq, bN, bO, ei, ar, as, ej, at, bP, bQ, bR, au int32
	var bS, bT, p, av, R, aw, ax, ay, S, bU, T, U, bV, F, ek, bW int32
	var bX, bY, g, bZ, b0, el, b1, em, b2, en, eo, ep, b3, b4, eq, er int32
	var az, es, b5, n, V, q, G, b6, b7, et, v, b8, eu, ev, aA, b9 int32
	var w, W, ca, cb, aB, H, ew, ex, cc, ey, I, X, ez, eA, eB, aC int32
	var cd, eC, ce, cf, cg, ch, J, eD, ci, cj, ck, e, cl, cm, eE, cn int32
	var eF, co, eG, eH, cp, cq, cr, eI, eJ, cs, aD, aE, ct, aF, Y, r int32
	var s, eK, aG, eL, eM, cu, K, aH, cv, Z, cw, aI, aa, t, u, aJ int32
	var eN, eO, cx, L, aK, cy, ab, cz, cA, aL, x, N, eP, eQ, eR, aM int32
	var cB, eS, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, eT, eU, eV int32
	var eW, cN, aN, cO, aO, eX, eY, cP, aP, eZ, e0, y, z, aQ, cQ, e1 int32
	var cR, cS, cT, cU, ac, ad, aR, cV, e2, cW, cX, cY, cZ, e3, e4, c0 int32
	var c1, e5, e6, e7, e8, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = da, dm, ds, dx, dM, dS, dX, d2, d4, d7, ec, eh, ej, eo, er, ex
	_, _, _, _, _, _, _, _, _ = eB, eH, eJ, eR, eU, eY, e0, e4, e7
	c2 = m.G0
	b = c2 - 272
	m.G0 = b
	c3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&32 == 0 {
		goto O
	}
	O = 17280688
	c = 16786657
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	f = l0 + c5
	P = *(*int32)(unsafe.Add(a, uint32(O+8)))
	switch P {
	default:
	case 2:
		goto Q
	case 4, 5, 6, 7, 8, 9:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	}
	aS = b + 264
	A = Fn3052(m, c)
	a = m.M
	if A != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aV = -1
W:
	if aV < 0 {
		goto X
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if B != 0 {
		goto Y
	}
X:
	aW = -1
	aX = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*int32)(unsafe.Add(a, uint32(c7+88)))
	if aY == aX {
		aZ = aX
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	aZ = c8
Z:
	if aZ != 0 {
		d = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	c9 = *(*int32)(unsafe.Add(a, _consts[33]))
	da = Fn4103(m, c9, 16859141, b)
	a = m.M
	d = aW
a:
	m.G0 = b + 272
	return d
b:
	d = -1
	goto a
O:
	e8 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, e8, 16949892)
	a = m.M
	goto b
aa:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e5+-1) < 3 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16795521
	e6 = *(*int32)(unsafe.Add(a, _consts[33]))
	e7 = Fn4103(m, e6, 16859305, b+32)
	a = m.M
	goto b
c:
	c0 = O + 36
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c1 != 0 {
		O = c0
		c = c1
		goto P
	}
	goto aa
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e3 = *(*int32)(unsafe.Add(a, _consts[33]))
	e4 = Fn4103(m, e3, 16859305, b+16)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	goto c
n:
	if P != 1 {
		goto h
	}
	if C < 0 {
		goto g
	}
	goto h
i:
	if ac < 1 {
		goto ab
	}
	aR = ad
	cV = ac
ac:
	e2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn2361(m, e2)
	a = m.M
	cW = cV + -1
	if cW != 0 {
		aR = aR + 4
		cV = cW
		goto ac
	}
ab:
	Fn2361(m, ad)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto b
	}
	cY = -1
	cZ = cX + cY
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	d = cY
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	ac = n
	ad = q
	goto i
f:
	if y < 1 {
		goto ad
	}
	aQ = z
	cQ = y
ae:
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Fn2361(m, e1)
	a = m.M
	cR = cQ + -1
	if cR != 0 {
		aQ = aQ + 4
		cQ = cR
		goto ae
	}
ad:
	Fn2361(m, z)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto b
	}
	cT = -1
	cU = cS + cT
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	d = cT
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	eZ = *(*int32)(unsafe.Add(a, _consts[33]))
	e0 = Fn4103(m, eZ, 16859305, b+208)
	a = m.M
	y = cP
	z = aP
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	eX = *(*int32)(unsafe.Add(a, _consts[16]))
	eY = Fn4103(m, eX, 16859356, b+224)
	a = m.M
	y = cO
	z = aO
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aN
	y = cN
	z = aN
	goto f
s:
	Fn2365(m, cM)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	eU = Fn1132(m, eT)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	y = eW
	z = eV
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cK
	Fn2361(m, cL)
	a = m.M
	cM = cI
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cH
	cM = cF
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	goto c
R:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R == 0 {
		T = av
		U = R
		goto j
	}
	if R != av&255 {
		T = av
		U = R
		goto j
	}
	aw = c + 1
	ax = 16834871
af:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if S == 0 {
		T = ay
		U = S
		goto j
	}
	bU = 1
	if S == ay&255 {
		aw = aw + bU
		ax = ax + bU
		goto af
	}
	T = ay
	U = S
j:
	if U-T&255 != 0 {
		goto ag
	}
	bV = b + 264
	F = Fn3052(m, c)
	a = m.M
	if F != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bY = -1
ai:
	if bY < 0 {
		goto aj
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if g != 0 {
		goto ak
	}
aj:
	bZ = -1
	b0 = 0
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*int32)(unsafe.Add(a, uint32(el+88)))
	if b1 == b0 {
		b2 = b0
		goto al
	}
	em = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	b2 = em
al:
	if b2 != 0 {
		d = bZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	en = *(*int32)(unsafe.Add(a, _consts[33]))
	eo = Fn4103(m, en, 16859141, b+144)
	a = m.M
	d = bZ
	goto a
T:
	d8 = m.G0
	i = d8 - 48
	m.G0 = i
	d9 = Fn1869(m, l1, c, i+32)
	a = m.M
	if d9 < 0 {
		goto am
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if l != 0 {
		goto an
	}
am:
	bL = -1
	ea = Fn4117(m)
	a = m.M
	if ea != 0 {
		p = bL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	eb = *(*int32)(unsafe.Add(a, _consts[33]))
	ec = Fn4103(m, eb, 16859141, i)
	a = m.M
	p = bL
d:
	m.G0 = i + 48
	if -1 < p {
		goto c
	}
	d = -1
	goto a
S:
	bB = -1
	dT = m.G0
	h = dT - 48
	m.G0 = h
	dU = Fn1869(m, l1, c, h+32)
	a = m.M
	if dU < 0 {
		goto ao
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if k != 0 {
		goto ap
	}
ao:
	bC = -1
	dV = Fn4117(m)
	a = m.M
	if dV != 0 {
		o = bC
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	dW = *(*int32)(unsafe.Add(a, _consts[33]))
	dX = Fn4103(m, dW, 16859141, h)
	a = m.M
	o = bC
e:
	m.G0 = h + 48
	if o < 0 {
		d = bB
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d5 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	d6 = *(*int32)(unsafe.Add(a, _consts[33]))
	d7 = Fn4103(m, d6, 16859305, b+128)
	a = m.M
	d = bB
	goto a
Q:
	bc = b + 264
	D = Fn3052(m, c)
	a = m.M
	if D != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bf = -1
ar:
	if bf < 0 {
		goto as
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if j != 0 {
		goto at
	}
as:
	bg = -1
	bh = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*int32)(unsafe.Add(a, uint32(du+88)))
	if bi == bh {
		bj = bh
		goto au
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = dv
au:
	if bj != 0 {
		d = bg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	dw = *(*int32)(unsafe.Add(a, _consts[33]))
	dx = Fn4103(m, dw, 16859141, b+80)
	a = m.M
	d = bg
	goto a
Y:
	db = m.G0
	Q = db - 16
	m.G0 = Q
	dc = Fn1653(m, B, Q+12)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if dd == 0 {
		C = dc
		goto av
	}
	de = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, de, 16791302)
	a = m.M
	C = -1
av:
	m.G0 = Q + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto w
	}
	Fn2144(m, B)
	a = m.M
w:
	if C != -1 {
		goto aw
	}
	a2 = 0
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*int32)(unsafe.Add(a, uint32(df+88)))
	if a3 == a2 {
		a4 = a2
		goto ax
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = dg
ax:
	if a4 == 0 {
		goto ay
	}
	a5 = 0
	dh = *(*int32)(unsafe.Add(a, _consts[16]))
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*int32)(unsafe.Add(a, uint32(di+88)))
	if a6 == a5 {
		a7 = a5
		goto az
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	a7 = dj
az:
	dk = Fn4118(m, a7, dh)
	a = m.M
	if dk == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dl = *(*int32)(unsafe.Add(a, _consts[16]))
	dm = Fn4103(m, dl, 16859356, b+64)
	a = m.M
	goto b
V:
	c6 = Fn1799(m, l1, A, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto x
	}
	Fn2144(m, A)
	a = m.M
x:
	aV = c6
	goto W
aw:
	if P != 3 {
		goto n
	}
	if -1 < C {
		goto h
	}
	goto g
ay:
	if P == 3 {
		goto g
	}
	goto n
aA:
	a8 = -1
	a9 = 0
	dn = *(*int32)(unsafe.Add(a, _consts[15]))
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*int32)(unsafe.Add(a, uint32(do+88)))
	if ba == a9 {
		bb = a9
		goto aB
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = dp
aB:
	dq = Fn4118(m, bb, dn)
	a = m.M
	if dq == 0 {
		d = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	dr = *(*int32)(unsafe.Add(a, _consts[33]))
	ds = Fn4103(m, dr, 16859305, b+48)
	a = m.M
	d = a8
	goto a
at:
	if j != 0 {
		goto aC
	}
	Fn4147(m, 16960771, 763)
	a = m.M
k:
	ah = -1
y:
	ai = ah
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto z
	}
	Fn2144(m, j)
	a = m.M
z:
	if ai != -1 {
		goto v
	}
	br = 0
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*int32)(unsafe.Add(a, uint32(dF+88)))
	if bs == br {
		bt = br
		goto aE
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = dG
aE:
	if bt == 0 {
		goto v
	}
	bu = 0
	dH = *(*int32)(unsafe.Add(a, _consts[16]))
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(dI+88)))
	if bv == bu {
		bw = bu
		goto aF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = dJ
aF:
	dK = Fn4118(m, bw, dH)
	a = m.M
	if dK == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dL = *(*int32)(unsafe.Add(a, _consts[16]))
	dM = Fn4103(m, dL, 16859356, b+112)
	a = m.M
	goto b
aq:
	dt = Fn1799(m, l1, D, bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto A
	}
	Fn2144(m, D)
	a = m.M
A:
	bf = dt
	goto ar
aC:
	dy = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+87))))
	if dz&1 == 0 {
		dA = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, dA, 16951298)
		a = m.M
		goto k
	}
	bk = 8
	E = *(*int32)(unsafe.Add(a, uint32(j+bk)))
	if !(uint32(bk) < uint32(E&-5)) {
		dB = *(*int32)(unsafe.Add(a, uint32(j+12)))
		ai = dB * (1 - E&3)
		goto aD
	}
	if E&3 == 2 {
		dC = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, dC, 16791257)
		a = m.M
		goto k
	}
	ae = int32(uint32(E) >> 3)
	bl = *(*int32)(unsafe.Add(a, uint32(j+ae<<2+8)))
	if uint32(E) < 16 {
		ah = bl
		goto y
	}
	af = ae<<2 + j + 4
	bm = ae + -1
	ag = bl
aH:
	if 3 < uint32(ag) {
		goto aI
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	bn = dD | ag<<30
	bo = bm + -1
	if 0 < bo {
		af = af + -4
		bm = bo
		ag = bn
		goto aH
	}
	ah = bn
	goto y
aI:
	dE = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, dE, 16900796)
	a = m.M
	goto k
aG:
	bx = -1
	by = 0
	dN = *(*int32)(unsafe.Add(a, _consts[15]))
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(dO+88)))
	if bz == by {
		bA = by
		goto aJ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	bA = dP
aJ:
	dQ = Fn4118(m, bA, dN)
	a = m.M
	if dQ == 0 {
		d = bx
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	dR = *(*int32)(unsafe.Add(a, _consts[33]))
	dS = Fn4103(m, dR, 16859305, b+96)
	a = m.M
	d = bx
	goto a
ap:
	if k != 20198636 {
		goto aK
	}
	Fn4718(m, h+32, l0, 0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if aj != 0 {
		am = aj
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2361(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	am = aj
B:
	if am == 0 {
		goto aL
	}
	d4 = Fn4137(m)
	a = m.M
C:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		o = -1
		goto e
	}
	ao = -1
	bJ = bI + ao
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		o = ao
		goto e
	}
	bK = ao
aM:
	Fn2144(m, k)
	a = m.M
	o = bK
	goto e
aK:
	dZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+87))))
	if d0&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
		d1 = *(*int32)(unsafe.Add(a, _consts[16]))
		d2 = Fn4103(m, d1, 16859356, h+16)
		a = m.M
		goto C
	}
	bD = 0
	ak = Fn3074(m, k, bD)
	a = m.M
	if ak == bD {
		goto C
	}
	Fn4718(m, h+32, l0, 0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bE != 0 {
		al = bE
		goto D
	}
	bF = Fn2366(m, ak)
	a = m.M
	if bF != 0 {
		goto aN
	}
	al = 1
D:
	Fn2365(m, ak)
	a = m.M
	am = al
	goto B
aN:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2361(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	al = 0
	goto D
aL:
	an = 0
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		o = an
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		o = an
		goto e
	}
	bK = an
	goto aM
an:
	if l != 20198636 {
		goto aO
	}
	Fn4718(m, i+32, l0, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ap != 0 {
		as = ap
		goto E
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2361(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	as = ap
E:
	if as == 0 {
		goto aP
	}
	ej = Fn4137(m)
	a = m.M
F:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		p = -1
		goto d
	}
	au = -1
	bS = bR + au
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		p = au
		goto d
	}
	bT = au
aQ:
	Fn2144(m, l)
	a = m.M
	p = bT
	goto d
aO:
	ee = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee+87))))
	if ef&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
		eg = *(*int32)(unsafe.Add(a, _consts[16]))
		eh = Fn4103(m, eg, 16859356, i+16)
		a = m.M
		goto F
	}
	bM = 0
	aq = Fn3074(m, l, bM)
	a = m.M
	if aq == bM {
		goto F
	}
	Fn4718(m, i+32, l0, 0)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if bN != 0 {
		ar = bN
		goto G
	}
	bO = Fn2366(m, aq)
	a = m.M
	if bO != 0 {
		goto aR
	}
	ar = 1
G:
	Fn2365(m, aq)
	a = m.M
	as = ar
	goto E
aR:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2361(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	ar = 0
	goto G
aP:
	at = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		p = at
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		p = at
		goto d
	}
	bT = at
	goto aQ
ag:
	ch = b + 264
	J = Fn3052(m, c)
	a = m.M
	if J != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ck = -1
aT:
	if ck < 0 {
		goto aU
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if e != 0 {
		goto aV
	}
aU:
	cl = -1
	cm = 0
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*int32)(unsafe.Add(a, uint32(eE+88)))
	if cn == cm {
		co = cm
		goto aW
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	co = eF
aW:
	if co != 0 {
		d = cl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	eG = *(*int32)(unsafe.Add(a, _consts[33]))
	eH = Fn4103(m, eG, 16859141, b+192)
	a = m.M
	d = cl
	goto a
ak:
	ep = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ep == 20190240 {
		goto aX
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto H
	}
	Fn2144(m, g)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	eq = *(*int32)(unsafe.Add(a, _consts[16]))
	er = Fn4103(m, eq, 16859356, b+176)
	a = m.M
	goto b
ah:
	ek = Fn1799(m, l1, F, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto I
	}
	Fn2144(m, F)
	a = m.M
I:
	bY = ek
	goto ai
aX:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	es = Fn1785(m, g, b+260, b+256, b+252, az)
	a = m.M
	if es != 0 {
		goto aY
	}
	I = 0
	X = az
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = I
	ez = Fn4462(m, f, b+264, 0)
	a = m.M
	if -1 < ez {
		goto a0
	}
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	eB = Fn1132(m, eA)
	a = m.M
	ac = I
	ad = X
	goto i
aY:
	b5 = 0
	n = b5
	V = 4
	q = b5
a1:
	G = *(*int32)(unsafe.Add(a, uint32(b)+256))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if b6 == 20150616 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	b7 = b + 160
	et = m.G0
	v = et - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b7
	b8 = v + 12
	Fn2994(m, b8)
	a = m.M
	eu = Fn3065(m, b8, 16978739, b7)
	a = m.M
	if -1 < eu {
		goto a3
	}
	Fn2998(m, v+12)
	a = m.M
	aA = 0
a4:
	m.G0 = v + 48
	if aA != 0 {
		w = aA
		goto l
	}
	goto o
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	I = cc
	X = H
	goto aZ
l:
	W = Fn3074(m, w, 0)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto J
	}
	Fn2144(m, w)
	a = m.M
J:
	if W == 0 {
		goto o
	}
	if n == 2147483647 {
		goto K
	}
	aB = Fn2366(m, W)
	a = m.M
	if aB == 0 {
		goto K
	}
	H = Fn2360(m, q, V)
	a = m.M
	if H != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	Fn2361(m, aB)
	a = m.M
a7:
	Fn2365(m, W)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	ex = Fn1132(m, ew)
	a = m.M
	ac = n
	ad = q
	goto i
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		w = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b9 + 1
	w = G
	goto l
a3:
	ev = Fn3011(m, v+12)
	a = m.M
	aA = ev
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(H+V+-4))) = aB
	Fn2365(m, W)
	a = m.M
	cc = n + 1
	ey = Fn1785(m, g, b+260, b+256, b+252, 0)
	a = m.M
	if ey != 0 {
		n = cc
		V = V + 4
		q = H
		goto a1
	}
	goto a5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	goto a7
a0:
	if I < 1 {
		goto a8
	}
	aC = X
	cd = I
a9:
	eC = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn2361(m, eC)
	a = m.M
	ce = cd + -1
	if ce != 0 {
		aC = aC + 4
		cd = ce
		goto a9
	}
a8:
	Fn2361(m, X)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
aV:
	cp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if cp == 20187664 {
		goto ba
	}
	if cp == 20216096 {
		goto bb
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto L
	}
	Fn2144(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	eI = *(*int32)(unsafe.Add(a, _consts[16]))
	eJ = Fn4103(m, eI, 16859356, b+240)
	a = m.M
	goto b
aS:
	eD = Fn1799(m, l1, J, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto M
	}
	Fn2144(m, J)
	a = m.M
M:
	ck = eD
	goto aT
m:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x
	eP = Fn4462(m, f, b+264, 0)
	a = m.M
	if -1 < eP {
		goto bc
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = Fn1132(m, eQ)
	a = m.M
	y = x
	z = N
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aL
	x = cA
	N = aL
	goto m
bd:
	aI = 0
	aa = aI
	t = aI
	u = aI
be:
	aJ = *(*int32)(unsafe.Add(a, uint32(e+16+aa)))
	if aJ == 20198636 {
		cP = t
		aP = u
		goto p
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN+87))))
	if eO&16 == 0 {
		cO = t
		aO = u
		goto q
	}
	cx = 0
	L = Fn3074(m, aJ, cx)
	a = m.M
	if L == cx {
		cN = t
		aN = u
		goto r
	}
	aK = Fn2366(m, L)
	a = m.M
	if aK == 0 {
		cF = L
		cG = t
		cH = u
		goto u
	}
	cy = aa + 4
	ab = Fn2360(m, u, cy)
	a = m.M
	if ab == 0 {
		cI = L
		cJ = t
		cK = u
		cL = aK
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab+aa))) = aK
	Fn2365(m, L)
	a = m.M
	cz = t + 1
	if aE != cz {
		aa = cy
		t = cz
		u = ab
		goto be
	}
	cA = aE
	aL = ab
	goto N
bf:
	aF = 0
	Y = aF
	r = aF
	s = aF
bg:
	eK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(eK+Y)))
	if aG == 20198636 {
		cP = r
		aP = s
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL+87))))
	if eM&16 == 0 {
		cO = r
		aO = s
		goto q
	}
	cu = 0
	K = Fn3074(m, aG, cu)
	a = m.M
	if K == cu {
		cN = r
		aN = s
		goto r
	}
	aH = Fn2366(m, K)
	a = m.M
	if aH == 0 {
		cF = K
		cG = r
		cH = s
		goto u
	}
	cv = Y + 4
	Z = Fn2360(m, s, cv)
	a = m.M
	if Z == 0 {
		cI = K
		cJ = r
		cK = s
		cL = aH
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Z+Y))) = aH
	Fn2365(m, K)
	a = m.M
	cw = r + 1
	if aD != cw {
		Y = cv
		r = cw
		s = Z
		goto bg
	}
	cA = aD
	aL = Z
	goto N
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 1 <= aE {
		goto bd
	}
	ct = 0
	x = ct
	N = ct
	goto m
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	cs = 0
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cs < aD {
		goto bf
	}
	x = 0
	N = cs
	goto m
bc:
	if x < 1 {
		goto bh
	}
	aM = N
	cB = x
bi:
	eS = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn2361(m, eS)
	a = m.M
	cC = cB + -1
	if cC != 0 {
		aM = aM + 4
		cB = cC
		goto bi
	}
bh:
	Fn2361(m, N)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eY, b, al, b7, am, eZ, b8, e0, b9, ca, cb, e1, cc, e2, cd, ce int32
	var cf, cg, ch, e3, ci, cj, ck, cl, cm, cn, co, a4, cp, a5, cq, cr int32
	var e4, e5, cs, ct, a6, cu, cv, d, e, f, e6, e7, e8, e9, a7, cw int32
	var cx, fa, fb, cy, cz, fc, a8, fd, cA, a9, ba, o, an, cB, cC, fe int32
	var bb, bc, cD, cE, cF, cG, cH, cI, cJ, bd, be, cK, cL, cM, bf, cN int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, cO, ao, bg, fp, cP, cQ int32
	var cR, cS, ap, cT, cU, cV, cW, cX, cY, bh, O, bi, fq, cZ, bj, fr int32
	var c0, c, P, x, aq, c1, c2, c3, Q, ar, fs, c4, c5, c6, j, A int32
	var ft, R, c7, c8, as, c9, da, S, at, fu, db, dc, au, dd, de, k int32
	var B, T, p, av, bk, df, bl, aw, fv, C, ax, ay, fw, dg, dh, bm int32
	var di, dj, bn, bo, bp, dk, dl, az, U, aA, i, l, n, q, aB, r int32
	var dm, dn, do, dp, dq, aC, bq, D, br, bs, dr, fx, bt, ds, dt, du int32
	var bu, bv, bw, aD, fy, dv, s, dw, dx, dy, aE, E, F, bx, aF, fz int32
	var by, dz, aG, bz, aH, fA, dA, G, aI, V, bA, dB, dC, dD, bB, aJ int32
	var H, bC, bD, fB, aK, W, t, dE, dF, I, X, fC, dG, fD, y, bE int32
	var dH, dI, Y, fE, bF, J, bG, fF, bH, dJ, fG, fH, K, u, fI, fJ int32
	var fK, fL, fM, fN, fO, v, fP, dK, dL, Z, dM, dN, fQ, aL, fR, dO int32
	var aM, fS, dP, aN, fT, dQ, dR, bI, bJ, dS, fU, fV int32
	var fW, dT, dU, dV, dW, w, aO, dX, aa, dY, bK, dZ, d0, d1, d2, fX int64
	var d3, d4, d5, bL, d6, bM, d7, d8, d9, aP, bN, ea, aQ, bO, eb, bP int64
	var ec, ed, ee, aR, bQ, ef, bR, ab, ac, aS, eg, ad, bS, bT, bU, eh int64
	var ei, ej, ae, af, ag, aT, ek, el, bV, em, en, bW, eo, bX, ep, eq int64
	var L, bY, bZ, aU, aV, er, b0, es, et, eu, ah, b1, ev, b2, ai, aj int64
	var h, g, ew, b3, N, ex, ey, aW, ez, eA, eB, eC, eD, fY, eE, aX int64
	var fZ, eF, eG, f0, eH, eI, b4, eJ, f1, eK, eL, eM, eN, eO, eP, aY int64
	var f2, b5, eQ int64
	var eR, f3, f4, eS, z, ak, eT, aZ, b6, a0, a1, a2, eU, a3, eV, eW float64
	var eX float64
	_, _ = e8, fe
	eY = m.G0
	b = eY - 112
	m.G0 = b
	al = b + 40
	if 10 <= uint32(l2) {
		goto P
	}
	b7 = 1
	d = b7
	e = 0
	f = b7
b:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(al+d))) = uint8(e)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if e6 != 1 {
		goto Q
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	a8 = e7
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a8)
	if 1 < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto a
	}
R:
	a9 = l1
	ba = 0
	o = l2 + -1
	an = l1 + 1
w:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	cC = cB + -48
	if 9 < uint32(cC&255) {
		bf = cB
		goto k
	}
	dT = base.I64_extend_i32_u(cC) & 255
	fe = base.B2i32(17 < uint32(o))
	if 17 < uint32(o) {
		goto S
	}
	bb = o
T:
	if bb == 0 {
		dW = dT
		goto U
	}
	bc = an
	cD = bb
	dU = dT
V:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	cF = cE + -48
	if 9 < uint32(cF&255) {
		bf = cE
		goto k
	}
	dV = dU*10 + base.I64_extend_i32_u(cF)&255
	cG = cD + -1
	if cG != 0 {
		bc = bc + 1
		cD = cG
		dU = dV
		goto V
	}
	dW = dV
U:
	if 17 < uint32(o) {
		goto W
	}
	cH = 1
X:
	cI = o + -18
	if uint32(o) < uint32(cI) {
		goto Y
	}
	cJ = cI
Z:
	bd = cJ
	be = cH
	w = dW
aa:
	if bd == 0 {
		goto ab
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cL = cK + -48
	if 9 < uint32(cL&255) {
		bf = cK
		goto k
	}
	cM = b + 16
	aO = 0
	dX = 10
	aa = 32
	dY = int64(uint64(w) >> (uint(aa) % 64))
	bK = 4294967295
	dZ = w & bK
	d0 = dX * dZ
	d1 = int64(uint64(d0)>>(uint(aa)%64)) + dX*dY
	d2 = d1&bK + aO*dZ
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = aO*w + aO + aO*dY + int64(uint64(d1)>>(uint(aa)%64)) + int64(uint64(d2)>>(uint(aa)%64))
	*(*int64)(unsafe.Add(a, uint32(cM))) = d2<<(uint(aa)%64) | d0&bK
	fX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if fX != 0 {
		goto l
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d4 = d3 + base.I64_extend_i32_u(cL)&255
	if uint64(d3) <= uint64(d4) {
		bd = bd + -1
		be = be + 1
		w = d4
		goto aa
	}
l:
	if 7 < uint32(l2) {
		goto ac
	}
	if l2 == 0 {
		goto a
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fi == 46 {
		goto c
	}
	if l2 == 1 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if fj == 46 {
		goto c
	}
	if l2 == 2 {
		goto a
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if fk == 46 {
		goto c
	}
	if l2 == 3 {
		goto a
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if fl == 46 {
		goto c
	}
	if l2 == 4 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if fm == 46 {
		goto c
	}
	if l2 == 5 {
		goto a
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if fn == 46 {
		goto c
	}
	if l2 == 6 {
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if fo != 46 {
		goto a
	}
c:
	bj = 0
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch fr + -43 {
	case 0:
		goto ad
	default:
		c = bj
		P = bj
	case 2:
		goto ae
	}
m:
	if uint32(l2) <= uint32(c) {
		goto a
	}
	x = l2 - c
	if uint32(x) < 8 {
		Q = c
		aP = 0
		goto x
	}
	aq = c
	c1 = x
	bL = 0
af:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1+aq)))
	bM = d6 + -3472328296227680304
	if (d6+5063812098665367110|bM)&-9187201950435737472 != 0 {
		Q = aq
		aP = bL
		goto x
	}
	d7 = bM*10 + int64(uint64(bM)>>8)
	d8 = 1095216660735
	d9 = int64(uint64(int64(uint64(d7)>>16)&d8*42949672960001+d7&d8*4294967296000100)>>32) + bL*100000000
	c2 = aq + 8
	c3 = c1 + -8
	if 7 < uint32(c3) {
		aq = c2
		c1 = c3
		bL = d9
		goto af
	}
	Q = c2
	aP = d9
x:
	if uint32(l2) <= uint32(Q) {
		j = Q
		aQ = aP
		goto y
	}
	ar = Q
	bN = aP
ag:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ar))))
	c4 = fs + -48
	if 9 < uint32(c4&255) {
		j = ar
		aQ = bN
		goto y
	}
	ea = bN*10 + base.I64_extend_i32_u(c4)&255
	c5 = ar + 1
	if l2 != c5 {
		ar = c5
		bN = ea
		goto ag
	}
	c6 = 0
	di = l2
	dj = l2
	bn = x
	bo = c6
	eh = ea
	bp = l1 + c
	ei = base.I64_extend_i32_u(x)
	dk = c6
	ej = 0
ah:
	dl = bn + bo
	if dl == 0 {
		J = bp
		goto e
	}
	az = di
	U = dl
	aA = dj
	i = bn
	l = bo
	ae = eh
	n = bp
	af = ei
	q = dk
	ag = ej
	aT = 0
n:
	if 20 <= uint32(U) {
		goto ai
	}
	t = 0
	h = ae
	g = ag
z:
	if aA != l2 {
		J = n
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	if g <= -23 {
		I = t
		goto f
	}
	if 37 < g {
		I = t
		goto f
	}
	if 9007199254740992 < uint64(h) {
		I = t
		goto f
	}
	if t != 0 {
		I = t
		goto f
	}
	if g < 23 {
		goto aj
	}
	ew = 0
	b3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)<<3)+uint32(_consts[45])))
	N = 32
	ex = int64(uint64(b3) >> (uint(N) % 64))
	ey = int64(uint64(h) >> (uint(N) % 64))
	aW = 4294967295
	ez = b3 & aW
	eA = h & aW
	eB = ez * eA
	eC = int64(uint64(eB)>>(uint(N)%64)) + ez*ey
	eD = eC&aW + ex*eA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ew*h + ew*b3 + ex*ey + int64(uint64(eC)>>(uint(N)%64)) + int64(uint64(eD)>>(uint(N)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eD<<(uint(N)%64) | eB&aW
	dE = 0
	fY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if fY != 0 {
		I = dE
		goto f
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)))
	if 9007199254740992 < uint64(eE) {
		I = dE
		goto f
	}
	z = base.F64_mul(base.F64_convert_i64_u(eE), float64(1e+22))
g:
	if P != 0 {
		goto ak
	}
	ak = z
al:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if Z != 2 {
		goto am
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if base.F64_gt(base.F64_abs(z), float64(2e+10)) != 0 {
		goto an
	}
	if dM&1 != 0 {
		goto ao
	}
A:
	bJ = 0
	aZ = base.F64_floor(ak)
	b6 = float64(1e+06)
B:
	a0 = base.F64_mul(base.F64_sub(ak, aZ), b6)
	eQ = base.I64_reinterpret_f64(a0)
	dS = base.I32_wrap_i64(int64(uint64(eQ)>>52)) & 2047
	if 1074 < uint32(dS) {
		eW = a0
		goto C
	}
	if 1021 < uint32(dS) {
		goto ap
	}
	eX = base.F64_mul(a0, float64(0))
aq:
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	fV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn10157(m, l0, base.I64_trunc_sat_f64_s(aZ), base.I32_trunc_sat_f64_u(eX), bJ, fU, fV)
	a = m.M
a:
	m.G0 = b + 112
	return
P:
	am = 5
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b8 = (eZ + -48) & 255
	if !(uint32(b8) <= 9) {
		d = 1
		e = am
		f = 1
		goto b
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	b9 = e0 + -48
	if !(uint32(b9&255) <= 9) {
		d = 1
		e = am
		f = 1
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if !(uint32((ca+-48)&255) <= 9) {
		d = 1
		e = am
		f = 1
		goto b
	}
	cb = 1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	cc = e1 + -48
	if 9 < uint32(cc&255) {
		d = cb
		e = am
		f = cb
		goto b
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if e2 != 45 {
		d = 1
		e = 3
		f = 1
		goto b
	}
	cd = 6
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if !(uint32((ce+-48)&255) <= 9) {
		d = 1
		e = cd
		f = 1
		goto b
	}
	cf = 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if 9 < uint32((cg+-48)&255) {
		d = cf
		e = cd
		f = cf
		goto b
	}
	ch = 1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if e3 != 45 {
		d = ch
		e = 3
		f = ch
		goto b
	}
	ci = 7
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if !(uint32((cj+-48)&255) <= 9) {
		d = 1
		e = ci
		f = 1
		goto b
	}
	ck = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if 9 < uint32((cl+-48)&255) {
		d = ck
		e = ci
		f = ck
		goto b
	}
	cm = 1
	cn = 20
	co = ce*10 + cg + -16
	a4 = co & 255
	if !(uint32(a4) <= 12) {
		d = cm
		e = cn
		f = 1
		goto b
	}
	cp = 255
	a5 = b9&cp*100 + b8*1000 + (ca*10+32)&254 + cc&cp
	cq = int32(1) << (uint(a4) % 32)
	if cq&5546 != 0 {
		a6 = 31
		goto D
	}
	if cq&2640 != 0 {
		goto ar
	}
	if a4 != 2 {
		d = cm
		e = cn
		f = 1
		goto b
	}
	cr = a5 & 65535
	e4 = base.I32_rem_u_s(cr, int32(100))
	if e4 == 0 {
		goto as
	}
	cs = a5 & 3
at:
	if cs != 0 {
		goto au
	}
	ct = 29
av:
	a6 = ct
D:
	cu = cl + cj*10
	if uint32((cu+-17)&255) < uint32(a6) {
		goto aw
	}
	cv = 1
	d = cv
	e = 21
	f = cv
	goto b
as:
	e5 = base.I32_rem_u_s(cr, int32(400))
	cs = e5
	goto at
ar:
	a6 = 30
	goto D
au:
	ct = 28
	goto av
aw:
	*(*uint8)(unsafe.Add(a, uint32(al)+4)) = uint8(co)
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(a5)
	d = 5
	e = cu + -16
	f = 0
	goto b
v:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch fd + -43 {
	case 0:
		goto ax
	default:
		goto R
	case 2:
		goto ay
	}
Q:
	e8 = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		a7 = 0
		goto az
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	a7 = e9
az:
	cw = 2
	if uint32(l2) < 11 {
		a8 = cw
		goto u
	}
	cx = a7 & 255
	if base.B2i32(cx == 95)|(base.B2i32(cx == 32)|base.B2i32(a7&223 == 84)) == 0 {
		a8 = cw
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+42))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	Fn10167(m, b+40, l1, l2, 11, fb)
	a = m.M
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cz == 2 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cy)
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fc
	fW = *(*int64)(unsafe.Add(a, uint32(b)+45))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = fW
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fa
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz
	goto a
ax:
	a9 = l1 + 1
	ba = 0
	o = l2 + -2
	an = l1 + 2
	goto w
ay:
	cA = 1
	a9 = l1 + cA
	ba = cA
	o = l2 + -2
	an = l1 + 2
	goto w
E:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	fg = *(*int32)(unsafe.Add(a, uint32(l3)))
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn10157(m, l0, d5, 0, ff, fg, fh)
	a = m.M
	goto a
k:
	if bf&255 != 46 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	cN = 0
	c = cN
	P = cN
	goto m
S:
	bb = 18
	goto T
W:
	cH = an + 18
	goto X
Y:
	cJ = 0
	goto Z
ab:
	if ba != 0 {
		goto aA
	}
	if w < 0 {
		goto l
	}
	d5 = w
	goto E
aA:
	if 9223372036854775808 < uint64(w) {
		goto l
	}
	d5 = 0 - w
	goto E
ac:
	cO = (l1 + 3) & -4
	if cO == l1 {
		goto aB
	}
	ao = cO - l1
	bg = 0
aC:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bg))))
	if fp == 46 {
		goto c
	}
	cP = bg + 1
	if ao != cP {
		bg = cP
		goto aC
	}
	cQ = l2 + -8
	if uint32(cQ) < uint32(ao) {
		O = ao
		goto F
	}
	cR = ao
	cS = cQ
aD:
	ap = cR
aE:
	cT = 16843008
	cU = l1 + ap
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = 774778414
	cX = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cY = -2139062144
	if (cT-(cV^cW)|cV)&(cT-(cX^cW)|cX)&cY != cY {
		O = ap
		goto F
	}
	bh = ap + 8
	if uint32(bh) <= uint32(cS) {
		ap = bh
		goto aE
	}
	O = bh
F:
	if l2 == O {
		goto a
	}
	bi = 0
aF:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+O+bi))))
	if fq == 46 {
		goto c
	}
	cZ = bi + 1
	if l2-O != cZ {
		bi = cZ
		goto aF
	}
	goto a
aB:
	cR = 0
	cS = l2 + -8
	goto aD
ad:
	c = 1
	P = bj
	goto m
ae:
	c0 = 1
	c = c0
	P = c0
	goto m
e:
	if uint32(x) < 3 {
		goto a
	}
	bG = c + 3
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bH = fF & 223
	if bH != 78 {
		goto o
	}
	dJ = l1 + c
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+1)))
	if fG&223 != 65 {
		goto o
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+2)))
	if fH&223 != 78 {
		goto o
	}
	dL = bG
	eS = math.Float64frombits(uint64(0x7ff8000000000000))
aG:
	if dL != l2 {
		goto a
	}
	z = eS
	goto g
y:
	A = j - c
	if uint32(l2) <= uint32(j) {
		goto G
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if ft != 46 {
		goto G
	}
	R = j + 1
	c7 = l2 - R
	if 8 <= uint32(c7) {
		goto aH
	}
	S = R
	aR = aQ
H:
	if uint32(l2) <= uint32(S) {
		au = S
		bR = aR
		goto I
	}
	at = S
	bQ = aR
aI:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+at))))
	db = fu + -48
	if 9 < uint32(db&255) {
		au = at
		bR = bQ
		goto I
	}
	ef = bQ*10 + base.I64_extend_i32_u(db)&255
	dc = at + 1
	if l2 != dc {
		at = dc
		bQ = ef
		goto aI
	}
	au = l2
	bR = ef
I:
	dd = au - R
	k = au
	B = dd
	ab = bR
	T = l1 + R
	ac = 0 - base.I64_extend_i32_u(dd)
aJ:
	p = l1 + c
	aS = base.I64_extend_i32_u(A)
	if uint32(l2) <= uint32(k) {
		di = j
		dj = k
		bn = A
		bo = B
		eh = ab
		bp = p
		ei = aS
		dk = T
		ej = ac
		goto ah
	}
	if k == 0 {
		J = p
		goto e
	}
	av = B + A
	if av == 0 {
		J = p
		goto e
	}
	eg = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if uint32(bk) < 65 {
		az = j
		U = av
		aA = k
		i = A
		l = B
		ae = ab
		n = p
		af = aS
		q = T
		ag = ac
		aT = eg
		goto n
	}
	if uint32(bk) < 91 {
		goto aK
	}
	df = 0
aL:
	if df|bk != 101 {
		az = j
		U = av
		aA = k
		i = A
		l = B
		ae = ab
		n = p
		af = aS
		q = T
		ag = ac
		aT = eg
		goto n
	}
	bl = 0
	aw = k + 1
	if uint32(l2) <= uint32(aw) {
		C = aw
		ax = bl
		goto p
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aw))))
	switch fv + -43 {
	case 0:
		goto aM
	default:
		C = aw
		ax = bl
	case 2:
		goto aN
	}
p:
	if uint32(l2) <= uint32(C) {
		J = p
		goto e
	}
	ay = C
	ad = 0
aO:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ay))))
	dg = fw + -48
	if 9 < uint32(dg&255) {
		bm = ay
		bT = ad
		goto aP
	}
	if ad < 268435456 {
		goto aQ
	}
	bS = ad
aR:
	dh = ay + 1
	if l2 != dh {
		ay = dh
		ad = bS
		goto aO
	}
	bm = l2
	bT = bS
aP:
	if bm == C {
		J = p
		goto e
	}
	if ax != 0 {
		goto aS
	}
	bU = bT
aT:
	az = j
	U = av
	aA = bm
	i = A
	l = B
	ae = ab
	n = p
	af = aS
	q = T
	ag = bU + ac
	aT = bU
	goto n
G:
	de = 0
	k = j
	B = de
	ab = aQ
	T = de
	ac = 0
	goto aJ
aH:
	c8 = c7
	as = R
	bO = aQ
aU:
	eb = *(*int64)(unsafe.Add(a, uint32(l1+as)))
	bP = eb + -3472328296227680304
	if (eb+5063812098665367110|bP)&-9187201950435737472 != 0 {
		S = as
		aR = bO
		goto H
	}
	ec = bP*10 + int64(uint64(bP)>>8)
	ed = 1095216660735
	ee = int64(uint64(int64(uint64(ec)>>16)&ed*42949672960001+ec&ed*4294967296000100)>>32) + bO*100000000
	c9 = as + 8
	da = c8 + -8
	if 7 < uint32(da) {
		c8 = da
		as = c9
		bO = ee
		goto aU
	}
	S = c9
	aR = ee
	goto H
aK:
	df = 32
	goto aL
aM:
	C = k + 2
	ax = bl
	goto p
aN:
	C = k + 2
	ax = 1
	goto p
aQ:
	bS = ad*10 + base.I64_extend_i32_u(dg)&255
	goto aR
aS:
	bU = 0 - bT
	goto aT
ai:
	aB = U + -19
	r = c
aV:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if dm != 48 {
		goto aW
	}
	dn = r + 1
	if 0-l2+dn != 0 {
		r = dn
		goto aV
	}
	do = aB - x
	if uint32(aB) < uint32(do) {
		goto aX
	}
	dp = do
aY:
	dt = l2
	du = dp
aZ:
	bu = l2
	bv = dt
	bw = du
J:
	if uint32(bu-bv) < uint32(bw) {
		goto a0
	}
	t = 0
	h = ae
	g = ag
	goto z
aW:
	dq = aB + (c - r)
	if uint32(aB) < uint32(dq) {
		goto a1
	}
	aC = dq
a2:
	bq = base.B2i32(uint32(r) < uint32(l2)) & base.B2i32(dm == 46)
	D = r + bq
	if uint32(D) < uint32(l2) {
		goto a3
	}
	bu = D
	bv = D
	bw = aC
	goto J
aX:
	dp = 0
	goto aY
a1:
	aC = 0
	goto a2
a3:
	br = D
	bs = l1 + bq + r
	dr = bq - l2 + r
a4:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if fx != 48 {
		bu = br
		bv = D
		bw = aC
		goto J
	}
	bt = 1
	ds = dr + bt
	if ds != 0 {
		br = br + bt
		bs = bs + bt
		dr = ds
		goto a4
	}
	dt = D
	du = aC
	goto aZ
a0:
	if az == c {
		s = 0
		goto K
	}
	aD = 0
a5:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(n+aD))))
	if fy != 48 {
		s = aD
		goto K
	}
	dv = aD + 1
	if i != dv {
		aD = dv
		goto a5
	}
	s = i
K:
	dw = 19
	if uint32(i-s) <= 7 {
		E = dw
		F = s
		L = 0
		goto h
	}
	ek = 0
	el = *(*int64)(unsafe.Add(a, uint32(n+s)))
	bV = el + -3472328296227680304
	if (el+5063812098665367110|bV)&-9187201950435737472 != ek {
		E = dw
		F = s
		L = ek
		goto h
	}
	em = bV*10 + int64(uint64(bV)>>8)
	en = 1095216660735
	bW = int64(uint64(int64(uint64(em)>>16)&en*42949672960001+em&en*4294967296000100) >> 32)
	dx = 11
	dy = 8
	aE = s + dy
	if uint32(dy) <= uint32(i-aE) {
		goto a6
	}
	E = dx
	F = aE
	L = bW
h:
	if uint32(i) <= uint32(F) {
		aG = E
		aU = L
		goto a7
	}
	bx = E
	aF = F
	bY = L
a8:
	if bx == 0 {
		W = aF
		ai = bY
		aj = af
		goto i
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(n+aF))))
	bZ = bY*10 + base.I64_extend_i32_u(fz+-48)&255
	by = bx + -1
	dz = aF + 1
	if i != dz {
		bx = by
		aF = dz
		bY = bZ
		goto a8
	}
	if by == 0 {
		W = i
		ai = bZ
		aj = af
		goto i
	}
	aG = by
	aU = bZ
a7:
	if q == 0 {
		goto a9
	}
	bz = 0
	if l == bz {
		G = bz
		goto q
	}
	if aU != 0 {
		G = bz
		goto q
	}
	aH = 0
ba:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(q+aH))))
	if fA != 48 {
		G = aH
		goto q
	}
	dA = aH + 1
	if l != dA {
		aH = dA
		goto ba
	}
	G = l
q:
	if uint32(aG) < 9 {
		aJ = aG
		H = G
		ah = aU
		goto r
	}
	aI = aG
	V = G
	bA = l - G
	aV = aU
bb:
	if uint32(bA) < 8 {
		aJ = aI
		H = V
		ah = aV
		goto r
	}
	er = *(*int64)(unsafe.Add(a, uint32(q+V)))
	b0 = er + -3472328296227680304
	if (er+5063812098665367110|b0)&-9187201950435737472 != 0 {
		aJ = aI
		H = V
		ah = aV
		goto r
	}
	es = b0*10 + int64(uint64(b0)>>8)
	et = 1095216660735
	eu = int64(uint64(int64(uint64(es)>>16)&et*42949672960001+es&et*4294967296000100)>>32) + aV*100000000
	dB = -8
	dC = 8
	dD = V + dC
	bB = aI + dB
	if uint32(dC) < uint32(bB) {
		aI = bB
		V = dD
		bA = bA + dB
		aV = eu
		goto bb
	}
	aJ = bB
	H = dD
	ah = eu
r:
	b1 = 0
	if uint32(l) <= uint32(H) {
		W = H
		ai = ah
		aj = b1
		goto i
	}
	bC = H
	bD = aJ + -1
	ev = ah
bc:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(q+bC))))
	b2 = ev*10 + base.I64_extend_i32_u(fB+-48)&255
	aK = bC + 1
	if uint32(l) <= uint32(aK) {
		W = aK
		ai = b2
		aj = b1
		goto i
	}
	if bD != 0 {
		bC = aK
		bD = bD + -1
		ev = b2
		goto bc
	}
	W = aK
	ai = b2
	aj = b1
i:
	t = 1
	h = ai
	g = aT - base.I64_extend_i32_u(W) + aj
	goto z
a6:
	eo = *(*int64)(unsafe.Add(a, uint32(n+aE)))
	bX = eo + -3472328296227680304
	if (eo+5063812098665367110|bX)&-9187201950435737472 != 0 {
		E = dx
		F = aE
		L = bW
		goto h
	}
	ep = bX*10 + int64(uint64(bX)>>8)
	eq = 1095216660735
	E = 3
	F = s + 16
	L = int64(uint64(int64(uint64(ep)>>16)&eq*42949672960001+ep&eq*4294967296000100)>>32) + bW*100000000
	goto h
a9:
	Fn8672(m, 19631636, 43, 20091436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	f4 = *(*float64)(unsafe.Add(a, uint32(20102552-dF<<3)))
	z = base.F64_div(eR, f4)
	goto g
f:
	Fn11256(m, b+80, g, h)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		Y = X
		aY = aX
		goto L
	}
	if X < 0 {
		Y = X
		aY = aX
		goto L
	}
	Fn11256(m, b+96, g, h+1)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != fC {
		goto be
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if aX == fZ {
		bF = X
		b5 = aX
		goto M
	}
be:
	dG = b + 96
	eF = base.I64_clz(h)
	eG = h << (uint(eF) % 64)
	fD = m.G0
	y = fD - 32
	m.G0 = y
	bE = base.I32_wrap_i64(g) + 342
	if 650 < uint32(bE) {
		goto bf
	}
	dH = bE << 4
	f0 = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[46])))
	eH = 0
	Fn12736(m, y+16, f0, eH, eG, eH)
	a = m.M
	eI = *(*int64)(unsafe.Add(a, uint32(y)+16))
	b4 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	eJ = 511
	if b4&eJ != eJ {
		eN = eI
		eO = b4
		goto bg
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[47])))
	eK = 0
	Fn12736(m, y, f1, eK, eG, eK)
	a = m.M
	eL = *(*int64)(unsafe.Add(a, uint32(y)+8))
	eM = eL + eI
	eN = eM
	eO = base.I64_extend_i32_u(base.B2i32(uint64(eM) < uint64(eL))) + b4
bg:
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(dG))) = eN
	m.G0 = y + 32
	eP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	dI = base.I32_wrap_i64(int64(uint64(eP)>>63)) ^ 1
	Y = base.I32_wrap_i64(g)*217706>>16 - (dI + base.I32_wrap_i64(eF)) + -31692
	aY = eP << (uint(base.I64_extend_i32_u(dI)) % 64)
L:
	if -1 < Y {
		bF = Y
		b5 = aY
		goto M
	}
	Fn11257(m, b+96, b+40, aY, Y+32768)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bF = fE
	b5 = f2
M:
	z = base.F64_reinterpret_i64(base.I64_extend_i32_u(bF)<<52 | b5)
	goto g
aj:
	dF = base.I32_wrap_i64(g)
	eR = base.F64_convert_i64_u(h)
	if g < 0 {
		goto bd
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(dF<<3)+uint32(_consts[48])))
	z = base.F64_mul(f3, eR)
	goto g
bf:
	Fn8611(m, bE, 651, 20102344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(x) < 8 {
		goto bh
	}
	if bH != 73 {
		goto a
	}
	K = l1 + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if u&223 != 78 {
		v = u
		goto d
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if fI&223 != 70 {
		v = u
		goto d
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bG))))
	if fJ&223 != 73 {
		v = u
		goto d
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if fK&223 != 78 {
		v = u
		goto d
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	if fL&223 != 73 {
		v = u
		goto d
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	if fM&223 != 84 {
		v = u
		goto d
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+7)))
	if fN&223 != 89 {
		v = u
		goto d
	}
	dK = c | 8
bi:
	dL = dK
	eS = math.Float64frombits(uint64(0x7ff0000000000000))
	goto aG
d:
	if v&223 != 78 {
		goto a
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c)+2)))
	if fP&223 != 70 {
		goto a
	}
	dK = bG
	goto bi
bh:
	if bH != 73 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c)+1)))
	v = fO
	goto d
ak:
	ak = base.F64_neg(z)
	goto al
s:
	bJ = dN
	aZ = base.F64_floor(ak)
	b6 = float64(1000)
	goto B
j:
	if Z == 1 {
		goto bj
	}
	eT = float64(1e+06)
bk:
	bJ = Z
	aZ = base.F64_floor(ak)
	b6 = eT
	goto B
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bI)
	goto a
N:
	bI = 25
	goto t
bl:
	aN = 0
bm:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aN))))
	if fT == 46 {
		goto bn
	}
	dQ = aN + 1
	if l2 == dQ {
		goto j
	}
	aN = dQ
	goto bm
bo:
	aM = 0
bp:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aM))))
	if fS == 46 {
		goto bq
	}
	dP = aM + 1
	if l2 == dP {
		goto s
	}
	aM = dP
	goto bp
ao:
	aL = 0
br:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aL))))
	if fR == 46 {
		goto bs
	}
	dO = aL + 1
	if l2 == dO {
		goto A
	}
	aL = dO
	goto br
am:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if fQ != 0 {
		goto bl
	}
	goto j
an:
	dN = 1
	if dM&dN != 0 {
		goto bo
	}
	goto s
bs:
	if 4294967289 <= uint32(aL-l2) {
		goto A
	}
	goto N
bq:
	if 4294967292 <= uint32(aM-l2) {
		goto s
	}
	bI = 27
	goto t
bn:
	dR = l2 + (aN ^ -1)
	if Z != 1 {
		goto bt
	}
	if !(uint32(dR) <= 3) {
		bI = 27
		goto t
	}
bt:
	if Z != 0 {
		goto j
	}
	if uint32(dR) < 7 {
		goto j
	}
	goto N
bj:
	eT = float64(1000)
	goto bk
C:
	eX = eW
	goto aq
ap:
	a1 = base.F64_abs(a0)
	a2 = base.F64_sub(base.F64_add(base.F64_add(a1, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a1)
	if base.F64_gt(a2, float64(0.5)) == 0 {
		goto bu
	}
	a3 = base.F64_add(base.F64_add(a1, a2), float64(-1))
O:
	if eQ < 0 {
		goto bv
	}
	eV = a3
bw:
	eW = eV
	goto C
bu:
	eU = base.F64_add(a1, a2)
	if base.F64_le(a2, float64(-0.5)) == 0 {
		a3 = eU
		goto O
	}
	a3 = base.F64_add(eU, float64(1))
	goto O
bv:
	eV = base.F64_neg(a3)
	goto bw
}
func Fn10311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eh, b, ei, bI, aB, ej, ek, bJ, aC, bK, el, bL, em, V, aD, aE int32
	var en, aF, z, bM, bN, eo, ep, eq, er, es, J, aG, et, c, eu, aH int32
	var ev, ew, ex, ey, ez, eA, W, K, eB, eC, bO, bP, eD, eE, eF, t int32
	var eG, X, Y, Z, bQ, bR, eH, bS, bT, aa, eI, bU, aI, bV, p, aJ int32
	var aK, eJ, bW, eK, bX, eL, bY, bZ, eM, L, N, O, P, aL, b0, b1 int32
	var b2, E, b3, eN, eO, ab, eP, eQ, b4, b5, b6, eR, eS, b7, b8, b9 int32
	var ca, cb, eT, aM, cc, F, eU, cd, ce, i, cf, cg, aN, aO, ch, ci int32
	var aP, aQ, cj, ck, ac, eV, cl, eW, cm, eX, aR, eY, eZ, e0, aS, cn int32
	var co, cp, ad, e1, j, f, cq, cr, aT, aU, cs, ct, aV, aW, cu, cv int32
	var ae, e2, cw, e3, cx, e4, aX, e5, e6, e7, aY, cy, cz, cA, af, e8 int32
	var k, g, cB, cC, aZ, a0, cD, cE, a1, a2, cF, cG, ag, e9, cH, fa int32
	var cI, fb, a3, fc, fd, fe, a4, cJ, cK, cL, ah, ff, l, h, cM, cN int32
	var a5, a6, cO, cP, a7, a8, cQ, cR, ai, fg, cS, fh, cT, fi, a9, fj int32
	var fk, fl, ba, cU, cV, cW, aj, cX, fm, fn, fo, fp, fq, bb, ak, al int32
	var fr, G, bc, cY, cZ, fs, c0, c1, bd, be, ft, fu, fv, fw, fx, bf int32
	var fy, fz, fA, fB, bg, u, c2, c3, fC, fD, fE, bh, am, an, fF, H int32
	var bi, c4, c5, fG, c6, c7, bj, bk, fH, fI, fJ, fK, fL, bl, fM, fN int32
	var fO, fP, bm, v, c8, c9, fQ, da, fR, d, fS, fT, bn, bo, fU, bp int32
	var fV, fW, fX, fY, db, Q, bq, fZ, A, q, dc, dd, de, f0, e, f1 int32
	var f2, br, bs, f3, bt, f4, f5, f6, f7, df, R, bu, f8, B, r, dg int32
	var dh, f9, ga, gb, gc, di, I, dj, gd, ge, gf, gg, bv, n, o, dk int32
	var dl, bw, bx, dm, dn, by, bz, do, dp, ao, gh, dq, gi, dr, gj, bA int32
	var gk, gl, gm, bB, ds, dt, du, ap, gn, dv, gp, gq, gr, gs, w, gt int32
	var x, gu, S, bC, gv, C, s, dw, dx, bD, dy, dz, T, dA, dB, bE int32
	var D, dC, dD, gw, gx, gy, gz, gA, gB, gC, gD, y, dE, gE, gF, dF int32
	var dG, gG, dH, dI int32
	var gH, gI, gJ, gK, gL, gM, dJ, gN, gO, gP, gQ, gR, bF, dK, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, aq, g2, g3, g4, U, g5, g6, g7 int64
	var g8, g9, ha, dL, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int64
	var ar, hn, ho, hp, hq, hr, hs, ht, hu, hv, as, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, at, hF, hG, hH, hI, hJ, hK, hL, hM, hN, au, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, av, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, aw, h6, h7, h8, h9, ia, ib, ic, id, ie, ax, ig, ih, ii int64
	var ij, ik, il, im, in, io, ay, dM, dN, dO, dP, ip, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, dQ, dR, dS, dT, dU, iz, iA, dV, dW, dX, dY int64
	var dZ, bG, bH, d0, d1, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, az, iQ, iR, iS, iT, iU, iV, iW, iX, iY, aA, iZ int64
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, d2, d3, i9, ja, jb, jc, jd int64
	var je, d4, d5, d6, d7, d8, d9, ea, eb, ec, jf, jg, jh, ji, ed, ee int64
	var ef, eg, jj, jk, jl, jm int64
	_, _ = gn, gu
	eh = m.G0
	b = eh - 352
	m.G0 = b
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bI == 2 {
		goto O
	}
	aB = bI
P:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+101)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+102)))
	Fn10153(m, b+24, l2, aB&3, ej, ek)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bJ == -1 {
		goto Q
	}
	if bJ != 0 {
		goto R
	}
	if aB&1 == 0 {
		goto S
	}
R:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
a:
	m.G0 = b + 352
	return
O:
	aB = ei
	goto P
T:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T != 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dA
	goto a
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = dz
	if dz != 0 {
		goto a
	}
	Fn2144(m, bD)
	a = m.M
	goto a
p:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = hd
	eU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	cd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	if cc == 2 {
		goto V
	}
	i = b + 68
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if cf&cg != 0 {
		goto W
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if aN == aO {
		goto X
	}
	ac = base.B2i32(uint32(aO) < uint32(aN)) - base.B2i32(uint32(aN) < uint32(aO))
q:
	if ac != 0 {
		cp = ac
		goto r
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	cl = 60
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cm = 3600
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	aR = eV*cl + eW*cm + eX
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aS = eY*cl + eZ*cm + e0
	if aR == aS {
		goto Y
	}
	ad = base.B2i32(uint32(aS) < uint32(aR)) - base.B2i32(uint32(aR) < uint32(aS))
g:
	if 0 < base.I32_extend8_s(ad) {
		goto Z
	}
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e1 == 2 {
		goto aa
	}
	j = b + 68
	f = l1 + 20
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if cq&cr != 0 {
		goto ab
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aT == aU {
		goto ac
	}
	ae = base.B2i32(uint32(aU) < uint32(aT)) - base.B2i32(uint32(aT) < uint32(aU))
s:
	if ae != 0 {
		cA = ae
		goto t
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	cw = 60
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	cx = 3600
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	aX = e2*cw + e3*cx + e4
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aY = e5*cw + e6*cx + e7
	if aX == aY {
		goto ad
	}
	af = base.B2i32(uint32(aY) < uint32(aX)) - base.B2i32(uint32(aX) < uint32(aY))
h:
	if -1 < base.I32_extend8_s(af) {
		goto ae
	}
aa:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if e8 == 2 {
		goto af
	}
	k = b + 68
	g = l1 + 40
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if cB&cC != 0 {
		goto ag
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if aZ == a0 {
		goto ah
	}
	ag = base.B2i32(uint32(a0) < uint32(aZ)) - base.B2i32(uint32(aZ) < uint32(a0))
u:
	if ag != 0 {
		cL = ag
		goto v
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	cH = 60
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cI = 3600
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	a3 = e9*cH + fa*cI + fb
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	a4 = fc*cH + fd*cI + fe
	if a3 == a4 {
		goto ai
	}
	ah = base.B2i32(uint32(a4) < uint32(a3)) - base.B2i32(uint32(a3) < uint32(a4))
i:
	if base.I32_extend8_s(ah) < 0 {
		goto aj
	}
af:
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ff == 2 {
		goto ak
	}
	l = b + 68
	h = l1 + 60
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if cM&cN != 0 {
		goto al
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if a5 == a6 {
		goto am
	}
	ai = base.B2i32(uint32(a6) < uint32(a5)) - base.B2i32(uint32(a5) < uint32(a6))
w:
	if ai != 0 {
		cW = ai
		goto x
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	cS = 60
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	cT = 3600
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	a9 = fg*cS + fh*cT + fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ba = fj*cS + fk*cT + fl
	if a9 == ba {
		goto an
	}
	aj = base.B2i32(uint32(ba) < uint32(a9)) - base.B2i32(uint32(a9) < uint32(ba))
j:
	if base.I32_extend8_s(aj) < 1 {
		goto ao
	}
ak:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if cX == 2 {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn10430(m, b+232, cX, fm)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fn == 0 {
		goto ap
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dP
	ip = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dO
	iq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dN
	ir = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dM
	is = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = is
	fo = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fo
	if F != 0 {
		goto b
	}
	goto a
y:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eT
	hb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = hc
	aM = b9
	cc = ca
	F = cb
	goto p
e:
	Fn9637(m, b+24)
	a = m.M
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(b))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b8 == -1 {
		T = b7
		goto d
	}
	b9 = b7
	ca = b8
	cb = 0
	goto y
z:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ha
	eS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
A:
	aL = b + 192 | 4
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if b1 == 0 {
		goto aq
	}
	b2 = b1
	E = b0
ar:
	Fn9357(m, E+16)
	a = m.M
	b3 = E + 56
	eN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if eN == -1 {
		goto as
	}
	Fn9358(m, b3)
	a = m.M
as:
	eO = *(*int32)(unsafe.Add(a, uint32(E)))
	if eO != -1 {
		goto at
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+4)))
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if eP < eQ {
		goto au
	}
	Fn8601(m, ab)
	a = m.M
f:
	b6 = b2 + -1
	if b6 != 0 {
		b2 = b6
		E = E + 72
		goto ar
	}
aq:
	eR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eR == 0 {
		goto av
	}
	Fn12725(m, b0)
	a = m.M
av:
	goto z
aw:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((ep+-1)&255) {
		goto ax
	}
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(eq)
ax:
	er = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10168(m, b+192, er, 0, 2)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch es + 1 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	Fn9637(m, b+192)
	a = m.M
	goto z
Q:
	aC = b + 24 | 4
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch el {
	default:
	case 1:
		goto aA
	case 2:
		bL = bK
		goto B
	}
C:
	em = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = em
	gM = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gM
	dJ = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dJ
	V = base.I32_wrap_i64(dJ)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aD == -1 {
		T = V
		goto d
	}
	aE = base.B2i32(V == 2)
	if aE == 0 {
		b9 = V
		ca = aD
		cb = aE
		goto y
	}
	Fn8848(m, b+232, b|4)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if en == 0 {
		aM = V
		cc = aD
		F = aE
		goto p
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gQ
	Fn10400(m, b+308, b+192)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = Fn12723(m, 72)
	a = m.M
	if z == 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bM {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bM + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = -2147483574
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aF
	bN = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	gR = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = gR
	eo = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = eo
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
B:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bL)
	goto C
aA:
	if bK&255 != 0 {
		goto C
	}
	bL = 0
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g6
	Fn9637(m, b+24)
	a = m.M
	goto a
az:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aa == 0 {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bU = 0
	aI = bU
	bV = bU
aC:
	p = eI + aI*72
	aJ = aI
aD:
	aK = p + 16
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if eJ == -2147483583 {
		goto aE
	}
	bW = aJ + 1
	if aa != bW {
		p = p + 72
		aJ = bW
		goto aD
	}
	if bV&1 != 0 {
		goto D
	}
	goto A
ay:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	dK = bF & 65535
	J = b + 232
	aG = b + 112
	et = m.G0
	c = et - 80
	m.G0 = c
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if eu != 1 {
		goto aF
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Fn8826(m, c+8)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ew == 1 {
		goto aG
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if ev == ey {
		goto aH
	}
	Fn8826(m, c+8)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ez == 1 {
		goto aI
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(eA)))
	K = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < K {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = K + 1
	if K == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = K
	if K != 0 {
		goto l
	}
	Fn2144(m, W)
	a = m.M
l:
	Fn8852(m, J, b+116)
	a = m.M
E:
	m.G0 = c + 80
	t = base.I32_wrap_i64(int64(uint64(bF) >> 32))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+232)))
	if eG != 1 {
		goto aJ
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g1
	X = 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(dK == 0) == 0 {
		goto aK
	}
	L = X
	N = Y
	O = t
	P = Z
	U = aq
	goto c
aI:
	gW = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gZ
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gV
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eE = 0
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(aG)+2))
	*(*int32)(unsafe.Add(a, uint32(J)+2)) = eF
	goto E
aH:
	eB = 0
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eB)
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+15)))
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(eC)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+13)))
	bP = 8
	eD = bO<<(uint(bP)%32) | int32(uint32(bO)>>(uint(bP)%32))
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(eD)
	goto E
aJ:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+234))
	if dK == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
	goto e
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(bQ <= 1073741823) {
		L = X
		N = Y
		O = t
		P = Z
		U = aq
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		L = X
		N = Y
		O = t
		P = Z
		U = aq
		goto c
	}
	Fn2144(m, t)
	a = m.M
	L = X
	N = Y
	O = t
	P = Z
	U = aq
	goto c
aL:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	L = 0
	N = aa
	O = eM
	P = aK
	U = g4
	goto c
D:
	goto aL
aE:
	eK = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bX
	g2 = *(*int64)(unsafe.Add(a, uint32(p)+20))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g2
	Fn9357(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -2147483573
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bX
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = g3
	eL = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = eL
	bY = 1
	bZ = aJ + bY
	if bZ != aa {
		aI = bZ
		bV = bY
		goto aC
	}
	goto D
at:
	Fn9645(m, E)
	a = m.M
	goto f
au:
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b4 {
		goto f
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b5
	if b5 != 0 {
		goto f
	}
	Fn2144(m, ab)
	a = m.M
	goto f
m:
	if F == 0 {
		goto a
	}
	goto b
F:
	S = b + 136
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	gv = m.G0
	C = gv - 48
	m.G0 = C
	s = Fn12722(m, 72)
	a = m.M
	if s == 0 {
		goto aM
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dw {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dw + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bC
	dx = -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dx
	je = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = je
	d4 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = d8
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = d8
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = d7
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = d6
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = d5
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = C + 48
	goto m
G:
	gu = 0
	i9 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i9
	ja = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jb
	jc = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jc
	jd = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jd
	goto F
aO:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	gt = m.G0
	x = gt - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(x))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 351
	d3 = 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(d3)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(d3)%64) | base.I64_extend_i32_u(x)
	Fn8594(m, 16780435, x+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	gs = m.G0
	w = gs - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(w))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 351
	d2 = 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(d2)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(d2)%64) | base.I64_extend_i32_u(w)
	Fn8594(m, 16780435, w+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if dv == -1 {
		T = aM
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	gq = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10435(m, b+232, dv, gp, ce, cd, gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gr == -1 {
		T = aM
		goto d
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i8
	if F != 0 {
		goto b
	}
	goto a
ap:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn10431(m, b+112, f9)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ga != 2 {
		goto aQ
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	gc = m.G0
	di = 16
	I = gc - di
	m.G0 = I
	dj = gb & 255
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[55]))))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(dj<<2)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(I))) = ge
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(I)
	Fn9351(m, b+272, 16779659, I+8)
	a = m.M
	m.G0 = I + di
	bG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = bH
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bH
	iB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = d0
	iC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = d1
	iD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bG
	iE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iE
	gf = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gf
	goto m
ao:
	de = b + 244
	f0 = m.G0
	e = f0 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+76)
	f1 = Fn8682(m, e+4, 19618064, 16780778, e+16)
	a = m.M
	if f1 != 0 {
		goto aR
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f2 != br {
		bt = br
		goto aS
	}
	bs = 1
	Fn8631(m, e+4, br, bs, bs, bs)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = f3
aS:
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f5 = 84
	*(*uint8)(unsafe.Add(a, uint32(f4+bt))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bt + 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(h)
	f6 = Fn8682(m, e+4, 19618064, 16780778, e+16)
	a = m.M
	if f6 == 0 {
		goto aT
	}
aR:
	Fn8600(m, 20089860, 55, e+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	da = b + 244
	fR = m.G0
	d = fR - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+56)
	fS = Fn8682(m, d+4, 19618064, 16780778, d+16)
	a = m.M
	if fS != 0 {
		goto aU
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fT != bn {
		bp = bn
		goto aV
	}
	bo = 1
	Fn8631(m, d+4, bn, bo, bo, bo)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = fU
aV:
	fV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fW = 84
	*(*uint8)(unsafe.Add(a, uint32(fV+bp))) = uint8(fW)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp + 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(g)
	fX = Fn8682(m, d+4, 19618064, 16780778, d+16)
	a = m.M
	if fX == 0 {
		goto aW
	}
aU:
	Fn8600(m, 20089860, 55, d+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+36)
	fD = Fn8682(m, b+232, 19618064, 16780778, b+192)
	a = m.M
	if fD != 0 {
		goto H
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fE != bh {
		bl = bh
		goto J
	}
	am = b + 232
	an = 1
	fF = m.G0
	H = fF - 16
	m.G0 = H
	bi = an + bh
	if uint32(an) <= uint32(bi) {
		goto aX
	}
	c4 = 0
	Fn8633(m, c4, c4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+16)
	fp = Fn8682(m, b+232, 19618064, 16780778, b+192)
	a = m.M
	if fp != 0 {
		goto I
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fq != bb {
		bf = bb
		goto K
	}
	ak = b + 232
	al = 1
	fr = m.G0
	G = fr - 16
	m.G0 = G
	bc = al + bb
	if uint32(al) <= uint32(bc) {
		goto aY
	}
	cY = 0
	Fn8633(m, cY, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = cp
	goto g
X:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aP == aQ {
		goto aZ
	}
	ac = base.B2i32(uint32(aQ) < uint32(aP)) - base.B2i32(uint32(aP) < uint32(aQ))
	goto q
W:
	if cg == 0 {
		goto a0
	}
	he = Fn8851(m, b+84)
	a = m.M
	hf = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ar = he - hf + hg*3600 + hh*60 + hi
a1:
	if cf == 0 {
		goto a2
	}
	hn = Fn8851(m, l1+16)
	a = m.M
	ho = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	as = hn - ho + hp*3600 + hq*60 + hr
a3:
	if ar == as {
		goto a4
	}
	ad = base.B2i32(as < ar) - base.B2i32(ar < as)
	goto g
a0:
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	hk = Fn8851(m, b+84)
	a = m.M
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ar = hj*3600 + hk + hl*60 + hm
	goto a1
a2:
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ht = Fn8851(m, l1+16)
	a = m.M
	hu = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	as = hs*3600 + ht + hu*60 + hv
	goto a3
a4:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = base.B2i32(uint32(ci) < uint32(ch)) - base.B2i32(uint32(ch) < uint32(ci))
	goto r
aZ:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	ac = base.B2i32(uint32(ck) < uint32(cj)) - base.B2i32(uint32(cj) < uint32(ck))
	goto q
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = base.B2i32(uint32(co) < uint32(cn)) - base.B2i32(uint32(cn) < uint32(co))
	goto g
t:
	af = cA
	goto h
ac:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aV == aW {
		goto a5
	}
	ae = base.B2i32(uint32(aW) < uint32(aV)) - base.B2i32(uint32(aV) < uint32(aW))
	goto s
ab:
	if cr == 0 {
		goto a6
	}
	hw = Fn8851(m, b+84)
	a = m.M
	hx = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	at = hw - hx + hy*3600 + hz*60 + hA
a7:
	if cq == 0 {
		goto a8
	}
	hF = Fn8851(m, l1+36)
	a = m.M
	hG = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	hH = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	au = hF - hG + hH*3600 + hI*60 + hJ
a9:
	if at == au {
		goto ba
	}
	af = base.B2i32(au < at) - base.B2i32(at < au)
	goto h
a6:
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	hC = Fn8851(m, b+84)
	a = m.M
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	at = hB*3600 + hC + hD*60 + hE
	goto a7
a8:
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hL = Fn8851(m, l1+36)
	a = m.M
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	au = hK*3600 + hL + hM*60 + hN
	goto a9
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cA = base.B2i32(uint32(ct) < uint32(cs)) - base.B2i32(uint32(cs) < uint32(ct))
	goto t
a5:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	ae = base.B2i32(uint32(cv) < uint32(cu)) - base.B2i32(uint32(cu) < uint32(cv))
	goto s
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = base.B2i32(uint32(cz) < uint32(cy)) - base.B2i32(uint32(cy) < uint32(cz))
	goto h
v:
	ah = cL
	goto i
ah:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if a1 == a2 {
		goto bb
	}
	ag = base.B2i32(uint32(a2) < uint32(a1)) - base.B2i32(uint32(a1) < uint32(a2))
	goto u
ag:
	if cC == 0 {
		goto bc
	}
	hO = Fn8851(m, b+84)
	a = m.M
	hP = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	av = hO - hP + hQ*3600 + hR*60 + hS
bd:
	if cB == 0 {
		goto be
	}
	hX = Fn8851(m, l1+56)
	a = m.M
	hY = int64(*(*int32)(unsafe.Add(a, uint32(g)+4)))
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aw = hX - hY + hZ*3600 + h0*60 + h1
bf:
	if av == aw {
		goto bg
	}
	ah = base.B2i32(aw < av) - base.B2i32(av < aw)
	goto i
bc:
	hT = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hU = Fn8851(m, b+84)
	a = m.M
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	av = hT*3600 + hU + hV*60 + hW
	goto bd
be:
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	h3 = Fn8851(m, l1+56)
	a = m.M
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aw = h2*3600 + h3 + h4*60 + h5
	goto bf
bg:
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cL = base.B2i32(uint32(cE) < uint32(cD)) - base.B2i32(uint32(cD) < uint32(cE))
	goto v
bb:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	ag = base.B2i32(uint32(cG) < uint32(cF)) - base.B2i32(uint32(cF) < uint32(cG))
	goto u
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = base.B2i32(uint32(cK) < uint32(cJ)) - base.B2i32(uint32(cJ) < uint32(cK))
	goto i
x:
	aj = cW
	goto j
am:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if a7 == a8 {
		goto bh
	}
	ai = base.B2i32(uint32(a8) < uint32(a7)) - base.B2i32(uint32(a7) < uint32(a8))
	goto w
al:
	if cN == 0 {
		goto bi
	}
	h6 = Fn8851(m, b+84)
	a = m.M
	h7 = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	ax = h6 - h7 + h8*3600 + h9*60 + ia
bj:
	if cM == 0 {
		goto bk
	}
	ig = Fn8851(m, l1+76)
	a = m.M
	ih = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	ii = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	ij = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ay = ig - ih + ii*3600 + ij*60 + ik
bl:
	if ax == ay {
		goto bm
	}
	aj = base.B2i32(ay < ax) - base.B2i32(ax < ay)
	goto j
bi:
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	ic = Fn8851(m, b+84)
	a = m.M
	id = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	ax = ib*3600 + ic + id*60 + ie
	goto bj
bk:
	il = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	im = Fn8851(m, l1+76)
	a = m.M
	in = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	io = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ay = il*3600 + im + in*60 + io
	goto bl
bm:
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cW = base.B2i32(uint32(cP) < uint32(cO)) - base.B2i32(uint32(cO) < uint32(cP))
	goto x
bh:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	ai = base.B2i32(uint32(cR) < uint32(cQ)) - base.B2i32(uint32(cQ) < uint32(cR))
	goto w
an:
	cU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = base.B2i32(uint32(cV) < uint32(cU)) - base.B2i32(uint32(cU) < uint32(cV))
	goto j
K:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fz = 84
	*(*uint8)(unsafe.Add(a, uint32(fy+bf))) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bf + 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(l1)
	fA = Fn8682(m, b+232, 19618064, 16780778, b+192)
	a = m.M
	if fA != 0 {
		goto I
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fB
	it = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = it
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = Fn12723(m, 72)
	a = m.M
	if u == 0 {
		goto aP
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bg
	c3 = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	iu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = iu
	fC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = fC
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = c3
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto m
bo:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bf = fx
	goto K
aY:
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	fs = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c0 = 8
	c1 = cZ << 1
	if uint32(bc) < uint32(c1) {
		goto bp
	}
	bd = bc
bq:
	if uint32(bd) < uint32(c0) {
		goto br
	}
	be = bd
bs:
	Fn8635(m, G+4, cZ, fs, be, al, al)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ft != 1 {
		goto bt
	}
	fu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8633(m, fu, fv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	bd = c1
	goto bq
br:
	be = c0
	goto bs
bt:
	fw = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = be
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = fw
	m.G0 = G + 16
	goto bo
J:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fN = 84
	*(*uint8)(unsafe.Add(a, uint32(fM+bl))) = uint8(fN)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bl + 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(f)
	fO = Fn8682(m, b+232, 19618064, 16780778, b+192)
	a = m.M
	if fO != 0 {
		goto H
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fP
	iv = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iv
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = Fn12723(m, 72)
	a = m.M
	if v == 0 {
		goto aO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bm
	c9 = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	iw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = iw
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = fQ
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = c9
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if F != 0 {
		goto b
	}
	goto a
bv:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bl = fL
	goto J
aX:
	c5 = *(*int32)(unsafe.Add(a, uint32(am)))
	fG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c6 = 8
	c7 = c5 << 1
	if uint32(bi) < uint32(c7) {
		goto bw
	}
	bj = bi
bx:
	if uint32(bj) < uint32(c6) {
		goto by
	}
	bk = bj
bz:
	Fn8635(m, H+4, c5, fG, bk, an, an)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fH != 1 {
		goto bA
	}
	fI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, fI, fJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bj = c7
	goto bx
by:
	bk = c6
	goto bz
bA:
	fK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = bk
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = fK
	m.G0 = H + 16
	goto bv
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483645
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483628
	Q = b + 232
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	fZ = m.G0
	A = fZ - 48
	m.G0 = A
	q = Fn12722(m, 72)
	a = m.M
	if q == db {
		goto bC
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dc {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dc + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bq
	dd = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	iy = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = iy
	dQ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = dU
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = dU
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = dT
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dS
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = dR
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = A + 48
	if F != 0 {
		goto b
	}
	goto a
aW:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = fY
	ix = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(da))) = ix
	m.G0 = d + 32
	goto bB
bC:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483645
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483629
	R = b + 232
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	f8 = m.G0
	B = f8 - 48
	m.G0 = B
	r = Fn12722(m, 72)
	a = m.M
	if r == df {
		goto bF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dg {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dg + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bu
	dh = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	iA = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = iA
	dV = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = dZ
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = dZ
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = dY
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dX
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = B + 48
	if F != 0 {
		goto b
	}
	goto a
aT:
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = f7
	iz = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(de))) = iz
	m.G0 = e + 32
	goto bE
bF:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iG
	gg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gg
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	n = b + 68
	o = b + 88
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if dk&dl != 0 {
		goto bH
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if bw == bx {
		goto bI
	}
	ao = base.B2i32(uint32(bx) < uint32(bw)) - base.B2i32(uint32(bw) < uint32(bx))
L:
	if ao != 0 {
		du = ao
		goto M
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	dq = 60
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	dr = 3600
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	bA = gh*dq + gi*dr + gj
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	bB = gk*dq + gl*dr + gm
	if bA == bB {
		goto bJ
	}
	ap = base.B2i32(uint32(bB) < uint32(bA)) - base.B2i32(uint32(bA) < uint32(bB))
n:
	switch ap & 255 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	if bv&1 != 0 {
		goto G
	}
	goto k
N:
	gn = 0
	iZ = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iZ
	i0 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i0
	i1 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i2
	i3 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i3
	goto F
bL:
	if bv&1 != 0 {
		goto k
	}
	goto N
bK:
	if bv&1 == 0 {
		goto N
	}
	goto G
M:
	ap = du
	goto n
bI:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if by == bz {
		goto bM
	}
	ao = base.B2i32(uint32(bz) < uint32(by)) - base.B2i32(uint32(by) < uint32(bz))
	goto L
bH:
	if dl == 0 {
		goto bN
	}
	iH = Fn8851(m, b+84)
	a = m.M
	iI = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	iJ = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	iL = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	az = iH - iI + iJ*3600 + iK*60 + iL
bO:
	if dk == 0 {
		goto bP
	}
	iQ = Fn8851(m, b+104)
	a = m.M
	iR = int64(*(*int32)(unsafe.Add(a, uint32(o)+4)))
	iS = int64(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	iT = int64(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	iU = int64(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	aA = iQ - iR + iS*3600 + iT*60 + iU
bQ:
	if az == aA {
		goto bR
	}
	ap = base.B2i32(aA < az) - base.B2i32(az < aA)
	goto n
bN:
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	iN = Fn8851(m, b+84)
	a = m.M
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	az = iM*3600 + iN + iO*60 + iP
	goto bO
bP:
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	iW = Fn8851(m, b+104)
	a = m.M
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	aA = iV*3600 + iW + iX*60 + iY
	goto bQ
bR:
	dm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	du = base.B2i32(uint32(dn) < uint32(dm)) - base.B2i32(uint32(dm) < uint32(dn))
	goto M
bM:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+19)))
	ao = base.B2i32(uint32(dp) < uint32(do)) - base.B2i32(uint32(do) < uint32(dp))
	goto L
bJ:
	ds = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = base.B2i32(uint32(dt) < uint32(ds)) - base.B2i32(uint32(ds) < uint32(dt))
	goto n
aM:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if dB != 0 {
		goto bS
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = Fn12723(m, 72)
	a = m.M
	if D == 0 {
		goto T
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dC {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dC + 1
bT:
	dD = -1
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = dD
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = 22
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19576136
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(D))) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
bS:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10436(m, b+232, T, dA)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gC == 1 {
		d9 = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = d9
		ea = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = ec
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = ec
		jf = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jf
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = eb
		jg = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jg
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = ea
		jh = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jh
		*(*int64)(unsafe.Add(a, uint32(b)+260)) = d9
		ji = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ji
		gD = *(*int32)(unsafe.Add(a, uint32(b)+264))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gD
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	if y != 0 {
		goto bU
	}
	dE = 0
bV:
	Fn10162(m, b+192, dB, gx, gw, gA, gz, gy, gB, dE)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gE != 1 {
		goto bW
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = eg
	jj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ef
	jk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = ee
	jl = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ed
	jm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jm
	gF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gF
	if y == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dF {
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dG
	if dG != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto a
bU:
	dE = b + 112
	goto bV
bW:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if y == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		goto o
	}
	Fn2144(m, y)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gG
	goto a
}
func Fn10539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eV, b, eW, ci, aN, eX, eY, cj, aO, ck, eZ, cl, e0, V, aP, aQ int32
	var e1, aR, d, cm, cn, e2, e3, W, e4, X, Y, aS, co, B, cp, e5 int32
	var aT, aU, aV, aW, cq, aX, cr, cs, e6, e7, e8, e9, J, aY, fa, c int32
	var fb, aZ, fc, fd, fe, ff, fg, fh, Z, K, fi, fj, ct, cu, fk, fl int32
	var fm, u, fn, aa, ab, ac, cv, cw, fo, cx, cy, ad, fp, cz, a0, cA int32
	var t, a1, a2, fq, cB, fr, cC, fs, cD, cE, ft, L, N, O, P, a3 int32
	var cF, cG, cH, C, cI, fu, fv, ae, fw, fx, cJ, cK, cL, fy, fz, cM int32
	var cN, cO, cP, cQ, fA, a4, cR, cS, fB, cT, cU, n, cV, cW, a5, a6 int32
	var cX, cY, a7, a8, cZ, c0, af, fC, c1, fD, c2, fE, a9, fF, fG, fH int32
	var ba, c3, c4, c5, ag, fI, o, j, c6, c7, bb, bc, c8, c9, bd, be int32
	var da, db, ah, fJ, dc, fK, dd, fL, bf, fM, fN, fO, bg, de, df, dg int32
	var ai, fP, p, k, dh, di, bh, bi, dj, dk, bj, bk, dl, dm, aj, fQ int32
	var dn, fR, do, fS, bl, fT, fU, fV, bm, dp, dq, dr, ak, fW, q, l int32
	var ds, dt, bn, bo, du, dv, bp, bq, dw, dx, al, fX, dy, fY, dz, fZ int32
	var br, f0, f1, f2, bs, dA, dB, dC, am, dD, f3, f4, f5, f6, f7, bt int32
	var an, ao, f8, D, bu, dE, dF, f9, dG, dH, bv, bw, ga, gb, gc, gd int32
	var ge, bx, gf, gg, gh, gi, by, e, dI, dJ, gj, gk, ap, gl, aq, ar int32
	var bz, dK, E, dL, gm, bA, bB, bC, bD, dM, bE, dN, dO, gn, gp, gq int32
	var bF, as, at, gr, F, bG, dP, dQ, gs, dR, dS, bH, bI, gt, gu, gv int32
	var gw, gx, bJ, gy, gz, gA, gB, bK, f, dT, dU, gC, gD, au, gE, av int32
	var aw, bL, dV, G, dW, gF, bM, bN, bO, bP, dX, bQ, dY, dZ, gG, d0 int32
	var gH, g, gI, gJ, bR, bS, gK, bT, gL, gM, gN, gO, Q, gP, v, bU int32
	var d1, d2, d3, gQ, h, gR, gS, bV, bW, gT, bX, gU, gV, gW, gX, R int32
	var gY, w, bY, d4, d5, gZ, g0, g1, g2, d6, H, d7, g3, g4, g5, g6 int32
	var bZ, r, s, d8, d9, b0, b1, ea, eb, b2, b3, ec, ed, ax, g7, ee int32
	var g8, ef, g9, b4, ha, hb, hc, b5, eg, eh, ei, ay, hd, ej, he, hf int32
	var hg, x, hh, y, hi, S, hj, z, b6, ek, el, b7, em, en, T, eo int32
	var ep, b8, i, eq, er, hk, hl, az, hm, aA, aB, b9, es, I, et, hn int32
	var ca, cb, cc, cd, eu, ce, ev, ew, ho, hp, hq, hr, hs, ht, hu, hv int32
	var A, ex, hw, hx, ey, ez, hy, eA, eB int32
	var hz, hA, hB, hC, hD, hE, eC, hF, hG, hH, hI, hJ, hK, cf, eD, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, aC, hV, hW, hX, U, hY, hZ int64
	var h0, h1, h2, h3, eE, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, aD, ih, ii, ij, ik, il, im, in, io, ip, aE, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, aF, iz, iA, iB, iC, iD, iE, iF, iG, iH, aG int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, aH, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, aI, i0, i1, i2, i3, i4, i5, i6, i7, i8, aJ, i9, ja int64
	var jb, jc, jd, je, jf, jg, jh, aK, eF, eG, eH, eI, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB int64
	var jC, jD, cg, ch, eJ, eK, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, jP, jQ, jR, jS, aL, jT, jU, jV, jW, jX, jY, jZ, j0, j1, aM int64
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, eL, eM, kc, kd, ke, kf int64
	var kg, kh, ki, kj, kk, kl, km, eN, eO, eP, eQ, kn, ko, kp, kq, eR int64
	var eS, eT, eU, kr, ks, kt, ku int64
	var kv, kw, kx, ky float64
	_, _ = hd, hi
	eV = m.G0
	b = eV - 352
	m.G0 = b
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ci == 2 {
		goto ae
	}
	aN = ci
af:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+101)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+102)))
	Fn10600(m, b+32, l2, aN&3, eX, eY)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cj == -1 {
		goto ag
	}
	if cj != 0 {
		goto ah
	}
	if aN&1 == 0 {
		goto ai
	}
ah:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hD
a:
	m.G0 = b + 352
	return
ae:
	aN = eW
	goto af
h:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != 2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eo
	goto a
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	em = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < em {
		goto a
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = en
	if en != 0 {
		goto a
	}
	Fn2144(m, b7)
	a = m.M
	goto a
t:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = h6
	fB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fB
	cT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cU
	if cR == 2 {
		goto ak
	}
	n = b + 76
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if cV&cW != 0 {
		goto al
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if a5 == a6 {
		goto am
	}
	af = base.B2i32(uint32(a6) < uint32(a5)) - base.B2i32(uint32(a5) < uint32(a6))
u:
	if af != 0 {
		c5 = af
		goto v
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	c1 = 60
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	c2 = 3600
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	a9 = fC*c1 + fD*c2 + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ba = fF*c1 + fG*c2 + fH
	if a9 == ba {
		goto an
	}
	ag = base.B2i32(uint32(ba) < uint32(a9)) - base.B2i32(uint32(a9) < uint32(ba))
k:
	if 0 < base.I32_extend8_s(ag) {
		goto ao
	}
ak:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fI == 2 {
		goto ap
	}
	o = b + 76
	j = l1 + 20
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c6&c7 != 0 {
		goto aq
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if bb == bc {
		goto ar
	}
	ah = base.B2i32(uint32(bc) < uint32(bb)) - base.B2i32(uint32(bb) < uint32(bc))
w:
	if ah != 0 {
		dg = ah
		goto x
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	dc = 60
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	dd = 3600
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	bf = fJ*dc + fK*dd + fL
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	bg = fM*dc + fN*dd + fO
	if bf == bg {
		goto as
	}
	ai = base.B2i32(uint32(bg) < uint32(bf)) - base.B2i32(uint32(bf) < uint32(bg))
l:
	if -1 < base.I32_extend8_s(ai) {
		goto at
	}
ap:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if fP == 2 {
		goto au
	}
	p = b + 76
	k = l1 + 40
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	if dh&di != 0 {
		goto av
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if bh == bi {
		goto aw
	}
	aj = base.B2i32(uint32(bi) < uint32(bh)) - base.B2i32(uint32(bh) < uint32(bi))
y:
	if aj != 0 {
		dr = aj
		goto z
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+13)))
	dn = 60
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	do = 3600
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+14)))
	bl = fQ*dn + fR*do + fS
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	bm = fT*dn + fU*do + fV
	if bl == bm {
		goto ax
	}
	ak = base.B2i32(uint32(bm) < uint32(bl)) - base.B2i32(uint32(bl) < uint32(bm))
m:
	if base.I32_extend8_s(ak) < 0 {
		goto ay
	}
au:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if fW == 2 {
		goto az
	}
	q = b + 76
	l = l1 + 60
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	if ds&dt != 0 {
		goto aA
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	if bn == bo {
		goto aB
	}
	al = base.B2i32(uint32(bo) < uint32(bn)) - base.B2i32(uint32(bn) < uint32(bo))
A:
	if al != 0 {
		dC = al
		goto B
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+13)))
	dy = 60
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	dz = 3600
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+14)))
	br = fX*dy + fY*dz + fZ
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	bs = f0*dy + f1*dz + f2
	if br == bs {
		goto aC
	}
	am = base.B2i32(uint32(bs) < uint32(br)) - base.B2i32(uint32(br) < uint32(bs))
n:
	if base.I32_extend8_s(am) < 1 {
		goto aD
	}
az:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if dD == 2 {
		goto o
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn10430(m, b+272, dD, f3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if f4 == 0 {
		goto aE
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eI
	ji = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eH
	jj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = eG
	jk = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = eF
	jl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jl
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f5
b:
	if cS == 0 {
		goto a
	}
	goto s
C:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fA
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = h5
	a4 = cO
	cR = cP
	cS = cQ
	goto t
i:
	Fn9637(m, b+32)
	a = m.M
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fo
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cN == -1 {
		T = cM
		goto h
	}
	cO = cM
	cP = cN
	cQ = 0
	goto C
D:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h3
	fz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
E:
	a3 = b + 200 | 4
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if cG == 0 {
		goto aF
	}
	cH = cG
	C = cF
aG:
	Fn9357(m, C+16)
	a = m.M
	cI = C + 56
	fu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if fu == -1 {
		goto aH
	}
	Fn9358(m, cI)
	a = m.M
aH:
	fv = *(*int32)(unsafe.Add(a, uint32(C)))
	if fv != -1 {
		goto aI
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+4)))
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[49]))
	if fw < fx {
		goto aJ
	}
	Fn8601(m, ae)
	a = m.M
j:
	cL = cH + -1
	if cL != 0 {
		cH = cL
		C = C + 72
		goto aG
	}
aF:
	fy = *(*int32)(unsafe.Add(a, uint32(a3)))
	if fy == 0 {
		goto aK
	}
	Fn12725(m, cF)
	a = m.M
aK:
	goto D
aL:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((e7+-1)&255) {
		goto aM
	}
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(e8)
aM:
	Fn10599(m, b+200, l2, 2)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	switch e9 + 1 {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
	}
	Fn9637(m, b+200)
	a = m.M
	goto D
ag:
	aO = b + 32 | 4
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch eZ {
	default:
	case 1:
		goto aP
	case 2:
		cl = ck
		goto F
	}
G:
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e0
	hE = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hE
	eC = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eC
	V = base.I32_wrap_i64(eC)
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aP == -1 {
		T = V
		goto h
	}
	aQ = base.B2i32(V == 2)
	if aQ == 0 {
		cO = V
		cP = aP
		cQ = aQ
		goto C
	}
	Fn8848(m, b+200, b+8|4)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if e1 == 0 {
		a4 = V
		cR = aP
		cS = aQ
		goto t
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hI
	Fn10400(m, b+96, b+240)
	a = m.M
	aR = Fn12723(m, 72)
	a = m.M
	if aR == 0 {
		goto aL
	}
	d = b + 120
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cm < 0 {
		goto aQ
	}
	cn = 3
aR:
	switch cn {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	case 5:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	cs = b + 272
	Fn10560(m, cs, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483574
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	hK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = hK
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e6
	base.MemoryCopy(m, aR, cs, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto s
F:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cl)
	goto G
aP:
	if ck&255 != 0 {
		goto G
	}
	cl = 0
	goto F
aZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	goto c
H:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn8633(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn8633(m, 4, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cr + 1
	if cr < 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aX
	goto c
aX:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cq + 1
	if 0 <= cq {
		goto aZ
	}
	goto H
aW:
	co = -1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e5 != co {
		goto a2
	}
	aU = cp
	aV = co
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
aV:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	kv = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = kv
	goto c
aU:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W != 0 {
		goto a3
	}
	aS = 4
J:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hJ
	goto c
aS:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(e2)
	goto c
aQ:
	cn = cm ^ -2147483648
	goto aR
a3:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = W << 2
	Y = Fn12722(m, X)
	a = m.M
	if Y == 0 {
		goto a1
	}
	if X == 0 {
		aS = Y
		goto J
	}
	base.MemoryCopy(m, Y, e4, X)
	aS = Y
	goto J
a2:
	if B == 0 {
		aU = 1
		aV = 0
		goto I
	}
	aT = Fn12722(m, B)
	a = m.M
	if aT == 0 {
		goto a0
	}
	if B == 0 {
		goto a4
	}
	base.MemoryCopy(m, aT, cp, B)
a4:
	aU = aT
	aV = B
	goto I
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	hY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hZ
	Fn9637(m, b+32)
	a = m.M
	goto a
aO:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ad == 0 {
		goto E
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cz = 0
	a0 = cz
	cA = cz
a5:
	t = fp + a0*72
	a1 = a0
a6:
	a2 = t + 16
	fq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fq == -2147483583 {
		goto a7
	}
	cB = a1 + 1
	if ad != cB {
		t = t + 72
		a1 = cB
		goto a6
	}
	if cA&1 != 0 {
		goto K
	}
	goto E
aN:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cf
	eD = cf & 65535
	J = b + 272
	aY = b + 120
	fa = m.G0
	c = fa - 80
	m.G0 = c
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if fb != 1 {
		goto a8
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Fn8826(m, c+8)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fd == 1 {
		goto a9
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	if fc == ff {
		goto ba
	}
	Fn8826(m, c+8)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fg == 1 {
		goto bb
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(fh)))
	K = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = K + 1
	if K == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = K
	if K != 0 {
		goto p
	}
	Fn2144(m, Z)
	a = m.M
p:
	Fn8852(m, J, b+124)
	a = m.M
L:
	m.G0 = c + 80
	u = base.I32_wrap_i64(int64(uint64(cf) >> 32))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	if fn != 1 {
		goto bc
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hU
	aa = 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if base.B2i32(eD == 0) == 0 {
		goto bd
	}
	L = aa
	N = ab
	O = u
	P = ac
	U = aC
	goto g
bb:
	hP = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hS
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	hL = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hO
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	fl = 0
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(fl)
	fm = *(*int32)(unsafe.Add(a, uint32(aY)+2))
	*(*int32)(unsafe.Add(a, uint32(J)+2)) = fm
	goto L
ba:
	fi = 0
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(fi)
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+15)))
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(fj)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+13)))
	cu = 8
	fk = ct<<(uint(cu)%32) | int32(uint32(ct)>>(uint(cu)%32))
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(fk)
	goto L
bc:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+274))
	if eD == 0 {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto i
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto i
	}
	Fn2144(m, u)
	a = m.M
	goto i
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(cv <= 1073741823) {
		L = aa
		N = ab
		O = u
		P = ac
		U = aC
		goto g
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		L = aa
		N = ab
		O = u
		P = ac
		U = aC
		goto g
	}
	Fn2144(m, u)
	a = m.M
	L = aa
	N = ab
	O = u
	P = ac
	U = aC
	goto g
be:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+204))
	L = 0
	N = ad
	O = ft
	P = a2
	U = hX
	goto g
K:
	goto be
a7:
	fr = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = cC
	hV = *(*int64)(unsafe.Add(a, uint32(t)+20))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hV
	Fn9357(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = -2147483573
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = cC
	hW = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = hW
	fs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = fs
	cD = 1
	cE = a1 + cD
	if cE != ad {
		a0 = cE
		cA = cD
		goto a5
	}
	goto K
aI:
	Fn9645(m, C)
	a = m.M
	goto j
aJ:
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto j
	}
	Fn2144(m, ae)
	a = m.M
	goto j
M:
	S = b + 144
	hj = m.G0
	z = hj - 96
	m.G0 = z
	b6 = Fn12722(m, 72)
	a = m.M
	if b6 != 0 {
		goto bf
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	hi = 0
	kc = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kc
	kd = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kd
	ke = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ke
	kf = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kf
	kg = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kg
	goto M
bg:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	hh = m.G0
	y = hh - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(y))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 351
	eM = 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(eM)%64) | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(eM)%64) | base.I64_extend_i32_u(y)
	Fn8594(m, 16780435, y+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	hg = m.G0
	x = hg - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(x))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 351
	eL = 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(eL)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(eL)%64) | base.I64_extend_i32_u(x)
	Fn8594(m, 16780435, x+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if ej == -1 {
		T = a4
		goto h
	}
	he = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	Fn10603(m, b+272, ej, he, cU, cT, l2)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if hf == -1 {
		T = a4
		goto h
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kb
	goto b
aE:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn10431(m, b+120, gZ)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g0 != 2 {
		goto bi
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	g2 = m.G0
	d6 = 16
	H = g2 - d6
	m.G0 = H
	d7 = g1 & 255
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[62]))))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(d7<<2)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(H))) = g4
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(H)
	Fn9351(m, b+240, 16779659, H+8)
	a = m.M
	m.G0 = H + d6
	cg = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = ch
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = ch
	jE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eJ
	jF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = eK
	jG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = cg
	jH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jH
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g5
	goto b
aD:
	d3 = b + 284
	gQ = m.G0
	h = gQ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+76)
	gR = Fn8682(m, h+4, 19618064, 16780778, h+16)
	a = m.M
	if gR != 0 {
		goto bj
	}
	gS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gS != bV {
		bX = bV
		goto bk
	}
	bW = 1
	Fn8631(m, h+4, bV, bW, bW, bW)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bX = gT
bk:
	gU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gV = 84
	*(*uint8)(unsafe.Add(a, uint32(gU+bX))) = uint8(gV)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bX + 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(l)
	gW = Fn8682(m, h+4, 19618064, 16780778, h+16)
	a = m.M
	if gW == 0 {
		goto bl
	}
bj:
	Fn8600(m, 20089860, 55, h+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	d0 = b + 284
	gH = m.G0
	g = gH - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+56)
	gI = Fn8682(m, g+4, 19618064, 16780778, g+16)
	a = m.M
	if gI != 0 {
		goto bm
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if gJ != bR {
		bT = bR
		goto bn
	}
	bS = 1
	Fn8631(m, g+4, bR, bS, bS, bS)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = gK
bn:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gM = 84
	*(*uint8)(unsafe.Add(a, uint32(gL+bT))) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bT + 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(k)
	gN = Fn8682(m, g+4, 19618064, 16780778, g+16)
	a = m.M
	if gN == 0 {
		goto bo
	}
bm:
	Fn8600(m, 20089860, 55, g+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+36)
	gp = Fn8682(m, b+272, 19618064, 16780778, b+200)
	a = m.M
	if gp != 0 {
		goto O
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if gq != bF {
		bJ = bF
		goto Q
	}
	as = b + 272
	at = 1
	gr = m.G0
	F = gr - 16
	m.G0 = F
	bG = at + bF
	if uint32(at) <= uint32(bG) {
		goto bp
	}
	dP = 0
	Fn8633(m, dP, dP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+16)
	f6 = Fn8682(m, b+272, 19618064, 16780778, b+200)
	a = m.M
	if f6 != 0 {
		goto P
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if f7 != bt {
		bx = bt
		goto R
	}
	an = b + 272
	ao = 1
	f8 = m.G0
	D = f8 - 16
	m.G0 = D
	bu = ao + bt
	if uint32(ao) <= uint32(bu) {
		goto bq
	}
	dE = 0
	Fn8633(m, dE, dE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ag = c5
	goto k
am:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if a7 == a8 {
		goto br
	}
	af = base.B2i32(uint32(a8) < uint32(a7)) - base.B2i32(uint32(a7) < uint32(a8))
	goto u
al:
	if cW == 0 {
		goto bs
	}
	h7 = Fn8851(m, b+92)
	a = m.M
	h8 = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	aD = h7 - h8 + h9*3600 + ia*60 + ib
bt:
	if cV == 0 {
		goto bu
	}
	ih = Fn8851(m, l1+16)
	a = m.M
	ii = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	ij = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	il = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aE = ih - ii + ij*3600 + ik*60 + il
bv:
	if aD == aE {
		goto bw
	}
	ag = base.B2i32(aE < aD) - base.B2i32(aD < aE)
	goto k
bs:
	ic = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	id = Fn8851(m, b+92)
	a = m.M
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	ig = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	aD = ic*3600 + id + ie*60 + ig
	goto bt
bu:
	im = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	in = Fn8851(m, l1+16)
	a = m.M
	io = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	ip = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aE = im*3600 + in + io*60 + ip
	goto bv
bw:
	cX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = base.B2i32(uint32(cY) < uint32(cX)) - base.B2i32(uint32(cX) < uint32(cY))
	goto v
br:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	af = base.B2i32(uint32(c0) < uint32(cZ)) - base.B2i32(uint32(cZ) < uint32(c0))
	goto u
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = base.B2i32(uint32(c4) < uint32(c3)) - base.B2i32(uint32(c3) < uint32(c4))
	goto k
x:
	ai = dg
	goto l
ar:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if bd == be {
		goto bx
	}
	ah = base.B2i32(uint32(be) < uint32(bd)) - base.B2i32(uint32(bd) < uint32(be))
	goto w
aq:
	if c7 == 0 {
		goto by
	}
	iq = Fn8851(m, b+92)
	a = m.M
	ir = int64(*(*int32)(unsafe.Add(a, uint32(o)+4)))
	is = int64(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	it = int64(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	iu = int64(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	aF = iq - ir + is*3600 + it*60 + iu
bz:
	if c6 == 0 {
		goto bA
	}
	iz = Fn8851(m, l1+36)
	a = m.M
	iA = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	iB = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	iC = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	iD = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	aG = iz - iA + iB*3600 + iC*60 + iD
bB:
	if aF == aG {
		goto bC
	}
	ai = base.B2i32(aG < aF) - base.B2i32(aF < aG)
	goto l
by:
	iv = int64(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	iw = Fn8851(m, b+92)
	a = m.M
	ix = int64(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	iy = int64(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	aF = iv*3600 + iw + ix*60 + iy
	goto bz
bA:
	iE = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	iF = Fn8851(m, l1+36)
	a = m.M
	iG = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	iH = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	aG = iE*3600 + iF + iG*60 + iH
	goto bB
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dg = base.B2i32(uint32(c9) < uint32(c8)) - base.B2i32(uint32(c8) < uint32(c9))
	goto x
bx:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(o)+19)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	ah = base.B2i32(uint32(db) < uint32(da)) - base.B2i32(uint32(da) < uint32(db))
	goto w
as:
	de = *(*int32)(unsafe.Add(a, uint32(o)+8))
	df = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = base.B2i32(uint32(df) < uint32(de)) - base.B2i32(uint32(de) < uint32(df))
	goto l
z:
	ak = dr
	goto m
aw:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if bj == bk {
		goto bD
	}
	aj = base.B2i32(uint32(bk) < uint32(bj)) - base.B2i32(uint32(bj) < uint32(bk))
	goto y
av:
	if di == 0 {
		goto bE
	}
	iI = Fn8851(m, b+92)
	a = m.M
	iJ = int64(*(*int32)(unsafe.Add(a, uint32(p)+4)))
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	iL = int64(*(*uint8)(unsafe.Add(a, uint32(p)+13)))
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(p)+14)))
	aH = iI - iJ + iK*3600 + iL*60 + iM
bF:
	if dh == 0 {
		goto bG
	}
	iR = Fn8851(m, l1+56)
	a = m.M
	iS = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	iT = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	iU = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	aI = iR - iS + iT*3600 + iU*60 + iV
bH:
	if aH == aI {
		goto bI
	}
	ak = base.B2i32(aI < aH) - base.B2i32(aH < aI)
	goto m
bE:
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	iO = Fn8851(m, b+92)
	a = m.M
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(p)+13)))
	iQ = int64(*(*uint8)(unsafe.Add(a, uint32(p)+14)))
	aH = iN*3600 + iO + iP*60 + iQ
	goto bF
bG:
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	iX = Fn8851(m, l1+56)
	a = m.M
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	aI = iW*3600 + iX + iY*60 + iZ
	goto bH
bI:
	dj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dr = base.B2i32(uint32(dk) < uint32(dj)) - base.B2i32(uint32(dj) < uint32(dk))
	goto z
bD:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+19)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	aj = base.B2i32(uint32(dm) < uint32(dl)) - base.B2i32(uint32(dl) < uint32(dm))
	goto y
ax:
	dp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = base.B2i32(uint32(dq) < uint32(dp)) - base.B2i32(uint32(dp) < uint32(dq))
	goto m
B:
	am = dC
	goto n
aB:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if bp == bq {
		goto bJ
	}
	al = base.B2i32(uint32(bq) < uint32(bp)) - base.B2i32(uint32(bp) < uint32(bq))
	goto A
aA:
	if dt == 0 {
		goto bK
	}
	i0 = Fn8851(m, b+92)
	a = m.M
	i1 = int64(*(*int32)(unsafe.Add(a, uint32(q)+4)))
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+13)))
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+14)))
	aJ = i0 - i1 + i2*3600 + i3*60 + i4
bL:
	if ds == 0 {
		goto bM
	}
	i9 = Fn8851(m, l1+76)
	a = m.M
	ja = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	jd = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	aK = i9 - ja + jb*3600 + jc*60 + jd
bN:
	if aJ == aK {
		goto bO
	}
	am = base.B2i32(aK < aJ) - base.B2i32(aJ < aK)
	goto n
bK:
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	i6 = Fn8851(m, b+92)
	a = m.M
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+13)))
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+14)))
	aJ = i5*3600 + i6 + i7*60 + i8
	goto bL
bM:
	je = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	jf = Fn8851(m, l1+76)
	a = m.M
	jg = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	aK = je*3600 + jf + jg*60 + jh
	goto bN
bO:
	du = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dC = base.B2i32(uint32(dv) < uint32(du)) - base.B2i32(uint32(du) < uint32(dv))
	goto B
bJ:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+19)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	al = base.B2i32(uint32(dx) < uint32(dw)) - base.B2i32(uint32(dw) < uint32(dx))
	goto A
aC:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = base.B2i32(uint32(dB) < uint32(dA)) - base.B2i32(uint32(dA) < uint32(dB))
	goto n
R:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+276))
	gg = 84
	*(*uint8)(unsafe.Add(a, uint32(gf+bx))) = uint8(gg)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bx + 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(l1)
	gh = Fn8682(m, b+272, 19618064, 16780778, b+200)
	a = m.M
	if gh != 0 {
		goto P
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gi
	jm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jm
	by = Fn12723(m, 72)
	a = m.M
	if by == 0 {
		goto bh
	}
	e = b + 200
	dI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dI < 0 {
		goto bP
	}
	dJ = 3
bQ:
	switch dJ {
	default:
	case 1:
		goto bR
	case 2:
		goto bS
	case 3:
		goto bT
	case 4:
		goto bU
	case 5:
		goto bV
	case 6:
		goto bW
	case 7:
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
d:
	dO = b + 272
	Fn10560(m, dO, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	jo = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = jo
	gn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gn
	base.MemoryCopy(m, by, dO, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
bY:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bx = ge
	goto R
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dG = 8
	dH = dF << 1
	if uint32(bu) < uint32(dH) {
		goto bZ
	}
	bv = bu
b0:
	if uint32(bv) < uint32(dG) {
		goto b1
	}
	bw = bv
b2:
	Fn8635(m, D+4, dF, f9, bw, ao, ao)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ga != 1 {
		goto b3
	}
	gb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, gb, gc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	bv = dH
	goto b0
b1:
	bw = dG
	goto b2
b3:
	gd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = bw
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = gd
	m.G0 = D + 16
	goto bY
b4:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bD
	goto d
S:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	Fn8633(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn8633(m, 4, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dN + 1
	if dN < 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bE
	goto d
bW:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dM + 1
	if 0 <= dM {
		goto b4
	}
	goto S
bV:
	dK = -1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if gm != dK {
		goto b7
	}
	bB = dL
	bC = dK
T:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto d
bU:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	kw = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = kw
	goto d
bT:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap != 0 {
		goto b8
	}
	bz = 4
U:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(gk)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	goto d
bS:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = jn
	goto d
bR:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(gj)
	goto d
bP:
	dJ = dI ^ -2147483648
	goto bQ
b8:
	gl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = ap << 2
	ar = Fn12722(m, aq)
	a = m.M
	if ar == 0 {
		goto b6
	}
	if aq == 0 {
		bz = ar
		goto U
	}
	base.MemoryCopy(m, ar, gl, aq)
	bz = ar
	goto U
b7:
	if E == 0 {
		bB = 1
		bC = 0
		goto T
	}
	bA = Fn12722(m, E)
	a = m.M
	if bA == 0 {
		goto b5
	}
	if E == 0 {
		goto b9
	}
	base.MemoryCopy(m, bA, dL, E)
b9:
	bB = bA
	bC = E
	goto T
Q:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+276))
	gz = 84
	*(*uint8)(unsafe.Add(a, uint32(gy+bJ))) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bJ + 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(j)
	gA = Fn8682(m, b+272, 19618064, 16780778, b+200)
	a = m.M
	if gA != 0 {
		goto O
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gB
	jp = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jp
	bK = Fn12723(m, 72)
	a = m.M
	if bK == 0 {
		goto bg
	}
	f = b + 200
	dT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dT < 0 {
		goto ca
	}
	dU = 3
cb:
	switch dU {
	default:
	case 1:
		goto cc
	case 2:
		goto cd
	case 3:
		goto ce
	case 4:
		goto cf
	case 5:
		goto cg
	case 6:
		goto ch
	case 7:
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
e:
	dZ = b + 272
	Fn10560(m, dZ, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	jr = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = jr
	gG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gG
	base.MemoryCopy(m, bK, dZ, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
cj:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bJ = gx
	goto Q
bp:
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	gs = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dR = 8
	dS = dQ << 1
	if uint32(bG) < uint32(dS) {
		goto ck
	}
	bH = bG
cl:
	if uint32(bH) < uint32(dR) {
		goto cm
	}
	bI = bH
cn:
	Fn8635(m, F+4, dQ, gs, bI, at, at)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if gt != 1 {
		goto co
	}
	gu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8633(m, gu, gv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	bH = dS
	goto cl
cm:
	bI = dR
	goto cn
co:
	gw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = bI
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = gw
	m.G0 = F + 16
	goto cj
cp:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bP
	goto e
V:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	Fn8633(m, 1, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn8633(m, 4, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dY + 1
	if dY < 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bQ
	goto e
ch:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = dX + 1
	if 0 <= dX {
		goto cp
	}
	goto V
cg:
	dV = -1
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if gF != dV {
		goto cs
	}
	bN = dW
	bO = dV
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto e
cf:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	kx = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = kx
	goto e
ce:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != 0 {
		goto ct
	}
	bL = 4
X:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(gD)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	goto e
cd:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jq
	goto e
cc:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(gC)
	goto e
ca:
	dU = dT ^ -2147483648
	goto cb
ct:
	gE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = au << 2
	aw = Fn12722(m, av)
	a = m.M
	if aw == 0 {
		goto cr
	}
	if av == 0 {
		bL = aw
		goto X
	}
	base.MemoryCopy(m, aw, gE, av)
	bL = aw
	goto X
cs:
	if G == 0 {
		bN = 1
		bO = 0
		goto W
	}
	bM = Fn12722(m, G)
	a = m.M
	if bM == 0 {
		goto cq
	}
	if G == 0 {
		goto cu
	}
	base.MemoryCopy(m, bM, dW, G)
cu:
	bN = bM
	bO = G
	goto W
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = -2147483628
	Q = b + 272
	gP = m.G0
	v = gP - 96
	m.G0 = v
	bU = Fn12722(m, 72)
	a = m.M
	if bU != 0 {
		goto cw
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	gO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = gO
	js = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d0))) = js
	m.G0 = g + 32
	goto cv
cw:
	d1 = v + 80
	Fn10559(m, d1, l2)
	a = m.M
	d2 = v + 8
	Fn10560(m, d2, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = -1
	jt = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = jx
	base.MemoryCopy(m, bU, d2, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = v + 96
	goto b
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = -2147483629
	R = b + 272
	gY = m.G0
	w = gY - 96
	m.G0 = w
	bY = Fn12722(m, 72)
	a = m.M
	if bY != 0 {
		goto cy
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	gX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = gX
	jy = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(d3))) = jy
	m.G0 = h + 32
	goto cx
cy:
	d4 = w + 80
	Fn10559(m, d4, l2)
	a = m.M
	d5 = w + 8
	Fn10560(m, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = -1
	jz = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = jD
	base.MemoryCopy(m, bY, d5, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = w + 96
	goto b
bi:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jJ
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g6
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	r = b + 76
	s = b + 96
	d8 = *(*int32)(unsafe.Add(a, uint32(s)))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if d8&d9 != 0 {
		goto cz
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if b0 == b1 {
		goto cA
	}
	ax = base.B2i32(uint32(b1) < uint32(b0)) - base.B2i32(uint32(b0) < uint32(b1))
Y:
	if ax != 0 {
		ei = ax
		goto Z
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+13)))
	ee = 60
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	ef = 3600
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+14)))
	b4 = g7*ee + g8*ef + g9
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(s)+13)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(s)+14)))
	b5 = ha*ee + hb*ef + hc
	if b4 == b5 {
		goto cB
	}
	ay = base.B2i32(uint32(b5) < uint32(b4)) - base.B2i32(uint32(b4) < uint32(b5))
q:
	switch ay & 255 {
	case 0:
		goto cC
	case 1:
		goto cD
	default:
	}
	if bZ&1 != 0 {
		goto N
	}
	goto o
aa:
	hd = 0
	j2 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j2
	j3 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j3
	j4 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j4
	j5 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j5
	j6 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j6
	goto M
cD:
	if bZ&1 != 0 {
		goto o
	}
	goto aa
cC:
	if bZ&1 == 0 {
		goto aa
	}
	goto N
Z:
	ay = ei
	goto q
cA:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	if b2 == b3 {
		goto cE
	}
	ax = base.B2i32(uint32(b3) < uint32(b2)) - base.B2i32(uint32(b2) < uint32(b3))
	goto Y
cz:
	if d9 == 0 {
		goto cF
	}
	jK = Fn8851(m, b+92)
	a = m.M
	jL = int64(*(*int32)(unsafe.Add(a, uint32(r)+4)))
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(r)+13)))
	jO = int64(*(*uint8)(unsafe.Add(a, uint32(r)+14)))
	aL = jK - jL + jM*3600 + jN*60 + jO
cG:
	if d8 == 0 {
		goto cH
	}
	jT = Fn8851(m, b+112)
	a = m.M
	jU = int64(*(*int32)(unsafe.Add(a, uint32(s)+4)))
	jV = int64(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	jW = int64(*(*uint8)(unsafe.Add(a, uint32(s)+13)))
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(s)+14)))
	aM = jT - jU + jV*3600 + jW*60 + jX
cI:
	if aL == aM {
		goto cJ
	}
	ay = base.B2i32(aM < aL) - base.B2i32(aL < aM)
	goto q
cF:
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	jQ = Fn8851(m, b+92)
	a = m.M
	jR = int64(*(*uint8)(unsafe.Add(a, uint32(r)+13)))
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(r)+14)))
	aL = jP*3600 + jQ + jR*60 + jS
	goto cG
cH:
	jY = int64(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	jZ = Fn8851(m, b+112)
	a = m.M
	j0 = int64(*(*uint8)(unsafe.Add(a, uint32(s)+13)))
	j1 = int64(*(*uint8)(unsafe.Add(a, uint32(s)+14)))
	aM = jY*3600 + jZ + j0*60 + j1
	goto cI
cJ:
	ea = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ei = base.B2i32(uint32(eb) < uint32(ea)) - base.B2i32(uint32(ea) < uint32(eb))
	goto Z
cE:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(r)+19)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(s)+19)))
	ax = base.B2i32(uint32(ed) < uint32(ec)) - base.B2i32(uint32(ec) < uint32(ed))
	goto Y
cB:
	eg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ay = base.B2i32(uint32(eh) < uint32(eg)) - base.B2i32(uint32(eg) < uint32(eh))
	goto q
bf:
	ek = z + 80
	Fn10559(m, ek, l2)
	a = m.M
	el = z + 8
	Fn10560(m, el, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = -1
	kh = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = kl
	base.MemoryCopy(m, b6, el, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = z + 96
	goto b
aj:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if ep != 0 {
		goto cK
	}
	b8 = Fn12723(m, 72)
	a = m.M
	if b8 == 0 {
		goto cL
	}
	i = b + 200
	eq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eq < 0 {
		goto cM
	}
	er = 3
cN:
	switch er {
	default:
	case 1:
		goto cO
	case 2:
		goto cP
	case 3:
		goto cQ
	case 4:
		goto cR
	case 5:
		goto cS
	case 6:
		goto cT
	case 7:
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483648
f:
	ew = b + 272
	Fn10560(m, ew, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = 22
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 19576136
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = -2147483575
	base.MemoryCopy(m, b8, ew, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
cL:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10436(m, b+272, T, eo)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if hu != 1 {
		goto cV
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eQ
	kn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eP
	ko = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = eO
	kp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = eN
	kq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kq
	hv = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hv
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cd
	goto f
ab:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn8633(m, 1, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	Fn8633(m, 4, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ev + 1
	if ev < 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ce
	goto f
cT:
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = eu + 1
	if 0 <= eu {
		goto cW
	}
	goto ab
cS:
	es = -1
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	et = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if hn != es {
		goto cZ
	}
	cb = et
	cc = es
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	goto f
cR:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483644
	ky = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = ky
	goto f
cQ:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az != 0 {
		goto c0
	}
	b9 = 4
ad:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(hl)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	goto f
cP:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483646
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = km
	goto f
cO:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483647
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(hk)
	goto f
cM:
	er = eq ^ -2147483648
	goto cN
c0:
	hm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aA = az << 2
	aB = Fn12722(m, aA)
	a = m.M
	if aB == 0 {
		goto cY
	}
	if aA == 0 {
		b9 = aB
		goto ad
	}
	base.MemoryCopy(m, aB, hm, aA)
	b9 = aB
	goto ad
cZ:
	if I == 0 {
		cb = 1
		cc = 0
		goto ac
	}
	ca = Fn12722(m, I)
	a = m.M
	if ca == 0 {
		goto cX
	}
	if I == 0 {
		goto c1
	}
	base.MemoryCopy(m, ca, et, I)
c1:
	cb = ca
	cc = I
	goto ac
cV:
	A = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	if A != 0 {
		goto c2
	}
	ex = 0
c3:
	Fn10162(m, b+200, ep, hp, ho, hs, hr, hq, ht, ex)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if hw != 1 {
		goto c4
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = eU
	kr = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = eT
	ks = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = eS
	kt = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = eR
	ku = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ku
	hx = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hx
	if A == 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ey {
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ez
	if ez != 0 {
		goto a
	}
	Fn2144(m, A)
	a = m.M
	goto a
c2:
	ex = b + 120
	goto c3
c4:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if A == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto r
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto r
	}
	Fn2144(m, A)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hy
	goto a
}
func Fn10595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dL, b, bA, dM, aW, dN, dO, aX, bB, dP, C, aY, bC, bD, dQ, e int32
	var bE, bF, dR, dS, am, dT, an, ao, aZ, bG, N, bH, dU, a0, a1, a2 int32
	var a3, bI, a4, bJ, bK, dV, dW, D, a5, dX, ad, ap, dY, bL, bM, bN int32
	var a6, f, bO, bP, dZ, d0, aq, d1, ar, as, a7, bQ, O, bR, d2, a8 int32
	var a9, ba, bb, bS, bc, bT, bU, d3, bV, d4, d5, bd, at, bW, bX, be int32
	var bY, d6, bZ, d7, E, d8, d9, bf, ea, eb, b0, bg, b1, ec, g, b2 int32
	var b3, ed, ee, au, ef, av, aw, bh, b4, P, b5, eg, bi, bj, bk, bl int32
	var b6, bm, b7, b8, eh, b9, ei, F, ax, ej, ek, o, bn, el, Q, bo int32
	var em, en, eo, ca, cb, S, ep, cc, cd, eq, ce, er, cf, cg, es, ch int32
	var ci, cj, et, ae, ck, cl, cm, ay, az, aA, af, cn, k, eu, c, ev int32
	var ew, aB, ex, co, cp, bp, ey, bq, cq, ez, cr, cs, eA, eB, ct, aC int32
	var eC, eD, eE, eF, T, cu, cv, eG, eH, eI, eJ, U, aD, cw, aE, cx int32
	var eK, cy, h, eL, eM, eN, eO, eP, ag, cz, eQ, aF, G, aG, cA, eR int32
	var ah, eS, eT, cB, aH, eU, eV, eW, eX, V, cC, cD, eY, eZ, e0, e1 int32
	var cE, e2, cF, i, e3, W, aI, cG, X, e4, Y, cH, aJ, e5, e6, e7 int32
	var aK, cI, cJ, cK, cL, e8, e9, br, cM, fa, fb, H, fc, Z, bs, cN int32
	var fd, fe, ff, cO, cP, cQ, fg, fh, I, fi, p, cR, fj, fk, fl, aL int32
	var cS, aM, n, bt, fm, R, bu, fn, fo, fp, cT, cU, aa, fq, cV, cW int32
	var fr, cX, fs, cY, cZ, ft, c0, c1, c2, fu, ai, c3, c4, c5, aN, aO int32
	var aP, aj, c6, l, fv, d, fw, fx, aQ, fy, c7, c8, bv, fz, bw, c9 int32
	var fA, da, db, fB, fC, dc, aR, fD, fE, fF, fG, ab, dd, de, fH, fI int32
	var fJ, fK, ac, aS, df, fL, J, aT, dg, fM, dh, j, fN, aU, fO, q int32
	var ak, di, dj, z, aV, dk, dl int32
	var dm, fP, fQ, fR, fS, fT, fU, dn, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, do, f6, f7, f8, f9, ga, dp, A, r, s, t, u, v int64
	var w, x, K, y, B, L, dq, bx, dr, al, gb, ds, gc, gd, ge, gf int64
	var gg, gh, dt, du, dv, dw, dx, gi, gj, gk, gl, by, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, dy, dz int64
	var dA, dB, dC, gV, gW, gX, gY, dD, gZ, g0, g1, g2, dE, dF, dG, dH int64
	var dI, g3, g4, g5, g6, bz, g7, g8, g9, ha, hb, hc, dJ, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, dK int64
	var hp, hq, hr float64
	_, _, _, _, _ = dV, d3, eh, es, ft
	dL = m.G0
	b = dL - 240
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bA == 2 {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dM == -2147483647 {
		goto S
	}
	aW = Fn12723(m, 72)
	a = m.M
	if aW != 0 {
		goto T
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 240
	return
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a5 == 0 {
		goto i
	}
	Fn10581(m, b+40, l2, 1)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dX != -1 {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if dY == 2 {
		goto V
	}
	if ap < 0 {
		goto W
	}
	bL = 2
X:
	switch bL {
	case 0, 1:
		goto g
	case 2:
		goto Y
	default:
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN
	if bN != 0 {
		goto g
	}
	Fn2144(m, ad)
	a = m.M
g:
	a6 = Fn12723(m, 72)
	a = m.M
	if a6 == 0 {
		goto Z
	}
	f = b + 160
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bO < 0 {
		goto aa
	}
	bP = 3
ab:
	switch bP {
	default:
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
b:
	bU = b + 80
	Fn10560(m, bU, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	d3 = 0
	fW = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fW
	fX = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fX
	fY = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	fZ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fZ
	f0 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f0
	base.MemoryCopy(m, a6, bU, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	Fn9637(m, b)
	a = m.M
i:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if d8 == 0 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d9 == -2147483643 {
		goto aj
	}
	bf = Fn12723(m, 72)
	a = m.M
	if bf != 0 {
		goto ak
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dW = m.G0
	D = dW - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aY
	dn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = dn | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dn | base.I64_extend_i32_u(D+12)
	Fn8594(m, 16778292, D+16, 19575796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e = b + 160
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bE < 0 {
		goto am
	}
	bF = 3
an:
	switch bF {
	default:
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	case 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
c:
	bK = b + 80
	Fn10560(m, bK, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	dV = 0
	fQ = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fQ
	fR = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fR
	fS = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fS
	fT = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fT
	fU = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fU
	base.MemoryCopy(m, aW, bK, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	Fn9637(m, b+40)
	a = m.M
	goto h
S:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if dN != 0 {
		goto av
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dO == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aX) < uint32(bB) {
		bD = aX
		goto s
	}
	dP = m.G0
	C = dP - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aX
	dm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dm | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = dm | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19575780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dQ + bD<<2
	goto a
av:
	if bA&1 == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bC) <= uint32(aY) {
		goto al
	}
	bD = aY
	goto s
aw:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3
	goto c
t:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn8633(m, 1, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8633(m, 4, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bJ + 1
	if bJ < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a4
	goto c
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bI + 1
	if 0 <= bI {
		goto aw
	}
	goto t
as:
	bG = -1
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dU != bG {
		goto az
	}
	a1 = bH
	a2 = bG
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	hp = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = hp
	goto c
aq:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 0 {
		goto aA
	}
	aZ = 4
v:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dS)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fP
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dR)
	goto c
am:
	bF = bE ^ -2147483648
	goto an
aA:
	dT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = am << 2
	ao = Fn12722(m, an)
	a = m.M
	if ao == 0 {
		goto ay
	}
	if an == 0 {
		aZ = ao
		goto v
	}
	base.MemoryCopy(m, ao, dT, an)
	aZ = ao
	goto v
az:
	if N == 0 {
		a1 = 1
		a2 = 0
		goto u
	}
	a0 = Fn12722(m, N)
	a = m.M
	if a0 == 0 {
		goto ax
	}
	if N == 0 {
		goto aB
	}
	base.MemoryCopy(m, a0, bH, N)
aB:
	a1 = a0
	a2 = N
	goto u
w:
	Fn10596(m, b+80, b+8)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bV == -1 {
		goto aC
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f8
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV
	goto a
Z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f5
	do = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = do
	if base.I32_wrap_i64(do) == -1 {
		goto w
	}
	Fn9637(m, b)
	a = m.M
	goto i
V:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto w
Y:
	if ap == 0 {
		goto g
	}
	Fn12726(m, ad)
	a = m.M
	goto g
W:
	bL = ap ^ -2147483648
	goto X
aD:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb
	goto b
x:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8633(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8633(m, 4, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bT + 1
	if bT < 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bc
	goto b
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS + 1
	if 0 <= bS {
		goto aD
	}
	goto x
ag:
	bQ = -1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d2 != bQ {
		goto aG
	}
	a9 = bR
	ba = bQ
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	hq = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = hq
	goto b
ae:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq != 0 {
		goto aH
	}
	a7 = 4
z:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fV
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(dZ)
	goto b
aa:
	bP = bO ^ -2147483648
	goto ab
aH:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = aq << 2
	as = Fn12722(m, ar)
	a = m.M
	if as == 0 {
		goto aF
	}
	if ar == 0 {
		a7 = as
		goto z
	}
	base.MemoryCopy(m, as, d1, ar)
	a7 = as
	goto z
aG:
	if O == 0 {
		a9 = 1
		ba = 0
		goto y
	}
	a8 = Fn12722(m, O)
	a = m.M
	if a8 == 0 {
		goto aE
	}
	if O == 0 {
		goto aI
	}
	base.MemoryCopy(m, a8, bR, O)
aI:
	a9 = a8
	ba = O
	goto y
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if d5 == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	A = ga ^ dp
	r = 56
	s = 65280
	t = 40
	u = 16711680
	v = 24
	w = 4278190080
	x = 8
	K = (A<<(uint(r)%64) | A&s<<(uint(t)%64) | (A&u<<(uint(v)%64) | A&w<<(uint(x)%64)) | (int64(uint64(A)>>(uint(x)%64))&w | int64(uint64(A)>>(uint(v)%64))&u | (int64(uint64(A)>>(uint(t)%64))&s | int64(uint64(A)>>(uint(r)%64))))) * -6364136223846793006
	y = K<<(uint(r)%64) | K&s<<(uint(t)%64) | (K&u<<(uint(v)%64) | K&w<<(uint(x)%64)) | (int64(uint64(K)>>(uint(x)%64))&w | int64(uint64(K)>>(uint(v)%64))&u | (int64(uint64(K)>>(uint(t)%64))&s | int64(uint64(K)>>(uint(r)%64)))) ^ A*3278503208170049880
	B = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	L = (y<<(uint(r)%64) | y&s<<(uint(t)%64) | (y&u<<(uint(v)%64) | y&w<<(uint(x)%64)) | (int64(uint64(y)>>(uint(x)%64))&w | int64(uint64(y)>>(uint(v)%64))&u | (int64(uint64(y)>>(uint(t)%64))&s | int64(uint64(y)>>(uint(r)%64))))) * (B ^ -1)
	dq = base.I64_rotl(L<<(uint(r)%64)|L&s<<(uint(t)%64)|(L&u<<(uint(v)%64)|L&w<<(uint(x)%64))|(int64(uint64(L)>>(uint(x)%64))&w|int64(uint64(L)>>(uint(v)%64))&u|(int64(uint64(L)>>(uint(t)%64))&s|int64(uint64(L)>>(uint(r)%64))))^y*(B<<(uint(r)%64)|B&s<<(uint(t)%64)|(B&u<<(uint(v)%64)|B&w<<(uint(x)%64))|(int64(uint64(B)>>(uint(x)%64))&w|int64(uint64(B)>>(uint(v)%64))&u|(int64(uint64(B)>>(uint(t)%64))&s|int64(uint64(B)>>(uint(r)%64))))), y)
	at = bd & base.I32_wrap_i64(dq)
	bW = 0
aJ:
	bx = *(*int64)(unsafe.Add(a, uint32(a5+at)))
	dr = bx ^ int64(uint64(dq)>>25)&127*72340172838076673
	al = (dr ^ -1) & (dr + -72340172838076673) & -9187201950435737472
aK:
	if al == 0 {
		goto aL
	}
	bX = a5 - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(al)))>>3)+at)&bd<<4
	gb = *(*int64)(unsafe.Add(a, uint32(bX+-16)))
	if dp != gb {
		al = (al + -1) & al
		goto aK
	}
	be = *(*int32)(unsafe.Add(a, uint32(bX+-8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bY) <= uint32(be) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d6 + be<<2
	goto a
aN:
	d7 = m.G0
	E = d7 - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = be
	ds = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ds | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ds | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19575812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	goto aN
aL:
	if bx&(bx<<1)&-9187201950435737472 != 0 {
		goto i
	}
	bZ = bW + 8
	at = (at + bZ) & bd
	bW = bZ
	goto aJ
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if ax == 0 {
		goto aO
	}
	Fn10563(m, b+80, l2)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ej == 0 {
		goto aP
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = dx
	gi = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dw
	gj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dv
	gk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = du
	gl = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gl
	ek = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ek
	z = 0
d:
	if z == 0 {
		goto a
	}
	aV = z
aQ:
	dk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dk {
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dl
	if dl != 0 {
		goto a
	}
	Fn2144(m, aV)
	a = m.M
	goto a
aR:
	ei = m.G0
	F = ei - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bg
	dt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dt | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = dt | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19575828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	g = b + 160
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b2 < 0 {
		goto aS
	}
	b3 = 3
aT:
	switch b3 {
	default:
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	case 5:
		goto aY
	case 6:
		goto aZ
	case 7:
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
e:
	b8 = b + 80
	Fn10560(m, b8, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	eh = 0
	gd = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gd
	ge = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ge
	gf = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gg
	gh = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gh
	base.MemoryCopy(m, bf, b8, int32(72))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	Fn9637(m, b+40)
	a = m.M
	goto j
aj:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b0 = Fn10597(m, l1+64, ea, eb)
	a = m.M
	if b0 == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(b1) <= uint32(bg) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ec + bg<<2
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bl
	goto e
A:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn8633(m, 1, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn8633(m, 4, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
	if b7 < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bm
	goto e
aZ:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
	if 0 <= b6 {
		goto a1
	}
	goto A
aY:
	b4 = -1
	P = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eg != b4 {
		goto a4
	}
	bj = b5
	bk = b4
B:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	goto e
aX:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483644
	hr = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = hr
	goto e
aW:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != 0 {
		goto a5
	}
	bh = 4
C:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ee)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483646
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gc
	goto e
aU:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483647
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(ed)
	goto e
aS:
	b3 = b2 ^ -2147483648
	goto aT
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = au << 2
	aw = Fn12722(m, av)
	a = m.M
	if aw == 0 {
		goto a3
	}
	if av == 0 {
		bh = aw
		goto C
	}
	base.MemoryCopy(m, aw, ef, av)
	bh = aw
	goto C
a4:
	if P == 0 {
		bj = 1
		bk = 0
		goto B
	}
	bi = Fn12722(m, P)
	a = m.M
	if bi == 0 {
		goto a2
	}
	if P == 0 {
		goto a6
	}
	base.MemoryCopy(m, bi, b5, P)
a6:
	bj = bi
	bk = P
	goto B
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < di {
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dj
	if dj != 0 {
		goto a
	}
	Fn2144(m, ak)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bt = b + 80
	fm = m.G0
	R = fm - 16
	m.G0 = R
	bu = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if bu == 20193232 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bu+84)))
	if fn&536870912 != 0 {
		goto l
	}
	fo = Fn2627(m, bu, 20193232)
	a = m.M
	if fo != 0 {
		goto l
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	aP = -1
E:
	m.G0 = R + 16
	if aP < 0 {
		goto a7
	}
	if aP == 0 {
		ak = n
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c6 = 80
	l = b + c6
	fv = m.G0
	d = fv - c6
	m.G0 = d
	Fn9706(m, d+8, aj)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	g7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if g7 != 1 {
		goto a8
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ha
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bz
	bv = 1
F:
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	m.G0 = d + 80
	fz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if fz == 1 {
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(c9) <= uint32(bw) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fA + bw<<2
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		z = n
		goto d
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		z = n
		goto d
	}
	Fn2144(m, aj)
	a = m.M
	z = n
	goto d
m:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cS == 0 {
		ak = aL
		goto k
	}
	aM = cS
	n = aL
	goto D
bb:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cR == 0 {
		goto bc
	}
	Fn10563(m, b+80, l2)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if fj != 0 {
		goto bd
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = cR
	n = fk
	goto D
be:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g2
	fi = m.G0
	p = fi - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 160
	dE = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dE)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dE)%64) | base.I64_extend_i32_u(p)
	Fn8594(m, 16780435, p+16, 19575876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	fh = m.G0
	I = fh - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bq
	dD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = dD | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = dD | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19575844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = dC
	gV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dB
	gW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dA
	gX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dz
	gY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gY
	fg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fg
	goto a
G:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if cz == 0 {
		aL = ag
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	aF = b + 48
	G = b + 88
	aG = eQ
	cA = cz << 3
bh:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)))
	ah = Fn2159(m, eR, ag, 2)
	a = m.M
	if ah != 0 {
		goto bi
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	cB = eT + 88
	aH = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eS
	if aH == 0 {
		goto bj
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eV = *(*int32)(unsafe.Add(a, _consts[79]))
	if eV == 2 {
		goto bk
	}
	eW = 0
	eX = m.G0
	V = eX - 16
	m.G0 = V
	cC = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = eW
	cD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b + 239
	eY = *(*int32)(unsafe.Add(a, _consts[79]))
	if eY != 2 {
		goto bl
	}
	Fn4273(m, cD)
	a = m.M
	eZ = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = cC
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if e0 == eZ {
		goto H
	}
	Fn8563(m)
	a = m.M
H:
	m.G0 = V + 16
bk:
	e1 = *(*int32)(unsafe.Add(a, _consts[81]))
	if eU == e1 {
		goto bm
	}
	cE = 0
	e2 = m.G0
	cF = 48
	i = e2 - cF
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(cE)
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(e3)
	Fn11411(m, i+36, i+47)
	a = m.M
	gF = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = gI
	m.G0 = i + cF
	gJ = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gM
bn:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(aF))) = gQ
bo:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fc == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs == 0 {
		goto bp
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cN == 0 {
		goto bq
	}
	m.T0[cN].(func(*base.Module, int32))(m, bs)
	a = m.M
bq:
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if fd != 0 {
		Fn12726(m, bs)
		a = m.M
	}
f:
	cQ = cA + -8
	if cQ == 0 {
		aL = ag
		goto m
	}
	aG = aG + 8
	cA = cQ
	goto bh
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if eN == -1 {
		goto bb
	}
	Fn10563(m, b+80, l2)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eO != 0 {
		goto bg
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ag = eP
	goto G
aP:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bn = b + 156
	el = m.G0
	Q = el - 16
	m.G0 = Q
	bo = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if bo == 20193232 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	if em&536870912 != 0 {
		goto n
	}
	en = Fn2627(m, bo, 20193232)
	a = m.M
	if en != 0 {
		goto n
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	aA = -1
I:
	m.G0 = Q + 16
	if aA < 0 {
		goto br
	}
	if aA == 0 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cn = 80
	k = b + cn
	eu = m.G0
	c = eu - cn
	m.G0 = c
	Fn9706(m, c+8, af)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if gm != 1 {
		goto bs
	}
	gn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gq
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = by
	bp = 1
K:
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	m.G0 = c + 80
	ey = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ey == 1 {
		goto be
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(cq) <= uint32(bq) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ez + bq<<2
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		z = o
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		z = o
		goto d
	}
	Fn2144(m, af)
	a = m.M
	z = o
	goto d
J:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if eM != -1 {
		ag = o
		goto G
	}
	aL = o
	goto m
br:
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = eB + 88
	aC = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = eA
	if aC == 0 {
		goto bt
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eD = *(*int32)(unsafe.Add(a, _consts[79]))
	if eD == 2 {
		goto bu
	}
	eE = 0
	eF = m.G0
	T = eF - 16
	m.G0 = T
	cu = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = eE
	cv = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b + 239
	eG = *(*int32)(unsafe.Add(a, _consts[79]))
	if eG != 2 {
		goto bv
	}
	Fn4273(m, cv)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = cu
	eI = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if eI == eH {
		goto L
	}
	Fn8563(m)
	a = m.M
L:
	m.G0 = T + 16
bu:
	eJ = *(*int32)(unsafe.Add(a, _consts[81]))
	if eC != eJ {
		goto bw
	}
	Fn8570(m, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eo = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if eo != 20225472 {
		goto bx
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ca != -1 {
		cj = ca
		goto M
	}
bx:
	cb = Fn2165(m, o)
	a = m.M
	if cb != -1 {
		cj = cb
		goto M
	}
	S = Fn4125(m)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(S+4)))
	cc = *(*int32)(unsafe.Add(a, _consts[16]))
	if ep == cc {
		goto by
	}
	Fn4105(m, S)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	aA = -1
	goto I
M:
	et = Fn1781(m, ax, o, cj, Q+12)
	a = m.M
	if et != -3 {
		goto bz
	}
	ay = 0
	az = -1
p:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ay
	aA = az
	goto I
by:
	cd = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if cd != 20193232 {
		goto bA
	}
	cf = 17036955
	cg = cc
bB:
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = S
	es = Fn4103(m, cg, cf, Q)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ci
	if ci != 0 {
		goto o
	}
	Fn2144(m, S)
	a = m.M
	goto o
bA:
	eq = Fn2627(m, cd, 20193232)
	a = m.M
	if eq != 0 {
		goto bC
	}
	ce = 17036996
bD:
	er = *(*int32)(unsafe.Add(a, _consts[16]))
	cf = ce
	cg = er
	goto bB
bC:
	ce = 17036955
	goto bD
bz:
	ae = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ae == 0 {
		ck = 0
		ay = ck
		az = ck
		goto p
	}
	cl = 1
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		ay = ae
		az = cl
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm + 1
	ay = ae
	az = cl
	goto p
bE:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	if !(4294967295 < uint64(by)) {
		*(*uint32)(unsafe.Add(a, uint32(k)+4)) = uint32(by)
		bp = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	ev = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if ev != 0 {
		goto bF
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ew
	gr = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gr
	aB = Fn12722(m, 12)
	a = m.M
	if aB == 0 {
		goto bE
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ex
	gs = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(aB))) = gs
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aB
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cp
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(co)
	bp = cp
	goto K
N:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Fn8988(m, b+40)
	a = m.M
	goto J
bw:
	aE = b + 88
	cx = 0
	eK = m.G0
	cy = 48
	h = eK - cy
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(cx)
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eL)
	Fn11411(m, h+36, h+47)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(aE))) = gw
	m.G0 = h + cy
	gx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gA
	goto N
bt:
	U = b + 160
	aD = Fn12722(m, 8)
	a = m.M
	if aD != 0 {
		goto bG
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn11406(m, T+4)
	a = m.M
	goto L
bG:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aD))) = 19765396
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+28)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cw)
	goto N
bm:
	Fn8570(m, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	X = b + 40
	e4 = m.G0
	Y = e4 - 48
	m.G0 = Y
	cH = Fn2163(m, ah)
	a = m.M
	if -1 < cH {
		goto bH
	}
	aJ = Fn4125(m)
	a = m.M
	if aJ == 0 {
		goto bI
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e6 = *(*int32)(unsafe.Add(a, _consts[79]))
	if e6 == 2 {
		goto bJ
	}
	Fn8564(m, Y+47)
	a = m.M
bJ:
	e7 = *(*int32)(unsafe.Add(a, _consts[81]))
	if e5 == e7 {
		goto bK
	}
	Fn8565(m, Y+8, aJ)
	a = m.M
bL:
	aK = Y + 8
	gR = *(*int64)(unsafe.Add(a, uint32(aK)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = gU
	cJ = 1
bM:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cJ)
	m.G0 = Y + 48
	cK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cK {
		goto O
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cL
	if cL != 0 {
		goto O
	}
	Fn2144(m, ah)
	a = m.M
O:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if e8 != 0 {
		goto bo
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if e9 == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(cM) <= uint32(br) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fa + br<<2
	aV = ag
	goto aQ
bj:
	W = b + 160
	aI = Fn12722(m, 8)
	a = m.M
	if aI != 0 {
		goto bO
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn11406(m, V+4)
	a = m.M
	goto H
bO:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aI))) = 19765396
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+28)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cG)
	goto bn
bK:
	Fn8570(m, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(base.B2i32(cH != cI))
	cJ = cI
	goto bM
bI:
	Fn8566(m, Y+8)
	a = m.M
	goto bL
bN:
	fb = m.G0
	H = fb - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = br
	dy = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = dy | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = dy | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19575892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[49]))
	if !(fe < ff) {
		Fn8601(m, Z)
		a = m.M
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto f
	}
	Fn2144(m, Z)
	a = m.M
	goto f
bc:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
bd:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = dI
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dH
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dG
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dF
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g6
	fl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fl
	z = 0
	goto d
a9:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ho
	fO = m.G0
	q = fO - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(q))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 160
	dK = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dK)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dK)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 19575924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aU = b + 200
	hh = *(*int64)(unsafe.Add(a, uint32(aU)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hk
	Fn8988(m, b+40)
	a = m.M
	ak = n
	goto k
bP:
	aT = b + 200
	dg = 0
	fM = m.G0
	dh = 48
	j = fM - dh
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(dg)
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(fN)
	Fn11411(m, j+36, j+47)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(aT))) = hg
	m.G0 = j + dh
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 1
	goto P
ba:
	fL = m.G0
	J = fL - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bw
	dJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = dJ | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = dJ | base.I64_extend_i32_u(J+12)
	Fn8594(m, 16778292, J+16, 19575908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = fC + 88
	aR = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = fB
	if aR == 0 {
		goto bQ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fE = *(*int32)(unsafe.Add(a, _consts[79]))
	if fE == 2 {
		goto bR
	}
	fF = 0
	fG = m.G0
	ab = fG - 16
	m.G0 = ab
	dd = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = fF
	de = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = b + 239
	fH = *(*int32)(unsafe.Add(a, _consts[79]))
	if fH != 2 {
		goto bS
	}
	Fn4273(m, de)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = dd
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if fJ == fI {
		goto Q
	}
	Fn8563(m)
	a = m.M
Q:
	m.G0 = ab + 16
bR:
	fK = *(*int32)(unsafe.Add(a, _consts[81]))
	if fD != fK {
		goto bP
	}
	Fn8570(m, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fp = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if fp != 20225472 {
		goto bT
	}
	cT = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cT != -1 {
		c2 = cT
		goto R
	}
bT:
	cU = Fn2165(m, n)
	a = m.M
	if cU != -1 {
		c2 = cU
		goto R
	}
	aa = Fn4125(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	cV = *(*int32)(unsafe.Add(a, _consts[16]))
	if fq == cV {
		goto bU
	}
	Fn4105(m, aa)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	aP = -1
	goto E
R:
	fu = Fn1781(m, aM, n, c2, R+12)
	a = m.M
	if fu != -3 {
		goto bV
	}
	aN = 0
	aO = -1
r:
	*(*int32)(unsafe.Add(a, uint32(bt))) = aN
	aP = aO
	goto E
bU:
	cW = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if cW != 20193232 {
		goto bW
	}
	cY = 17036955
	cZ = cV
bX:
	*(*int32)(unsafe.Add(a, uint32(R))) = n
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aa
	ft = Fn4103(m, cZ, cY, R)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1
	if c1 != 0 {
		goto q
	}
	Fn2144(m, aa)
	a = m.M
	goto q
bW:
	fr = Fn2627(m, cW, 20193232)
	a = m.M
	if fr != 0 {
		goto bY
	}
	cX = 17036996
bZ:
	fs = *(*int32)(unsafe.Add(a, _consts[16]))
	cY = cX
	cZ = fs
	goto bX
bY:
	cX = 17036955
	goto bZ
bV:
	ai = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if ai == 0 {
		c3 = 0
		aN = c3
		aO = c3
		goto r
	}
	c4 = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c5 {
		aN = ai
		aO = c4
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c5 + 1
	aN = ai
	aO = c4
	goto r
b0:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn8600(m, 20089860, 55, d+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if !(4294967295 < uint64(bz)) {
		*(*uint32)(unsafe.Add(a, uint32(l)+4)) = uint32(bz)
		bv = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 64
	fw = Fn8815(m, d+8, 19642000, 38)
	a = m.M
	if fw != 0 {
		goto b1
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fx
	hb = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hb
	aQ = Fn12722(m, 12)
	a = m.M
	if aQ == 0 {
		goto b0
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = fy
	hc = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = hc
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aQ
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = c8
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(c7)
	bv = c8
	goto F
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	ac = b + 200
	aS = Fn12722(m, 8)
	a = m.M
	if aS != 0 {
		goto b2
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn11406(m, ab+4)
	a = m.M
	goto Q
b2:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aS))) = 19765396
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+28)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(df)
	goto P
}
func Fn10697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d4, b, bR, d5, bS, D, d6, d7, d8, u, bT, bU, d9, ea, v, U int32
	var aH, eb, bV, bW, aI, bX, ec, bY, ed, V, aJ, aK, ee, w, W, aL int32
	var ef, eg, eh, ei, I, aM, ej, c, ek, aN, el, em, en, eo, ep, eq int32
	var X, J, er, es, bZ, b0, et, eu, ev, y, ew, Y, Z, aa, b1, b2 int32
	var ex, b3, b4, aO, ey, b5, aP, b6, x, aQ, aR, ez, aS, eA, b7, eB int32
	var b8, aT, b9, eC, K, L, N, O, aU, ca, cb, cc, E, cd, eD, eE int32
	var ab, eF, eG, ce, cf, cg, eH, eI, ch, ci, cj, ck, cl, eJ, aV, cm int32
	var cn, eK, co, cp, i, cq, cr, aW, aX, cs, ct, aY, aZ, cu, cv, ac int32
	var eL, cw, eM, cx, eN, a0, eO, eP, eQ, a1, cy, cz, cA, ad, eR, j int32
	var f, cB, cC, a2, a3, cD, cE, a4, a5, cF, cG, ae, eS, cH, eT, cI int32
	var eU, a6, eV, eW, eX, a7, cJ, cK, cL, af, eY, k, g, cM, cN, a8 int32
	var a9, cO, cP, ba, bb, cQ, cR, ag, eZ, cS, e0, cT, e1, bc, e2, e3 int32
	var e4, bd, cU, cV, cW, ah, e5, l, h, cX, cY, be, bf, cZ, c0, bg int32
	var bh, c1, c2, ai, e6, c3, e7, c4, e8, bi, e9, fa, fb, bj, c5, c6 int32
	var c7, aj, c8, fc, fd, fe, ff, fg, bk, ak, al, fh, F, bl, c9, da int32
	var fi, db, dc, bm, bn, fj, fk, fl, fm, fn, bo, fo, fp, fq, fr, p int32
	var am, bp, fs, ft, fu, bq, an, ao, fv, G, br, dd, de, fw, df, dg int32
	var bs, bt, fx, fy, fz, fA, fB, bu, fC, fD, fE, fF, q, ap, bv, fG int32
	var dh, fH, d, fI, fJ, bw, bx, fK, by, fL, fM, fN, fO, di, P, r int32
	var aq, bz, dj, dk, fP, e, fQ, fR, bA, bB, fS, bC, fT, fU, fV, fW int32
	var dl, Q, s, ar, bD, dm, fX, fY, fZ, f0, dn, H, do, f1, f2, f3 int32
	var f4, bE, n, o, dp, dq, bF, bG, dr, ds, bH, bI, dt, du, as, f5 int32
	var dv, f6, dw, f7, bJ, f8, f9, ga, bK, dx, dy, dz, at, gb, dA, gc int32
	var gd, ge, z, gf, A, gg, R, t, au, bL, dB, bM, dC, dD, S, dE int32
	var dF, B, av, bN, gh, gi, gj, gk, gl, gm, gn, gp, C, dG, gq, gr int32
	var dH, dI, gs, dJ, dK int32
	var gt, gu, gv, gw, gx, gy, gz, gA, dL, gB, gC, gD, gE, gF, bO, dM int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, aw, gQ, gR, gS, T, gT int64
	var gU, gV, gW, gX, gY, dN, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, ax, hb, hc, hd, he, hf, hg, hh, hi, hj, ay, hk, hl, hm int64
	var hn, ho, hp, hq, hr, hs, az, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var aA, hC, hD, hE, hF, hG, hH, hI, hJ, hK, aB, hL, hM, hN, hO, hP int64
	var hQ, hR, hS, hT, aC, hU, hV, hW, hX, hY, hZ, h0, h1, h2, aD, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, aE, dO, dP, dQ, dR, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv int64
	var iw, bP, bQ, dS, dT, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, aF, iM, iN, iO, iP, iQ, iR, iS, iT, iU, aG, iV int64
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, dU, dV, i5, i6, i7, i8, i9 int64
	var ja, jb, jc, jd, je, dW, dX, dY, dZ, jf, jg, jh, ji, d0, d1, d2 int64
	var d3, jj, jk, jl, jm int64
	_, _ = gb, gg
	d4 = m.G0
	b = d4 - 320
	m.G0 = b
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	bS = 32
	D = b + bS
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+101)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+102)))
	d8 = m.G0
	u = d8 - 48
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+40)) = uint8(d6)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+44)) = uint8(d7)
	Fn10160(m, u+12, l2, l3, u+bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bT != 2 {
		goto W
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[82])))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[83]))))
	v = Fn12722(m, 72)
	a = m.M
	if v == 0 {
		goto X
	}
	if l3 == 0 {
		aH = 1
		goto o
	}
	U = Fn12722(m, l3)
	a = m.M
	if U == 0 {
		goto Y
	}
	if l3 == 0 {
		aH = U
		goto o
	}
	base.MemoryCopy(m, U, l2, l3)
	aH = U
o:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = ea
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = d9
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(D))) = 4294967296
Z:
	m.G0 = u + 48
	bV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bV == -1 {
		goto aa
	}
	if bV != 0 {
		goto ab
	}
	if bR&255 == 2 {
		goto ac
	}
	bW = bR
ad:
	if bW&1 == 0 {
		goto ae
	}
ab:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gz
a:
	m.G0 = b + 320
	return
Y:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gt = *(*int64)(unsafe.Add(a, uint32(u)+16))
	gu = *(*int64)(unsafe.Add(a, uint32(u)+24))
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(eb)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = gu
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(D))) = -1
	goto Z
d:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 2 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dE
	goto a
p:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dC {
		goto a
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dD
	if dD != 0 {
		goto a
	}
	Fn2144(m, bM)
	a = m.M
	goto a
q:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = g1
	eK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eK
	co = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp
	if cm == 2 {
		goto ag
	}
	i = b + 76
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq&cr != 0 {
		goto ah
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if aW == aX {
		goto ai
	}
	ac = base.B2i32(uint32(aX) < uint32(aW)) - base.B2i32(uint32(aW) < uint32(aX))
r:
	if ac != 0 {
		cA = ac
		goto s
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	cw = 60
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cx = 3600
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	a0 = eL*cw + eM*cx + eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	a1 = eO*cw + eP*cx + eQ
	if a0 == a1 {
		goto aj
	}
	ad = base.B2i32(uint32(a1) < uint32(a0)) - base.B2i32(uint32(a0) < uint32(a1))
g:
	if 0 < base.I32_extend8_s(ad) {
		goto ak
	}
ag:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eR == 2 {
		goto al
	}
	j = b + 76
	f = l1 + 20
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if cB&cC != 0 {
		goto am
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if a2 == a3 {
		goto an
	}
	ae = base.B2i32(uint32(a3) < uint32(a2)) - base.B2i32(uint32(a2) < uint32(a3))
t:
	if ae != 0 {
		cL = ae
		goto u
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	cH = 60
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	cI = 3600
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	a6 = eS*cH + eT*cI + eU
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	a7 = eV*cH + eW*cI + eX
	if a6 == a7 {
		goto ao
	}
	af = base.B2i32(uint32(a7) < uint32(a6)) - base.B2i32(uint32(a6) < uint32(a7))
h:
	if -1 < base.I32_extend8_s(af) {
		goto ap
	}
al:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if eY == 2 {
		goto aq
	}
	k = b + 76
	g = l1 + 40
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if cM&cN != 0 {
		goto ar
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if a8 == a9 {
		goto as
	}
	ag = base.B2i32(uint32(a9) < uint32(a8)) - base.B2i32(uint32(a8) < uint32(a9))
v:
	if ag != 0 {
		cW = ag
		goto w
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	cS = 60
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cT = 3600
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	bc = eZ*cS + e0*cT + e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	bd = e2*cS + e3*cT + e4
	if bc == bd {
		goto at
	}
	ah = base.B2i32(uint32(bd) < uint32(bc)) - base.B2i32(uint32(bc) < uint32(bd))
i:
	if base.I32_extend8_s(ah) < 0 {
		goto au
	}
aq:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if e5 == 2 {
		goto av
	}
	l = b + 76
	h = l1 + 60
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if cX&cY != 0 {
		goto aw
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if be == bf {
		goto ax
	}
	ai = base.B2i32(uint32(bf) < uint32(be)) - base.B2i32(uint32(be) < uint32(bf))
x:
	if ai != 0 {
		c7 = ai
		goto y
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	c3 = 60
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	c4 = 3600
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	bi = e6*c3 + e7*c4 + e8
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	bj = e9*c3 + fa*c4 + fb
	if bi == bj {
		goto ay
	}
	aj = base.B2i32(uint32(bj) < uint32(bi)) - base.B2i32(uint32(bi) < uint32(bj))
j:
	if base.I32_extend8_s(aj) < 1 {
		goto az
	}
av:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if c8 == 2 {
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn10430(m, b+240, c8, fc)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fd == 0 {
		goto aA
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dR
	ic = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dQ
	id = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dP
	ie = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = dO
	ig = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ig
	fe = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fe
b:
	if cn == 0 {
		goto a
	}
	goto p
z:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eJ
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = g0
	aV = cj
	cm = ck
	cn = cl
	goto q
e:
	Fn9637(m, b+32)
	a = m.M
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	ch = 0
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ci == -1 {
		S = ch
		goto d
	}
	cj = ch
	ck = ci
	cl = 0
	goto z
A:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	eI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
B:
	aU = b + 200 | 4
	ca = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if cb == 0 {
		goto aB
	}
	cc = cb
	E = ca
aC:
	Fn9357(m, E+16)
	a = m.M
	cd = E + 56
	eD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if eD == -1 {
		goto aD
	}
	Fn9358(m, cd)
	a = m.M
aD:
	eE = *(*int32)(unsafe.Add(a, uint32(E)))
	if eE != -1 {
		goto aE
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+4)))
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[49]))
	if eF < eG {
		goto aF
	}
	Fn8601(m, ab)
	a = m.M
f:
	cg = cc + -1
	if cg != 0 {
		cc = cg
		E = E + 72
		goto aC
	}
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eH == 0 {
		goto aG
	}
	Fn12725(m, ca)
	a = m.M
aG:
	goto A
aH:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((eg+-1)&255) {
		goto aJ
	}
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(eh)
aJ:
	Fn10730(m, b+200, l2, l3, 2)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+200))
	switch ei + 1 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	Fn9637(m, b+200)
	a = m.M
	goto A
aa:
	aI = b + 32 | 4
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch ec {
	default:
	case 1:
		goto aM
	case 2:
		bY = bX
		goto C
	}
D:
	ed = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	gA = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gA
	dL = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dL
	V = base.I32_wrap_i64(dL)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aJ == -1 {
		S = V
		goto d
	}
	aK = base.B2i32(V == 2)
	if aK == 0 {
		cj = V
		ck = aJ
		cl = aK
		goto z
	}
	Fn8848(m, b+240, b+8|4)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ee == 0 {
		aV = V
		cm = aJ
		cn = aK
		goto q
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gE
	Fn10400(m, b+280, b+200)
	a = m.M
	w = Fn12723(m, 72)
	a = m.M
	if w == 0 {
		goto aI
	}
	if l3 == 0 {
		aL = 1
		goto E
	}
	W = Fn12723(m, l3)
	a = m.M
	if W == 0 {
		goto aH
	}
	if l3 == 0 {
		aL = W
		goto E
	}
	base.MemoryCopy(m, W, l2, l3)
	aL = W
E:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = -2147483574
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(w))) = -2147483643
	gF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = gF
	ef = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = ef
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto p
ac:
	bW = d5
	goto ad
C:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bY)
	goto D
aM:
	if bX&255 != 0 {
		goto D
	}
	bY = 0
	goto C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	gT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gU
	Fn9637(m, b+32)
	a = m.M
	goto a
aL:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aO == 0 {
		goto B
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b5 = 0
	aP = b5
	b6 = b5
aN:
	x = ey + aP*72
	aQ = aP
aO:
	aR = x + 16
	ez = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ez == -2147483583 {
		goto aP
	}
	aS = aQ + 1
	if aO != aS {
		x = x + 72
		aQ = aS
		goto aO
	}
	if b6&1 != 0 {
		b9 = aS
		goto F
	}
	goto B
aK:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	dM = bO & 65535
	I = b + 240
	aM = b + 120
	ej = m.G0
	c = ej - 80
	m.G0 = c
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if ek != 1 {
		goto aQ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	Fn8826(m, c+8)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if em == 1 {
		goto aR
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if el == eo {
		goto aS
	}
	Fn8826(m, c+8)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ep == 1 {
		goto aT
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(eq)))
	J = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < J {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = J + 1
	if J == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = J
	if J != 0 {
		goto l
	}
	Fn2144(m, X)
	a = m.M
l:
	Fn8852(m, I, b+124)
	a = m.M
G:
	m.G0 = c + 80
	y = base.I32_wrap_i64(int64(uint64(bO) >> 32))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	if ew != 1 {
		goto aU
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gP
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if base.B2i32(dM == 0) == 0 {
		goto aV
	}
	K = Y
	L = aa
	N = Z
	O = y
	T = aw
	goto c
aT:
	gK = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gN
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	gG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gJ
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	eu = 0
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(aM)+2))
	*(*int32)(unsafe.Add(a, uint32(I)+2)) = ev
	goto G
aS:
	er = 0
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(er)
	es = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+15)))
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(es)
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+13)))
	b0 = 8
	et = bZ<<(uint(b0)%32) | int32(uint32(bZ)>>(uint(b0)%32))
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(et)
	goto G
aU:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+242))
	if dM == 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
	goto e
aV:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if !(b1 <= 1073741823) {
		K = Y
		L = aa
		N = Z
		O = y
		T = aw
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if b2 != 0 {
		K = Y
		L = aa
		N = Z
		O = y
		T = aw
		goto c
	}
	Fn2144(m, y)
	a = m.M
	K = Y
	L = aa
	N = Z
	O = y
	T = aw
	goto c
aW:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+208))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	K = 0
	L = aR
	N = b9
	O = eC
	T = gS
	goto c
F:
	goto aW
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(x)+28))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = b7
	gQ = *(*int64)(unsafe.Add(a, uint32(x)+20))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gQ
	Fn9357(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = -2147483573
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = b7
	gR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = gR
	eB = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = eB
	b8 = 1
	aT = aQ + b8
	if aT != aO {
		aP = aT
		b6 = b8
		goto aN
	}
	b9 = aT
	goto F
aE:
	Fn9645(m, E)
	a = m.M
	goto f
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto f
	}
	Fn2144(m, ab)
	a = m.M
	goto f
H:
	R = b + 144
	t = Fn12722(m, 72)
	a = m.M
	if t == 0 {
		goto aX
	}
	if l3 == 0 {
		bL = 1
		goto I
	}
	au = Fn12722(m, l3)
	a = m.M
	if au == 0 {
		goto aY
	}
	if l3 == 0 {
		bL = au
		goto I
	}
	base.MemoryCopy(m, au, l2, l3)
	bL = au
I:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = -1
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dB
	ja = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = je
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
J:
	gg = 0
	i5 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i6
	i7 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i7
	i8 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i8
	i9 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i9
	goto H
aZ:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gf = m.G0
	A = gf - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(A))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 319
	dV = 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dV)%64) | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dV)%64) | base.I64_extend_i32_u(A)
	Fn8594(m, 16780435, A+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ge = m.G0
	z = ge - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(z))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 319
	dU = 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dU)%64) | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dU)%64) | base.I64_extend_i32_u(z)
	Fn8594(m, 16780435, z+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if dA == -1 {
		S = aV
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	Fn10733(m, b+240, dA, gc, cp, co, l2, l3)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gd == -1 {
		S = aV
		goto d
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i4
	goto b
aA:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn10431(m, b+120, fX)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fY != 2 {
		goto a3
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	f0 = m.G0
	dn = 16
	H = f0 - dn
	m.G0 = H
	do = fZ & 255
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(do)+uint32(_consts[84]))))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(do<<2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(H))) = f2
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(H)
	Fn9351(m, b+280, 16779659, H+8)
	a = m.M
	m.G0 = H + dn
	bP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = bQ
	dS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bQ
	ix = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dS
	iy = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dT
	iz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bP
	iA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iA
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f3
	goto b
az:
	dk = b + 252
	fP = m.G0
	e = fP - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+76)
	fQ = Fn8682(m, e+4, 19618064, 16780778, e+16)
	a = m.M
	if fQ != 0 {
		goto a4
	}
	fR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fR != bA {
		bC = bA
		goto a5
	}
	bB = 1
	Fn8631(m, e+4, bA, bB, bB, bB)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = fS
a5:
	fT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fU = 84
	*(*uint8)(unsafe.Add(a, uint32(fT+bC))) = uint8(fU)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bC + 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(h)
	fV = Fn8682(m, e+4, 19618064, 16780778, e+16)
	a = m.M
	if fV == 0 {
		goto a6
	}
a4:
	Fn8600(m, 20089860, 55, e+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dh = b + 252
	fH = m.G0
	d = fH - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+56)
	fI = Fn8682(m, d+4, 19618064, 16780778, d+16)
	a = m.M
	if fI != 0 {
		goto a7
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fJ != bw {
		by = bw
		goto a8
	}
	bx = 1
	Fn8631(m, d+4, bw, bx, bx, bx)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = fK
a8:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fM = 84
	*(*uint8)(unsafe.Add(a, uint32(fL+by))) = uint8(fM)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = by + 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(g)
	fN = Fn8682(m, d+4, 19618064, 16780778, d+16)
	a = m.M
	if fN == 0 {
		goto a9
	}
a7:
	Fn8600(m, 20089860, 55, d+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+36)
	ft = Fn8682(m, b+240, 19618064, 16780778, b+200)
	a = m.M
	if ft != 0 {
		goto K
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if fu != bq {
		bu = bq
		goto M
	}
	an = b + 240
	ao = 1
	fv = m.G0
	G = fv - 16
	m.G0 = G
	br = ao + bq
	if uint32(ao) <= uint32(br) {
		goto ba
	}
	dd = 0
	Fn8633(m, dd, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+16)
	ff = Fn8682(m, b+240, 19618064, 16780778, b+200)
	a = m.M
	if ff != 0 {
		goto L
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if fg != bk {
		bo = bk
		goto N
	}
	ak = b + 240
	al = 1
	fh = m.G0
	F = fh - 16
	m.G0 = F
	bl = al + bk
	if uint32(al) <= uint32(bl) {
		goto bb
	}
	c9 = 0
	Fn8633(m, c9, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = cA
	goto g
ai:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aY == aZ {
		goto bc
	}
	ac = base.B2i32(uint32(aZ) < uint32(aY)) - base.B2i32(uint32(aY) < uint32(aZ))
	goto r
ah:
	if cr == 0 {
		goto bd
	}
	g2 = Fn8851(m, b+92)
	a = m.M
	g3 = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ax = g2 - g3 + g4*3600 + g5*60 + g6
be:
	if cq == 0 {
		goto bf
	}
	hb = Fn8851(m, l1+16)
	a = m.M
	hc = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	he = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ay = hb - hc + hd*3600 + he*60 + hf
bg:
	if ax == ay {
		goto bh
	}
	ad = base.B2i32(ay < ax) - base.B2i32(ax < ay)
	goto g
bd:
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	g8 = Fn8851(m, b+92)
	a = m.M
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ax = g7*3600 + g8 + g9*60 + ha
	goto be
bf:
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hh = Fn8851(m, l1+16)
	a = m.M
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ay = hg*3600 + hh + hi*60 + hj
	goto bg
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = base.B2i32(uint32(ct) < uint32(cs)) - base.B2i32(uint32(cs) < uint32(ct))
	goto s
bc:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	ac = base.B2i32(uint32(cv) < uint32(cu)) - base.B2i32(uint32(cu) < uint32(cv))
	goto r
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = base.B2i32(uint32(cz) < uint32(cy)) - base.B2i32(uint32(cy) < uint32(cz))
	goto g
u:
	af = cL
	goto h
an:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if a4 == a5 {
		goto bi
	}
	ae = base.B2i32(uint32(a5) < uint32(a4)) - base.B2i32(uint32(a4) < uint32(a5))
	goto t
am:
	if cC == 0 {
		goto bj
	}
	hk = Fn8851(m, b+92)
	a = m.M
	hl = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	az = hk - hl + hm*3600 + hn*60 + ho
bk:
	if cB == 0 {
		goto bl
	}
	ht = Fn8851(m, l1+36)
	a = m.M
	hu = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	hx = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aA = ht - hu + hv*3600 + hw*60 + hx
bm:
	if az == aA {
		goto bn
	}
	af = base.B2i32(aA < az) - base.B2i32(az < aA)
	goto h
bj:
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	hq = Fn8851(m, b+92)
	a = m.M
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	az = hp*3600 + hq + hr*60 + hs
	goto bk
bl:
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hz = Fn8851(m, l1+36)
	a = m.M
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aA = hy*3600 + hz + hA*60 + hB
	goto bm
bn:
	cD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cL = base.B2i32(uint32(cE) < uint32(cD)) - base.B2i32(uint32(cD) < uint32(cE))
	goto u
bi:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	ae = base.B2i32(uint32(cG) < uint32(cF)) - base.B2i32(uint32(cF) < uint32(cG))
	goto t
ao:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = base.B2i32(uint32(cK) < uint32(cJ)) - base.B2i32(uint32(cJ) < uint32(cK))
	goto h
w:
	ah = cW
	goto i
as:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if ba == bb {
		goto bo
	}
	ag = base.B2i32(uint32(bb) < uint32(ba)) - base.B2i32(uint32(ba) < uint32(bb))
	goto v
ar:
	if cN == 0 {
		goto bp
	}
	hC = Fn8851(m, b+92)
	a = m.M
	hD = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hF = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	aB = hC - hD + hE*3600 + hF*60 + hG
bq:
	if cM == 0 {
		goto br
	}
	hL = Fn8851(m, l1+56)
	a = m.M
	hM = int64(*(*int32)(unsafe.Add(a, uint32(g)+4)))
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hO = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aC = hL - hM + hN*3600 + hO*60 + hP
bs:
	if aB == aC {
		goto bt
	}
	ah = base.B2i32(aC < aB) - base.B2i32(aB < aC)
	goto i
bp:
	hH = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hI = Fn8851(m, b+92)
	a = m.M
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	aB = hH*3600 + hI + hJ*60 + hK
	goto bq
br:
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hR = Fn8851(m, l1+56)
	a = m.M
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hT = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aC = hQ*3600 + hR + hS*60 + hT
	goto bs
bt:
	cO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cW = base.B2i32(uint32(cP) < uint32(cO)) - base.B2i32(uint32(cO) < uint32(cP))
	goto w
bo:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	ag = base.B2i32(uint32(cR) < uint32(cQ)) - base.B2i32(uint32(cQ) < uint32(cR))
	goto v
at:
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = base.B2i32(uint32(cV) < uint32(cU)) - base.B2i32(uint32(cU) < uint32(cV))
	goto i
y:
	aj = c7
	goto j
ax:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if bg == bh {
		goto bu
	}
	ai = base.B2i32(uint32(bh) < uint32(bg)) - base.B2i32(uint32(bg) < uint32(bh))
	goto x
aw:
	if cY == 0 {
		goto bv
	}
	hU = Fn8851(m, b+92)
	a = m.M
	hV = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	hX = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	aD = hU - hV + hW*3600 + hX*60 + hY
bw:
	if cX == 0 {
		goto bx
	}
	h3 = Fn8851(m, l1+76)
	a = m.M
	h4 = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	h7 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	aE = h3 - h4 + h5*3600 + h6*60 + h7
by:
	if aD == aE {
		goto bz
	}
	aj = base.B2i32(aE < aD) - base.B2i32(aD < aE)
	goto j
bv:
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	h0 = Fn8851(m, b+92)
	a = m.M
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	aD = hZ*3600 + h0 + h1*60 + h2
	goto bw
bx:
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	h9 = Fn8851(m, l1+76)
	a = m.M
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	aE = h8*3600 + h9 + ia*60 + ib
	goto by
bz:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c7 = base.B2i32(uint32(c0) < uint32(cZ)) - base.B2i32(uint32(cZ) < uint32(c0))
	goto y
bu:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	ai = base.B2i32(uint32(c2) < uint32(c1)) - base.B2i32(uint32(c1) < uint32(c2))
	goto x
ay:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = base.B2i32(uint32(c6) < uint32(c5)) - base.B2i32(uint32(c5) < uint32(c6))
	goto j
N:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fp = 84
	*(*uint8)(unsafe.Add(a, uint32(fo+bo))) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bo + 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(l1)
	fq = Fn8682(m, b+240, 19618064, 16780778, b+200)
	a = m.M
	if fq != 0 {
		goto L
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fr
	ih = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ih
	p = Fn12723(m, 72)
	a = m.M
	if p == 0 {
		goto a2
	}
	if l3 == 0 {
		bp = 1
		goto O
	}
	am = Fn12723(m, l3)
	a = m.M
	if am == 0 {
		goto a1
	}
	if l3 == 0 {
		bp = am
		goto O
	}
	base.MemoryCopy(m, am, l2, l3)
	bp = am
O:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483643
	ii = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = ii
	fs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = fs
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
bA:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bo = fn
	goto N
bb:
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	fi = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	db = 8
	dc = da << 1
	if uint32(bl) < uint32(dc) {
		goto bB
	}
	bm = bl
bC:
	if uint32(bm) < uint32(db) {
		goto bD
	}
	bn = bm
bE:
	Fn8635(m, F+4, da, fi, bn, al, al)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if fj != 1 {
		goto bF
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8633(m, fk, fl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	bm = dc
	goto bC
bD:
	bn = db
	goto bE
bF:
	fm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = fm
	m.G0 = F + 16
	goto bA
M:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fD = 84
	*(*uint8)(unsafe.Add(a, uint32(fC+bu))) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bu + 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(f)
	fE = Fn8682(m, b+240, 19618064, 16780778, b+200)
	a = m.M
	if fE != 0 {
		goto K
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fF
	ij = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ij
	q = Fn12723(m, 72)
	a = m.M
	if q == 0 {
		goto a0
	}
	if l3 == 0 {
		bv = 1
		goto P
	}
	ap = Fn12723(m, l3)
	a = m.M
	if ap == 0 {
		goto aZ
	}
	if l3 == 0 {
		bv = ap
		goto P
	}
	base.MemoryCopy(m, ap, l2, l3)
	bv = ap
P:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483643
	ik = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = ik
	fG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = fG
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
bG:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bu = fB
	goto M
ba:
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	fw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	df = 8
	dg = de << 1
	if uint32(br) < uint32(dg) {
		goto bH
	}
	bs = br
bI:
	if uint32(bs) < uint32(df) {
		goto bJ
	}
	bt = bs
bK:
	Fn8635(m, G+4, de, fw, bt, ao, ao)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if fx != 1 {
		goto bL
	}
	fy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8633(m, fy, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	bs = dg
	goto bI
bJ:
	bt = df
	goto bK
bL:
	fA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = bt
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fA
	m.G0 = G + 16
	goto bG
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = -2147483645
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483628
	P = b + 240
	r = Fn12722(m, 72)
	a = m.M
	if r == di {
		goto bN
	}
	if l3 == 0 {
		bz = 1
		goto Q
	}
	aq = Fn12722(m, l3)
	a = m.M
	if aq == 0 {
		goto bO
	}
	if l3 == 0 {
		bz = aq
		goto Q
	}
	base.MemoryCopy(m, aq, l2, l3)
	bz = aq
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = -1
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dj
	im = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = im
	in = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = in
	io = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = iq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
a9:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = fO
	il = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(dh))) = il
	m.G0 = d + 32
	goto bM
bO:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = -2147483645
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483629
	Q = b + 240
	s = Fn12722(m, 72)
	a = m.M
	if s == dl {
		goto bQ
	}
	if l3 == 0 {
		bD = 1
		goto R
	}
	ar = Fn12722(m, l3)
	a = m.M
	if ar == 0 {
		goto bR
	}
	if l3 == 0 {
		bD = ar
		goto R
	}
	base.MemoryCopy(m, ar, l2, l3)
	bD = ar
R:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = -1
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dm
	is = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = is
	it = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = iw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
a6:
	fW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = fW
	ir = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(dk))) = ir
	m.G0 = e + 32
	goto bP
bR:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iC
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	n = b + 76
	o = b + 96
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	dq = *(*int32)(unsafe.Add(a, uint32(n)))
	if dp&dq != 0 {
		goto bS
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if bF == bG {
		goto bT
	}
	as = base.B2i32(uint32(bG) < uint32(bF)) - base.B2i32(uint32(bF) < uint32(bG))
S:
	if as != 0 {
		dz = as
		goto T
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	dv = 60
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	dw = 3600
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	bJ = f5*dv + f6*dw + f7
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	bK = f8*dv + f9*dw + ga
	if bJ == bK {
		goto bU
	}
	at = base.B2i32(uint32(bK) < uint32(bJ)) - base.B2i32(uint32(bJ) < uint32(bK))
m:
	switch at & 255 {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
	if bE&1 != 0 {
		goto J
	}
	goto k
U:
	gb = 0
	iV = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iV
	iW = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iW
	iX = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iX
	iY = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iY
	iZ = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iZ
	goto H
bW:
	if bE&1 != 0 {
		goto k
	}
	goto U
bV:
	if bE&1 == 0 {
		goto U
	}
	goto J
T:
	at = dz
	goto m
bT:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if bH == bI {
		goto bX
	}
	as = base.B2i32(uint32(bI) < uint32(bH)) - base.B2i32(uint32(bH) < uint32(bI))
	goto S
bS:
	if dq == 0 {
		goto bY
	}
	iD = Fn8851(m, b+92)
	a = m.M
	iE = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	iF = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	iG = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	iH = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	aF = iD - iE + iF*3600 + iG*60 + iH
bZ:
	if dp == 0 {
		goto b0
	}
	iM = Fn8851(m, b+112)
	a = m.M
	iN = int64(*(*int32)(unsafe.Add(a, uint32(o)+4)))
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	iQ = int64(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	aG = iM - iN + iO*3600 + iP*60 + iQ
b1:
	if aF == aG {
		goto b2
	}
	at = base.B2i32(aG < aF) - base.B2i32(aF < aG)
	goto m
bY:
	iI = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	iJ = Fn8851(m, b+92)
	a = m.M
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	iL = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	aF = iI*3600 + iJ + iK*60 + iL
	goto bZ
b0:
	iR = int64(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	iS = Fn8851(m, b+112)
	a = m.M
	iT = int64(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	iU = int64(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	aG = iR*3600 + iS + iT*60 + iU
	goto b1
b2:
	dr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dz = base.B2i32(uint32(ds) < uint32(dr)) - base.B2i32(uint32(dr) < uint32(ds))
	goto T
bX:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(o)+19)))
	as = base.B2i32(uint32(du) < uint32(dt)) - base.B2i32(uint32(dt) < uint32(du))
	goto S
bU:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = base.B2i32(uint32(dy) < uint32(dx)) - base.B2i32(uint32(dx) < uint32(dy))
	goto m
aY:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if dF != 0 {
		goto b3
	}
	B = Fn12723(m, 72)
	a = m.M
	if B == 0 {
		goto b4
	}
	if l3 == 0 {
		bN = 1
		goto V
	}
	av = Fn12723(m, l3)
	a = m.M
	if av == 0 {
		goto b5
	}
	if l3 == 0 {
		bN = av
		goto V
	}
	base.MemoryCopy(m, av, l2, l3)
	bN = av
V:
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(B)+28)) = 22
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19576136
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(B))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
b5:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10436(m, b+240, S, dE)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gn == 1 {
		dW = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = dW
		dX = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = dX
		dY = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = dZ
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = dZ
		jf = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jf
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = dY
		jg = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jg
		*(*int64)(unsafe.Add(a, uint32(b)+260)) = dX
		jh = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jh
		*(*int64)(unsafe.Add(a, uint32(b)+268)) = dW
		ji = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ji
		gp = *(*int32)(unsafe.Add(a, uint32(b)+272))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gp
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	if C != 0 {
		goto b6
	}
	dG = 0
b7:
	Fn10162(m, b+200, dF, gi, gh, gl, gk, gj, gm, dG)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if gq != 1 {
		goto b8
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = d3
	jj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = d2
	jk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = d1
	jl = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = d0
	jm = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jm
	gr = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gr
	if C == 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto a
	}
	Fn2144(m, C)
	a = m.M
	goto a
b6:
	dG = b + 120
	goto b7
b8:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if C == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto n
	}
	Fn2144(m, C)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gs
	goto a
}
func Fn10876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ea, b, bA, eb, ec, ed, bB, bC, aB, bD, ee, bE, ef, V, aC, aD int32
	var eg, z, bF, bG, eh, ei, ej, ek, J, aE, el, c, em, aF, en, eo int32
	var ep, eq, er, es, W, K, et, eu, bH, bI, ev, ew, ex, t, ey, X int32
	var Y, Z, bJ, bK, ez, bL, bM, aa, eA, bN, aG, bO, p, aH, aI, eB int32
	var bP, eC, bQ, eD, bR, bS, eE, L, N, O, P, aJ, bT, bU, bV, E int32
	var bW, eF, eG, ab, eH, eI, bX, bY, bZ, eJ, eK, b0, b1, b2, b3, b4 int32
	var eL, b5, aK, F, eM, b6, b7, i, b8, b9, aL, aM, ca, cb, aN, aO int32
	var cc, cd, ac, eN, ce, eO, cf, eP, aP, eQ, eR, eS, aQ, cg, ch, ci int32
	var ad, eT, j, f, cj, ck, aR, aS, cl, cm, aT, aU, cn, co, ae, eU int32
	var cp, eV, cq, eW, aV, eX, eY, eZ, aW, cr, cs, ct, af, e0, k, g int32
	var cu, cv, aX, aY, cw, cx, aZ, a0, cy, cz, ag, e1, cA, e2, cB, e3 int32
	var a1, e4, e5, e6, a2, cC, cD, cE, ah, e7, l, h, cF, cG, a3, a4 int32
	var cH, cI, a5, a6, cJ, cK, ai, e8, cL, e9, cM, fa, a7, fb, fc, fd int32
	var a8, cN, cO, cP, aj, cQ, fe, ff, fg, fh, fi, a9, ak, al, fj, G int32
	var ba, cR, cS, fk, cT, cU, bb, bc, fl, fm, fn, fo, fp, bd, fq, fr int32
	var fs, ft, u, cV, cW, fu, fv, fw, be, am, an, fx, H, bf, cX, cY int32
	var fy, cZ, c0, bg, bh, fz, fA, fB, fC, fD, bi, fE, fF, fG, fH, v int32
	var c1, c2, fI, c3, fJ, d, fK, fL, bj, bk, fM, bl, fN, fO, fP, fQ int32
	var c4, Q, fR, A, q, c5, c6, c7, fS, e, fT, fU, bm, bn, fV, bo int32
	var fW, fX, fY, fZ, c8, R, f0, B, r, c9, da, f1, f2, f3, f4, db int32
	var I, dc, f5, f6, f7, f8, bp, n, o, dd, de, bq, br, df, dg, bs int32
	var bt, dh, di, ao, f9, dj, ga, dk, gb, bu, gc, gd, ge, bv, dl, dm int32
	var dn, ap, gf, do, gg, gh, gi, w, gj, x, gk, S, gl, C, s, dp int32
	var dq, bw, dr, ds, T, dt, du, D, dv, dw, gm, gn, gp, gq, gr, gs int32
	var gt, gu, y, dx, gv, gw, dy, dz, gx, dA, dB int32
	var gy, gz, gA, gB, gC, gD, dC, gE, gF, gG, gH, gI, bx, dD, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, aq, gT, gU, gV, U, gW, gX, gY int64
	var gZ, g0, g1, dE, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var ar, he, hf, hg, hh, hi, hj, hk, hl, hm, as, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, at, hw, hx, hy, hz, hA, hB, hC, hD, hE, au, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, hN, av, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, aw, hX, hY, hZ, h0, h1, h2, h3, h4, h5, ax, h6, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ay, dF, dG, dH, dI, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, dJ, dK, dL, dM, dN, iq, ir, dO, dP, dQ, dR int64
	var dS, by, bz, dT, dU, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, iF, iG, az, iH, iI, iJ, iK, iL, iM, iN, iO, iP, aA, iQ int64
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, dV, dW, i0, i1, i2, i3, i4 int64
	var i5, dX, dY, dZ, d0, d1, d2, d3, d4, d5, i6, i7, i8, i9, d6, d7 int64
	var d8, d9, ja, jb, jc, jd int64
	_, _ = gf, gk
	ea = m.G0
	b = ea - 352
	m.G0 = b
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+101)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+102)))
	Fn10912(m, b+24, l2, l3, ec, ed)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bB == -1 {
		goto O
	}
	if bB != 0 {
		goto P
	}
	if bA&255 == 2 {
		goto Q
	}
	bC = bA
R:
	if bC&1 == 0 {
		goto S
	}
P:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gC
a:
	m.G0 = b + 352
	return
T:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T != 2 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dt
	goto a
b:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dr {
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ds
	if ds != 0 {
		goto a
	}
	Fn2144(m, bw)
	a = m.M
	goto a
p:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = g4
	eM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eM
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
	if b5 == 2 {
		goto V
	}
	i = b + 68
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b8&b9 != 0 {
		goto W
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if aL == aM {
		goto X
	}
	ac = base.B2i32(uint32(aM) < uint32(aL)) - base.B2i32(uint32(aL) < uint32(aM))
q:
	if ac != 0 {
		ci = ac
		goto r
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	ce = 60
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cf = 3600
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	aP = eN*ce + eO*cf + eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aQ = eQ*ce + eR*cf + eS
	if aP == aQ {
		goto Y
	}
	ad = base.B2i32(uint32(aQ) < uint32(aP)) - base.B2i32(uint32(aP) < uint32(aQ))
g:
	if 0 < base.I32_extend8_s(ad) {
		goto Z
	}
V:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eT == 2 {
		goto aa
	}
	j = b + 68
	f = l1 + 20
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if cj&ck != 0 {
		goto ab
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aR == aS {
		goto ac
	}
	ae = base.B2i32(uint32(aS) < uint32(aR)) - base.B2i32(uint32(aR) < uint32(aS))
s:
	if ae != 0 {
		ct = ae
		goto t
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	cp = 60
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	cq = 3600
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	aV = eU*cp + eV*cq + eW
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aW = eX*cp + eY*cq + eZ
	if aV == aW {
		goto ad
	}
	af = base.B2i32(uint32(aW) < uint32(aV)) - base.B2i32(uint32(aV) < uint32(aW))
h:
	if -1 < base.I32_extend8_s(af) {
		goto ae
	}
aa:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if e0 == 2 {
		goto af
	}
	k = b + 68
	g = l1 + 40
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if cu&cv != 0 {
		goto ag
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if aX == aY {
		goto ah
	}
	ag = base.B2i32(uint32(aY) < uint32(aX)) - base.B2i32(uint32(aX) < uint32(aY))
u:
	if ag != 0 {
		cE = ag
		goto v
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	cA = 60
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cB = 3600
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	a1 = e1*cA + e2*cB + e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	a2 = e4*cA + e5*cB + e6
	if a1 == a2 {
		goto ai
	}
	ah = base.B2i32(uint32(a2) < uint32(a1)) - base.B2i32(uint32(a1) < uint32(a2))
i:
	if base.I32_extend8_s(ah) < 0 {
		goto aj
	}
af:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if e7 == 2 {
		goto ak
	}
	l = b + 68
	h = l1 + 60
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if cF&cG != 0 {
		goto al
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if a3 == a4 {
		goto am
	}
	ai = base.B2i32(uint32(a4) < uint32(a3)) - base.B2i32(uint32(a3) < uint32(a4))
w:
	if ai != 0 {
		cP = ai
		goto x
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	cL = 60
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	cM = 3600
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	a7 = e8*cL + e9*cM + fa
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	a8 = fb*cL + fc*cM + fd
	if a7 == a8 {
		goto an
	}
	aj = base.B2i32(uint32(a8) < uint32(a7)) - base.B2i32(uint32(a7) < uint32(a8))
j:
	if base.I32_extend8_s(aj) < 1 {
		goto ao
	}
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if cQ == 2 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn10430(m, b+232, cQ, fe)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ff == 0 {
		goto ap
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = dI
	ig = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dH
	ih = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dG
	ii = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dF
	ij = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ij
	fg = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fg
	if F != 0 {
		goto b
	}
	goto a
y:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eL
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = g3
	b5 = b2
	aK = b3
	F = b4
	goto p
e:
	Fn9637(m, b+24)
	a = m.M
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(b))) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b1 == -1 {
		T = b0
		goto d
	}
	b2 = b1
	b3 = b0
	b4 = 0
	goto y
z:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g1
	eK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
A:
	aJ = b + 192 | 4
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if bU == 0 {
		goto aq
	}
	bV = bU
	E = bT
ar:
	Fn9357(m, E+16)
	a = m.M
	bW = E + 56
	eF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if eF == -1 {
		goto as
	}
	Fn9358(m, bW)
	a = m.M
as:
	eG = *(*int32)(unsafe.Add(a, uint32(E)))
	if eG != -1 {
		goto at
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+4)))
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[49]))
	if eH < eI {
		goto au
	}
	Fn8601(m, ab)
	a = m.M
f:
	bZ = bV + -1
	if bZ != 0 {
		bV = bZ
		E = E + 72
		goto ar
	}
aq:
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eJ == 0 {
		goto av
	}
	Fn12725(m, bT)
	a = m.M
av:
	goto z
aw:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((ei+-1)&255) {
		goto ax
	}
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ej)
ax:
	Fn10911(m, b+192, l2, l3, 2)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch ek + 1 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	Fn9637(m, b+192)
	a = m.M
	goto z
O:
	aB = b + 24 | 4
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch ee {
	default:
	case 1:
		goto aA
	case 2:
		bE = bD
		goto B
	}
C:
	ef = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ef
	gD = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gD
	dC = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dC
	V = base.I32_wrap_i64(dC)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aC == -1 {
		T = V
		goto d
	}
	aD = base.B2i32(V == 2)
	if aD == 0 {
		b2 = aC
		b3 = V
		b4 = aD
		goto y
	}
	Fn8848(m, b+232, b|4)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eg == 0 {
		b5 = aC
		aK = V
		F = aD
		goto p
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gH
	Fn10400(m, b+308, b+192)
	a = m.M
	z = Fn12723(m, 72)
	a = m.M
	if z == 0 {
		goto aw
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = -2147483574
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l3
	bG = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bG
	gI = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = gI
	eh = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = eh
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = bG
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
Q:
	bC = eb
	goto R
B:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bE)
	goto C
aA:
	if bD&255 != 0 {
		goto C
	}
	bE = 0
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	gW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gX
	Fn9637(m, b+24)
	a = m.M
	goto a
az:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aa == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bN = 0
	aG = bN
	bO = bN
aC:
	p = eA + aG*72
	aH = aG
aD:
	aI = p + 16
	eB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eB == -2147483583 {
		goto aE
	}
	bP = aH + 1
	if aa != bP {
		p = p + 72
		aH = bP
		goto aD
	}
	if bO&1 != 0 {
		goto D
	}
	goto A
ay:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	dD = bx & 65535
	J = b + 232
	aE = b + 112
	el = m.G0
	c = el - 80
	m.G0 = c
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if em != 1 {
		goto aF
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Fn8826(m, c+8)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eo == 1 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	if en == eq {
		goto aH
	}
	Fn8826(m, c+8)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if er == 1 {
		goto aI
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(es)))
	K = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < K {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = K + 1
	if K == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = K
	if K != 0 {
		goto l
	}
	Fn2144(m, W)
	a = m.M
l:
	Fn8852(m, J, b+116)
	a = m.M
E:
	m.G0 = c + 80
	t = base.I32_wrap_i64(int64(uint64(bx) >> 32))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(b)+232)))
	if ey != 1 {
		goto aJ
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gS
	X = 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(dD == 0) == 0 {
		goto aK
	}
	L = X
	N = Z
	O = Y
	P = t
	U = aq
	goto c
aI:
	gN = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gQ
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gM
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ew = 0
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(aE)+2))
	*(*int32)(unsafe.Add(a, uint32(J)+2)) = ex
	goto E
aH:
	et = 0
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(et)
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+15)))
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(eu)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+13)))
	bI = 8
	ev = bH<<(uint(bI)%32) | int32(uint32(bH)>>(uint(bI)%32))
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(ev)
	goto E
aJ:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+234))
	if dD == 0 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
	goto e
aK:
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(bJ <= 1073741823) {
		L = X
		N = Z
		O = Y
		P = t
		U = aq
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		L = X
		N = Z
		O = Y
		P = t
		U = aq
		goto c
	}
	Fn2144(m, t)
	a = m.M
	L = X
	N = Z
	O = Y
	P = t
	U = aq
	goto c
aL:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+200))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	L = 0
	N = aI
	O = aa
	P = eE
	U = gV
	goto c
D:
	goto aL
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bQ
	gT = *(*int64)(unsafe.Add(a, uint32(p)+20))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gT
	Fn9357(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -2147483573
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bQ
	gU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = gU
	eD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = eD
	bR = 1
	bS = aH + bR
	if bS != aa {
		aG = bS
		bO = bR
		goto aC
	}
	goto D
at:
	Fn9645(m, E)
	a = m.M
	goto f
au:
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY
	if bY != 0 {
		goto f
	}
	Fn2144(m, ab)
	a = m.M
	goto f
m:
	if F == 0 {
		goto a
	}
	goto b
F:
	S = b + 136
	gl = m.G0
	C = gl - 48
	m.G0 = C
	s = Fn12722(m, 72)
	a = m.M
	if s == 0 {
		goto aM
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dp + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l3
	dq = -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	i5 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = i5
	dX = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = d1
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = d1
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = d0
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = dY
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = dq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = C + 48
	goto m
G:
	gk = 0
	i0 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i0
	i1 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i2
	i3 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i4
	goto F
aO:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	gj = m.G0
	x = gj - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(x))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 351
	dW = 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dW)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dW)%64) | base.I64_extend_i32_u(x)
	Fn8594(m, 16780435, x+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	gi = m.G0
	w = gi - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(w))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 351
	dV = 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dV)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dV)%64) | base.I64_extend_i32_u(w)
	Fn8594(m, 16780435, w+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if do == -1 {
		T = aK
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	Fn10435(m, b+232, do, gg, b7, b6, l3)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gh == -1 {
		T = aK
		goto d
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iZ
	if F != 0 {
		goto b
	}
	goto a
ap:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn10431(m, b+112, f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f2 != 2 {
		goto aQ
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	f4 = m.G0
	db = 16
	I = f4 - db
	m.G0 = I
	dc = f3 & 255
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(I))) = f6
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(I)
	Fn9351(m, b+272, 16779659, I+8)
	a = m.M
	m.G0 = I + db
	by = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = bz
	dT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = by
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bz
	is = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dT
	it = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dU
	iu = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = by
	iv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iv
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f7
	goto m
ao:
	c7 = b + 244
	fS = m.G0
	e = fS - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+76)
	fT = Fn8682(m, e+4, 19618064, 16780778, e+16)
	a = m.M
	if fT != 0 {
		goto aR
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fU != bm {
		bo = bm
		goto aS
	}
	bn = 1
	Fn8631(m, e+4, bm, bn, bn, bn)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = fV
aS:
	fW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fX = 84
	*(*uint8)(unsafe.Add(a, uint32(fW+bo))) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo + 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(h)
	fY = Fn8682(m, e+4, 19618064, 16780778, e+16)
	a = m.M
	if fY == 0 {
		goto aT
	}
aR:
	Fn8600(m, 20089860, 55, e+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c3 = b + 244
	fJ = m.G0
	d = fJ - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+56)
	fK = Fn8682(m, d+4, 19618064, 16780778, d+16)
	a = m.M
	if fK != 0 {
		goto aU
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fL != bj {
		bl = bj
		goto aV
	}
	bk = 1
	Fn8631(m, d+4, bj, bk, bk, bk)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = fM
aV:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fO = 84
	*(*uint8)(unsafe.Add(a, uint32(fN+bl))) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl + 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(g)
	fP = Fn8682(m, d+4, 19618064, 16780778, d+16)
	a = m.M
	if fP == 0 {
		goto aW
	}
aU:
	Fn8600(m, 20089860, 55, d+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+36)
	fv = Fn8682(m, b+232, 19618064, 16780778, b+192)
	a = m.M
	if fv != 0 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+232))
	be = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fw != be {
		bi = be
		goto J
	}
	am = b + 232
	an = 1
	fx = m.G0
	H = fx - 16
	m.G0 = H
	bf = an + be
	if uint32(an) <= uint32(bf) {
		goto aX
	}
	cX = 0
	Fn8633(m, cX, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1+16)
	fh = Fn8682(m, b+232, 19618064, 16780778, b+192)
	a = m.M
	if fh != 0 {
		goto I
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fi != a9 {
		bd = a9
		goto K
	}
	ak = b + 232
	al = 1
	fj = m.G0
	G = fj - 16
	m.G0 = G
	ba = al + a9
	if uint32(al) <= uint32(ba) {
		goto aY
	}
	cR = 0
	Fn8633(m, cR, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = ci
	goto g
X:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aN == aO {
		goto aZ
	}
	ac = base.B2i32(uint32(aO) < uint32(aN)) - base.B2i32(uint32(aN) < uint32(aO))
	goto q
W:
	if b9 == 0 {
		goto a0
	}
	g5 = Fn8851(m, b+84)
	a = m.M
	g6 = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	g8 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ar = g5 - g6 + g7*3600 + g8*60 + g9
a1:
	if b8 == 0 {
		goto a2
	}
	he = Fn8851(m, l1+16)
	a = m.M
	hf = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	as = he - hf + hg*3600 + hh*60 + hi
a3:
	if ar == as {
		goto a4
	}
	ad = base.B2i32(as < ar) - base.B2i32(ar < as)
	goto g
a0:
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	hb = Fn8851(m, b+84)
	a = m.M
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	ar = ha*3600 + hb + hc*60 + hd
	goto a1
a2:
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hk = Fn8851(m, l1+16)
	a = m.M
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	as = hj*3600 + hk + hl*60 + hm
	goto a3
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = base.B2i32(uint32(cb) < uint32(ca)) - base.B2i32(uint32(ca) < uint32(cb))
	goto r
aZ:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	ac = base.B2i32(uint32(cd) < uint32(cc)) - base.B2i32(uint32(cc) < uint32(cd))
	goto q
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = base.B2i32(uint32(ch) < uint32(cg)) - base.B2i32(uint32(cg) < uint32(ch))
	goto g
t:
	af = ct
	goto h
ac:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aT == aU {
		goto a5
	}
	ae = base.B2i32(uint32(aU) < uint32(aT)) - base.B2i32(uint32(aT) < uint32(aU))
	goto s
ab:
	if ck == 0 {
		goto a6
	}
	hn = Fn8851(m, b+84)
	a = m.M
	ho = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	at = hn - ho + hp*3600 + hq*60 + hr
a7:
	if cj == 0 {
		goto a8
	}
	hw = Fn8851(m, l1+36)
	a = m.M
	hx = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	au = hw - hx + hy*3600 + hz*60 + hA
a9:
	if at == au {
		goto ba
	}
	af = base.B2i32(au < at) - base.B2i32(at < au)
	goto h
a6:
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	ht = Fn8851(m, b+84)
	a = m.M
	hu = int64(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	at = hs*3600 + ht + hu*60 + hv
	goto a7
a8:
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hC = Fn8851(m, l1+36)
	a = m.M
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	au = hB*3600 + hC + hD*60 + hE
	goto a9
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ct = base.B2i32(uint32(cm) < uint32(cl)) - base.B2i32(uint32(cl) < uint32(cm))
	goto t
a5:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	ae = base.B2i32(uint32(co) < uint32(cn)) - base.B2i32(uint32(cn) < uint32(co))
	goto s
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = base.B2i32(uint32(cs) < uint32(cr)) - base.B2i32(uint32(cr) < uint32(cs))
	goto h
v:
	ah = cE
	goto i
ah:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if aZ == a0 {
		goto bb
	}
	ag = base.B2i32(uint32(a0) < uint32(aZ)) - base.B2i32(uint32(aZ) < uint32(a0))
	goto u
ag:
	if cv == 0 {
		goto bc
	}
	hF = Fn8851(m, b+84)
	a = m.M
	hG = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	hH = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	av = hF - hG + hH*3600 + hI*60 + hJ
bd:
	if cu == 0 {
		goto be
	}
	hO = Fn8851(m, l1+56)
	a = m.M
	hP = int64(*(*int32)(unsafe.Add(a, uint32(g)+4)))
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aw = hO - hP + hQ*3600 + hR*60 + hS
bf:
	if av == aw {
		goto bg
	}
	ah = base.B2i32(aw < av) - base.B2i32(av < aw)
	goto i
bc:
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	hL = Fn8851(m, b+84)
	a = m.M
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	av = hK*3600 + hL + hM*60 + hN
	goto bd
be:
	hT = int64(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	hU = Fn8851(m, l1+56)
	a = m.M
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	aw = hT*3600 + hU + hV*60 + hW
	goto bf
bg:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cE = base.B2i32(uint32(cx) < uint32(cw)) - base.B2i32(uint32(cw) < uint32(cx))
	goto v
bb:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	ag = base.B2i32(uint32(cz) < uint32(cy)) - base.B2i32(uint32(cy) < uint32(cz))
	goto u
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = base.B2i32(uint32(cD) < uint32(cC)) - base.B2i32(uint32(cC) < uint32(cD))
	goto i
x:
	aj = cP
	goto j
am:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if a5 == a6 {
		goto bh
	}
	ai = base.B2i32(uint32(a6) < uint32(a5)) - base.B2i32(uint32(a5) < uint32(a6))
	goto w
al:
	if cG == 0 {
		goto bi
	}
	hX = Fn8851(m, b+84)
	a = m.M
	hY = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	ax = hX - hY + hZ*3600 + h0*60 + h1
bj:
	if cF == 0 {
		goto bk
	}
	h6 = Fn8851(m, l1+76)
	a = m.M
	h7 = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ay = h6 - h7 + h8*3600 + h9*60 + ia
bl:
	if ax == ay {
		goto bm
	}
	aj = base.B2i32(ay < ax) - base.B2i32(ax < ay)
	goto j
bi:
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	h3 = Fn8851(m, b+84)
	a = m.M
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+13)))
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	ax = h2*3600 + h3 + h4*60 + h5
	goto bj
bk:
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	ic = Fn8851(m, l1+76)
	a = m.M
	id = int64(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	ay = ib*3600 + ic + id*60 + ie
	goto bl
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cP = base.B2i32(uint32(cI) < uint32(cH)) - base.B2i32(uint32(cH) < uint32(cI))
	goto x
bh:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	ai = base.B2i32(uint32(cK) < uint32(cJ)) - base.B2i32(uint32(cJ) < uint32(cK))
	goto w
an:
	cN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = base.B2i32(uint32(cO) < uint32(cN)) - base.B2i32(uint32(cN) < uint32(cO))
	goto j
K:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fr = 84
	*(*uint8)(unsafe.Add(a, uint32(fq+bd))) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bd + 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(l1)
	fs = Fn8682(m, b+232, 19618064, 16780778, b+192)
	a = m.M
	if fs != 0 {
		goto I
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ft
	ik = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ik
	u = Fn12723(m, 72)
	a = m.M
	if u == 0 {
		goto aP
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = cV + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l3
	cW = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	il = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = il
	fu = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = fu
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = cW
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto m
bo:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bd = fp
	goto K
aY:
	cS = *(*int32)(unsafe.Add(a, uint32(ak)))
	fk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cT = 8
	cU = cS << 1
	if uint32(ba) < uint32(cU) {
		goto bp
	}
	bb = ba
bq:
	if uint32(bb) < uint32(cT) {
		goto br
	}
	bc = bb
bs:
	Fn8635(m, G+4, cS, fk, bc, al, al)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if fl != 1 {
		goto bt
	}
	fm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8633(m, fm, fn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	bb = cU
	goto bq
br:
	bc = cT
	goto bs
bt:
	fo = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bc
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = fo
	m.G0 = G + 16
	goto bo
J:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fF = 84
	*(*uint8)(unsafe.Add(a, uint32(fE+bi))) = uint8(fF)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi + 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(f)
	fG = Fn8682(m, b+232, 19618064, 16780778, b+192)
	a = m.M
	if fG != 0 {
		goto H
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fH
	im = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = im
	v = Fn12723(m, 72)
	a = m.M
	if v == 0 {
		goto aO
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < c1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c1 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l3
	c2 = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	in = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = in
	fI = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = fI
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = c2
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if F != 0 {
		goto b
	}
	goto a
bv:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bi = fD
	goto J
aX:
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	fy = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cZ = 8
	c0 = cY << 1
	if uint32(bf) < uint32(c0) {
		goto bw
	}
	bg = bf
bx:
	if uint32(bg) < uint32(cZ) {
		goto by
	}
	bh = bg
bz:
	Fn8635(m, H+4, cY, fy, bh, an, an)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fz != 1 {
		goto bA
	}
	fA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, fA, fB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bg = c0
	goto bx
by:
	bh = cZ
	goto bz
bA:
	fC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = bh
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = fC
	m.G0 = H + 16
	goto bv
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483645
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483628
	Q = b + 232
	fR = m.G0
	A = fR - 48
	m.G0 = A
	q = Fn12722(m, 72)
	a = m.M
	if q == c4 {
		goto bC
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < c5 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c5 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	c6 = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	ip = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ip
	dJ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = dN
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = dN
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = dM
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dL
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = dK
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = c6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = A + 48
	if F != 0 {
		goto b
	}
	goto a
aW:
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = fQ
	io = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c3))) = io
	m.G0 = d + 32
	goto bB
bC:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483645
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483629
	R = b + 232
	f0 = m.G0
	B = f0 - 48
	m.G0 = B
	r = Fn12722(m, 72)
	a = m.M
	if r == c8 {
		goto bF
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < c9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c9 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l3
	da = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	ir = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ir
	dO = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = dS
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = dS
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = dR
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dQ
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dP
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = da
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = B + 48
	if F != 0 {
		goto b
	}
	goto a
aT:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = fZ
	iq = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c7))) = iq
	m.G0 = e + 32
	goto bE
bF:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ix
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f8
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	n = b + 68
	o = b + 88
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	de = *(*int32)(unsafe.Add(a, uint32(n)))
	if dd&de != 0 {
		goto bH
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if bq == br {
		goto bI
	}
	ao = base.B2i32(uint32(br) < uint32(bq)) - base.B2i32(uint32(bq) < uint32(br))
L:
	if ao != 0 {
		dn = ao
		goto M
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	dj = 60
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	dk = 3600
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	bu = f9*dj + ga*dk + gb
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	bv = gc*dj + gd*dk + ge
	if bu == bv {
		goto bJ
	}
	ap = base.B2i32(uint32(bv) < uint32(bu)) - base.B2i32(uint32(bu) < uint32(bv))
n:
	switch ap & 255 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
	if bp&1 != 0 {
		goto G
	}
	goto k
N:
	gf = 0
	iQ = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iR
	iS = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iT
	iU = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iU
	goto F
bL:
	if bp&1 != 0 {
		goto k
	}
	goto N
bK:
	if bp&1 == 0 {
		goto N
	}
	goto G
M:
	ap = dn
	goto n
bI:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if bs == bt {
		goto bM
	}
	ao = base.B2i32(uint32(bt) < uint32(bs)) - base.B2i32(uint32(bs) < uint32(bt))
	goto L
bH:
	if de == 0 {
		goto bN
	}
	iy = Fn8851(m, b+84)
	a = m.M
	iz = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	iA = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	iB = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	iC = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	az = iy - iz + iA*3600 + iB*60 + iC
bO:
	if dd == 0 {
		goto bP
	}
	iH = Fn8851(m, b+104)
	a = m.M
	iI = int64(*(*int32)(unsafe.Add(a, uint32(o)+4)))
	iJ = int64(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	iL = int64(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	aA = iH - iI + iJ*3600 + iK*60 + iL
bQ:
	if az == aA {
		goto bR
	}
	ap = base.B2i32(aA < az) - base.B2i32(az < aA)
	goto n
bN:
	iD = int64(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	iE = Fn8851(m, b+84)
	a = m.M
	iF = int64(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	iG = int64(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	az = iD*3600 + iE + iF*60 + iG
	goto bO
bP:
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	iN = Fn8851(m, b+104)
	a = m.M
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	aA = iM*3600 + iN + iO*60 + iP
	goto bQ
bR:
	df = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dn = base.B2i32(uint32(dg) < uint32(df)) - base.B2i32(uint32(df) < uint32(dg))
	goto M
bM:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(o)+19)))
	ao = base.B2i32(uint32(di) < uint32(dh)) - base.B2i32(uint32(dh) < uint32(di))
	goto L
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = base.B2i32(uint32(dm) < uint32(dl)) - base.B2i32(uint32(dl) < uint32(dm))
	goto n
aM:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if du != 0 {
		goto bS
	}
	D = Fn12723(m, 72)
	a = m.M
	if D == 0 {
		goto T
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dv {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dv + 1
bT:
	dw = -1
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = dw
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = 22
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19576136
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
bS:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10436(m, b+232, T, dt)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gt == 1 {
		d2 = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = d4
		d5 = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = d5
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = d5
		i6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = i6
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = d4
		i7 = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = i7
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = d3
		i8 = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = i8
		*(*int64)(unsafe.Add(a, uint32(b)+260)) = d2
		i9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = i9
		gu = *(*int32)(unsafe.Add(a, uint32(b)+264))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gu
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	if y != 0 {
		goto bU
	}
	dx = 0
bV:
	Fn10162(m, b+192, du, gn, gm, gr, gq, gp, gs, dx)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gv != 1 {
		goto bW
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = d9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = d8
	jb = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = d7
	jc = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = d6
	jd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jd
	gw = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gw
	if y == 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dz
	if dz != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto a
bU:
	dx = b + 112
	goto bV
bW:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if y == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dB
	if dB != 0 {
		goto o
	}
	Fn2144(m, y)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gx
	goto a
}
func Fn11023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bi, h, o, aj, ak, al, am, an, k, ao, ap, aq, p, b, q, ar int32
	var as, at, g, c, r, au, bj, av, aw, G, ax, H, ay, az, aA, I int32
	var aB, J, aC, aD, e, s, aE, K, l, t, L, bk, bl, aF, aG, bm int32
	var aH, bn, N, O, P, u, aI, aJ, bo, aK, bp, i, aL, aM, aN, Q int32
	var aO, aP, v, aQ, R, S, aR, n, T, w, bq, U, aS, d, f, x int32
	var j, aT, aU, V, br, aV, W, X, aW, y, Y, Z, aa, z, A, bs int32
	var aX, ab, B, aY, aZ, a0, ac, a1, a2, C, a3, D, a4, a5, ad, ae int32
	var af, E, ag, a6, a7, ah, a8, a9, ba, ai, F, bb, bc int32
	var bd, be, bf, bg, bh int64
	_ = br
	bi = m.G0
	h = bi - 336
	m.G0 = h
	bd = 4611686018427387904
	be = base.I64_extend_i32_u(l1)
	bf = base.I64_div_u_s(bd, be)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	aj = base.I32_clz(l1|o) ^ 31
	ak = aj - int32(uint32(aj)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(ak)%32))+int64(int32(uint32(l1)>>(uint(ak)%32))))) >> (uint(o) % 32))
k:
	bg = bf + base.I64_extend_i32_u(base.B2i32(bf*be != bd))
	ao = l0 + -4
	ap = l0 + 8
	aq = 0
	p = 1
	b = aq
	q = aq
l:
	ar = 0
	as = base.B2i32(uint32(b) < uint32(l1))
	if as == ar {
		R = ar
		S = 1
		goto m
	}
	at = b << 2
	g = l0 + at
	c = l1 - b
	if uint32(c) < uint32(k) {
		goto c
	}
	if 2 <= uint32(c) {
		goto n
	}
	i = c
a:
	aL = 1
	v = i<<(uint(aL)%32) | aL
d:
	aQ = 1
	bh = base.I64_extend_i32_u(b)
	R = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(v)>>(uint(aQ)%32))+b)+bh)*bg ^ (base.I64_extend_i32_u(b-int32(uint32(p)>>(uint(aQ)%32)))+bh)*bg))
	S = v
m:
	if uint32(q) < 2 {
		a9 = p
		ba = q
		goto e
	}
	aR = b << 2
	n = p
	T = q
o:
	w = T + -1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+w))))
	if uint32(bq) < uint32(R) {
		a9 = n
		ba = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(h+4+w<<2)))
	aS = 1
	d = int32(uint32(U) >> (uint(aS) % 32))
	f = int32(uint32(n) >> (uint(aS) % 32))
	x = d + f
	if uint32(l3) < uint32(x) {
		goto p
	}
	if (U|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (b-x)<<2
	if U&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aU = 1
	Fn11024(m, j+d<<2, f, l2, l3, base.I32_clz(f|aU)<<(uint(aU)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(f) {
		goto u
	}
	V = f
v:
	if uint32(l3) < uint32(V) {
		goto b
	}
	br = base.B2i32(uint32(f) < uint32(d))
	aV = 2
	W = j + d<<(uint(aV)%32)
	X = V << (uint(aV) % 32)
	if X == 0 {
		goto w
	}
	if uint32(f) < uint32(d) {
		goto x
	}
	aW = j
y:
	base.MemoryCopy(m, l2, aW, X)
w:
	y = l2 + X
	if uint32(f) < uint32(d) {
		goto z
	}
	Y = W
	Z = j
	aa = l2
A:
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = *(*int32)(unsafe.Add(a, uint32(aa)))
	bs = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto B
	}
	aX = A
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	ab = Z + 4
	B = aa + base.B2i32(uint32(A) <= uint32(z))<<2
	if B == y {
		af = ab
		E = B
		ag = y
		goto f
	}
	aY = Y + bs<<2
	if aY != l0+aR {
		Y = aY
		Z = ab
		aa = B
		goto A
	}
	af = ab
	E = B
	ag = y
f:
	a6 = ag - E
	if a6 == 0 {
		goto b
	}
	base.MemoryCopy(m, af, E, a6)
b:
	a7 = 1
	ah = x<<(uint(a7)%32) | a7
D:
	a8 = 1
	if uint32(a8) < uint32(w) {
		n = ah
		T = w
		goto o
	}
	ai = ah
	F = a8
E:
	*(*uint8)(unsafe.Add(a, uint32(h+270+F))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(h+4+F<<2))) = ai
	if as == 0 {
		goto g
	}
	bb = 1
	p = S
	b = int32(uint32(S)>>(uint(bb)%32)) + b
	q = F + bb
	goto l
j:
	al = l1 - int32(uint32(l1)>>1)
	am = 64
	if uint32(al) < uint32(am) {
		goto F
	}
	an = am
G:
	k = an
	goto k
F:
	an = al
	goto G
g:
	if ai&1 != 0 {
		goto H
	}
	bc = 1
	Fn11024(m, l0, l1, l2, l3, base.I32_clz(l1|bc)<<(uint(bc)%32)^62, 0)
	a = m.M
H:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(c) {
		goto J
	}
	aM = c
K:
	v = aM << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = base.B2i32(uint32(r) < uint32(au))
	if uint32(r) < uint32(au) {
		goto L
	}
	av = 2
	if c == av {
		i = av
		goto a
	}
	aw = 2
	G = aw
	ax = r
	H = ap + b<<(uint(aw)%32)
M:
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(ay) < uint32(ax) {
		e = G
		goto h
	}
	az = G + 1
	if c != az {
		G = az
		ax = ay
		H = H + 4
		goto M
	}
N:
	e = c
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bj == 0 {
		i = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		i = e
		goto a
	}
	aE = e << 2
	K = g + aE
	if s == 1 {
		O = K
		P = e
		u = 0
		goto i
	}
	l = g
	t = ao + (aE + at)
	L = 0
O:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	aF = 2
	aG = K + (L^1073741822)<<(uint(aF)%32)
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = l + 4
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bn
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm
	N = L + aF
	if s&2147483646 != N {
		l = l + 8
		t = t + -8
		L = N
		goto O
	}
	if s&1 == 0 {
		i = e
		goto a
	}
	O = K
	P = e
	u = N
i:
	aI = 2
	aJ = g + u<<(uint(aI)%32)
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = O + (u^-1)<<(uint(aI)%32)
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp
	*(*int32)(unsafe.Add(a, uint32(aK))) = bo
	i = P
	goto a
P:
	O = g + 8
	P = 2
	u = 0
	goto i
L:
	if c == 2 {
		goto P
	}
	aA = 2
	I = aA
	aB = r
	J = ap + b<<(uint(aA)%32)
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(aB) <= uint32(aC) {
		e = I
		goto h
	}
	aD = I + 1
	if c != aD {
		I = aD
		aB = aC
		J = J + 4
		goto Q
	}
	goto N
I:
	aN = 32
	if uint32(c) < uint32(aN) {
		goto R
	}
	Q = aN
S:
	aO = 0
	Fn11024(m, g, Q, l2, l3, aO, aO)
	a = m.M
	aP = 1
	v = Q<<(uint(aP)%32) | aP
	goto d
J:
	aM = k
	goto K
R:
	Q = c
	goto S
e:
	ai = a9
	F = ba
	goto E
r:
	aT = 1
	Fn11024(m, j, d, l2, l3, base.I32_clz(d|aT)<<(uint(aT)%32)^62, 0)
	a = m.M
	goto s
q:
	ah = x << 1
	goto D
u:
	V = d
	goto v
x:
	aW = W
	goto y
z:
	aZ = W
	a0 = y
	ac = ao + aR
T:
	a1 = -4
	a2 = a0 + a1
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = aZ + a1
	D = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(D) < uint32(C) {
		goto U
	}
	a4 = D
V:
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4
	a5 = 2
	ad = a2 + base.B2i32(uint32(C) < uint32(D))<<(uint(a5)%32)
	ae = a3 + base.B2i32(uint32(D) <= uint32(C))<<(uint(a5)%32)
	if ae == j {
		goto W
	}
	if ad != l2 {
		aZ = ae
		a0 = ad
		ac = ac + -4
		goto T
	}
W:
	af = ae
	E = l2
	ag = ad
	goto f
B:
	aX = z
	goto C
U:
	a4 = C
	goto V
	goto g
}
func Fn11024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dK, Q, R, d, b, S, as, T, q, r, x, at, au, dL, dM, dN int32
	var av, aw, ax, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, y int32
	var ay, f, bP, dO, az, U, aA, V, aB, z, bQ, bR, bS, aC, s, A int32
	var aD, dP, bT, aE, dQ, bU, bV, aF, dR, bW, bX, aG, aH, dS, bY, bZ int32
	var b0, aI, aJ, W, aK, b1, aL, aM, b2, aN, aO, dT, b3, b4, aP, g int32
	var aQ, b5, b6, dU, B, aR, b7, t, C, aS, dV, b8, aT, dW, dX, dY int32
	var aU, b9, ca, aV, aW, cb, dZ, cc, aX, X, Y, aY, aZ, D, cd, ce int32
	var cf, j, u, E, a0, a1, d0, cg, a2, d1, ch, ci, a3, d2, cj, ck int32
	var a4, a5, d3, cl, cm, cn, a6, Z, a7, a8, co, cp, a9, cq, ba, bb int32
	var bc, d4, cr, cs, bd, be, ct, h, d5, aa, F, cu, bf, v, G, bg int32
	var d6, cv, bh, d7, d8, d9, bi, cw, cx, bj, bk, cy, ea, cz, ab, eb int32
	var c, ec, k, ed, e, i, l, bl, bm, ee, cA, cB, H, cC, cD, bn int32
	var I, cE, cF, bo, J, cG, K, ef, cH, cI, eg, cJ, ac, cK, cL, ad int32
	var cM, cN, cO, ae, n, bp, bq, eh, cP, cQ, L, cR, cS, br, N, cT int32
	var cU, bs, O, cV, P, ei, cW, cX, ej, cY, af, cZ, c0, ag, c1, c2 int32
	var ek, c3, el, c4, c5, c6, o, c7, bt, bu, c8, c9, ah, da, ai, db int32
	var dc, dd, de, df, dg, dh, w, bv, bw, di, dj, aj, dk, ak, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, bx, by, bz, bA, bB, bC, al, am, em int32
	var du, an, ao, dv, dw, dx, dy, dz, dA, dB, dC, p, ap, dD, aq, en int32
	var dE, eo, dF, dG, dH int32
	var ar, dI, dJ int64
	_, _, _, _, _, _ = ee, ef, eg, eh, ei, ej
	dK = m.G0
	Q = dK - 16
	m.G0 = Q
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ee = base.B2i32(uint32(bl) < uint32(bm))
	if uint32(bl) < uint32(bm) {
		goto k
	}
	cA = 12
l:
	cB = e + cA
	H = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = e + base.B2i32(uint32(cD) <= uint32(cC))<<2
	I = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(I) < uint32(H) {
		goto m
	}
	cE = I
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cE
	if uint32(bl) < uint32(bm) {
		goto o
	}
	cF = 8
p:
	bo = e + cF
	J = *(*int32)(unsafe.Add(a, uint32(bo)))
	cG = e + base.B2i32(uint32(cC) < uint32(cD))<<2
	K = *(*int32)(unsafe.Add(a, uint32(cG)))
	ef = base.B2i32(uint32(J) < uint32(K))
	if uint32(J) < uint32(K) {
		goto q
	}
	cH = K
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cH
	if uint32(J) < uint32(K) {
		goto s
	}
	cI = bo
t:
	eg = base.B2i32(uint32(H) < uint32(I))
	if uint32(H) < uint32(I) {
		goto u
	}
	cJ = cI
v:
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if uint32(H) < uint32(I) {
		goto w
	}
	cK = bn
x:
	if uint32(J) < uint32(K) {
		goto y
	}
	cL = cK
z:
	ad = *(*int32)(unsafe.Add(a, uint32(cL)))
	if uint32(ad) < uint32(ac) {
		goto A
	}
	cM = ad
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cM
	if uint32(ac) < uint32(ad) {
		goto C
	}
	cN = ad
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cN
	cO = l << 2
	ae = l2 + cO
	n = e + cO
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eh = base.B2i32(uint32(bp) < uint32(bq))
	if uint32(bp) < uint32(bq) {
		goto E
	}
	cP = 12
F:
	cQ = n + cP
	L = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	br = n + base.B2i32(uint32(cS) <= uint32(cR))<<2
	N = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(N) < uint32(L) {
		goto G
	}
	cT = N
H:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cT
	if uint32(bp) < uint32(bq) {
		goto I
	}
	cU = 8
J:
	bs = n + cU
	O = *(*int32)(unsafe.Add(a, uint32(bs)))
	cV = n + base.B2i32(uint32(cR) < uint32(cS))<<2
	P = *(*int32)(unsafe.Add(a, uint32(cV)))
	ei = base.B2i32(uint32(O) < uint32(P))
	if uint32(O) < uint32(P) {
		goto K
	}
	cW = P
L:
	*(*int32)(unsafe.Add(a, uint32(ae))) = cW
	if uint32(O) < uint32(P) {
		goto M
	}
	cX = bs
N:
	ej = base.B2i32(uint32(L) < uint32(N))
	if uint32(L) < uint32(N) {
		goto O
	}
	cY = cX
P:
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	if uint32(L) < uint32(N) {
		goto Q
	}
	cZ = br
R:
	if uint32(O) < uint32(P) {
		goto S
	}
	c0 = cZ
T:
	ag = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(af) < uint32(ag) {
		goto U
	}
	c1 = ag
V:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c1
	if uint32(ag) < uint32(af) {
		goto W
	}
	c2 = ag
X:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = c2
	o = 4
c:
	c7 = i - l
	if uint32(l) <= uint32(o) {
		goto Y
	}
	bt = o
	bu = o << 2
Z:
	c8 = bt << 2
	c9 = l2 + c8
	ah = *(*int32)(unsafe.Add(a, uint32(e+c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ah
	da = *(*int32)(unsafe.Add(a, uint32(c9+-4)))
	if uint32(da) <= uint32(ah) {
		goto aa
	}
	ai = bu
	db = da
ab:
	dc = l2 + ai
	*(*int32)(unsafe.Add(a, uint32(dc))) = db
	if ai != 4 {
		goto ac
	}
	df = l2
ad:
	*(*int32)(unsafe.Add(a, uint32(df))) = ah
aa:
	dg = bt + 1
	if dg != l {
		bt = dg
		bu = bu + 4
		goto Z
	}
Y:
	dh = l << 2
	w = l2 + dh
	if uint32(c7) <= uint32(o) {
		goto ae
	}
	bv = o << 2
	bw = o
af:
	di = bw << 2
	dj = w + di
	aj = *(*int32)(unsafe.Add(a, uint32(e+dh+di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aj
	dk = *(*int32)(unsafe.Add(a, uint32(dj+-4)))
	if uint32(dk) <= uint32(aj) {
		goto ag
	}
	ak = bv
	dl = dk
ah:
	dm = w + ak
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl
	if ak != 4 {
		goto ai
	}
	dp = w
aj:
	*(*int32)(unsafe.Add(a, uint32(dp))) = aj
ag:
	dq = bw + 1
	if dq != c7 {
		bv = bv + 4
		bw = dq
		goto af
	}
ae:
	dr = -4
	ds = i<<2 + dr
	dt = l
	bx = l2
	by = e
	bz = w + dr
	bA = w
	bB = l2 + ds
	bC = e + ds
ak:
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = *(*int32)(unsafe.Add(a, uint32(bx)))
	em = base.B2i32(uint32(al) < uint32(am))
	if uint32(al) < uint32(am) {
		goto al
	}
	du = am
am:
	*(*int32)(unsafe.Add(a, uint32(by))) = du
	an = *(*int32)(unsafe.Add(a, uint32(bB)))
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(ao) < uint32(an) {
		goto an
	}
	dv = ao
ao:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dv
	dw = -4
	dx = by + 4
	if uint32(an) < uint32(ao) {
		goto ap
	}
	dy = 0
aq:
	dz = bz + dy
	if uint32(ao) <= uint32(an) {
		goto ar
	}
	dA = 0
as:
	dB = bB + dA
	dC = 2
	p = bx + base.B2i32(uint32(am) <= uint32(al))<<(uint(dC)%32)
	ap = bA + em<<(uint(dC)%32)
	dD = dt + -1
	if dD != 0 {
		dt = dD
		bx = p
		by = dx
		bz = dz
		bA = ap
		bB = dB
		bC = bC + dw
		goto ak
	}
	aq = dz + 4
	if i&1 == 0 {
		dG = p
		dH = ap
		goto at
	}
	en = base.B2i32(uint32(p) < uint32(aq))
	if uint32(p) < uint32(aq) {
		goto au
	}
	dE = ap
av:
	eo = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = eo
	dF = 2
	dG = p + en<<(uint(dF)%32)
	dH = ap + base.B2i32(uint32(aq) <= uint32(p))<<(uint(dF)%32)
at:
	if dG != aq {
		goto aw
	}
	if dH == dB+4 {
		goto a
	}
aw:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = Q + 16
	return
h:
	R = l2 + -4
	d = l0
	b = l1
	S = l4
	as = l5
d:
	if S != 0 {
		goto ax
	}
	Fn11023(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ec = m.G0
	k = ec - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19778828
	ed = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ed)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19778748
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ab = 19778764
	eb = m.G0
	c = eb - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	ar = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(h) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	T = int32(uint32(b) >> 3)
	q = d + T*28
	r = d + T<<4
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(T) < 8 {
		av = d
		aw = r
		ax = q
		goto aE
	}
	x = int32(uint32(T) >> 3)
	at = x << 4
	au = x * 28
	dL = Fn11025(m, d, d+at, d+au, x)
	a = m.M
	dM = Fn11025(m, r, r+at, r+au, x)
	a = m.M
	dN = Fn11025(m, q, q+at, q+au, x)
	a = m.M
	av = dL
	aw = dM
	ax = dN
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = base.B2i32(uint32(bD) < uint32(bE))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bF^base.B2i32(uint32(bE) < uint32(bG)) != 0 {
		goto aF
	}
	bH = aw
aG:
	if bF^base.B2i32(uint32(bD) < uint32(bG)) != 0 {
		goto aH
	}
	bI = bH
aI:
	y = bI
aJ:
	ay = S + -1
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = f
	bP = int32(uint32(y-d) >> 2)
	if as == 0 {
		goto aK
	}
	dO = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(f) <= uint32(dO) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	az = b << 2
	U = l2 + az
	aA = 0
	V = d
	aB = U
	z = bP
aL:
	bQ = z + -3
	if uint32(z) < uint32(bQ) {
		goto aM
	}
	bR = bQ
aN:
	bS = d + bR<<2
	if uint32(bS) <= uint32(V) {
		aJ = aA
		W = V
		aK = aB
		goto aO
	}
	aC = aA
	s = V
	A = aB
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	dP = base.B2i32(uint32(aD) < uint32(f))
	if uint32(aD) < uint32(f) {
		goto aQ
	}
	bT = A + -4
aR:
	*(*int32)(unsafe.Add(a, uint32(bT+aC<<2))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dQ = base.B2i32(uint32(aE) < uint32(f))
	if uint32(aE) < uint32(f) {
		goto aS
	}
	bU = A + -8
aT:
	bV = aC + dP
	*(*int32)(unsafe.Add(a, uint32(bU+bV<<2))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dR = base.B2i32(uint32(aF) < uint32(f))
	if uint32(aF) < uint32(f) {
		goto aU
	}
	bW = A + -12
aV:
	bX = bV + dQ
	*(*int32)(unsafe.Add(a, uint32(bW+bX<<2))) = aF
	aG = A + -16
	aH = *(*int32)(unsafe.Add(a, uint32(s+12)))
	dS = base.B2i32(uint32(aH) < uint32(f))
	if uint32(aH) < uint32(f) {
		goto aW
	}
	bY = aG
aX:
	bZ = bX + dR
	*(*int32)(unsafe.Add(a, uint32(bY+bZ<<2))) = aH
	b0 = bZ + dS
	aI = s + 16
	if uint32(aI) < uint32(bS) {
		aC = b0
		s = aI
		A = aG
		goto aP
	}
	aJ = b0
	W = aI
	aK = aG
aO:
	b1 = d + z<<2
	if uint32(b1) <= uint32(W) {
		g = aJ
		aQ = W
		b5 = aK
		goto aY
	}
	aL = aJ
	aM = W
	b2 = aK
aZ:
	aN = b2 + -4
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	dT = base.B2i32(uint32(aO) < uint32(f))
	if uint32(aO) < uint32(f) {
		goto a0
	}
	b3 = aN
a1:
	*(*int32)(unsafe.Add(a, uint32(b3+aL<<2))) = aO
	b4 = aL + dT
	aP = aM + 4
	if uint32(aP) < uint32(b1) {
		aL = b4
		aM = aP
		b2 = aN
		goto aZ
	}
	g = b4
	aQ = aP
	b5 = aN
aY:
	if z == b {
		goto a2
	}
	b6 = b5 + -4
	dU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(b6+g<<2))) = dU
	aA = g
	V = aQ + 4
	aB = b6
	z = b
	goto aL
aD:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = base.B2i32(uint32(bJ) < uint32(bK))
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if bL^base.B2i32(uint32(bK) < uint32(bM)) != 0 {
		goto a3
	}
	bN = r
a4:
	if bL^base.B2i32(uint32(bJ) < uint32(bM)) != 0 {
		goto a5
	}
	bO = bN
a6:
	y = bO
	goto aJ
aF:
	bH = ax
	goto aG
aH:
	bI = av
	goto aI
a3:
	bN = q
	goto a4
a5:
	bO = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aX = b << 2
	X = l2 + aX
	Y = d
	aY = X
	aZ = 0
	D = bP
a7:
	cd = D + -3
	if uint32(D) < uint32(cd) {
		goto a8
	}
	ce = cd
a9:
	cf = d + ce<<2
	if uint32(cf) <= uint32(Y) {
		Z = Y
		a7 = aY
		a8 = aZ
		goto ba
	}
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	u = Y
	E = aY
	a0 = aZ
bb:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	d0 = base.B2i32(uint32(a1) <= uint32(j))
	if uint32(a1) <= uint32(j) {
		goto bc
	}
	cg = E + -4
bd:
	*(*int32)(unsafe.Add(a, uint32(cg+a0<<2))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d1 = base.B2i32(uint32(a2) <= uint32(j))
	if uint32(a2) <= uint32(j) {
		goto be
	}
	ch = E + -8
bf:
	ci = a0 + d0
	*(*int32)(unsafe.Add(a, uint32(ch+ci<<2))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	d2 = base.B2i32(uint32(a3) <= uint32(j))
	if uint32(a3) <= uint32(j) {
		goto bg
	}
	cj = E + -12
bh:
	ck = ci + d1
	*(*int32)(unsafe.Add(a, uint32(cj+ck<<2))) = a3
	a4 = E + -16
	a5 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	d3 = base.B2i32(uint32(a5) <= uint32(j))
	if uint32(a5) <= uint32(j) {
		goto bi
	}
	cl = a4
bj:
	cm = ck + d2
	*(*int32)(unsafe.Add(a, uint32(cl+cm<<2))) = a5
	cn = cm + d3
	a6 = u + 16
	if uint32(a6) < uint32(cf) {
		u = a6
		E = a4
		a0 = cn
		goto bb
	}
	Z = a6
	a7 = a4
	a8 = cn
ba:
	co = d + D<<2
	if uint32(co) <= uint32(Z) {
		be = Z
		ct = a7
		h = a8
		goto bk
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	a9 = Z
	cq = a7
	ba = a8
bl:
	bb = cq + -4
	bc = *(*int32)(unsafe.Add(a, uint32(a9)))
	d4 = base.B2i32(uint32(bc) <= uint32(cp))
	if uint32(bc) <= uint32(cp) {
		goto bm
	}
	cr = bb
bn:
	*(*int32)(unsafe.Add(a, uint32(cr+ba<<2))) = bc
	cs = ba + d4
	bd = a9 + 4
	if uint32(bd) < uint32(co) {
		a9 = bd
		cq = bb
		ba = cs
		goto bl
	}
	be = bd
	ct = bb
	h = cs
bk:
	if D == b {
		goto bo
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = d5
	Y = be + 4
	aY = ct + -4
	aZ = h + 1
	D = b
	goto a7
a2:
	B = g << 2
	if B == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, B)
bp:
	aR = b - g
	if b == g {
		goto g
	}
	b7 = aR & 3
	if 4294967292 < uint32(g-b) {
		b9 = 0
		goto bq
	}
	t = d + B
	C = 0
	aS = R + az
br:
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dV
	b8 = 4
	aT = 2
	dW = *(*int32)(unsafe.Add(a, uint32(U+(C^1073741822)<<(uint(aT)%32))))
	*(*int32)(unsafe.Add(a, uint32(t+b8))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(U+(C^1073741821)<<(uint(aT)%32))))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(U+(C^1073741820)<<(uint(aT)%32))))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = dY
	aU = C + b8
	if aR&-4 != aU {
		t = t + 16
		C = aU
		aS = aS + -16
		goto br
	}
	if b7 == 0 {
		goto g
	}
	b9 = aU
bq:
	ca = b9 << 2
	aV = R + (az - ca)
	aW = d + ca + B
	cb = b7
bs:
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = dZ
	cc = cb + -1
	if cc != 0 {
		aV = aV + -4
		aW = aW + 4
		cb = cc
		goto bs
	}
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto ay
	}
	Fn11024(m, d+B, aR, l2, l3, ay, Q+12)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		S = ay
		goto d
	}
	e = d
	i = g
	goto b
aM:
	bR = 0
	goto aN
aQ:
	bT = l2
	goto aR
aS:
	bU = l2
	goto aT
aU:
	bW = l2
	goto aV
aW:
	bY = l2
	goto aX
a0:
	b3 = l2
	goto a1
bo:
	aa = h << 2
	if aa == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, aa)
bt:
	if b == h {
		goto a
	}
	F = b - h
	cu = F & 3
	bf = d + aa
	if 4294967292 < uint32(h-b) {
		cw = 0
		goto bu
	}
	v = bf
	G = 0
	bg = R + aX
bv:
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	cv = 4
	bh = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(X+(G^1073741822)<<(uint(bh)%32))))
	*(*int32)(unsafe.Add(a, uint32(v+cv))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(X+(G^1073741821)<<(uint(bh)%32))))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(X+(G^1073741820)<<(uint(bh)%32))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = d9
	bi = G + cv
	if F&-4 != bi {
		v = v + 16
		G = bi
		bg = bg + -16
		goto bv
	}
	if cu == 0 {
		goto bw
	}
	cw = bi
bu:
	cx = cw << 2
	bj = R - cx + aX
	bk = d + cx + aa
	cy = cu
bx:
	ea = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ea
	cz = cy + -1
	if cz != 0 {
		bj = bj + -4
		bk = bk + 4
		cy = cz
		goto bx
	}
bw:
	if uint32(b) < uint32(h) {
		goto az
	}
	if uint32(F) < 33 {
		e = bf
		i = F
		goto b
	}
	d = bf
	b = F
	S = ay
	as = 0
	goto d
a8:
	ce = 0
	goto a9
bc:
	cg = l2
	goto bd
be:
	ch = l2
	goto bf
bg:
	cj = l2
	goto bh
bi:
	cl = l2
	goto bj
bm:
	cr = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dJ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dJ | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dI | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dI | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c4 = 2
	c5 = l2 + i<<(uint(c4)%32)
	Fn11026(m, e, l2, c5)
	a = m.M
	c6 = l << (uint(c4) % 32)
	Fn11026(m, e+c6, l2+c6, c5+32)
	a = m.M
	o = 8
	goto c
j:
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ek
	c3 = l << 2
	el = *(*int32)(unsafe.Add(a, uint32(e+c3)))
	*(*int32)(unsafe.Add(a, uint32(l2+c3))) = el
	o = 1
	goto c
k:
	cA = 8
	goto l
m:
	cE = H
	goto n
o:
	cF = 12
	goto p
q:
	cH = J
	goto r
s:
	cI = bn
	goto t
u:
	cJ = cB
	goto v
w:
	cK = bo
	goto x
y:
	cL = cG
	goto z
A:
	cM = ac
	goto B
C:
	cN = ac
	goto D
E:
	cP = 8
	goto F
G:
	cT = L
	goto H
I:
	cU = 12
	goto J
K:
	cW = O
	goto L
M:
	cX = br
	goto N
O:
	cY = cQ
	goto P
Q:
	cZ = bs
	goto R
S:
	c0 = cV
	goto T
U:
	c1 = af
	goto V
W:
	c2 = af
	goto X
by:
	df = l2 + dd
	goto ad
ac:
	dd = ai + -4
	de = *(*int32)(unsafe.Add(a, uint32(dc+-8)))
	if uint32(ah) < uint32(de) {
		ai = dd
		db = de
		goto ab
	}
	goto by
bz:
	dp = w + dn
	goto aj
ai:
	dn = ak + -4
	do = *(*int32)(unsafe.Add(a, uint32(dm+-8)))
	if uint32(aj) < uint32(do) {
		ak = dn
		dl = do
		goto ah
	}
	goto bz
al:
	du = al
	goto am
an:
	dv = an
	goto ao
ap:
	dy = dw
	goto aq
ar:
	dA = -4
	goto as
au:
	dE = p
	goto av
}
func Fn11212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bg, g, o, an, ao, ap, aq, ar, k, as, at, p, d, q, au, av int32
	var l, h, b, r, aw, bh, ax, D, ay, E, az, aA, F, aB, G, aC int32
	var aD, e, s, aE, H, I, J, K, aF, L, aG, aH, N, O, t, P int32
	var aI, aJ, aK, i, aL, aM, aN, Q, aO, aP, u, aQ, R, S, aR, n int32
	var T, v, bi, U, aS, c, f, w, j, aT, aU, V, bj, aV, W, X int32
	var aW, x, y, Y, z, Z, aa, bk, aX, ab, A, aY, aZ, a0, ac, a1 int32
	var ad, ae, af, ag, bl, a2, a3, ah, ai, aj, ak, B, a4, a5, al, a6 int32
	var a7, a8, am, C, a9, ba int32
	var bb, bc, bd, be, bm, bn, bo, bp, bq, br, bf, bs, bt int64
	_ = bj
	bg = m.G0
	g = bg - 336
	m.G0 = g
	bb = 4611686018427387904
	bc = base.I64_extend_i32_u(l1)
	bd = base.I64_div_u_s(bb, bc)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	an = base.I32_clz(l1|o) ^ 31
	ao = an - int32(uint32(an)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(o) % 32))
k:
	be = bd + base.I64_extend_i32_u(base.B2i32(bd*bc != bb))
	as = l0 + 16
	at = 0
	p = 1
	d = at
	q = at
l:
	au = 0
	av = base.B2i32(uint32(d) < uint32(l1))
	if av == au {
		R = au
		S = 1
		goto m
	}
	l = d << 3
	h = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	aL = 1
	u = i<<(uint(aL)%32) | aL
d:
	aQ = 1
	bf = base.I64_extend_i32_u(d)
	R = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(u)>>(uint(aQ)%32))+d)+bf)*be ^ (base.I64_extend_i32_u(d-int32(uint32(p)>>(uint(aQ)%32)))+bf)*be))
	S = u
m:
	if uint32(q) < 2 {
		a7 = p
		a8 = q
		goto e
	}
	aR = d << 3
	n = p
	T = q
o:
	v = T + -1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+v))))
	if uint32(bi) < uint32(R) {
		a7 = n
		a8 = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+4+v<<2)))
	aS = 1
	c = int32(uint32(U) >> (uint(aS) % 32))
	f = int32(uint32(n) >> (uint(aS) % 32))
	w = c + f
	if uint32(l3) < uint32(w) {
		goto p
	}
	if (U|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-w)<<3
	if U&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aU = 1
	Fn11213(m, j+c<<3, f, l2, l3, base.I32_clz(f|aU)<<(uint(aU)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	V = f
v:
	if uint32(l3) < uint32(V) {
		goto b
	}
	bj = base.B2i32(uint32(f) < uint32(c))
	aV = 3
	W = j + c<<(uint(aV)%32)
	X = V << (uint(aV) % 32)
	if X == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	aW = j
y:
	base.MemoryCopy(m, l2, aW, X)
w:
	x = l2 + X
	if uint32(f) < uint32(c) {
		goto z
	}
	y = W
	Y = j
	z = l2
A:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		goto B
	}
	aX = z
C:
	bs = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = bs
	ab = Y + 8
	A = z + base.B2i32(uint32(aa) <= uint32(Z))<<3
	if A == x {
		aj = ab
		ak = x
		B = A
		goto f
	}
	aY = y + bk<<3
	if aY != l0+aR {
		y = aY
		Y = ab
		z = A
		goto A
	}
	aj = ab
	ak = x
	B = A
f:
	a4 = ak - B
	if a4 == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, B, a4)
b:
	a5 = 1
	al = w<<(uint(a5)%32) | a5
D:
	a6 = 1
	if uint32(a6) < uint32(v) {
		n = al
		T = v
		goto o
	}
	am = al
	C = a6
E:
	*(*uint8)(unsafe.Add(a, uint32(g+270+C))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(g+4+C<<2))) = am
	if av == 0 {
		goto g
	}
	a9 = 1
	p = S
	d = int32(uint32(S)>>(uint(a9)%32)) + d
	q = C + a9
	goto l
j:
	ap = l1 - int32(uint32(l1)>>1)
	aq = 64
	if uint32(ap) < uint32(aq) {
		goto F
	}
	ar = aq
G:
	k = ar
	goto k
F:
	ar = ap
	goto G
g:
	if am&1 != 0 {
		goto H
	}
	ba = 1
	Fn11213(m, l0, l1, l2, l3, base.I32_clz(l1|ba)<<(uint(ba)%32)^62, 0)
	a = m.M
H:
	m.G0 = g + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(b) {
		goto J
	}
	aM = b
K:
	u = aM << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = base.B2i32(uint32(r) < uint32(aw))
	if uint32(r) < uint32(aw) {
		goto L
	}
	ax = 2
	if b == ax {
		i = ax
		goto a
	}
	D = 2
	ay = r
	E = as + l
M:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(az) < uint32(ay) {
		e = D
		goto h
	}
	aA = D + 1
	if b != aA {
		D = aA
		ay = az
		E = E + 8
		goto M
	}
N:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bh == 0 {
		i = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		i = e
		goto a
	}
	aE = e << 3
	H = h + aE
	if s == 1 {
		O = H
		t = 0
		P = e
		goto i
	}
	I = 0
	J = l0 + aE
	K = l0
O:
	aF = J + l + -8
	bm = *(*int64)(unsafe.Add(a, uint32(aF)))
	L = K + l
	bn = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bn
	*(*int64)(unsafe.Add(a, uint32(L))) = bm
	aG = L + 8
	bo = *(*int64)(unsafe.Add(a, uint32(aG)))
	aH = H + (I^536870910)<<3
	bp = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = bp
	*(*int64)(unsafe.Add(a, uint32(aH))) = bo
	N = I + 2
	if s&2147483646 != N {
		I = N
		J = J + -16
		K = K + 16
		goto O
	}
	if s&1 == 0 {
		i = e
		goto a
	}
	O = H
	t = N
	P = e
i:
	aI = 3
	aJ = h + t<<(uint(aI)%32)
	bq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aK = O + (t^-1)<<(uint(aI)%32)
	br = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = br
	*(*int64)(unsafe.Add(a, uint32(aK))) = bq
	i = P
	goto a
P:
	O = h + 16
	t = 0
	P = 2
	goto i
L:
	if b == 2 {
		goto P
	}
	F = 2
	aB = r
	G = as + l
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aB) <= uint32(aC) {
		e = F
		goto h
	}
	aD = F + 1
	if b != aD {
		F = aD
		aB = aC
		G = G + 8
		goto Q
	}
	goto N
I:
	aN = 32
	if uint32(b) < uint32(aN) {
		goto R
	}
	Q = aN
S:
	aO = 0
	Fn11213(m, h, Q, l2, l3, aO, aO)
	a = m.M
	aP = 1
	u = Q<<(uint(aP)%32) | aP
	goto d
J:
	aM = k
	goto K
R:
	Q = b
	goto S
e:
	am = a7
	C = a8
	goto E
r:
	aT = 1
	Fn11213(m, j, c, l2, l3, base.I32_clz(c|aT)<<(uint(aT)%32)^62, 0)
	a = m.M
	goto s
q:
	al = w << 1
	goto D
u:
	V = c
	goto v
x:
	aW = W
	goto y
z:
	aZ = W
	a0 = x
	ac = l0 + -8 + aR
T:
	a1 = -8
	ad = aZ + a1
	ae = a0 + a1
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	bl = base.B2i32(uint32(af) < uint32(ag))
	if uint32(af) < uint32(ag) {
		goto U
	}
	a2 = ae
V:
	bt = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bt
	a3 = 3
	ah = ae + bl<<(uint(a3)%32)
	ai = ad + base.B2i32(uint32(ag) <= uint32(af))<<(uint(a3)%32)
	if ai == j {
		goto W
	}
	if ah != l2 {
		aZ = ai
		a0 = ah
		ac = ac + -8
		goto T
	}
W:
	aj = ai
	ak = ah
	B = l2
	goto f
B:
	aX = y
	goto C
U:
	a2 = ad
	goto V
	goto g
}
func Fn11213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dN, x, I, d, b, J, ax, K, s, t, y, ay, az, dO, dP, dQ int32
	var aA, aB, aC, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, u int32
	var aD, dR, f, bS, dS, aE, L, aF, N, aG, z, bT, bU, bV, aH, p int32
	var A, bW, dT, bX, bY, bZ, dU, b0, b1, b2, b3, dV, b4, b5, aI, b6 int32
	var b7, dW, b8, b9, ca, aJ, aK, O, aL, cb, aM, P, cc, aN, cd, dX int32
	var ce, cf, aO, g, aP, cg, ch, B, aQ, ci, v, C, aR, aS, aT, cj int32
	var ck, aU, aV, cl, cm, aW, Q, R, aX, aY, D, cn, co, cp, j, q int32
	var E, aZ, cq, dY, cr, cs, ct, dZ, cu, cv, cw, cx, d0, cy, cz, a0 int32
	var cA, cB, d1, cC, cD, cE, a1, S, a2, a3, cF, cG, T, cH, a4, a5 int32
	var cI, d2, cJ, cK, a6, a7, cL, h, U, F, cM, a8, w, G, a9, ba int32
	var bb, cN, cO, bc, bd, cP, cQ, V, d3, c, d4, k, d5, e, i, l int32
	var be, bf, d6, cR, W, cS, cT, bg, X, Y, d7, cU, Z, cV, bh, aa int32
	var ab, d8, cW, cX, ac, cY, ad, bi, bj, d9, cZ, c0, c1, ae, n, bk int32
	var bl, ea, c2, af, c3, c4, bm, ag, ah, eb, c5, c6, bn, ai, c7, aj int32
	var ak, ec, al, c8, am, bo, bp, ed, c9, da, db, dc, dd, de, df, o int32
	var dg, bq, br, dh, di, ee, dj, an, bs, dk, ef, dl, dm, dn, H, bt int32
	var bu, bv, bw, do, dp, eg, dq, bx, by, bz, dr, eh, ds, dt, du, dv int32
	var ao, bA, ap, aq, bB, ar, dw, bC, bD, ei, dx, as, at, ej, dy, dz int32
	var dA, dB, dC, dD, dE, dF, r, au, dG, av, ek, dH, dI, dJ, dK int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, aw, dL, dM, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, bE, eR, bF, eS, eT, eU, eV int64
	_, _, _, _, _, _, _, _, _ = d6, d7, d8, d9, ea, eb, ec, ed, ej
	dN = m.G0
	x = dN - 16
	m.G0 = x
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d6 = base.B2i32(uint32(be) < uint32(bf))
	if uint32(be) < uint32(bf) {
		goto k
	}
	cR = 16
l:
	W = e + cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = e + base.B2i32(uint32(cS) < uint32(cT))<<3
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	d7 = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		goto m
	}
	cU = bg
n:
	eH = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eH
	Z = e + base.B2i32(uint32(cT) <= uint32(cS))<<3
	if uint32(be) < uint32(bf) {
		goto o
	}
	cV = 24
p:
	bh = e + cV
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	d8 = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto q
	}
	cW = bh
r:
	eI = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eI
	if uint32(X) < uint32(Y) {
		goto s
	}
	cX = W
t:
	if uint32(aa) < uint32(ab) {
		goto u
	}
	ac = cX
v:
	if uint32(aa) < uint32(ab) {
		goto w
	}
	cY = Z
x:
	if uint32(X) < uint32(Y) {
		goto y
	}
	ad = cY
z:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	d9 = base.B2i32(uint32(bi) < uint32(bj))
	if uint32(bi) < uint32(bj) {
		goto A
	}
	cZ = ad
B:
	eJ = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eJ
	if uint32(bi) < uint32(bj) {
		goto C
	}
	c0 = ac
D:
	eK = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eK
	c1 = l << 3
	ae = l2 + c1
	n = e + c1
	bk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ea = base.B2i32(uint32(bk) < uint32(bl))
	if uint32(bk) < uint32(bl) {
		goto E
	}
	c2 = 16
F:
	af = n + c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = n + base.B2i32(uint32(c3) < uint32(c4))<<3
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)))
	eb = base.B2i32(uint32(ag) < uint32(ah))
	if uint32(ag) < uint32(ah) {
		goto G
	}
	c5 = bm
H:
	eL = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = eL
	if uint32(bk) < uint32(bl) {
		goto I
	}
	c6 = 24
J:
	bn = n + c6
	ai = n + base.B2i32(uint32(c4) <= uint32(c3))<<3
	if uint32(ag) < uint32(ah) {
		goto K
	}
	c7 = af
L:
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	ec = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto M
	}
	al = c7
N:
	if uint32(aj) < uint32(ak) {
		goto O
	}
	c8 = ai
P:
	if uint32(ag) < uint32(ah) {
		goto Q
	}
	am = c8
R:
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	ed = base.B2i32(uint32(bo) < uint32(bp))
	if uint32(bo) < uint32(bp) {
		goto S
	}
	c9 = am
T:
	eM = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = eM
	if uint32(bo) < uint32(bp) {
		goto U
	}
	da = al
V:
	eN = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eN
	if uint32(aj) < uint32(ak) {
		goto W
	}
	db = bn
X:
	eO = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eO
	o = 4
c:
	dg = i - l
	if uint32(l) <= uint32(o) {
		goto Y
	}
	bq = o
	br = o << 3
Z:
	dh = bq << 3
	di = l2 + dh
	bE = *(*int64)(unsafe.Add(a, uint32(e+dh)))
	*(*int64)(unsafe.Add(a, uint32(di))) = bE
	ee = *(*int32)(unsafe.Add(a, uint32(di+-8)))
	dj = base.I32_wrap_i64(bE)
	if uint32(ee) <= uint32(dj) {
		goto aa
	}
	an = br
ab:
	bs = l2 + an
	eR = *(*int64)(unsafe.Add(a, uint32(bs+-8)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = eR
	if an != 8 {
		goto ac
	}
	dl = l2
ad:
	*(*int64)(unsafe.Add(a, uint32(dl))) = bE
aa:
	dm = bq + 1
	if dm != l {
		bq = dm
		br = br + 8
		goto Z
	}
Y:
	dn = l << 3
	H = l2 + dn
	if uint32(dg) <= uint32(o) {
		goto ae
	}
	bt = o << 3
	bu = o
	bv = 8
	bw = H
af:
	do = bu << 3
	dp = H + do
	bF = *(*int64)(unsafe.Add(a, uint32(e+dn+do)))
	*(*int64)(unsafe.Add(a, uint32(dp))) = bF
	eg = *(*int32)(unsafe.Add(a, uint32(dp+-8)))
	dq = base.I32_wrap_i64(bF)
	if uint32(eg) <= uint32(dq) {
		goto ag
	}
	bx = bw
	by = bv
ah:
	bz = bx + bt
	eS = *(*int64)(unsafe.Add(a, uint32(bz+-8)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = eS
	if bt != by {
		goto ai
	}
	ds = H
aj:
	*(*int64)(unsafe.Add(a, uint32(ds))) = bF
ag:
	dt = bu + 1
	if dt != dg {
		bu = dt
		bv = bv + -8
		bw = bw + 8
		goto af
	}
ae:
	du = -8
	dv = i<<3 + du
	ao = l2
	bA = e
	ap = H + du
	aq = l2 + dv
	bB = e + dv
	ar = H
	dw = l
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	ei = base.B2i32(uint32(bC) < uint32(bD))
	if uint32(bC) < uint32(bD) {
		goto al
	}
	dx = ao
am:
	eT = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = eT
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = *(*int32)(unsafe.Add(a, uint32(ap)))
	ej = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto an
	}
	dy = aq
ao:
	eU = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = eU
	dz = -8
	dA = bA + 8
	if uint32(as) < uint32(at) {
		goto ap
	}
	dB = 0
aq:
	dC = ap + dB
	if uint32(at) <= uint32(as) {
		goto ar
	}
	dD = 0
as:
	dE = aq + dD
	dF = 3
	r = ao + base.B2i32(uint32(bD) <= uint32(bC))<<(uint(dF)%32)
	au = ar + ei<<(uint(dF)%32)
	dG = dw + -1
	if dG != 0 {
		ao = r
		bA = dA
		ap = dC
		aq = dE
		bB = bB + dz
		ar = au
		dw = dG
		goto ak
	}
	av = dC + 8
	if i&1 == 0 {
		dJ = r
		dK = au
		goto at
	}
	ek = base.B2i32(uint32(r) < uint32(av))
	if uint32(r) < uint32(av) {
		goto au
	}
	dH = au
av:
	eV = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = eV
	dI = 3
	dJ = r + ek<<(uint(dI)%32)
	dK = au + base.B2i32(uint32(av) <= uint32(r))<<(uint(dI)%32)
at:
	if dJ != av {
		goto aw
	}
	if dK == dE+8 {
		goto a
	}
aw:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = x + 16
	return
h:
	I = l2 + -8
	d = l0
	b = l1
	J = l4
	ax = l5
d:
	if J != 0 {
		goto ax
	}
	Fn11212(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	d4 = m.G0
	k = d4 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19778828
	d5 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(d5)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19778748
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	V = 19778764
	d3 = m.G0
	c = d3 - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	aw = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(h) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	K = int32(uint32(b) >> 3)
	s = d + K*56
	t = d + K<<5
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(K) < 8 {
		aA = d
		aB = t
		aC = s
		goto aE
	}
	y = int32(uint32(K) >> 3)
	ay = y << 5
	az = y * 56
	dO = Fn11214(m, d, d+ay, d+az, y)
	a = m.M
	dP = Fn11214(m, t, t+ay, t+az, y)
	a = m.M
	dQ = Fn11214(m, s, s+ay, s+az, y)
	a = m.M
	aA = dO
	aB = dP
	aC = dQ
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = base.B2i32(uint32(bG) < uint32(bH))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bI^base.B2i32(uint32(bH) < uint32(bJ)) != 0 {
		goto aF
	}
	bK = aB
aG:
	if bI^base.B2i32(uint32(bG) < uint32(bJ)) != 0 {
		goto aH
	}
	bL = bK
aI:
	u = bL
aJ:
	aD = J + -1
	dR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dR
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bS = int32(uint32(u-d) >> 3)
	if ax == 0 {
		goto aK
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(f) <= uint32(dS) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aE = b << 3
	L = l2 + aE
	aF = 0
	N = d
	aG = L
	z = bS
aL:
	bT = z + -3
	if uint32(z) < uint32(bT) {
		goto aM
	}
	bU = bT
aN:
	bV = d + bU<<3
	if uint32(bV) <= uint32(N) {
		aK = aF
		O = N
		aL = aG
		goto aO
	}
	aH = aF
	p = N
	A = aG
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	dT = base.B2i32(uint32(bW) < uint32(f))
	if uint32(bW) < uint32(f) {
		goto aQ
	}
	bX = A + -8
aR:
	el = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bX+aH<<3))) = el
	bY = p + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	dU = base.B2i32(uint32(bZ) < uint32(f))
	if uint32(bZ) < uint32(f) {
		goto aS
	}
	b0 = A + -16
aT:
	b1 = aH + dT
	em = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(b0+b1<<3))) = em
	b2 = p + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dV = base.B2i32(uint32(b3) < uint32(f))
	if uint32(b3) < uint32(f) {
		goto aU
	}
	b4 = A + -24
aV:
	b5 = b1 + dU
	en = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b4+b5<<3))) = en
	aI = A + -32
	b6 = p + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	dW = base.B2i32(uint32(b7) < uint32(f))
	if uint32(b7) < uint32(f) {
		goto aW
	}
	b8 = aI
aX:
	b9 = b5 + dV
	eo = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b8+b9<<3))) = eo
	ca = b9 + dW
	aJ = p + 32
	if uint32(aJ) < uint32(bV) {
		aH = ca
		p = aJ
		A = aI
		goto aP
	}
	aK = ca
	O = aJ
	aL = aI
aO:
	cb = d + z<<3
	if uint32(cb) <= uint32(O) {
		g = aK
		aP = O
		cg = aL
		goto aY
	}
	aM = aK
	P = O
	cc = aL
aZ:
	aN = cc + -8
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	dX = base.B2i32(uint32(cd) < uint32(f))
	if uint32(cd) < uint32(f) {
		goto a0
	}
	ce = aN
a1:
	ep = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(ce+aM<<3))) = ep
	cf = aM + dX
	aO = P + 8
	if uint32(aO) < uint32(cb) {
		aM = cf
		P = aO
		cc = aN
		goto aZ
	}
	g = cf
	aP = aO
	cg = aN
aY:
	if z == b {
		goto a2
	}
	ch = cg + -8
	eq = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(ch+g<<3))) = eq
	aF = g
	N = aP + 8
	aG = ch
	z = b
	goto aL
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = base.B2i32(uint32(bM) < uint32(bN))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO^base.B2i32(uint32(bN) < uint32(bP)) != 0 {
		goto a3
	}
	bQ = t
a4:
	if bO^base.B2i32(uint32(bM) < uint32(bP)) != 0 {
		goto a5
	}
	bR = bQ
a6:
	u = bR
	goto aJ
aF:
	bK = aC
	goto aG
aH:
	bL = aA
	goto aI
a3:
	bQ = s
	goto a4
a5:
	bR = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aW = b << 3
	Q = l2 + aW
	R = d
	aX = Q
	aY = 0
	D = bS
a7:
	cn = D + -3
	if uint32(D) < uint32(cn) {
		goto a8
	}
	co = cn
a9:
	cp = d + co<<3
	if uint32(cp) <= uint32(R) {
		S = R
		a2 = aX
		a3 = aY
		goto ba
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	q = R
	E = aX
	aZ = aY
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	dY = base.B2i32(uint32(cq) <= uint32(j))
	if uint32(cq) <= uint32(j) {
		goto bc
	}
	cr = E + -8
bd:
	ew = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cr+aZ<<3))) = ew
	cs = q + 8
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	dZ = base.B2i32(uint32(ct) <= uint32(j))
	if uint32(ct) <= uint32(j) {
		goto be
	}
	cu = E + -16
bf:
	cv = aZ + dY
	ex = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = ex
	cw = q + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	d0 = base.B2i32(uint32(cx) <= uint32(j))
	if uint32(cx) <= uint32(j) {
		goto bg
	}
	cy = E + -24
bh:
	cz = cv + dZ
	ey = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cy+cz<<3))) = ey
	a0 = E + -32
	cA = q + 24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d1 = base.B2i32(uint32(cB) <= uint32(j))
	if uint32(cB) <= uint32(j) {
		goto bi
	}
	cC = a0
bj:
	cD = cz + d0
	ez = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(cC+cD<<3))) = ez
	cE = cD + d1
	a1 = q + 32
	if uint32(a1) < uint32(cp) {
		q = a1
		E = a0
		aZ = cE
		goto bb
	}
	S = a1
	a2 = a0
	a3 = cE
ba:
	cF = d + D<<3
	if uint32(cF) <= uint32(S) {
		a7 = S
		cL = a2
		h = a3
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	T = S
	cH = a2
	a4 = a3
bl:
	a5 = cH + -8
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	d2 = base.B2i32(uint32(cI) <= uint32(cG))
	if uint32(cI) <= uint32(cG) {
		goto bm
	}
	cJ = a5
bn:
	eA = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(cJ+a4<<3))) = eA
	cK = a4 + d2
	a6 = T + 8
	if uint32(a6) < uint32(cF) {
		T = a6
		cH = a5
		a4 = cK
		goto bl
	}
	a7 = a6
	cL = a5
	h = cK
bk:
	if D == b {
		goto bo
	}
	eB = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = eB
	R = a7 + 8
	aX = cL + -8
	aY = h + 1
	D = b
	goto a7
a2:
	B = g << 3
	if B == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, B)
bp:
	aQ = b - g
	if b == g {
		goto g
	}
	ci = aQ & 3
	if 4294967292 < uint32(g-b) {
		cj = 0
		goto bq
	}
	v = d + B
	C = 0
	aR = I + aE
br:
	er = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(v))) = er
	aS = 3
	es = *(*int64)(unsafe.Add(a, uint32(L+(C^536870910)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = es
	et = *(*int64)(unsafe.Add(a, uint32(L+(C^536870909)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(L+(C^536870908)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = eu
	aT = C + 4
	if aQ&-4 != aT {
		v = v + 32
		C = aT
		aR = aR + -32
		goto br
	}
	if ci == 0 {
		goto g
	}
	cj = aT
bq:
	ck = cj << 3
	aU = I + (aE - ck)
	aV = d + ck + B
	cl = ci
bs:
	ev = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = ev
	cm = cl + -1
	if cm != 0 {
		aU = aU + -8
		aV = aV + 8
		cl = cm
		goto bs
	}
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto ay
	}
	Fn11213(m, d+B, aQ, l2, l3, aD, x+8)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		J = aD
		goto d
	}
	e = d
	i = g
	goto b
aM:
	bU = 0
	goto aN
aQ:
	bX = l2
	goto aR
aS:
	b0 = l2
	goto aT
aU:
	b4 = l2
	goto aV
aW:
	b8 = l2
	goto aX
a0:
	ce = l2
	goto a1
bo:
	U = h << 3
	if U == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, U)
bt:
	if b == h {
		goto a
	}
	F = b - h
	cM = F & 3
	a8 = d + U
	if 4294967292 < uint32(h-b) {
		cN = 0
		goto bu
	}
	w = a8
	G = 0
	a9 = I + aW
bv:
	eC = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eC
	ba = 3
	eD = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870910)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870909)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870908)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+24))) = eF
	bb = G + 4
	if F&-4 != bb {
		w = w + 32
		G = bb
		a9 = a9 + -32
		goto bv
	}
	if cM == 0 {
		goto bw
	}
	cN = bb
bu:
	cO = cN << 3
	bc = I - cO + aW
	bd = d + cO + U
	cP = cM
bx:
	eG = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eG
	cQ = cP + -1
	if cQ != 0 {
		bc = bc + -8
		bd = bd + 8
		cP = cQ
		goto bx
	}
bw:
	if uint32(b) < uint32(h) {
		goto az
	}
	if uint32(F) < 33 {
		e = a8
		i = F
		goto b
	}
	d = a8
	b = F
	J = aD
	ax = 0
	goto d
a8:
	co = 0
	goto a9
bc:
	cr = l2
	goto bd
be:
	cu = l2
	goto bf
bg:
	cy = l2
	goto bh
bi:
	cC = l2
	goto bj
bm:
	cJ = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dM | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dL | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dd = 3
	de = l2 + i<<(uint(dd)%32)
	Fn11215(m, e, l2, de)
	a = m.M
	df = l << (uint(dd) % 32)
	Fn11215(m, e+df, l2+df, de+64)
	a = m.M
	o = 8
	goto c
j:
	eP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eP
	dc = l << 3
	eQ = *(*int64)(unsafe.Add(a, uint32(e+dc)))
	*(*int64)(unsafe.Add(a, uint32(l2+dc))) = eQ
	o = 1
	goto c
k:
	cR = 24
	goto l
m:
	cU = W
	goto n
o:
	cV = 16
	goto p
q:
	cW = Z
	goto r
s:
	cX = Z
	goto t
u:
	ac = bh
	goto v
w:
	cY = W
	goto x
y:
	ad = bg
	goto z
A:
	cZ = ac
	goto B
C:
	c0 = ad
	goto D
E:
	c2 = 24
	goto F
G:
	c5 = af
	goto H
I:
	c6 = 16
	goto J
K:
	c7 = ai
	goto L
M:
	al = bn
	goto N
O:
	c8 = af
	goto P
Q:
	am = bm
	goto R
S:
	c9 = al
	goto T
U:
	da = am
	goto V
W:
	db = ai
	goto X
by:
	dl = l2 + dk
	goto ad
ac:
	dk = an + -8
	ef = *(*int32)(unsafe.Add(a, uint32(bs+-16)))
	if uint32(dj) < uint32(ef) {
		an = dk
		goto ab
	}
	goto by
bz:
	ds = dr + bt
	goto aj
ai:
	dr = bx + -8
	eh = *(*int32)(unsafe.Add(a, uint32(bz+-16)))
	if uint32(dq) < uint32(eh) {
		bx = dr
		by = by + 8
		goto ah
	}
	goto bz
al:
	dx = ar
	goto am
an:
	dy = ap
	goto ao
ap:
	dB = dz
	goto aq
ar:
	dD = -8
	goto as
au:
	dH = r
	goto av
}
func Fn11216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bg, g, o, an, ao, ap, aq, ar, k, as, at, p, d, q, au, av int32
	var l, h, b, r, aw, bh, ax, D, ay, E, az, aA, F, aB, G, aC int32
	var aD, e, s, aE, H, I, J, K, aF, L, aG, aH, N, O, t, P int32
	var aI, aJ, aK, i, aL, aM, aN, Q, aO, aP, u, aQ, R, S, aR, n int32
	var T, v, bi, U, aS, c, f, w, j, aT, aU, V, bj, aV, W, X int32
	var aW, x, y, Y, z, Z, aa, bk, aX, ab, A, aY, aZ, a0, ac, a1 int32
	var ad, ae, af, ag, bl, a2, a3, ah, ai, aj, ak, B, a4, a5, al, a6 int32
	var a7, a8, am, C, a9, ba int32
	var bb, bc, bd, be, bm, bn, bo, bp, bq, br, bf, bs, bt int64
	_ = bj
	bg = m.G0
	g = bg - 336
	m.G0 = g
	bb = 4611686018427387904
	bc = base.I64_extend_i32_u(l1)
	bd = base.I64_div_u_s(bb, bc)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	an = base.I32_clz(l1|o) ^ 31
	ao = an - int32(uint32(an)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(o) % 32))
k:
	be = bd + base.I64_extend_i32_u(base.B2i32(bd*bc != bb))
	as = l0 + 16
	at = 0
	p = 1
	d = at
	q = at
l:
	au = 0
	av = base.B2i32(uint32(d) < uint32(l1))
	if av == au {
		R = au
		S = 1
		goto m
	}
	l = d << 3
	h = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	aL = 1
	u = i<<(uint(aL)%32) | aL
d:
	aQ = 1
	bf = base.I64_extend_i32_u(d)
	R = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(u)>>(uint(aQ)%32))+d)+bf)*be ^ (base.I64_extend_i32_u(d-int32(uint32(p)>>(uint(aQ)%32)))+bf)*be))
	S = u
m:
	if uint32(q) < 2 {
		a7 = p
		a8 = q
		goto e
	}
	aR = d << 3
	n = p
	T = q
o:
	v = T + -1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+v))))
	if uint32(bi) < uint32(R) {
		a7 = n
		a8 = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+4+v<<2)))
	aS = 1
	c = int32(uint32(U) >> (uint(aS) % 32))
	f = int32(uint32(n) >> (uint(aS) % 32))
	w = c + f
	if uint32(l3) < uint32(w) {
		goto p
	}
	if (U|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-w)<<3
	if U&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aU = 1
	Fn11217(m, j+c<<3, f, l2, l3, base.I32_clz(f|aU)<<(uint(aU)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	V = f
v:
	if uint32(l3) < uint32(V) {
		goto b
	}
	bj = base.B2i32(uint32(f) < uint32(c))
	aV = 3
	W = j + c<<(uint(aV)%32)
	X = V << (uint(aV) % 32)
	if X == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	aW = j
y:
	base.MemoryCopy(m, l2, aW, X)
w:
	x = l2 + X
	if uint32(f) < uint32(c) {
		goto z
	}
	y = W
	Y = j
	z = l2
A:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		goto B
	}
	aX = z
C:
	bs = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = bs
	ab = Y + 8
	A = z + base.B2i32(uint32(aa) <= uint32(Z))<<3
	if A == x {
		aj = ab
		ak = x
		B = A
		goto f
	}
	aY = y + bk<<3
	if aY != l0+aR {
		y = aY
		Y = ab
		z = A
		goto A
	}
	aj = ab
	ak = x
	B = A
f:
	a4 = ak - B
	if a4 == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, B, a4)
b:
	a5 = 1
	al = w<<(uint(a5)%32) | a5
D:
	a6 = 1
	if uint32(a6) < uint32(v) {
		n = al
		T = v
		goto o
	}
	am = al
	C = a6
E:
	*(*uint8)(unsafe.Add(a, uint32(g+270+C))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(g+4+C<<2))) = am
	if av == 0 {
		goto g
	}
	a9 = 1
	p = S
	d = int32(uint32(S)>>(uint(a9)%32)) + d
	q = C + a9
	goto l
j:
	ap = l1 - int32(uint32(l1)>>1)
	aq = 64
	if uint32(ap) < uint32(aq) {
		goto F
	}
	ar = aq
G:
	k = ar
	goto k
F:
	ar = ap
	goto G
g:
	if am&1 != 0 {
		goto H
	}
	ba = 1
	Fn11217(m, l0, l1, l2, l3, base.I32_clz(l1|ba)<<(uint(ba)%32)^62, 0)
	a = m.M
H:
	m.G0 = g + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(b) {
		goto J
	}
	aM = b
K:
	u = aM << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = base.B2i32(uint32(r) < uint32(aw))
	if uint32(r) < uint32(aw) {
		goto L
	}
	ax = 2
	if b == ax {
		i = ax
		goto a
	}
	D = 2
	ay = r
	E = as + l
M:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(az) < uint32(ay) {
		e = D
		goto h
	}
	aA = D + 1
	if b != aA {
		D = aA
		ay = az
		E = E + 8
		goto M
	}
N:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bh == 0 {
		i = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		i = e
		goto a
	}
	aE = e << 3
	H = h + aE
	if s == 1 {
		O = H
		t = 0
		P = e
		goto i
	}
	I = 0
	J = l0 + aE
	K = l0
O:
	aF = J + l + -8
	bm = *(*int64)(unsafe.Add(a, uint32(aF)))
	L = K + l
	bn = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bn
	*(*int64)(unsafe.Add(a, uint32(L))) = bm
	aG = L + 8
	bo = *(*int64)(unsafe.Add(a, uint32(aG)))
	aH = H + (I^536870910)<<3
	bp = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = bp
	*(*int64)(unsafe.Add(a, uint32(aH))) = bo
	N = I + 2
	if s&2147483646 != N {
		I = N
		J = J + -16
		K = K + 16
		goto O
	}
	if s&1 == 0 {
		i = e
		goto a
	}
	O = H
	t = N
	P = e
i:
	aI = 3
	aJ = h + t<<(uint(aI)%32)
	bq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aK = O + (t^-1)<<(uint(aI)%32)
	br = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = br
	*(*int64)(unsafe.Add(a, uint32(aK))) = bq
	i = P
	goto a
P:
	O = h + 16
	t = 0
	P = 2
	goto i
L:
	if b == 2 {
		goto P
	}
	F = 2
	aB = r
	G = as + l
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aB) <= uint32(aC) {
		e = F
		goto h
	}
	aD = F + 1
	if b != aD {
		F = aD
		aB = aC
		G = G + 8
		goto Q
	}
	goto N
I:
	aN = 32
	if uint32(b) < uint32(aN) {
		goto R
	}
	Q = aN
S:
	aO = 0
	Fn11217(m, h, Q, l2, l3, aO, aO)
	a = m.M
	aP = 1
	u = Q<<(uint(aP)%32) | aP
	goto d
J:
	aM = k
	goto K
R:
	Q = b
	goto S
e:
	am = a7
	C = a8
	goto E
r:
	aT = 1
	Fn11217(m, j, c, l2, l3, base.I32_clz(c|aT)<<(uint(aT)%32)^62, 0)
	a = m.M
	goto s
q:
	al = w << 1
	goto D
u:
	V = c
	goto v
x:
	aW = W
	goto y
z:
	aZ = W
	a0 = x
	ac = l0 + -8 + aR
T:
	a1 = -8
	ad = aZ + a1
	ae = a0 + a1
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	bl = base.B2i32(uint32(af) < uint32(ag))
	if uint32(af) < uint32(ag) {
		goto U
	}
	a2 = ae
V:
	bt = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bt
	a3 = 3
	ah = ae + bl<<(uint(a3)%32)
	ai = ad + base.B2i32(uint32(ag) <= uint32(af))<<(uint(a3)%32)
	if ai == j {
		goto W
	}
	if ah != l2 {
		aZ = ai
		a0 = ah
		ac = ac + -8
		goto T
	}
W:
	aj = ai
	ak = ah
	B = l2
	goto f
B:
	aX = y
	goto C
U:
	a2 = ad
	goto V
	goto g
}
func Fn11217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dN, x, I, d, b, J, ax, K, s, t, y, ay, az, dO, dP, dQ int32
	var aA, aB, aC, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, u int32
	var aD, dR, f, bS, dS, aE, L, aF, N, aG, z, bT, bU, bV, aH, p int32
	var A, bW, dT, bX, bY, bZ, dU, b0, b1, b2, b3, dV, b4, b5, aI, b6 int32
	var b7, dW, b8, b9, ca, aJ, aK, O, aL, cb, aM, P, cc, aN, cd, dX int32
	var ce, cf, aO, g, aP, cg, ch, B, aQ, ci, v, C, aR, aS, aT, cj int32
	var ck, aU, aV, cl, cm, aW, Q, R, aX, aY, D, cn, co, cp, j, q int32
	var E, aZ, cq, dY, cr, cs, ct, dZ, cu, cv, cw, cx, d0, cy, cz, a0 int32
	var cA, cB, d1, cC, cD, cE, a1, S, a2, a3, cF, cG, T, cH, a4, a5 int32
	var cI, d2, cJ, cK, a6, a7, cL, h, U, F, cM, a8, w, G, a9, ba int32
	var bb, cN, cO, bc, bd, cP, cQ, V, d3, c, d4, k, d5, e, i, l int32
	var be, bf, d6, cR, W, cS, cT, bg, X, Y, d7, cU, Z, cV, bh, aa int32
	var ab, d8, cW, cX, ac, cY, ad, bi, bj, d9, cZ, c0, c1, ae, n, bk int32
	var bl, ea, c2, af, c3, c4, bm, ag, ah, eb, c5, c6, bn, ai, c7, aj int32
	var ak, ec, al, c8, am, bo, bp, ed, c9, da, db, dc, dd, de, df, o int32
	var dg, bq, br, dh, di, ee, dj, an, bs, dk, ef, dl, dm, dn, H, bt int32
	var bu, bv, bw, do, dp, eg, dq, bx, by, bz, dr, eh, ds, dt, du, dv int32
	var ao, bA, ap, aq, bB, ar, dw, bC, bD, ei, dx, as, at, ej, dy, dz int32
	var dA, dB, dC, dD, dE, dF, r, au, dG, av, ek, dH, dI, dJ, dK int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, aw, dL, dM, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, bE, eR, bF, eS, eT, eU, eV int64
	_, _, _, _, _, _, _, _, _ = d6, d7, d8, d9, ea, eb, ec, ed, ej
	dN = m.G0
	x = dN - 16
	m.G0 = x
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d6 = base.B2i32(uint32(be) < uint32(bf))
	if uint32(be) < uint32(bf) {
		goto k
	}
	cR = 16
l:
	W = e + cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = e + base.B2i32(uint32(cS) < uint32(cT))<<3
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	d7 = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		goto m
	}
	cU = bg
n:
	eH = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eH
	Z = e + base.B2i32(uint32(cT) <= uint32(cS))<<3
	if uint32(be) < uint32(bf) {
		goto o
	}
	cV = 24
p:
	bh = e + cV
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	d8 = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto q
	}
	cW = bh
r:
	eI = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eI
	if uint32(X) < uint32(Y) {
		goto s
	}
	cX = W
t:
	if uint32(aa) < uint32(ab) {
		goto u
	}
	ac = cX
v:
	if uint32(aa) < uint32(ab) {
		goto w
	}
	cY = Z
x:
	if uint32(X) < uint32(Y) {
		goto y
	}
	ad = cY
z:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	d9 = base.B2i32(uint32(bi) < uint32(bj))
	if uint32(bi) < uint32(bj) {
		goto A
	}
	cZ = ad
B:
	eJ = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eJ
	if uint32(bi) < uint32(bj) {
		goto C
	}
	c0 = ac
D:
	eK = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eK
	c1 = l << 3
	ae = l2 + c1
	n = e + c1
	bk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ea = base.B2i32(uint32(bk) < uint32(bl))
	if uint32(bk) < uint32(bl) {
		goto E
	}
	c2 = 16
F:
	af = n + c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = n + base.B2i32(uint32(c3) < uint32(c4))<<3
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)))
	eb = base.B2i32(uint32(ag) < uint32(ah))
	if uint32(ag) < uint32(ah) {
		goto G
	}
	c5 = bm
H:
	eL = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = eL
	if uint32(bk) < uint32(bl) {
		goto I
	}
	c6 = 24
J:
	bn = n + c6
	ai = n + base.B2i32(uint32(c4) <= uint32(c3))<<3
	if uint32(ag) < uint32(ah) {
		goto K
	}
	c7 = af
L:
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	ec = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto M
	}
	al = c7
N:
	if uint32(aj) < uint32(ak) {
		goto O
	}
	c8 = ai
P:
	if uint32(ag) < uint32(ah) {
		goto Q
	}
	am = c8
R:
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	ed = base.B2i32(uint32(bo) < uint32(bp))
	if uint32(bo) < uint32(bp) {
		goto S
	}
	c9 = am
T:
	eM = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = eM
	if uint32(bo) < uint32(bp) {
		goto U
	}
	da = al
V:
	eN = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eN
	if uint32(aj) < uint32(ak) {
		goto W
	}
	db = bn
X:
	eO = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eO
	o = 4
c:
	dg = i - l
	if uint32(l) <= uint32(o) {
		goto Y
	}
	bq = o
	br = o << 3
Z:
	dh = bq << 3
	di = l2 + dh
	bE = *(*int64)(unsafe.Add(a, uint32(e+dh)))
	*(*int64)(unsafe.Add(a, uint32(di))) = bE
	ee = *(*int32)(unsafe.Add(a, uint32(di+-8)))
	dj = base.I32_wrap_i64(bE)
	if uint32(ee) <= uint32(dj) {
		goto aa
	}
	an = br
ab:
	bs = l2 + an
	eR = *(*int64)(unsafe.Add(a, uint32(bs+-8)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = eR
	if an != 8 {
		goto ac
	}
	dl = l2
ad:
	*(*int64)(unsafe.Add(a, uint32(dl))) = bE
aa:
	dm = bq + 1
	if dm != l {
		bq = dm
		br = br + 8
		goto Z
	}
Y:
	dn = l << 3
	H = l2 + dn
	if uint32(dg) <= uint32(o) {
		goto ae
	}
	bt = o << 3
	bu = o
	bv = 8
	bw = H
af:
	do = bu << 3
	dp = H + do
	bF = *(*int64)(unsafe.Add(a, uint32(e+dn+do)))
	*(*int64)(unsafe.Add(a, uint32(dp))) = bF
	eg = *(*int32)(unsafe.Add(a, uint32(dp+-8)))
	dq = base.I32_wrap_i64(bF)
	if uint32(eg) <= uint32(dq) {
		goto ag
	}
	bx = bw
	by = bv
ah:
	bz = bx + bt
	eS = *(*int64)(unsafe.Add(a, uint32(bz+-8)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = eS
	if bt != by {
		goto ai
	}
	ds = H
aj:
	*(*int64)(unsafe.Add(a, uint32(ds))) = bF
ag:
	dt = bu + 1
	if dt != dg {
		bu = dt
		bv = bv + -8
		bw = bw + 8
		goto af
	}
ae:
	du = -8
	dv = i<<3 + du
	ao = l2
	bA = e
	ap = H + du
	aq = l2 + dv
	bB = e + dv
	ar = H
	dw = l
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	ei = base.B2i32(uint32(bC) < uint32(bD))
	if uint32(bC) < uint32(bD) {
		goto al
	}
	dx = ao
am:
	eT = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = eT
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = *(*int32)(unsafe.Add(a, uint32(ap)))
	ej = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto an
	}
	dy = aq
ao:
	eU = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = eU
	dz = -8
	dA = bA + 8
	if uint32(as) < uint32(at) {
		goto ap
	}
	dB = 0
aq:
	dC = ap + dB
	if uint32(at) <= uint32(as) {
		goto ar
	}
	dD = 0
as:
	dE = aq + dD
	dF = 3
	r = ao + base.B2i32(uint32(bD) <= uint32(bC))<<(uint(dF)%32)
	au = ar + ei<<(uint(dF)%32)
	dG = dw + -1
	if dG != 0 {
		ao = r
		bA = dA
		ap = dC
		aq = dE
		bB = bB + dz
		ar = au
		dw = dG
		goto ak
	}
	av = dC + 8
	if i&1 == 0 {
		dJ = r
		dK = au
		goto at
	}
	ek = base.B2i32(uint32(r) < uint32(av))
	if uint32(r) < uint32(av) {
		goto au
	}
	dH = au
av:
	eV = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = eV
	dI = 3
	dJ = r + ek<<(uint(dI)%32)
	dK = au + base.B2i32(uint32(av) <= uint32(r))<<(uint(dI)%32)
at:
	if dJ != av {
		goto aw
	}
	if dK == dE+8 {
		goto a
	}
aw:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = x + 16
	return
h:
	I = l2 + -8
	d = l0
	b = l1
	J = l4
	ax = l5
d:
	if J != 0 {
		goto ax
	}
	Fn11216(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	d4 = m.G0
	k = d4 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19778828
	d5 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(d5)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19778748
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	V = 19778764
	d3 = m.G0
	c = d3 - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	aw = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(h) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	K = int32(uint32(b) >> 3)
	s = d + K*56
	t = d + K<<5
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(K) < 8 {
		aA = d
		aB = t
		aC = s
		goto aE
	}
	y = int32(uint32(K) >> 3)
	ay = y << 5
	az = y * 56
	dO = Fn11214(m, d, d+ay, d+az, y)
	a = m.M
	dP = Fn11214(m, t, t+ay, t+az, y)
	a = m.M
	dQ = Fn11214(m, s, s+ay, s+az, y)
	a = m.M
	aA = dO
	aB = dP
	aC = dQ
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = base.B2i32(uint32(bG) < uint32(bH))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bI^base.B2i32(uint32(bH) < uint32(bJ)) != 0 {
		goto aF
	}
	bK = aB
aG:
	if bI^base.B2i32(uint32(bG) < uint32(bJ)) != 0 {
		goto aH
	}
	bL = bK
aI:
	u = bL
aJ:
	aD = J + -1
	dR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dR
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bS = int32(uint32(u-d) >> 3)
	if ax == 0 {
		goto aK
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(f) <= uint32(dS) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aE = b << 3
	L = l2 + aE
	aF = 0
	N = d
	aG = L
	z = bS
aL:
	bT = z + -3
	if uint32(z) < uint32(bT) {
		goto aM
	}
	bU = bT
aN:
	bV = d + bU<<3
	if uint32(bV) <= uint32(N) {
		aK = aF
		O = N
		aL = aG
		goto aO
	}
	aH = aF
	p = N
	A = aG
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	dT = base.B2i32(uint32(bW) < uint32(f))
	if uint32(bW) < uint32(f) {
		goto aQ
	}
	bX = A + -8
aR:
	el = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bX+aH<<3))) = el
	bY = p + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	dU = base.B2i32(uint32(bZ) < uint32(f))
	if uint32(bZ) < uint32(f) {
		goto aS
	}
	b0 = A + -16
aT:
	b1 = aH + dT
	em = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(b0+b1<<3))) = em
	b2 = p + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dV = base.B2i32(uint32(b3) < uint32(f))
	if uint32(b3) < uint32(f) {
		goto aU
	}
	b4 = A + -24
aV:
	b5 = b1 + dU
	en = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b4+b5<<3))) = en
	aI = A + -32
	b6 = p + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	dW = base.B2i32(uint32(b7) < uint32(f))
	if uint32(b7) < uint32(f) {
		goto aW
	}
	b8 = aI
aX:
	b9 = b5 + dV
	eo = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b8+b9<<3))) = eo
	ca = b9 + dW
	aJ = p + 32
	if uint32(aJ) < uint32(bV) {
		aH = ca
		p = aJ
		A = aI
		goto aP
	}
	aK = ca
	O = aJ
	aL = aI
aO:
	cb = d + z<<3
	if uint32(cb) <= uint32(O) {
		g = aK
		aP = O
		cg = aL
		goto aY
	}
	aM = aK
	P = O
	cc = aL
aZ:
	aN = cc + -8
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	dX = base.B2i32(uint32(cd) < uint32(f))
	if uint32(cd) < uint32(f) {
		goto a0
	}
	ce = aN
a1:
	ep = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(ce+aM<<3))) = ep
	cf = aM + dX
	aO = P + 8
	if uint32(aO) < uint32(cb) {
		aM = cf
		P = aO
		cc = aN
		goto aZ
	}
	g = cf
	aP = aO
	cg = aN
aY:
	if z == b {
		goto a2
	}
	ch = cg + -8
	eq = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(ch+g<<3))) = eq
	aF = g
	N = aP + 8
	aG = ch
	z = b
	goto aL
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = base.B2i32(uint32(bM) < uint32(bN))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO^base.B2i32(uint32(bN) < uint32(bP)) != 0 {
		goto a3
	}
	bQ = t
a4:
	if bO^base.B2i32(uint32(bM) < uint32(bP)) != 0 {
		goto a5
	}
	bR = bQ
a6:
	u = bR
	goto aJ
aF:
	bK = aC
	goto aG
aH:
	bL = aA
	goto aI
a3:
	bQ = s
	goto a4
a5:
	bR = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aW = b << 3
	Q = l2 + aW
	R = d
	aX = Q
	aY = 0
	D = bS
a7:
	cn = D + -3
	if uint32(D) < uint32(cn) {
		goto a8
	}
	co = cn
a9:
	cp = d + co<<3
	if uint32(cp) <= uint32(R) {
		S = R
		a2 = aX
		a3 = aY
		goto ba
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	q = R
	E = aX
	aZ = aY
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	dY = base.B2i32(uint32(cq) <= uint32(j))
	if uint32(cq) <= uint32(j) {
		goto bc
	}
	cr = E + -8
bd:
	ew = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cr+aZ<<3))) = ew
	cs = q + 8
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	dZ = base.B2i32(uint32(ct) <= uint32(j))
	if uint32(ct) <= uint32(j) {
		goto be
	}
	cu = E + -16
bf:
	cv = aZ + dY
	ex = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = ex
	cw = q + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	d0 = base.B2i32(uint32(cx) <= uint32(j))
	if uint32(cx) <= uint32(j) {
		goto bg
	}
	cy = E + -24
bh:
	cz = cv + dZ
	ey = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cy+cz<<3))) = ey
	a0 = E + -32
	cA = q + 24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d1 = base.B2i32(uint32(cB) <= uint32(j))
	if uint32(cB) <= uint32(j) {
		goto bi
	}
	cC = a0
bj:
	cD = cz + d0
	ez = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(cC+cD<<3))) = ez
	cE = cD + d1
	a1 = q + 32
	if uint32(a1) < uint32(cp) {
		q = a1
		E = a0
		aZ = cE
		goto bb
	}
	S = a1
	a2 = a0
	a3 = cE
ba:
	cF = d + D<<3
	if uint32(cF) <= uint32(S) {
		a7 = S
		cL = a2
		h = a3
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	T = S
	cH = a2
	a4 = a3
bl:
	a5 = cH + -8
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	d2 = base.B2i32(uint32(cI) <= uint32(cG))
	if uint32(cI) <= uint32(cG) {
		goto bm
	}
	cJ = a5
bn:
	eA = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(cJ+a4<<3))) = eA
	cK = a4 + d2
	a6 = T + 8
	if uint32(a6) < uint32(cF) {
		T = a6
		cH = a5
		a4 = cK
		goto bl
	}
	a7 = a6
	cL = a5
	h = cK
bk:
	if D == b {
		goto bo
	}
	eB = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = eB
	R = a7 + 8
	aX = cL + -8
	aY = h + 1
	D = b
	goto a7
a2:
	B = g << 3
	if B == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, B)
bp:
	aQ = b - g
	if b == g {
		goto g
	}
	ci = aQ & 3
	if 4294967292 < uint32(g-b) {
		cj = 0
		goto bq
	}
	v = d + B
	C = 0
	aR = I + aE
br:
	er = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(v))) = er
	aS = 3
	es = *(*int64)(unsafe.Add(a, uint32(L+(C^536870910)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = es
	et = *(*int64)(unsafe.Add(a, uint32(L+(C^536870909)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(L+(C^536870908)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = eu
	aT = C + 4
	if aQ&-4 != aT {
		v = v + 32
		C = aT
		aR = aR + -32
		goto br
	}
	if ci == 0 {
		goto g
	}
	cj = aT
bq:
	ck = cj << 3
	aU = I + (aE - ck)
	aV = d + ck + B
	cl = ci
bs:
	ev = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = ev
	cm = cl + -1
	if cm != 0 {
		aU = aU + -8
		aV = aV + 8
		cl = cm
		goto bs
	}
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto ay
	}
	Fn11217(m, d+B, aQ, l2, l3, aD, x+8)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		J = aD
		goto d
	}
	e = d
	i = g
	goto b
aM:
	bU = 0
	goto aN
aQ:
	bX = l2
	goto aR
aS:
	b0 = l2
	goto aT
aU:
	b4 = l2
	goto aV
aW:
	b8 = l2
	goto aX
a0:
	ce = l2
	goto a1
bo:
	U = h << 3
	if U == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, U)
bt:
	if b == h {
		goto a
	}
	F = b - h
	cM = F & 3
	a8 = d + U
	if 4294967292 < uint32(h-b) {
		cN = 0
		goto bu
	}
	w = a8
	G = 0
	a9 = I + aW
bv:
	eC = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eC
	ba = 3
	eD = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870910)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870909)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870908)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+24))) = eF
	bb = G + 4
	if F&-4 != bb {
		w = w + 32
		G = bb
		a9 = a9 + -32
		goto bv
	}
	if cM == 0 {
		goto bw
	}
	cN = bb
bu:
	cO = cN << 3
	bc = I - cO + aW
	bd = d + cO + U
	cP = cM
bx:
	eG = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eG
	cQ = cP + -1
	if cQ != 0 {
		bc = bc + -8
		bd = bd + 8
		cP = cQ
		goto bx
	}
bw:
	if uint32(b) < uint32(h) {
		goto az
	}
	if uint32(F) < 33 {
		e = a8
		i = F
		goto b
	}
	d = a8
	b = F
	J = aD
	ax = 0
	goto d
a8:
	co = 0
	goto a9
bc:
	cr = l2
	goto bd
be:
	cu = l2
	goto bf
bg:
	cy = l2
	goto bh
bi:
	cC = l2
	goto bj
bm:
	cJ = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dM | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dL | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dd = 3
	de = l2 + i<<(uint(dd)%32)
	Fn11215(m, e, l2, de)
	a = m.M
	df = l << (uint(dd) % 32)
	Fn11215(m, e+df, l2+df, de+64)
	a = m.M
	o = 8
	goto c
j:
	eP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eP
	dc = l << 3
	eQ = *(*int64)(unsafe.Add(a, uint32(e+dc)))
	*(*int64)(unsafe.Add(a, uint32(l2+dc))) = eQ
	o = 1
	goto c
k:
	cR = 24
	goto l
m:
	cU = W
	goto n
o:
	cV = 16
	goto p
q:
	cW = Z
	goto r
s:
	cX = Z
	goto t
u:
	ac = bh
	goto v
w:
	cY = W
	goto x
y:
	ad = bg
	goto z
A:
	cZ = ac
	goto B
C:
	c0 = ad
	goto D
E:
	c2 = 24
	goto F
G:
	c5 = af
	goto H
I:
	c6 = 16
	goto J
K:
	c7 = ai
	goto L
M:
	al = bn
	goto N
O:
	c8 = af
	goto P
Q:
	am = bm
	goto R
S:
	c9 = al
	goto T
U:
	da = am
	goto V
W:
	db = ai
	goto X
by:
	dl = l2 + dk
	goto ad
ac:
	dk = an + -8
	ef = *(*int32)(unsafe.Add(a, uint32(bs+-16)))
	if uint32(dj) < uint32(ef) {
		an = dk
		goto ab
	}
	goto by
bz:
	ds = dr + bt
	goto aj
ai:
	dr = bx + -8
	eh = *(*int32)(unsafe.Add(a, uint32(bz+-16)))
	if uint32(dq) < uint32(eh) {
		bx = dr
		by = by + 8
		goto ah
	}
	goto bz
al:
	dx = ar
	goto am
an:
	dy = ap
	goto ao
ap:
	dB = dz
	goto aq
ar:
	dD = -8
	goto as
au:
	dH = r
	goto av
}
func Fn11219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bg, g, o, an, ao, ap, aq, ar, k, as, at, p, d, q, au, av int32
	var l, h, b, r, aw, bh, ax, D, ay, E, az, aA, F, aB, G, aC int32
	var aD, e, s, aE, H, I, J, K, aF, L, aG, aH, N, O, t, P int32
	var aI, aJ, aK, i, aL, aM, aN, Q, aO, aP, u, aQ, R, S, aR, n int32
	var T, v, bi, U, aS, c, f, w, j, aT, aU, V, bj, aV, W, X int32
	var aW, x, y, Y, z, Z, aa, bk, aX, ab, A, aY, aZ, a0, ac, a1 int32
	var ad, ae, af, ag, bl, a2, a3, ah, ai, aj, ak, B, a4, a5, al, a6 int32
	var a7, a8, am, C, a9, ba int32
	var bb, bc, bd, be, bm, bn, bo, bp, bq, br, bf, bs, bt int64
	_ = bj
	bg = m.G0
	g = bg - 336
	m.G0 = g
	bb = 4611686018427387904
	bc = base.I64_extend_i32_u(l1)
	bd = base.I64_div_u_s(bb, bc)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	an = base.I32_clz(l1|o) ^ 31
	ao = an - int32(uint32(an)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(o) % 32))
k:
	be = bd + base.I64_extend_i32_u(base.B2i32(bd*bc != bb))
	as = l0 + 16
	at = 0
	p = 1
	d = at
	q = at
l:
	au = 0
	av = base.B2i32(uint32(d) < uint32(l1))
	if av == au {
		R = au
		S = 1
		goto m
	}
	l = d << 3
	h = l0 + l
	b = l1 - d
	if uint32(b) < uint32(k) {
		goto c
	}
	if 2 <= uint32(b) {
		goto n
	}
	i = b
a:
	aL = 1
	u = i<<(uint(aL)%32) | aL
d:
	aQ = 1
	bf = base.I64_extend_i32_u(d)
	R = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(u)>>(uint(aQ)%32))+d)+bf)*be ^ (base.I64_extend_i32_u(d-int32(uint32(p)>>(uint(aQ)%32)))+bf)*be))
	S = u
m:
	if uint32(q) < 2 {
		a7 = p
		a8 = q
		goto e
	}
	aR = d << 3
	n = p
	T = q
o:
	v = T + -1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g+270+v))))
	if uint32(bi) < uint32(R) {
		a7 = n
		a8 = T
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+4+v<<2)))
	aS = 1
	c = int32(uint32(U) >> (uint(aS) % 32))
	f = int32(uint32(n) >> (uint(aS) % 32))
	w = c + f
	if uint32(l3) < uint32(w) {
		goto p
	}
	if (U|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (d-w)<<3
	if U&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aU = 1
	Fn11220(m, j+c<<3, f, l2, l3, base.I32_clz(f|aU)<<(uint(aU)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(f) {
		goto u
	}
	V = f
v:
	if uint32(l3) < uint32(V) {
		goto b
	}
	bj = base.B2i32(uint32(f) < uint32(c))
	aV = 3
	W = j + c<<(uint(aV)%32)
	X = V << (uint(aV) % 32)
	if X == 0 {
		goto w
	}
	if uint32(f) < uint32(c) {
		goto x
	}
	aW = j
y:
	base.MemoryCopy(m, l2, aW, X)
w:
	x = l2 + X
	if uint32(f) < uint32(c) {
		goto z
	}
	y = W
	Y = j
	z = l2
A:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		goto B
	}
	aX = z
C:
	bs = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = bs
	ab = Y + 8
	A = z + base.B2i32(uint32(aa) <= uint32(Z))<<3
	if A == x {
		aj = ab
		ak = x
		B = A
		goto f
	}
	aY = y + bk<<3
	if aY != l0+aR {
		y = aY
		Y = ab
		z = A
		goto A
	}
	aj = ab
	ak = x
	B = A
f:
	a4 = ak - B
	if a4 == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, B, a4)
b:
	a5 = 1
	al = w<<(uint(a5)%32) | a5
D:
	a6 = 1
	if uint32(a6) < uint32(v) {
		n = al
		T = v
		goto o
	}
	am = al
	C = a6
E:
	*(*uint8)(unsafe.Add(a, uint32(g+270+C))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(g+4+C<<2))) = am
	if av == 0 {
		goto g
	}
	a9 = 1
	p = S
	d = int32(uint32(S)>>(uint(a9)%32)) + d
	q = C + a9
	goto l
j:
	ap = l1 - int32(uint32(l1)>>1)
	aq = 64
	if uint32(ap) < uint32(aq) {
		goto F
	}
	ar = aq
G:
	k = ar
	goto k
F:
	ar = ap
	goto G
g:
	if am&1 != 0 {
		goto H
	}
	ba = 1
	Fn11220(m, l0, l1, l2, l3, base.I32_clz(l1|ba)<<(uint(ba)%32)^62, 0)
	a = m.M
H:
	m.G0 = g + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(b) {
		goto J
	}
	aM = b
K:
	u = aM << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = base.B2i32(uint32(r) < uint32(aw))
	if uint32(r) < uint32(aw) {
		goto L
	}
	ax = 2
	if b == ax {
		i = ax
		goto a
	}
	D = 2
	ay = r
	E = as + l
M:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(az) < uint32(ay) {
		e = D
		goto h
	}
	aA = D + 1
	if b != aA {
		D = aA
		ay = az
		E = E + 8
		goto M
	}
N:
	e = b
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bh == 0 {
		i = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		i = e
		goto a
	}
	aE = e << 3
	H = h + aE
	if s == 1 {
		O = H
		t = 0
		P = e
		goto i
	}
	I = 0
	J = l0 + aE
	K = l0
O:
	aF = J + l + -8
	bm = *(*int64)(unsafe.Add(a, uint32(aF)))
	L = K + l
	bn = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bn
	*(*int64)(unsafe.Add(a, uint32(L))) = bm
	aG = L + 8
	bo = *(*int64)(unsafe.Add(a, uint32(aG)))
	aH = H + (I^536870910)<<3
	bp = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = bp
	*(*int64)(unsafe.Add(a, uint32(aH))) = bo
	N = I + 2
	if s&2147483646 != N {
		I = N
		J = J + -16
		K = K + 16
		goto O
	}
	if s&1 == 0 {
		i = e
		goto a
	}
	O = H
	t = N
	P = e
i:
	aI = 3
	aJ = h + t<<(uint(aI)%32)
	bq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aK = O + (t^-1)<<(uint(aI)%32)
	br = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = br
	*(*int64)(unsafe.Add(a, uint32(aK))) = bq
	i = P
	goto a
P:
	O = h + 16
	t = 0
	P = 2
	goto i
L:
	if b == 2 {
		goto P
	}
	F = 2
	aB = r
	G = as + l
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aB) <= uint32(aC) {
		e = F
		goto h
	}
	aD = F + 1
	if b != aD {
		F = aD
		aB = aC
		G = G + 8
		goto Q
	}
	goto N
I:
	aN = 32
	if uint32(b) < uint32(aN) {
		goto R
	}
	Q = aN
S:
	aO = 0
	Fn11220(m, h, Q, l2, l3, aO, aO)
	a = m.M
	aP = 1
	u = Q<<(uint(aP)%32) | aP
	goto d
J:
	aM = k
	goto K
R:
	Q = b
	goto S
e:
	am = a7
	C = a8
	goto E
r:
	aT = 1
	Fn11220(m, j, c, l2, l3, base.I32_clz(c|aT)<<(uint(aT)%32)^62, 0)
	a = m.M
	goto s
q:
	al = w << 1
	goto D
u:
	V = c
	goto v
x:
	aW = W
	goto y
z:
	aZ = W
	a0 = x
	ac = l0 + -8 + aR
T:
	a1 = -8
	ad = aZ + a1
	ae = a0 + a1
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	bl = base.B2i32(uint32(af) < uint32(ag))
	if uint32(af) < uint32(ag) {
		goto U
	}
	a2 = ae
V:
	bt = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bt
	a3 = 3
	ah = ae + bl<<(uint(a3)%32)
	ai = ad + base.B2i32(uint32(ag) <= uint32(af))<<(uint(a3)%32)
	if ai == j {
		goto W
	}
	if ah != l2 {
		aZ = ai
		a0 = ah
		ac = ac + -8
		goto T
	}
W:
	aj = ai
	ak = ah
	B = l2
	goto f
B:
	aX = y
	goto C
U:
	a2 = ad
	goto V
	goto g
}
func Fn11220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dN, x, I, d, b, J, ax, K, s, t, y, ay, az, dO, dP, dQ int32
	var aA, aB, aC, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, u int32
	var aD, dR, f, bS, dS, aE, L, aF, N, aG, z, bT, bU, bV, aH, p int32
	var A, bW, dT, bX, bY, bZ, dU, b0, b1, b2, b3, dV, b4, b5, aI, b6 int32
	var b7, dW, b8, b9, ca, aJ, aK, O, aL, cb, aM, P, cc, aN, cd, dX int32
	var ce, cf, aO, g, aP, cg, ch, B, aQ, ci, v, C, aR, aS, aT, cj int32
	var ck, aU, aV, cl, cm, aW, Q, R, aX, aY, D, cn, co, cp, j, q int32
	var E, aZ, cq, dY, cr, cs, ct, dZ, cu, cv, cw, cx, d0, cy, cz, a0 int32
	var cA, cB, d1, cC, cD, cE, a1, S, a2, a3, cF, cG, T, cH, a4, a5 int32
	var cI, d2, cJ, cK, a6, a7, cL, h, U, F, cM, a8, w, G, a9, ba int32
	var bb, cN, cO, bc, bd, cP, cQ, V, d3, c, d4, k, d5, e, i, l int32
	var be, bf, d6, cR, W, cS, cT, bg, X, Y, d7, cU, Z, cV, bh, aa int32
	var ab, d8, cW, cX, ac, cY, ad, bi, bj, d9, cZ, c0, c1, ae, n, bk int32
	var bl, ea, c2, af, c3, c4, bm, ag, ah, eb, c5, c6, bn, ai, c7, aj int32
	var ak, ec, al, c8, am, bo, bp, ed, c9, da, db, dc, dd, de, df, o int32
	var dg, bq, br, dh, di, ee, dj, an, bs, dk, ef, dl, dm, dn, H, bt int32
	var bu, bv, bw, do, dp, eg, dq, bx, by, bz, dr, eh, ds, dt, du, dv int32
	var ao, bA, ap, aq, bB, ar, dw, bC, bD, ei, dx, as, at, ej, dy, dz int32
	var dA, dB, dC, dD, dE, dF, r, au, dG, av, ek, dH, dI, dJ, dK int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, aw, dL, dM, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, bE, eR, bF, eS, eT, eU, eV int64
	_, _, _, _, _, _, _, _, _ = d6, d7, d8, d9, ea, eb, ec, ed, ej
	dN = m.G0
	x = dN - 16
	m.G0 = x
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d6 = base.B2i32(uint32(be) < uint32(bf))
	if uint32(be) < uint32(bf) {
		goto k
	}
	cR = 16
l:
	W = e + cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = e + base.B2i32(uint32(cS) < uint32(cT))<<3
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	d7 = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		goto m
	}
	cU = bg
n:
	eH = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eH
	Z = e + base.B2i32(uint32(cT) <= uint32(cS))<<3
	if uint32(be) < uint32(bf) {
		goto o
	}
	cV = 24
p:
	bh = e + cV
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	d8 = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto q
	}
	cW = bh
r:
	eI = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eI
	if uint32(X) < uint32(Y) {
		goto s
	}
	cX = W
t:
	if uint32(aa) < uint32(ab) {
		goto u
	}
	ac = cX
v:
	if uint32(aa) < uint32(ab) {
		goto w
	}
	cY = Z
x:
	if uint32(X) < uint32(Y) {
		goto y
	}
	ad = cY
z:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	d9 = base.B2i32(uint32(bi) < uint32(bj))
	if uint32(bi) < uint32(bj) {
		goto A
	}
	cZ = ad
B:
	eJ = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eJ
	if uint32(bi) < uint32(bj) {
		goto C
	}
	c0 = ac
D:
	eK = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = eK
	c1 = l << 3
	ae = l2 + c1
	n = e + c1
	bk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ea = base.B2i32(uint32(bk) < uint32(bl))
	if uint32(bk) < uint32(bl) {
		goto E
	}
	c2 = 16
F:
	af = n + c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = n + base.B2i32(uint32(c3) < uint32(c4))<<3
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)))
	eb = base.B2i32(uint32(ag) < uint32(ah))
	if uint32(ag) < uint32(ah) {
		goto G
	}
	c5 = bm
H:
	eL = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = eL
	if uint32(bk) < uint32(bl) {
		goto I
	}
	c6 = 24
J:
	bn = n + c6
	ai = n + base.B2i32(uint32(c4) <= uint32(c3))<<3
	if uint32(ag) < uint32(ah) {
		goto K
	}
	c7 = af
L:
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	ec = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto M
	}
	al = c7
N:
	if uint32(aj) < uint32(ak) {
		goto O
	}
	c8 = ai
P:
	if uint32(ag) < uint32(ah) {
		goto Q
	}
	am = c8
R:
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	ed = base.B2i32(uint32(bo) < uint32(bp))
	if uint32(bo) < uint32(bp) {
		goto S
	}
	c9 = am
T:
	eM = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = eM
	if uint32(bo) < uint32(bp) {
		goto U
	}
	da = al
V:
	eN = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eN
	if uint32(aj) < uint32(ak) {
		goto W
	}
	db = bn
X:
	eO = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eO
	o = 4
c:
	dg = i - l
	if uint32(l) <= uint32(o) {
		goto Y
	}
	bq = o
	br = o << 3
Z:
	dh = bq << 3
	di = l2 + dh
	bE = *(*int64)(unsafe.Add(a, uint32(e+dh)))
	*(*int64)(unsafe.Add(a, uint32(di))) = bE
	ee = *(*int32)(unsafe.Add(a, uint32(di+-8)))
	dj = base.I32_wrap_i64(bE)
	if uint32(ee) <= uint32(dj) {
		goto aa
	}
	an = br
ab:
	bs = l2 + an
	eR = *(*int64)(unsafe.Add(a, uint32(bs+-8)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = eR
	if an != 8 {
		goto ac
	}
	dl = l2
ad:
	*(*int64)(unsafe.Add(a, uint32(dl))) = bE
aa:
	dm = bq + 1
	if dm != l {
		bq = dm
		br = br + 8
		goto Z
	}
Y:
	dn = l << 3
	H = l2 + dn
	if uint32(dg) <= uint32(o) {
		goto ae
	}
	bt = o << 3
	bu = o
	bv = 8
	bw = H
af:
	do = bu << 3
	dp = H + do
	bF = *(*int64)(unsafe.Add(a, uint32(e+dn+do)))
	*(*int64)(unsafe.Add(a, uint32(dp))) = bF
	eg = *(*int32)(unsafe.Add(a, uint32(dp+-8)))
	dq = base.I32_wrap_i64(bF)
	if uint32(eg) <= uint32(dq) {
		goto ag
	}
	bx = bw
	by = bv
ah:
	bz = bx + bt
	eS = *(*int64)(unsafe.Add(a, uint32(bz+-8)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = eS
	if bt != by {
		goto ai
	}
	ds = H
aj:
	*(*int64)(unsafe.Add(a, uint32(ds))) = bF
ag:
	dt = bu + 1
	if dt != dg {
		bu = dt
		bv = bv + -8
		bw = bw + 8
		goto af
	}
ae:
	du = -8
	dv = i<<3 + du
	ao = l2
	bA = e
	ap = H + du
	aq = l2 + dv
	bB = e + dv
	ar = H
	dw = l
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	ei = base.B2i32(uint32(bC) < uint32(bD))
	if uint32(bC) < uint32(bD) {
		goto al
	}
	dx = ao
am:
	eT = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = eT
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = *(*int32)(unsafe.Add(a, uint32(ap)))
	ej = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto an
	}
	dy = aq
ao:
	eU = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = eU
	dz = -8
	dA = bA + 8
	if uint32(as) < uint32(at) {
		goto ap
	}
	dB = 0
aq:
	dC = ap + dB
	if uint32(at) <= uint32(as) {
		goto ar
	}
	dD = 0
as:
	dE = aq + dD
	dF = 3
	r = ao + base.B2i32(uint32(bD) <= uint32(bC))<<(uint(dF)%32)
	au = ar + ei<<(uint(dF)%32)
	dG = dw + -1
	if dG != 0 {
		ao = r
		bA = dA
		ap = dC
		aq = dE
		bB = bB + dz
		ar = au
		dw = dG
		goto ak
	}
	av = dC + 8
	if i&1 == 0 {
		dJ = r
		dK = au
		goto at
	}
	ek = base.B2i32(uint32(r) < uint32(av))
	if uint32(r) < uint32(av) {
		goto au
	}
	dH = au
av:
	eV = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = eV
	dI = 3
	dJ = r + ek<<(uint(dI)%32)
	dK = au + base.B2i32(uint32(av) <= uint32(r))<<(uint(dI)%32)
at:
	if dJ != av {
		goto aw
	}
	if dK == dE+8 {
		goto a
	}
aw:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = x + 16
	return
h:
	I = l2 + -8
	d = l0
	b = l1
	J = l4
	ax = l5
d:
	if J != 0 {
		goto ax
	}
	Fn11219(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	d4 = m.G0
	k = d4 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19778828
	d5 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(d5)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19778748
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	V = 19778764
	d3 = m.G0
	c = d3 - 32
	m.G0 = c
	if uint32(b) < uint32(h) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	aw = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(h) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	K = int32(uint32(b) >> 3)
	s = d + K*56
	t = d + K<<5
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(K) < 8 {
		aA = d
		aB = t
		aC = s
		goto aE
	}
	y = int32(uint32(K) >> 3)
	ay = y << 5
	az = y * 56
	dO = Fn11214(m, d, d+ay, d+az, y)
	a = m.M
	dP = Fn11214(m, t, t+ay, t+az, y)
	a = m.M
	dQ = Fn11214(m, s, s+ay, s+az, y)
	a = m.M
	aA = dO
	aB = dP
	aC = dQ
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = base.B2i32(uint32(bG) < uint32(bH))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bI^base.B2i32(uint32(bH) < uint32(bJ)) != 0 {
		goto aF
	}
	bK = aB
aG:
	if bI^base.B2i32(uint32(bG) < uint32(bJ)) != 0 {
		goto aH
	}
	bL = bK
aI:
	u = bL
aJ:
	aD = J + -1
	dR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dR
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bS = int32(uint32(u-d) >> 3)
	if ax == 0 {
		goto aK
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(f) <= uint32(dS) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aE = b << 3
	L = l2 + aE
	aF = 0
	N = d
	aG = L
	z = bS
aL:
	bT = z + -3
	if uint32(z) < uint32(bT) {
		goto aM
	}
	bU = bT
aN:
	bV = d + bU<<3
	if uint32(bV) <= uint32(N) {
		aK = aF
		O = N
		aL = aG
		goto aO
	}
	aH = aF
	p = N
	A = aG
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	dT = base.B2i32(uint32(bW) < uint32(f))
	if uint32(bW) < uint32(f) {
		goto aQ
	}
	bX = A + -8
aR:
	el = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bX+aH<<3))) = el
	bY = p + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	dU = base.B2i32(uint32(bZ) < uint32(f))
	if uint32(bZ) < uint32(f) {
		goto aS
	}
	b0 = A + -16
aT:
	b1 = aH + dT
	em = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(b0+b1<<3))) = em
	b2 = p + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dV = base.B2i32(uint32(b3) < uint32(f))
	if uint32(b3) < uint32(f) {
		goto aU
	}
	b4 = A + -24
aV:
	b5 = b1 + dU
	en = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b4+b5<<3))) = en
	aI = A + -32
	b6 = p + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	dW = base.B2i32(uint32(b7) < uint32(f))
	if uint32(b7) < uint32(f) {
		goto aW
	}
	b8 = aI
aX:
	b9 = b5 + dV
	eo = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b8+b9<<3))) = eo
	ca = b9 + dW
	aJ = p + 32
	if uint32(aJ) < uint32(bV) {
		aH = ca
		p = aJ
		A = aI
		goto aP
	}
	aK = ca
	O = aJ
	aL = aI
aO:
	cb = d + z<<3
	if uint32(cb) <= uint32(O) {
		g = aK
		aP = O
		cg = aL
		goto aY
	}
	aM = aK
	P = O
	cc = aL
aZ:
	aN = cc + -8
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	dX = base.B2i32(uint32(cd) < uint32(f))
	if uint32(cd) < uint32(f) {
		goto a0
	}
	ce = aN
a1:
	ep = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(ce+aM<<3))) = ep
	cf = aM + dX
	aO = P + 8
	if uint32(aO) < uint32(cb) {
		aM = cf
		P = aO
		cc = aN
		goto aZ
	}
	g = cf
	aP = aO
	cg = aN
aY:
	if z == b {
		goto a2
	}
	ch = cg + -8
	eq = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(ch+g<<3))) = eq
	aF = g
	N = aP + 8
	aG = ch
	z = b
	goto aL
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = base.B2i32(uint32(bM) < uint32(bN))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO^base.B2i32(uint32(bN) < uint32(bP)) != 0 {
		goto a3
	}
	bQ = t
a4:
	if bO^base.B2i32(uint32(bM) < uint32(bP)) != 0 {
		goto a5
	}
	bR = bQ
a6:
	u = bR
	goto aJ
aF:
	bK = aC
	goto aG
aH:
	bL = aA
	goto aI
a3:
	bQ = s
	goto a4
a5:
	bR = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	aW = b << 3
	Q = l2 + aW
	R = d
	aX = Q
	aY = 0
	D = bS
a7:
	cn = D + -3
	if uint32(D) < uint32(cn) {
		goto a8
	}
	co = cn
a9:
	cp = d + co<<3
	if uint32(cp) <= uint32(R) {
		S = R
		a2 = aX
		a3 = aY
		goto ba
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	q = R
	E = aX
	aZ = aY
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	dY = base.B2i32(uint32(cq) <= uint32(j))
	if uint32(cq) <= uint32(j) {
		goto bc
	}
	cr = E + -8
bd:
	ew = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cr+aZ<<3))) = ew
	cs = q + 8
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	dZ = base.B2i32(uint32(ct) <= uint32(j))
	if uint32(ct) <= uint32(j) {
		goto be
	}
	cu = E + -16
bf:
	cv = aZ + dY
	ex = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(cu+cv<<3))) = ex
	cw = q + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	d0 = base.B2i32(uint32(cx) <= uint32(j))
	if uint32(cx) <= uint32(j) {
		goto bg
	}
	cy = E + -24
bh:
	cz = cv + dZ
	ey = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cy+cz<<3))) = ey
	a0 = E + -32
	cA = q + 24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d1 = base.B2i32(uint32(cB) <= uint32(j))
	if uint32(cB) <= uint32(j) {
		goto bi
	}
	cC = a0
bj:
	cD = cz + d0
	ez = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(cC+cD<<3))) = ez
	cE = cD + d1
	a1 = q + 32
	if uint32(a1) < uint32(cp) {
		q = a1
		E = a0
		aZ = cE
		goto bb
	}
	S = a1
	a2 = a0
	a3 = cE
ba:
	cF = d + D<<3
	if uint32(cF) <= uint32(S) {
		a7 = S
		cL = a2
		h = a3
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	T = S
	cH = a2
	a4 = a3
bl:
	a5 = cH + -8
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	d2 = base.B2i32(uint32(cI) <= uint32(cG))
	if uint32(cI) <= uint32(cG) {
		goto bm
	}
	cJ = a5
bn:
	eA = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(cJ+a4<<3))) = eA
	cK = a4 + d2
	a6 = T + 8
	if uint32(a6) < uint32(cF) {
		T = a6
		cH = a5
		a4 = cK
		goto bl
	}
	a7 = a6
	cL = a5
	h = cK
bk:
	if D == b {
		goto bo
	}
	eB = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = eB
	R = a7 + 8
	aX = cL + -8
	aY = h + 1
	D = b
	goto a7
a2:
	B = g << 3
	if B == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, B)
bp:
	aQ = b - g
	if b == g {
		goto g
	}
	ci = aQ & 3
	if 4294967292 < uint32(g-b) {
		cj = 0
		goto bq
	}
	v = d + B
	C = 0
	aR = I + aE
br:
	er = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(v))) = er
	aS = 3
	es = *(*int64)(unsafe.Add(a, uint32(L+(C^536870910)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = es
	et = *(*int64)(unsafe.Add(a, uint32(L+(C^536870909)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(L+(C^536870908)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = eu
	aT = C + 4
	if aQ&-4 != aT {
		v = v + 32
		C = aT
		aR = aR + -32
		goto br
	}
	if ci == 0 {
		goto g
	}
	cj = aT
bq:
	ck = cj << 3
	aU = I + (aE - ck)
	aV = d + ck + B
	cl = ci
bs:
	ev = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = ev
	cm = cl + -1
	if cm != 0 {
		aU = aU + -8
		aV = aV + 8
		cl = cm
		goto bs
	}
g:
	if g == 0 {
		goto f
	}
	if uint32(b) < uint32(g) {
		goto ay
	}
	Fn11220(m, d+B, aQ, l2, l3, aD, x+8)
	a = m.M
	if 33 <= uint32(g) {
		b = g
		J = aD
		goto d
	}
	e = d
	i = g
	goto b
aM:
	bU = 0
	goto aN
aQ:
	bX = l2
	goto aR
aS:
	b0 = l2
	goto aT
aU:
	b4 = l2
	goto aV
aW:
	b8 = l2
	goto aX
a0:
	ce = l2
	goto a1
bo:
	U = h << 3
	if U == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, U)
bt:
	if b == h {
		goto a
	}
	F = b - h
	cM = F & 3
	a8 = d + U
	if 4294967292 < uint32(h-b) {
		cN = 0
		goto bu
	}
	w = a8
	G = 0
	a9 = I + aW
bv:
	eC = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eC
	ba = 3
	eD = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870910)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870909)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(Q+(G^536870908)<<(uint(ba)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+24))) = eF
	bb = G + 4
	if F&-4 != bb {
		w = w + 32
		G = bb
		a9 = a9 + -32
		goto bv
	}
	if cM == 0 {
		goto bw
	}
	cN = bb
bu:
	cO = cN << 3
	bc = I - cO + aW
	bd = d + cO + U
	cP = cM
bx:
	eG = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eG
	cQ = cP + -1
	if cQ != 0 {
		bc = bc + -8
		bd = bd + 8
		cP = cQ
		goto bx
	}
bw:
	if uint32(b) < uint32(h) {
		goto az
	}
	if uint32(F) < 33 {
		e = a8
		i = F
		goto b
	}
	d = a8
	b = F
	J = aD
	ax = 0
	goto d
a8:
	co = 0
	goto a9
bc:
	cr = l2
	goto bd
be:
	cu = l2
	goto bf
bg:
	cy = l2
	goto bh
bi:
	cC = l2
	goto bj
bm:
	cJ = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dM | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	dL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dL | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dd = 3
	de = l2 + i<<(uint(dd)%32)
	Fn11215(m, e, l2, de)
	a = m.M
	df = l << (uint(dd) % 32)
	Fn11215(m, e+df, l2+df, de+64)
	a = m.M
	o = 8
	goto c
j:
	eP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eP
	dc = l << 3
	eQ = *(*int64)(unsafe.Add(a, uint32(e+dc)))
	*(*int64)(unsafe.Add(a, uint32(l2+dc))) = eQ
	o = 1
	goto c
k:
	cR = 24
	goto l
m:
	cU = W
	goto n
o:
	cV = 16
	goto p
q:
	cW = Z
	goto r
s:
	cX = Z
	goto t
u:
	ac = bh
	goto v
w:
	cY = W
	goto x
y:
	ad = bg
	goto z
A:
	cZ = ac
	goto B
C:
	c0 = ad
	goto D
E:
	c2 = 24
	goto F
G:
	c5 = af
	goto H
I:
	c6 = 16
	goto J
K:
	c7 = ai
	goto L
M:
	al = bn
	goto N
O:
	c8 = af
	goto P
Q:
	am = bm
	goto R
S:
	c9 = al
	goto T
U:
	da = am
	goto V
W:
	db = ai
	goto X
by:
	dl = l2 + dk
	goto ad
ac:
	dk = an + -8
	ef = *(*int32)(unsafe.Add(a, uint32(bs+-16)))
	if uint32(dj) < uint32(ef) {
		an = dk
		goto ab
	}
	goto by
bz:
	ds = dr + bt
	goto aj
ai:
	dr = bx + -8
	eh = *(*int32)(unsafe.Add(a, uint32(bz+-16)))
	if uint32(dq) < uint32(eh) {
		bx = dr
		by = by + 8
		goto ah
	}
	goto bz
al:
	dx = ar
	goto am
an:
	dy = ap
	goto ao
ap:
	dB = dz
	goto aq
ar:
	dD = -8
	goto as
au:
	dH = r
	goto av
}
func Fn11247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var co, eL, b, cp, d, bi, bj, h, C, v, cq, cr, cs, ct, cu, W int32
	var w, X, eM, eN, as, eO, bk, l, cv, g, e, cw, cx, at, cy, cz int32
	var Y, au, eP, cA, cB, n, av, k, eQ, s, aw, x, Z, eR, bl, bm int32
	var D, eS, bn, eT, bo, eU, bp, eV, bq, eW, br, eX, bs, eY, cC, cD int32
	var o, p, eZ, e0, e1, e2, e3, ax, e4, c, e5, aa, cE, ay, cF, cG int32
	var ab, az, e6, cH, cI, aA, bt, cJ, q, E, r, aB, aC, cK, cL, aD int32
	var e7, aE, F, aF, e8, cM, cN, bu, bv, cO, aG, y, cP, cQ, cR, cS int32
	var cT, aH, aI, ac, aJ, e9, cU, aK, aL, aM, cV, aN, fa, cW, z, cX int32
	var cY, cZ, aO, aP, fb, A, fc, fd, fe, ff, fg, fh, fi, fj, aQ, aR int32
	var aS, G, H, aT, bw, fk, bx, by, aU, c0, aV, fl, c1, I, ad, bz int32
	var aW, c2, c3, c4, bA, J, aX, bB, bC, bD, fm, aY, ae, af, t, c5 int32
	var c6, c7, K, L, fn, c8, bE, c9, da, db, dc, fo, bF, ag, B, fp int32
	var dd, de, aZ, df, dg, bG, bH, bI, bJ, bK, dh, di, dj, dk, fq, bL int32
	var dl, dm, dn, a0, fr, fs, ft, fu, fv, u, fw, fx, bM, fy, bN, fz int32
	var do, dp, a1, a2, dq, dr, ds, bO, N, bP, dt, du, ah, fA, ai, dv int32
	var dw, dx, aj, ak, al, O, f, bQ, P, bR, a3, dy, bS, bT, bU, bV int32
	var bW, dz, dA, dB, dC, fB, bX, dD, dE, dF, a4, fC, fD, fE, fF, fG int32
	var am, dG, dH, fH, dI, dJ int32
	var dK, fI, fJ, dL, fK, fL, an, dM, a5, fM, bY float64
	var dN, bZ, dO, b0, dP, dQ, dR, a6, b1, dS, ao, fN, fO, fP, fQ, a7 int64
	var dT, dU, b2, dV, b3, dW, dX, dY, a8, b4, dZ, b5, b6, a9, ap, b7 int64
	var b8, b9, ba, ca, d0, d1, cb, d2, d3, cc, d4, cd, d5, d6, fR, fS int64
	var fT, Q, R, ce, cf, bb, bc, d7, cg, d8, d9, ea, aq, eb, ch, ar int64
	var i, j, ec, ci, S, ed, ee, bd, ef, eg, eh, ei, ej, fU, ek, be int64
	var fV, el, cj, em, T, U, en, eo, bf, ep, eq, er, es, et, ck, eu int64
	var fW, cl, ev, V, ew, ex, bg, ey, ez, eA, eB, eC, fX, cm, eD, fY int64
	var cn, eE, fZ, eF, bh, eG, eH, eI, f0, eJ, eK int64
	_, _, _, _ = eM, eR, eY, fz
	co = 0
	dK = float64(0)
	dN = 0
	eL = m.G0
	b = eL - 144
	m.G0 = b
	cp = 6
	if l2 != 0 {
		goto Q
	}
	O = l0
	f = b
	bQ = cp
	P = 0
	bR = co
	bY = dK
v:
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = bR
	*(*float64)(unsafe.Add(a, uint32(f)+92)) = bY
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = bQ
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = P
	if uint32(P) < uint32(l2) {
		goto R
	}
	a3 = l2
S:
	dy = 1
	bS = l1
	bT = l2
	bU = co
	bV = dy
	bW = 0
T:
	if bT != 0 {
		goto U
	}
	dz = a3 - bW
	if uint32(a3) < uint32(dz) {
		goto V
	}
	dA = dz
W:
	dE = dA
	dF = bV
X:
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = dE
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = dF
	eI = 32
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_extend_i32_u(int32(4743))<<(uint(eI)%64) | base.I64_extend_i32_u(f+72)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = base.I64_extend_i32_u(int32(4940))<<(uint(eI)%64) | base.I64_extend_i32_u(f+88)
	Fn8591(m, f+128, 16778238, f+48)
	a = m.M
	a4 = Fn12723(m, 12)
	a = m.M
	if a4 == 0 {
		goto Y
	}
	fC = *(*int32)(unsafe.Add(a, uint32(f)+136))
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = fC
	f0 = *(*int64)(unsafe.Add(a, uint32(f)+128))
	*(*int64)(unsafe.Add(a, uint32(a4))) = f0
	fD = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch fD + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
j:
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = eJ
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 1
	am = O
	dG = a4
	dH = f
ab:
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+36)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = 19759632
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = dG
	dI = am
	dJ = dH
	eK = 1
ac:
	*(*int64)(unsafe.Add(a, uint32(dI))) = eK
	m.G0 = dJ + 144
	return
Q:
	d = 0
	bi = l2 + -1
	bj = l2
	h = l1
ad:
	C = l1 + d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cq = v + -9
	if 23 < uint32(cq) {
		goto w
	}
	if int32(1)<<(uint(cq)%32)&8388627 == 0 {
		goto w
	}
	cr = -1
	cs = 1
	ct = h + cs
	cu = d + cs
	if cu != l2 {
		d = cu
		bi = bi + cr
		bj = bj + cr
		h = ct
		goto ad
	}
	O = l0
	f = b
	bQ = cp
	P = l2
	bR = ct
	bY = dK
	goto v
w:
	if v == 45 {
		goto ae
	}
	if v != 78 {
		bk = v
		l = d
		cv = 1
		goto x
	}
	W = d + 3
	w = d + 1
	X = d + 2
	eM = base.B2i32(uint32(l2) <= uint32(X))
	if uint32(l2) <= uint32(X) {
		goto k
	}
	if uint32(W) < uint32(w) {
		goto k
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(l1+w))))
	if eN != 20065 {
		goto k
	}
	ag = W
	a5 = math.Float64frombits(uint64(0x7ff8000000000000))
l:
	if uint32(l2) <= uint32(ag) {
		goto af
	}
	B = ag
ag:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	dd = fp + -9
	if 23 < uint32(dd) {
		goto y
	}
	if int32(1)<<(uint(dd)%32)&8388627 == 0 {
		goto y
	}
	de = B + 1
	if l2 != de {
		B = de
		goto ag
	}
af:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = a5
	dI = l0
	dJ = b
	eK = 0
	goto ac
e:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+88))
	O = l0
	f = b
	bQ = aj
	P = ak
	bR = al
	bY = fM
	goto v
z:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	aj = dv
	ak = dx
	al = dw
	goto e
A:
	switch v + -34 {
	case 0:
		goto ah
	default:
		ai = 11
	case 11, 39, 44:
		dv = bO
		dw = N
		dx = dt
		eH = eG
		goto z
	case 57:
		goto ai
	case 68, 82:
		ah = 1
		goto f
	case 76:
		goto aj
	case 89:
		goto ak
	}
al:
	switch bO + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
		aj = ai
		ak = d
		al = N
		goto e
	}
B:
	bO = dq
	N = dr
	bP = base.I32_wrap_i64(bh)
	dt = ds
	du = base.I32_wrap_i64(int64(uint64(bh) >> 32))
	eG = bh
	goto A
k:
	if uint32(w) < uint32(l2) {
		goto ao
	}
	bM = w
ap:
	if uint32(w) < uint32(l2) {
		goto aq
	}
	a1 = 6
	a2 = bM
m:
	dq = a1
	dr = W
	ds = a2
	bh = base.I64_extend_i32_u(W)
	goto B
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(fx)
	am = l0
	dG = a0
	dH = b
	goto ab
C:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn12726(m, fw)
	a = m.M
	goto h
ar:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fv = m.G0
	u = fv - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 651
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bE
	eF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = eF | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = eF | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 20102344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if uint32((bk+-48)&255) < 10 {
		goto at
	}
	if bk&255 == 73 {
		goto au
	}
	aQ = 13
	aR = h
	aS = l
	Q = dN
D:
	if uint32((v+-48)&255) < 10 {
		dv = aQ
		dw = aR
		dx = aS
		eH = Q
		goto z
	}
	bO = aQ
	N = aR
	bP = base.I32_wrap_i64(Q)
	dt = aS
	du = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	eG = Q
	goto A
ae:
	as = d + 1
	if !(uint32(as) < uint32(l2)) {
		dq = 6
		dr = h
		ds = as
		bh = dN
		goto B
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+as))))
	bk = eO
	l = as
	cv = 0
	goto x
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+121)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	if j <= -23 {
		K = t
		goto c
	}
	if 37 < j {
		K = t
		goto c
	}
	if 9007199254740992 < uint64(i) {
		K = t
		goto c
	}
	if t != 0 {
		K = t
		goto c
	}
	if j < 23 {
		goto av
	}
	c5 = b + 32
	ec = 0
	ci = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)<<3)+uint32(_consts[45])))
	S = 32
	ed = int64(uint64(ci) >> (uint(S) % 64))
	ee = int64(uint64(i) >> (uint(S) % 64))
	bd = 4294967295
	ef = ci & bd
	eg = i & bd
	eh = ef * eg
	ei = int64(uint64(eh)>>(uint(S)%64)) + ef*ee
	ej = ei&bd + ed*eg
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = ec*i + ec*ci + ed*ee + int64(uint64(ei)>>(uint(S)%64)) + int64(uint64(ej)>>(uint(S)%64))
	*(*int64)(unsafe.Add(a, uint32(c5))) = ej<<(uint(S)%64) | eh&bd
	c6 = 0
	fU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if fU != 0 {
		K = c6
		goto c
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if 9007199254740992 < uint64(ek) {
		K = c6
		goto c
	}
	an = base.F64_mul(base.F64_convert_i64_u(ek), float64(1e+22))
o:
	if g != 0 {
		goto aw
	}
	dM = an
ax:
	ag = bv + d
	a5 = dM
	goto l
g:
	if uint32(k) <= uint32(G) {
		aU = H
		bb = R
		goto E
	}
	aT = G
	bw = H
	ce = R
ay:
	if bw != 0 {
		goto az
	}
	ae = aT
	af = k
	ar = ce
i:
	t = 1
	i = ar
	j = base.I64_extend_i32_u(af) - base.I64_extend_i32_u(ae) + ca
	goto n
a:
	aP = b + 48
	fb = m.G0
	A = fb - 32
	m.G0 = A
	if uint32(l2) <= uint32(d) {
		goto aA
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	Fn11270(m, A+12, l1, l2, d, fc, 1)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if fd != -1 {
		goto aB
	}
	Fn8594(m, 19760144, 207, 19760248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(e) <= uint32(n) {
		goto G
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
	if e5 != 46 {
		goto G
	}
	aa = n + 1
	if 8 <= uint32(e-aa) {
		goto aC
	}
	ab = aa
	a8 = ao
H:
	if uint32(e) <= uint32(ab) {
		aA = ab
		b5 = a8
		goto I
	}
	az = ab
	b4 = a8
aD:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+az))))
	cH = e6 + -48
	if 9 < uint32(cH&255) {
		aA = az
		b5 = b4
		goto I
	}
	dZ = b4*10 + base.I64_extend_i32_u(cH)&255
	cI = az + 1
	if uint32(cI) < uint32(e) {
		az = cI
		b4 = dZ
		goto aD
	}
	aA = e
	b5 = dZ
I:
	bt = aA - aa
	if bt == 0 {
		goto a
	}
	q = aA
	b6 = b5
	a9 = 0 - base.I64_extend_i32_u(bt)
	E = C + aa
	r = bt
aE:
	aB = r + k
	if uint32(e) <= uint32(q) {
		goto aF
	}
	if q == 0 {
		goto a
	}
	if aB == 0 {
		goto a
	}
	aC = 0
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(C+q))))
	if uint32((cK+-65)&255) < 26 {
		goto aG
	}
	cL = aC
aH:
	if (cL|cK)&255 == 101 {
		goto aI
	}
	bv = q
	ba = a9
	ca = 0
J:
	cO = 0
	if uint32(aB) < 20 {
		t = cO
		i = b6
		j = ba
		goto n
	}
	aG = aB + -19
	y = g
aJ:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h+y))))
	if cP != 48 {
		goto aK
	}
	cQ = y + 1
	if uint32(cQ) < uint32(e) {
		y = cQ
		goto aJ
	}
	cR = aG - cw
	if uint32(aG) < uint32(cR) {
		goto aL
	}
	cS = cR
aM:
	aK = e
	aL = cS
	aM = e
p:
	if uint32(aL) <= uint32(aK-aM) {
		t = cO
		i = b6
		j = ba
		goto n
	}
	cV = h + g
	aN = 0
aN:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cV+aN))))
	if fa != 48 {
		z = aN
		goto aO
	}
	cW = aN + 1
	if k != cW {
		aN = cW
		goto aN
	}
	z = k
aO:
	cX = 19
	if uint32(k-z) <= 7 {
		G = z
		H = cX
		R = 0
		goto g
	}
	d0 = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(av+z)))
	cb = d1 + -3472328296227680304
	if (d1+5063812098665367110|cb)&-9187201950435737472 != d0 {
		G = z
		H = cX
		R = d0
		goto g
	}
	d2 = cb*10 + int64(uint64(cb)>>8)
	d3 = 1095216660735
	cc = int64(uint64(int64(uint64(d2)>>16)&d3*42949672960001+d2&d3*4294967296000100) >> 32)
	cY = 11
	cZ = 8
	aO = z + cZ
	if uint32(cZ) <= uint32(k-aO) {
		goto aP
	}
	G = aO
	H = cY
	R = cc
	goto g
aQ:
	ax = 19760388
	e4 = m.G0
	c = e4 - 32
	m.G0 = c
	if uint32(l2) < uint32(d) {
		goto aR
	}
	if uint32(l2) < uint32(l2) {
		goto aS
	}
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(l2) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	s = b + 88
	aw = l + 8
	x = l + 1
	Z = l + 7
	eR = base.B2i32(uint32(l2) <= uint32(Z))
	if uint32(l2) <= uint32(Z) {
		goto q
	}
	if uint32(aw) < uint32(x) {
		goto q
	}
	bl = l1 + x
	fN = int64(*(*uint32)(unsafe.Add(a, uint32(bl))))
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(bl+6))))
	fP = int64(*(*uint16)(unsafe.Add(a, uint32(bl+4))))
	if fN|(fO<<48|fP<<32) != 34186468354778734 {
		goto q
	}
	if cv != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = -4503599627370496
aV:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
aW:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eZ != 1 {
		goto aX
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = e2
	aR = e1
	aS = e0
	Q = fQ
	goto D
at:
	if uint32(l2) < uint32(d) {
		goto aQ
	}
	if l2 == d {
		g = 0
		goto K
	}
	switch v + -43 {
	case 0:
		goto a
	default:
		g = 0
	case 2:
		goto aY
	}
K:
	e = l2 - d
	if uint32(e) <= uint32(g) {
		goto a
	}
	cw = e - g
	if uint32(cw) < 8 {
		Y = g
		a6 = 0
		goto L
	}
	cx = bj - g
	at = g
	bZ = 0
aZ:
	dO = *(*int64)(unsafe.Add(a, uint32(h+at)))
	b0 = dO + -3472328296227680304
	if (dO+5063812098665367110|b0)&-9187201950435737472 != 0 {
		Y = at
		a6 = bZ
		goto L
	}
	dP = b0*10 + int64(uint64(b0)>>8)
	dQ = 1095216660735
	dR = int64(uint64(int64(uint64(dP)>>16)&dQ*42949672960001+dP&dQ*4294967296000100)>>32) + bZ*100000000
	cy = at + 8
	cz = cx + -8
	if 7 < uint32(cz) {
		cx = cz
		at = cy
		bZ = dR
		goto aZ
	}
	Y = cy
	a6 = dR
L:
	if uint32(e) <= uint32(Y) {
		n = Y
		ao = a6
		goto M
	}
	au = Y
	b1 = a6
a0:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(h+au))))
	cA = eP + -48
	if 9 < uint32(cA&255) {
		n = au
		ao = b1
		goto M
	}
	dS = b1*10 + base.I64_extend_i32_u(cA)&255
	cB = au + 1
	if uint32(cB) < uint32(e) {
		au = cB
		b1 = dS
		goto a0
	}
	n = e
	ao = dS
M:
	if n == g {
		goto a
	}
	av = C + g
	k = n - g
	if uint32(k) <= 1 {
		goto F
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if eQ != 48 {
		goto F
	}
	goto a
aY:
	g = 1
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto aW
q:
	if uint32(x) < uint32(l2) {
		goto a1
	}
	bm = x
a2:
	if uint32(l2) <= uint32(x) {
		goto d
	}
	D = 10
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if eS == 110 {
		goto a3
	}
	o = x
	p = D
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 9218868437227405312
	goto aV
a1:
	bm = l2
	goto a2
d:
	o = bm
	p = 6
	goto b
a3:
	bn = l + 2
	if uint32(l2) <= uint32(bn) {
		goto d
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bn))))
	if eT != 102 {
		o = bn
		p = D
		goto b
	}
	bo = l + 3
	if uint32(l2) <= uint32(bo) {
		goto d
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bo))))
	if eU != 105 {
		o = bo
		p = D
		goto b
	}
	bp = l + 4
	if uint32(l2) <= uint32(bp) {
		goto d
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bp))))
	if eV != 110 {
		o = bp
		p = D
		goto b
	}
	bq = l + 5
	if uint32(l2) <= uint32(bq) {
		goto d
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bq))))
	if eW != 105 {
		o = bq
		p = D
		goto b
	}
	br = l + 6
	if uint32(l2) <= uint32(br) {
		goto d
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+br))))
	if eX != 116 {
		o = br
		p = D
		goto b
	}
	if uint32(l2) <= uint32(Z) {
		o = bm
		p = 6
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Z))))
	eY = base.B2i32(bs == 121)
	if bs == 121 {
		goto a4
	}
	cC = 10
a5:
	if bs == 121 {
		goto a6
	}
	cD = Z
a7:
	o = cD
	p = cC
	goto b
a4:
	cC = 6
	goto a5
a6:
	cD = aw
	goto a7
aX:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+96))
	ag = e3
	a5 = fI
	goto l
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	dU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dU | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	dT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dT | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cJ = 0
	q = n
	b6 = ao
	a9 = 0
	E = cJ
	r = cJ
	goto aE
aC:
	cE = bi - n
	ay = aa
	b2 = ao
a8:
	dV = *(*int64)(unsafe.Add(a, uint32(h+ay)))
	b3 = dV + -3472328296227680304
	if (dV+5063812098665367110|b3)&-9187201950435737472 != 0 {
		ab = ay
		a8 = b2
		goto H
	}
	dW = b3*10 + int64(uint64(b3)>>8)
	dX = 1095216660735
	dY = int64(uint64(int64(uint64(dW)>>16)&dX*42949672960001+dW&dX*4294967296000100)>>32) + b2*100000000
	cF = ay + 8
	cG = cE + -8
	if 7 < uint32(cG) {
		cE = cG
		ay = cF
		b2 = dY
		goto a8
	}
	ab = cF
	a8 = dY
	goto H
aI:
	aD = q + 1
	if uint32(e) <= uint32(aD) {
		aE = aC
		F = aD
		goto r
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(C+aD))))
	switch e7 + -43 {
	case 0:
		goto a9
	default:
		aE = aC
		F = aD
	case 2:
		goto ba
	}
r:
	if uint32(e) <= uint32(F) {
		goto a
	}
	aF = F
	ap = 0
bb:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aF))))
	cM = e8 + -48
	if 9 < uint32(cM&255) {
		bu = aF
		b8 = ap
		goto bc
	}
	if ap < 268435456 {
		goto bd
	}
	b7 = ap
be:
	cN = aF + 1
	if uint32(cN) < uint32(e) {
		aF = cN
		ap = b7
		goto bb
	}
	bu = e
	b8 = b7
bc:
	if bu == F {
		goto a
	}
	if aE != 0 {
		goto bf
	}
	b9 = b8
bg:
	bv = bu
	ba = b9 + a9
	ca = b9
	goto J
aF:
	if aB == 0 {
		goto a
	}
	bv = q
	ba = a9
	ca = 0
	goto J
aG:
	cL = 32
	goto aH
a9:
	aE = aC
	F = q + 2
	goto r
ba:
	aE = 1
	F = q + 2
	goto r
bd:
	b7 = ap*10 + base.I64_extend_i32_u(cM)&255
	goto be
bf:
	b9 = 0 - b8
	goto bg
aK:
	cT = aG + (g - y)
	if uint32(aG) < uint32(cT) {
		goto bh
	}
	aH = cT
bi:
	aI = base.B2i32(uint32(y) < uint32(e)) & base.B2i32(cP == 46)
	ac = y + aI
	if uint32(ac) < uint32(e) {
		goto bj
	}
	aK = ac
	aL = aH
	aM = ac
	goto p
aL:
	cS = 0
	goto aM
bh:
	aH = 0
	goto bi
bj:
	aJ = y
bk:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aI+aJ))))
	if e9 != 48 {
		goto bl
	}
	cU = aJ + 1
	if uint32(aI+cU) < uint32(e) {
		aJ = cU
		goto bk
	}
	aK = e
	aL = aH
	aM = ac
	goto p
bl:
	aK = aI + aJ
	aL = aH
	aM = ac
	goto p
aP:
	d4 = *(*int64)(unsafe.Add(a, uint32(av+aO)))
	cd = d4 + -3472328296227680304
	if (d4+5063812098665367110|cd)&-9187201950435737472 != 0 {
		G = aO
		H = cY
		R = cc
		goto g
	}
	d5 = cd*10 + int64(uint64(cd)>>8)
	d6 = 1095216660735
	G = z + 16
	H = 3
	R = int64(uint64(int64(uint64(d5)>>16)&d6*42949672960001+d5&d6*4294967296000100)>>32) + cc*100000000
	goto g
bm:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ff != 0 {
		goto bn
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+56))
	ag = fg
	a5 = fJ
	goto l
aB:
	fe = *(*int32)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = fe
	fR = *(*int64)(unsafe.Add(a, uint32(A)+20))
	*(*int64)(unsafe.Add(a, uint32(aP)+12)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = fS
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	m.G0 = A + 32
	goto bm
aA:
	Fn8568(m, 19760092, 35, 19760128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ = fj
	aR = fi
	aS = fh
	Q = fT
	goto D
E:
	if E == 0 {
		goto bo
	}
	c0 = 0
	if bb != 0 {
		I = c0
		goto s
	}
	if r == 0 {
		I = c0
		goto s
	}
	aV = 0
bp:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(E+aV))))
	if fl != 48 {
		I = aV
		goto s
	}
	c1 = aV + 1
	if r != c1 {
		aV = c1
		goto bp
	}
	I = r
s:
	if uint32(aU) < 9 {
		J = I
		aX = aU
		aq = bb
		goto t
	}
	ad = I
	bz = r - I
	aW = aU
	bc = bb
bq:
	if uint32(bz) < 8 {
		J = ad
		aX = aW
		aq = bc
		goto t
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(E+ad)))
	cg = d7 + -3472328296227680304
	if (d7+5063812098665367110|cg)&-9187201950435737472 != 0 {
		J = ad
		aX = aW
		aq = bc
		goto t
	}
	d8 = cg*10 + int64(uint64(cg)>>8)
	d9 = 1095216660735
	ea = int64(uint64(int64(uint64(d8)>>16)&d9*42949672960001+d8&d9*4294967296000100)>>32) + bc*100000000
	c2 = -8
	c3 = 8
	c4 = ad + c3
	bA = aW + c2
	if uint32(c3) < uint32(bA) {
		ad = c4
		bz = bz + c2
		aW = bA
		bc = ea
		goto bq
	}
	J = c4
	aX = bA
	aq = ea
t:
	bB = 0
	if uint32(r) <= uint32(J) {
		ae = J
		af = bB
		ar = aq
		goto i
	}
	bC = J
	bD = aX + -1
	eb = aq
br:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(E+bC))))
	ch = eb*10 + base.I64_extend_i32_u(fm+-48)&255
	aY = bC + 1
	if uint32(r) <= uint32(aY) {
		ae = aY
		af = bB
		ar = ch
		goto i
	}
	if bD != 0 {
		bC = aY
		bD = bD + -1
		eb = ch
		goto br
	}
	ae = aY
	af = bB
	ar = ch
	goto i
bs:
	if bx == 0 {
		ae = by
		af = k
		ar = cf
		goto i
	}
	aU = bx
	bb = cf
	goto E
az:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cV+aT))))
	cf = ce*10 + base.I64_extend_i32_u(fk+-48)&255
	bx = bw + -1
	by = aT + 1
	if uint32(by) < uint32(k) {
		aT = by
		bw = bx
		ce = cf
		goto ay
	}
	goto bs
bo:
	Fn8672(m, 19631636, 43, 20091436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11256(m, b+72, j, i)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto N
	}
	if L < 0 {
		goto N
	}
	Fn11256(m, b+128, j, i+1)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if L != fn {
		goto bt
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if be == fV {
		bF = L
		cn = be
		goto O
	}
bt:
	c8 = base.I32_wrap_i64(j)
	bE = c8 + 342
	if 650 < uint32(bE) {
		goto as
	}
	el = base.I64_clz(i)
	c9 = b + 16
	da = bE << 4
	cj = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[46])))
	em = 0
	T = i << (uint(el) % 64)
	U = 32
	en = int64(uint64(T) >> (uint(U) % 64))
	eo = int64(uint64(cj) >> (uint(U) % 64))
	bf = 4294967295
	ep = T & bf
	eq = cj & bf
	er = ep * eq
	es = int64(uint64(er)>>(uint(U)%64)) + ep*eo
	et = es&bf + en*eq
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = em*cj + em*T + en*eo + int64(uint64(es)>>(uint(U)%64)) + int64(uint64(et)>>(uint(U)%64))
	*(*int64)(unsafe.Add(a, uint32(c9))) = et<<(uint(U)%64) | er&bf
	ck = *(*int64)(unsafe.Add(a, uint32(b)+24))
	eu = 511
	if ck&eu != eu {
		cm = ck
		goto bu
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cl = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[47])))
	ev = 0
	V = 32
	ew = int64(uint64(T) >> (uint(V) % 64))
	ex = int64(uint64(cl) >> (uint(V) % 64))
	bg = 4294967295
	ey = T & bg
	ez = cl & bg
	eA = ey * ez
	eB = int64(uint64(eA)>>(uint(V)%64)) + ey*ex
	eC = eB&bg + ew*ez
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev*cl + ev*T + ew*ex + int64(uint64(eB)>>(uint(V)%64)) + int64(uint64(eC)>>(uint(V)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eC<<(uint(V)%64) | eA&bg
	fX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cm = base.I64_extend_i32_u(base.B2i32(uint64(fX^-1) < uint64(fW))) + ck
bu:
	db = base.I32_wrap_i64(int64(uint64(cm)>>63)) ^ 1
	dc = c8*217706>>16 - (db + base.I32_wrap_i64(el)) + -31692
	eD = cm << (uint(base.I64_extend_i32_u(db)) % 64)
bv:
	Fn11257(m, b+128, b+88, eD, dc+32768)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	bF = fo
	cn = fY
O:
	an = base.F64_reinterpret_i64(base.I64_extend_i32_u(bF)<<52 | cn)
	goto o
av:
	c7 = base.I32_wrap_i64(j)
	dL = base.F64_convert_i64_u(i)
	if !(j < 0) {
		fK = *(*float64)(unsafe.Add(a, uint32(c7<<3)+uint32(_consts[48])))
		an = base.F64_mul(fK, dL)
		goto o
	}
	fL = *(*float64)(unsafe.Add(a, uint32(20102552-c7<<3)))
	an = base.F64_div(dL, fL)
	goto o
N:
	if -1 < L {
		bF = L
		cn = be
		goto O
	}
	dc = L
	eD = be
	goto bv
aw:
	dM = base.F64_neg(an)
	goto ax
y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 20
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if uint32(B) < uint32(l2) {
		goto bw
	}
	aZ = l2
bx:
	df = 1
	dg = 0
	bG = l1
	bH = l2
	bI = dg
	bJ = dg
	bK = df
by:
	if bH != 0 {
		goto bz
	}
	dh = aZ - bI
	if uint32(aZ) < uint32(dh) {
		goto bA
	}
	di = dh
bB:
	dm = di
	dn = bK
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	eE = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4743))<<(uint(eE)%64) | base.I64_extend_i32_u(b+72)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4940))<<(uint(eE)%64) | base.I64_extend_i32_u(b+88)
	Fn8591(m, b+128, 16778238, b+48)
	a = m.M
	a0 = Fn12723(m, 12)
	a = m.M
	if a0 == 0 {
		goto ar
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = fr
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(a0))) = fZ
	fs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	switch fs + -1 {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
		goto h
	}
bw:
	aZ = B
	goto bx
bF:
	dm = aZ + df - bL
	dn = dl
	goto bC
bz:
	dj = bJ + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	fq = base.B2i32(dk == 10)
	if dk == 10 {
		goto bG
	}
	bL = bI
bH:
	dl = bK + fq
	if bJ != B {
		bG = bG + 1
		bH = bH + -1
		bI = bL
		bJ = dj
		bK = dl
		goto by
	}
	goto bF
bA:
	di = 0
	goto bB
bG:
	bL = dj
	goto bH
bE:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fu != 0 {
		goto C
	}
	goto h
bD:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ft == 0 {
		goto h
	}
	goto C
ao:
	bM = l2
	goto ap
aq:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if fy != 97 {
		a1 = 10
		a2 = w
		goto m
	}
	if uint32(l2) <= uint32(X) {
		a1 = 6
		a2 = bM
		goto m
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	fz = base.B2i32(bN == 78)
	if bN == 78 {
		goto bI
	}
	do = 10
bJ:
	if bN == 78 {
		goto bK
	}
	dp = X
bL:
	a1 = do
	a2 = dp
	goto m
bI:
	do = 6
	goto bJ
bK:
	dp = W
	goto bL
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(ah)
	fA = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(fA)
	ai = -1
	goto al
ak:
	ah = 6
	goto f
ai:
	ah = 5
	goto f
ah:
	ah = 4
	goto f
aj:
	ah = 0
	goto f
P:
	Fn12726(m, du)
	a = m.M
	aj = ai
	ak = d
	al = N
	goto e
an:
	if bP != 0 {
		goto P
	}
	aj = ai
	ak = d
	al = N
	goto e
am:
	if bP != 0 {
		goto P
	}
	aj = ai
	ak = d
	al = N
	goto e
R:
	a3 = P
	goto S
bM:
	dE = a3 + dy - bX
	dF = dD
	goto X
U:
	dB = bU + 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	fB = base.B2i32(dC == 10)
	if dC == 10 {
		goto bN
	}
	bX = bW
bO:
	dD = bV + fB
	if bU != P {
		bS = bS + 1
		bT = bT + -1
		bU = dB
		bV = dD
		bW = bX
		goto T
	}
	goto bM
V:
	dA = 0
	goto W
bN:
	bX = dB
	goto bO
u:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+96))
	Fn12726(m, fG)
	a = m.M
	goto j
Y:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if fF != 0 {
		goto u
	}
	goto j
Z:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if fE == 0 {
		goto j
	}
	goto u
	goto u
}
func Fn11822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bd, b, be, bf, bg, bh, bi, bj, an, L, bk, bl, j, bm, bn, bo int32
	var N, O, P, ao, ap, bp, bq, br, aq, bs, bt, bu, ar, bv, as, H int32
	var f, i, w, at, bw, bx, Q, au, av, aw, ax, D, by, R, ay, az int32
	var bz, E, aA, bA, aB, aC, bB, bC, aD, aE, aF, S, aG, bD, I, bE int32
	var x, bF, bG, T, bH, k, bI, bJ, aH, U, bK, y, bL, bM, bN, aI int32
	var bO, aJ, F, e, g, l, aK, bP, bQ, V, W, X, aL, aM, aN, G int32
	var bR, aO, aP, aQ, bS, Y, bT, bU, bV, bW, bX, aR, Z, bY, z, bZ int32
	var b0, b1, aS, aa, aT, ab, aU, aV, b2, aW, b3, b4, b5, aX, ac, b6 int32
	var A, b7, b8, b9, ca, cb, cc, J, ad, cd, ae, ce, h, aY, cf, aZ int32
	var cg, ch, ci, B, cj, n, ck, cl, o, cm, cn, p, co, cp, cq, af int32
	var cr, q, cs, ct, r, cu, cv, ag, ah, ai, a0, a1, aj, cw, s, cx int32
	var cy, t, cz, cA, cB, a2, ak, cC, cD, cE, cF, al, cG, am, cH, K int32
	var cI, u, cJ, a3, cK, cL, cM, C, cN, cO, cP, v, cQ, c, d int32
	var cR, cS, cT, a4, cU, cV, cW, cX, cY, cZ, a5, a6, c0, c1, a7, a8 int64
	var a9, ba, bb, c2, c3, bc int64
	bd = m.G0
	b = bd - 192
	m.G0 = b
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	if be == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+324))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if uint32(bh<<1) < uint32(l5) {
		goto n
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if bi == 1 {
		goto o
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cR^2|cS == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bj == 2 {
		goto q
	}
	Fn11704(m, b+128, l1, l2+216, l3)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an != 2 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(bk) < 2 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+160)
	bl = m.G0
	j = bl - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 16779917
	bm = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 192
	return
t:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+80)
	cP = m.G0
	v = cP - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 16779917
	cQ = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn11145(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 0
	d = l3
	goto a
w:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if cA == 1 {
		goto v
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c2^2|c3 == 0 {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if cB == 2 {
		goto u
	}
	Fn11704(m, b+128, l1, l2+216, l3)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a2 != 2 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 2 <= uint32(cC) {
		goto t
	}
	Fn12726(m, ak)
	a = m.M
	Fn11712(m, b+56, l1, l2, l3, l4, l5)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = cE
	d = cD
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	bb = 32
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(int32(4630))<<(uint(bb)%64) | base.I64_extend_i32_u(b+172)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4956))<<(uint(bb)%64) | base.I64_extend_i32_u(b+160)
	cy = m.G0
	t = cy - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 16778523
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn11145(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if uint32(f) < uint32(aj) {
		goto c
	}
	if uint32(aj+1) < uint32(i) {
		goto c
	}
	cw = m.G0
	s = cw - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 19771924
	cx = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19772028
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn11145(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cv == 0 {
		goto b
	}
	ag = 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = ah << (uint(ag) % 32)
	a0 = ai | ag
	ba = *(*int64)(unsafe.Add(a, uint32(b)+84))
	if uint32(l5) <= uint32(ai) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l4+ai<<2))) = base.I32_wrap_i64(ba) + 1
A:
	if uint32(l5) <= uint32(a0) {
		c = ag
		d = ah
		goto a
	}
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l4+a0<<2))) = base.I32_wrap_i64(int64(uint64(ba)>>32)) + a1
	c = a1
	d = ah
	goto a
B:
	Fn11706(m, b+80, l1, l2, l3)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	a9 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(int32(4630))<<(uint(a9)%64) | base.I64_extend_i32_u(b+160)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4956))<<(uint(a9)%64) | base.I64_extend_i32_u(b+80)
	ct = m.G0
	r = ct - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 16778523
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(cu)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn11145(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if uint32(e) < uint32(af) {
		goto e
	}
	if uint32(af+1) < uint32(g) {
		goto e
	}
	cr = m.G0
	q = cr - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19771924
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19772028
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn11145(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11712(m, b+8, l1, l2, l3, l4, l5)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = cq
	d = cp
	goto a
E:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	a8 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4630))<<(uint(a8)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(int32(4956))<<(uint(a8)%64) | base.I64_extend_i32_u(b+176)
	cn = m.G0
	p = cn - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 16778523
	co = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8672(m, 19631636, 43, 19772044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cl = m.G0
	o = cl - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19767312
	cm = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	a7 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(int32(4630))<<(uint(a7)%64) | base.I64_extend_i32_u(b+172)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4956))<<(uint(a7)%64) | base.I64_extend_i32_u(b+160)
	cj = m.G0
	n = cj - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 16778523
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8672(m, 19631636, 43, 19772044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+324))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if uint32(bt<<1) < uint32(l5) {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+1712))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+1716))
	bv = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = bu + (bv+-1)&-8 + 8
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+128, as, H, f, i, w)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bw != 1 {
		goto f
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if bx&1 == 0 {
		goto M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if uint32(f) < uint32(Q) {
		goto c
	}
	if uint32(Q+1) < uint32(i) {
		goto c
	}
	Fn8594(m, 19779544, 81, 19772060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if bp == -1 {
		goto w
	}
	Fn11712(m, b+72, l1, l2, l3, l4, l5)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = br
	d = bq
	goto a
g:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bo == 0 {
		goto b
	}
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	P = O << (uint(N) % 32)
	ao = P | N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+180))
	if uint32(l5) <= uint32(P) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l4+P<<2))) = base.I32_wrap_i64(a4) + 1
N:
	if uint32(l5) <= uint32(ao) {
		c = N
		d = O
		goto a
	}
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l4+ao<<2))) = base.I32_wrap_i64(int64(uint64(a4)>>32)) + ap
	c = ap
	d = O
	goto a
r:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	goto g
s:
	Fn12726(m, L)
	a = m.M
	Fn11706(m, b+176, l1, l2, l3)
	a = m.M
	goto g
p:
	Fn11706(m, b+176, l1, l2, l3)
	a = m.M
	goto g
L:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+1712))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+1716))
	bO = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = bN + (bO+-1)&-8 + 8
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+128, aJ, F, e, g, l)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bP != 1 {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if bQ&1 == 0 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if uint32(e) < uint32(V) {
		goto e
	}
	if uint32(V+1) < uint32(g) {
		goto e
	}
	Fn8594(m, 19779544, 81, 19772060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if R&1 != 0 {
		goto B
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bJ == 2 {
		goto H
	}
	Fn11704(m, b+128, l1, l2+216, l3)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aH != 2 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bK = m.G0
	y = bK - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32(bL) < 2 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(y+4)
	Fn8594(m, 16779917, y+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	E = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	if uint32(f) < uint32(w) {
		goto i
	}
	if uint32(w+1) < uint32(E) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	aA = 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aA
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bA == aA {
		goto J
	}
	aB = l2 + 216
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+354)))
	if bB != 1 {
		aD = 0
		goto T
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+355)))
	aD = bC
T:
	Fn11534(m, b+176, l1, aB, b+128)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aF == 2 {
		I = aE
		goto U
	}
	if aF != 1 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aD&1 == 0 {
		T = S
		goto k
	}
	Fn11533(m, b+160, b+128, aE, S, S, l1, aB)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aG != 2 {
		goto V
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	I = bD
U:
	bE = m.G0
	x = bE - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = I
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if uint32(bF) < 2 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(x+4)
	Fn8594(m, 16779917, x+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8672(m, 19631636, 43, 19772012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto d
M:
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cU^2|cV == 0 {
		goto z
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	av = 0
	aw = i
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+132))
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if uint32(f) < uint32(D) {
		goto c
	}
	if uint32(D+1) < uint32(i) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	by = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if by == 2 {
		goto K
	}
	Fn11702(m, b+176, l1+656, l2+408, b+128, av)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ay == 2 {
		goto P
	}
	if ay&1 != 0 {
		goto S
	}
	if uint32(w) <= uint32(aw) {
		goto f
	}
	if ax == -1 {
		goto X
	}
	az = ax + 1
	m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+128, as, H, f, az, w)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bz != 0 {
		av = D
		aw = az
		goto Y
	}
	goto f
j:
	bH = m.G0
	k = bH - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 207
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19776256
	bI = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19776392
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(T) < uint32(E) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	goto d
V:
	if aG == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	T = bG
	goto k
Z:
	Fn11706(m, b+80, l1, l2, l3)
	a = m.M
	goto d
W:
	Fn12725(m, I)
	a = m.M
	m.G0 = x + 16
	goto Z
Q:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	goto d
aa:
	Fn11706(m, b+80, l1, l2, l3)
	a = m.M
	goto d
R:
	Fn12725(m, U)
	a = m.M
	m.G0 = y + 16
	goto aa
O:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cX^2|cY == 0 {
		goto C
	}
	W = b + 108
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	aL = 0
	aM = g
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if uint32(e) < uint32(G) {
		goto e
	}
	if uint32(G+1) < uint32(g) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bR == 2 {
		goto G
	}
	Fn11702(m, b+176, l1+656, l2+408, b+128, aL)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aP == 2 {
		goto ac
	}
	if aP&1 != 0 {
		goto ad
	}
	if uint32(l) <= uint32(aM) {
		goto b
	}
	if aN == -1 {
		goto ae
	}
	aQ = aN + 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+128, aJ, F, e, aQ, l)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS != 0 {
		aL = G
		aM = aQ
		goto ab
	}
	goto b
ac:
	if aO&1 != 0 {
		goto D
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+324))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if uint32(bW<<1) < uint32(l5) {
		goto af
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bX == 2 {
		goto F
	}
	Fn11704(m, b+128, l1, l2+216, l3)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR != 2 {
		goto ag
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bY = m.G0
	z = bY - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(bZ) < 2 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(z+4)
	Fn8594(m, 16779917, z+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	if uint32(e) < uint32(l) {
		goto h
	}
	if uint32(l+1) < uint32(Y) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	Fn11712(m, b+40, l1, l2, b+128, l4, l5)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = bU
	d = bT
	goto a
ai:
	Fn8672(m, 19631636, 43, 19772012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	goto ai
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if b2 == -1 {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+304))
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)+308))
	if b3 == b4 {
		goto ak
	}
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if b5 == 2 {
		goto E
	}
	Fn11704(m, b+128, l1, l2+216, l3)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aX != 2 {
		goto al
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	b6 = m.G0
	A = b6 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(b7) < 2 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(A+4)
	Fn8594(m, 16779917, A+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if aS&1 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aT = 1
	ab = aa << (uint(aT) % 32)
	aU = ab | aT
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+180))
	if uint32(l5) <= uint32(ab) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l4+ab<<2))) = base.I32_wrap_i64(a5) + 1
an:
	if uint32(l5) <= uint32(aU) {
		c = 1
		d = aa
		goto a
	}
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l4+aU<<2))) = base.I32_wrap_i64(int64(uint64(a5)>>32)) + aV
	c = aV
	d = aa
	goto a
ag:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cZ
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b1
	aS = aR
	goto l
ao:
	Fn11706(m, b+176, l1, l2, l3)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aS = b0
	goto l
ah:
	Fn12725(m, Z)
	a = m.M
	m.G0 = z + 16
	goto ao
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ae = b + 100
	ce = m.G0
	h = ce - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if uint32(J+1) < uint32(ad) {
		goto aq
	}
	if uint32(J) <= uint32(aY) {
		goto ar
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aY
	a6 = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(a6)%64) | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4956))<<(uint(a6)%64) | base.I64_extend_i32_u(h+4)
	Fn8594(m, 16778523, h+16, 19766456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn11712(m, b+32, l1, l2, l3, l4, l5)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = cb
	d = ca
	goto a
al:
	if aX != 0 {
		goto ap
	}
	goto b
as:
	Fn11712(m, b+16, l1, l2, l3, l4, l5)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = b9
	d = b8
	goto a
am:
	Fn12725(m, ac)
	a = m.M
	m.G0 = A + 16
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	c0 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	cf = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	Fn11712(m, b+24, l1, l2, b+128, l4, l5)
	a = m.M
	aZ = 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cg != aZ {
		goto au
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = aZ
	d = ch
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ad
	m.G0 = h + 32
	goto at
au:
	ci = m.G0
	B = ci - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(B))) = 19775860
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(B)
	Fn8594(m, 16780778, B+8, 19775880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11712(m, b+48, l1, l2, l3, l4, l5)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = cO
	d = cN
	goto a
y:
	if a2 == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	am = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	if uint32(K+1) < uint32(al) {
		goto av
	}
	if uint32(K) <= uint32(am) {
		goto aw
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	bc = 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4630))<<(uint(bc)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(int32(4956))<<(uint(bc)%64) | base.I64_extend_i32_u(b+176)
	cI = m.G0
	u = cI - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 16778523
	cJ = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn11145(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	Fn11712(m, b+64, l1, l2, b+128, l4, l5)
	a = m.M
	a3 = 1
	cK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cK == a3 {
		cL = *(*int32)(unsafe.Add(a, uint32(b)+68))
		c = a3
		d = cL
		goto a
	}
	cM = m.G0
	C = cM - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(C))) = 19775860
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(C)
	Fn8594(m, 16780778, C+8, 19775880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, C, d, q, e, r, s, f, t, c, i, u, j, v, w int32
	var x, k, l, y, n, z, h, A, b, g, D, B int32
	o = l1 & 255
	if o == 0 {
		goto e
	}
	if l0&3 == 0 {
		c = l0
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p != 0 {
		goto f
	}
	g = l0
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D == l1&255 {
		goto g
	}
	B = 0
h:
	return B
a:
	g = b
	goto c
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = -2139062144
	if (16843008-i|i)&u != u {
		n = c
		goto d
	}
	j = c
	v = i
i:
	w = v ^ o*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		n = j
		goto d
	}
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	y = -2139062144
	if (16843008-l|l)&y == y {
		j = k
		v = l
		goto i
	}
	n = k
d:
	z = n + -1
j:
	h = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if A == 0 {
		b = h
		goto a
	}
	if A != l1&255 {
		z = h
		goto j
	}
	b = h
	goto a
k:
	d = l0 + 1
	if d&3 != 0 {
		goto l
	}
	c = d
	goto b
e:
	C = Fn12685(m, l0)
	a = m.M
	g = l0 + C
	goto c
f:
	if p != l1&255 {
		goto k
	}
	g = l0
	goto c
l:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q == 0 {
		b = d
		goto a
	}
	if q == l1&255 {
		b = d
		goto a
	}
	e = l0 + 2
	if e&3 == 0 {
		c = e
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 0 {
		b = e
		goto a
	}
	if r == l1&255 {
		b = e
		goto a
	}
	s = 3
	f = l0 + s
	if f&s == 0 {
		c = f
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		b = f
		goto a
	}
	if t == l1&255 {
		b = f
		goto a
	}
	c = l0 + 4
	goto b
g:
	B = g
	goto h
}
