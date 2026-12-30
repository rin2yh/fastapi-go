//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p48"
	"unsafe"
)

func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dw, h3, b, dx, cf, dy, cS, dz, cT, dA, cU, dB, h4, h5, cV, dC int32
	var cW, dD, cX, dE, cg, h6, h7, h8, h9, ia, dF, dG, cY, cZ, ib, c0 int32
	var c1, aS, aT, ic, id, ie, ig, dH, bt, ih, S, n, i, dI, k, dJ int32
	var dK, an, dL, ii, ao, dM, ij, ik, T, dN, dO, dP, dQ, dR, ai, dS int32
	var il, im, dT, dU, dV, dW, dX, ch, ap, in, dY, aq, io, c2, ci, cj int32
	var ck, dZ, o, cl, bu, c3, aU, c, d, e, f, g, h, Y, ip, iq int32
	var d0, ir, c4, d1, c5, d2, d3, c6, c7, d4, d5, is, it, iu, d6, d7 int32
	var d8, iv, d9, iw, ea, ix, iy, j, iz, iA, eb, cm, iB, iC, iD, ec int32
	var aV, iE, iF, aW, ed, ee, c8, iG, ar, ef, iH, iI, cn, eg, eh, ei int32
	var ej, ek, el, em, iJ, iK, aj, en, eo, iL, iM, ep, ak, eq, iN, iO int32
	var iP, er, aX, es, et, c9, iQ, as, eu, iR, iS, co, ev, ew, ex, ey int32
	var ez, eA, eB, iT, eC, iU, iV, iW, eD, al, eE, iX, iY, eF, iZ, i0 int32
	var aY, eG, eH, eI, i1, at, eJ, i2, i3, cp, eK, eL, eM, eN, eO, i4 int32
	var eP, eQ, da, eR, i5, db, i6, bv, eS, eT, i7, i8, i9, eU, Z, ja int32
	var eV, jb, eW, jc, jd, aa, eX, eY, je, jf, dc, dd, eZ, e0, e1, e2 int32
	var au, e3, aZ, e4, jg, av, e5, cq, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, jh, fh, ji, de, jj, bw, fi, fj, jk, jl, jm, fk, ab int32
	var jn, fl, jo, fm, jp, jq, W, fn, fo, jr, fp, js, fq, jt, ju, a0 int32
	var jv, jw, df, dg, fr, fs, ft, fu, bx, a1, fv, fw, U, fx, fy, fz int32
	var fA, fB, fC, fD, jx, jy, fE, fF, fG, cr, jz, fH, jA, cs, dh, ct int32
	var cu, fI, F, cv, by, ac, V, jB, jC, fJ, jD, di, fK, dj, fL, dk int32
	var fM, dl, fN, fO, jE, jF, jG, fP, fQ, a2, cw, fR, fS, fT, fU, jH int32
	var aw, fV, jI, jJ, cx, fW, fX, fY, fZ, bz, f0, f1, f2, f3, f4, dm int32
	var dn, do, f5, l, cy, f6, f7, jK, f8, jL, f9, jM, jN, r, am, ga int32
	var gb, jO, gc, jP, gd, jQ, jR, q, ge, gf, jS, gg, jT, gh, jU, jV int32
	var p, gi, gj, jW, gk, jX, gl, jY, jZ, E, gm, gn, gp, gq, gr, gs int32
	var j0, gt, j1, dp, j2, bA, gu, gv, j3, j4, j5, gw, ad, j6, gx, j7 int32
	var gy, j8, j9, ae, gz, gA, gB, ka, kb, dq, dr, gC, gD, gE, gF, bB int32
	var a3, gG, gH, cz, gI, gJ, gK, gL, gM, gN, gO, kc, ds, kd, bC, gP int32
	var gQ, ke, kf, kg, gR, af, kh, gS, ki, gT, kj, kk, X, gU, gV, kl int32
	var gW, km, gX, kn, ko, a4, gY, kp, kq, dt, du, gZ, g0, g1, g2, bD int32
	var g3, g4, a5, ag, g5, g6, g7, g8, g9, ha, dv, hb, hc, G, hd, he int32
	var hf, hg, hh, cA, hi, kr, ks, hj, hk, hl, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, hm int32
	var hn, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, ho, hp, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var hq, hr, hs, bX, bY, H, I, J, K, L, N, O, P, Q, R, ht int32
	var hu, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, hv, hw, s, t, u int32
	var v, w, x, y, z, A, B, C, D, hx, ah, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, hP, cL, hQ, hR, cM, hS, hT, cN, hU, hV int32
	var cc, cO, kt, ku, kv, cP, hW, hX, cQ, hY, hZ, cR, h0, h1, h2, cd int32
	var ce int32
	var kw, kx int64
	_, _ = h8, kv
	dw = 0
	h3 = m.G0
	b = h3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dx = m.G1
	kw = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kx
	if l3 == dw {
		goto W
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf < 0 {
		goto h
	}
	if cf == 0 {
		goto W
	}
	dy = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg + 49273
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg + 24710
	h6 = m.G10
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, cg+98279, b)
	a = m.M
i:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cQ == 0 {
		goto q
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hY {
		goto q
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hZ
	if hZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
q:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cR == 0 {
		goto r
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < h0 {
		goto r
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = h1
	if h1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
r:
	h2 = m.G1
	Fn2786(m, h2+49254, 69, h2+1396)
	a = m.M
	cd = b
	ce = 0
j:
	m.G0 = cd + 112
	return ce
h:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cP == 0 {
		goto i
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hW {
		goto i
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hX
	if hX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cO + 49273
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO + 24710
	kt = m.G10
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, cO+98279, b+32)
	a = m.M
	goto h
a1:
	cc = aT + 2
	goto d
a2:
	cc = aT + 3
	goto d
a3:
	cc = l2 + cZ
	goto d
k:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = 0
	i = m.Env.PyList_New(m, n)
	a = m.M
	if i != 0 {
		goto a4
	}
	dJ = 70
	dK = 0
a5:
	an = 0
	s = b
	t = n
	u = i
	v = dJ
	w = dK
	x = an
	y = an
	z = an
	A = an
	B = an
	C = an
	D = an
a:
	hx = m.G1
	Fn2786(m, hx+49254, v, hx+1396)
	a = m.M
	ah = s
	bj = t
	bk = u
	bl = w
	bm = x
	bn = y
	bo = z
	bp = A
	bq = B
	br = C
	bs = D
Z:
	if bk == 0 {
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hy {
		goto s
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hz
	if hz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	if bm == 0 {
		goto t
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hA {
		goto t
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hB
	if hB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
t:
	if bs == 0 {
		goto u
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hC {
		goto u
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hD
	if hD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	if br == 0 {
		goto v
	}
	hE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hE {
		goto v
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hF
	if hF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	if bq == 0 {
		goto w
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hG {
		goto w
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hH
	if hH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
w:
	if bp == 0 {
		goto x
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hI {
		goto x
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hJ
	if hJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
x:
	if bo == 0 {
		goto y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hK {
		goto y
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hL
	if hL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	if bn == 0 {
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hM {
		goto z
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hN
	if hN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
z:
	if bl == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hO {
		goto A
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	if hP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
A:
	cL = *(*int32)(unsafe.Add(a, uint32(ah)+64))
	if cL == 0 {
		goto B
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hQ {
		goto B
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = hR
	if hR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
B:
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	if cM == 0 {
		goto C
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hS {
		goto C
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hT
	if hT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
C:
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if cN == 0 {
		cd = ah
		ce = bj
		goto j
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hU {
		cd = ah
		ce = bj
		goto j
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = hV
	if hV != 0 {
		cd = ah
		ce = bj
		goto j
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	cd = ah
	ce = bj
	goto j
aa:
	dF = 3
	dG = l2 & dF
	if dG == dF {
		c1 = l2
		goto a6
	}
	cY = b + 64 + l2<<2
	cZ = 0
a7:
	ib = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ib == 0 {
		goto a3
	}
	c0 = cZ + 1
	if dG^c0 != 3 {
		cY = cY + 4
		cZ = c0
		goto a7
	}
	c1 = l2 + c0
a6:
	if uint32(l2) < 3 {
		goto k
	}
	aS = b + 64 + c1<<2
	aT = c1
a8:
	ic = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ic == 0 {
		cc = aT
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if id != 0 {
		goto a9
	}
	cc = aT + 1
	goto d
aY:
	h9 = m.G1
	ia = Fn2826(m, l3, dy, b+80, b+64, l2, cf, h9+49273)
	a = m.M
	if ia < 0 {
		goto h
	}
	goto aa
W:
	if l2 != 3 {
		goto a0
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < dC {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = dC + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < dD {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = dD + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < dE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = dE + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	goto k
X:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < dB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = dB + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	h4 = m.G1
	h5 = Fn2826(m, l3, dy, b+80, b+64, l2, cf, h4+49273)
	a = m.M
	if h5 < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto aa
Y:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < dA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = dA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	goto X
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < dz {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = dz + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	goto Y
a9:
	ie = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if ie == 0 {
		goto a1
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if ig == 0 {
		goto a2
	}
	dH = aT + 4
	if dH != 3 {
		aS = aS + 16
		aT = dH
		goto a8
	}
	goto k
bg:
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dL + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	ii = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[2])))
	if ao != 0 {
		goto bi
	}
	dR = S
bj:
	ai = 0
	aI = dR
	aJ = 72
	aK = ai
	aL = ai
	aM = ai
	aN = ai
	aO = ai
	aP = ai
	aQ = ai
	aR = ai
e:
	if aI == 0 {
		bO = aJ
		bP = aK
		bQ = aL
		bR = aM
		bS = aN
		bT = aO
		bU = aP
		bV = aQ
		bW = aR
		goto D
	}
	bE = aI
	bF = aJ
	bG = aK
	bH = aL
	bI = aM
	bJ = aN
	bK = aO
	bL = aP
	bM = aQ
	bN = aR
ab:
	ho = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ho {
		bO = bF
		bP = bG
		bQ = bH
		bR = bI
		bS = bJ
		bT = bK
		bU = bL
		bV = bM
		bW = bN
		goto D
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hp
	if hp != 0 {
		bO = bF
		bP = bG
		bQ = bH
		bR = bI
		bS = bJ
		bT = bK
		bU = bL
		bV = bM
		bW = bN
		goto D
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
	bW = bN
D:
	if bW == 0 {
		s = b
		t = n
		u = i
		v = bO
		w = bP
		x = k
		y = bQ
		z = bR
		A = bS
		B = bT
		C = bU
		D = bV
		goto a
	}
	H = 0
	I = bO
	J = bP
	K = bQ
	L = bR
	N = bS
	O = bT
	P = bU
	Q = bV
	R = bW
b:
	ht = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ht {
		bZ = b
		b0 = H
		b1 = n
		b2 = i
		b3 = I
		b4 = J
		b5 = k
		b6 = K
		b7 = L
		b8 = N
		b9 = O
		ca = P
		cb = Q
		goto E
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hu
	if hu != 0 {
		bZ = b
		b0 = H
		b1 = n
		b2 = i
		b3 = I
		b4 = J
		b5 = k
		b6 = K
		b7 = L
		b8 = N
		b9 = O
		ca = P
		cb = Q
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bZ = b
	b0 = H
	b1 = n
	b2 = i
	b3 = I
	b4 = J
	b5 = k
	b6 = K
	b7 = L
	b8 = N
	b9 = O
	ca = P
	cb = Q
E:
	if b0 == 0 {
		s = bZ
		t = b1
		u = b2
		v = b3
		w = b4
		x = b5
		y = b6
		z = b7
		A = b8
		B = b9
		C = ca
		D = cb
		goto a
	}
	a6 = bZ
	a7 = b0
	a8 = b1
	a9 = b2
	ba = b3
	bb = b4
	bc = b5
	bd = b6
	be = b7
	bf = b8
	bg = b9
	bh = ca
	bi = cb
F:
	hv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hv {
		s = a6
		t = a8
		u = a9
		v = ba
		w = bb
		x = bc
		y = bd
		z = be
		A = bf
		B = bg
		C = bh
		D = bi
		goto a
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hw
	if hw != 0 {
		s = a6
		t = a8
		u = a9
		v = ba
		w = bb
		x = bc
		y = bd
		z = be
		A = bf
		B = bg
		C = bh
		D = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	s = a6
	t = a8
	u = a9
	v = ba
	w = bb
	x = bc
	y = bd
	z = be
	A = bf
	B = bg
	C = bh
	D = bi
	goto a
a4:
	dI = 0
	k = m.Env.PySet_New(m, dI)
	a = m.M
	if k != 0 {
		goto bg
	}
	dJ = 71
	dK = dI
	goto a5
f:
	H = 0
	I = bX
	J = bY
	K = c
	L = E
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
ac:
	bX = 79
	bY = am
	goto f
ad:
	H = hq
	I = hr
	J = hs
	K = c
	L = E
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
ae:
	bX = 80
	bY = am
	goto f
bk:
	dS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	il = m.G20
	if dS == il {
		goto bl
	}
	im = m.G21
	if dS != im {
		goto bm
	}
bl:
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if dT <= 1073741823 {
		goto bn
	}
	o = T
	cl = 0
	bu = 0
G:
	c3 = b + 84
	aU = 0
	c = aU
	d = aU
	e = aU
	f = aU
	g = aU
	h = aU
	Y = cl
H:
	if bu != 0 {
		goto bo
	}
	ip = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iq = m.G20
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ip != iq {
		goto bp
	}
	if d0 <= Y {
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(ir+Y<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if d1 < 1073741824 {
		d3 = d1
		c6 = c4
		goto af
	}
	c7 = c4
ag:
	l = c7
	cy = Y + 1
bq:
	if h == 0 {
		goto I
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f6 {
		goto I
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f7
	if f7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	jK = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[3])))
	jL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if f9 == 0 {
		goto br
	}
	jM = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, l, f8)
	a = m.M
	r = jM
bs:
	am = 0
	if r != 0 {
		goto bt
	}
	H = 0
	I = 73
	J = am
	K = c
	L = d
	N = e
	O = f
	P = g
	Q = l
	R = o
	goto b
bi:
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dM {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM + 1
bu:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[4])))
	T = m.Env.PyObject_VectorcallMethod(m, ik, b+80, int32(-2147483647), ao)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ai:
	if T != 0 {
		goto bk
	}
	dR = 0
	goto bj
g:
	hm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hm {
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		aO = aE
		aP = aF
		aQ = aG
		aR = aH
		goto e
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hn
	if hn != 0 {
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		aO = aE
		aP = aF
		aQ = aG
		aR = aH
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aI = ay
	aJ = az
	aK = aA
	aL = aB
	aM = aC
	aN = aD
	aO = aE
	aP = aF
	aQ = aG
	aR = aH
	goto e
m:
	ax = cB
	ay = cC
	az = cD
	aA = cE
	aB = cF
	aC = cG
	aD = cH
	aE = cI
	aF = cJ
	aG = cK
	aH = 0
	goto g
aj:
	if 1073741823 < c2 {
		o = ci
		cl = cj
		bu = ck
		goto G
	}
	dZ = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dZ
	if dZ != 0 {
		o = ci
		cl = cj
		bu = ck
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	o = ci
	cl = cj
	bu = ck
	goto G
bm:
	dW = 72
	dX = 0
	ch = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if ch != 0 {
		goto bv
	}
	ap = 0
	cB = T
	cC = ap
	cD = dW
	cE = ap
	cF = ap
	cG = ap
	cH = ap
	cI = ap
	cJ = ap
	cK = dX
	goto m
bn:
	dU = dT + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	dV = 0
	c2 = dU
	ci = T
	cj = dV
	ck = dV
	goto aj
bv:
	in = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(in)+112))
	if dY == 0 {
		aq = 0
		ax = T
		ay = aq
		az = dW
		aA = aq
		aB = aq
		aC = aq
		aD = aq
		aE = aq
		aF = aq
		aG = dX
		aH = ch
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(T)))
	c2 = io
	ci = ch
	cj = -1
	ck = dY
	goto aj
l:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto ak
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	iv = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[5])))
	iw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if ea == 0 {
		goto bw
	}
	ix = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, S, d9)
	a = m.M
	j = ix
bx:
	if j != 0 {
		goto by
	}
	s = b
	t = n
	u = i
	v = 83
	w = 0
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
bo:
	d4 = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if d4 != 0 {
		l = d4
		cy = Y
		goto bq
	}
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto l
	}
	is = m.G22
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = Fn2839(m, d5, it)
	a = m.M
	if iu != 0 {
		goto bz
	}
	d6 = 0
	H = d6
	I = 72
	J = d6
	K = c
	L = d
	N = e
	O = f
	P = g
	Q = h
	R = o
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(c6))) = d3 + 1
	c7 = c6
	goto ag
bp:
	if d0 <= Y {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o+16+Y<<2)))
	d2 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < d2 {
		c7 = c5
		goto ag
	}
	d3 = d2
	c6 = c5
	goto af
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bw:
	iy = m.Env.PyObject_GetAttr(m, S, d9)
	a = m.M
	j = iy
	goto bx
by:
	iz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if iz != 0 {
		goto bA
	}
	iA = m.G1
	eb = 85
	cm = m.Env.PyObject_Repr(m, S)
	a = m.M
	if cm == 0 {
		s = b
		t = n
		u = i
		v = eb
		w = j
		x = k
		y = c
		z = d
		A = e
		B = f
		C = g
		D = h
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[6])))
	iC = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	iD = m.G17
	if iC == iD {
		aV = cm
		goto bB
	}
	ec = Fn2828(m, cm, iB)
	a = m.M
	if ec == 0 {
		s = b
		t = n
		u = i
		v = eb
		w = j
		x = k
		y = c
		z = d
		A = e
		B = f
		C = g
		D = h
		goto a
	}
	aV = ec
bB:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[7])))
	aW = m.Env.PyUnicode_Concat(m, iF, aV)
	a = m.M
	if aW != 0 {
		goto bC
	}
	a6 = b
	a7 = aV
	a8 = n
	a9 = i
	ba = 85
	bb = j
	bc = k
	bd = c
	be = d
	bf = e
	bg = f
	bh = g
	bi = h
	goto F
al:
	f5 = 0
	if dm != 0 {
		ax = dm
		ay = dn
		az = do
		aA = j
		aB = c
		aC = d
		aD = e
		aE = f
		aF = g
		aG = h
		aH = f5
		goto g
	}
	aI = dn
	aJ = do
	aK = j
	aL = c
	aM = d
	aN = e
	aO = f
	aP = g
	aQ = h
	aR = f5
	goto e
c:
	eR = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[8])))
	db = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[9])))
	i6 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, i5, db, i6)
	a = m.M
	if bv == 0 {
		goto bD
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eS {
		Z = bv
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eS + 1
	Z = bv
am:
	ja = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[10])))
	jb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eW == 0 {
		goto bE
	}
	jc = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, Z, eV)
	a = m.M
	aa = jc
bF:
	if aa != 0 {
		goto bG
	}
	a6 = b
	a7 = Z
	a8 = n
	a9 = i
	ba = 91
	bb = j
	bc = k
	bd = c
	be = d
	bf = e
	bg = f
	bh = g
	bi = h
	goto F
J:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto c
bA:
	iJ = m.G5
	iK = m.G1
	aj = m.Env.PyObject_Repr(m, S)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[6])))
	if j == iJ {
		goto bH
	}
	eo = 87
	if aj == 0 {
		s = b
		t = n
		u = i
		v = eo
		w = j
		x = k
		y = c
		z = d
		A = e
		B = f
		C = g
		D = h
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	iM = m.G17
	if iL == iM {
		ak = aj
		goto bI
	}
	ep = Fn2828(m, aj, en)
	a = m.M
	if ep == 0 {
		s = b
		t = n
		u = i
		v = eo
		w = j
		x = k
		y = c
		z = d
		A = e
		B = f
		C = g
		D = h
		goto a
	}
	ak = ep
bI:
	eq = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iO
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	iP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	aX = Fn2829(m, b+100, 3, iP+39, er<<25>>31+int32(uint32(er)>>2)&7)
	a = m.M
	if aX != 0 {
		goto bJ
	}
	bE = ak
	bF = 87
	bG = j
	bH = c
	bI = d
	bJ = e
	bK = f
	bL = g
	bM = h
	bN = 0
	goto ab
bC:
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	iG = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[13])))
	if ar == c8 {
		ek = aW
		goto bK
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ef {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ef + 1
bL:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[14])))
	cn = m.Env.PyObject_Vectorcall(m, iI, b+84, int32(-2147483647), ar)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		goto ao
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ao:
	ei = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ei {
		goto ap
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ej
	if ej != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ap:
	if cn != 0 {
		goto bM
	}
	ek = 0
bK:
	aI = ek
	aJ = 85
	aK = j
	aL = c
	aM = d
	aN = e
	aO = f
	aP = g
	aQ = h
	aR = c8
	goto e
bM:
	el = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < el {
		goto c
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = em
	if em == 0 {
		da = cn
		goto J
	}
	goto c
bH:
	iT = m.G5
	eC = 89
	if aj != 0 {
		goto bN
	}
	s = b
	t = n
	u = i
	v = eC
	w = iT
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
bJ:
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < es {
		goto aq
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = et
	if et != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	iQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[13])))
	if as == c9 {
		ez = aX
		goto bO
	}
	eu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eu + 1
bP:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[14])))
	co = m.Env.PyObject_Vectorcall(m, iS, b+84, int32(-2147483647), as)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ev {
		goto ar
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ew
	if ew != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		goto as
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ey
	if ey != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	if co != 0 {
		goto bQ
	}
	ez = 0
bO:
	dm = ez
	dn = c9
	do = 87
	goto al
bQ:
	eA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eA {
		goto c
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = eB
	if eB == 0 {
		da = co
		goto J
	}
	goto c
bN:
	iU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	iV = m.G17
	if iU != iV {
		goto bR
	}
	al = aj
bS:
	eE = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	eF = *(*int32)(unsafe.Add(a, uint32(al)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	i0 = m.G5
	aY = Fn2829(m, b+100, 3, iZ+35, eF<<25>>31+int32(uint32(eF)>>2)&7)
	a = m.M
	if aY != 0 {
		goto bT
	}
	cB = al
	cC = 0
	cD = 89
	cE = i0
	cF = c
	cG = d
	cH = e
	cI = f
	cJ = g
	cK = h
	goto m
bR:
	iW = m.G5
	eD = Fn2828(m, aj, en)
	a = m.M
	if eD != 0 {
		al = eD
		goto bS
	}
	s = b
	t = n
	u = i
	v = eC
	w = iW
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
bT:
	eG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eG {
		goto at
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eH
	if eH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eI
	i1 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[13])))
	if at == eI {
		eO = aY
		goto bU
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eJ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eJ + 1
bV:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[14])))
	cp = m.Env.PyObject_Vectorcall(m, i3, b+84, int32(-2147483647), at)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
au:
	eM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eM {
		goto av
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eN
	if eN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if cp != 0 {
		goto bW
	}
	eO = 0
bU:
	i4 = m.G5
	bZ = b
	b0 = eO
	b1 = n
	b2 = i
	b3 = 89
	b4 = i4
	b5 = k
	b6 = c
	b7 = d
	b8 = e
	b9 = f
	ca = g
	cb = h
	goto E
bW:
	eP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eP {
		goto c
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eQ
	if eQ != 0 {
		goto c
	}
	da = cp
	goto J
bD:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto aw
	}
	i7 = m.G11
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, eT, i8)
	a = m.M
	if i9 != 0 {
		goto bX
	}
	s = b
	t = n
	u = i
	v = 91
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
aw:
	eU = Fn2792(m, db)
	a = m.M
	if eU != 0 {
		Z = eU
		goto am
	}
	s = b
	t = n
	u = i
	v = 91
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bE:
	jd = m.Env.PyObject_GetAttr(m, Z, eV)
	a = m.M
	aa = jd
	goto bF
bG:
	eX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eX {
		goto ax
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eY
	if eY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	je = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jf = m.G43
	if je == jf {
		goto bY
	}
	au = 0
	e3 = -2147483647
	aZ = aa
	e4 = c3
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	jg = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[13])))
	if av == 0 {
		fd = au
		fe = aZ
		goto b0
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e5 + 1
b1:
	cq = m.Env.PyObject_Vectorcall(m, aZ, e4, e3, av)
	a = m.M
	if au == 0 {
		goto K
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e6 {
		goto K
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e7
	if e7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	e8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ay:
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	if cq != 0 {
		goto b2
	}
	fc = 0
	fd = fc
	fe = fc
b0:
	dm = fd
	dn = fe
	do = 91
	goto al
bY:
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = eZ + 1
b3:
	e0 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < e0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = e0 + 1
b4:
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e1 {
		goto aA
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e2
	if e2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	au = dd
	e3 = 2
	aZ = dc
	e4 = b + 80
	goto bZ
b2:
	ff = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ff {
		goto aB
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fg
	if fg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aB:
	jh = m.G5
	if j == jh {
		bz = c
		goto n
	}
	fh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[8])))
	de = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[9])))
	jj = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ji, de, jj)
	a = m.M
	if bw == 0 {
		goto b5
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fi {
		ab = bw
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fi + 1
	ab = bw
aC:
	jn = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[16])))
	jo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fm == 0 {
		goto b6
	}
	jp = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, ab, fl)
	a = m.M
	W = jp
b7:
	if W != 0 {
		goto b8
	}
	a6 = b
	a7 = ab
	a8 = n
	a9 = i
	ba = 93
	bb = j
	bc = k
	bd = c
	be = d
	bf = e
	bg = f
	bh = g
	bi = h
	goto F
aD:
	cB = f3
	cC = 0
	cD = 93
	cE = j
	cF = f4
	cG = d
	cH = e
	cI = f
	cJ = g
	cK = h
	goto m
n:
	f0 = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < f1 {
		ah = b
		bj = f0
		bk = i
		bl = j
		bm = k
		bn = bz
		bo = d
		bp = e
		bq = f
		br = g
		bs = h
		goto Z
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1 + 1
	ah = b
	bj = f2
	bk = i
	bl = j
	bm = k
	bn = bz
	bo = d
	bp = e
	bq = f
	br = g
	bs = h
	goto Z
b5:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto aE
	}
	jk = m.G11
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, fj, jl)
	a = m.M
	if jm != 0 {
		goto b9
	}
	s = b
	t = n
	u = i
	v = 93
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
aE:
	fk = Fn2792(m, de)
	a = m.M
	if fk != 0 {
		ab = fk
		goto aC
	}
	s = b
	t = n
	u = i
	v = 93
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b6:
	jq = m.Env.PyObject_GetAttr(m, ab, fl)
	a = m.M
	W = jq
	goto b7
b8:
	fn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fn {
		goto aF
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fo
	if fo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aF:
	jr = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[17])))
	js = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fq == 0 {
		goto ca
	}
	jt = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, j, fp)
	a = m.M
	a0 = jt
cb:
	if a0 == 0 {
		f3 = W
		f4 = c
		goto aD
	}
	jv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jw = m.G43
	if jv == jw {
		goto cc
	}
	bx = W
	a1 = 0
	fv = -2147483646
	fw = c3
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	U = Fn2785(m, bx, fw, fv)
	a = m.M
	if a1 == 0 {
		goto L
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	fz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fz {
		goto aG
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fA
	if fA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aG:
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto aH
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	if fC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aH:
	if U != 0 {
		goto ce
	}
	s = b
	t = n
	u = i
	v = 93
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
ca:
	ju = m.Env.PyObject_GetAttr(m, j, fp)
	a = m.M
	a0 = ju
	goto cb
cc:
	df = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fr {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fr + 1
cf:
	fs = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fs {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fs + 1
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aI:
	bx = df
	a1 = dg
	fv = 3
	fw = b + 80
	goto cd
ce:
	fD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jx = m.G20
	if fD == jx {
		goto ch
	}
	jy = m.G21
	if fD != jy {
		goto ci
	}
ch:
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if fE <= 1073741823 {
		goto cj
	}
	F = U
	cv = 0
	by = 0
M:
	ac = cv
	V = c
N:
	if by != 0 {
		goto ck
	}
	jB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jC = m.G20
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if jB != jC {
		goto cl
	}
	if fJ <= ac {
		goto o
	}
	jD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	di = *(*int32)(unsafe.Add(a, uint32(jD+ac<<2)))
	fK = *(*int32)(unsafe.Add(a, uint32(di)))
	if fK < 1073741824 {
		dk = di
		fM = fK
		goto aJ
	}
	dl = di
aK:
	a2 = dl
	cw = ac + 1
cm:
	if V == 0 {
		goto O
	}
	fR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fR {
		goto O
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fS
	if fS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fT
	fU = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jH
	aw = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[19])))
	if aw == fT {
		goto cn
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fV {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fV + 1
co:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[14])))
	cx = m.Env.PyObject_Vectorcall(m, jJ, b+80|4, int32(-2147483647), aw)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fW {
		goto aL
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fX
	if fX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	if cx != 0 {
		goto cp
	}
cn:
	cB = F
	cC = 0
	cD = 94
	cE = j
	cF = a2
	cG = d
	cH = e
	cI = f
	cJ = g
	cK = h
	goto m
aM:
	if 1073741823 < dh {
		F = cs
		cv = ct
		by = cu
		goto M
	}
	fI = dh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fI
	if fI != 0 {
		F = cs
		cv = ct
		by = cu
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	F = cs
	cv = ct
	by = cu
	goto M
ci:
	cr = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if cr != 0 {
		goto cq
	}
	H = 0
	I = 93
	J = j
	K = c
	L = d
	N = e
	O = f
	P = g
	Q = h
	R = U
	goto b
cj:
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	fG = 0
	cs = U
	dh = fF
	ct = fG
	cu = fG
	goto aM
cq:
	jz = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jz)+112))
	if fH == 0 {
		ax = cr
		ay = 0
		az = 93
		aA = j
		aB = c
		aC = d
		aD = e
		aE = f
		aF = g
		aG = h
		aH = U
		goto g
	}
	jA = *(*int32)(unsafe.Add(a, uint32(U)))
	cs = cr
	dh = jA
	ct = -1
	cu = fH
	goto aM
o:
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fP {
		bz = V
		goto n
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fQ
	if fQ != 0 {
		bz = V
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bz = V
	goto n
ck:
	fN = m.T0[by].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if fN != 0 {
		a2 = fN
		cw = ac
		goto cm
	}
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto o
	}
	jE = m.G22
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = Fn2839(m, fO, jF)
	a = m.M
	if jG == 0 {
		f3 = F
		f4 = V
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aJ:
	*(*int32)(unsafe.Add(a, uint32(dk))) = fM + 1
	dl = dk
	goto aK
cl:
	if fJ <= ac {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(F+16+ac<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fL {
		dl = dj
		goto aK
	}
	dk = dj
	fM = fL
	goto aJ
cp:
	fY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fY {
		ac = cw
		V = a2
		goto N
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fZ
	if fZ != 0 {
		ac = cw
		V = a2
		goto N
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	ac = cw
	V = a2
	goto N
br:
	jN = m.Env.PyObject_GetAttr(m, l, f8)
	a = m.M
	r = jN
	goto bs
bt:
	if g == 0 {
		goto P
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ga {
		goto P
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gb
	if gb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	jO = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[20])))
	jP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if gd == 0 {
		goto cr
	}
	jQ = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, l, gc)
	a = m.M
	q = jQ
cs:
	if q != 0 {
		goto ct
	}
	H = 0
	I = 74
	J = am
	K = c
	L = d
	N = e
	O = f
	P = r
	Q = l
	R = o
	goto b
cr:
	jR = m.Env.PyObject_GetAttr(m, l, gc)
	a = m.M
	q = jR
	goto cs
ct:
	if f == 0 {
		goto Q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ge {
		goto Q
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gf
	if gf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	jS = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[21])))
	jT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if gh == 0 {
		goto cu
	}
	jU = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, q, gg)
	a = m.M
	p = jU
cv:
	if p != 0 {
		goto cw
	}
	H = 0
	I = 75
	J = am
	K = c
	L = d
	N = e
	O = q
	P = r
	Q = l
	R = o
	goto b
cu:
	jV = m.Env.PyObject_GetAttr(m, q, gg)
	a = m.M
	p = jV
	goto cv
cw:
	if e == 0 {
		goto R
	}
	gi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gi {
		goto R
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gj
	if gj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	jW = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[22])))
	jX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if gl == 0 {
		goto cx
	}
	jY = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, q, gk)
	a = m.M
	E = jY
cy:
	if E != 0 {
		goto cz
	}
	H = 0
	I = 76
	J = am
	K = c
	L = d
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
cx:
	jZ = m.Env.PyObject_GetAttr(m, q, gk)
	a = m.M
	E = jZ
	goto cy
cz:
	if d == 0 {
		goto S
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gm {
		goto S
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gn
	if gn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	gp = m.Env.PySet_Contains(m, k, p)
	a = m.M
	if -1 < gp {
		gs = gp
		goto aN
	}
	gq = 0
	gr = Fn2840(m, k, p)
	a = m.M
	if gq <= gr {
		gs = gr
		goto aN
	}
	H = gq
	I = 77
	J = 0
	K = c
	L = E
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
aN:
	if gs != 0 {
		goto p
	}
	j0 = m.Env.PySet_Add(m, k, p)
	a = m.M
	if j0 != -1 {
		goto cA
	}
	bX = 78
	bY = am
	goto f
p:
	gO = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[8])))
	ds = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[23])))
	kd = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, kc, ds, kd)
	a = m.M
	if bC == 0 {
		goto cB
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gP {
		af = bC
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gP + 1
	af = bC
aO:
	kh = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[24])))
	ki = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if gT == 0 {
		goto cC
	}
	kj = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, af, gS)
	a = m.M
	X = kj
cD:
	if X != 0 {
		goto cE
	}
	bE = af
	bF = 80
	bG = 0
	bH = c
	bI = E
	bJ = p
	bK = q
	bL = r
	bM = l
	bN = o
	goto ab
cA:
	gt = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[8])))
	dp = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[23])))
	j2 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, j1, dp, j2)
	a = m.M
	if bA == 0 {
		goto cF
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gu {
		ad = bA
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gu + 1
	ad = bA
aP:
	j6 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[25])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if gy == 0 {
		goto cG
	}
	j8 = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ad, gx)
	a = m.M
	ae = j8
cH:
	gz = 79
	if ae == 0 {
		hq = ad
		hr = gz
		hs = am
		goto ad
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gA {
		goto aQ
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gB
	if gB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	ka = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kb = m.G43
	if ka == kb {
		goto cI
	}
	bB = ae
	a3 = 0
	gG = -2147483647
	gH = c3
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	cz = Fn2785(m, bB, gH, gG)
	a = m.M
	if a3 == 0 {
		goto T
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gI {
		goto T
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gJ
	if gJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
T:
	gK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gK {
		goto aR
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gL
	if gL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aR:
	if cz != 0 {
		goto cK
	}
	bX = gz
	bY = 0
	goto f
cF:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto cL
	}
	j3 = m.G11
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, gv, j4)
	a = m.M
	if j5 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gw = Fn2792(m, dp)
	a = m.M
	if gw == 0 {
		goto ac
	}
	ad = gw
	goto aP
cG:
	j9 = m.Env.PyObject_GetAttr(m, ad, gx)
	a = m.M
	ae = j9
	goto cH
cI:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gC {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = gC + 1
cM:
	gD = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gD {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = gD + 1
cN:
	gE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gE {
		goto aS
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gF
	if gF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	bB = dq
	a3 = dr
	gG = 2
	gH = b + 80
	goto cJ
cK:
	gM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gM {
		goto p
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gN
	if gN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto p
cB:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto cO
	}
	ke = m.G11
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, gQ, kf)
	a = m.M
	if kg == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	gR = Fn2792(m, ds)
	a = m.M
	if gR == 0 {
		goto ae
	}
	af = gR
	goto aO
cC:
	kk = m.Env.PyObject_GetAttr(m, af, gS)
	a = m.M
	X = kk
	goto cD
cE:
	gU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gU {
		goto aT
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gV
	if gV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	kl = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[26])))
	km = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if gX == 0 {
		goto cP
	}
	kn = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l, gW)
	a = m.M
	a4 = kn
cQ:
	gY = 80
	if a4 != 0 {
		goto cR
	}
	hq = X
	hr = gY
	hs = 0
	goto ad
cP:
	ko = m.Env.PyObject_GetAttr(m, l, gW)
	a = m.M
	a4 = ko
	goto cQ
cR:
	kp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kq = m.G43
	if kp == kq {
		goto cS
	}
	bD = X
	g3 = -2147483645
	g4 = b + 80 | 4
	a5 = 0
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	ag = Fn2785(m, bD, g4, g3)
	a = m.M
	if a5 == 0 {
		goto U
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g5 {
		goto U
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g6
	if g6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	g7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g7 {
		goto aU
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g8
	if g8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aU:
	g9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g9 {
		goto aV
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ha
	if ha != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aV:
	dv = 0
	if ag == dv {
		bX = gY
		bY = dv
		goto f
	}
	if c == 0 {
		goto V
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto V
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	G = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if G != 0 {
		goto cU
	}
	H = 0
	I = 81
	J = dv
	K = ag
	L = E
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
cS:
	dt = *(*int32)(unsafe.Add(a, uint32(X)+8))
	du = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < gZ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = gZ + 1
cV:
	g0 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < g0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = g0 + 1
cW:
	g1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g1 {
		goto aW
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g2
	if g2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aW:
	bD = dt
	g3 = 4
	g4 = b + 80
	a5 = du
	goto cT
cU:
	hd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hd {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hd + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	he = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < he {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = he + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	hf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hf {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hf + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = E
	hg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hg {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hg + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ag
	hh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hh <= cA {
		goto aX
	}
	if cA <= hh>>1 {
		goto aX
	}
	hi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hi {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hi + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cA + 1
	kr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(kr+cA<<2))) = G
c2:
	hk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hk {
		c = ag
		d = E
		e = p
		f = q
		g = r
		h = l
		Y = cy
		goto H
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hl
	if hl != 0 {
		c = ag
		d = E
		e = p
		f = q
		g = r
		h = l
		Y = cy
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = ag
	d = E
	e = p
	f = q
	g = r
	h = l
	Y = cy
	goto H
aX:
	ks = m.Env.PyList_Append(m, i, G)
	a = m.M
	if ks != -1 {
		goto c2
	}
	hj = 0
	ax = G
	ay = hj
	az = 81
	aA = hj
	aB = ag
	aC = E
	aD = p
	aE = q
	aF = r
	aG = l
	aH = o
	goto g
}
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, gY, b, c, gZ, g0, cf, bm, g1, g2, g3, K, cg, bn, g4, g5 int32
	var p, ch, ci, cj, ck, g6, g7, g8, g9, cl, cm, cn, co, cp, am, ha int32
	var aI, hb, cq, hc, hd, j, cr, he, hf, cs, bo, hg, ct, cu, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, cv, hq, hr, L, cw, cx, hs, cy, cz int32
	var ht, bp, hu, an, cA, cB, hv, hw, hx, cC, y, hy, cD, hz, cE, hA int32
	var hB, q, bq, cF, cG, hC, hD, aJ, aK, cH, cI, cJ, cK, cL, ao, cM int32
	var X, cN, N, cO, cP, cQ, cR, cS, cT, hE, cU, br, hF, cV, hG, hH int32
	var cW, cX, cY, cZ, Y, c0, bs, hI, hJ, o, c1, c2, c3, c4, hK, hL int32
	var bt, c5, bu, c6, c7, c8, c9, hM, da, bv, hN, db, hO, hP, k, bw int32
	var hQ, hR, ap, dc, aL, dd, hS, de, hT, hU, hV, bx, aM, df, dg, dh int32
	var di, hW, by, F, hX, dj, aq, dk, aN, dl, hY, aO, aP, ar, hZ, dm int32
	var bz, dn, do, aQ, dp, dq, bA, bB, bC, dr, ds, dt, Z, aa, h0, du int32
	var bD, h1, dv, h2, h3, r, dw, h4, h5, h6, dx, as, dy, dz, dA, dB int32
	var dC, bE, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, dD, ii, ij, dE int32
	var aR, dF, dG, ik, O, bF, bG, il, dH, bH, im, dI, in, io, l, dJ int32
	var dK, ip, iq, ir, at, dL, bI, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, aS, dW, dX, dY, aT, dZ, d0, is, bJ, it, d1, bK, iu, d2, iv int32
	var iw, P, d3, ix, iy, d4, d5, d6, ab, d7, d8, iz, iA, s, d9, ea int32
	var iB, iC, iD, iE, eb, ec, aU, bL, bM, ed, ee, ef, iF, aV, eg, iG int32
	var iH, eh, ei, G, aW, ac, bN, ad, H, bO, ej, ae, ek, af, el, z int32
	var d, em, iI, bP, iJ, au, en, eo, iK, iL, iM, ep, A, iN, eq, iO int32
	var er, iP, iQ, e, es, et, iR, iS, iT, iU, eu, iV, ev, bQ, ew, bR int32
	var bS, ex, ey, bT, ez, iW, av, eA, bU, bV, eB, iX, eC, bW, ag, iY int32
	var iZ, i0, aX, bX, eD, bY, eE, i1, eF, bZ, eG, i2, eH, aw, b0, i3 int32
	var aY, eI, eJ, i4, i5, aZ, eK, eL, eM, eN, eO, eP, ax, eQ, ah, eR int32
	var b1, i6, i7, t, eS, eT, a0, i8, i9, ja, jb, eU, eV, eW, eX, eY int32
	var ai, eZ, ay, jc, jd, u, e0, e1, je, jf, jg, jh, e2, e3, e4, e5 int32
	var ji, e6, b2, jj, e7, jk, jl, Q, b3, jm, jn, R, e8, e9, jo, fa int32
	var b4, jp, fb, jq, jr, fc, fd, fe, ff, fg, aj, a1, a2, js, jt, a3 int32
	var fh, fi, fj, fk, fl, fm, a4, S, T, I, J, az, fn, a5, fo, fp int32
	var fq, fr, fs, ft, U, V, a6, fu, fv, fw, a7, fx, fy, fz, fA, fB int32
	var fC, fD, a8, fE, fF, fG, B, ju, b5, jv, fH, fI, b6, fJ, aA, fK int32
	var b7, fL, v, w, a9, jw, ba, jx, fM, b8, jy, fN, jz, jA, W, jB int32
	var jC, fO, fP, fQ, ak, fR, fS, jD, jE, x, fT, fU, fV, jF, jG, jH int32
	var jI, fW, fX, fY, fZ, b9, ca, cb, f0, bb, f1, f2, f3, f4, f5, f6 int32
	var bc, f7, f8, f9, bd, ga, gb, gc, be, gd, ge, cc, gf, gg, gh, gi int32
	var gj, gk, bf, gl, gm, gn, gp, gq, gr, gs, al, bg, bh, jJ, jK, bi int32
	var gt, gu, gv, gw, gx, gy, aB, gz, bj, n, gA, gB, gC, gD, jL, gE int32
	var cd, jM, gF, jN, jO, gG, gH, gI, gJ, jP, gK, jQ, jR, f, g, h int32
	var jS, aC, aD, aE, aF, gL, gM, C, D, E, bk, gN, gO, gP, gQ, aG int32
	var aH, bl, gR, gS, jT, gT, ce, jU, gU, gV int32
	var jV, jW, gW, gX int64
	var jX float64
	_, _, _ = i5, jt, jK
	i = 0
	gY = m.G0
	b = gY - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gZ {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
		gU = b
		gV = i
	}
a5:
	m.G0 = gU + 64
	return gV
aa:
	jU = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	gU = ce
	gV = jU
	goto a5
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3044(m, l0)
	a = m.M
	ce = b
	goto aa
f:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl == 0 {
		goto m
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gR {
		goto m
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gS
	if gS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	jT = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if jT == 0 {
		goto b
	}
	gT = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, gT+62310, aH, gT+1449)
	a = m.M
	goto b
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bk == 0 {
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		goto n
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gO
	if gO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	if E == 0 {
		aG = C
		aH = D
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gP {
		aG = C
		aH = D
		goto f
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gQ
	if gQ != 0 {
		aG = C
		aH = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aG = C
	aH = D
	goto f
ab:
	if aD == 0 {
		C = aC
		D = aE
		E = aF
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gL {
		C = aC
		D = aE
		E = aF
		goto c
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gM
	if gM != 0 {
		C = aC
		D = aE
		E = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	C = aC
	D = aE
	E = aF
	goto c
a:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aC = f
	aD = jS
	aE = g
	aF = h
	goto ab
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	gA = 397
	if n != 0 {
		goto a6
	}
	f = l1
	g = gA
	h = 0
	goto a
ac:
	f = l1
	g = 401
	h = 0
	goto a
o:
	H = *(*int32)(unsafe.Add(a, uint32(G)+88))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if H != 0 {
		goto a7
	}
	ej = 0
	z = ej
	d = ej
p:
	em = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[27])))
	bP = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[28])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iI, bP, iJ)
	a = m.M
	if au == 0 {
		goto a8
	}
	en = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < en {
		A = au
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = en + 1
	A = au
ad:
	iN = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[29])))
	iO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if er == 0 {
		goto a9
	}
	iP = m.T0[er].(func(*base.Module, int32, int32) int32)(m, A, eq)
	a = m.M
	e = iP
ba:
	if e != 0 {
		goto bb
	}
	S = A
	T = 410
e:
	I = 0
	J = S
	az = T
k:
	fn = *(*int32)(unsafe.Add(a, uint32(G)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bN
	if a5 == 0 {
		goto q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fo {
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fp
	if fp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	if ac == 0 {
		goto r
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fq {
		goto r
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fr
	if fr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fs {
		goto s
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft
	if ft != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 == V {
		goto t
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fu {
		goto t
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fv
	if fv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fw
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7 == fw {
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fx {
		goto u
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fy
	if fy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
u:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	if I == fz {
		goto v
	}
	fA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fA {
		goto v
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fB
	if fB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if J == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fC {
		goto w
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fD
	if fD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a8 == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	fG = *(*int32)(unsafe.Add(a, uint32(U)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fG)))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ju
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	if B == b5 {
		goto bc
	}
	jv = m.G5
	if B != jv {
		goto bd
	}
bc:
	if B == 0 {
		goto y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fH {
		goto y
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fI
	if fI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	fL = 0
	v = fL
	w = fL
	a9 = b5
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	Fn3215(m, U, b+28, b+32, b+36)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = jw
bf:
	jx = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[30])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fN == 0 {
		goto bg
	}
	jz = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, b8, fM)
	a = m.M
	W = jz
bh:
	if W != 0 {
		goto bi
	}
	b9 = ba
	ca = 0
	cb = 423
ae:
	f0 = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	if bb == 0 {
		goto z
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f1 {
		goto z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f2
	if f2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	if w == 0 {
		goto A
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f3 {
		goto A
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f4
	if f4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto B
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bc == 0 {
		goto C
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f7 {
		goto C
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f8
	if f8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f9
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bd == f9 {
		goto D
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ga {
		goto D
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gb
	if gb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
D:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gc
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be == gc {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gd {
		goto E
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ge
	if ge != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	gz = cb
	bj = cc
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	f = U
	g = gz
	h = bj
	goto a
af:
	il = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[31])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	im = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if dI == 0 {
		goto bk
	}
	in = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, bH, dH)
	a = m.M
	l = in
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	dJ = 409
	if l == 0 {
		G = l1
		aW = dJ
		ac = O
		bN = bF
		ad = bG
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dK {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dK + 1
bm:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ip
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	at = m.Env.PyObject_VectorcallMethod(m, ir, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	if dL < 1073741824 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
F:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dP
	if at == dP {
		G = l1
		aW = dJ
		ac = O
		bN = bF
		ad = bG
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ag:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS
	if O == dS {
		goto G
	}
	dT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dV
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aS == dV {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dW {
		goto H
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dX
	if dX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dY
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aT == dY {
		goto I
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dZ {
		goto I
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d0
	if d0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bJ = is
bo:
	it = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[30])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if d2 == 0 {
		goto bp
	}
	iv = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, bK, d1)
	a = m.M
	P = iv
bq:
	d3 = 423
	if P != 0 {
		goto br
	}
	aU = bJ
	bL = 0
	bM = d3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	aC = l1
	aD = aU
	aE = bM
	aF = 0
	goto ab
bs:
	dF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ct != 0 {
		goto bt
	}
	dG = dF
bu:
	ik = m.Env.PyLong_FromLong(m, dG+-1)
	a = m.M
	n = ik
	goto d
ai:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn2999(m, aa)
	a = m.M
	Fn2999(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	Fn2999(m, aa)
	a = m.M
	Fn3225(m, Z, b+12, b+8, b+4)
	a = m.M
	Fn3215(m, Z, b+24, b+20, b+16)
	a = m.M
	h0 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[31])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if dv == aa {
		goto bv
	}
	h2 = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, bD, du)
	a = m.M
	r = h2
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	if r == 0 {
		goto aj
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dw + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h4
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[32])))
	dx = 0
	as = m.Env.PyObject_VectorcallMethod(m, h6, b+56, int32(-2147483646), dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	Fn2999(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dA
	if as == dA {
		goto aj
	}
	dB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3226(m, Z, h7, h8, h9)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3061(m, Z, ia, ib, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	dE = 407
by:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	G = Z
	aW = dE
	ac = dr
	bN = ds
	ad = dt
	goto o
a4:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB
	if l2 != 0 {
		O = bA
		bF = bC
		bG = bB
		goto af
	}
	dr = bA
	ds = bC
	dt = bB
	goto ai
a3:
	g0 = m.G5
	if l2 == g0 {
		goto bz
	}
	cf = 386
	bm = 0
	if l2 == bm {
		f = l1
		g = cf
		h = bm
		goto a
	}
	g1 = m.G1
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	m.Env.PyErr_SetString(m, g3, g1+64609)
	a = m.M
	f = l1
	g = cf
	h = bm
	goto a
bz:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cg + 1
bA:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	p = m.Env.PyObject_VectorcallMethod(m, g5, b+56, int32(-2147483647), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		goto am
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if ci != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj
	ck = 395
	if p == cj {
		f = l1
		g = ck
		h = bn
		goto a
	}
	g6 = m.G31
	if p == g6 {
		goto an
	}
	g7 = m.G30
	if p == g7 {
		goto an
	}
	g8 = m.G5
	if p != g8 {
		goto bB
	}
an:
	g9 = m.G31
	cn = base.B2i32(p == g9)
bC:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto ao
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if cn != 0 {
		goto bD
	}
	hb = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[30])))
	if aI == 0 {
		goto bE
	}
	hc = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, am, cq)
	a = m.M
	j = hc
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if j != 0 {
		goto bG
	}
	C = l1
	D = 397
	E = 0
	goto c
bB:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cm < cl {
		f = l1
		g = ck
		h = cl
		goto a
	}
	cn = cm
	goto bC
bD:
	hp = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[31])))
	if aI == 0 {
		goto bH
	}
	hq = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, am, cv)
	a = m.M
	L = hq
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	if L != 0 {
		goto bJ
	}
	f = l1
	g = 400
	h = 0
	goto a
bE:
	hd = m.Env.PyObject_GetAttr(m, am, cq)
	a = m.M
	j = hd
	goto bF
bG:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	he = m.G36
	hf = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[34])))
	if cr != he {
		goto bK
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bo&1 == 0 {
		goto bL
	}
	hg = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	n = hg
	goto d
bK:
	hm = m.G35
	if cr != hm {
		goto bM
	}
	jX = *(*float64)(unsafe.Add(a, uint32(j)+8))
	hn = m.Env.PyFloat_FromDouble(m, base.F64_add(jX, float64(-1)))
	a = m.M
	n = hn
	goto d
bL:
	ct = bo & 2
	cu = int32(uint32(bo) >> 3)
	if cu == 1 {
		goto bs
	}
	if cu != 2 {
		goto bN
	}
	jV = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	jW = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	gW = jV<<30 | jW
	if ct != 0 {
		goto bO
	}
	gX = gW
bP:
	hh = m.Env.PyLong_FromLongLong(m, gX+-1)
	a = m.M
	n = hh
	goto d
bN:
	hi = m.G36
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+48))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	hl = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, j, cs)
	a = m.M
	n = hl
	goto d
bO:
	gX = 0 - gW
	goto bP
bM:
	ho = m.Env.PyNumber_InPlaceSubtract(m, j, cs)
	a = m.M
	n = ho
	goto d
bH:
	hr = m.Env.PyObject_GetAttr(m, am, cv)
	a = m.M
	L = hr
	goto bI
bJ:
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		goto ap
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cx
	if cx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hs = m.G5
	if L != hs {
		goto bQ
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	cz = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[27])))
	bp = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[35])))
	hu = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ht, bp, hu)
	a = m.M
	if an == cy {
		goto bR
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		y = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cA + 1
	y = an
aq:
	hy = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[36])))
	hz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if cE == 0 {
		goto bS
	}
	hA = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, y, cD)
	a = m.M
	q = hA
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	bq = 401
	if q == 0 {
		f = l1
		g = bq
		h = y
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto ar
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	hC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hD = m.G43
	if hC == hD {
		goto bU
	}
	cL = -2147483648
	ao = q
	cM = b + 60
	X = 0
bV:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	N = Fn3032(m, ao, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	if X == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto as
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS
	if cS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	if N == cT {
		f = l1
		g = bq
		h = cQ
		goto a
	}
	hE = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[31])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hF)+76))
	if cV == 0 {
		goto bW
	}
	hG = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, br, cU, N)
	a = m.M
	cW = hG
bX:
	cX = 0
	if cW < cX {
		f = l1
		g = bq
		h = cX
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto at
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
bQ:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0 + 1
bY:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	o = m.Env.PyObject_VectorcallMethod(m, hJ, b+56, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto au
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	if o != 0 {
		goto bZ
	}
	f = l1
	g = 402
	h = bs
	goto a
bR:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto b0
	}
	hv = m.G11
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, cB, hw)
	a = m.M
	if hx == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	cC = Fn3040(m, bp)
	a = m.M
	if cC == 0 {
		goto ac
	}
	y = cC
	goto aq
bS:
	hB = m.Env.PyObject_GetAttr(m, y, cD)
	a = m.M
	q = hB
	goto bT
bU:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cH {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cH + 1
b1:
	cI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cI {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cI + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto av
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	cL = 1
	ao = aK
	cM = b + 56
	X = aJ
	goto bV
bW:
	hH = m.Env.PyObject_SetAttr(m, br, cU, N)
	a = m.M
	cW = hH
	goto bX
bZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c3 + 1
b3:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bt = m.Env.PyObject_VectorcallMethod(m, hL, b+56, int32(-2147483647), c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c5 < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
K:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c9
	if bt != 0 {
		goto b5
	}
	C = l1
	D = 402
	E = c9
	goto c
b4:
	bu = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c7 = bu
b7:
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto K
b6:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto K
	}
	c7 = c6
	goto b7
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	hM = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[31])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if db == 0 {
		goto b8
	}
	hO = m.T0[db].(func(*base.Module, int32, int32) int32)(m, bv, da)
	a = m.M
	k = hO
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	bw = 403
	if k != 0 {
		goto ca
	}
	f = l1
	g = bw
	h = 0
	goto a
b8:
	hP = m.Env.PyObject_GetAttr(m, bv, da)
	a = m.M
	k = hP
	goto b9
ca:
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hR = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hQ != hR {
		goto cb
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dc <= aL {
		goto aw
	}
	if aL <= dc>>1 {
		goto aw
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dd {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aL + 1
	hS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(hS+aL<<2))) = ap
l:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	by = hW
cd:
	F = *(*int32)(unsafe.Add(a, uint32(by)))
	if F == 0 {
		goto ce
	}
	hX = m.G5
	if F != hX {
		goto cf
	}
ce:
	dj = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if dj != 0 {
		by = dj
		goto cd
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	aO = aq
	aP = aq
	ar = aq
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = Fn3212(m, l0, hZ, b+52)
	a = m.M
	if dm == 1 {
		goto ch
	}
	if dm != 0 {
		dr = aO
		ds = aP
		dt = ar
		goto ai
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dn {
		goto ay
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = do
	if do != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	O = aO
	bF = aP
	bG = ar
	goto af
cb:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bx = 0
	aM = m.Env.PyObject_VectorcallMethod(m, hV, b+56, int32(-2147483646), bx)
	a = m.M
	if aM == bx {
		f = l1
		g = bw
		h = bx
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto l
aw:
	de = 0
	hT = m.Env.PyList_Append(m, k, ap)
	a = m.M
	if de <= hT {
		goto l
	}
	f = l1
	g = bw
	h = de
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dk + 1
ci:
	aN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	dl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dl {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dl + 1
cj:
	hY = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aO = aN
	aP = F
	ar = hY
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dp {
		goto L
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dq
	if dq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ce = b
	goto aa
bv:
	h3 = m.Env.PyObject_GetAttr(m, bD, du)
	a = m.M
	r = h3
	goto bw
aj:
	id = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3226(m, Z, id, ie, ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2999(m, ih)
	a = m.M
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dD
	ii = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2999(m, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dD
	ij = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2999(m, ij)
	a = m.M
	dE = 409
	goto by
bt:
	dG = 0 - dF
	goto bu
bk:
	io = m.Env.PyObject_GetAttr(m, bH, dH)
	a = m.M
	l = io
	goto bl
bn:
	bI = dL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dN = bI
cl:
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto F
ck:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		goto F
	}
	dN = dM
	goto cl
cm:
	iF = m.G31
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eg = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < eg {
		goto cn
	}
	iG = m.G31
	*(*int32)(unsafe.Add(a, uint32(iG))) = eg + 1
cn:
	iH = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iH
	if aV == 0 {
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eh {
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ei
	if ei != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto b
bp:
	iw = m.Env.PyObject_GetAttr(m, bK, d1)
	a = m.M
	P = iw
	goto bq
az:
	goto cm
aA:
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	if ed != 0 {
		bJ = 0
		goto bo
	}
	goto az
br:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[40])))
	d4 = Fn3258(m, P, iy)
	a = m.M
	if d4 < 0 {
		aU = bJ
		bL = P
		bM = d3
		goto ah
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	if d4 == 0 {
		goto az
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d7 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d7 + 1
co:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	s = m.Env.PyObject_VectorcallMethod(m, iA, b+56, int32(-2147483647), d8)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto aD
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea
	if ea != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	if s == 0 {
		aG = l1
		aH = 424
		goto f
	}
	iB = m.G31
	if s == iB {
		goto aE
	}
	iC = m.G30
	if s == iC {
		goto aE
	}
	iD = m.G5
	if s != iD {
		goto cp
	}
aE:
	iE = m.G31
	ed = base.B2i32(s == iE)
	goto aA
cp:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if eb <= ec {
		ed = ec
		goto aA
	}
	aU = eb
	bL = s
	bM = 424
	goto ah
a7:
	ae = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	ek = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ek {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ek + 1
cq:
	af = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if af == 0 {
		z = 0
		d = ae
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		z = af
		d = ae
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = el + 1
	z = af
	d = ae
	goto p
aF:
	S = 0
	T = 410
	goto e
a8:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto cr
	}
	iK = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, eo, iL)
	a = m.M
	if iM == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	ep = Fn3040(m, bP)
	a = m.M
	if ep == 0 {
		goto aF
	}
	A = ep
	goto ad
a9:
	iQ = m.Env.PyObject_GetAttr(m, A, eq)
	a = m.M
	e = iQ
	goto ba
bb:
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	if d == e {
		aY = 1
		goto M
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+84))
	if -1 < iS {
		goto N
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if iT&64 == 0 {
		goto N
	}
	iU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < eu {
		goto aH
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if iV&64 == 0 {
		goto aH
	}
	ev = 1
	if d == e {
		av = ev
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bQ == 0 {
		goto cs
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if 1 <= ew {
		goto ct
	}
	eA = 0
cu:
	aY = eA
M:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	if H == 0 {
		goto aJ
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if i4 == z {
		goto aJ
	}
	i5 = m.Env.PyException_SetTraceback(m, H, z)
	a = m.M
aJ:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = H
	if aZ == 0 {
		goto O
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eK {
		goto O
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eL
	if eL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
O:
	if d == 0 {
		goto P
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto P
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if z == 0 {
		goto Q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	if aY == ax {
		S = ax
		T = aW
		goto e
	}
	eQ = m.G1
	Fn3033(m, eQ+62286, aW, eQ+1449)
	a = m.M
	Fn3215(m, G, b+40, b+48, b+44)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eR {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eR + 1
cv:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	t = m.Env.PyObject_VectorcallMethod(m, i7, b+56, int32(-2147483647), b1)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eS {
		goto aK
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eT
	if eT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aK:
	a0 = 412
	if t == 0 {
		S = b1
		T = a0
		goto e
	}
	i8 = m.G31
	if t == i8 {
		goto aL
	}
	i9 = m.G30
	if t == i9 {
		goto aL
	}
	ja = m.G5
	if t != ja {
		goto cw
	}
aL:
	jb = m.G31
	eW = base.B2i32(t == jb)
cx:
	eX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eX {
		goto aM
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eY
	if eY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	if eW == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eZ {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ + 1
cy:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	u = m.Env.PyObject_VectorcallMethod(m, jd, b+56, int32(-2147483647), ay)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		goto aN
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	if u == 0 {
		S = ay
		T = a0
		goto e
	}
	je = m.G31
	if u == je {
		goto aO
	}
	jf = m.G30
	if u == jf {
		goto aO
	}
	jg = m.G5
	if u != jg {
		goto cz
	}
aO:
	jh = m.G31
	e3 = base.B2i32(u == jh)
cA:
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e4 {
		goto aP
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e5
	if e5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	if e3 != 0 {
		goto h
	}
	ji = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[30])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if e7 == 0 {
		goto cB
	}
	jk = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, b2, e6)
	a = m.M
	Q = jk
cC:
	b3 = 417
	if Q == 0 {
		S = ay
		T = b3
		goto e
	}
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[34])))
	R = Fn3249(m, Q, jn, 1)
	a = m.M
	if R == 0 {
		I = Q
		J = ay
		az = b3
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e8 {
		goto aQ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e9
	if e9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aQ:
	jo = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[30])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jp)+76))
	if fb == 0 {
		goto cD
	}
	jq = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, b4, fa, R)
	a = m.M
	fc = jq
cE:
	fd = 0
	if fd <= fc {
		goto cF
	}
	I = fd
	J = R
	az = b3
	goto k
N:
	i3 = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aY = i3
	goto M
aH:
	if eu&67108864 == 0 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bU {
		goto cG
	}
	b0 = 0
aR:
	aY = b0
	goto M
g:
	eA = av
	goto cu
cs:
	bT = d
cH:
	if bT == 0 {
		goto cI
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if ez != e {
		bT = ez
		goto cH
	}
	av = ev
	goto g
ct:
	bR = bQ + 16
	bS = ew + -1
cJ:
	ex = *(*int32)(unsafe.Add(a, uint32(bR)))
	ey = base.B2i32(ex == e)
	if ex == e {
		av = ey
		goto g
	}
	if bS != 0 {
		bR = bR + 4
		bS = bS + -1
		goto cJ
	}
	av = ey
	goto g
cI:
	iW = m.G14
	av = base.B2i32(e == iW)
	goto g
cG:
	bV = e + 16
	eB = bU
cK:
	iX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if d == iX {
		goto cL
	}
	eC = eB + -1
	if eC != 0 {
		bV = bV + 4
		eB = eC
		goto cK
	}
	bW = 0
cM:
	ag = *(*int32)(unsafe.Add(a, uint32(e+16+bW<<2)))
	iY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if -1 < iZ {
		goto i
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if i0&64 == 0 {
		goto i
	}
	aX = 1
	if d == ag {
		aw = aX
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bX == 0 {
		goto cN
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if eD < 1 {
		goto i
	}
	bY = bX + 16
	eE = eD
cO:
	i1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i1 == ag {
		aw = aX
		goto j
	}
	eF = eE + -1
	if eF == 0 {
		goto i
	}
	bY = bY + 4
	eE = eF
	goto cO
cL:
	b0 = 1
	goto aR
j:
	b0 = aw
	goto aR
cP:
	aw = 0
	goto j
i:
	eH = bW + 1
	if eH != bU {
		bW = eH
		goto cM
	}
	goto cP
cN:
	bZ = d
cQ:
	if bZ == 0 {
		goto cR
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if eG != ag {
		bZ = eG
		goto cQ
	}
	aw = aX
	goto j
cR:
	i2 = m.G14
	if ag == i2 {
		aw = aX
		goto j
	}
	goto i
cw:
	eU = 0
	eV = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eV < eU {
		I = t
		J = eU
		az = a0
		goto k
	}
	eW = eV
	goto cx
h:
	fg = m.Env.PyThreadState_Get(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a2 == 0 {
		goto aS
	}
	js = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if js == aj {
		goto aS
	}
	jt = m.Env.PyException_SetTraceback(m, a2, aj)
	a = m.M
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(fg)+88))
	*(*int32)(unsafe.Add(a, uint32(fg)+88)) = a2
	if a3 == 0 {
		goto R
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fh {
		goto R
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fi
	if fi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
R:
	if a1 == 0 {
		goto S
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		goto S
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	if fk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
S:
	if aj == 0 {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	S = a4
	T = 418
	goto e
cz:
	e2 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= e2 {
		e3 = e2
		goto cA
	}
	I = u
	J = 0
	az = a0
	goto k
cB:
	jl = m.Env.PyObject_GetAttr(m, b2, e6)
	a = m.M
	Q = jl
	goto cC
cD:
	jr = m.Env.PyObject_SetAttr(m, b4, fa, R)
	a = m.M
	fc = jr
	goto cE
cF:
	fe = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fe {
		goto h
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ff
	if ff != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto h
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fJ + 1
cS:
	aA = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aA != 0 {
		goto cT
	}
	b7 = 0
aT:
	v = b7
	w = b6
	a9 = B
	goto be
cT:
	fK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fK {
		b7 = aA
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fK + 1
	b7 = aA
	goto aT
cU:
	gk = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gl
	if bf == gl {
		goto U
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gm {
		goto U
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gn
	if gn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
U:
	if w == 0 {
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if v == 0 {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bh == 0 {
		goto aU
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if jJ == al {
		goto aU
	}
	jK = m.Env.PyException_SetTraceback(m, bh, al)
	a = m.M
aU:
	bi = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = bh
	if bi == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
X:
	if bg == 0 {
		goto Y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gv {
		goto Y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gw
	if gw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Y:
	if al == 0 {
		goto Z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gx {
		goto Z
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gy
	if gy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	gz = az
	bj = aB
	goto bj
bg:
	jA = m.Env.PyObject_GetAttr(m, b8, fM)
	a = m.M
	W = jA
	goto bh
aV:
	goto cU
aW:
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gg {
		goto aX
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	if gh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aX:
	gi = 0
	if gf != 0 {
		ba = gi
		goto bf
	}
	gj = gi
	goto aV
bi:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[40])))
	fO = Fn3258(m, W, jC)
	a = m.M
	if !(0 <= fO) {
		b9 = ba
		ca = W
		cb = 423
		goto ae
	}
	fP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fP {
		goto aY
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fQ
	if fQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aY:
	if fO == 0 {
		gj = ba
		goto aV
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fR + 1
cV:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fS
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	x = m.Env.PyObject_VectorcallMethod(m, jE, b+56, int32(-2147483647), fS)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fT {
		goto aZ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fU
	if fU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aZ:
	if x != 0 {
		goto cW
	}
	fV = 0
	fY = fV
	fZ = fV
cX:
	b9 = fY
	ca = fZ
	cb = 424
	goto ae
cW:
	jF = m.G31
	if x == jF {
		goto a0
	}
	jG = m.G30
	if x == jG {
		goto a0
	}
	jH = m.G5
	if x != jH {
		goto cY
	}
a0:
	jI = m.G31
	gf = base.B2i32(x == jI)
	goto aW
cY:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fW <= fX {
		gf = fX
		goto aW
	}
	fY = fW
	fZ = x
	goto cX
a6:
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto a1
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a1:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	jL = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[30])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if gF == gD {
		goto cZ
	}
	jN = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, cd, gE, n)
	a = m.M
	gG = jN
c0:
	gH = 0
	if gG < gH {
		f = l1
		g = gA
		h = gH
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gI {
		goto a2
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gJ
	if gJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	jP = m.G31
	gK = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < gK {
		goto c1
	}
	jQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(jQ))) = gK + 1
c1:
	jR = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jR
	goto b
cZ:
	jO = m.Env.PyObject_SetAttr(m, cd, gE, n)
	a = m.M
	gG = jO
	goto c0
}
func Fn4090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aa, b, ab, p, q, u, ac, ad, e, h, ae, af, ag, i, v int32
	var d, ah, w, ai, x, aj, ak, j, al, am, an, y, z, ao, ap, A int32
	var B, f, aq, ar, as, C, D, E, k, r, at, au, av, F, G, aw int32
	var ax, c, H, I, J, K, L, ay, az, l, N, s, O, P, Q, R int32
	var S, T, U, V, n, W, g, X, Y, Z, o int32
	var aA int64
	_, _ = ag, an
	t = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == t {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 98896
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+98279, b)
	a = m.M
a:
	Z = m.G1
	Fn3792(m, Z+60813, 1241, Z+969)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
h:
	B = 0
	if B <= A {
		goto o
	}
	n = 1242
d:
	W = m.G1
	Fn3792(m, W+60813, n, W+969)
	a = m.M
	g = B
i:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		o = g
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = g
	goto c
p:
	ao = m.G5
	ap = m.Env.PyObject_SetAttr(m, d, w, ao)
	a = m.M
	A = ap
	goto h
q:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	ah = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[45])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if x == 0 {
		goto p
	}
	aj = m.G5
	ak = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, d, w, aj)
	a = m.M
	A = ak
	goto h
f:
	if l2 != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	d = i
	goto b
g:
	ac = m.G1
	ad = Fn3958(m, l3, l1+l2<<2, b+64, b+60, l2, p, ac+61545)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < 0 {
		goto q
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+98279, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		aq = m.G1
		ar = m.G6
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		m.Env.PyErr_SetString(m, as, aq+46286)
		a = m.M
		n = 1243
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
	if r != at {
		goto t
	}
	F = 24
u:
	G = *(*int32)(unsafe.Add(a, uint32(k+F)))
	if G == 0 {
		goto j
	}
	aw = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, D, -2147483646, 0)
	a = m.M
	c = aw
v:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	J = 1243
	if c == 0 {
		n = J
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
w:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto e
	}
	s = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		P = s
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto e
	}
	P = O
x:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if l == 0 {
		n = J
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		g = T
		goto i
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	g = V
	goto i
j:
	ax = m.Env.PyObject_VectorcallDict(m, k, D, int32(-2147483646), int32(0))
	a = m.M
	c = ax
	goto v
t:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if au&8 == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+28))
	F = av
	goto u
}
func Fn6768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hi, b, bw, hj, cv, bx, by, cw, bz, cx, bA, cy, hk, hl, cz, hm int32
	var cA, hn, cB, bB, cC, ho, cD, hp, cE, bC, cF, aJ, cG, bD, hq, aK int32
	var hr, hs, ht, aL, cH, cI, bE, aM, cJ, cK, aN, cL, bF, bG, bH, cM int32
	var hu, cN, hv, cO, cP, hw, cQ, hx, cR, cS, aO, cT, c, E, bI, s int32
	var bJ, cU, hy, hz, hA, hB, R, hC, cV, cW, cX, hD, hE, hF, aP, cY int32
	var cZ, aQ, c0, c1, aR, c2, c3, c4, c5, c6, c7, c8, bK, hG, hH, c9 int32
	var da, db, dc, dd, hI, hJ, de, df, dg, hK, bL, aS, dh, e, di, hL int32
	var hM, dj, aT, hN, hO, hP, hQ, al, aU, aV, dk, dl, dm, dn, hR, bM int32
	var hS, am, do, dp, hT, hU, hV, dq, bN, F, hW, dr, hX, ds, hY, hZ int32
	var t, dt, du, dv, h0, h1, aW, aX, dw, dx, dy, dz, dA, S, an, dB int32
	var dC, T, dD, dE, dF, dG, dH, bO, bP, bQ, dI, dJ, l, n, aY, v int32
	var h2, bR, G, h3, dK, bS, dL, bT, dM, h4, aZ, i, j, dN, h5, bU int32
	var h6, ao, dO, dP, h7, h8, h9, bV, H, ia, dQ, ib, dR, ic, id, u int32
	var dS, dT, ie, dU, ig, dV, ih, ii, I, ij, ik, a0, bW, dW, dX, dY int32
	var dZ, ap, d0, d1, U, f, d2, d3, d4, d5, d6, d7, d8, d9, il, im int32
	var ea, eb, a1, ec, in, ed, a2, ee, ef, aq, io, ip, iq, ir, eg, eh int32
	var is, it, iu, ar, ei, as, ej, bX, bY, ek, el, k, em, en, bZ, iv int32
	var b0, V, at, eo, ep, eq, iw, er, es, ix, iy, iz, iA, iB, a3, et int32
	var o, h, eu, a4, b1, ev, ew, ex, ey, ez, eA, iC, iD, iE, iF, W int32
	var eB, eC, a5, eD, eE, a6, eF, eG, a7, eH, eI, B, b2, eJ, X, eK int32
	var Y, eL, w, d, eM, iG, b3, iH, au, eN, eO, iI, iJ, iK, eP, g int32
	var iL, iM, iN, iO, eQ, iP, eR, b4, eS, eT, b5, eU, iQ, eV, b6, eW int32
	var iR, av, eX, b7, b8, eY, iS, eZ, b9, Z, iT, iU, iV, a8, ca, e0 int32
	var cb, e1, iW, e2, cc, e3, iX, e4, aw, cd, iY, a9, e5, e6, iZ, i0 int32
	var ba, e7, e8, e9, fa, fb, fc, ax, fd, i1, fe, i2, ce, i3, ay, ff int32
	var fg, i4, i5, i6, fh, x, i7, fi, i8, fj, i9, ja, y, cf, fk, fl int32
	var jb, jc, cg, ch, fm, fn, fo, fp, aa, az, fq, fr, fs, ab, ft, fu int32
	var fv, fw, ci, fx, jd, je, jf, fy, fz, fA, fB, fC, jg, jh, ji, jj int32
	var bb, fD, jk, cj, jl, aA, fE, fF, jm, jn, jo, fG, z, jp, fH, jq int32
	var fI, jr, js, A, fJ, fK, fL, jt, ju, ck, cl, fM, fN, fO, fP, aB int32
	var ac, fQ, fR, bc, fS, fT, fU, fV, fW, fX, bd, fY, fZ, f0, be, f1 int32
	var f2, f3, bf, f4, f5, f6, bg, f7, f8, f9, ga, gb, gc, gd, jv, jw int32
	var ge, gf, gg, gh, gi, jx, cm, jy, aC, gj, gk, jz, jA, jB, gl, cn int32
	var gm, jC, jD, gn, C, jE, jF, bh, bi, gp, gq, gr, gs, ad, gt, aD int32
	var gu, co, gv, gw, gx, gy, gz, bj, bk, bl, bm, gA, aE, aF, aG, aH int32
	var gB, bn, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bo, gL, gM, gN, gO int32
	var gP, p, q, r, cp, J, K, L, N, O, P, cq, ae, cr, af, cs int32
	var ct, cu, bp, gQ, gR, bq, gS, gT, br, gU, gV, gW, gX, gY, gZ, g0 int32
	var ag, ah, ai, aj, ak, g1, g2, g3, g4, g5, g6, D, Q, g7, g8, bs int32
	var g9, ha, bt, hb, hc, bu, hd, he, bv, hf, hg, aI int32
	var hh, jG, jH int64
	_, _, _, _, _, _, _, _ = ht, hC, hF, ir, iu, iz, i0, jf
	hi = m.G0
	b = hi - 192
	m.G0 = b
	hh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hh
	bw = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hj
	jG = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jH
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto p
	}
	if bx == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 14739
	hC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a9
	}
	cV = R + 5792
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	if l2 < 1 {
		goto bb
	}
	cW = 3
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	if l2 < 1 {
		goto bd
	}
	cX = R + 24710
be:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cX
	hD = m.G10
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, R+98279, b)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aP == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aQ == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c0 {
		goto r
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aR == 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto s
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = c3
	if c3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	c4 = m.G1
	Fn6668(m, c4+14650, 241, c4+1487)
	a = m.M
	aI = 0
j:
	m.G0 = b + 192
	return aI
e:
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto aj
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bv == 0 {
		aI = D
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hf {
		aI = D
		goto j
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hg
	if hg != 0 {
		aI = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aI = D
	goto j
w:
	if ag == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g1 {
		goto x
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g2
	if g2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g3 {
		goto y
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = g4
	if g4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if ai == 0 {
		D = ah
		Q = aj
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g5 {
		D = ah
		Q = aj
		goto e
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g6
	if g6 != 0 {
		D = ah
		Q = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	D = ah
	Q = aj
	goto e
z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bp == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gQ {
		goto A
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gR
	if gR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
A:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bq == 0 {
		goto B
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gS {
		goto B
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gT
	if gT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto C
	}
	gU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gU {
		goto C
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gV
	if gV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	if af == 0 {
		goto D
	}
	gW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gW {
		goto D
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gX
	if gX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	if ae == 0 {
		goto E
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gY {
		goto E
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gZ
	if gZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	g0 = m.G1
	Fn6668(m, g0+14650, ct, g0+1487)
	a = m.M
	ag = cq
	ah = 0
	ai = cr
	aj = cs
	ak = cu
	goto w
c:
	cq = J
	ae = 0
	cr = K
	af = L
	cs = N
	ct = O
	cu = P
	goto z
a:
	cp = 0
	J = p
	K = cp
	L = cp
	N = q
	O = r
	P = cp
	goto c
ak:
	if c7 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c8 + 1
bg:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	c9 = m.Env.PyObject_VectorcallMethod(m, hH, b+128, int32(-2147483647), bK)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dc
	if c9 == dc {
		goto bh
	}
	D = c9
	Q = c
	goto e
bi:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto ak
	}
	p = c5
	q = c
	r = 252
	goto a
F:
	s = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bJ
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
bj:
	hy = m.G31
	if E == hy {
		goto am
	}
	hz = m.G30
	if E == hz {
		goto am
	}
	hA = m.G5
	if E != hA {
		goto bi
	}
am:
	hB = m.G31
	c7 = base.B2i32(E == hB)
	goto ak
af:
	bE = 0
	switch l2 + -1 {
	case 0:
		bF = bE
		bG = bE
		goto an
	case 1:
		cK = bE
		goto ao
	case 2:
		goto bk
	default:
		goto a8
	}
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto i
ag:
	hk = m.G1
	hl = Fn6714(m, l3, l1+l2<<2, b+128, b+160, l2, bx, hk+14739)
	a = m.M
	if hl < 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cz != 0 {
		bB = cz
		goto bl
	}
	hm = m.G31
	cA = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < cA {
		goto bm
	}
	hn = m.G31
	*(*int32)(unsafe.Add(a, uint32(hn))) = cA + 1
bm:
	cB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	bB = cB
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cC != 0 {
		bC = cC
		goto bn
	}
	ho = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < cD {
		goto bo
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = cD + 1
bo:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	bC = cE
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cF != 0 {
		bD = cF
		goto bp
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cG + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	bD = aJ
bp:
	if l2 != 0 {
		c = bC
		E = bB
		bI = bD
		goto F
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hq != 0 {
		c = bC
		E = bB
		bI = bD
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK + 14739
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK + 98896
	hr = m.G10
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, aK+98279, b+96)
	a = m.M
	goto p
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cy {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cy + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	goto ag
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cx + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	goto ah
a7:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	goto ai
an:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cM {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cM + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH
	if bG != 0 {
		cP = bG
		goto bv
	}
	hu = m.G31
	cN = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < cN {
		goto bw
	}
	hv = m.G31
	*(*int32)(unsafe.Add(a, uint32(hv))) = cN + 1
bw:
	cO = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	cP = cO
bv:
	if bF != 0 {
		cS = bF
		goto bx
	}
	hw = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < cQ {
		goto by
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = cQ + 1
by:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	cS = cR
bx:
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	c = cS
	E = cP
	bI = aO
	goto F
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cL + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	bF = cK
	bG = aN
	goto an
bk:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cJ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cJ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	cK = aM
	goto ao
a9:
	cV = R + 6863
	goto ba
bb:
	cW = 1
	goto bc
bd:
	cX = R + 98896
	goto be
bf:
	dd = m.G5
	if c == dd {
		l = 0
		n = dd
		goto ap
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hJ = m.G36
	if hI != hJ {
		goto bC
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de <= 1073741823 {
		goto bD
	}
	e = c
G:
	di = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[53])))
	dj = Fn6760(m, e, hM)
	a = m.M
	if di <= dj {
		goto bE
	}
	p = di
	q = e
	r = 256
	goto a
bh:
	p = bK
	q = c
	r = 253
	goto a
aq:
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		goto ar
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ar:
	cq = gJ
	ae = gK
	cr = 0
	af = gL
	cs = gM
	ct = gN
	cu = 0
	goto z
ap:
	aY = b + 132
k:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bR = h2
bF:
	G = *(*int32)(unsafe.Add(a, uint32(bR)))
	if G == 0 {
		goto bG
	}
	h3 = m.G5
	if G != h3 {
		goto bH
	}
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dK != 0 {
		bR = dK
		goto bF
	}
	bS = 0
	aZ = bS
	i = bS
	j = bS
bI:
	dN = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[54])))
	bU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[55])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bU, h6)
	a = m.M
	if ao == 0 {
		goto bJ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao
	H = ao
bL:
	ia = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[56])))
	ib = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dR == 0 {
		goto bM
	}
	ic = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, H, dQ)
	a = m.M
	u = ic
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	if u == 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	ie = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[57])))
	ig = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if dV == 0 {
		goto bO
	}
	ih = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, s, dU)
	a = m.M
	I = ih
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	if I == 0 {
		goto d
	}
	ij = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ik = m.G43
	if ij == ik {
		goto bQ
	}
	ap = u
	d0 = -2147483647
	d1 = aY
	U = 0
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	f = Fn6663(m, ap, d1, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	if U == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d4 {
		goto at
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	if f == d8 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	il = m.G21
	if d9 == il {
		goto bS
	}
	im = m.G20
	if d9 != im {
		goto bT
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ea != 2 {
		aq = ea
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ec {
		ed = eb
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ec + 1
	in = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ed = in
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ee {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ee + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a2
	bX = a2
	bY = a1
aw:
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	o = bX
	h = bY
I:
	eu = *(*int32)(unsafe.Add(a, uint32(v)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = aZ
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b1
	if a4 == b1 {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a4)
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
	if j == 0 {
		goto L
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto L
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	iC = m.G5
	if o == iC {
		goto bW
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[58])))
	if iE == 0 {
		goto ay
	}
	iF = m.G5
	if h == iF {
		goto ay
	}
	W = m.Env.PyObject_Repr(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	eB = 269
	if W != 0 {
		goto bX
	}
	J = l
	K = o
	L = 0
	N = n
	O = eB
	P = h
	goto c
az:
	if 1073741823 < bL {
		e = aS
		goto G
	}
	dh = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		e = aS
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = aS
	goto G
bC:
	dg = m.Env.PyNumber_Long(m, c)
	a = m.M
	if dg != 0 {
		goto bY
	}
	p = 0
	q = c
	r = 255
	goto a
bD:
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	bL = df
	aS = c
	goto az
bY:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = hK
	aS = dg
	goto az
bE:
	if dj == 0 {
		goto bZ
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hO
	hP = m.G25
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	al = Fn6663(m, hQ, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aT
	aU = 257
	if al == aT {
		p = aT
		q = e
		r = aU
		goto a
	}
	aV = 0
	Fn6730(m, al, aV)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		p = aV
		q = e
		r = aU
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		p = aV
		q = e
		r = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	p = aV
	q = e
	r = aU
	goto a
bZ:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dm
	dn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[54])))
	bM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[60])))
	hS = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bM, hS)
	a = m.M
	if am == dm {
		goto b0
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = am
	F = am
b2:
	hW = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[61])))
	hX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if ds == 0 {
		goto b3
	}
	hY = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, F, dr)
	a = m.M
	t = hY
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	dt = 258
	if t != 0 {
		goto b5
	}
	p = 0
	q = e
	r = dt
	goto a
b0:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aA
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dp, hU)
	a = m.M
	if hV != 0 {
		goto b6
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	p = dq
	q = e
	r = 258
	goto a
aA:
	bN = Fn6670(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bN
	if bN != 0 {
		F = bN
		goto b2
	}
	p = 0
	q = e
	r = 258
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
b3:
	hZ = m.Env.PyObject_GetAttr(m, F, dr)
	a = m.M
	t = hZ
	goto b4
b5:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto aB
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h1 = m.G43
	if h0 == h1 {
		goto b7
	}
	dA = -2147483648
	S = 0
	an = t
	dB = b + 132
b8:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	T = Fn6663(m, an, dB, dA)
	a = m.M
	if S == dC {
		goto M
	}
	dD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dG {
		goto aC
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dH
	if dH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if T != 0 {
		goto b9
	}
	bO = 0
	J = bO
	K = bO
	L = bO
	N = e
	O = dt
	P = dF
	goto c
b7:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dw {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dw + 1
ca:
	dx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dx {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dx + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aX
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto aD
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	dA = 1
	S = aW
	an = aX
	dB = b + 128
	goto b8
b9:
	bP = Fn6761(m, T, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bP
	if bP == 0 {
		bQ = 0
		gJ = bQ
		gK = bQ
		bo = T
		gL = bQ
		gM = e
		gN = 258
		goto aq
	}
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	l = bP
	n = e
	goto ap
l:
	gB = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = aZ
	if bn == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gE {
		goto O
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gF
	if gF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if aF != 0 {
		gJ = l
		gK = aE
		bo = aF
		gL = aG
		gM = n
		gN = aH
		goto aq
	}
	gI = 0
	cq = l
	ae = aE
	cr = gI
	af = aG
	cs = n
	ct = aH
	cu = gI
	goto z
m:
	gA = 0
	aE = bl
	aF = gA
	aG = gA
	aH = bm
	goto l
aF:
	bl = 0
	bm = 262
	goto m
n:
	aE = bj
	aF = ax
	aG = 0
	aH = bk
	goto l
aG:
	bj = 0
	bk = 263
	goto n
aH:
	bj = 0
	bk = 265
	goto n
aI:
	jE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jF = m.G43
	if jE == jF {
		goto cc
	}
	ad = 0
	gt = -2147483647
	aD = C
	gu = aY
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	co = Fn6663(m, aD, gu, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = co
	if ad == 0 {
		goto Q
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gy {
		goto aJ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gz
	if gz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if co != 0 {
		goto ce
	}
	J = l
	K = o
	L = gx
	N = n
	O = 270
	P = h
	goto c
bW:
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	jC = m.G5
	if 1073741823 < gm {
		gn = jC
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gm + 1
	jD = m.G5
	gn = jD
cf:
	ag = l
	ah = h
	ai = gn
	aj = n
	ak = h
	goto w
ay:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	gi = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[54])))
	cm = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[62])))
	jy = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jx, cm, jy)
	a = m.M
	if aC == gh {
		goto cg
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	C = aC
	goto aI
bX:
	jv = m.G23
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn6730(m, jw, W)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ge {
		goto aK
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gf
	if gf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gg
	J = l
	K = o
	L = gg
	N = n
	O = eB
	P = h
	goto c
bH:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dL + 1
ci:
	bT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dM {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dM + 1
cj:
	h4 = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	aZ = G
	i = bT
	j = h4
	goto bI
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a6 == 0 {
		goto R
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eF {
		goto R
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eG
	if eG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a7 == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eH {
		goto S
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eI
	if eI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
S:
	B = *(*int32)(unsafe.Add(a, uint32(v)+88))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	if B != 0 {
		goto ck
	}
	eJ = 0
	w = eJ
	d = eJ
T:
	eM = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[54])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[63])))
	iH = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iG, b3, iH)
	a = m.M
	if au == 0 {
		goto cl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eN {
		g = au
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eN + 1
	g = au
aL:
	if d == g {
		a9 = 1
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+84))
	if -1 < iM {
		goto U
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if iN&64 == 0 {
		goto U
	}
	iO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iO)+84))
	if -1 < eQ {
		goto aM
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iP&64 == 0 {
		goto aM
	}
	eR = 1
	if d == g {
		av = eR
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if b4 == 0 {
		goto cm
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if eT < 1 {
		av = eS
		goto f
	}
	b5 = b4 + 16
	eU = eT
cn:
	iQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iQ == g {
		goto co
	}
	eV = eU + -1
	if eV == 0 {
		av = eS
		goto f
	}
	b5 = b5 + 4
	eU = eV
	goto cn
bJ:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cp
	}
	h7 = m.G11
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dP, h8)
	a = m.M
	if h9 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	bV = Fn6670(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bV
	if bV == 0 {
		goto d
	}
	H = bV
	goto bL
bM:
	id = m.Env.PyObject_GetAttr(m, H, dQ)
	a = m.M
	u = id
	goto bN
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a5 == 0 {
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eD {
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eE
	if eE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto d
bO:
	ii = m.Env.PyObject_GetAttr(m, s, dU)
	a = m.M
	I = ii
	goto bP
bQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dW {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dW + 1
cq:
	dX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dX {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dX + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a0
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	ap = a0
	d0 = 2
	d1 = b + 128
	U = bW
	goto bR
cs:
	if 1073741823 < a3 {
		goto b
	}
	eC = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eC
	if eC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
bT:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k == 0 {
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	iv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(iv)+112))
	V = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	if V == bZ {
		eo = bZ
		goto ct
	}
	at = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	if at != 0 {
		goto cu
	}
	eo = 1
ct:
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ep {
		goto aP
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	iw = Fn6722(m)
	a = m.M
	if iw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eo
	er = m.G1
	if V != 0 {
		goto cv
	}
	es = 24710
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er + es
	ix = m.G25
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, er+49421, b+80)
	a = m.M
	goto b
cx:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	ei = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ei {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ei + 1
cy:
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	ej = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ej {
		bX = as
		bY = ar
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ej + 1
	bX = as
	bY = ar
	goto aw
av:
	if aq < 3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	io = m.G1
	ip = m.G25
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, io+98363, b+48)
	a = m.M
	goto b
bS:
	ef = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ef == 2 {
		goto cx
	}
	aq = ef
	goto av
cz:
	if aq < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	eg = m.G1
	if aq == 1 {
		goto cA
	}
	eh = 24710
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg + eh
	is = m.G25
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, eg+49421, b+64)
	a = m.M
	goto b
cA:
	eh = 98896
	goto cB
cu:
	iA = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	iB = Fn6721(m, iA, 2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if iB < 0 {
		goto cs
	}
	if 1073741823 < a3 {
		o = at
		h = V
		goto I
	}
	et = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = et
	if et != 0 {
		o = at
		h = V
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = at
	h = V
	goto I
cv:
	es = 98896
	goto cw
ck:
	X = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eK + 1
cC:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Y
	if Y == 0 {
		w = 0
		d = X
		goto T
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		w = Y
		d = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eL + 1
	w = Y
	d = X
	goto T
cl:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto cD
	}
	iI = m.G11
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, eO, iJ)
	a = m.M
	if iK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eP = Fn6670(m, b3)
	a = m.M
	if eP == 0 {
		goto aF
	}
	g = eP
	goto aL
o:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e5 {
		goto aQ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	if e6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	if B == 0 {
		goto aR
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if iZ == w {
		goto aR
	}
	i0 = m.Env.PyException_SetTraceback(m, B, w)
	a = m.M
aR:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = B
	if ba == 0 {
		goto V
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e7 {
		goto V
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8
	if e8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e9 {
		goto W
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fa
	if fa != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if w == 0 {
		goto X
	}
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		goto X
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fc
	if fc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	if a9 != 0 {
		goto cE
	}
	bj = 0
	bk = 261
	goto n
U:
	iY = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	a9 = iY
	goto o
aM:
	if eQ&67108864 == 0 {
		goto U
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= b7 {
		goto cF
	}
	cd = 0
aS:
	a9 = cd
	goto o
aT:
	a9 = eX
	goto o
f:
	eX = av
	goto aT
cm:
	b6 = d
cG:
	if b6 == 0 {
		goto cH
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eW != g {
		b6 = eW
		goto cG
	}
	av = eR
	goto f
co:
	eX = 1
	goto aT
cH:
	iR = m.G14
	av = base.B2i32(g == iR)
	goto f
cF:
	b8 = g + 16
	eY = b7
cI:
	iS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if d == iS {
		goto cJ
	}
	eZ = eY + -1
	if eZ != 0 {
		b8 = b8 + 4
		eY = eZ
		goto cI
	}
	b9 = 0
cK:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16+b9<<2)))
	iT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+84))
	if -1 < iU {
		goto g
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if iV&64 == 0 {
		goto g
	}
	a8 = 1
	if d == Z {
		aw = a8
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ca == 0 {
		goto cL
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if e0 < 1 {
		goto g
	}
	cb = ca + 16
	e1 = e0
cM:
	iW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if iW == Z {
		aw = a8
		goto h
	}
	e2 = e1 + -1
	if e2 == 0 {
		goto g
	}
	cb = cb + 4
	e1 = e2
	goto cM
cJ:
	cd = 1
	goto aS
h:
	cd = aw
	goto aS
cN:
	aw = 0
	goto h
g:
	e4 = b9 + 1
	if e4 != b7 {
		b9 = e4
		goto cK
	}
	goto cN
cL:
	cc = d
cO:
	if cc == 0 {
		goto cP
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if e3 != Z {
		cc = e3
		goto cO
	}
	aw = a8
	goto h
cP:
	iX = m.G14
	if Z == iX {
		aw = a8
		goto h
	}
	goto g
cE:
	fd = m.G1
	Fn6668(m, fd+14650, 261, fd+1487)
	a = m.M
	Fn6744(m, v, b+184, b+188, b+180)
	a = m.M
	i1 = m.G5
	if n == i1 {
		goto aU
	}
	fe = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[54])))
	ce = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[60])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, i2, ce, i3)
	a = m.M
	if ay == 0 {
		goto cQ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ff {
		x = ay
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ff + 1
	x = ay
aV:
	i7 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[61])))
	i8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fj == 0 {
		goto cR
	}
	i9 = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, x, fi)
	a = m.M
	y = i9
cS:
	cf = 263
	if y == 0 {
		bj = x
		bk = cf
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	jb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jc = m.G43
	if jb == jc {
		goto cT
	}
	aa = 0
	az = y
	fq = -2147483648
	fr = aY
cU:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = Fn6663(m, az, fr, fq)
	a = m.M
	if aa == fs {
		goto Y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ft {
		goto Y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fu
	if fu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto aX
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	ci = 0
	if ab == ci {
		bl = ci
		bm = cf
		goto m
	}
	if l != 0 {
		goto cV
	}
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fx + 70640
	jd = m.G27
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, fx+11032, b+32)
	a = m.M
	fA = ci
cW:
	aE = fA
	aF = ab
	aG = 0
	aH = cf
	goto l
aU:
	fD = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[54])))
	cj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[60])))
	jl = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jk, cj, jl)
	a = m.M
	if aA == 0 {
		goto cX
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fE {
		z = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fE + 1
	z = aA
aY:
	jp = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[64])))
	jq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if fI == 0 {
		goto cY
	}
	jr = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, z, fH)
	a = m.M
	A = jr
cZ:
	fJ = 265
	if A != 0 {
		goto c0
	}
	aE = 0
	aF = ax
	aG = z
	aH = fJ
	goto l
cQ:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto c1
	}
	i4 = m.G11
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, fg, i5)
	a = m.M
	if i6 == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fh = Fn6670(m, ce)
	a = m.M
	if fh == 0 {
		goto aG
	}
	x = fh
	goto aV
cR:
	ja = m.Env.PyObject_GetAttr(m, x, fi)
	a = m.M
	y = ja
	goto cS
cT:
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fm {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fm + 1
c2:
	fn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fn {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fn + 1
c3:
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fo {
		goto aZ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fp
	if fp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aZ:
	aa = ch
	az = cg
	fq = 1
	fr = b + 128
	goto cU
c4:
	fB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fB {
		goto a0
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fC
	if fC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	if fz == 0 {
		goto aU
	}
	jg = m.Env.PyThreadState_Get(m)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn6726(m, jg, jh, ji, jj)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bb
	bl = bb
	bm = 264
	goto m
cV:
	fy = 0
	fz = Fn6762(m, ab, l)
	a = m.M
	if fy <= fz {
		goto c4
	}
	fA = fy
	goto cW
cX:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto c5
	}
	jm = m.G11
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, fF, jn)
	a = m.M
	if jo == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fG = Fn6670(m, cj)
	a = m.M
	if fG == 0 {
		goto aH
	}
	z = fG
	goto aY
cY:
	js = m.Env.PyObject_GetAttr(m, z, fH)
	a = m.M
	A = js
	goto cZ
c0:
	fK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fK {
		goto a1
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fL
	if fL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	jt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ju = m.G43
	if jt == ju {
		goto c6
	}
	aB = A
	ac = 0
	fQ = -2147483647
	fR = aY
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	bc = Fn6663(m, aB, fR, fQ)
	a = m.M
	if ac == 0 {
		goto Z
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto Z
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Z:
	fU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fU {
		goto a2
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fV
	if fV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a2:
	if bc != 0 {
		goto c8
	}
	bl = 0
	bm = fJ
	goto m
c6:
	ck = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fM {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fM + 1
c9:
	fN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fN {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fN + 1
da:
	fO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fO {
		goto a3
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fP
	if fP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	aB = ck
	ac = cl
	fQ = 2
	fR = b + 128
	goto c7
c8:
	fW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fW {
		goto a4
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fX
	if fX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a4:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bd == 0 {
		goto aa
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f0
	be = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if be == f0 {
		goto ab
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f1 {
		goto ab
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f2
	if f2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f3
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bf == f3 {
		goto ac
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f4 {
		goto ac
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f5
	if f5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ac:
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = aZ
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f7
	if bg == f7 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	if i == 0 {
		goto ae
	}
	ga = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ga {
		goto ae
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gb
	if gb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if j == 0 {
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
cg:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto a5
	}
	jz = m.G11
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, gk, jA)
	a = m.M
	if jB != 0 {
		goto db
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gl
	J = l
	K = o
	L = gl
	N = n
	O = 270
	P = h
	goto c
a5:
	cn = Fn6670(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cn
	if cn != 0 {
		C = cn
		goto aI
	}
	J = l
	K = o
	L = 0
	N = n
	O = 270
	P = h
	goto c
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cc:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gp {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gp + 1
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gq {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gq + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	gr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gr {
		goto a6
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gs
	if gs != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	ad = bh
	gt = 2
	aD = bi
	gu = b + 128
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ag = l
	ah = co
	ai = o
	aj = n
	ak = h
	goto w
}
func Fn7107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, h4, b, c, h5, h6, dq, h7, h8, h9, ia, ai, dr, ib, ic, id int32
	var ds, dt, ie, ig, aH, du, dv, dw, cp, ih, dx, dy, aI, ii, dz, dA int32
	var dB, aj, ij, dC, dD, aJ, dE, dF, dG, bH, ik, aK, dH, il, bI, cq int32
	var dI, dJ, dK, dL, bl, a2, dM, dN, dO, a3, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, cr, im, bJ, dX, dY, cs, in, dZ, d0, ct, cu, bK, d1, i int32
	var cv, d2, d3, d4, io, cw, aL, ip, d5, cx, d6, cy, d7, iq, k, l int32
	var n, d8, d9, ir, cz, is, bm, ea, eb, it, iu, iv, ec, cA, cB, cC int32
	var cD, cE, cF, cG, ed, ee, ak, al, am, an, ao, ap, aq, ar, bn, ef int32
	var bo, iw, eg, ix, iy, iz, iA, iB, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, iC, iD, cH, iE, cI, cJ, es, cK, cL, cM, cN, cO, et int32
	var cP, cQ, cR, cS, eu, ev, iF, iG, ew, iH, cT, cU, cV, ex, ey, ez int32
	var iI, iJ, aM, cW, eA, eB, iK, iL, as, iM, iN, eC, iO, iP, iQ, iR int32
	var N, eD, iS, cX, iT, eE, iU, iV, eF, iW, iX, iY, iZ, eG, bp, eH int32
	var eI, i0, i1, bL, bM, eJ, eK, eL, eM, a4, bq, eN, eO, aN, eP, eQ int32
	var eR, eS, eT, eU, br, i2, eV, eW, aO, i3, eX, eY, eZ, at, i4, e0 int32
	var e1, aP, e2, e3, e4, bN, i5, aQ, e5, i6, bO, cY, e6, e7, e8, e9 int32
	var bs, a5, fa, fb, fc, a6, fd, fe, ff, fg, fh, fi, fj, fk, i7, i8 int32
	var bP, fl, fm, R, a7, bt, a8, a9, ba, bb, fn, fo, i9, cZ, aR, ja int32
	var fp, c0, fq, c1, fr, jb, bu, bv, bw, jc, c2, jd, fs, ft, fu, je int32
	var jf, jg, jh, ji, c3, jj, jk, aS, aT, aU, aV, aW, c4, fv, fw, jl int32
	var jm, bQ, D, E, F, G, H, I, J, K, bc, bx, fx, fy, fz, jn int32
	var bR, fA, fB, c5, c6, c7, c8, c9, da, db, dc, dd, bS, fC, fD, de int32
	var fE, jo, by, jp, bT, fF, fG, jq, fH, fI, fJ, fK, fL, bz, jr, fM int32
	var js, jt, ju, jv, jw, jx, jy, jz, fN, fO, fP, o, p, q, r, s int32
	var t, v, u, z, fQ, jA, jB, fR, jC, jD, jE, bA, bB, fS, fT, fU int32
	var fV, fW, fX, fY, jF, fZ, jG, jH, f0, jI, O, au, av, bC, aw, ax int32
	var ay, bd, az, jJ, jK, jL, jM, jN, df, f1, f2, jO, jP, jQ, jR, dg int32
	var S, T, be, U, V, W, X, f3, bU, f4, f5, f6, f7, bD, f8, f9 int32
	var bV, ga, gb, gc, bW, gd, ge, gf, bX, gg, gh, gi, bY, gj, gk, gl int32
	var gm, gn, gp, gq, bZ, gr, gs, gt, gu, gv, gw, gx, b0, gy, gz, gA int32
	var Y, Z, aa, ab, L, jS, gB, jT, gC, jU, jV, jW, gD, jX, jY, jZ int32
	var j0, aX, gE, gF, dh, gG, gH, gI, gJ, j1, b1, gK, gL, di, b2, dj int32
	var b3, b4, b5, gM, aA, aB, aC, aD, gN, gO, gP, gQ, gR, gS, h, e int32
	var d, f, g, b6, gT, gU, b7, gV, gW, gX, gY, b8, gZ, g0, g1, j2 int32
	var j3, j4, bf, j5, g2, j6, j7, j8, g3, j9, ka, kb, kc, aY, g4, g5 int32
	var g6, g7, g8, g9, ha, kd, hb, ke, hc, kf, kg, P, bE, bg, aE, aF int32
	var kh, ki, kj, kk, kl, dk, hd, he, km, kn, ko, kp, dl, ac, Q, ad int32
	var bh, ae, af, hf, b9, hg, hh, hi, hj, ca, hk, hl, cb, hm, hn, ho int32
	var cc, hp, hq, hr, cd, hs, ht, hu, ce, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, A, aG, B, aZ, C, kq, hI, kr, hJ, ks int32
	var kt, ku, hK, kv, kw, kx, ky, a0, hL, hM, hN, hO, hP, hQ, hR, kz int32
	var cf, hS, hT, cg, dm, ch, dn, hU, bi, a1, hV, hW, kA, w, x, j int32
	var y, ci, hX, hY, cj, hZ, h0, ck, h1, h2, kB, h3, bF, cl, ag, kC int32
	var bj, bk int32
	var do, cm, cn, bG, dp, co int64
	_, _, _ = id, iQ, ji
	ah = 0
	h4 = m.G0
	b = h4 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch h5 {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	case 4:
		goto aZ
	case 5:
		goto a0
	case 6:
		goto a1
	case 7:
		goto a2
	case 8:
		goto a3
	default:
		bj = b
		bk = ah
	}
h:
	m.G0 = bj + 64
	return bk
d:
	kC = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	bj = ag
	bk = kC
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(bF)+56)) = -1
	Fn6828(m, bF)
	a = m.M
	ag = cl
	goto d
b:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if ci == 0 {
		goto p
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hX {
		goto p
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hY
	if hY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
p:
	cj = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if cj == 0 {
		goto q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hZ {
		goto q
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = h0
	if h0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
q:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ck == 0 {
		goto r
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < h1 {
		goto r
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = h2
	if h2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
r:
	kB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if kB == 0 {
		bF = w
		cl = j
		goto n
	}
	Fn7084(m, 1)
	a = m.M
	h3 = m.G1
	Fn6817(m, h3+33191, y, h3+2180)
	a = m.M
	bF = w
	cl = j
	goto n
i:
	hV = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1)+60)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < hW {
		bF = bi
		cl = a1
		goto n
	}
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(kA))) = hW + 1
	bF = bi
	cl = a1
	goto n
ab:
	if 1073741823 < dn {
		bi = cg
		a1 = ch
		goto i
	}
	hU = dn + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = hU
	if hU != 0 {
		bi = cg
		a1 = ch
		goto i
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	bi = cg
	a1 = ch
	goto i
e:
	if C == 0 {
		bi = A
		a1 = B
		goto i
	}
	kq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[65])))
	kr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(kr)+64))
	if hJ != 0 {
		goto a4
	}
	ks = m.Env.PyObject_Call(m, C, hI, int32(0))
	a = m.M
	a0 = ks
ac:
	hL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hL {
		goto ad
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hM
	if hM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	hN = 135
	if a0 == 0 {
		w = A
		x = aG
		j = B
		y = hN
		goto b
	}
	hO = Fn7094(m, A, a0, B+60)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hP {
		goto ae
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hQ
	if hQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ae:
	if hO == 1 {
		goto a5
	}
	if hO != 0 {
		w = A
		x = aG
		j = B
		y = hN
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(B)+60))
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(hR)))
	cg = A
	dm = hR
	ch = B
	dn = kz
	goto ab
af:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	A = hC
	aG = hD
	B = hE
	aZ = hF
	C = hG
	goto e
a6:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cb == 0 {
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hm {
		goto s
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hn
	if hn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
s:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cc == ho {
		goto t
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hp {
		goto t
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hq
	if hq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
t:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr
	cd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cd == hr {
		goto u
	}
	hs = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hs {
		goto u
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ht
	if ht != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
u:
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = bE
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hv
	if ce == hv {
		goto v
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hw {
		goto v
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hx
	if hx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
v:
	if aE == 0 {
		goto w
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hy {
		goto w
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hz
	if hz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	if aF == 0 {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = bg
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hA {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = bg
		goto e
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hB
	if hB != 0 {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = bg
		goto e
	}
	hC = l0
	hD = l1
	hE = b
	hF = c
	hG = bg
	hH = aF
	goto af
f:
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	b9 = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bh
	if b9 == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	ca = 135
	if af == 0 {
		w = ac
		x = Q
		j = ad
		y = ca
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hk {
		w = ac
		x = Q
		j = ad
		y = ca
		goto b
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hl
	if hl != 0 {
		w = ac
		x = Q
		j = ad
		y = ca
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	w = ac
	x = Q
	j = ad
	y = ca
	goto b
z:
	kh = m.G31
	if P == kh {
		goto ag
	}
	ki = m.G30
	if P == ki {
		goto ag
	}
	kj = m.G5
	if P != kj {
		goto a7
	}
ag:
	kk = m.G31
	dk = base.B2i32(P == kk)
a8:
	hd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hd {
		goto ah
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = he
	if he != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	if dk < 0 {
		ac = l0
		Q = l1
		ad = b
		bh = bE
		ae = aE
		af = aF
		goto f
	}
	if dk != 0 {
		goto a6
	}
	km = m.Env.PyThreadState_Get(m)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6845(m, km, kn, ko, kp)
	a = m.M
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	ac = l0
	Q = l1
	ad = b
	bh = bE
	ae = aE
	af = aF
	goto f
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == 0 {
		goto A
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gT {
		goto A
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gU
	if gU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 == 0 {
		goto B
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gV {
		goto B
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gW
	if gW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gX {
		goto C
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gY
	if gY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b8 == 0 {
		goto D
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gZ {
		goto D
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = g0
	if g0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	g1 = m.G1
	Fn6817(m, g1+33097, 136, g1+2180)
	a = m.M
	Fn7085(m, l1, b+48, b+56, b+52)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j4
	bf = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if bf == 0 {
		ac = l0
		Q = l1
		ad = b
		bh = e
		ae = f
		af = g
		goto f
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(j5)+64))
	if g2 != 0 {
		goto a9
	}
	j6 = m.Env.PyObject_Call(m, d, bf, int32(0))
	a = m.M
	aY = j6
ai:
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g4 {
		goto aj
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g5
	if g5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	g6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g6 {
		goto ak
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g7
	if g7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ak:
	if aY == 0 {
		ac = l0
		Q = l1
		ad = b
		bh = e
		ae = f
		af = g
		goto f
	}
	g8 = Fn7094(m, l0, aY, b+60)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g9 {
		goto al
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ha
	if ha != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
al:
	if g8 == 1 {
		goto ba
	}
	if g8 != 0 {
		ac = l0
		Q = l1
		ad = b
		bh = e
		ae = f
		af = g
		goto f
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hb
	P = kd
	bE = e
	bg = hb
	aE = f
	aF = g
	goto z
j:
	if aC == 0 {
		goto E
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gN {
		goto E
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gO
	if gO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	if aA == 0 {
		goto F
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gP {
		goto F
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gQ
	if gQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	if aD == 0 {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = aB
		goto e
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gR {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = aB
		goto e
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gS
	if gS == 0 {
		hC = l0
		hD = l1
		hE = b
		hF = c
		hG = aB
		hH = aD
		goto af
	}
	A = l0
	aG = l1
	B = b
	aZ = c
	C = aB
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if 1073741823 < dj {
		aA = b2
		aB = b3
		aC = b4
		aD = b5
		goto j
	}
	gM = dj + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = gM
	if gM != 0 {
		aA = b2
		aB = b3
		aC = b4
		aD = b5
		goto j
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	aA = b2
	aB = b3
	aC = b4
	aD = b5
	goto j
k:
	if L == 0 {
		aA = Y
		aB = Z
		aC = aa
		aD = ab
		goto j
	}
	jS = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[65])))
	jT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(jT)+64))
	if gC != 0 {
		goto bb
	}
	jU = m.Env.PyObject_Call(m, L, gB, int32(0))
	a = m.M
	aX = jU
an:
	gE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gE {
		goto ao
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gF
	if gF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	dh = 0
	if aX == dh {
		h = dh
		e = Y
		d = Z
		f = aa
		g = ab
		goto a
	}
	gG = Fn7094(m, l0, aX, b+60)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gH {
		goto ap
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gI
	if gI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ap:
	if gG == 1 {
		goto bc
	}
	if gG != 0 {
		h = dh
		e = Y
		d = Z
		f = aa
		g = ab
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	di = gJ
	b2 = Y
	dj = j1
	b3 = Z
	b4 = aa
	b5 = ab
	goto am
aq:
	gz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn6772(m, gs)
	a = m.M
	Fn6772(m, gt)
	a = m.M
	Fn6772(m, gy)
	a = m.M
	Y = gr
	Z = gu
	aa = gv
	ab = gw
	L = gx
	goto k
as:
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = by
	m.Env.PyObject_GC_Track(m, bZ)
	a = m.M
	bj = b
	bk = bZ
	goto h
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bV == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
G:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gc
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bW == gc {
		goto H
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gd {
		goto H
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ge
	if ge != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
H:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	bX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bX == gf {
		goto I
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gg {
		goto I
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gh
	if gh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
I:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bC
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj
	if bY == gj {
		goto J
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gk {
		goto J
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gl
	if gl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
J:
	if av == 0 {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gm {
		goto K
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gn
	if gn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	if az == 0 {
		Y = au
		Z = aw
		aa = ax
		ab = ay
		L = bd
		goto k
	}
	gp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gp {
		Y = au
		Z = aw
		aa = ax
		ab = ay
		L = bd
		goto k
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gq
	if gq != 0 {
		Y = au
		Z = aw
		aa = ax
		ab = ay
		L = bd
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Y = au
	Z = aw
	aa = ax
	ab = ay
	L = bd
	goto k
g:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = be
	if bU == 0 {
		goto L
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f4 {
		goto L
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = f5
	if f5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
L:
	if T == 0 {
		goto M
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto M
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	bD = 0
	if X == bD {
		h = bD
		e = S
		d = U
		f = V
		g = W
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f8 {
		h = bD
		e = S
		d = U
		f = V
		g = W
		goto a
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f9
	if f9 != 0 {
		h = bD
		e = S
		d = U
		f = V
		g = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = bD
	e = S
	d = U
	f = V
	g = W
	goto a
N:
	jJ = m.G31
	if O == jJ {
		goto at
	}
	jK = m.G30
	if O == jK {
		goto at
	}
	jL = m.G5
	if O != jL {
		goto be
	}
at:
	jM = m.G31
	df = base.B2i32(O == jM)
bf:
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	if df < 0 {
		S = au
		T = av
		be = bC
		U = aw
		V = ax
		W = ay
		X = az
		goto g
	}
	if df != 0 {
		goto bd
	}
	jO = m.Env.PyThreadState_Get(m)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6845(m, jO, jP, jQ, jR)
	a = m.M
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dg
	S = au
	T = av
	be = bC
	U = aw
	V = ax
	W = ay
	X = az
	goto g
c:
	fQ = 0
	Fn6772(m, fQ)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6772(m, jA)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6772(m, jB)
	a = m.M
	fR = m.G1
	Fn6817(m, fR+33097, z, fR+2180)
	a = m.M
	Fn7085(m, l1, b+52, b+56, b+48)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jE
	bA = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if bA == fQ {
		S = o
		T = p
		be = q
		U = r
		V = s
		W = t
		X = u
		goto g
	}
	bB = Fn6854(m, v, bA, 0)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fS {
		goto av
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fT
	if fT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	fU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fU {
		goto aw
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fV
	if fV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aw:
	if bB == 0 {
		S = o
		T = p
		be = q
		U = r
		V = s
		W = t
		X = u
		goto g
	}
	fW = Fn7094(m, l0, bB, b+60)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fX {
		goto ax
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fY
	if fY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ax:
	if fW == 1 {
		goto bg
	}
	if fW != 0 {
		S = o
		T = p
		be = q
		U = r
		V = s
		W = t
		X = u
		goto g
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fZ
	O = jF
	au = o
	av = p
	bC = q
	aw = r
	ax = s
	ay = t
	bd = fZ
	az = u
	goto N
bh:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[66])))
	fN = m.Env.X_PyObject_GC_New(m, jz)
	a = m.M
	if fN != 0 {
		bZ = fN
		goto as
	}
	fO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fO {
		bj = b
		bk = ah
		goto h
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fP
	if fP != 0 {
		bj = b
		bk = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	bj = b
	bk = ah
	goto h
bi:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fL == 0 {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if bz == 0 {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	jr = m.G82
	fM = *(*int32)(unsafe.Add(a, uint32(jr)))
	if bz == fM {
		goto bj
	}
	js = m.G22
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.G29
	if bz == jt {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	if bz == jv {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	jw = Fn6851(m, bz, fM)
	a = m.M
	if jw == 0 {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gr = D
	gs = E
	gt = F
	gu = G
	gv = H
	gw = I
	gx = J
	b0 = jx
	gy = K
	goto aq
O:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c5
	if bS == 0 {
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fC {
		goto P
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fD
	if fD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
P:
	de = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fE {
		by = de
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fE + 1
	jo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = jo
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = da
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c9
	jp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jp
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bT == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fF {
		goto Q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fG
	if fG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	jq = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[67])))
	if fH == 0 {
		goto bh
	}
	fI = m.G1
	fJ = fH + -1
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[67]))) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(fI+825892+fJ<<2+2924)))
	m.Env.X_Py_NewReference(m, fK)
	a = m.M
	bZ = fK
	goto as
R:
	bc = 138
	bx = Fn7095(m, bQ)
	a = m.M
	if bx == 0 {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	fx = Fn7094(m, l0, bx, b+60)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fy {
		goto ay
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fz
	if fz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if fx == 1 {
		goto bl
	}
	if fx != 0 {
		goto bi
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c5 = jn
	c6 = D
	c7 = E
	c8 = F
	c9 = G
	da = H
	db = I
	dc = J
	dd = K
	goto O
bm:
	jl = m.G4
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	m.Env.PyErr_SetObject(m, jm, eW)
	a = m.M
	h = br
	e = k
	d = i
	f = l
	g = n
	goto a
l:
	c4 = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fv {
		h = c4
		e = aS
		d = aT
		f = aU
		g = aV
		goto a
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fw
	if fw != 0 {
		h = c4
		e = aS
		d = aT
		f = aU
		g = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	h = c4
	e = aS
	d = aT
	f = aU
	g = aV
	goto a
bn:
	jj = m.G4
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetObject(m, jk, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aS = k
	aT = i
	aU = l
	aV = n
	aW = at
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fn {
		goto az
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fo
	if fo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cZ = i9
bo:
	aR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aR == 0 {
		goto bp
	}
	ja = m.G5
	if aR != ja {
		goto bq
	}
bp:
	fp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if fp != 0 {
		cZ = fp
		goto bo
	}
	c0 = 0
	bu = c0
	bv = c0
	bw = c0
br:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	jc = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[68])))
	if c2 != jd {
		goto bs
	}
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fs + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	bQ = R
	D = a7
	E = bu
	F = bv
	G = a8
	H = a9
	I = ba
	J = bb
	K = bw
	goto R
aA:
	iM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	if iN != 0 {
		goto bu
	}
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eC + 74698
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, eC+63452, b+16)
	a = m.M
	h = 0
	e = k
	d = i
	f = l
	g = n
	goto a
bv:
	iK = m.G4
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	m.Env.PyErr_SetObject(m, iL, dy)
	a = m.M
	w = l0
	x = l1
	j = b
	y = cp
	goto b
m:
	cW = 135
	eA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eA {
		w = l0
		x = l1
		j = b
		y = cW
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eB
	if eB != 0 {
		w = l0
		x = l1
		j = b
		y = cW
		goto b
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	w = l0
	x = l1
	j = b
	y = cW
	goto b
bw:
	iI = m.G4
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetObject(m, iJ, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aM = aj
	goto m
a3:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto bx
	}
	w = l0
	x = l1
	j = b
	y = 135
	goto b
a2:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = co
	ew = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = co
	cT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = co
	cV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iH
	if l2 == 0 {
		ac = l0
		Q = l1
		ad = b
		bh = cT
		ae = cU
		af = cV
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ex {
		P = l2
		bE = cT
		bg = ew
		aE = cU
		aF = cV
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ex + 1
	P = l2
	bE = cT
	bg = ew
	aE = cU
	aF = cV
	goto z
a1:
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = dp
	cP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dp
	cR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = dp
	if l2 != 0 {
		goto by
	}
	h = 0
	e = cS
	d = cQ
	f = cP
	g = cR
	goto a
a0:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bG
	cI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bG
	es = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	cL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	cO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bG
	if l2 == cM {
		S = cI
		T = cL
		be = cN
		U = cH
		V = cJ
		W = cK
		X = cO
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < et {
		O = l2
		au = cI
		av = cL
		bC = cN
		aw = cH
		ax = cJ
		ay = cK
		bd = es
		az = cO
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = et + 1
	O = l2
	au = cI
	av = cL
	bC = cN
	aw = cH
	ax = cJ
	ay = cK
	bd = es
	az = cO
	goto N
aZ:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(c)+36))
	el = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cn
	em = *(*int32)(unsafe.Add(a, uint32(c)+44))
	en = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cn
	eo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cn
	eq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	er = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	if l2 == ej {
		goto bz
	}
	bQ = ei
	D = en
	E = eo
	F = er
	G = el
	H = ek
	I = em
	J = ep
	K = eq
	goto R
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cm
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cm
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cm
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ee
	if l2 != 0 {
		goto bA
	}
	bn = 138
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ef == 0 {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if bo == 0 {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
	iw = m.G82
	eg = *(*int32)(unsafe.Add(a, uint32(iw)))
	if bo == eg {
		goto bB
	}
	ix = m.G22
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.G29
	if bo == iy {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	if bo == iA {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
	iB = Fn6851(m, bo, eg)
	a = m.M
	if iB == 0 {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	gr = an
	gs = ao
	gt = ar
	gu = al
	gv = ak
	gw = am
	gx = ap
	b0 = ee
	gy = aq
	goto aq
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	do = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = do
	cD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = do
	cF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	if l2 == 0 {
		aS = cD
		aT = cB
		aU = cE
		aV = cG
		aW = cF
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ed {
		R = l2
		a7 = cD
		bt = cC
		a8 = cB
		a9 = cE
		ba = cG
		bb = cF
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ed + 1
	R = l2
	a7 = cD
	bt = cC
	a8 = cB
	a9 = cE
	ba = cG
	bb = cF
	goto S
o:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aB:
	d4 = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cw = io
bC:
	aL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if aL == 0 {
		goto bD
	}
	ip = m.G5
	if aL != ip {
		goto bE
	}
bD:
	d5 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if d5 != 0 {
		cw = d5
		goto bC
	}
	cx = 0
	k = cx
	l = cx
	n = cx
bF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	d9 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[69])))
	cz = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[70])))
	is = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cz, is)
	a = m.M
	if bm == d8 {
		goto bG
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ea + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	as = bm
	goto aA
aC:
	if 1073741823 < cu {
		i = bK
		goto o
	}
	d1 = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = d1
	if d1 != 0 {
		i = bK
		goto o
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	i = bK
	goto o
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	in = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	if l2 == 0 {
		aM = cs
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dZ {
		i = cs
		goto o
	}
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d0
	ct = l2
	cu = d0
	bK = cs
	goto aC
aV:
	h6 = m.G5
	if l2 == h6 {
		goto bI
	}
	dq = 133
	if l2 == 0 {
		w = l0
		x = l1
		j = b
		y = dq
		goto b
	}
	h7 = m.G1
	h8 = m.G10
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.Env.PyErr_SetString(m, h9, h7+30511)
	a = m.M
	w = l0
	x = l1
	j = b
	y = dq
	goto b
bI:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if ai == 0 {
		dr = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dr + 55428
		ib = m.G15
		ic = *(*int32)(unsafe.Add(a, uint32(ib)))
		id = m.Env.PyErr_Format(m, ic, dr+63452, b)
		a = m.M
		w = l0
		x = l1
		j = b
		y = 135
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ds {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds + 1
bJ:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aH = m.Env.PyObject_VectorcallMethod(m, ig, b+36, int32(-2147483647), dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto aD
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aD:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	cp = 135
	if aH == dw {
		w = l0
		x = l1
		j = b
		y = cp
		goto b
	}
	ih = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[72])))
	aI = m.Env.X_PyType_Lookup(m, dx, dy)
	a = m.M
	if aI == 0 {
		goto bv
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ii)+136))
	if dz != 0 {
		goto bK
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dA {
		aj = aI
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dA + 1
	aj = aI
aE:
	ij = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[73])))
	aJ = m.Env.X_PyType_Lookup(m, dC, dD)
	a = m.M
	if aJ == 0 {
		goto bw
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+136))
	if dF != 0 {
		goto bL
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dG + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = aJ
	dH = dE
bN:
	il = m.G43
	if dH == il {
		goto bO
	}
	bl = aK
	a2 = 0
	dM = b + 40
	dN = -2147483648
bP:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	a3 = Fn6815(m, bl, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	if a2 == dO {
		goto T
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dQ
	if dQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
T:
	dR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aF:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dT
	if a3 == dT {
		aM = aj
		goto m
	}
	dU = Fn7094(m, l0, a3, b+60)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dV {
		goto aG
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dW
	if dW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if dU == 1 {
		goto bQ
	}
	if dU != 0 {
		aM = aj
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	im = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = cr
	cu = im
	bK = aj
	goto aC
bK:
	dB = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, aI, aH, dx)
	a = m.M
	if dB == 0 {
		w = l0
		x = l1
		j = b
		y = cp
		goto b
	}
	aj = dB
	goto aE
bL:
	bH = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, aJ, aH, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	if bH == 0 {
		aM = aj
		goto m
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aK = bH
	dH = ik
	goto bN
bO:
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dI {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dI + 1
bR:
	dJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dJ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dK {
		goto aH
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dL
	if dL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aH:
	bl = bI
	a2 = cq
	dM = b + 36
	dN = 1
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aH
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dX {
		goto U
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dY
	if dY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ag = b
	goto d
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6 + 1
bT:
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d7 + 1
bU:
	iq = m.Env.PyException_GetTraceback(m, aL)
	a = m.M
	k = aL
	l = cy
	n = iq
	goto bF
bG:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aI
	}
	it = m.G11
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, eb, iu)
	a = m.M
	if iv != 0 {
		goto bV
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	h = ec
	e = k
	d = i
	f = l
	g = n
	goto a
aI:
	cA = Fn6820(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	if cA != 0 {
		as = cA
		goto aA
	}
	h = 0
	e = k
	d = i
	f = l
	g = n
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
bA:
	eh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eh {
		c5 = l2
		c6 = an
		c7 = ao
		c8 = ar
		c9 = al
		da = ak
		db = am
		dc = ap
		dd = aq
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eh + 1
	c5 = l2
	c6 = an
	c7 = ao
	c8 = ar
	c9 = al
	da = ak
	db = am
	dc = ap
	dd = aq
	goto O
bz:
	o = en
	p = eo
	q = er
	r = el
	s = ek
	t = em
	v = ep
	u = eq
	z = 139
	goto c
by:
	eu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eu {
		aA = cS
		aB = cQ
		aC = cP
		aD = cR
		goto j
	}
	ev = eu + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ev
	di = l2
	b2 = cS
	dj = ev
	b3 = cQ
	b4 = cP
	b5 = cR
	goto am
bx:
	ey = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ey {
		bi = l0
		a1 = b
		goto i
	}
	ez = ey + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ez
	cg = l0
	dm = l2
	ch = b
	dn = ez
	goto ab
bu:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = m.Env.PyDict_Copy(m, iR)
	a = m.M
	if N == 0 {
		h = 0
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(iT)+64))
	if eE == 0 {
		goto bW
	}
	iU = m.G1
	iV = m.Env.Py_EnterRecursiveCall(m, iU+15237)
	a = m.M
	if iV != 0 {
		h = N
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	eF = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, cX, eD, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eF != 0 {
		bp = eF
		goto aJ
	}
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW != 0 {
		h = N
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	iX = m.G1
	iY = m.G12
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	m.Env.PyErr_SetString(m, iZ, iX+46857)
	a = m.M
	h = N
	e = k
	d = i
	f = l
	g = n
	goto a
aJ:
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		goto aK
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eI
	if eI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	i0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	i1 = m.G43
	if i0 == i1 {
		goto bX
	}
	a4 = 0
	bq = as
	eN = d4
	eO = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	aN = Fn6815(m, bq, eN, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	if a4 == 0 {
		goto V
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eP {
		goto V
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eQ
	if eQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eR {
		goto aL
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eS
	if eS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	if aN == br {
		h = br
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	i2 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[72])))
	aO = m.Env.X_PyType_Lookup(m, eV, eW)
	a = m.M
	if aO == 0 {
		goto bm
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(i3)+136))
	if eX != 0 {
		goto bZ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eY {
		at = aO
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eY + 1
	at = aO
aN:
	i4 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[73])))
	aP = m.Env.X_PyType_Lookup(m, e0, e1)
	a = m.M
	if aP == 0 {
		goto bn
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+136))
	if e3 != 0 {
		goto b0
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e4 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = e4 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = aP
	e5 = e2
b2:
	i6 = m.G43
	if e5 == i6 {
		goto b3
	}
	bs = aQ
	a5 = 0
	fa = d4
	fb = -2147483648
b4:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	a6 = Fn6815(m, bs, fa, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	if a5 == fc {
		goto W
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fd {
		goto W
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fe
	if fe != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	ff = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ff {
		goto aO
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fg
	if fg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aO:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fh
	if a6 == fh {
		aS = k
		aT = i
		aU = l
		aV = n
		aW = at
		goto l
	}
	fi = Fn7094(m, l0, a6, b+60)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fj {
		goto aP
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fk
	if fk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if fi == 1 {
		goto b5
	}
	if fi != 0 {
		aS = k
		aT = i
		aU = l
		aV = n
		aW = at
		goto l
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = i7
	a7 = k
	bt = i8
	a8 = i
	a9 = l
	ba = n
	bb = at
	goto S
bW:
	eG = m.Env.PyObject_Call(m, cX, eD, N)
	a = m.M
	if eG == 0 {
		h = N
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	bp = eG
	goto aJ
bX:
	bL = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eJ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eJ + 1
b6:
	eK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eK {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eK + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	eL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eL {
		goto aQ
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eM
	if eM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	a4 = bL
	bq = bM
	eN = b + 36
	eO = 2
	goto bY
bZ:
	eZ = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN, eV)
	a = m.M
	if eZ == 0 {
		h = br
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	at = eZ
	goto aN
b0:
	bN = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, aP, aN, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	if bN == 0 {
		aS = k
		aT = i
		aU = l
		aV = n
		aW = at
		goto l
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aQ = bN
	e5 = i5
	goto b2
b3:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e6 + 1
b8:
	e7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = e7 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	e8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e8 {
		goto aR
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e9
	if e9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	bs = bO
	a5 = cY
	fa = b + 36
	fb = 1
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bP == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fl {
		goto X
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fm
	if fm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ag = b
	goto d
bq:
	fq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fq + 1
ca:
	c1 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fr {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fr + 1
cb:
	jb = m.Env.PyException_GetTraceback(m, aR)
	a = m.M
	bu = c1
	bv = aR
	bw = jb
	goto br
bs:
	ft = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	if ft == 0 {
		goto cc
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	if fu != 0 {
		goto cd
	}
cc:
	je = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = je
	jf = m.G1
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+24573, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	o = a7
	p = bu
	q = bv
	r = a8
	s = a9
	t = ba
	v = bb
	u = bw
	z = 138
	goto c
cd:
	c3 = m.T0[fu].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	if c3 != 0 {
		bQ = c3
		D = a7
		E = bu
		F = bv
		G = a8
		H = a9
		I = ba
		J = bb
		K = bw
		goto R
	}
	o = a7
	p = bu
	q = bv
	r = a8
	s = a9
	t = ba
	v = bb
	u = bw
	z = 138
	goto c
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fA {
		goto Y
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fB
	if fB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ag = b
	goto d
bg:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	jH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jH
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	jI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ag = b
	goto d
be:
	jN = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	df = jN
	goto bf
bb:
	jV = m.G1
	jW = m.Env.Py_EnterRecursiveCall(m, jV+15237)
	a = m.M
	if jW != 0 {
		goto aS
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, L, gB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		aX = gD
		goto an
	}
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX != 0 {
		goto aS
	}
	jY = m.G1
	jZ = m.G12
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+46857)
	a = m.M
aS:
	aX = 0
	goto an
bc:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b1 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gK {
		goto Z
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gL
	if gL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ag = b
	goto d
a9:
	j7 = m.G1
	j8 = m.Env.Py_EnterRecursiveCall(m, j7+15237)
	a = m.M
	if j8 != 0 {
		goto aT
	}
	g3 = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, d, bf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g3 != 0 {
		aY = g3
		goto ai
	}
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 != 0 {
		goto aT
	}
	ka = m.G1
	kb = m.G12
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	m.Env.PyErr_SetString(m, kc, ka+46857)
	a = m.M
aT:
	aY = 0
	goto ai
ba:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ke
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hc
	kf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kf
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	kg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kg
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	ag = b
	goto d
a7:
	kl = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	dk = kl
	goto a8
a4:
	kt = m.G1
	ku = m.Env.Py_EnterRecursiveCall(m, kt+15237)
	a = m.M
	if ku != 0 {
		goto aU
	}
	hK = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, C, hI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hK != 0 {
		a0 = hK
		goto ac
	}
	kv = m.Env.PyErr_Occurred(m)
	a = m.M
	if kv != 0 {
		goto aU
	}
	kw = m.G1
	kx = m.G12
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetString(m, ky, kw+46857)
	a = m.M
aU:
	a0 = 0
	goto ac
a5:
	*(*int64)(unsafe.Add(a, uint32(aZ)+28)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cf == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hS {
		goto aa
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hT
	if hT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 8
	ag = B
	goto d
}
func Fn8304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, hn, b, ho, bI, bJ, cM, bK, hp, hq, S, a0, hr, hs, ht, a1 int32
	var cN, d, cO, cP, hu, bL, hv, aw, cQ, a2, hw, hx, hy, cR, cS, cT int32
	var hz, hA, hB, cU, x, hC, hD, bM, bN, cV, cW, cX, cY, cZ, ax, Z int32
	var c0, c1, c, c2, c3, c4, c5, hE, hF, hG, c6, hH, c7, c8, c9, da int32
	var hI, db, hJ, dc, hK, hL, r, dd, hM, bO, hN, ay, de, df, hO, hP int32
	var hQ, dg, y, hR, dh, hS, di, hT, hU, z, bP, a3, dj, dk, hV, hW int32
	var bQ, bR, dl, dm, dn, do, dp, az, aa, dq, hX, hY, v, dr, ds, dt int32
	var du, hZ, h0, dv, a4, dw, h1, dx, h2, h3, h4, dy, a5, dz, dA, dB int32
	var dC, dD, dE, dF, a6, dG, dH, dI, h5, dJ, h6, h7, dK, dL, h8, dM int32
	var h9, ia, bS, T, dN, ib, bT, ic, aA, dO, dP, id, ie, ig, ih, ii int32
	var dQ, U, dR, dS, ij, dT, dU, dV, dW, ik, dX, il, bU, im, aB, dY int32
	var dZ, in, io, ip, iq, ir, d0, A, is, it, bV, bW, d1, d2, d3, d4 int32
	var aC, d5, ab, d6, n, d7, d8, d9, ea, iu, eb, ec, iv, iw, ed, ee int32
	var a7, ef, ix, eg, bX, eh, ei, aD, iy, iz, iA, iB, ej, iC, bY, ek int32
	var iD, el, em, iE, iF, iG, iH, a8, en, bZ, eo, ep, eq, b0, aE, aF int32
	var er, es, iI, s, et, eu, ev, iJ, b1, F, aG, ew, iK, iL, iM, ex int32
	var ey, ez, eA, eB, o, f, iN, eC, iO, eD, iP, eE, eF, iQ, iR, iS int32
	var iT, eG, eH, iU, eI, iV, eJ, iW, iX, B, b2, b3, iY, iZ, G, i0 int32
	var eK, i1, eL, i2, i3, C, eM, eN, i4, i5, b4, b5, eO, eP, eQ, eR int32
	var eS, aH, b6, eT, i6, i7, ac, eU, eV, b7, i8, b8, b9, ca, cb, cc int32
	var cd, eW, eX, eY, eZ, e0, e1, i9, a9, e2, e3, aI, q, ja, e4, jb int32
	var jc, jd, je, aJ, ce, e5, e6, jf, e7, jg, jh, ji, jj, jk, e8, jl int32
	var e9, jm, aK, fa, fb, jn, fc, fd, ba, fe, ff, jo, bb, fg, fh, aL int32
	var fi, fj, fk, fl, jp, cf, fm, jq, fn, fo, jr, js, jt, ju, fp, fq int32
	var fr, g, u, fs, jv, cg, jw, aM, ft, fu, jx, jy, jz, fv, D, jA int32
	var jB, ch, ci, fw, fx, fy, fz, fA, aN, ad, fB, p, fC, fD, fE, fF int32
	var fG, jC, jD, fH, fI, bc, fJ, jE, fK, cj, fL, fM, aO, jF, jG, jH int32
	var jI, ck, fN, fO, fP, jJ, jK, jL, bd, fQ, cl, fR, cm, fS, fT, aP int32
	var aQ, fU, fV, t, fW, fX, jM, cn, V, aR, fY, jN, jO, fZ, f0, f1 int32
	var f2, f3, f4, h, e, f5, f6, jP, f7, jQ, f8, jR, jS, W, f9, ga int32
	var gb, jT, jU, gc, jV, jW, be, gd, ge, gf, gg, jX, gh, jY, gi, jZ int32
	var j0, w, co, cp, j1, j2, H, j3, gj, j4, gk, j5, j6, E, gl, gm int32
	var j7, j8, cq, cr, gn, gp, gq, gr, gs, cs, aS, gt, j9, ka, ae, gu int32
	var gv, kb, gw, gx, gy, gz, gA, bf, gB, gC, kc, X, gD, kd, gE, gF int32
	var gG, ke, kf, kg, kh, ki, gH, kj, kk, kl, gI, gJ, gK, gL, km, kn int32
	var gM, bg, gN, ko, kp, kq, kr, bh, gO, gP, bi, gQ, gR, aT, ct, cu int32
	var cv, gS, gT, gU, ks, gV, gW, kt, ku, kv, bj, bk, bl, bm, bn, gX int32
	var gY, cw, I, J, K, L, N, O, gZ, bo, bp, bq, br, bs, bt, bu int32
	var bv, cx, bw, cy, cz, cA, cB, cC, cD, cE, g0, g1, bx, by, bz, bA int32
	var bB, bC, bD, bE, g2, g3, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, g4, g5, aU, P, aV, aW, aX, aY, g6, g7, cF, cG int32
	var cH, cI, at, g8, g9, ha, cJ, cK, i, j, k, l, hb, au, av, Q int32
	var R, hc, hd, he, hf, hg, hh, bF, bG, hi, hj, Y, bH, hk, hl, hm int32
	var aZ int32
	var kw int64
	_, _, _, _, _, _, _, _, _ = ht, hy, iB, iG, jt, jI, jL, ki, kv
	cL = 0
	hn = m.G0
	b = hn - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	ho = m.G1
	kw = *(*int64)(unsafe.Add(a, uint32(ho)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kw
	if l3 == cL {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bI < 0 {
		goto c
	}
	if bI == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2 + 6772
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 98896
	hw = m.G10
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, a2+98279, b+112)
	a = m.M
c:
	hm = m.G1
	Fn7966(m, hm+6745, 1938, hm+1698)
	a = m.M
	aZ = 0
g:
	m.G0 = b + 176
	return aZ
h:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH == 0 {
		aZ = Y
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hk {
		aZ = Y
		goto g
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hl
	if hl != 0 {
		aZ = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	aZ = Y
	goto g
L:
	hi = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hi {
		Y = bF
		goto h
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hj
	if hj != 0 {
		Y = bF
		goto h
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	Y = bF
	goto h
d:
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hc {
		goto M
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	if hd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if R == 0 {
		goto t
	}
	he = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < he {
		goto t
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hf
	if hf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if Q == 0 {
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto u
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	if av == 0 {
		Y = au
		goto h
	}
	bF = au
	bG = av
	goto L
a:
	hb = m.G1
	Fn7966(m, hb+6745, i, hb+1698)
	a = m.M
	au = 0
	av = j
	Q = k
	R = l
	goto d
v:
	i = cJ
	j = d
	k = cK
	l = 0
	goto a
N:
	if da != 0 {
		goto a3
	}
	hI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[77])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dc == 0 {
		goto a4
	}
	hK = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	r = hK
a5:
	if r != 0 {
		goto a6
	}
	cJ = 1945
	cK = 0
	goto v
w:
	c9 = m.G1
	Fn7966(m, c9+6745, 1943, c9+1698)
	a = m.M
	bF = 0
	bG = d
	goto L
x:
	hC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hD = m.G43
	if hC == hD {
		goto a7
	}
	cZ = b + 172
	ax = x
	Z = 0
	c0 = -2147483648
a8:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	c = Fn7958(m, ax, cZ, c0)
	a = m.M
	if Z == c1 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c4 {
		goto O
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	if c5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
O:
	if c == 0 {
		goto w
	}
	hE = m.G5
	hF = m.G30
	hG = m.G31
	c6 = base.B2i32(d == hG) | (base.B2i32(d == hF) | base.B2i32(d == hE))
	if c6 != 1 {
		goto a9
	}
	hH = m.G31
	da = base.B2i32(d == hH)
	goto N
ba:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bb
	}
	hz = m.G11
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cT, hA)
	a = m.M
	if hB == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cU = Fn7969(m, bL)
	a = m.M
	if cU == 0 {
		goto w
	}
	x = cU
	goto x
bc:
	if S == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
z:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bd:
	cP = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[75])))
	bL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[76])))
	hv = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bL, hv)
	a = m.M
	if aw == 0 {
		goto ba
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cQ {
		x = aw
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ + 1
	x = aw
	goto x
J:
	if l2 != 1 {
		goto a2
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cN + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a1
	d = a1
	goto z
K:
	bK = 0
	hp = m.G1
	hq = Fn8112(m, l3, l1+l2<<2, b+168, bK, b+164, l2, bI, hp+6772, bK)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hq < bK {
		goto bc
	}
	if l2 != 0 {
		d = S
		goto z
	}
	if S != 0 {
		d = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0 + 6772
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0 + 98896
	hr = m.G10
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, a0+98279, b+144)
	a = m.M
	goto c
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cM + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bJ
	goto K
a7:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
bg:
	cW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cW + 1
bh:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto P
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	cZ = b + 168
	ax = bM
	Z = bN
	c0 = 1
	goto a8
a9:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c7 <= c8 {
		da = c8
		goto N
	}
	cJ = 1944
	cK = c7
	goto v
A:
	if at == 0 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g8 {
		goto B
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g9
	if g9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	ha = m.G1
	Fn7966(m, ha+6745, cI, ha+1698)
	a = m.M
	au = 0
	av = cF
	Q = cG
	R = cH
	goto d
e:
	if P == 0 {
		goto C
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g6 {
		goto C
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g7
	if g7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	cF = aW
	cG = aX
	cH = aU
	cI = aV
	at = aY
	goto A
i:
	g4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g4 {
		aU = an
		P = ao
		aV = ap
		aW = aq
		aX = ar
		aY = as
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g5
	if g5 != 0 {
		aU = an
		P = ao
		aV = ap
		aW = aq
		aX = ar
		aY = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aU = an
	P = ao
	aV = ap
	aW = aq
	aX = ar
	aY = as
	goto e
f:
	if af == 0 {
		aU = ag
		P = ah
		aV = ai
		aW = aj
		aX = ak
		aY = al
		goto e
	}
	am = af
	an = ag
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	goto i
Q:
	g2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g2 {
		af = bx
		ag = by
		ah = bz
		ai = bA
		aj = bB
		ak = bC
		al = bE
		goto f
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g3
	if g3 != 0 {
		af = bx
		ag = by
		ah = bz
		ai = bA
		aj = bB
		ak = bC
		al = bE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	af = bx
	ag = by
	ah = bz
	ai = bA
	aj = bB
	ak = bC
	al = bE
	goto f
R:
	g0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g0 {
		goto S
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g1
	if g1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
S:
	if cD == 0 {
		af = cx
		ag = cy
		ah = cz
		ai = cA
		aj = cB
		ak = cC
		al = cE
		goto f
	}
	bx = cx
	by = cy
	bz = cz
	bA = cA
	bB = cB
	bC = cC
	bD = cD
	bE = cE
	goto Q
j:
	cx = bo
	bw = bp
	cy = bq
	cz = br
	cA = bs
	cB = bt
	cC = bu
	cD = bv
	cE = 0
	goto R
b:
	gZ = 0
	bo = gZ
	bp = I
	bq = J
	br = gZ
	bs = K
	bt = L
	bu = N
	bv = O
	goto j
T:
	cw = 0
	I = r
	J = cw
	K = gY
	L = d
	N = cw
	O = cw
	goto b
U:
	gY = 1945
	goto T
D:
	i = 1962
	j = u
	k = 0
	l = g
	goto a
k:
	gX = 0
	am = bj
	an = bk
	ao = gX
	ap = bl
	aq = bm
	ar = bn
	as = gX
	goto i
V:
	fs = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[75])))
	cg = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[78])))
	jw = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cg, jw)
	a = m.M
	if aM == 0 {
		goto bi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ft {
		D = aM
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ft + 1
	D = aM
W:
	jA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jB = m.G43
	if jA == jB {
		goto bj
	}
	fA = b + 172
	aN = D
	ad = 0
	fB = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	p = Fn7958(m, aN, fA, fB)
	a = m.M
	if ad == 0 {
		goto E
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	fE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	if p == 0 {
		goto D
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jC = m.G21
	if fG == jC {
		goto bl
	}
	jD = m.G20
	if fG != jD {
		goto bm
	}
	fH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fH != 2 {
		aO = fH
		goto Y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fJ {
		fK = fI
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fJ + 1
	jE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fK = jE
bn:
	cj = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if fL <= 1073741823 {
		cm = cj
		fS = fL
		fT = bc
		goto Z
	}
	aP = cj
	aQ = bc
aa:
	fU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fU {
		h = aP
		e = aQ
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fV
	if fV == 0 {
		f2 = p
		f3 = aP
		f4 = aQ
		goto ab
	}
	h = aP
	e = aQ
l:
	f5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f5 {
		goto ac
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f6
	if f6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	jP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[79])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if f8 == 0 {
		goto bo
	}
	jR = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, e, f7)
	a = m.M
	W = jR
bp:
	if W != 0 {
		goto bq
	}
	i = 1963
	j = h
	k = e
	l = g
	goto a
ad:
	g = fr
	u = d
	goto V
ae:
	bj = T
	bk = fq
	bl = 1949
	bm = d
	bn = 0
	goto k
af:
	i = 1950
	j = d
	k = 0
	l = fp
	goto a
ag:
	fk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fk {
		goto ah
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fl
	if fl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	jp = m.G5
	cf = 0
	fm = 1950
	jq = Fn8220(m)
	a = m.M
	if jq == cf {
		goto br
	}
	cF = d
	cG = cf
	cH = jp
	cI = fm
	at = F
	goto A
ai:
	I = B
	J = o
	K = b2
	L = f
	N = fi
	O = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = f
	au = aL
	av = f
	Q = 0
	R = o
	goto d
bs:
	aI = 0
	q = Fn8133(m, f, aI, aI)
	a = m.M
	if q != 0 {
		goto bt
	}
	i = 1959
	j = f
	k = aI
	l = o
	goto a
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eX {
		goto aj
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eY
	if eY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eZ {
		goto ak
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e0
	if e0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	e1 = 0
	i9 = Fn8211(m, c, o)
	a = m.M
	if i9 != -1 {
		goto bv
	}
	i = 1957
	j = f
	k = e1
	l = o
	goto a
F:
	eW = 0
	bo = b8
	bp = b9
	bq = ca
	br = eW
	bs = cb
	bt = cc
	bu = cd
	bv = eW
	goto j
a3:
	h5 = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < dJ {
		goto bw
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = dJ + 1
bw:
	if c6 == 0 {
		goto bx
	}
	h7 = m.G31
	dM = base.B2i32(d == h7)
by:
	h9 = m.G5
	if dM == 0 {
		fr = h9
		goto ad
	}
	ia = m.G5
	bS = 0
	T = Fn8133(m, d, bS, bS)
	a = m.M
	if T != 0 {
		goto bz
	}
	i = 1949
	j = d
	k = bS
	l = ia
	goto a
a4:
	hL = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	r = hL
	goto a5
a6:
	dd = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[75])))
	bO = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[80])))
	hN = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bO, hN)
	a = m.M
	if ay == 0 {
		goto bA
	}
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		y = ay
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = de + 1
	y = ay
al:
	hR = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[81])))
	hS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if di == 0 {
		goto bB
	}
	hT = m.T0[di].(func(*base.Module, int32, int32) int32)(m, y, dh)
	a = m.M
	z = hT
bC:
	bP = 1945
	if z != 0 {
		goto bD
	}
	a3 = 0
	bo = a3
	bp = r
	bq = a3
	br = y
	bs = bP
	bt = d
	bu = a3
	bv = a3
	goto j
bA:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bE
	}
	hO = m.G11
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, df, hP)
	a = m.M
	if hQ == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dg = Fn7969(m, bO)
	a = m.M
	if dg == 0 {
		goto U
	}
	y = dg
	goto al
bB:
	hU = m.Env.PyObject_GetAttr(m, y, dh)
	a = m.M
	z = hU
	goto bC
bD:
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	hV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hW = m.G43
	if hV == hW {
		goto bF
	}
	dp = b + 172
	az = z
	aa = 0
	dq = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hY
	v = Fn7958(m, az, dp, dq)
	a = m.M
	if aa == 0 {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	if v == 0 {
		gY = bP
		goto T
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = m.G20
	if hZ != h0 {
		goto bH
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dv <= a4 {
		goto ao
	}
	if a4 <= dv>>1 {
		goto ao
	}
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dw + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a4 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(h1+a4<<2))) = v
n:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a6 != 0 {
		goto bJ
	}
	cJ = 1947
	cK = 0
	goto v
bF:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dl + 1
bK:
	dm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dm + 1
bL:
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	dp = b + 168
	az = bQ
	aa = bR
	dq = 2
	goto bG
bM:
	dA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto n
as:
	b8 = v
	b9 = r
	ca = dz
	cb = bP
	cc = d
	cd = 0
	goto F
bH:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	dy = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, h4, b+168, int32(-2147483646), dy)
	a = m.M
	if a5 != 0 {
		goto bM
	}
	dz = dy
	goto as
ao:
	dx = 0
	h2 = m.Env.PyList_Append(m, r, v)
	a = m.M
	if h2 < dx {
		dz = dx
		goto as
	}
	goto n
bJ:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = c
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = d
	dI = 0
	au = a6
	av = d
	Q = dI
	R = dI
	goto d
bx:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	h8 = m.G5
	if dK <= dL {
		dM = dL
		goto by
	}
	i = 1949
	j = d
	k = dK
	l = h8
	goto a
bz:
	dN = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[75])))
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[84])))
	ic = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bT, ic)
	a = m.M
	if aA == 0 {
		goto bP
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		U = aA
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dO + 1
	U = aA
at:
	dR = 0
	dS = m.Env.PySequence_Contains(m, U, T)
	a = m.M
	ij = m.G5
	if dR <= dS {
		goto bQ
	}
	b8 = T
	b9 = U
	ca = ij
	cb = 1949
	cc = d
	cd = dR
	goto F
bP:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bR
	}
	id = m.G11
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.G5
	ih = m.Env.PyErr_GivenExceptionMatches(m, dP, ie)
	a = m.M
	if ih == 0 {
		fq = ig
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	ii = m.G5
	dQ = Fn7969(m, bT)
	a = m.M
	if dQ == 0 {
		fq = ii
		goto ae
	}
	U = dQ
	goto at
bQ:
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	ik = m.G5
	if dS != 1 {
		fr = ik
		goto ad
	}
	dX = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[75])))
	bU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[85])))
	im = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, il, bU, im)
	a = m.M
	if aB == 0 {
		goto bS
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		A = aB
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dY + 1
	A = aB
aw:
	is = *(*int32)(unsafe.Add(a, uint32(A)+4))
	it = m.G43
	if is == it {
		goto bT
	}
	aC = A
	d5 = b + 172
	ab = 0
	d6 = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	n = Fn7958(m, aC, d5, d6)
	a = m.M
	if ab == 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d7 {
		goto H
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d8
	if d8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		goto ax
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	iu = m.G5
	eb = 0
	if n != 0 {
		goto bV
	}
	i = 1950
	j = d
	k = eb
	l = iu
	goto a
bS:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bW
	}
	in = m.G11
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.G5
	iq = m.Env.PyErr_GivenExceptionMatches(m, dZ, io)
	a = m.M
	if iq == 0 {
		fp = ip
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ir = m.G5
	d0 = Fn7969(m, bU)
	a = m.M
	if d0 == 0 {
		fp = ir
		goto af
	}
	A = d0
	goto aw
bT:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d1 + 1
bX:
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d2 + 1
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	aC = bV
	d5 = b + 168
	ab = bW
	d6 = 2
	goto bU
bV:
	ec = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iv = m.G21
	if ec == iv {
		goto bZ
	}
	iw = m.G20
	if ec != iw {
		goto b0
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ed != 2 {
		aD = ed
		goto az
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ef {
		eg = ee
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ef + 1
	ix = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eg = ix
b1:
	bX = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if eh <= 1073741823 {
		ep = eh
		eq = a7
		b0 = bX
		goto aA
	}
	aE = a7
	aF = bX
aB:
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		o = aE
		f = aF
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es == 0 {
		ez = n
		eA = aE
		eB = aF
		goto aC
	}
	o = aE
	f = aF
o:
	iN = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < eC {
		goto aD
	}
	iO = m.G5
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = eD
	if eD != 0 {
		goto aD
	}
	iP = m.G5
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
aD:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	iQ = m.G31
	if f == iQ {
		goto aF
	}
	iR = m.G30
	if f == iR {
		goto aF
	}
	iS = m.G5
	if f != iS {
		goto b2
	}
aF:
	iT = m.G31
	eH = base.B2i32(f == iT)
b3:
	if eH != 0 {
		goto bs
	}
	iU = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[77])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eJ == 0 {
		goto b4
	}
	iW = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	B = iW
b5:
	if B != 0 {
		goto b6
	}
	i = 1955
	j = f
	k = eb
	l = o
	goto a
aC:
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	o = eA
	f = eB
	goto o
b0:
	iI = m.G5
	s = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if s != 0 {
		goto b7
	}
	et = 0
	I = n
	J = iI
	K = 1950
	L = d
	N = et
	O = et
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b0))) = ep + 1
	aE = eq
	aF = b0
	goto aB
b8:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	en = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < en {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = en + 1
b9:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741824 <= eo {
		aE = a8
		aF = bZ
		goto aB
	}
	ep = eo
	eq = a8
	b0 = bZ
	goto aA
az:
	if aD < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	iy = m.G1
	iz = m.G25
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+98363, b+64)
	a = m.M
	ej = 0
	iC = m.G5
	I = n
	J = iC
	K = 1950
	L = d
	N = ej
	O = ej
	goto b
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ei == 2 {
		goto b8
	}
	aD = ei
	goto az
ca:
	bY = 0
	ek = 1950
	iD = m.G5
	if !(bY <= aD) {
		I = n
		J = iD
		K = ek
		L = d
		N = bY
		O = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	el = m.G1
	if aD == 1 {
		goto cb
	}
	em = 24710
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el + em
	iE = m.G25
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_Format(m, iF, el+49421, b+80)
	a = m.M
	iH = m.G5
	I = n
	J = iH
	K = ek
	L = d
	N = bY
	O = 0
	goto b
cb:
	em = 98896
	goto cc
b7:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto aG
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(iJ)+112))
	F = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if F == 0 {
		fj = 0
		goto ag
	}
	aG = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aG == 0 {
		fj = 1
		goto ag
	}
	ew = 0
	iK = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn8223(m, iK, 2)
	a = m.M
	iM = m.G5
	if !(ew <= iL) {
		bx = aG
		by = iM
		bz = ew
		bA = 1950
		bB = d
		bC = 0
		bD = s
		bE = F
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		o = F
		f = aG
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ey
	if ey != 0 {
		o = F
		f = aG
		goto o
	}
	ez = s
	eA = F
	eB = aG
	goto aC
b2:
	eG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eG {
		eH = eG
		goto b3
	}
	i = 1951
	j = f
	k = 0
	l = o
	goto a
b4:
	iX = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	B = iX
	goto b5
b6:
	b2 = 1955
	b3 = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[80])))
	G = Fn7955(m, iZ)
	a = m.M
	if G == b3 {
		fi = b3
		goto ai
	}
	i0 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[81])))
	i1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if eL == 0 {
		goto cd
	}
	i2 = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, G, eK)
	a = m.M
	C = i2
ce:
	if C == 0 {
		I = B
		J = o
		K = b2
		L = f
		N = b3
		O = G
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eM {
		goto aH
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eN
	if eN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i5 = m.G43
	if i4 == i5 {
		goto cf
	}
	eS = b + 172
	aH = C
	b6 = 0
	eT = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i7
	ac = Fn7958(m, aH, eS, eT)
	a = m.M
	Fn7932(m, b6)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto aI
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	b7 = 0
	if ac == b7 {
		fi = b7
		goto ai
	}
	i8 = Fn8211(m, B, ac)
	a = m.M
	if i8 != -1 {
		goto bu
	}
	b8 = ac
	b9 = B
	ca = o
	cb = b2
	cc = f
	cd = b7
	goto F
cd:
	i3 = m.Env.PyObject_GetAttr(m, G, eK)
	a = m.M
	C = i3
	goto ce
cf:
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eO {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eO + 1
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eP {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eP + 1
ci:
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto aJ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	eS = b + 168
	aH = b4
	b6 = b5
	eT = 2
	goto cg
bv:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a9 == 0 {
		i = 1958
		j = f
		k = e1
		l = o
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e3 {
		aL = a9
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e3 + 1
	aL = a9
	goto m
bt:
	ja = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[87])))
	if q != e4 {
		goto ck
	}
	ba = 1
I:
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aK:
	if ba == 0 {
		g = o
		u = f
		goto V
	}
	jo = Fn8211(m, c, o)
	a = m.M
	if jo != -1 {
		goto cl
	}
	i = 1960
	j = f
	k = aI
	l = o
	goto a
ck:
	jb = m.G5
	if q == jb {
		ba = 0
		goto I
	}
	jc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jd = m.G17
	if jc != jd {
		goto cm
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if je != 1 {
		goto cn
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ce = aJ & 32
	e5 = int32(uint32(aJ)>>2) & 7
	if e5 == 1 {
		goto co
	}
	if e5 != 2 {
		goto cp
	}
	if ce == 0 {
		goto cq
	}
	if aJ&64 != 0 {
		goto cr
	}
	e6 = 28
cs:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(q+e6))))
	aK = jf
p:
	if aK == 59 {
		fa = 2
		goto ct
	}
cn:
	fa = 3
ct:
	ba = base.B2i32(2 == fa)
	goto I
cm:
	fb = 0
	jn = m.Env.PyObject_RichCompare(m, q, e4, int32(2))
	a = m.M
	fc = Fn8148(m, jn)
	a = m.M
	if fb <= fc {
		ba = fc
		goto I
	}
	fd = 0
	af = q
	ag = o
	ah = fd
	ai = 1959
	aj = f
	ak = fd
	al = fb
	goto f
cp:
	if ce == 0 {
		goto cu
	}
	if aJ&64 != 0 {
		goto cv
	}
	e8 = 28
cw:
	e9 = q + e8
cx:
	jm = *(*int32)(unsafe.Add(a, uint32(e9)))
	aK = jm
	goto p
cq:
	jj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(jj))))
	aK = jk
	goto p
co:
	if ce == 0 {
		goto cy
	}
	if aJ&64 != 0 {
		goto cz
	}
	e7 = 28
cA:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(q+e7))))
	aK = jg
	goto p
cr:
	e6 = 20
	goto cs
cy:
	jh = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	aK = ji
	goto p
cz:
	e7 = 20
	goto cA
cu:
	jl = *(*int32)(unsafe.Add(a, uint32(q)+28))
	e9 = jl
	goto cx
cv:
	e8 = 20
	goto cw
cl:
	bb = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bb == 0 {
		i = 1961
		j = f
		k = aI
		l = o
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fg + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fh {
		aL = bb
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fh + 1
	aL = bb
	goto m
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj
	fn = m.G1
	if F != 0 {
		goto cC
	}
	fo = 24710
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn + fo
	jr = m.G25
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, fn+49421, b+96)
	a = m.M
	ju = m.G5
	cF = d
	cG = cf
	cH = ju
	cI = fm
	at = F
	goto A
cC:
	fo = 98896
	goto cD
bi:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cE
	}
	jx = m.G11
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fu, jy)
	a = m.M
	if jz == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fv = Fn7969(m, cg)
	a = m.M
	if fv == 0 {
		goto D
	}
	D = fv
	goto W
bj:
	ch = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fw {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fw + 1
cF:
	fx = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fx {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fx + 1
cG:
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto aL
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fz
	if fz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	fA = b + 168
	aN = ch
	ad = ci
	fB = 2
	goto bk
aM:
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto aN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	ks = Fn8220(m)
	a = m.M
	if ks != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gS
	gV = m.G1
	if V != 0 {
		goto cI
	}
	gW = 24710
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gV + gW
	kt = m.G25
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, gV+49421, b+48)
	a = m.M
cH:
	aU = g
	P = V
	aV = 1962
	aW = u
	aX = 0
	aY = 0
	goto e
ab:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	h = f3
	e = f4
	goto l
cK:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto aO
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	jM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(jM)+112))
	V = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if V != 0 {
		goto cL
	}
	gS = 0
	goto aM
aP:
	bj = p
	bk = g
	bl = 1962
	bm = u
	bn = 0
	goto k
bm:
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto cK
	}
	goto aP
Z:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fS + 1
	aP = cm
	aQ = fT
	goto aa
cM:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fQ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fQ + 1
cN:
	cl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fR {
		aP = cl
		aQ = bd
		goto aa
	}
	cm = cl
	fS = fR
	fT = bd
	goto Z
Y:
	if aO < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	jF = m.G1
	jG = m.G25
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_Format(m, jH, jF+98363, b+16)
	a = m.M
	goto aP
bl:
	fM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fM == 2 {
		goto cM
	}
	aO = fM
	goto Y
cO:
	ck = 0
	fN = 1962
	if aO < ck {
		bj = p
		bk = g
		bl = fN
		bm = u
		bn = ck
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	fO = m.G1
	if aO == 1 {
		goto cP
	}
	fP = 24710
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fO + fP
	jJ = m.G25
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_Format(m, jK, fO+49421, b+32)
	a = m.M
	bj = p
	bk = g
	bl = fN
	bm = u
	bn = ck
	goto k
cP:
	fP = 98896
	goto cQ
cL:
	aR = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aR == 0 {
		gS = 1
		goto aM
	}
	fY = 0
	jN = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	jO = Fn8223(m, jN, 2)
	a = m.M
	if !(fY <= jO) {
		fZ = 0
		cx = fZ
		bw = aR
		cy = g
		cz = V
		cA = 1962
		cB = u
		cC = fY
		cD = fZ
		cE = t
		goto R
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		h = aR
		e = V
		goto l
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		h = aR
		e = V
		goto l
	}
	f2 = t
	f3 = aR
	f4 = V
	goto ab
bo:
	jS = m.Env.PyObject_GetAttr(m, e, f7)
	a = m.M
	W = jS
	goto bp
bq:
	f9 = m.Env.PyObject_Size(m, W)
	a = m.M
	if f9 != -1 {
		goto cR
	}
	ct = W
	cu = 0
	cv = 1963
aQ:
	am = ct
	an = g
	ao = cu
	ap = cv
	aq = h
	ar = e
	as = 0
	goto i
cR:
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aR:
	if f9 != 0 {
		goto cS
	}
	jT = m.G5
	if g == jT {
		goto aS
	}
	jU = Fn8211(m, c, g)
	a = m.M
	if jU != -1 {
		goto aS
	}
	i = 1965
	j = h
	k = e
	l = g
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = h
	au = aT
	av = h
	Q = e
	R = g
	goto d
cS:
	kc = m.G5
	if g == kc {
		goto r
	}
	X = m.Env.PyList_New(m, int32(1))
	a = m.M
	if X != 0 {
		goto cT
	}
	i = 1971
	j = h
	k = e
	l = g
	goto a
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gc + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	be = m.Env.PyObject_VectorcallMethod(m, jW, b+168, int32(-2147483646), int32(0))
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto aT
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ge
	if ge != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	if be == 0 {
		i = 1966
		j = h
		k = e
		l = g
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aU:
	jX = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[77])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if gi == 0 {
		goto cV
	}
	jZ = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, c, gh)
	a = m.M
	w = jZ
cW:
	if w != 0 {
		goto cX
	}
	i = 1967
	j = h
	k = e
	l = g
	goto a
cV:
	j0 = m.Env.PyObject_GetAttr(m, c, gh)
	a = m.M
	w = j0
	goto cW
cX:
	co = 1967
	cp = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[80])))
	H = Fn7955(m, j2)
	a = m.M
	if H == cp {
		ct = w
		cu = cp
		cv = co
		goto aQ
	}
	j3 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[89])))
	j4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if gk == 0 {
		goto cY
	}
	j5 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, H, gj)
	a = m.M
	E = j5
cZ:
	if E != 0 {
		goto c0
	}
	am = w
	an = g
	ao = cp
	ap = co
	aq = h
	ar = e
	as = H
	goto i
cY:
	j6 = m.Env.PyObject_GetAttr(m, H, gj)
	a = m.M
	E = j6
	goto cZ
c0:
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
	j7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j8 = m.G43
	if j7 == j8 {
		goto c1
	}
	gs = b + 172
	cs = 0
	aS = E
	gt = -2147483647
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ka
	ae = Fn7958(m, aS, gs, gt)
	a = m.M
	Fn7932(m, cs)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gu {
		goto aW
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gv
	if gv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	if ae != 0 {
		goto c3
	}
	ct = w
	cu = 0
	cv = co
	goto aQ
c1:
	cq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gn {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gn + 1
c4:
	gp = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gp {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gp + 1
c5:
	gq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gq {
		goto aX
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gr
	if gr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	gs = b + 168
	cs = cr
	aS = cq
	gt = 2
	goto c2
c3:
	kb = Fn8211(m, w, ae)
	a = m.M
	if kb == -1 {
		gw = 0
		bo = w
		bp = ae
		bq = g
		br = gw
		bs = 1967
		bt = h
		bu = e
		bv = gw
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		goto aY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gy
	if gy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aY:
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aZ
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aZ:
	bf = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bf == 0 {
		i = 1969
		j = h
		k = e
		l = g
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gB + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = c
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		aT = bf
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
	aT = bf
	goto q
r:
	km = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kn = m.G20
	if km != kn {
		goto c7
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gM <= bg {
		goto a0
	}
	if bg <= gM>>1 {
		goto a0
	}
	gN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gN {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gN + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg + 1
	ko = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ko+bg<<2))) = e
s:
	bi = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bi != 0 {
		goto c9
	}
	i = 1973
	j = h
	k = e
	l = g
	goto a
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gD + 1
da:
	kd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(kd))) = g
	gE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+56))
	if gF == 0 {
		goto db
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	if gG != 0 {
		goto dc
	}
db:
	ke = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ke
	kf = m.G1
	kg = m.G10
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, kf+11081, b)
	a = m.M
	gI = 1971
	gJ = 0
dd:
	I = X
	J = g
	K = gI
	L = h
	N = e
	O = gJ
	goto b
de:
	gK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gK {
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto r
dc:
	gH = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[91])))
	kl = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, e, kk, X)
	a = m.M
	if gH <= kl {
		goto de
	}
	gI = 1971
	gJ = gH
	goto dd
c7:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bh = m.Env.PyObject_VectorcallMethod(m, kr, b+168, int32(-2147483646), int32(0))
	a = m.M
	if bh != 0 {
		goto df
	}
	i = 1972
	j = h
	k = e
	l = g
	goto a
a0:
	kp = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= kp {
		goto s
	}
	i = 1972
	j = h
	k = e
	l = g
	goto a
df:
	gO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gO {
		goto s
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gP
	if gP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto s
c9:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gQ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = c
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gR {
		aT = bi
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gR + 1
	aT = bi
	goto q
cI:
	gW = 98896
	goto cJ
}
func Fn9582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, gQ, b, co, aQ, cp, bx, cq, by, cr, bz, cs, bA, gR, gS, bB int32
	var ct, bC, cu, bD, cv, aR, gT, gU, gV, bE, gW, gX, cw, cx, bF, bG int32
	var gY, bH, bI, ac, ad, gZ, g0, g1, g2, cy, d, S, c, bJ, cz, g3 int32
	var g4, g5, g6, cA, cB, cC, cD, g7, g8, cE, g9, ha, hb, k, cF, cG int32
	var hc, bK, hd, as, cH, cI, he, hf, hg, cJ, B, hh, cK, hi, cL, hj int32
	var hk, t, aS, cM, cN, hl, hm, aT, aU, cO, cP, cQ, cR, ae, at, cS int32
	var cT, bL, u, cU, cV, cW, cX, cY, cZ, hn, ho, c0, aV, c1, hp, c2 int32
	var hq, hr, hs, bM, aW, c3, c4, c5, c6, c7, c8, bN, ht, hu, hv, hw int32
	var c9, aX, da, hx, hy, hz, db, hA, bO, hB, au, dc, dd, hC, hD, hE int32
	var de, bP, hF, hG, df, hH, hI, hJ, bQ, av, hK, bR, T, hL, dg, bS int32
	var dh, bT, di, hM, U, l, n, dj, dk, hN, bU, hO, aw, dl, dm, hP int32
	var hQ, hR, dn, v, hS, do, hT, dp, hU, hV, w, aY, dq, hW, hX, af int32
	var ag, dr, ds, bV, bW, dt, du, G, V, aZ, a0, dv, ah, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, f, dK, hY, hZ, h0 int32
	var dL, a1, dM, dN, dO, ai, a2, dP, dQ, bX, dR, h1, a3, W, H, h2 int32
	var dS, h3, h4, h5, h6, h7, bY, dT, bZ, dU, h8, dV, b0, dW, h9, ia int32
	var b1, b2, dX, ib, dY, ic, id, ie, e, a4, dZ, ig, b3, ih, ax, d0 int32
	var d1, ii, ij, ik, d2, C, il, d3, im, d4, in, io, D, d5, d6, ip int32
	var iq, ay, az, d7, d8, b4, b5, d9, ea, I, X, a5, a6, ir, is, eb int32
	var o, ec, ed, ee, ef, it, iu, eg, a7, eh, iv, ei, iw, ix, iy, ej int32
	var a8, ek, el, em, en, eo, ep, a9, iz, iA, iB, iC, eq, iD, b6, iE int32
	var aA, er, es, iF, iG, iH, et, E, iI, eu, iJ, ev, iK, iL, F, b7 int32
	var ew, ex, iM, iN, aB, aC, ey, ez, b8, b9, eA, eB, J, Y, ba, bb int32
	var ca, aj, eC, eD, eE, eF, eG, eH, iO, iP, iQ, eI, eJ, eK, iR, eL int32
	var iS, cb, eM, eN, cc, eO, eP, cd, eQ, eR, eS, bc, eT, eU, eV, eW int32
	var eX, iT, eY, iU, eZ, iV, iW, e0, e1, iX, ce, iY, aD, e2, e3, iZ int32
	var i0, i1, e4, cf, e5, e6, Z, i2, e7, i3, e8, i4, i5, x, e9, fa int32
	var fb, i6, i7, fc, i8, i9, ja, bd, jb, jc, be, cg, fd, fe, ff, fg int32
	var aE, fh, fi, fj, fk, jd, bf, fl, fm, ch, fn, fo, fp, fq, fr, aF int32
	var fs, je, jf, jg, ft, fu, fv, fw, jh, ji, fx, jj, jk, jl, aa, fy int32
	var fz, jm, jn, ak, fA, fB, fC, fD, fE, fF, fG, fH, fI, jo, jp, jq int32
	var fJ, fK, fL, fM, fN, fO, ci, fP, fQ, aG, aH, aI, aJ, fR, al, am int32
	var an, ao, ap, fS, bg, fT, fU, fV, fW, fX, fY, ab, jr, fZ, js, f0 int32
	var jt, ju, y, cj, f1, f2, jv, jw, bh, ck, f3, f4, f5, f6, aq, f7 int32
	var aK, f8, cl, ar, f9, ga, gb, gc, cm, gd, jx, jy, jz, ge, gf, gg int32
	var gh, gi, g, h, i, gj, aL, aM, gk, bi, bj, bk, bl, bm, gl, gm int32
	var K, L, N, O, P, bn, gn, gp, p, Q, z, q, r, R, bo, gq int32
	var gr, gs, gt, bp, gu, gv, gw, gx, gy, gz, gA, s, A, j, gB, gC int32
	var bq, gD, gE, br, gF, gG, bs, gH, gI, aN, bt, jA, jB, jC, bu, gJ int32
	var gK, bv, gL, gM, bw, gN, gO, gP, aO, aP int32
	var jD, jE int64
	_, _ = gV, jC
	cn = 0
	gQ = m.G0
	b = gQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	co = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	if l3 == cn {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto j
	}
	if aQ == 0 {
		goto U
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 24710
	gT = m.G10
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aR+98279, b)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bv == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bw == 0 {
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gN {
		goto t
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO
	if gO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	gP = m.G1
	Fn9448(m, gP+60353, 290, gP+741)
	a = m.M
	aO = 0
	aP = b
l:
	m.G0 = aP + 112
	return aO
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bu == 0 {
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gJ {
		goto k
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gK
	if gK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 24710
	jA = m.G10
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, bt+98279, b+32)
	a = m.M
	goto j
aW:
	aN = ad + 2
	goto e
aX:
	aN = ad + 3
	goto e
aY:
	aN = l2 + bG
	goto e
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
aZ:
	g3 = m.G31
	if c == g3 {
		goto X
	}
	g4 = m.G30
	if c == g4 {
		goto X
	}
	g5 = m.G5
	if c != g5 {
		goto a0
	}
X:
	g6 = m.G31
	cC = base.B2i32(c == g6)
a1:
	if cC != 0 {
		goto a2
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = m.G9
	g8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[94])))
	if cD == g7 {
		goto a3
	}
	g9 = m.G28
	if cD != g9 {
		goto a4
	}
a3:
	ha = Fn9573(m, d, cE)
	a = m.M
	k = ha
a5:
	if k != 0 {
		goto a6
	}
	g = 0
	h = c
	i = 293
a:
	gj = 0
	K = g
	L = h
	N = gj
	O = gj
	P = i
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn == 0 {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gn {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gp
	if gp != 0 {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	p = K
	Q = L
	z = b
	q = N
	r = O
	R = P
c:
	bo = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if bo == 0 {
		goto u
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gq {
		goto u
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gr
	if gr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bp = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if bp == 0 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gu {
		goto w
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gv
	if gv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		goto x
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if q == 0 {
		goto y
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	gA = m.G1
	Fn9448(m, gA+60353, R, gA+741)
	a = m.M
	s = 0
	A = Q
	j = z
d:
	gB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gB {
		goto Y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gC
	if gC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if bq == 0 {
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gD {
		goto z
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gE
	if gE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if br == 0 {
		goto A
	}
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		goto A
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if bs == 0 {
		aO = s
		aP = j
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gH {
		aO = s
		aP = j
		goto l
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gI
	if gI != 0 {
		aO = s
		aP = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aO = s
	aP = j
	goto l
Z:
	cw = 3
	cx = l2 & cw
	if cx == cw {
		bI = l2
		goto a7
	}
	bF = b + 88 + l2<<2
	bG = 0
a8:
	gY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gY == 0 {
		goto aY
	}
	bH = bG + 1
	if cx^bH != 3 {
		bF = bF + 4
		bG = bH
		goto a8
	}
	bI = l2 + bH
a7:
	if uint32(l2) < 3 {
		goto m
	}
	ac = b + 88 + bI<<2
	ad = bI
a9:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gZ == 0 {
		aN = ad
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if g0 != 0 {
		goto ba
	}
	aN = ad + 1
	goto e
aT:
	bE = 0
	gW = m.G1
	gX = Fn9537(m, l3, cp, b+64, bE, b+88, l2, aQ, gW+60525, bE)
	a = m.M
	if gX < bE {
		goto j
	}
	goto Z
U:
	if l2 != 3 {
		goto aV
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ct {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ct + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cu {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cu + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cv + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	goto m
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cs {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cs + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = 0
	gR = m.G1
	gS = Fn9537(m, l3, cp, b+64, bA, b+88, l2, aQ, gR+60525, bA)
	a = m.M
	if gS < bA {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto Z
W:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cr {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cr + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	goto V
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cq + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	goto W
ba:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if g1 == 0 {
		goto aW
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if g2 == 0 {
		goto aX
	}
	cy = ad + 4
	if cy != 3 {
		ac = ac + 16
		ad = cy
		goto a9
	}
	goto m
aa:
	gl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gl {
		K = bi
		L = c
		N = bk
		O = bl
		P = bm
		goto n
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gm
	if gm != 0 {
		K = bi
		L = c
		N = bk
		O = bl
		P = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	K = bi
	L = c
	N = bk
	O = bl
	P = bm
	goto n
f:
	gk = 0
	bi = aL
	bj = k
	bk = gk
	bl = gk
	bm = aM
	goto aa
ab:
	aL = 0
	aM = 293
	goto f
a0:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cA <= cB {
		cC = cB
		goto a1
	}
	g = cA
	h = c
	i = 292
	goto a
ac:
	jr = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[95])))
	js = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if f0 == 0 {
		goto bh
	}
	jt = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, ab, fZ)
	a = m.M
	y = jt
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	cj = 296
	if y == 0 {
		g = aX
		h = c
		i = cj
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f1 {
		goto ad
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f2
	if f2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jw = m.G43
	if jv == jw {
		goto bj
	}
	aq = 0
	f7 = b + 68
	aK = y
	f8 = -2147483648
bk:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = Fn9439(m, aK, f7, f8, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	if aq == cl {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	gb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gb {
		goto ae
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gc
	if gc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	if ar == cm {
		g = cm
		h = c
		i = cj
		goto a
	}
	gd = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[96])))
	jz = m.Env.PyObject_SetItem(m, d, jy, ar)
	a = m.M
	if jz < gd {
		g = gd
		h = c
		i = cj
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gg = m.G5
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < gh {
		s = gg
		A = c
		j = b
		goto d
	}
	gi = m.G5
	*(*int32)(unsafe.Add(a, uint32(gi))) = gh + 1
	s = gi
	A = c
	j = b
	goto d
a2:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bl
	}
	f = c
o:
	dK = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[97])))
	h0 = m.Env.PyObject_SetItem(m, d, hZ, f)
	a = m.M
	if dK <= h0 {
		goto bm
	}
	g = dK
	h = f
	i = 307
	goto a
a4:
	hb = m.Env.PyObject_GetItem(m, d, cE)
	a = m.M
	k = hb
	goto a5
a6:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[98])))
	bK = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[99])))
	hd = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bK, hd)
	a = m.M
	if as == cF {
		goto bn
	}
	cH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cH {
		B = as
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cH + 1
	B = as
ag:
	hh = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[100])))
	hi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if cL == 0 {
		goto bo
	}
	hj = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, B, cK)
	a = m.M
	t = hj
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	aS = 293
	if t == 0 {
		aL = B
		aM = aS
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	hl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hm = m.G43
	if hl == hm {
		goto bq
	}
	ae = 0
	at = t
	cS = b + 68
	cT = -2147483648
br:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	u = Fn9439(m, at, cS, cT, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if ae == bL {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	if u == cZ {
		aL = cW
		aM = aS
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ho = m.G20
	if hn != ho {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c0 <= aV {
		goto aj
	}
	if aV <= c0>>1 {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aV + 1
	hp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(hp+aV<<2))) = u
p:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[97])))
	hv = m.G5
	hw = m.Env.PyObject_SetItem(m, d, hu, hv)
	a = m.M
	if bN <= hw {
		goto bu
	}
	c9 = 0
	p = c9
	Q = c
	z = b
	q = bN
	r = c9
	R = 294
	goto c
bn:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bv
	}
	he = m.G11
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, cI, hf)
	a = m.M
	if hg == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cJ = Fn9455(m, bK)
	a = m.M
	if cJ == 0 {
		goto ab
	}
	B = cJ
	goto ag
bo:
	hk = m.Env.PyObject_GetAttr(m, B, cK)
	a = m.M
	t = hk
	goto bp
bq:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cO {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cO + 1
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cP + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto am
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	if cR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	ae = aT
	at = aU
	cS = b + 64
	cT = 1
	goto br
bs:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bM = 0
	aW = m.Env.PyObject_VectorcallMethod(m, hs, b+64, int32(-2147483646), bM)
	a = m.M
	if aW == bM {
		aL = bM
		aM = aS
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto p
aj:
	c2 = 0
	hq = m.Env.PyList_Append(m, k, u)
	a = m.M
	if hq < c2 {
		aL = c2
		aM = aS
		goto f
	}
	goto p
bu:
	aX = 0
	da = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[102])))
	hy = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[103])))
	hz = m.Env.PyObject_SetItem(m, d, hx, hy)
	a = m.M
	if !(aX <= hz) {
		g = aX
		h = c
		i = 295
		goto a
	}
	db = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[98])))
	bO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[104])))
	hB = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bO, hB)
	a = m.M
	if au == 0 {
		goto by
	}
	dc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	ab = au
	goto ac
by:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto an
	}
	hC = m.G11
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dd, hD)
	a = m.M
	if hE != 0 {
		goto bA
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	g = de
	h = c
	i = 296
	goto a
an:
	bP = Fn9455(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	if bP != 0 {
		ab = bP
		goto ac
	}
	g = aX
	h = c
	i = 296
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
g:
	fS = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = U
	if bg == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if l == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fX {
		goto F
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fY
	if fY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if am == 0 {
		K = al
		L = c
		N = an
		O = ao
		P = ap
		goto n
	}
	bi = al
	bj = am
	bk = an
	bl = ao
	bm = ap
	goto aa
h:
	fR = 0
	al = fR
	am = fR
	an = aH
	ao = aI
	ap = aJ
	goto g
i:
	aH = ai
	aI = 0
	aJ = aG
	goto h
ao:
	al = 0
	am = e
	an = fP
	ao = fQ
	ap = a4
	goto g
G:
	fP = ci
	fQ = 0
	goto ao
ap:
	aH = 0
	aI = a9
	aJ = 305
	goto h
bm:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	e1 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[98])))
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[105])))
	iY = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iX, ce, iY)
	a = m.M
	if aD == e0 {
		goto bB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e2 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	Z = aD
bD:
	i2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[106])))
	i3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if e8 == 0 {
		goto bE
	}
	i4 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, Z, e7)
	a = m.M
	x = i4
bF:
	if x != 0 {
		goto bG
	}
	g = 0
	h = f
	i = 308
	goto a
b:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 == ai {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
H:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	dR = *(*int32)(unsafe.Add(a, uint32(av)+88))
	h1 = m.G25
	a3 = 301
	if dR == bX {
		aG = a3
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h1)))
	if W == H {
		goto I
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(h2)+84))
	if dS&67108864 == 0 {
		goto bH
	}
	h3 = Fn9583(m, W, H)
	a = m.M
	b1 = h3
aq:
	if b1 == 0 {
		aG = a3
		goto i
	}
I:
	b2 = m.G1
	Fn9448(m, b2+60353, 301, b2+741)
	a = m.M
	Fn9570(m, av, b+108, b+100, b+104)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ib = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[94])))
	if dX == ib {
		goto bI
	}
	ic = m.G28
	if dX != ic {
		goto bJ
	}
bI:
	id = Fn9573(m, d, dY)
	a = m.M
	e = id
bK:
	a4 = 303
	if e == 0 {
		aG = a4
		goto i
	}
	dZ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[98])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[99])))
	ih = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ig, b3, ih)
	a = m.M
	if ax == 0 {
		goto bL
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d0 {
		C = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d0 + 1
	C = ax
ar:
	il = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[107])))
	im = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if d4 == 0 {
		goto bM
	}
	in = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, C, d3)
	a = m.M
	D = in
bN:
	if D == 0 {
		fP = ai
		fQ = C
		goto ao
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto as
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	ip = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iq = m.G43
	if ip == iq {
		goto bO
	}
	I = 0
	X = D
	a5 = -2147483647
	a6 = bQ
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = is
	eb = 0
	o = Fn9439(m, X, a6, a5, eb)
	a = m.M
	if I == eb {
		goto K
	}
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto K
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if o != 0 {
		goto bP
	}
	ci = 0
	goto G
au:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	goto b
bQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dM {
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dN
	if dN != 0 {
		goto b
	}
	dO = a1
	goto au
bR:
	if 1073741823 < aY {
		goto b
	}
	dL = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL == 0 {
		dO = v
		goto au
	}
	goto b
bl:
	df = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[102])))
	hJ = m.Env.PyObject_SetItem(m, d, hI, c)
	a = m.M
	if !(df <= hJ) {
		g = df
		h = c
		i = 299
		goto a
	}
	bQ = b + 68
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bR = hK
bS:
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	if T == 0 {
		goto bT
	}
	hL = m.G5
	if T != hL {
		goto bU
	}
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dg != 0 {
		bR = dg
		goto bS
	}
	bS = 0
	U = bS
	l = bS
	n = bS
bV:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[98])))
	bU = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[105])))
	hO = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bU, hO)
	a = m.M
	if aw == dj {
		goto bW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		v = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
	v = aw
av:
	hS = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[109])))
	hT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dp == 0 {
		goto bX
	}
	hU = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, v, do)
	a = m.M
	w = hU
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto bR
	}
	if 1073741823 < aY {
		goto aw
	}
	dq = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	hW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hX = m.G43
	if hW == hX {
		goto bZ
	}
	G = 0
	V = w
	aZ = bQ
	a0 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	dv = 0
	ah = Fn9439(m, V, aZ, a0, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if G == dv {
		goto M
	}
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ax
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if ah == dA {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	if l == dD {
		goto N
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if U == 0 {
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if n == 0 {
		f = ah
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		f = ah
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		f = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = ah
	goto o
bU:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dh + 1
b0:
	bT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < di {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = di + 1
b1:
	hM = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = bT
	n = hM
	goto bV
bW:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto b2
	}
	hP = m.G11
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, dm, hQ)
	a = m.M
	if hR == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dn = Fn9455(m, bU)
	a = m.M
	if dn == 0 {
		goto b
	}
	v = dn
	goto av
bX:
	hV = m.Env.PyObject_GetAttr(m, v, do)
	a = m.M
	w = hV
	goto bY
bZ:
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dr + 1
b3:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ds {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ds + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	bV = 2
	bW = b + 64
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		G = af
		V = ag
		aZ = bW
		a0 = bV
		goto L
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		G = af
		V = ag
		aZ = bW
		a0 = bV
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = af
	V = ag
	aZ = bW
	a0 = bV
	goto L
bH:
	h4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+84))
	if -1 < h5 {
		goto q
	}
	if -1 < dS {
		goto q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if h6&1073741824 == 0 {
		goto q
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if h7&64 == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if bY == 0 {
		goto b5
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if dT < 1 {
		aG = a3
		goto i
	}
	bZ = bY + 16
	dU = dT
b6:
	h8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if h8 == H {
		goto I
	}
	dV = dU + -1
	if dV == 0 {
		aG = a3
		goto i
	}
	bZ = bZ + 4
	dU = dV
	goto b6
q:
	ia = m.Env.PyErr_GivenExceptionMatches(m, W, H)
	a = m.M
	b1 = ia
	goto aq
b5:
	b0 = W
b7:
	if b0 == 0 {
		goto b8
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b0)+128))
	if dW != H {
		b0 = dW
		goto b7
	}
	goto I
b8:
	h9 = m.G14
	b1 = base.B2i32(H == h9)
	goto aq
bJ:
	ie = m.Env.PyObject_GetItem(m, d, dY)
	a = m.M
	e = ie
	goto bK
bL:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto b9
	}
	ii = m.G11
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, d1, ij)
	a = m.M
	if ik == 0 {
		ci = ai
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	d2 = Fn9455(m, b3)
	a = m.M
	if d2 == 0 {
		ci = ai
		goto G
	}
	C = d2
	goto ar
bM:
	io = m.Env.PyObject_GetAttr(m, C, d3)
	a = m.M
	D = io
	goto bN
bO:
	ay = *(*int32)(unsafe.Add(a, uint32(D)+8))
	az = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
ca:
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8 + 1
cb:
	b4 = 2
	b5 = b + 64
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d9 {
		I = az
		X = ay
		a5 = b4
		a6 = b5
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ea
	if ea != 0 {
		I = az
		X = ay
		a5 = b4
		a6 = b5
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	I = az
	X = ay
	a5 = b4
	a6 = b5
	goto J
bP:
	it = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iu = m.G20
	if it != iu {
		goto cc
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eg <= a7 {
		goto az
	}
	if a7 <= eg>>1 {
		goto az
	}
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eh + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7 + 1
	iv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+a7<<2))) = o
r:
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	a9 = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[97])))
	iB = m.G5
	iC = m.Env.PyObject_SetItem(m, d, iA, iB)
	a = m.M
	if a9 <= iC {
		goto ce
	}
	aH = 0
	aI = a9
	aJ = 304
	goto h
cc:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ej = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, iy, b+64, int32(-2147483646), ej)
	a = m.M
	if a8 != 0 {
		goto cf
	}
	al = o
	am = e
	an = ej
	ao = 0
	ap = a4
	goto g
az:
	ei = 0
	iw = m.Env.PyList_Append(m, e, o)
	a = m.M
	if ei <= iw {
		goto r
	}
	al = o
	am = e
	an = ei
	ao = 0
	ap = a4
	goto g
cf:
	ek = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto r
ce:
	eq = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[98])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[104])))
	iE = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b6, iE)
	a = m.M
	if aA == 0 {
		goto cg
	}
	er = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < er {
		E = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = er + 1
	E = aA
aC:
	iI = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[95])))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ev == 0 {
		goto ch
	}
	iK = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, E, eu)
	a = m.M
	F = iK
ci:
	b7 = 305
	if F == 0 {
		aH = E
		aI = a9
		aJ = b7
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iN = m.G43
	if iM == iN {
		goto cj
	}
	J = 0
	Y = F
	ba = -2147483648
	bb = bQ
P:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	aj = Fn9439(m, Y, bb, ba, ca)
	a = m.M
	if J == ca {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	eE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	if aj != 0 {
		goto ck
	}
	eG = 0
	aH = eG
	aI = eG
	aJ = b7
	goto h
cg:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cl
	}
	iF = m.G11
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, es, iG)
	a = m.M
	if iH == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	et = Fn9455(m, b6)
	a = m.M
	if et == 0 {
		goto ap
	}
	E = et
	goto aC
ch:
	iL = m.Env.PyObject_GetAttr(m, E, eu)
	a = m.M
	F = iL
	goto ci
cj:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey + 1
cm:
	ez = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ez {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez + 1
cn:
	b8 = 1
	b9 = b + 64
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		J = aC
		Y = aB
		ba = b8
		bb = b9
		goto P
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eB
	if eB != 0 {
		J = aC
		Y = aB
		ba = b8
		bb = b9
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	J = aC
	Y = aB
	ba = b8
	bb = b9
	goto P
ck:
	eH = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[96])))
	iQ = m.Env.PyObject_SetItem(m, d, iP, aj)
	a = m.M
	if !(eH <= iQ) {
		eI = 0
		al = aj
		am = eI
		an = eH
		ao = eI
		ap = b7
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eJ {
		goto aF
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK
	if eK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	iR = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eL {
		goto co
	}
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS))) = eL + 1
co:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eQ {
		goto aI
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eR
	if eR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = U
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	if bc == eT {
		goto R
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		goto R
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eV
	if eV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	iT = m.G5
	if n == 0 {
		s = iT
		A = c
		j = b
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	iU = m.G5
	if 1073741823 < eY {
		s = iU
		A = c
		j = b
		goto d
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ
	iV = m.G5
	if eZ != 0 {
		s = iV
		A = c
		j = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	iW = m.G5
	s = iW
	A = c
	j = b
	goto d
bB:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aJ
	}
	iZ = m.G11
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, e3, i0)
	a = m.M
	if i1 != 0 {
		goto cp
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e4
	e5 = e4
cq:
	e6 = 0
	p = e6
	Q = f
	z = b
	q = e5
	r = e6
	R = 308
	goto c
aJ:
	cf = Fn9455(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	if cf != 0 {
		Z = cf
		goto bD
	}
	e5 = 0
	goto cq
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bE:
	i5 = m.Env.PyObject_GetAttr(m, Z, e7)
	a = m.M
	x = i5
	goto bF
bG:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e9 {
		goto aK
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa
	if fa != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aK:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i6 = m.G9
	i7 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[97])))
	if fb == i6 {
		goto cr
	}
	i8 = m.G28
	if fb != i8 {
		goto cs
	}
cr:
	i9 = Fn9573(m, d, fc)
	a = m.M
	bd = i9
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if bd != 0 {
		goto cu
	}
	fF = x
	fG = 0
	fH = 308
cv:
	p = fF
	Q = f
	z = b
	q = fG
	r = 0
	R = fH
	goto c
cs:
	ja = m.Env.PyObject_GetItem(m, d, fc)
	a = m.M
	bd = ja
	goto ct
cw:
	fI = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[96])))
	jq = m.Env.PyObject_SetItem(m, d, jp, ak)
	a = m.M
	if fI <= jq {
		goto cx
	}
	g = fI
	h = f
	i = 309
	goto a
cu:
	jb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jc = m.G43
	if jb == jc {
		goto cy
	}
	aE = x
	fh = 0
	fi = b + 68
	fj = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fh
	fk = 0
	jd = Fn9439(m, aE, fi, fj, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jd
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == fk {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fn = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	fr = 308
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF != 0 {
		goto cA
	}
	g = 0
	h = f
	i = fr
	goto a
cy:
	be = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
cC:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	aE = cg
	fh = be
	fi = b + 64
	fj = 2
	goto cz
cA:
	fs = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[102])))
	jg = m.Env.PyObject_SetItem(m, d, jf, aF)
	a = m.M
	if !(fs <= jg) {
		g = fs
		h = f
		i = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		goto aO
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu
	if fu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fv + 1
cD:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jh = m.G9
	ji = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[102])))
	if fw == jh {
		goto cE
	}
	jj = m.G28
	if fw != jj {
		goto cF
	}
cE:
	jk = Fn9573(m, d, fx)
	a = m.M
	aa = jk
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	fy = 309
	if aa != 0 {
		goto cH
	}
	fz = 0
	p = S
	Q = f
	z = b
	q = fz
	r = fz
	R = fy
	goto c
cF:
	jl = m.Env.PyObject_GetItem(m, d, fx)
	a = m.M
	aa = jl
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = m.Env.PyObject_VectorcallMethod(m, jn, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fA {
		goto aP
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fB
	if fB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	if ak != 0 {
		goto cw
	}
	fF = fE
	fG = 0
	fH = fy
	goto cv
cx:
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fJ {
		goto aR
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fK
	if fK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < fM {
		fO = fL
		goto cI
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	fO = fN
cI:
	s = fO
	A = f
	j = b
	goto d
bh:
	ju = m.Env.PyObject_GetAttr(m, ab, fZ)
	a = m.M
	y = ju
	goto bi
bj:
	bh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = f3 + 1
cJ:
	f4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f4 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = f4 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	f5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f5 {
		goto aS
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f6
	if f6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	aq = ck
	f7 = b + 64
	aK = bh
	f8 = 1
	goto bk
}
func Fn9894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, hW, v, hX, co, cp, dn, cq, hY, hZ, aO, b1, h0, h1, h2, b2 int32
	var do, K, cr, dp, cs, h3, h4, b3, h5, h6, h7, dq, dr, ds, dt, aP int32
	var h8, h9, ct, aK, du, dv, dw, dx, dy, dz, dA, dB, ia, cu, dC, ib int32
	var ic, dD, bo, Y, b, c, y, j, W, X, n, o, dE, dF, id, ie int32
	var a1, dG, dH, dI, dJ, dK, dL, ig, ih, a2, cv, dM, dN, dO, ii, ij int32
	var ik, il, im, in, io, ip, dP, dQ, dR, dS, iq, a3, p, dT, dU, dV int32
	var dW, ir, is, dX, dY, dZ, d0, d1, d2, it, b4, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, f, bp, b5, bq, cw, br, d, bs, b6, bt, w, bu, iu int32
	var ad, iv, eb, iw, cx, ix, ec, au, iy, iz, iA, iB, iC, b7, ed, ee int32
	var iD, bv, cy, ef, cz, eg, eh, ei, ej, bw, ek, el, cA, cB, cC, iE int32
	var iF, cD, em, iG, iH, bx, iI, iJ, by, en, b8, eo, ep, eq, iK, iL int32
	var k, er, es, et, eu, iM, iN, u, ev, ew, a4, ex, iO, b9, iP, iQ int32
	var iR, ey, iS, ez, eA, iT, iU, iV, iW, eB, eC, iX, eD, eE, iY, eF int32
	var iZ, eG, i0, eH, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, cE, jb int32
	var eI, eJ, jc, eK, eL, jd, je, jf, eM, ca, jg, eN, eO, jh, ji, eP int32
	var jj, jk, jl, eQ, eR, jm, eS, jn, eT, jo, eU, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, ae, jz, cb, cF, eV, af, eW, eX, x, eY, eZ int32
	var e0, e1, jA, jB, jC, e2, e3, e4, e5, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, bz, Z, jL, e6, e7, jM, jN, jO, jP, e8, cc, e9, fa, av, jQ int32
	var fb, fc, aQ, aR, fd, fe, ff, jR, jS, a5, cG, fg, fh, fi, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, fj, j1, j2, j3, fk, bA, aw, bB, cH, fl int32
	var cI, fm, fn, fo, fp, bC, fq, fr, cJ, cK, cL, j4, j5, cM, fs, j6 int32
	var j7, j8, j9, ka, cd, ft, fu, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, fv, fw, kb, a6, a7, fx, kc, kd, ce, fy, fz, fA, fB, fC, fD int32
	var fE, fF, cN, cO, cP, cQ, cR, ke, kf, bN, fG, cf, fH, aS, aL, aT int32
	var aU, aV, aW, aX, aY, aZ, fI, fJ, cg, fK, fL, e, g, i, l, s int32
	var t, r, aa, q, fM, fN, kg, kh, h, fO, fP, fQ, fR, ki, fS, fT int32
	var kj, kk, kl, km, kn, fU, cS, fV, cT, ko, fW, kp, bO, kq, bP, fX int32
	var fY, fZ, f0, kr, ks, kt, ku, kv, f1, cU, kw, ch, kx, bQ, ky, ag int32
	var f2, f3, f4, f5, kz, kA, ah, f6, cV, f7, f8, f9, ga, gb, kB, kC int32
	var a8, gc, cW, gd, ge, gf, kD, kE, ab, gg, gh, gi, kF, kG, a9, cX int32
	var gj, gk, gl, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var gm, gn, kU, ba, ax, gp, cY, kV, cZ, kW, bR, kX, ai, gq, gr, gs int32
	var gt, gu, gv, kY, kZ, bb, gw, c0, gx, gy, gz, k0, k1, k2, k3, k4 int32
	var bS, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, z, gK, gL, k5, k6 int32
	var ay, gM, gN, gO, ci, gP, k7, k8, gQ, gR, gS, gT, gU, cj, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, gV, gW, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aM, gX, gY, gZ, g0, L, N, O, P, Q int32
	var R, S, T, U, V, ac, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, g1, g2, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, g3, g4 int32
	var A, B, C, J, D, E, F, G, H, I, g5, dc, dd, g6, g7, g8 int32
	var g9, ha, de, hb, hc, hd, he, k9, hf, hg, df, hh, hi, hj, dg, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, dh, di, dj int32
	var bT, bU, bV, bW, bX, bY, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, ck, cl, cm, hK, hL, a0, aN, cn, hM, hN, bZ, b0 int32
	var la, lb, lc, hO, hP, ld, le, lf, hQ, hR, lg, lh, hS, hT int64
	var li, bn, lj, lk, hU, dk, ll, hV, dl, lm, ln, lo, lp, lq float64
	_, _, _, _, _, _, _ = h2, h7, i9, jx, kv, kT, k4
	dm = 0
	hW = m.G0
	v = hW - 160
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = dm
	hX = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(hX)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(v)+144)) = la
	if l3 == dm {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto g
	}
	if co == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(v+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = b3 + 44660
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = b3 + 2478
	*(*int32)(unsafe.Add(a, uint32(v)+92)) = b3 + 98896
	h5 = m.G10
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, b3+98279, v+80)
	a = m.M
g:
	dt = m.G1
	Fn9771(m, dt+44646, 73, dt+2156)
	a = m.M
	bZ = 0
	b0 = v
n:
	m.G0 = b0 + 160
	return bZ
o:
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+140))
	if cn == 0 {
		bZ = a0
		b0 = aN
		goto n
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hM {
		bZ = a0
		b0 = aN
		goto n
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hN
	if hN != 0 {
		bZ = a0
		b0 = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bZ = a0
	b0 = aN
	goto n
aa:
	hK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hK {
		a0 = ck
		aN = cm
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hL
	if hL != 0 {
		a0 = ck
		aN = cm
		goto o
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	a0 = ck
	aN = cm
	goto o
ab:
	if bY == 0 {
		goto y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hy {
		goto y
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hz
	if hz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
y:
	if bT == 0 {
		goto z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hA {
		goto z
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hB
	if hB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
z:
	if bU == 0 {
		goto A
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hC {
		goto A
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hD
	if hD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
A:
	if bV == 0 {
		goto B
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hE {
		goto B
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hF
	if hF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
B:
	if bX == 0 {
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hG {
		goto C
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hH
	if hH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hI {
		goto D
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hJ
	if hJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if di == 0 {
		a0 = dh
		aN = dj
		goto o
	}
	ck = dh
	cl = di
	cm = dj
	goto aa
ac:
	dh = hp
	di = hr
	dj = hs
	bT = hq
	bU = hu
	bV = hv
	bW = hw
	bX = hx
	bY = ht
	goto ab
ad:
	if 1073741823 < df {
		goto ae
	}
	ho = df + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ho
	if ho != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ae:
	hp = hf
	hq = hg
	hr = hi
	hs = hh
	ht = hj
	hu = hk
	hv = hl
	hw = hm
	hx = hn
	goto ac
af:
	k9 = *(*int32)(unsafe.Add(a, uint32(de)))
	hf = 0
	hg = g7
	df = k9
	hh = g8
	hi = g9
	hj = ha
	dg = de
	hk = hb
	hl = hc
	hm = hd
	hn = he
	goto ad
E:
	g6 = m.G1
	Fn9771(m, g6+44646, dc, g6+2156)
	a = m.M
	g7 = Y
	g8 = b
	g9 = c
	ha = dd
	de = j
	hb = W
	hc = X
	hd = n
	he = o
	goto af
a:
	g5 = m.G1
	Fn9771(m, g5+44646, J, g5+2156)
	a = m.M
	if D == 0 {
		goto a7
	}
	g7 = C
	g8 = A
	g9 = B
	ha = I
	de = D
	hb = E
	hc = F
	hd = G
	he = H
	goto af
p:
	g3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g3 {
		A = bd
		B = be
		C = bf
		J = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		goto a
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g4
	if g4 != 0 {
		A = bd
		B = be
		C = bf
		J = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	A = bd
	B = be
	C = bf
	J = bg
	D = bh
	E = bi
	F = bj
	G = bk
	H = bl
	I = bm
	goto a
c:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g1 {
		goto ag
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g2
	if g2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ag:
	if aj == 0 {
		A = ak
		B = al
		C = am
		J = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		I = at
		goto a
	}
	bc = aj
	bd = ak
	be = al
	bf = am
	bg = an
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	bl = as
	bm = at
	goto p
a8:
	ia = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[112])))
	dC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dC {
		dD = cu
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dC + 1
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[112])))
	dD = ic
a9:
	bo = 0
	Y = bo
	b = v
	c = ct
	y = dD
	j = dy
	W = bo
	X = bo
	n = bo
	o = bo
F:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	dF = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	a1 = m.Env.PyObject_VectorcallMethod(m, ie, b+144, int32(-2147483645), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto ah
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if a1 != 0 {
		goto bb
	}
	dc = 78
	dd = y
	goto E
ai:
	dB = m.G1
	Fn9771(m, dB+44646, dz, dB+2156)
	a = m.M
	ck = 0
	cl = dA
	cm = v
	goto aa
G:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[113])))
	ct = m.Env.PyUnicode_Concat(m, h9, aP)
	a = m.M
	if ct != 0 {
		goto bc
	}
	aK = 0
	ac = aP
	aj = aK
	ak = v
	al = K
	am = aK
	an = 75
	ao = aK
	ap = aK
	aq = aK
	ar = aK
	as = aK
	at = aK
	goto c
bd:
	ds = m.Env.PyObject_Str(m, K)
	a = m.M
	if ds != 0 {
		aP = ds
		goto G
	}
	dz = 75
	dA = K
	goto ai
be:
	if aO == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
H:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		cs = cr
		goto bf
	}
	dp = cr + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	cs = dp
bf:
	h3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h4 = m.G17
	if h3 != h4 {
		goto bd
	}
	if 1073741823 < cs {
		aP = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
	aP = K
	goto G
Y:
	if l2 != 1 {
		goto a6
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < do {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = do + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = b2
	K = b2
	goto H
Z:
	cq = 0
	hY = m.G1
	hZ = Fn9873(m, l3, l1+l2<<2, v+144, cq, v+140, l2, co, hY+44660, cq)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if hZ < cq {
		goto be
	}
	if l2 != 0 {
		K = aO
		goto H
	}
	if aO != 0 {
		K = aO
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+120)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+112)) = b1 + 44660
	*(*int32)(unsafe.Add(a, uint32(v)+116)) = b1 + 2478
	*(*int32)(unsafe.Add(a, uint32(v)+124)) = b1 + 98896
	h0 = m.G10
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, b1+98279, v+112)
	a = m.M
	goto g
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dn + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = cp
	goto Z
bc:
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dy = m.Env.PyList_New(m, int32(0))
	a = m.M
	if dy != 0 {
		goto a8
	}
	dz = 76
	dA = ct
	goto ai
b:
	A = L
	B = N
	C = P
	J = Q
	D = R
	E = S
	F = T
	G = U
	H = O
	I = V
	goto a
h:
	gX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gX {
		goto al
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gY
	if gY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
al:
	if az == 0 {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gZ {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g0
	if g0 != 0 {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	L = aA
	N = aB
	O = aC
	P = aD
	Q = aE
	R = aF
	S = aG
	T = aH
	U = aI
	V = aJ
	goto b
bi:
	gV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gV {
		goto am
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gW
	if gW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
am:
	if db == 0 {
		A = c1
		B = c2
		C = c3
		J = c4
		D = c5
		E = c6
		F = c7
		G = c8
		H = c9
		I = da
		goto a
	}
	az = 0
	aA = c1
	aB = c2
	aC = c9
	aD = c3
	aE = c4
	aF = c5
	aG = c6
	aH = c7
	aI = c8
	aJ = da
	aM = db
	goto h
bb:
	dI = Fn9895(m, a1, y)
	a = m.M
	if !(0 <= dI) {
		bc = a1
		bd = b
		be = c
		bf = Y
		bg = 78
		bh = j
		bi = W
		bj = X
		bk = n
		bl = o
		bm = y
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if dI == 0 {
		goto bj
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ig = m.G36
	ih = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[115])))
	if dL != ig {
		goto bk
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cv&1 == 0 {
		goto bl
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dM {
		p = a2
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dM + 1
	p = a2
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	dW = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dX = m.Env.PyObject_VectorcallMethod(m, is, b+144, int32(-2147483645), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if dX != 0 {
		goto bn
	}
	dc = 80
	dd = p
	goto E
j:
	if a3 != 0 {
		p = a3
		goto ao
	}
	dc = 79
	dd = y
	goto E
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dN != 0 {
		goto bp
	}
	dS = dR
bq:
	iq = m.Env.PyLong_FromLong(m, dS+1)
	a = m.M
	a3 = iq
	goto j
bj:
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if dP <= 1073741823 {
		goto br
	}
	hp = j
	hq = Y
	hr = c
	hs = b
	ht = y
	hu = W
	hv = X
	hw = n
	hx = o
	goto ac
bk:
	in = m.G35
	if dL != in {
		goto bs
	}
	li = *(*float64)(unsafe.Add(a, uint32(y)+8))
	io = m.Env.PyFloat_FromDouble(m, base.F64_add(li, float64(1)))
	a = m.M
	a3 = io
	goto j
bl:
	dN = cv & 2
	dO = int32(uint32(cv) >> 3)
	if dO == 1 {
		goto bo
	}
	if dO != 2 {
		goto bt
	}
	lb = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	lc = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	hO = lb<<30 | lc
	if dN != 0 {
		goto bu
	}
	hP = hO
bv:
	ii = m.Env.PyLong_FromLongLong(m, hP+1)
	a = m.M
	a3 = ii
	goto j
bt:
	ij = m.G36
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+48))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.T0[il].(func(*base.Module, int32, int32) int32)(m, y, a2)
	a = m.M
	a3 = im
	goto j
bu:
	hP = 0 - hO
	goto bv
bs:
	ip = m.Env.PyNumber_InPlaceAdd(m, y, a2)
	a = m.M
	a3 = ip
	goto j
br:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	hf = j
	hg = Y
	df = dQ
	hh = b
	hi = c
	hj = y
	dg = j
	hk = W
	hl = X
	hm = n
	hn = o
	goto ad
bp:
	dS = 0 - dR
	goto bq
bn:
	if Y == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
bw:
	it = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[112])))
	d3 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d3 + 1
bx:
	if W == 0 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if X == 0 {
		goto ar
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		d8 = X
		goto as
	}
	d9 = 0
	ea = X
by:
	bp = p
	bq = b4
	br = d9
	bs = dX
	bt = ea
	bu = b4
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
at:
	switch cw {
	case 0:
		goto bz
	default:
	}
	iu = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[112])))
	iv = m.G5
	if ad == iv {
		goto au
	}
	if d == ad {
		aQ = ad
		aR = w
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iw = m.G35
	if eb != iw {
		goto bA
	}
	bn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 15 < uint32(cx) {
		goto bB
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if base.F64_gt(bn, base.F64_convert_i32_s(ix*(1-cx&3))) == 0 {
		av = w
		goto d
	}
q:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	eq = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	k = m.Env.PyObject_VectorcallMethod(m, iL, b+144, int32(-2147483644), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if k != 0 {
		goto bD
	}
	A = b
	B = c
	C = d
	J = 83
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
as:
	d9 = 1
	ea = d8
	goto by
ar:
	d8 = W
	goto as
ax:
	goto bi
f:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fM + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = q
	fN = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = g
	h = m.Env.PyObject_VectorcallMethod(m, kh, e+144, int32(-2147483644), int32(0))
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		goto ay
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fP
	if fP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	if h != 0 {
		goto bF
	}
	A = e
	B = g
	C = i
	J = 89
	D = l
	E = s
	F = t
	G = r
	H = aa
	I = q
	goto a
az:
	if fH != 0 {
		goto bG
	}
	e = aS
	g = aL
	i = aT
	l = aU
	s = aV
	t = aW
	r = aX
	aa = aY
	q = aZ
	goto f
r:
	fH = int32(uint32(cf) >> 31)
	aS = b
	aL = c
	aT = d
	aU = j
	aV = f
	aW = aR
	aX = n
	aY = o
	aZ = p
	goto az
K:
	if bN != 0 {
		goto bH
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
bI:
	bp = ce
	bq = x
	br = 0
	bs = f
	bt = f
	bu = x
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
	goto at
bJ:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bN = ke - kf
	goto K
L:
	bp = cN
	bq = cO
	br = 1
	bs = cP
	bt = cQ
	bu = cR
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
	goto at
bz:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	cN = f
	cO = b5
	cP = d
	cQ = b6
	cR = b5
	goto L
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aA
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		cN = ce
		cO = x
		cP = f
		cQ = f
		cR = x
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF == 0 {
		goto bI
	}
	cN = ce
	cO = x
	cP = f
	cQ = f
	cR = x
	goto L
bL:
	ac = c
	aj = f
	ak = b
	al = c
	am = d
	an = 86
	ao = j
	ap = f
	aq = x
	ar = n
	as = o
	at = p
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	fx = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ce = m.Env.PyObject_VectorcallMethod(m, kd, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto aB
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fz
	if fz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	fA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if ce != 0 {
		goto bK
	}
	bc = f
	bd = b
	be = c
	bf = d
	bg = 86
	bh = j
	bi = f
	bj = x
	bk = n
	bl = o
	bm = p
	goto p
k:
	if a6 == 0 {
		goto bL
	}
	a7 = a6
	goto M
bM:
	fv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fh != 0 {
		goto bN
	}
	fw = fv
bO:
	kb = m.Env.PyLong_FromLong(m, fw+1)
	a = m.M
	a6 = kb
	goto k
s:
	if 0 <= bD {
		fH = bD
		aS = bE
		aL = bF
		aT = bG
		aU = bH
		aV = bI
		aW = bJ
		aX = bK
		aY = bL
		aZ = bM
		goto az
	}
	A = bE
	B = bF
	C = bG
	J = 87
	D = bH
	E = bI
	F = bJ
	G = bK
	H = bL
	I = bM
	goto a
bP:
	j6 = m.G31
	if aw == j6 {
		goto aD
	}
	j7 = m.G30
	if aw == j7 {
		goto aD
	}
	j8 = m.G5
	if aw != j8 {
		goto bQ
	}
aD:
	j9 = m.G31
	cd = base.B2i32(aw == j9)
bR:
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		bD = cd
		bE = b
		bF = c
		bG = d
		bH = j
		bI = f
		bJ = bA
		bK = n
		bL = o
		bM = p
		goto s
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fu
	if fu != 0 {
		bD = cd
		bE = b
		bF = c
		bG = d
		bH = j
		bI = f
		bJ = bA
		bK = n
		bL = o
		bM = p
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bD = cd
	bE = b
	bF = c
	bG = d
	bH = j
	bI = f
	bJ = bA
	bK = n
	bL = o
	bM = p
	goto s
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if bB != cH {
		goto bT
	}
	bC = int32(uint32(bB) >> 3)
bU:
	if bC != 0 {
		goto bV
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
aE:
	aw = m.Env.PyObject_RichCompare(m, d, fk, int32(0))
	a = m.M
	if aw != 0 {
		goto bP
	}
	A = b
	B = c
	C = d
	J = 87
	D = j
	E = f
	F = bA
	G = n
	H = o
	I = p
	goto a
bW:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j1 = m.G35
	if fj != j1 {
		goto bX
	}
	j2 = Fn9898(m, d, aQ)
	a = m.M
	bD = j2
	bE = b
	bF = c
	bG = d
	bH = j
	bI = f
	bJ = aR
	bK = n
	bL = o
	bM = p
	goto s
bY:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fd + 1
bZ:
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fe + 1
b0:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jR = m.G36
	jS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[115])))
	if ff != jR {
		goto b1
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cG&1 == 0 {
		goto b2
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fg {
		a7 = a5
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fg + 1
	a7 = a5
	goto M
b3:
	bc = Z
	bd = b
	be = c
	bf = d
	bg = 84
	bh = j
	bi = f
	bj = x
	bk = n
	bl = o
	bm = p
	goto p
av:
	if d != aQ {
		goto bW
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
d:
	jQ = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[112])))
	fc = m.G5
	if fb == fc {
		fk = fc
		bA = av
		goto aE
	}
	aQ = fb
	aR = av
	goto av
aF:
	if eo == 0 {
		av = w
		goto d
	}
	goto q
t:
	eo = base.B2i32(0 < b8)
	goto aF
N:
	if by == 0 {
		av = w
		goto d
	}
	if bv&2 != 0 {
		goto b4
	}
	en = by
b5:
	b8 = en
	goto t
b6:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	by = iI - iJ
	goto N
u:
	if 0 <= bx {
		eo = bx
		goto aF
	}
	A = b
	B = c
	C = d
	J = 82
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
au:
	iG = m.Env.PyObject_RichCompare(m, d, ad, int32(4))
	a = m.M
	iH = Fn9896(m, iG)
	a = m.M
	bx = iH
	goto u
bA:
	iD = m.G36
	if eb != iD {
		goto au
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bv != cy {
		goto b7
	}
	bw = int32(uint32(bv) >> 3)
b8:
	if bw == 0 {
		av = w
		goto d
	}
	if bw == 1 {
		goto b6
	}
	ek = bw << 2
	el = 8
	cA = ad + ek + el
	cB = d + ek + el
	cC = bw
b9:
	iE = *(*int32)(unsafe.Add(a, uint32(cB)))
	iF = *(*int32)(unsafe.Add(a, uint32(cA)))
	cD = iE - iF
	if uint32(cC) < 2 {
		by = cD
		goto N
	}
	em = -4
	if cD == 0 {
		cA = cA + em
		cB = cB + em
		cC = cC + -1
		goto b9
	}
	by = cD
	goto N
bB:
	if uint64(base.I64_reinterpret_f64(bn)<<1) < 18437736874454810624 {
		goto ca
	}
	if base.F64_gt(bn, float64(0)) != 0 {
		goto q
	}
	av = w
	goto d
ca:
	ec = cx & 3
	if base.F64_ge(bn, float64(0)) == 0 {
		goto cb
	}
	if 1 < uint32(ec) {
		goto q
	}
	if base.F64_lt(bn, float64(1.073741824e+09)) != 0 {
		av = w
		goto d
	}
cc:
	au = m.Env.PyObject_RichCompare(m, d, ad, int32(4))
	a = m.M
	if au != 0 {
		goto cd
	}
	A = b
	B = c
	C = d
	J = 82
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
cb:
	if ec == 0 {
		av = w
		goto d
	}
	if base.F64_gt(bn, float64(-1.073741824e+09)) != 0 {
		goto q
	}
	goto cc
cd:
	iy = m.G31
	if au == iy {
		goto aG
	}
	iz = m.G30
	if au == iz {
		goto aG
	}
	iA = m.G5
	if au != iA {
		goto ce
	}
aG:
	iB = m.G31
	b7 = base.B2i32(au == iB)
cf:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		bx = b7
		goto u
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		bx = b7
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bx = b7
	goto u
ce:
	iC = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	b7 = iC
	goto cf
b7:
	ef = 3
	cz = bv & ef
	eg = cy & ef
	if !(uint32(cz) <= uint32(eg)) {
		b8 = -1
		goto t
	}
	if !(uint32(eg) <= uint32(cz)) {
		b8 = 1
		goto t
	}
	eh = 3
	ei = int32(uint32(bv) >> (uint(eh) % 32))
	ej = (ei - int32(uint32(cy)>>(uint(eh)%32))) * (1 - cz)
	if ej != 0 {
		b8 = ej
		goto t
	}
	bw = ei
	goto b8
b4:
	en = 0 - by
	goto b5
bD:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	eu = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	u = m.Env.PyObject_VectorcallMethod(m, iN, b+144, int32(-2147483644), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto aH
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	a4 = 83
	if u == 0 {
		ac = k
		aj = 0
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iO = m.G35
	if ex != iO {
		goto ch
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iP = m.G35
	if b9 != iP {
		goto ci
	}
	lj = *(*float64)(unsafe.Add(a, uint32(k)+8))
	lk = *(*float64)(unsafe.Add(a, uint32(u)+8))
	iQ = m.Env.PyFloat_FromDouble(m, base.F64_sub(lj, lk))
	a = m.M
	ae = iQ
e:
	if ae == 0 {
		ac = k
		aj = u
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = ae
	cF = jz
cj:
	if 1073741823 < cF {
		af = cb
		goto l
	}
	eV = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eV
	if eV != 0 {
		af = cb
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	af = cb
l:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto aI
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	x = Fn9897(m, w, af, 1)
	a = m.M
	if x != 0 {
		goto ck
	}
	cj = af
	c1 = b
	c2 = c
	c3 = d
	c4 = 83
	c5 = j
	c6 = f
	c7 = w
	c8 = n
	c9 = o
	da = p
	db = 0
	goto ax
cl:
	jy = m.Env.PyNumber_Subtract(m, k, u)
	a = m.M
	ae = jy
	goto e
O:
	eQ = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	if eQ == 0 {
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if eR == 0 {
		goto v
	}
	jm = m.G41
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if jm != eS {
		ae = eS
		goto e
	}
	jn = m.G41
	eT = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < eT {
		goto v
	}
	jo = m.G41
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = eU
	if eU != 0 {
		goto v
	}
	jp = m.G41
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	jq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	js = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	ju = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 144
	jv = m.G10
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+98679, b+64)
	a = m.M
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
cm:
	ji = m.G35
	if cE != ji {
		goto O
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(eP) {
		goto cn
	}
	jj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dl = base.F64_convert_i32_s(jj * (1 - eP&3))
aJ:
	lm = *(*float64)(unsafe.Add(a, uint32(u)+8))
	jl = m.Env.PyFloat_FromDouble(m, base.F64_sub(dl, lm))
	a = m.M
	ae = jl
	goto e
aK:
	jg = m.G36
	eN = *(*int32)(unsafe.Add(a, uint32(jg)+48))
	if eN == 0 {
		goto O
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if eO == 0 {
		goto O
	}
	jh = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	ae = jh
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	cb = k
	cF = ca
	goto cj
ch:
	ja = m.G36
	if ex != ja {
		goto cl
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jb = m.G36
	if cE != jb {
		goto cm
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(eI) {
		goto co
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(eJ) {
		goto aK
	}
	jc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = jc * (1 - eJ&3)
	if eK != 0 {
		goto cp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if eL <= 1073741823 {
		goto cq
	}
	af = k
	goto l
ci:
	iR = m.G36
	if b9 != iR {
		goto cr
	}
	ey = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(ey) {
		goto cs
	}
	iS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ez = iS * (1 - ey&3)
	if ez != 0 {
		goto ct
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if eA <= 1073741823 {
		goto cu
	}
	af = k
	goto l
cr:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if iV&1 == 0 {
		goto Q
	}
	iW = m.G35
	eB = *(*int32)(unsafe.Add(a, uint32(iW)+48))
	if eB == 0 {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto Q
	}
	iX = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	ae = iX
	goto e
R:
	ll = *(*float64)(unsafe.Add(a, uint32(k)+8))
	iU = m.Env.PyFloat_FromDouble(m, base.F64_sub(ll, dk))
	a = m.M
	ae = iU
	goto e
ct:
	dk = base.F64_convert_i32_s(ez)
	goto R
cs:
	hU = m.Env.PyLong_AsDouble(m, u)
	a = m.M
	if base.F64_ne(hU, float64(-1)) != 0 {
		dk = hU
		goto R
	}
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		dk = float64(-1)
		goto R
	}
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
cu:
	ca = eA + 1
	goto P
Q:
	eD = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	if eD == 0 {
		goto w
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto w
	}
	iY = m.G41
	eF = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if iY != eF {
		ae = eF
		goto e
	}
	iZ = m.G41
	eG = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < eG {
		goto w
	}
	i0 = m.G41
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = eH
	if eH != 0 {
		goto w
	}
	i1 = m.G41
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	i2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i3
	i6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	i7 = m.G10
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, i6+98679, b+48)
	a = m.M
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
co:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if jf&1 == 0 {
		goto aK
	}
	eM = *(*int32)(unsafe.Add(a, uint32(k)))
	if eM <= 1073741823 {
		goto cv
	}
	af = k
	goto l
cp:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	je = m.Env.PyLong_FromSsize_t(m, jd*(1-eI&3)-eK)
	a = m.M
	ae = je
	goto e
cq:
	ca = eL + 1
	goto P
cv:
	ca = eM + 1
	goto P
cn:
	hV = m.Env.PyLong_AsDouble(m, k)
	a = m.M
	if base.F64_ne(hV, float64(-1)) != 0 {
		dl = hV
		goto aJ
	}
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk != 0 {
		ac = k
		aj = u
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	dl = float64(-1)
	goto aJ
ck:
	eY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	e0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e0 {
		goto aM
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e1
	if e1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	jA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jB = m.G36
	jC = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[120])))
	if jA != jB {
		goto cw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if e3&1 == 0 {
		goto cx
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		Z = x
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e4 + 1
	Z = x
aN:
	jL = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[112])))
	if Z != e6 {
		goto cy
	}
	cc = 1
S:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e9 {
		goto aO
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa
	if fa != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	if cc == 0 {
		goto bY
	}
	av = x
	goto d
cy:
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jM = m.G36
	if e7 != jM {
		goto cz
	}
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cc = jN & 1
	goto S
cA:
	A = b
	B = c
	C = d
	J = 84
	D = j
	E = f
	F = x
	G = n
	H = o
	I = p
	goto a
x:
	if bz == 0 {
		goto cA
	}
	Z = bz
	goto aN
cB:
	jJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jK = m.Env.PyLong_FromLong(m, jJ&1)
	a = m.M
	bz = jK
	goto x
cw:
	jI = m.Env.PyNumber_Remainder(m, x, e2)
	a = m.M
	bz = jI
	goto x
cx:
	e5 = int32(uint32(e3) >> 3)
	if e5 == 1 {
		goto cB
	}
	if e5 == 2 {
		ld = int64(*(*uint32)(unsafe.Add(a, uint32(x)+12)))
		jD = m.Env.PyLong_FromLongLong(m, ld&1)
		a = m.M
		bz = jD
		goto x
	}
	jE = m.G36
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+48))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	jH = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, x, e2)
	a = m.M
	bz = jH
	goto x
cz:
	jO = m.G35
	if e7 == jO {
		ln = *(*float64)(unsafe.Add(a, uint32(Z)+8))
		cc = base.F64_eq(ln, float64(0))
		goto S
	}
	jP = m.Env.PyObject_RichCompare(m, Z, e6, int32(2))
	a = m.M
	e8 = Fn9896(m, jP)
	a = m.M
	if e8 < 0 {
		goto b3
	}
	cc = e8
	goto S
b1:
	jY = m.G35
	if ff != jY {
		goto cC
	}
	lo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jZ = m.Env.PyFloat_FromDouble(m, base.F64_add(lo, float64(1)))
	a = m.M
	a6 = jZ
	goto k
b2:
	fh = cG & 2
	fi = int32(uint32(cG) >> 3)
	if fi == 1 {
		goto bM
	}
	if fi != 2 {
		goto cD
	}
	le = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	lf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hQ = le<<30 | lf
	if fh != 0 {
		goto cE
	}
	hR = hQ
cF:
	jT = m.Env.PyLong_FromLongLong(m, hR+1)
	a = m.M
	a6 = jT
	goto k
cD:
	jU = m.G36
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+48))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.T0[jW].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	a6 = jX
	goto k
cE:
	hR = 0 - hQ
	goto cF
cC:
	j0 = m.Env.PyNumber_Add(m, d, a5)
	a = m.M
	a6 = j0
	goto k
bX:
	j3 = m.G36
	if fj == j3 {
		goto bS
	}
	fk = aQ
	bA = aR
	goto aE
bT:
	fl = 3
	cI = bB & fl
	fm = cH & fl
	if !(uint32(cI) <= uint32(fm)) {
		cf = -1
		goto r
	}
	if !(uint32(fm) <= uint32(cI)) {
		cf = 1
		goto r
	}
	fn = 3
	fo = int32(uint32(bB) >> (uint(fn) % 32))
	fp = (fo - int32(uint32(cH)>>(uint(fn)%32))) * (1 - cI)
	if fp != 0 {
		cf = fp
		goto r
	}
	bC = fo
	goto bU
bV:
	if bC == 1 {
		goto bJ
	}
	fq = bC << 2
	fr = 8
	cJ = aQ + fq + fr
	cK = d + fq + fr
	cL = bC
cG:
	j4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cM = j4 - j5
	if uint32(cL) < 2 {
		bN = cM
		goto K
	}
	fs = -4
	if cM == 0 {
		cJ = cJ + fs
		cK = cK + fs
		cL = cL + -1
		goto cG
	}
	bN = cM
	goto K
bQ:
	ka = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	cd = ka
	goto bR
bN:
	fw = 0 - fv
	goto bO
bH:
	if bB&2 != 0 {
		goto cH
	}
	fG = bN
cI:
	cf = fG
	goto r
cH:
	fG = 0 - bN
	goto cI
bG:
	fI = 88
	fJ = m.Env.PyObject_Size(m, aL)
	a = m.M
	if fJ == -1 {
		A = aS
		B = aL
		C = aT
		J = fI
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		goto a
	}
	cg = m.Env.PyLong_FromSsize_t(m, fJ)
	a = m.M
	if cg == 0 {
		A = aS
		B = aL
		C = aT
		J = fI
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fK {
		e = aS
		g = aL
		i = cg
		l = aU
		s = aV
		t = aW
		r = aX
		aa = aY
		q = aZ
		goto f
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fL
	if fL != 0 {
		e = aS
		g = aL
		i = cg
		l = aU
		s = aV
		t = aW
		r = aX
		aa = aY
		q = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	e = aS
	g = aL
	i = cg
	l = aU
	s = aV
	t = aW
	r = aX
	aa = aY
	q = aZ
	goto f
bF:
	if aa == 0 {
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fQ {
		goto T
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fR
	if fR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	ki = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[121])))
	if h == fS {
		goto cJ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kj = m.G36
	if fT != kj {
		goto cK
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if kk&-6 != 10 {
		goto aP
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = base.B2i32(kl == 1)
aQ:
	if cS == 0 {
		goto aP
	}
cJ:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fV)+56))
	if cT == 0 {
		goto aR
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if ko == 0 {
		goto aR
	}
	fW = 91
	kp = m.G5
	bO = m.Env.PySlice_New(m, q, i, kp)
	a = m.M
	if bO == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = fW
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bP = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, g, bO)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fX {
		goto aS
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fY
	if fY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aS:
	if bP == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = fW
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	if r == 0 {
		z = bP
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		z = bP
		goto i
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 == 0 {
		gJ = bP
		goto aT
	}
	z = bP
i:
	gK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gK {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gK + 1
cL:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gL
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = z
	ay = m.Env.PyObject_VectorcallMethod(m, k6, e+144, int32(-2147483647), gL)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	if ay != 0 {
		goto cM
	}
	L = e
	N = g
	O = h
	P = i
	Q = 94
	R = l
	S = s
	T = t
	U = z
	V = q
	goto b
aT:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	z = gJ
	goto i
aP:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f1)+56))
	if cU == 0 {
		goto aV
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if kw == 0 {
		goto aV
	}
	ch = 93
	kx = m.G5
	bQ = m.Env.PySlice_New(m, q, h, kx)
	a = m.M
	if bQ == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ag = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, g, bQ)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f2 {
		goto aW
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f3
	if f3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aW:
	if ag == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4 + 1
cN:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = f5
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ag
	ah = m.Env.PyObject_VectorcallMethod(m, kA, e+144, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f6 {
		goto U
	}
	cV = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV
	if cV != 0 {
		f8 = cV
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7
cO:
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
U:
	if ah == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ga {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ga + 1
cP:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gb
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ah
	a8 = m.Env.PyObject_VectorcallMethod(m, kC, e+144, int32(-2147483647), gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto V
	}
	cW = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		ge = cW
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd
cQ:
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gf
	if gf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	if a8 == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[118])))
	ab = m.Env.PyNumber_Add(m, a8, kE)
	a = m.M
	if ab != 0 {
		goto cR
	}
	gA = a8
	gB = 93
	gC = 0
cS:
	cj = gA
	c1 = e
	c2 = g
	c3 = i
	c4 = gB
	c5 = l
	c6 = s
	c7 = t
	c8 = r
	c9 = h
	da = q
	db = gC
	goto ax
cK:
	km = m.G35
	if fT == km {
		lp = *(*float64)(unsafe.Add(a, uint32(h)+8))
		cS = base.F64_eq(lp, float64(-1))
		goto aQ
	}
	kn = m.Env.PyObject_RichCompare(m, h, fS, int32(2))
	a = m.M
	fU = Fn9896(m, kn)
	a = m.M
	if 0 <= fU {
		cS = fU
		goto aQ
	}
	L = e
	N = g
	O = h
	P = i
	Q = 90
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
aR:
	kr = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = kr
	ks = m.G1
	kt = m.G10
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, ks+67404, e)
	a = m.M
	L = e
	N = g
	O = h
	P = i
	Q = 91
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gD {
		goto aX
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gE
	if gE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	gF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gF {
		goto aY
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gG
	if gG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aY:
	if r == 0 {
		z = bS
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gH {
		z = bS
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gI
	if gI != 0 {
		z = bS
		goto i
	}
	gJ = bS
	goto aT
W:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gp)+56))
	if cY == 0 {
		goto aZ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if kV == 0 {
		goto aZ
	}
	cZ = 93
	kW = m.G5
	bR = m.Env.PySlice_New(m, ax, i, kW)
	a = m.M
	if bR == 0 {
		az = ax
		aA = e
		aB = g
		aC = h
		aD = i
		aE = cZ
		aF = l
		aG = s
		aH = t
		aI = r
		aJ = q
		aM = ab
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	ai = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, g, bR)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a0:
	if ai == 0 {
		az = ax
		aA = e
		aB = g
		aC = h
		aD = i
		aE = cZ
		aF = l
		aG = s
		aH = t
		aI = r
		aJ = q
		aM = ab
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gs {
		goto a1
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	gu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gu {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gu + 1
cU:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gv
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ai
	bb = m.Env.PyObject_VectorcallMethod(m, kZ, e+144, int32(-2147483647), gv)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gw {
		goto X
	}
	c0 = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		gy = c0
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gx {
		goto X
	}
	gy = gx
cV:
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	if bb != 0 {
		goto cW
	}
	az = 0
	aA = e
	aB = g
	aC = h
	aD = i
	aE = cZ
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
m:
	if ba != 0 {
		ax = ba
		goto W
	}
	az = 0
	aA = e
	aB = g
	aC = h
	aD = i
	aE = 93
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gk != 0 {
		goto cY
	}
	gn = gm
cZ:
	kU = m.Env.PyLong_FromLong(m, gn+1)
	a = m.M
	ba = kU
	goto m
aV:
	kP = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = kP
	kQ = m.G1
	kR = m.G10
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+67404, e+16)
	a = m.M
	L = e
	N = g
	O = h
	P = i
	Q = 93
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
cR:
	gg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a2:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kF = m.G36
	kG = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[115])))
	if gi != kF {
		goto c0
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cX&1 == 0 {
		goto c1
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gj {
		ax = a9
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gj + 1
	ax = a9
	goto W
c0:
	kM = m.G35
	if gi != kM {
		goto c2
	}
	lq = *(*float64)(unsafe.Add(a, uint32(h)+8))
	kN = m.Env.PyFloat_FromDouble(m, base.F64_add(lq, float64(1)))
	a = m.M
	ba = kN
	goto m
c1:
	gk = cX & 2
	gl = int32(uint32(cX) >> 3)
	if gl == 1 {
		goto cX
	}
	if gl != 2 {
		goto c3
	}
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	lh = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	hS = lg<<30 | lh
	if gk != 0 {
		goto c4
	}
	hT = hS
c5:
	kH = m.Env.PyLong_FromLongLong(m, hT+1)
	a = m.M
	ba = kH
	goto m
c3:
	kI = m.G36
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+48))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, h, a9)
	a = m.M
	ba = kL
	goto m
c4:
	hT = 0 - hS
	goto c5
c2:
	kO = m.Env.PyNumber_Add(m, h, a9)
	a = m.M
	ba = kO
	goto m
cY:
	gn = 0 - gm
	goto cZ
cW:
	bS = Fn9897(m, ab, bb, 0)
	a = m.M
	if bS != 0 {
		goto cT
	}
	gA = bb
	gB = 93
	gC = ab
	goto cS
aZ:
	k0 = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k0
	k1 = m.G1
	k2 = m.G10
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+67404, e+32)
	a = m.M
	az = ax
	aA = e
	aB = g
	aC = h
	aD = i
	aE = 93
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
cM:
	gO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gO <= ci {
		goto a3
	}
	if ci <= gO>>1 {
		goto a3
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gP {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ci + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(k7+ci<<2))) = ay
c7:
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		goto a4
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gR
	if gR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gS + 1
c8:
	gT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gT {
		Y = i
		b = e
		c = g
		y = i
		j = l
		W = s
		X = t
		n = z
		o = h
		goto F
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gU
	if gU != 0 {
		Y = i
		b = e
		c = g
		y = i
		j = l
		W = s
		X = t
		n = z
		o = h
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = i
	b = e
	c = g
	y = i
	j = l
	W = s
	X = t
	n = z
	o = h
	goto F
a3:
	k8 = m.Env.PyList_Append(m, l, ay)
	a = m.M
	if k8 != -1 {
		goto c7
	}
	ac = ay
	aj = 0
	ak = e
	al = g
	am = i
	an = 94
	ao = l
	ap = s
	aq = t
	ar = z
	as = h
	at = q
	goto c
a7:
	dh = 0
	di = B
	dj = A
	bT = C
	bU = E
	bV = F
	bW = G
	bX = H
	bY = I
	goto ab
}
