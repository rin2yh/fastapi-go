//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p51"
	"unsafe"
)

func Fn633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gU, b, cO, gV, b6, b7, cP, b8, cQ, b9, gW, gX, cR, gY, cS, gZ int32
	var cT, ca, g0, aQ, g1, g2, g3, aR, cU, cV, aS, cW, cb, cc, cX, g4 int32
	var cY, g5, cZ, z, h, c0, c1, g6, c2, g7, cd, g8, ag, c3, W, g9 int32
	var c4, c5, c6, ha, hb, hc, aT, c7, c8, c9, da, hd, he, hf, hg, hh int32
	var db, u, hi, hj, ce, cf, dc, dd, de, df, ah, X, dg, dh, di, hk int32
	var dj, dk, dl, dm, aU, hl, hm, dn, hn, do, ho, d, hp, dp, hq, dq int32
	var hr, hs, n, ht, hu, hv, hw, dr, ds, Y, dt, du, dv, cg, ch, hx int32
	var A, dw, hy, hz, j, dx, dy, dz, dA, dB, B, hA, hB, hC, hD, dC int32
	var dD, dE, hE, ci, i, hF, hG, dF, c, dG, dH, dI, dJ, aV, dK, cj int32
	var hH, hI, o, dL, dM, hJ, hK, hL, hM, dN, dO, aW, dP, dQ, dR, ck int32
	var dS, hN, hO, hP, hQ, dT, dU, dV, dW, hR, cl, hS, ai, dX, dY, hT int32
	var hU, hV, dZ, r, hW, d0, hX, d1, hY, hZ, Z, cm, h0, h1, cn, co int32
	var d2, d3, d4, d5, aj, aa, d6, d7, d8, h2, h3, h4, d9, ea, eb, ec int32
	var ed, ee, ef, eg, h5, eh, h6, ei, h7, h8, ab, ej, aX, h9, ia, cp int32
	var ek, el, em, p, en, eo, ep, ib, eq, ic, er, id, ie, v, aY, es int32
	var et, eu, ev, ig, ih, ii, ij, k, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, ik, eH, il, eI, im, in, w, eJ, eK, eL, aZ, eM, eN int32
	var eO, io, ip, eP, iq, eQ, cq, a0, ir, eR, is, eS, it, iu, a1, e int32
	var f, iv, eT, iw, eU, ix, iy, cr, a2, ak, eV, iz, iA, eW, cs, iB int32
	var eX, eY, iC, iD, iE, iF, iG, iH, iI, iJ, eZ, e0, iK, l, C, e1 int32
	var e2, e3, e4, iL, iM, iN, iO, g, e5, e6, e7, e8, e9, iP, fa, iQ int32
	var iR, iS, iT, al, ct, fb, fc, iU, fd, iV, iW, iX, iY, iZ, fe, i0 int32
	var ff, i1, am, fg, i2, fh, a3, fi, fj, a4, fk, fl, i3, i4, ac, cu int32
	var fm, fn, fo, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, q, jf, fp int32
	var jg, fq, jh, ji, x, fr, jj, fs, jk, ft, jl, jm, D, fu, fv, E int32
	var an, fw, fx, jn, jo, a5, cv, fy, fz, fA, fB, fC, ao, cw, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, jp, ad, a6, a7, ae, fO, fP int32
	var fQ, jq, jr, fR, cx, js, fS, fT, jt, ju, jv, jw, jx, jy, jz, jA int32
	var fU, fV, jB, s, fW, fX, a8, a9, ba, bb, jC, ap, aq, ar, as, at int32
	var au, av, aw, ax, bc, fY, fZ, f0, cy, f1, f2, f3, f4, f5, f6, cz int32
	var bd, af, be, bf, bg, bh, bi, bj, bk, bl, F, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, gi, gj, ay, az, aA, aB int32
	var aC, aD, aE, aF, bG, bH, bI, bJ, bK, bL, bM, bN, gk, gl, G, H int32
	var I, J, K, L, N, gm, gn, aG, aH, aI, aJ, aK, aL, aM, aN, cA int32
	var gp, gq, gr, cB, cC, cD, cE, gs, gt, gu, gv, gw, gx, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, gy, cF, cG, cH, bW, cI, cJ, cK, cL, jD, bX int32
	var bY, bZ, b0, cM, cN, b1, b2, b3, gz, O, P, Q, R, S, T, U int32
	var gA, gB, gC, gD, gE, gF, gG, gH, y, V, t, gI, gJ, b4, gK, gL int32
	var b5, gM, gN, aO, aP int32
	var jE, jF, jG, gO, gP, jH, jI, gQ, gR, jJ, jK, gS, gT int64
	var jL, jM, jN float64
	_, _, _ = g3, g9, hc
	gU = m.G0
	b = gU - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	jE = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	if l3 == 0 {
		goto I
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b6 < 0 {
		goto q
	}
	if b6 == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 67503
	g9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aN
	}
	c4 = W + 6331
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	if l2 < 1 {
		goto aP
	}
	c5 = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c5
	if l2 < 1 {
		goto aR
	}
	c6 = W + 30434
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c6
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, W+123345, b)
	a = m.M
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c7 {
		goto r
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = c8
	if c8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
r:
	c9 = m.G1
	Fn388(m, c9+67484, 2575, c9+2422)
	a = m.M
	aO = 0
	aP = b
f:
	m.G0 = aP + 96
	return aO
a:
	gI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gJ
	if gJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if b4 == 0 {
		goto s
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gK {
		goto s
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gL
	if gL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if b5 == 0 {
		aO = y
		aP = t
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gM {
		aO = y
		aP = t
		goto f
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gN
	if gN != 0 {
		aO = y
		aP = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	aO = y
	aP = t
	goto f
g:
	if U == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if T == 0 {
		goto u
	}
	gC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gC {
		goto u
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gD
	if gD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	gE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gE {
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gF
	if gF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if S == 0 {
		y = O
		V = Q
		t = R
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gG {
		y = O
		V = Q
		t = R
		goto a
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gH
	if gH != 0 {
		y = O
		V = Q
		t = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	y = O
	V = Q
	t = R
	goto a
M:
	if 1073741823 < cN {
		O = bX
		P = bY
		Q = bZ
		R = b0
		S = b1
		T = b2
		U = b3
		goto g
	}
	gz = cN + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gz
	if gz != 0 {
		O = bX
		P = bY
		Q = bZ
		R = b0
		S = b1
		T = b2
		U = b3
		goto g
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	O = bX
	P = bY
	Q = bZ
	R = b0
	S = b1
	T = b2
	U = b3
	goto g
N:
	if bW != 0 {
		goto aT
	}
	O = cF
	P = cG
	Q = cI
	R = cH
	S = cJ
	T = cK
	U = cL
	goto g
h:
	gy = m.G1
	Fn388(m, gy+67484, bS, gy+2422)
	a = m.M
	cF = 0
	cG = bO
	cH = bP
	bW = bQ
	cI = bR
	cJ = bT
	cK = bU
	cL = bV
	goto N
O:
	gx = 0
	bO = gx
	bP = b
	bQ = gs
	bR = gt
	bS = gu
	bT = gx
	bU = gv
	bV = gw
	goto h
w:
	gs = cB
	gt = cC
	gu = cD
	gv = 0
	gw = cE
	goto O
P:
	cB = gp
	cC = gq
	cD = gr
	cE = 0
	goto w
x:
	gp = 0
	gq = cA
	gr = 2579
	goto P
i:
	hp = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[2])))
	hq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dq == 0 {
		goto aU
	}
	hr = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, h, dp)
	a = m.M
	n = hr
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n != 0 {
		goto aW
	}
	gp = 0
	gq = d
	gr = 2581
	goto P
y:
	hi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hj = m.G43
	if hi == hj {
		goto aX
	}
	ah = u
	X = 0
	dg = b + 68
	dh = -2147483648
aY:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	hk = Fn399(m, ah, dg, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hk
	if X == di {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dl {
		goto Q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dm
	if dm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hl = m.G5
	if aU == 0 {
		cA = hl
		goto x
	}
	hm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < dn {
		d = aU
		goto i
	}
	hn = m.G5
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = do
	if do != 0 {
		d = aU
		goto i
	}
	ho = m.G5
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
	d = aU
	goto i
aZ:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto a0
	}
	hd = m.G11
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.G5
	hg = m.Env.PyErr_GivenExceptionMatches(m, da, he)
	a = m.M
	if hg == 0 {
		cA = hf
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	hh = m.G5
	db = Fn410(m, cd)
	a = m.M
	if db == 0 {
		cA = hh
		goto x
	}
	u = db
	goto y
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c1 + 1
a1:
	g6 = m.G5
	if z != g6 {
		d = z
		goto i
	}
	c2 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[3])))
	cd = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[4])))
	g8 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g7, cd, g8)
	a = m.M
	if ag == 0 {
		goto aZ
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c3 {
		u = ag
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3 + 1
	u = ag
	goto y
I:
	switch l2 + -1 {
	case 0:
		cb = 0
		goto R
	case 1:
		goto a2
	default:
		goto aM
	}
q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cU {
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cV
	if cV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto e
J:
	b9 = 0
	gW = m.G1
	gX = Fn524(m, l3, l1+l2<<2, b+64, b9, b+56, l2, b6, gW+67503, b9)
	a = m.M
	if gX < b9 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cR != 0 {
		ca = cR
		goto a3
	}
	gY = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < cS {
		goto a4
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cS + 1
a4:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	ca = cT
a3:
	if l2 != 0 {
		z = ca
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if g0 != 0 {
		z = ca
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 67503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 123923
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, aQ+123345, b+32)
	a = m.M
	goto q
K:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < cQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = cQ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8
	goto J
aL:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < cP {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = cP + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	goto K
R:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = cX + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
	if cb != 0 {
		z = cb
		goto j
	}
	g4 = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < cY {
		goto a8
	}
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = cY + 1
a8:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ
	z = cZ
	goto j
a2:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cW {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cW + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	cb = aS
	goto R
aN:
	c4 = W + 7301
	goto aO
aP:
	c5 = 1
	goto aQ
aR:
	c6 = W + 123923
	goto aS
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dc + 1
ba:
	dd = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dd + 1
bb:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		goto S
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = df
	if df != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	ah = ce
	X = cf
	dg = b + 64
	dh = 1
	goto aY
aU:
	hs = m.Env.PyObject_GetAttr(m, h, dp)
	a = m.M
	n = hs
	goto aV
aW:
	ht = m.G31
	if n == ht {
		goto T
	}
	hu = m.G30
	if n == hu {
		goto T
	}
	hv = m.G5
	if n != hv {
		goto bc
	}
T:
	hw = m.G31
	dt = base.B2i32(n == hw)
bd:
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto U
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dv
	if dv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if dt == cg {
		ci = ch
		i = cg
		goto V
	}
	if 1073741823 < ch {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ch + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	hx = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[5])))
	if A == 0 {
		dB = h
		goto bf
	}
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dw + 1
bg:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[6])))
	j = m.Env.PyObject_VectorcallMethod(m, hz, b+64, int32(-2147483647), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		goto W
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto X
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	if j != 0 {
		goto bh
	}
	dB = 0
bf:
	B = 0
	bo = dB
	bp = B
	bq = B
	br = B
	bs = B
	bt = 2582
	bu = B
	bv = B
	bw = B
Y:
	if bo == 0 {
		ay = bp
		az = bq
		aA = br
		aB = bs
		aC = bt
		aD = bu
		aE = bv
		aF = bw
		goto A
	}
	bx = bo
	by = bp
	bz = bq
	bA = br
	bB = bs
	bC = bt
	bD = bu
	bE = bv
	bF = bw
bi:
	gi = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gi {
		ay = by
		az = bz
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		goto A
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gj
	if gj != 0 {
		ay = by
		az = bz
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		goto A
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	ay = by
	az = bz
	aA = bA
	aB = bB
	aC = bC
	aD = bD
	aE = bE
	aF = bF
A:
	if aD == 0 {
		G = ay
		H = az
		I = aA
		J = aB
		K = aC
		L = aE
		N = aF
		goto B
	}
	bG = ay
	bH = az
	bI = aA
	bJ = aB
	bK = aC
	bL = aD
	bM = aE
	bN = aF
bj:
	gk = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gk {
		G = bG
		H = bH
		I = bI
		J = bJ
		K = bK
		L = bM
		N = bN
		goto B
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gl
	if gl != 0 {
		G = bG
		H = bH
		I = bI
		J = bJ
		K = bK
		L = bM
		N = bN
		goto B
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	G = bG
	H = bH
	I = bI
	J = bJ
	K = bK
	L = bM
	N = bN
B:
	if N == 0 {
		aG = d
		aH = b
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gm {
		aG = d
		aH = b
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		goto k
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gn
	if gn != 0 {
		aG = d
		aH = b
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aG = d
	aH = b
	aI = G
	aJ = H
	aK = I
	aL = J
	aM = K
	aN = L
k:
	bO = aK
	bP = aH
	bQ = aI
	bR = aG
	bS = aM
	bT = aL
	bU = aN
	bV = aJ
	goto h
l:
	gs = i
	gt = d
	gu = bm
	gv = bn
	gw = c
	goto O
Z:
	cF = ge
	cG = gf
	cH = b
	bW = i
	cI = d
	cJ = gg
	cK = gh
	cL = c
	goto N
aa:
	gd = 0
	ge = gb
	gf = gc
	gg = gd
	gh = gd
	goto Z
ab:
	gb = c
	gc = ck
	goto aa
C:
	bm = 2591
	bn = 0
	goto l
m:
	f7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f7 {
		goto ac
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f8
	if f8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ac:
	if F == 0 {
		goto D
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f9 {
		goto D
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ga
	if ga != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	bo = bd
	bp = be
	bq = bf
	br = bg
	bs = bi
	bt = bj
	bu = bk
	bv = bl
	bw = bh
	goto Y
ad:
	cz = 0
	bd = f1
	af = f2
	be = i
	bf = c
	bg = cz
	bh = cz
	bi = f3
	bj = f4
	bk = cz
	bl = f5
	F = f6
	goto m
ae:
	cy = 0
	f1 = cy
	f2 = fY
	f3 = cy
	f4 = fZ
	f5 = f0
	f6 = cy
	goto ad
n:
	bc = 0
	if aq == bc {
		bo = ap
		bp = ar
		bq = as
		br = at
		bs = au
		bt = av
		bu = aw
		bv = ax
		bw = bc
		goto Y
	}
	bd = ap
	af = aq
	be = ar
	bf = as
	bg = at
	bh = bc
	bi = au
	bj = av
	bk = aw
	bl = ax
	F = bc
	goto m
bc:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bd
	}
	Y = 0
	ap = Y
	aq = n
	ar = Y
	as = Y
	at = dr
	au = Y
	av = 2581
	aw = Y
	ax = Y
	goto n
bk:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dK + 1
bl:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, hI, b+64, int32(-2147483647), cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto af
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if o != 0 {
		goto bm
	}
	bm = 2587
	bn = cj
	goto l
bn:
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if dI <= 1073741823 {
		goto bo
	}
	y = j
	V = d
	t = b
	goto a
V:
	if 1073741823 < ci {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ci + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	dF = 0
	c = m.Env.PyObject_VectorcallMethod(m, hG, b+64, int32(-2147483646), dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if c != 0 {
		goto bk
	}
	cB = i
	cC = d
	cD = 2586
	cE = dF
	goto w
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hA = m.G31
	if j == hA {
		goto ah
	}
	hB = m.G30
	if j == hB {
		goto ah
	}
	hC = m.G5
	if j != hC {
		goto bq
	}
ah:
	hD = m.G31
	dE = base.B2i32(j == hD)
br:
	if dE != 0 {
		goto bn
	}
	hE = *(*int32)(unsafe.Add(a, uint32(h)))
	ci = hE
	i = j
	goto V
bq:
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dC <= dD {
		dE = dD
		goto br
	}
	cB = j
	cC = d
	cD = 2583
	cE = dC
	goto w
bo:
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	aV = 0
	bX = j
	bY = aV
	bZ = d
	b0 = b
	cM = j
	cN = dJ
	b1 = aV
	b2 = aV
	b3 = aV
	goto M
bm:
	hJ = m.G31
	if o == hJ {
		goto ai
	}
	hK = m.G30
	if o == hK {
		goto ai
	}
	hL = m.G5
	if o != hL {
		goto bs
	}
ai:
	hM = m.G31
	dP = base.B2i32(o == hM)
bt:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto aj
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ck
	if dP == ck {
		goto bu
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dS + 1
	goto ab
bs:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dN <= dO {
		dP = dO
		goto bt
	}
	aW = 0
	ap = aW
	aq = o
	ar = i
	as = c
	at = dN
	au = aW
	av = 2587
	aw = aW
	ax = aW
	goto n
bu:
	hN = m.G31
	if c == hN {
		goto ak
	}
	hO = m.G30
	if c == hO {
		goto ak
	}
	hP = m.G5
	if c != hP {
		goto bv
	}
ak:
	hQ = m.G31
	dV = base.B2i32(c == hQ)
bw:
	if dV != 0 {
		goto bx
	}
	dW = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[3])))
	cl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[9])))
	hS = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hR, cl, hS)
	a = m.M
	if ai == 0 {
		goto by
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dX {
		r = ai
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dX + 1
	r = ai
al:
	hW = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[10])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d1 == 0 {
		goto bz
	}
	hY = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, c, d0)
	a = m.M
	Z = hY
bA:
	if Z != 0 {
		goto bB
	}
	cm = 0
	ex = r
	ey = cm
	ez = 2591
	eA = cm
	eB = cm
bC:
	eC = 0
	bx = ex
	by = i
	bz = c
	bA = eC
	bB = ey
	bC = ez
	bD = eA
	bE = eB
	bF = eC
	goto bi
bv:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dT <= dU {
		dV = dU
		goto bw
	}
	bm = 2590
	bn = dT
	goto l
bD:
	eD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eD {
		goto am
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eE
	if eE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	eF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eF {
		goto an
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eG
	if eG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	ik = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[11])))
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if eI == 0 {
		goto bE
	}
	im = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	w = im
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	if w != 0 {
		goto bG
	}
	eN = 2593
	eO = 0
bH:
	bO = 0
	bP = b
	bQ = i
	bR = d
	bS = eN
	bT = eO
	bU = k
	bV = c
	goto h
bx:
	h5 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[12])))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if ei == 0 {
		goto bI
	}
	h7 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	ab = h7
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if ab != 0 {
		goto bK
	}
	bm = 2592
	bn = 0
	goto l
by:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bL
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dY, hU)
	a = m.M
	if hV == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dZ = Fn410(m, cl)
	a = m.M
	if dZ == 0 {
		goto C
	}
	r = dZ
	goto al
bz:
	hZ = m.Env.PyObject_GetAttr(m, c, d0)
	a = m.M
	Z = hZ
	goto bA
bB:
	h0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h1 = m.G43
	if h0 == h1 {
		goto bM
	}
	aj = r
	aa = 0
	d6 = b + 64 | 4
	d7 = -2147483645
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	d8 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h3
	h4 = Fn399(m, aj, d6, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h4
	if aa == 0 {
		goto E
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	eb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eb {
		goto ao
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ec
	if ec != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	ed = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ed {
		goto ap
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ee
	if ee != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ef == 0 {
		goto C
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eg
	gb = ef
	gc = eg
	goto aa
bM:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < d2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = d2 + 1
bO:
	d3 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < d3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = d3 + 1
bP:
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	aj = cn
	aa = co
	d6 = b + 64
	d7 = 4
	goto bN
bI:
	h8 = m.Env.PyObject_GetAttr(m, d, eh)
	a = m.M
	ab = h8
	goto bJ
bK:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ej + 1
bQ:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cp = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), aX)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto ar
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	em = 2592
	if cp == 0 {
		fY = ab
		fZ = em
		f0 = aX
		goto ae
	}
	p = m.Env.PyList_New(m, int32(2))
	a = m.M
	if p == 0 {
		en = 0
		f1 = cp
		f2 = ab
		f3 = en
		f4 = em
		f5 = aX
		f6 = en
		goto ad
	}
	eo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(eo))) = ab
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ep
	ib = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[16])))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if er == ep {
		goto bR
	}
	id = m.T0[er].(func(*base.Module, int32, int32) int32)(m, d, eq)
	a = m.M
	v = id
bS:
	if v != 0 {
		goto bT
	}
	aY = 0
	bG = i
	bH = c
	bI = aY
	bJ = aY
	bK = 2592
	bL = p
	bM = aY
	bN = aY
	goto bj
bR:
	ie = m.Env.PyObject_GetAttr(m, d, eq)
	a = m.M
	v = ie
	goto bS
bT:
	es = *(*int32)(unsafe.Add(a, uint32(p)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+52))
	eu = *(*int32)(unsafe.Add(a, uint32(es)+56))
	if eu == 0 {
		goto as
	}
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ev == 0 {
		goto as
	}
	ig = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, p, v)
	a = m.M
	k = ig
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	if k != 0 {
		goto bD
	}
	ew = 0
	ex = v
	ey = ew
	ez = 2592
	eA = p
	eB = ew
	goto bC
as:
	if et == 0 {
		goto bU
	}
	ih = *(*int32)(unsafe.Add(a, uint32(et)+12))
	if ih != 0 {
		ii = Fn534(m, p, v)
		a = m.M
		k = ii
		goto at
	}
bU:
	ij = Fn535(m, p, v)
	a = m.M
	k = ij
	goto at
bE:
	in = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	w = in
	goto bF
bV:
	io = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ip = m.G36
	if io == ip {
		a0 = aZ
		goto au
	}
	eP = 0
	iq = Fn707(m, b+88)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eP <= iq {
		a0 = eQ
		goto au
	}
	cq = 0
	ap = cq
	aq = eQ
	ar = i
	as = c
	at = eP
	au = cq
	av = 2593
	aw = cq
	ax = k
	goto n
bG:
	eJ = m.Env.PyObject_Size(m, w)
	a = m.M
	if eJ == -1 {
		fY = w
		fZ = 2593
		f0 = k
		goto ae
	}
	eK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eK {
		goto av
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
av:
	aZ = m.Env.PyLong_FromSsize_t(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	eM = 0
	if aZ != 0 {
		goto bV
	}
	eN = 2593
	eO = eM
	goto bH
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	ir = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[17])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eS == 0 {
		goto bW
	}
	it = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, c, eR)
	a = m.M
	a1 = it
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	if a1 != 0 {
		goto bY
	}
	bO = a0
	bP = b
	bQ = i
	bR = d
	bS = 2594
	bT = eM
	bU = k
	bV = c
	goto h
bW:
	iu = m.Env.PyObject_GetAttr(m, c, eR)
	a = m.M
	a1 = iu
	goto bX
bY:
	e = a0
	f = a1
F:
	iv = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[11])))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if eU == 0 {
		goto bZ
	}
	ix = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	cr = ix
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	a2 = 0
	ak = 2595
	if cr == a2 {
		a6 = ak
		a7 = a2
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iz = m.G36
	iA = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[18])))
	if eV != iz {
		goto b1
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cs&1 == 0 {
		goto b2
	}
	iB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = iB
b:
	if l == 0 {
		a6 = ak
		a7 = a2
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+52))
	e3 = *(*int32)(unsafe.Add(a, uint32(e1)+56))
	if e3 == 0 {
		goto aw
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	if e4 == 0 {
		goto aw
	}
	iL = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, C, l)
	a = m.M
	g = iL
ax:
	if g == 0 {
		a8 = l
		a9 = f
		ba = ak
		bb = a2
		goto G
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto ay
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e6
	if e6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e7 {
		goto az
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e8
	if e8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	e9 = 1
	iP = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[13])))
	if g == fa {
		a3 = e9
		goto H
	}
	iQ = m.G5
	if g == iQ {
		goto aA
	}
	iR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iS = m.G17
	if iR != iS {
		goto b3
	}
	iT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iT != 1 {
		goto aA
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ct = al & 32
	fb = int32(uint32(al)>>2) & 7
	if fb == 1 {
		goto b4
	}
	if fb != 2 {
		goto b5
	}
	if ct == 0 {
		goto b6
	}
	if al&64 != 0 {
		goto b7
	}
	fc = 28
b8:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(g+fc))))
	am = iU
p:
	if am == 48 {
		a3 = e9
		goto H
	}
aA:
	a3 = 0
H:
	fi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fi {
		goto aB
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fj
	if fj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	if a3 == 0 {
		goto aC
	}
	a4 = 0
	fk = Fn573(m, f, k)
	a = m.M
	if fk < a4 {
		a6 = ak
		a7 = a4
		goto o
	}
	if fk == 0 {
		goto aC
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i3 = m.G36
	i4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[18])))
	if fl != i3 {
		goto b9
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cu&1 == 0 {
		goto ca
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fm {
		ae = ac
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fm + 1
	ae = ac
aD:
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		goto aE
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aE:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jq = m.G36
	jr = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[18])))
	if fQ != jq {
		goto cb
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cx&1 == 0 {
		goto cc
	}
	js = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = js
c:
	if s != 0 {
		goto cd
	}
	a8 = 0
	a9 = ae
	ba = 2597
	bb = a4
G:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ap = a8
	aq = jC
	ar = i
	as = c
	at = e
	au = a9
	av = ba
	aw = bb
	ax = k
	goto n
bZ:
	iy = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	cr = iy
	goto b0
o:
	a8 = 0
	a9 = f
	ba = a6
	bb = a7
	goto G
ce:
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eX != 0 {
		goto cf
	}
	e0 = eZ
cg:
	iK = m.Env.PyLong_FromLong(m, e0+-1)
	a = m.M
	l = iK
	goto b
b1:
	iH = m.G35
	if eV != iH {
		goto ch
	}
	jL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	iI = m.Env.PyFloat_FromDouble(m, base.F64_add(jL, float64(-1)))
	a = m.M
	l = iI
	goto b
b2:
	eX = cs & 2
	eY = int32(uint32(cs) >> 3)
	if eY == 1 {
		goto ce
	}
	if eY != 2 {
		goto ci
	}
	jF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	jG = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	gO = jF<<30 | jG
	if eX != 0 {
		goto cj
	}
	gP = gO
ck:
	iC = m.Env.PyLong_FromLongLong(m, gP+-1)
	a = m.M
	l = iC
	goto b
ci:
	iD = m.G36
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+48))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	iG = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, e, eW)
	a = m.M
	l = iG
	goto b
cj:
	gP = 0 - gO
	goto ck
ch:
	iJ = m.Env.PyNumber_Subtract(m, e, eW)
	a = m.M
	l = iJ
	goto b
cf:
	e0 = 0 - eZ
	goto cg
aw:
	if e2 == 0 {
		goto cl
	}
	iM = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	if iM != 0 {
		iN = Fn534(m, C, l)
		a = m.M
		g = iN
		goto ax
	}
cl:
	iO = Fn535(m, C, l)
	a = m.M
	g = iO
	goto ax
b3:
	fg = 0
	i2 = m.Env.PyObject_RichCompare(m, g, fa, int32(2))
	a = m.M
	fh = Fn423(m, i2)
	a = m.M
	if fg <= fh {
		a3 = fh
		goto H
	}
	a8 = fg
	a9 = f
	ba = ak
	bb = g
	goto G
b5:
	if ct == 0 {
		goto cm
	}
	if al&64 != 0 {
		goto cn
	}
	fe = 28
co:
	ff = g + fe
cp:
	i1 = *(*int32)(unsafe.Add(a, uint32(ff)))
	am = i1
	goto p
b6:
	iY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(iY))))
	am = iZ
	goto p
b4:
	if ct == 0 {
		goto cq
	}
	if al&64 != 0 {
		goto cr
	}
	fd = 28
cs:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(g+fd))))
	am = iV
	goto p
b7:
	fc = 20
	goto b8
cq:
	iW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	am = iX
	goto p
cr:
	fd = 20
	goto cs
cm:
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ff = i0
	goto cp
cn:
	fe = 20
	goto co
d:
	if ad != 0 {
		ae = ad
		goto aD
	}
	a6 = 2596
	a7 = a4
	goto o
aF:
	aG = d
	aH = b
	aI = i
	aJ = c
	aK = e
	aL = f
	aM = 2598
	aN = k
	goto k
ct:
	fM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fn != 0 {
		goto cu
	}
	fN = fM
cv:
	jp = m.Env.PyLong_FromLong(m, fN+1)
	a = m.M
	ad = jp
	goto d
aC:
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[9])))
	q = Fn382(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	if q == 0 {
		goto aF
	}
	jf = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[10])))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if fq == 0 {
		goto cw
	}
	jh = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, c, fp)
	a = m.M
	x = jh
cx:
	fr = 2598
	if x != 0 {
		goto cy
	}
	fu = 0
cz:
	fv = 0
	bd = 0
	af = q
	be = i
	bf = c
	bg = e
	bh = fv
	bi = f
	bj = fr
	bk = fv
	bl = k
	F = fu
	goto m
b9:
	ja = m.G35
	if fl != ja {
		goto cA
	}
	jM = *(*float64)(unsafe.Add(a, uint32(f)+8))
	jb = m.Env.PyFloat_FromDouble(m, base.F64_add(jM, float64(1)))
	a = m.M
	ad = jb
	goto d
ca:
	fn = cu & 2
	fo = int32(uint32(cu) >> 3)
	if fo == 1 {
		goto ct
	}
	if fo != 2 {
		goto cB
	}
	jH = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	gQ = jH<<30 | jI
	if fn != 0 {
		goto cC
	}
	gR = gQ
cD:
	i5 = m.Env.PyLong_FromLongLong(m, gR+1)
	a = m.M
	ad = i5
	goto d
cB:
	i6 = m.G36
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+48))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	ad = i9
	goto d
cC:
	gR = 0 - gQ
	goto cD
cA:
	jc = m.Env.PyNumber_InPlaceAdd(m, f, ac)
	a = m.M
	ad = jc
	goto d
cw:
	ji = m.Env.PyObject_GetAttr(m, c, fp)
	a = m.M
	x = ji
	goto cx
cE:
	E = 0
	an = Fn627(m, D, E, E, E, b+92, E, E, E)
	a = m.M
	if an != 0 {
		goto cF
	}
	bd = E
	af = q
	be = i
	bf = c
	bg = e
	bh = D
	bi = f
	bj = fr
	bk = 0
	bl = k
	F = x
	goto m
cy:
	jj = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[11])))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if ft == 0 {
		goto cG
	}
	jl = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, c, fs)
	a = m.M
	D = jl
cH:
	if D != 0 {
		goto cE
	}
	fu = x
	goto cz
cG:
	jm = m.Env.PyObject_GetAttr(m, c, fs)
	a = m.M
	D = jm
	goto cH
cF:
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto aG
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fx
	if fx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	jn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jo = m.G43
	if jn == jo {
		goto cI
	}
	fC = -2147483645
	ao = q
	cw = 0
	fD = b + 64 | 4
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	fE = Fn399(m, ao, fD, fC)
	a = m.M
	Fn368(m, cw)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto aH
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	fH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fH {
		goto aI
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fI
	if fI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	fJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aJ:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fL
	if fE == fL {
		goto aF
	}
	ge = fE
	gf = e
	gg = f
	gh = k
	goto Z
cI:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fy {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fy + 1
cK:
	fz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fz {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fz + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	fA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fA {
		goto aK
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fB
	if fB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aK:
	fC = 4
	ao = a5
	cw = cv
	fD = b + 64
	goto cJ
cu:
	fN = 0 - fM
	goto cv
cM:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fS != 0 {
		goto cN
	}
	fV = fU
cO:
	jB = m.Env.PyLong_FromLong(m, fV+-1)
	a = m.M
	s = jB
	goto c
cb:
	jy = m.G35
	if fQ != jy {
		goto cP
	}
	jN = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jz = m.Env.PyFloat_FromDouble(m, base.F64_add(jN, float64(-1)))
	a = m.M
	s = jz
	goto c
cc:
	fS = cx & 2
	fT = int32(uint32(cx) >> 3)
	if fT == 1 {
		goto cM
	}
	if fT != 2 {
		goto cQ
	}
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	jK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	gS = jJ<<30 | jK
	if fS != 0 {
		goto cR
	}
	gT = gS
cS:
	jt = m.Env.PyLong_FromLongLong(m, gT+-1)
	a = m.M
	s = jt
	goto c
cQ:
	ju = m.G36
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+48))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	jx = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, e, fR)
	a = m.M
	s = jx
	goto c
cR:
	gT = 0 - gS
	goto cS
cP:
	jA = m.Env.PyNumber_InPlaceSubtract(m, e, fR)
	a = m.M
	s = jA
	goto c
cN:
	fV = 0 - fU
	goto cO
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	fW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fW {
		e = s
		f = ae
		goto F
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fX
	if fX != 0 {
		e = s
		f = ae
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = s
	f = ae
	goto F
aT:
	jD = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = cF
	bY = cG
	bZ = cI
	b0 = cH
	cM = bW
	cN = jD
	b1 = cJ
	b2 = cK
	b3 = cL
	goto M
}
func Fn3335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, dN, b, k, dO, dP, aV, dQ, dR, dS, aW, dT, au, dU, O, aX int32
	var aY, dV, dW, dX, av, aZ, a0, a1, a2, v, dY, dZ, aa, aw, a3, a4 int32
	var a5, a6, a7, P, a8, E, a9, r, ba, bb, bc, bd, be, F, d0, bf int32
	var bg, y, d1, bh, bi, bj, i, d2, bk, bl, z, bm, bn, bo, ab, d3 int32
	var bp, A, d4, ac, ax, bq, br, bs, bt, Q, G, bu, bv, bw, q, bx int32
	var by, bz, bA, bB, bC, bD, d5, ay, B, d6, bE, az, bF, aA, bG, d7 int32
	var s, t, u, bH, bI, d8, d9, R, bJ, bK, bL, bM, C, bN, bO, ea int32
	var eb, c, bP, bQ, bR, S, ec, aB, ed, ee, ef, eg, eh, ei, bS, bT int32
	var ej, bU, bV, bW, bX, ek, el, em, en, bY, eo, ep, ad, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, bZ, b0, eF, eG int32
	var j, eH, aC, eI, eJ, eK, eL, eM, aD, b1, b2, eN, eO, eP, eQ, eR int32
	var eS, aE, b3, b4, d, eT, b5, eU, eV, eW, eX, eY, eZ, b6, b7, e0 int32
	var b8, b9, T, ca, cb, e1, cc, e2, cd, ce, e3, e4, ae, cf, cg, ch int32
	var H, e, aF, ci, cj, aG, ck, cl, U, V, W, w, cm, cn, co, cp int32
	var cq, cr, af, cs, ct, ag, cu, cv, g, D, x, h, l, ah, cw, cx int32
	var cy, e5, e6, e7, I, e8, cz, e9, fa, fb, cA, fc, fd, fe, ff, p int32
	var cB, cC, cD, cE, fg, fh, fi, fj, fk, aH, cF, cG, fl, fm, fn, fo int32
	var aI, cH, ai, cI, cJ, cK, cL, aj, cM, cN, ak, cO, cP, cQ, al, cR int32
	var cS, cT, am, cU, cV, cW, an, cX, cY, cZ, c0, c1, c2, c3, fp, c4 int32
	var fq, c5, fr, fs, ft, c6, fu, fv, fw, fx, J, c7, c8, c9, da, db int32
	var f, ao, dc, dd, ap, de, df, aq, dg, dh, fy, di, dj, fz, n, fA int32
	var o, fB, fC, fD, fE, dk, fF, dl, aJ, dm, aK, aL, dn, do, aM, dp int32
	var fG, X, dq, aN, aO, dr, fH, ds, aP, K, fI, fJ, fK, ar, aQ, dt int32
	var aR, du, fL, dv, aS, dw, fM, dx, Y, aT, fN, aU, as, dy, dz, at int32
	var dA, dB, dC, fO, fP, L, Z, dD, dE, fQ, fR, dF, dG, dH, dI, dJ int32
	var dK, fS, fT, dL int32
	var dM int64
	_, _ = eC, eM
	N = 0
	dN = m.G0
	b = dN - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dO {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
		dL = N
	}
as:
	m.G0 = b + 80
	return dL
I:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dL = fT
	goto as
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3255(m, l0)
	a = m.M
	goto I
c:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < dK {
		goto j
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = dK + 1
	goto j
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ao == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fy == 0 {
		goto j
	}
	di = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(di)+88))
	if dj != 0 {
		goto at
	}
	n = 0
au:
	fA = m.G22
	o = *(*int32)(unsafe.Add(a, uint32(fA)))
	if n == o {
		goto av
	}
	fB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+84))
	if -1 < fC {
		goto o
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if fD&64 == 0 {
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < dk {
		goto J
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if fF&64 == 0 {
		goto J
	}
	dl = 1
	if n == o {
		X = dl
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if aJ == 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if 1 <= dm {
		goto ax
	}
	dq = 0
ay:
	aU = dq
K:
	if aU == 0 {
		goto e
	}
av:
	Fn3339(m, di, b+44, b+76, b+72)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if as == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
q:
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dC + 50681
	fO = m.G6
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	L = m.Env.PyObject_CallFunction(m, fP, dC+30434, b)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		goto az
	}
	if Z == 0 {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dE
	if dE == 0 {
		dH = Z
		goto L
	}
e:
	dI = m.G1
	Fn3247(m, dI+3371, f, dI+1990)
	a = m.M
	goto j
M:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto c
aA:
	fp = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[19])))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fq)+64))
	if c5 != 0 {
		goto aB
	}
	fr = m.Env.PyObject_Call(m, w, c4, int32(0))
	a = m.M
	J = fr
N:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		goto O
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	if J != 0 {
		goto aC
	}
	f = 16
	goto b
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	cy = m.G1
	Fn3247(m, cy+3348, D, cy+1990)
	a = m.M
	Fn3339(m, l1, b+56, b+64, b+60)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	I = m.Env.PyTuple_FromArray(m, b+44, int32(3))
	a = m.M
	if I == 0 {
		goto s
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(e8)+64))
	if cz != 0 {
		goto aD
	}
	e9 = m.Env.PyObject_Call(m, l, I, int32(0))
	a = m.M
	p = e9
P:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if p == 0 {
		goto s
	}
	fg = m.G31
	if p == fg {
		goto S
	}
	fh = m.G30
	if p == fh {
		goto S
	}
	fi = m.G5
	if p != fi {
		goto aE
	}
S:
	fj = m.G31
	aH = base.B2i32(p == fj)
aF:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto T
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if aH < 0 {
		goto s
	}
	if aH != 0 {
		goto aG
	}
	fl = m.Env.PyThreadState_Get(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3272(m, fl, fm, fn, fo)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
s:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = x
	if ai == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aj = 16
	if g == 0 {
		f = aj
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		f = aj
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		f = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = aj
	goto b
aH:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		g = s
		D = S
		x = t
		h = u
		l = i
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		g = s
		D = S
		x = t
		h = u
		l = i
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv
	if cv != 0 {
		g = s
		D = S
		x = t
		h = u
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = s
	D = S
	x = t
	h = u
	l = i
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto I
U:
	if W == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	if U == 0 {
		goto y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	if w != 0 {
		goto aA
	}
	goto c
V:
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dZ = m.G43
	if dY == dZ {
		goto aJ
	}
	a7 = -2147483648
	P = v
	a8 = b + 48
	E = 0
aK:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	r = Fn3271(m, P, a8, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	if E == a9 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto W
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	F = 16
	if r == be {
		f = F
		goto b
	}
	d0 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[20])))
	y = m.Env.X_PyType_Lookup(m, bf, bg)
	a = m.M
	if y == 0 {
		goto aL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(d1)+136))
	if bh != 0 {
		goto aM
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		i = y
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bi + 1
	i = y
X:
	d2 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[21])))
	z = m.Env.X_PyType_Lookup(m, bk, bl)
	a = m.M
	if z == 0 {
		goto aN
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+136))
	if bn != 0 {
		goto aO
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	bp = bm
	A = z
aQ:
	d4 = m.G43
	if bp == d4 {
		goto aR
	}
	Q = A
	G = 0
	bu = b + 48
	bv = -2147483648
aS:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	q = Fn3271(m, Q, bu, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	if G == bw {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto Y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	if q == bB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto Z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ay = d5
aT:
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	if B == 0 {
		goto aU
	}
	d6 = m.G5
	if B != d6 {
		goto aV
	}
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bE != 0 {
		ay = bE
		goto aT
	}
	az = 0
	s = az
	t = az
	u = az
aW:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
aX:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	R = m.Env.PyObject_VectorcallMethod(m, d9, b+44, int32(-2147483647), bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto aa
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	if R != 0 {
		goto aY
	}
	g = s
	D = 17
	x = t
	h = u
	l = i
	goto d
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dM
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dM
	if l2 != 0 {
		U = a1
		V = a2
		W = aZ
		w = a0
		goto U
	}
	g = a1
	D = 18
	x = a2
	h = aZ
	l = a0
	goto d
aq:
	dP = m.G5
	if l2 == dP {
		goto aZ
	}
	aV = 7
	if l2 == 0 {
		f = aV
		goto b
	}
	dQ = m.G1
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+78268)
	a = m.M
	f = aV
	goto b
aZ:
	aW = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[23])))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[24])))
	dU = *(*int32)(unsafe.Add(a, uint32(au)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dT, au, dU)
	a = m.M
	if O == 0 {
		goto a0
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	v = O
	goto V
a0:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ab
	}
	dV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, aY, dW)
	a = m.M
	if dX != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = 16
	goto b
ab:
	av = Fn3286(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	if av != 0 {
		v = av
		goto V
	}
	f = 16
	goto b
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aJ:
	aa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
a3:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto ac
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	a7 = 1
	P = aa
	a8 = b + 44
	E = aw
	goto aK
a:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if e == 1 {
		goto aI
	}
	if e != 0 {
		goto aH
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ck = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ck {
		goto ae
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cl
	if cl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	U = s
	V = t
	W = u
	w = i
	goto U
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	e = 1
	goto a
C:
	eT = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[25])))
	if b5 != eU {
		goto a5
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if eV == 0 {
		goto a6
	}
	eW = m.G1
	eX = m.G6
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.Env.PyErr_SetString(m, eY, eW+3639)
	a = m.M
	T = -1
af:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		e = T
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb == 0 {
		ch = T
		goto ag
	}
	e = T
	goto a
k:
	if j != 0 {
		goto a7
	}
	Fn3338(m, c)
	a = m.M
	e = -1
	goto a
aL:
	eF = m.G4
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetObject(m, eG, bg)
	a = m.M
	f = F
	goto b
aM:
	bj = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, y, r, bf)
	a = m.M
	if bj == 0 {
		f = F
		goto b
	}
	i = bj
	goto X
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		f = F
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		f = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = F
	goto b
aN:
	eD = m.G4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetObject(m, eE, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto B
aO:
	ab = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, z, r, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab == 0 {
		goto B
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bp = d3
	A = ab
	goto aQ
aR:
	ac = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
a8:
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto ah
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	Q = ac
	G = ax
	bu = b + 44
	bv = 1
	goto aS
aV:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bF + 1
ba:
	aA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bG + 1
bb:
	d7 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	s = d7
	t = B
	u = aA
	goto aW
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto ai
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bN + 1
bc:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	c = m.Env.PyObject_VectorcallMethod(m, eb, b+44, int32(-2147483647), bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto aj
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	S = 18
	if c == bR {
		g = s
		D = S
		x = t
		h = u
		l = i
		goto d
	}
	ec = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[25])))
	if aB != ed {
		goto bd
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ee == 0 {
		goto be
	}
	ef = m.G1
	eg = m.G6
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+3639)
	a = m.M
	e = -1
	goto a
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	if bW == 0 {
		goto ak
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX == 0 {
		goto ak
	}
	ek = m.T0[bX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = ek
	goto k
be:
	ei = m.G5
	bS = Fn3260(m, c, ei, b+68)
	a = m.M
	if bS != 1 {
		e = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
bf:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ej)+40))
	if bU == 0 {
		H = c
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if bV == 0 {
		H = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bV
	H = c
	goto f
ak:
	el = m.G64
	if aB != el {
		goto al
	}
	em = m.Env.PyGen_GetCode(m, c)
	a = m.M
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+25)))
	if en&1 == 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bY {
		d = c
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
	d = c
	goto C
al:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[27])))
	ad = m.Env.PyObject_VectorcallMethod(m, ep, b+44, int32(-2147483647), int32(0))
	a = m.M
	if ad != 0 {
		j = ad
		goto k
	}
	eq = m.G4
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_ExceptionMatches(m, er)
	a = m.M
	if es == 0 {
		j = ad
		goto k
	}
	et = m.G1
	eu = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[27])))
	ew = m.Env.PyObject_HasAttr(m, c, ev)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, eu)
	a = m.M
	if ew != 0 {
		j = ad
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = m.G1
	eA = m.G10
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+50827, b+32)
	a = m.M
	e = -1
	goto a
a7:
	eH = m.Env.PyIter_Check(m, j)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eH != 0 {
		goto bg
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eI
	eJ = m.G1
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, eJ+123655, b+16)
	a = m.M
	aD = -1
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		e = aD
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		e = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = aD
	goto a
bg:
	eN = m.G65
	eO = m.G1
	if aC == eN {
		goto bh
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[25])))
	if aC != eP {
		d = j
		goto C
	}
bh:
	eQ = m.G1
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetString(m, eS, eQ+78395)
	a = m.M
	aE = -1
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		e = aE
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		e = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = aE
	goto a
ag:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = ch
	goto a
a5:
	e1 = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	cc = m.T0[e1].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	if cc == 0 {
		goto bi
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e2)+40))
	if cd == 0 {
		H = d
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if ce == 0 {
		H = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ce
	H = d
	goto f
a6:
	eZ = m.G5
	b6 = Fn3260(m, d, eZ, b+68)
	a = m.M
	if b6 != 1 {
		T = b6
		goto af
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b7 + 1
bj:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e0)+40))
	if b8 == 0 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if b9 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b9
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	T = 1
	goto af
bi:
	e3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e4 = Fn3276(m, e3, b+68)
	a = m.M
	if e4 != 0 {
		goto bk
	}
	ae = 0
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		e = ae
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		e = ae
		goto a
	}
	ch = ae
	goto ag
bk:
	ae = -1
	goto bl
aG:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto D
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == cQ {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == cT {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = x
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	if an == cX {
		goto G
	}
	cY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	if h == 0 {
		goto H
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if g == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto c
	}
	db = g
	goto M
aD:
	fa = m.G1
	fb = m.Env.Py_EnterRecursiveCall(m, fa+19374)
	a = m.M
	if fb != 0 {
		goto an
	}
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, l, I, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cA != 0 {
		p = cA
		goto P
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto an
	}
	fd = m.G1
	fe = m.G12
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+55649)
	a = m.M
an:
	p = 0
	goto P
aE:
	fk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aH = fk
	goto aF
aB:
	fs = m.G1
	ft = m.Env.Py_EnterRecursiveCall(m, fs+19374)
	a = m.M
	if ft != 0 {
		goto ao
	}
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, w, c4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c6 != 0 {
		J = c6
		goto N
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto ao
	}
	fv = m.G1
	fw = m.G12
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	m.Env.PyErr_SetString(m, fx, fv+55649)
	a = m.M
ao:
	J = 0
	goto N
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c9 {
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = da
	if da != 0 {
		goto c
	}
	db = J
	goto M
at:
	fz = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	n = fz
	goto au
o:
	fN = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	aU = fN
	goto K
J:
	if dk&67108864 == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= aN {
		goto bm
	}
	aT = 0
ap:
	aU = aT
	goto K
g:
	dq = X
	goto ay
aw:
	aM = n
bn:
	if aM == 0 {
		goto bo
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if dp != o {
		aM = dp
		goto bn
	}
	X = dl
	goto g
ax:
	aK = aJ + 16
	aL = dm + -1
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(aK)))
	do = base.B2i32(dn == o)
	if dn == o {
		X = do
		goto g
	}
	if aL != 0 {
		aK = aK + 4
		aL = aL + -1
		goto bp
	}
	X = do
	goto g
bo:
	fG = m.G14
	X = base.B2i32(o == fG)
	goto g
bm:
	aO = o + 16
	dr = aN
bq:
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if n == fH {
		goto br
	}
	ds = dr + -1
	if ds != 0 {
		aO = aO + 4
		dr = ds
		goto bq
	}
	aP = 0
bs:
	K = *(*int32)(unsafe.Add(a, uint32(o+16+aP<<2)))
	fI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+84))
	if -1 < fJ {
		goto h
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if fK&64 == 0 {
		goto h
	}
	ar = 1
	if n == K {
		Y = ar
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if aQ == 0 {
		goto bt
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if dt < 1 {
		goto h
	}
	aR = aQ + 16
	du = dt
bu:
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fL == K {
		Y = ar
		goto i
	}
	dv = du + -1
	if dv == 0 {
		goto h
	}
	aR = aR + 4
	du = dv
	goto bu
br:
	aT = 1
	goto ap
i:
	aT = Y
	goto ap
bv:
	Y = 0
	goto i
h:
	dx = aP + 1
	if dx != aN {
		aP = dx
		goto bs
	}
	goto bv
bt:
	aS = n
bw:
	if aS == 0 {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if dw != K {
		aS = dw
		goto bw
	}
	Y = ar
	goto i
bx:
	fM = m.G14
	if K == fM {
		Y = ar
		goto i
	}
	goto h
L:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	goto e
az:
	m.Env.PyException_SetCause(m, L, Z)
	a = m.M
	fQ = m.G6
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	m.Env.PyErr_SetObject(m, fR, L)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dF {
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dG
	if dG != 0 {
		goto e
	}
	dH = L
	goto L
}
func Fn7181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, fy, b, c, fz, fA, aV, bT, fB, fC, fD, bU, u, v, aW, bV int32
	var bW, fE, aX, bX, aY, bY, al, bZ, b0, b1, fF, aZ, fG, V, b2, b3 int32
	var fH, fI, fJ, a0, b4, w, fK, fL, a1, a2, b5, b6, b7, b8, W, b9 int32
	var P, ca, fM, H, cb, cc, cd, ce, fN, a3, fO, fP, cf, cg, ch, fQ int32
	var a4, ci, fR, a5, am, cj, ck, cl, cm, an, fS, fT, cn, fU, fV, a6 int32
	var a7, fW, co, cp, fX, a8, fY, X, cq, cr, fZ, f0, f1, cs, x, f2 int32
	var f3, ao, a9, ct, cu, cv, cw, Y, cx, cy, cz, cA, f4, ap, cB, cC int32
	var cD, cE, cF, cG, Z, cH, cI, cJ, cK, ba, cL, cM, I, f5, cN, f6 int32
	var f7, f8, f9, cO, cP, cQ, ga, bb, cR, gb, gc, gd, cS, cT, cU, bc int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, bd, aq, c3, c4, ge, be, c5, gf int32
	var gg, c6, bf, c7, bg, d, bh, bi, bj, bk, bl, c8, ar, aa, bm, g int32
	var e, f, gh, gi, h, c9, as, bn, gj, gk, bo, da, at, db, dc, dd int32
	var au, de, df, dg, gl, gm, Q, bp, dh, di, dj, gn, gp, gq, gr, gs int32
	var gt, gu, gv, dk, dl, bq, dm, dn, gw, R, av, do, dp, gx, dq, dr int32
	var ds, dt, gy, gz, du, br, dv, dw, dx, dy, gA, aw, J, y, dz, dA int32
	var bs, ax, dB, dC, dD, dE, gB, gC, gD, gE, q, gF, gG, gH, gI, dF int32
	var dG, dH, dI, ay, ab, dJ, az, dK, gJ, gK, bt, gL, bu, K, gM, dL int32
	var bv, dM, bw, dN, gN, aA, aB, aC, dO, gO, bx, gP, ac, dP, dQ, gQ int32
	var gR, gS, dR, ad, dS, gT, S, dT, dU, dV, dW, dX, dY, gU, aD, dZ int32
	var d0, aE, d1, gV, aF, L, z, gW, d2, gX, gY, gZ, g0, g1, by, d3 int32
	var bz, d4, g2, d5, bA, d6, g3, g4, bB, d7, g5, g6, g7, g8, A, d8 int32
	var g9, ha, d9, bC, hb, ea, eb, hc, hd, he, hf, hg, hh, hi, hj, ec int32
	var ed, hk, B, bD, ee, ef, hl, bE, hm, hn, ho, hp, bF, hq, hr, C int32
	var hs, ht, ae, af, eg, eh, bG, bH, ei, ej, N, aG, aH, ag, ah, ek int32
	var el, em, en, eo, bI, bJ, ep, eq, hu, hv, hw, bK, er, hx, es, aI int32
	var et, eu, aJ, ev, ew, ex, aK, ey, ez, eA, aL, eB, eC, eD, aM, eE int32
	var eF, eG, eH, eI, eJ, eK, hy, aN, ai, eL, aO, eM, hz, hA, D, O int32
	var aj, E, F, eN, eO, hB, eP, eQ, bL, eR, eS, bM, eT, eU, eV, eW int32
	var bN, eX, eY, bO, eZ, e0, e1, aP, e2, e3, e4, e5, e6, e7, e8, l int32
	var n, t, o, p, e9, aQ, fa, fb, fc, fd, fe, ff, bP, bQ, bR, fg int32
	var fh, hC, i, j, aR, fi, fj, k, r, aS, fk, fl, fm, fn, aT, fo int32
	var fp, aU, fq, fr, hD, fs, G, ak, hE, T, U int32
	var bS, ft, hF, hG, fu, fv, hH, hI, fw, fx int64
	var hJ, hK float64
	s = 0
	fy = m.G0
	b = fy - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fz {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto aF
	default:
		T = b
		U = s
	}
e:
	m.G0 = T + 32
	return U
j:
	hE = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	T = ak
	U = hE
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	ak = G
	goto j
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS == 0 {
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fk {
		goto n
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fl
	if fl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto o
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aT == 0 {
		goto p
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fo {
		goto p
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fp
	if fp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU == 0 {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fq {
		goto q
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fr
	if fr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	hD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hD == 0 {
		G = b
		goto d
	}
	Fn7095(m, 1)
	a = m.M
	fs = m.G1
	Fn6832(m, fs+7289, r, fs+1506)
	a = m.M
	G = b
	goto d
a:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aR == 0 {
		k = i
		r = j
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fi {
		k = i
		r = j
		goto b
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fj
	if fj != 0 {
		k = i
		r = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	k = i
	r = j
	goto b
r:
	i = 0
	j = 603
	goto a
k:
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < fh {
		G = b
		goto d
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(hC))) = fh + 1
	G = b
	goto d
aC:
	if l2 == 0 {
		goto r
	}
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	i = d
	j = bQ
	goto a
Q:
	bP = y
	bQ = 612
	bR = q
	goto s
c:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = t
	if aQ == 0 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fa {
		goto t
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fb
	if fb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	if o == 0 {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fc {
		goto u
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fd
	if fd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if p == 0 {
		i = l
		j = n
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fe {
		i = l
		j = n
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ff
	if ff != 0 {
		i = l
		j = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = l
	j = n
	goto a
f:
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < eO {
		goto aG
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = eO + 1
aG:
	if D == 0 {
		goto v
	}
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto v
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eR {
		goto R
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eS
	if eS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eT {
		goto S
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eU
	if eU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eX {
		goto U
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eY
	if eY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eZ {
		goto V
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = e0
	if e0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = aj
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e2
	if aP == e2 {
		goto w
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e3 {
		goto w
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e4
	if e4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e5 {
		goto x
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e6
	if e6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if F == 0 {
		G = b
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e7 {
		G = b
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e8
	if e8 != 0 {
		G = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	G = b
	goto d
y:
	c8 = l2
	ar = bg
	aa = bh
	bm = bi
	g = bj
	e = bk
	f = bl
z:
	switch ar {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gV = m.G63
	aF = 617
	if d1 == aE {
		l = d
		n = aF
		t = g
		o = e
		p = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(gV)))
	if L == z {
		goto A
	}
	gW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gW)+84))
	if d2&67108864 == 0 {
		goto aJ
	}
	gX = Fn7098(m, L, z)
	a = m.M
	bB = gX
W:
	if bB == 0 {
		l = d
		n = aF
		t = g
		o = e
		p = f
		goto c
	}
A:
	d7 = m.G1
	Fn6832(m, d7+7273, 617, d7+1506)
	a = m.M
	Fn7094(m, l1, b+20, b+16, b+12)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g7 = m.G30
	g8 = m.Env.PyObject_SetItem(m, g5, g6, g7)
	a = m.M
	if 0 <= g8 {
		goto aK
	}
	l = d
	n = 619
	t = g
	o = e
	p = f
	goto c
X:
	c2 = 0
	bd = m.Env.PyList_New(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	if bd != 0 {
		goto aL
	}
	k = c2
	r = 610
	goto b
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ft = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ft
	cY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l2 == cV {
		goto aM
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c1 + 1
aN:
	bg = 1
	d = cX
	bh = c0
	bi = bc
	bj = cZ
	bk = cW
	bl = cY
	goto y
aE:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bb
	cR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bS
	gc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bS
	cS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gc
	cU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bb
	if l2 != 0 {
		D = bb
		O = cR
		aj = cS
		E = cT
		F = cU
		goto f
	}
	l = cR
	n = 623
	t = cS
	o = cT
	p = cU
	goto c
aF:
	if l2 != 0 {
		goto X
	}
	i = 0
	j = 632
	goto a
aB:
	fA = m.G5
	if l2 == fA {
		goto aO
	}
	aV = 0
	bT = 596
	if l2 == aV {
		i = aV
		j = bT
		goto a
	}
	fB = m.G1
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	m.Env.PyErr_SetString(m, fD, fB+34428)
	a = m.M
	i = aV
	j = bT
	goto a
aO:
	bU = 0
	u = m.Env.PyList_New(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	if u == 0 {
		k = bU
		r = 600
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		bW = aW
		goto aP
	}
	bV = aW + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	bW = bV
aP:
	fE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if fE < 1 {
		a5 = bW
		goto Y
	}
	aX = v + 16
	bX = 0
aQ:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bY + 1
aR:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aY
	if al == 0 {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bZ {
		goto B
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b0
	if b0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	b1 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[28])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[29])))
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fF, aZ, fG)
	a = m.M
	if V == 0 {
		goto aS
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		w = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b2 + 1
	w = V
Z:
	fK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fL = m.G43
	if fK == fL {
		goto aT
	}
	W = w
	b9 = -2147483647
	P = 0
	ca = b + 8
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	fM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM
	H = Fn6824(m, W, ca, b9)
	a = m.M
	if P == 0 {
		goto C
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		goto C
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cc
	if cc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto aa
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aa:
	if H != 0 {
		goto aV
	}
	a4 = 0
ab:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	i = a4
	j = 600
	goto a
Y:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	if 1073741823 < a5 {
		goto ac
	}
	cj = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = 601
	cm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if cm == -1 {
		k = am
		r = cl
		goto b
	}
	an = m.Env.PyLong_FromSsize_t(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	if an == 0 {
		k = am
		r = cl
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fT = m.G36
	if fS == fT {
		a6 = an
		goto ad
	}
	cn = 0
	fU = Fn7182(m, b+24)
	a = m.M
	if cn <= fU {
		goto aW
	}
	i = cn
	j = 601
	goto a
aX:
	fR = *(*int32)(unsafe.Add(a, uint32(v)))
	a5 = fR
	goto Y
aS:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto ae
	}
	fH = m.G11
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, b3, fI)
	a = m.M
	if fJ != 0 {
		goto aY
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	i = a0
	j = 600
	goto a
ae:
	b4 = Fn6835(m, aZ)
	a = m.M
	if b4 != 0 {
		w = b4
		goto Z
	}
	a4 = 0
	goto ab
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aT:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
aZ:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto af
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b8
	if b8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	W = a1
	b9 = 2
	P = a2
	ca = b + 4
	goto aU
aV:
	fN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fN <= a3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a3 + 1
	fO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(fO+a3<<2))) = H
a2:
	ch = bX + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if fQ <= ch {
		goto aX
	}
	aX = aX + 4
	bX = ch
	goto aQ
a1:
	fP = m.Env.PyList_Append(m, u, H)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto ag
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	if fP != 0 {
		a4 = H
		goto ab
	}
	goto a2
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a6
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if fW&1 == a7 {
		goto a3
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	cp = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[28])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[30])))
	fY = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fX, a8, fY)
	a = m.M
	if X == co {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		x = X
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cq + 1
	x = X
ah:
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f3 = m.G43
	if f2 == f3 {
		goto a5
	}
	Y = x
	cx = 0
	cy = b + 8
	cz = -2147483648
a6:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	f4 = Fn6824(m, Y, cy, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f4
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	cG = 603
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == 0 {
		k = cD
		r = cG
		goto b
	}
	cH = Fn7091(m, l0, Z, b+28)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK
	if cH == 1 {
		goto a7
	}
	if cH != 0 {
		k = cK
		r = cG
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cM
	if cM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto k
aW:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = fV
	goto ad
a3:
	I = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	if I != 0 {
		goto a8
	}
	k = a7
	r = 606
	goto b
a4:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a9
	}
	fZ = m.G11
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, cr, f0)
	a = m.M
	if f1 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cs = Fn6835(m, a8)
	a = m.M
	if cs == 0 {
		goto r
	}
	x = cs
	goto ah
a5:
	ao = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ct {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ct + 1
ba:
	cu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu + 1
bb:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	Y = a9
	cx = ao
	cy = b + 4
	cz = 1
	goto a6
a7:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ak = b
	goto j
a8:
	f5 = m.G31
	cN = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < cN {
		goto bc
	}
	f6 = m.G31
	*(*int32)(unsafe.Add(a, uint32(f6))) = cN + 1
bc:
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cO = m.Env.PyNumber_InPlaceMultiply(m, I, f9)
	a = m.M
	if cO == 0 {
		i = 0
		j = 606
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto al
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cO
	goto X
aM:
	bg = 2
	d = cX
	bh = c0
	bi = bc
	bj = cZ
	bk = cW
	bl = cY
	goto y
aL:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bd
	if aq == 0 {
		goto E
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto E
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	ge = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[31])))
	c5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c5 {
		c6 = be
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c5 + 1
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[31])))
	c6 = gg
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c6
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c7 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c7 + 1
be:
	bg = 0
	d = bf
	bh = 0
	bi = s
	bj = s
	bk = s
	bl = s
	goto y
g:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eL = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if eL <= aO {
		goto am
	}
	if aO <= eL>>1 {
		goto am
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eM + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aO + 1
	hz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(hz+aO<<2))) = aN
bg:
	ar = 0
	goto z
aI:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c8
	Fn6787(m, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn6787(m, e)
	a = m.M
	Fn6787(m, g)
	a = m.M
	Fn6787(m, f)
	a = m.M
	goto g
aH:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = gh
	c9 = gi
	as = aa
	bn = aa << 2
bh:
	gj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gj <= as {
		goto bi
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(gk+bn)))
	da = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < da {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = da + 1
bj:
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bo
	if at == 0 {
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dd + 1
bk:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if au == 0 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gl = m.G36
	gm = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[32])))
	if dg != gl {
		goto bl
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bp&1 == 0 {
		goto bm
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		y = Q
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh + 1
	y = Q
an:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto ao
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(dB)+56))
	if dD == 0 {
		goto ap
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if dE == 0 {
		goto ap
	}
	gB = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, ax, bs)
	a = m.M
	q = gB
aq:
	if q == 0 {
		goto Q
	}
	gF = m.G31
	if q == gF {
		goto ar
	}
	gG = m.G30
	if q == gG {
		goto ar
	}
	gH = m.G5
	if q != gH {
		goto bn
	}
ar:
	gI = m.G31
	dG = base.B2i32(q == gI)
bo:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if dG != 0 {
		goto bp
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if dJ <= az {
		goto at
	}
	if az <= dJ>>1 {
		goto at
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = az + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(gJ+az<<2))) = ay
br:
	h = y
	c9 = 0
	as = as + 1
	bn = bn + 4
	goto bh
h:
	if J != 0 {
		y = J
		goto an
	}
	bP = h
	bQ = 611
	bR = J
	goto s
au:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = R
	m.Env.PyObject_GC_Track(m, aw)
	a = m.M
	T = b
	U = aw
	goto e
bs:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if di != 0 {
		goto bt
	}
	dy = dx
bu:
	gA = m.Env.PyLong_FromLong(m, dy+1)
	a = m.M
	J = gA
	goto h
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c9
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dm {
		goto aw
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dn
	if dn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	gw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	R = m.Env.PyList_AsTuple(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	if R != 0 {
		goto bv
	}
	k = 0
	r = 632
	goto b
bl:
	gt = m.G35
	if dg != gt {
		goto bw
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(h)+8))
	gu = m.Env.PyFloat_FromDouble(m, base.F64_add(hJ, float64(1)))
	a = m.M
	J = gu
	goto h
bm:
	di = bp & 2
	dj = int32(uint32(bp) >> 3)
	if dj == 1 {
		goto bs
	}
	if dj != 2 {
		goto bx
	}
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hG = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fu = hF<<30 | hG
	if di != 0 {
		goto by
	}
	fv = fu
bz:
	gn = m.Env.PyLong_FromLongLong(m, fv+1)
	a = m.M
	J = gn
	goto h
bx:
	gp = m.G36
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+48))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, Q)
	a = m.M
	J = gs
	goto h
by:
	fv = 0 - fu
	goto bz
bw:
	gv = m.Env.PyNumber_Add(m, h, Q)
	a = m.M
	J = gv
	goto h
bv:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	gx = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[33])))
	if dq != 0 {
		dr = m.G1
		ds = dq + -1
		*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[33]))) = ds
		dt = *(*int32)(unsafe.Add(a, uint32(dr+948980+ds<<2+2488)))
		m.Env.X_Py_NewReference(m, dt)
		a = m.M
		aw = dt
		goto au
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[34])))
	du = m.Env.X_PyObject_GC_New(m, gz)
	a = m.M
	if du != 0 {
		aw = du
		goto au
	}
	br = 0
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		T = b
		U = br
		goto e
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		T = b
		U = br
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	T = b
	U = br
	goto e
bt:
	dy = 0 - dx
	goto bu
ap:
	if dC == 0 {
		goto bA
	}
	gC = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	if gC != 0 {
		gD = Fn6836(m, ax, bs)
		a = m.M
		q = gD
		goto aq
	}
bA:
	gE = Fn6837(m, ax, bs)
	a = m.M
	q = gE
	goto aq
bn:
	dF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dF < 0 {
		goto Q
	}
	dG = dF
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bt = as + 1
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bu = gL
bB:
	K = *(*int32)(unsafe.Add(a, uint32(bu)))
	if K == 0 {
		goto bC
	}
	gM = m.G5
	if K != gM {
		goto bD
	}
bC:
	dL = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if dL != 0 {
		bu = dL
		goto bB
	}
	bv = 0
	aA = bv
	aB = bv
	aC = bv
bE:
	dO = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[28])))
	bx = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[35])))
	gP = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bx, gP)
	a = m.M
	if ac == 0 {
		goto bF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dP {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dP + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = ac
bH:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	gT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gT
	S = Fn6824(m, ad, b+8, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dT {
		goto ax
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU
	if dU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ax:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dV
	if S == dV {
		goto l
	}
	dW = Fn7091(m, l0, S, b+28)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	if dW == 1 {
		goto bI
	}
	if dW != 0 {
		goto l
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c8 = gU
	ar = 1
	aa = bt
	bm = y
	g = aA
	e = aB
	f = aC
	goto z
at:
	gK = m.Env.PyList_Append(m, ab, ay)
	a = m.M
	if gK != -1 {
		goto br
	}
	bP = y
	bQ = 613
	bR = 0
	goto s
bD:
	dM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dM {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dM + 1
bJ:
	bw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dN {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dN + 1
bK:
	gN = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	aA = K
	aB = bw
	aC = gN
	goto bE
l:
	ar = 2
	aa = bt
	bm = y
	g = aA
	e = aB
	f = aC
	goto z
bF:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bL
	}
	gQ = m.G11
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, dQ, gR)
	a = m.M
	if gS == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dR = Fn6835(m, bx)
	a = m.M
	if dR == 0 {
		goto l
	}
	ad = dR
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bt
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aD == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dZ {
		goto I
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	if d0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ak = b
	goto j
aJ:
	gY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+84))
	if -1 < gZ {
		goto m
	}
	if -1 < d2 {
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if g0&1073741824 == 0 {
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if g1&64 == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if by == 0 {
		goto bM
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if d3 < 1 {
		l = d
		n = aF
		t = g
		o = e
		p = f
		goto c
	}
	bz = by + 16
	d4 = d3
bN:
	g2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if g2 == z {
		goto A
	}
	d5 = d4 + -1
	if d5 == 0 {
		l = d
		n = aF
		t = g
		o = e
		p = f
		goto c
	}
	bz = bz + 4
	d4 = d5
	goto bN
m:
	g4 = m.Env.PyErr_GivenExceptionMatches(m, L, z)
	a = m.M
	bB = g4
	goto W
bM:
	bA = L
bO:
	if bA == 0 {
		goto bP
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if d6 != z {
		bA = d6
		goto bO
	}
	goto A
bP:
	g3 = m.G14
	bB = base.B2i32(z == g3)
	goto W
aK:
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g9 = m.G36
	ha = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[32])))
	if d8 != g9 {
		goto bQ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bC&1 == 0 {
		goto bR
	}
	hb = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	B = hb
i:
	if B != 0 {
		goto bS
	}
	l = d
	n = 620
	t = g
	o = e
	p = f
	goto c
bT:
	ec = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ea != 0 {
		goto bU
	}
	ed = ec
bV:
	hk = m.Env.PyLong_FromLong(m, ed+-1)
	a = m.M
	B = hk
	goto i
bQ:
	hh = m.G35
	if d8 != hh {
		goto bW
	}
	hK = *(*float64)(unsafe.Add(a, uint32(A)+8))
	hi = m.Env.PyFloat_FromDouble(m, base.F64_add(hK, float64(-1)))
	a = m.M
	B = hi
	goto i
bR:
	ea = bC & 2
	eb = int32(uint32(bC) >> 3)
	if eb == 1 {
		goto bT
	}
	if eb != 2 {
		goto bX
	}
	hH = int64(*(*uint32)(unsafe.Add(a, uint32(A)+16)))
	hI = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	fw = hH<<30 | hI
	if ea != 0 {
		goto bY
	}
	fx = fw
bZ:
	hc = m.Env.PyLong_FromLongLong(m, fx+-1)
	a = m.M
	B = hc
	goto i
bX:
	hd = m.G36
	he = *(*int32)(unsafe.Add(a, uint32(hd)+48))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+4))
	hg = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, A, d9)
	a = m.M
	B = hg
	goto i
bY:
	fx = 0 - fw
	goto bZ
bW:
	hj = m.Env.PyNumber_InPlaceSubtract(m, A, d9)
	a = m.M
	B = hj
	goto i
bU:
	ed = 0 - ec
	goto bV
bS:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	ee = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ee {
		bE = B
		goto b0
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ef
	if ef != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b1:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bE = hl
b0:
	hm = m.G5
	if bE == hm {
		goto b2
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if hn&1 == 0 {
		goto b3
	}
b2:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ho == 0 {
		goto b4
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = hp
	O = d
	aj = g
	E = e
	F = f
	goto f
b3:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < er {
		es = bK
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = er + 1
	hx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	es = hx
b5:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = es
	if aI == 0 {
		goto J
	}
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aJ == 0 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ev {
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ew
	if ew != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aK == ex {
		goto L
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ey {
		goto L
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ez
	if ez != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eA
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL == eA {
		goto M
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eB {
		goto M
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eC
	if eC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = g
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eE
	if aM == eE {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto g
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto g
b4:
	bF = 623
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[30])))
	C = Fn6822(m, hr)
	a = m.M
	if C == 0 {
		l = d
		n = bF
		t = g
		o = e
		p = f
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ht = m.G43
	if hs == ht {
		goto b6
	}
	N = C
	aG = b + 8
	aH = -2147483648
	ag = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = Fn6824(m, N, aG, aH)
	a = m.M
	Fn6787(m, ag)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ek {
		goto az
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = el
	if el != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	if ah == 0 {
		l = d
		n = bF
		t = g
		o = e
		p = f
		goto c
	}
	em = Fn7091(m, l0, ah, b+28)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aA:
	if em == 1 {
		goto b7
	}
	if em != 0 {
		l = d
		n = bF
		t = g
		o = e
		p = f
		goto c
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ep = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ep {
		D = bI
		O = d
		aj = g
		E = e
		F = f
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eq
	if eq != 0 {
		D = bI
		O = d
		aj = g
		E = e
		F = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	D = bI
	O = d
	aj = g
	E = e
	F = f
	goto f
b6:
	ae = *(*int32)(unsafe.Add(a, uint32(C)+8))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eg + 1
b8:
	eh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eh {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eh + 1
b9:
	bG = 1
	bH = b + 4
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ei {
		N = ae
		aG = bH
		aH = bG
		ag = af
		goto P
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ej
	if ej != 0 {
		N = ae
		aG = bH
		aH = bG
		ag = af
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	N = ae
	aG = bH
	aH = bG
	ag = af
	goto P
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bm
	hu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hu
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aa
	hv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hv
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
	hw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hw
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ak = b
	goto j
am:
	hA = m.Env.PyList_Append(m, ai, aN)
	a = m.M
	if hA != -1 {
		goto bg
	}
	i = d
	j = 629
	goto a
}
func Fn9359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eJ, b, bq, eK, aj, br, aJ, bs, aK, bt, aL, eL, eM, aM, bu, aN int32
	var bv, ak, eN, eO, eP, aO, eQ, eR, bw, aP, aQ, bx, eS, by, bz, aR int32
	var y, z, eT, eU, eV, eW, bA, d, e, al, bB, bC, aS, eX, eY, I int32
	var bD, bE, bF, bG, bH, aT, eZ, e0, J, bI, bJ, bK, bL, aU, bM, e1 int32
	var aV, e2, K, bN, bO, e3, e4, e5, bP, aW, u, e6, bQ, e7, bR, e8 int32
	var e9, o, bS, bT, bU, fa, fb, am, aX, bV, bW, bX, bY, bZ, L, b0 int32
	var b1, b2, fc, an, b3, b4, b5, b6, b7, i, fd, fe, ff, fg, b8, b9 int32
	var aY, ca, cb, cc, cd, fh, aZ, fi, N, ce, cf, fj, fk, fl, cg, a0 int32
	var ch, v, fm, ci, fn, cj, fo, fp, j, ck, cl, fq, fr, ao, a1, cm int32
	var cn, co, cp, w, O, cq, cr, fs, r, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, c, cB, cC, cD, cE, ft, cF, fu, cG, fv, fw, fx, fy, cH int32
	var cI, cJ, cK, fz, a2, fA, P, cL, cM, fB, fC, fD, cN, a3, Q, fE int32
	var fF, R, cO, cP, cQ, cR, a4, cS, cT, a5, fG, a6, s, fH, cU, S int32
	var a7, cV, ap, cW, fI, x, A, B, cX, cY, fJ, fK, aq, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, fL, a8, fM, T int32
	var de, df, dg, a9, fN, fO, k, dh, di, ar, fP, fQ, fR, fS, dj, dk int32
	var fT, fU, fV, dl, ba, dm, dn, do, dp, bb, fW, fX, l, dq, dr, fY int32
	var fZ, f0, f1, ds, dt, du, dv, dw, bc, f2, f3, as, dx, dy, dz, dA int32
	var f4, f5, f6, f7, at, p, C, U, au, av, dB, dC, dD, aw, dE, dF int32
	var dG, ax, dH, dI, dJ, dK, dL, dM, q, bd, f8, dN, dO, be, dP, V int32
	var dQ, bf, dR, bg, bh, bi, dS, dT, f9, bj, ga, W, dU, dV, gb, gc int32
	var gd, bk, X, ge, gf, Y, dW, dX, dY, dZ, bl, d0, d1, Z, gg, gh int32
	var gi, bm, gj, ay, gk, gl, D, E, F, G, d2, d3, aa, gm, gn, ab int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, gp, gq, n, ed, ee, gr, gs int32
	var gt, gu, ef, eg, eh, ei, ej, bn, gv, gw, gx, gy, H, bo, ek, el int32
	var em, en, eo, gz, gA, bp, ep, eq, ac, ad, f, g, h, az, er, es int32
	var t, ae, af, aA, et, eu, ev, ew, aB, aC, ex, ag, aD, ey, ez, aE int32
	var eA, eB, aF, eC, eD, ah, aG, gB, gC, gD, aH, eE, eF, aI, eG, eH int32
	var eI, ai int32
	var gE int64
	_, _ = eP, gD
	eJ = m.G0
	b = eJ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bq = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eK
	gE = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gE
	if l3 == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto e
	}
	if aj == 0 {
		goto D
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto E
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 70822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 30434
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ak+123345, b)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI == 0 {
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eG {
		goto k
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eH
	if eH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
k:
	eI = m.G1
	Fn8947(m, eI+70788, 688, eI+967)
	a = m.M
	ai = 0
g:
	m.G0 = b + 112
	return ai
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH == 0 {
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eE {
		goto f
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eF
	if eF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 70822
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG + 30434
	gB = m.G10
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, aG+123345, b+32)
	a = m.M
	goto e
aD:
	ah = y + 2
	goto d
aE:
	ah = y + 3
	goto d
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
aG:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	I = m.Env.PyObject_VectorcallMethod(m, eY, b+72, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if I != 0 {
		goto aH
	}
	t = aS
	ae = e
	af = 699
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < et {
		goto l
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu
	if eu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ev {
		goto m
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ew
	if ew != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aB = ae
	aC = af
n:
	ex = m.G1
	Fn8947(m, ex+70788, aC, ex+967)
	a = m.M
	ag = 0
	aD = aB
aI:
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ey {
		goto G
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ez
	if ez != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eA {
		goto o
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eB
	if eB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		ai = ag
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eC {
		ai = ag
		goto g
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	if eD != 0 {
		ai = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ai = ag
	goto g
H:
	bw = (2 - l2) & 3
	if bw == 0 {
		aR = l2
		goto aJ
	}
	aP = l2
	aQ = b + 64 + l2<<2
	bx = bw
aK:
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eS == 0 {
		ah = aP
		goto d
	}
	by = aP + 1
	bz = bx + -1
	if bz != 0 {
		aP = by
		aQ = aQ + 4
		bx = bz
		goto aK
	}
	aR = by
aJ:
	if uint32(l2+1) < 3 {
		goto h
	}
	y = aR
	z = b + 64 + aR<<2
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if eT == 0 {
		ah = y
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if eU != 0 {
		goto aM
	}
	ah = y + 1
	goto d
aA:
	aO = 0
	eQ = m.G1
	eR = Fn9245(m, l3, br, b+72, aO, b+64, l2, aj, eQ+70822, aO)
	a = m.M
	if eR < aO {
		goto e
	}
	goto H
D:
	if l2 != 2 {
		goto aC
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bv + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto h
E:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bt + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = 0
	eL = m.G1
	eM = Fn9245(m, l3, br, b+72, aL, b+64, l2, aj, eL+70822, aL)
	a = m.M
	if eM < aL {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto H
aB:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto E
aM:
	eV = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if eV == 0 {
		goto aD
	}
	eW = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if eW == 0 {
		goto aE
	}
	bA = y + 4
	if bA != 2 {
		y = bA
		z = z + 16
		goto aL
	}
	goto h
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aR:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	J = m.Env.PyObject_VectorcallMethod(m, e0, b+72, int32(-2147483647), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if J == 0 {
		t = aT
		ae = e
		af = 700
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	bM = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[40])))
	aV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[41])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, e1, aV, e2)
	a = m.M
	if K == aU {
		goto aS
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bN + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	u = K
aU:
	e6 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[42])))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if bR == 0 {
		goto aV
	}
	e8 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, u, bQ)
	a = m.M
	o = e8
aW:
	bS = 702
	if o != 0 {
		goto aX
	}
	ac = 0
	ad = bS
j:
	f = ac
	g = e
	h = ad
a:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	t = f
	ae = g
	af = h
	goto i
aS:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto L
	}
	e3 = m.G11
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, bO, e4)
	a = m.M
	if e5 != 0 {
		goto aY
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	ac = bP
	ad = 702
	goto j
L:
	aW = Fn8967(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	if aW != 0 {
		u = aW
		goto aU
	}
	ac = 0
	ad = 702
	goto j
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aV:
	e9 = m.Env.PyObject_GetAttr(m, u, bQ)
	a = m.M
	o = e9
	goto aW
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fb = m.G43
	if fa == fb {
		goto aZ
	}
	bZ = 0
	L = o
	b0 = b + 76
	b1 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	b2 = 0
	fc = Fn8957(m, L, b0, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fc
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == b2 {
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b3 {
		goto q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b4
	if b4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i == 0 {
		ac = b5
		ad = bS
		goto j
	}
	fd = m.G31
	if i == fd {
		goto O
	}
	fe = m.G30
	if i == fe {
		goto O
	}
	ff = m.G5
	if i != ff {
		goto a1
	}
O:
	fg = m.G31
	aY = base.B2i32(i == fg)
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[40])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[43])))
	fi = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aZ, fi)
	a = m.M
	if N == cc {
		goto a3
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ce + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	v = N
a5:
	fm = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[44])))
	fn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cj == 0 {
		goto a6
	}
	fo = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, v, ci)
	a = m.M
	j = fo
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	if j != 0 {
		goto a8
	}
	ac = 0
	ad = 703
	goto j
aZ:
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bV + 1
a9:
	bW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bW {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bW + 1
ba:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	bZ = am
	L = aX
	b0 = b + 72
	b1 = 2
	goto a0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, gn, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto T
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d8
	if ab != 0 {
		goto bb
	}
	f = d8
	g = c
	h = 720
	goto a
r:
	if G == 0 {
		f = D
		g = E
		h = F
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		f = D
		g = E
		h = F
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		f = D
		g = E
		h = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = D
	g = E
	h = F
	goto a
a1:
	b8 = 0
	b9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if b8 <= b9 {
		aY = b9
		goto a2
	}
	D = b8
	E = e
	F = 702
	G = i
	goto r
a3:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto U
	}
	fj = m.G11
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cf, fk)
	a = m.M
	if fl != 0 {
		goto bc
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = cg
bd:
	t = ch
	ae = e
	af = 703
	goto i
U:
	a0 = Fn8967(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	if a0 != 0 {
		v = a0
		goto a5
	}
	ch = 0
	goto bd
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a6:
	fp = m.Env.PyObject_GetAttr(m, v, ci)
	a = m.M
	j = fp
	goto a7
a8:
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	fq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fr = m.G43
	if fq == fr {
		goto be
	}
	w = 0
	O = j
	cq = b + 76
	cr = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	fs = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r == 0 {
		cB = w
		cC = 0
		goto bg
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cs {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cs + 1
bh:
	ct = m.Env.PyObject_Vectorcall(m, O, cq, cr, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	if w == 0 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto s
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ct != 0 {
		goto bi
	}
	cB = cy
	cC = c
bg:
	D = cB
	E = e
	F = 703
	G = cC
	goto r
be:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cm {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cm + 1
bj:
	cn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cn {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cn + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	w = a1
	O = ao
	cq = b + 72
	cr = 2
	goto bf
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aY != 0 {
		goto bl
	}
	ft = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[47])))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fu)+76))
	if cG == 0 {
		goto bm
	}
	fv = m.G30
	fw = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, c, cF, fv)
	a = m.M
	cH = fw
bn:
	cI = 0
	if !(cI <= cH) {
		f = cI
		g = c
		h = 707
		goto a
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
bo:
	cK = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[40])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[48])))
	fA = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, fz, a2, fA)
	a = m.M
	if P == 0 {
		goto bp
	}
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cL + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = P
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	R = m.Env.PyObject_VectorcallMethod(m, fF, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	if R == a4 {
		a7 = a4
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto ac
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cT
	if cT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	a6 = fG
bs:
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	if s == 0 {
		goto bt
	}
	fH = m.G5
	if s != fH {
		goto bu
	}
bt:
	cU = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if cU != 0 {
		a6 = cU
		goto bs
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	x = S
	A = S
	B = S
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cX + 1
bw:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aq = m.Env.PyObject_VectorcallMethod(m, fK, b+72, int32(-2147483647), cY)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto ad
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if aq == 0 {
		goto bx
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c3
	if B == c3 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	if A == c6 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	if x == c9 {
		goto w
	}
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto w
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
by:
	dd = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48])))
	fM = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a8, fM)
	a = m.M
	if T == 0 {
		goto bz
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = de + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	aa = T
	goto R
bm:
	fx = m.G30
	fy = m.Env.PyObject_SetAttr(m, c, cF, fx)
	a = m.M
	cH = fy
	goto bn
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV + 1
bB:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW + 1
bC:
	fI = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	x = fI
	A = s
	B = ap
	goto bv
t:
	t = a7
	ae = c
	af = 709
	goto i
bp:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto af
	}
	fB = m.G11
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cM, fC)
	a = m.M
	if fD != 0 {
		goto bD
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	a7 = cN
	goto t
af:
	a3 = Fn8967(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	if a3 != 0 {
		Q = a3
		goto br
	}
	a7 = 0
	goto t
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
b:
	Fn8949(m, a5, B, A, x)
	a = m.M
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == au {
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto x
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == dD {
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dG
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == dG {
		goto z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dH {
		goto z
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dI
	if dI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dJ
	if p == dJ {
		goto A
	}
	dK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dK {
		goto A
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dL
	if dL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	dM = *(*int32)(unsafe.Add(a, uint32(U)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dM)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = bd
	if q == bd {
		goto bE
	}
	f8 = m.G5
	if q != f8 {
		goto bF
	}
bE:
	if q == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	dR = 0
	bg = dR
	bh = bd
	bi = dR
bG:
	Fn8948(m, U, b+88, b+92, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dS + 1
bH:
	dT = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[40])))
	bj = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[48])))
	ga = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bj, ga)
	a = m.M
	if W == 0 {
		goto bI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dU + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = W
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, gf, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto ag
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dY {
		goto ah
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dZ
	if dZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	if Y == bl {
		bm = bl
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	Fn8949(m, U, bi, bh, bg)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8992(m, U, gg, gh, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	f = Z
	g = c
	h = C
	goto a
c:
	f4 = m.Env.PyThreadState_Get(m)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8992(m, f4, f5, f6, f7)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	p = at
	C = 718
	goto b
aj:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	if dm == 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bL:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	l = m.Env.PyObject_VectorcallMethod(m, fX, b+72, int32(-2147483647), bb)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto al
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if l == 0 {
		p = bb
		C = ar
		goto b
	}
	fY = m.G31
	if l == fY {
		goto am
	}
	fZ = m.G30
	if l == fZ {
		goto am
	}
	f0 = m.G5
	if l != f0 {
		goto bM
	}
am:
	f1 = m.G31
	dt = base.B2i32(l == f1)
bN:
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < du {
		goto an
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dv
	if dv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	if dt != 0 {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bO:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	as = m.Env.PyObject_VectorcallMethod(m, f3, b+72, int32(-2147483647), bc)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if as != 0 {
		goto bP
	}
	p = bc
	C = 717
	goto b
bz:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto ap
	}
	fT = m.G11
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, dk, fU)
	a = m.M
	if fV != 0 {
		goto bQ
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	f = dl
	g = c
	h = 720
	goto a
bx:
	df = m.G1
	Fn8947(m, df+70788, 711, df+967)
	a = m.M
	Fn8948(m, a5, b+108, b+104, b+100)
	a = m.M
	if aY != 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bR:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	k = m.Env.PyObject_VectorcallMethod(m, fO, b+72, int32(-2147483647), a9)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto aq
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	ar = 713
	if k == 0 {
		p = a9
		C = ar
		goto b
	}
	fP = m.G31
	if k == fP {
		goto ar
	}
	fQ = m.G30
	if k == fQ {
		goto ar
	}
	fR = m.G5
	if k != fR {
		goto bS
	}
ar:
	fS = m.G31
	dm = base.B2i32(k == fS)
	goto aj
bS:
	dj = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= dj {
		dm = dj
		goto aj
	}
	p = k
	C = ar
	goto b
ap:
	ba = Fn8967(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	if ba != 0 {
		aa = ba
		goto R
	}
	f = 0
	g = c
	h = 720
	goto a
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bM:
	ds = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= ds {
		dt = ds
		goto bN
	}
	p = l
	C = ar
	goto b
bP:
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dz {
		goto c
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dA
	if dA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto c
bF:
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dP {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dP + 1
bT:
	V = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if V != 0 {
		goto bU
	}
	bf = 0
as:
	bg = bf
	bh = q
	bi = be
	goto bG
bU:
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		bf = V
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ + 1
	bf = V
	goto as
C:
	Fn8949(m, U, bi, bh, bg)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8899(m, gj)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	gk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8899(m, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	gl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8899(m, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	D = ay
	E = c
	F = 720
	G = bm
	goto r
bI:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto at
	}
	gb = m.G11
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, dV, gc)
	a = m.M
	if gd != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bm = c
	goto C
at:
	bk = Fn8967(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	if bk == 0 {
		bm = c
		goto C
	}
	X = bk
	goto bK
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bb:
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto au
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea
	if ea != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eb + 1
bW:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ec
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	n = m.Env.PyObject_VectorcallMethod(m, gq, b+72, int32(-2147483647), ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto av
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	if ee != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if n == 0 {
		aB = c
		aC = 721
		goto n
	}
	gr = m.G31
	if n == gr {
		goto aw
	}
	gs = m.G30
	if n == gs {
		goto aw
	}
	gt = m.G5
	if n != gt {
		goto bX
	}
aw:
	gu = m.G31
	eh = base.B2i32(n == gu)
bY:
	ei = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ei {
		goto ax
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ej
	if ej != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if eh != 0 {
		goto bZ
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gw
	gx = m.G6
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	H = Fn8957(m, gy, b+76, -2147483647, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if H != 0 {
		goto b0
	}
	aB = c
	aC = 722
	goto n
bX:
	ef = 0
	eg = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ef <= eg {
		eh = eg
		goto bY
	}
	f = ef
	g = c
	h = 721
	goto a
bZ:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
b1:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bp = m.Env.PyObject_VectorcallMethod(m, gA, b+72, int32(-2147483647), eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto ay
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bp != 0 {
		goto b2
	}
	aB = c
	aC = 724
	goto n
b0:
	bo = 0
	Fn8996(m, H, bo, bo, bo)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ek {
		goto az
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = el
	if el != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = em
	f = em
	g = c
	h = 722
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ag = bp
	aD = c
	goto aI
}
func Fn10733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, fg, b, fh, aV, aW, bu, fi, fj, y, aq, fk, fl, fm, ar, bv int32
	var d, as, fn, bw, fo, bx, fp, at, fq, fr, fs, by, bz, ft, t, bA int32
	var bB, fu, aX, fv, R, bC, bD, fw, fx, fy, bE, h, fz, bF, fA, bG int32
	var fB, fC, E, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, fD, bR, fE int32
	var bS, fF, fG, c, bT, fH, aY, fI, S, bU, bV, fJ, fK, fL, bW, i int32
	var fM, fN, aZ, a0, bX, bY, bZ, b0, F, T, b1, b2, au, b3, b4, b5 int32
	var b6, b7, b8, av, a1, fO, fP, U, b9, ca, cb, cc, fQ, fR, aw, cd int32
	var ce, cf, cg, a2, a3, ch, ci, ax, cj, fS, a4, fT, V, ck, cl, fU int32
	var fV, fW, cm, j, fX, cn, fY, co, fZ, f0, G, cp, cq, cr, f1, f2 int32
	var W, cs, ct, cu, cv, a5, f3, f4, ay, cw, cx, cy, cz, cA, cB, f5 int32
	var cC, f6, cD, f7, f8, e, f9, ga, gb, gc, cE, cF, cG, cH, cI, gd int32
	var a6, ge, X, cJ, cK, gf, gg, gh, cL, k, gi, cM, gj, cN, gk, gl int32
	var l, cO, cP, gm, gn, a7, a8, cQ, cR, cS, cT, H, Y, cU, cV, gp int32
	var az, cW, cX, cY, cZ, c0, c1, c2, c3, gq, gr, aA, c4, c5, c6, c7 int32
	var gs, c8, gt, c9, gu, gv, gw, gx, da, gy, gz, u, gA, db, gB, dc int32
	var gC, gD, v, dd, de, gE, df, gF, dg, gG, gH, dh, di, dj, dk, dl int32
	var dm, dn, aB, do, dp, dq, a9, ba, bb, bc, bd, aC, z, A, B, aD int32
	var C, I, aE, dr, ds, dt, du, dv, dw, dx, dy, dz, n, be, gI, dA int32
	var dB, bf, dC, Z, dD, bg, dE, o, p, bh, gJ, dF, gK, dG, gL, gM int32
	var f, dH, aa, gN, gO, gP, gQ, dI, dJ, dK, dL, dM, dN, gR, bi, gS int32
	var ab, dO, dP, gT, gU, gV, dQ, q, gW, dR, gX, dS, gY, gZ, r, dT int32
	var dU, dV, g0, g1, bj, bk, dW, dX, dY, dZ, ac, J, d0, d1, g2, aF int32
	var d2, d3, d4, d5, d6, d7, d8, g3, g4, g5, d9, bl, g6, g7, aG, ea int32
	var eb, ec, ed, g8, ee, g9, ef, ha, hb, hc, hd, eg, aH, eh, he, bm int32
	var hf, ad, ei, ej, hg, hh, hi, ek, s, hj, el, hk, em, hl, hm, w int32
	var en, eo, ep, hn, eq, ho, er, hp, hq, es, et, eu, ev, ew, aI, ex int32
	var ey, ez, eA, eB, eC, K, aJ, aK, hr, hs, aL, eD, eE, eF, eG, eH int32
	var eI, bn, x, eJ, ae, af, L, N, O, bo, bp, bq, br, eK, aM, eL int32
	var eM, eN, eO, eP, eQ, aN, eR, eS, eT, aO, eU, eV, eW, aP, eX, eY int32
	var eZ, e0, e1, e2, e3, ag, ah, ai, aj, ak, e4, e5, D, al, am, an int32
	var e6, e7, aQ, aR, aS, e8, e9, ao, aT, fa, bs, P, Q, fb, fc, g int32
	var aU, fd, fe, ff, ap int32
	var ht int64
	_, _, _, _ = fm, fs, g5, hs
	bt = 0
	fg = m.G0
	b = fg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	fh = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ht
	if l3 == bt {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto b
	}
	if aV == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 123923
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, at+123345, b+16)
	a = m.M
b:
	ff = m.G1
	Fn10638(m, ff+73760, 66, ff+1175)
	a = m.M
	ap = 0
e:
	m.G0 = b + 96
	return ap
L:
	if t != 0 {
		goto aS
	}
	bA = m.G1
	Fn10638(m, bA+73760, 68, bA+1175)
	a = m.M
	g = 0
c:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aU == 0 {
		ap = g
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fd {
		ap = g
		goto e
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fe
	if fe != 0 {
		ap = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ap = g
	goto e
aT:
	ft = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	t = ft
	goto L
aU:
	if y == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
i:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	fn = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[57])))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if bx == as {
		goto aT
	}
	fp = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	t = fp
	goto L
J:
	if l2 != 1 {
		goto aR
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bv {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bv + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	d = ar
	goto i
K:
	fi = m.G1
	fj = Fn10726(m, l3, l1+l2<<2, b+72, b+68, l2, aV, fi+74106)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fj < 0 {
		goto aU
	}
	if l2 != 0 {
		d = y
		goto i
	}
	if y != 0 {
		d = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 74106
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 123923
	fk = m.G10
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, aq+123345, b+48)
	a = m.M
	goto b
aQ:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	goto K
aS:
	bB = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[58])))
	aX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[59])))
	fv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aX, fv)
	a = m.M
	if R == 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		h = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bC + 1
	h = R
M:
	fz = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[60])))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if bG == 0 {
		goto aY
	}
	fB = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, h, bF)
	a = m.M
	E = fB
aZ:
	if E != 0 {
		goto a0
	}
	bH = 0
	ag = t
	ah = h
	ai = bH
	aj = bH
	ak = 68
N:
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e4 {
		D = ah
		al = ai
		am = aj
		an = ak
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e5
	if e5 != 0 {
		D = ah
		al = ai
		am = aj
		an = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	D = ah
	al = ai
	am = aj
	an = ak
j:
	if D == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e6 {
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e7
	if e7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if am == 0 {
		ao = al
		aT = an
		goto l
	}
	aQ = al
	aR = am
	aS = an
a1:
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		ao = aQ
		aT = aS
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e9
	if e9 != 0 {
		ao = aQ
		aT = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ao = aQ
	aT = aS
l:
	fa = m.G1
	Fn10638(m, fa+73760, aT, fa+1175)
	a = m.M
	bs = 0
	if ao == bs {
		g = bs
		goto c
	}
	P = bs
	Q = ao
m:
	fb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fb {
		g = P
		goto c
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fc
	if fc != 0 {
		g = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	g = P
	goto c
O:
	e3 = 0
	ag = e0
	ah = e3
	ai = e1
	aj = e3
	ak = e2
	goto N
P:
	e0 = t
	e1 = 0
	e2 = 68
	goto O
aX:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto a2
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, bD, fx)
	a = m.M
	if fy == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bE = Fn10640(m, aX)
	a = m.M
	if bE == 0 {
		goto P
	}
	h = bE
	goto M
aY:
	fC = m.Env.PyObject_GetAttr(m, h, bF)
	a = m.M
	E = fC
	goto aZ
a0:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if t == E {
		goto a3
	}
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < bP {
		g = bO
		goto c
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP + 1
	g = bQ
	goto c
a3:
	fD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[61])))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if bS == 0 {
		goto a4
	}
	fF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, d, bR)
	a = m.M
	c = fF
a5:
	if c != 0 {
		goto a6
	}
	bd = 71
T:
	aC = 0
	z = aC
	A = aC
	B = aC
	aD = bd
	C = aC
n:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	if C == aE {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto o
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if B == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if z == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if A == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	dz = *(*int32)(unsafe.Add(a, uint32(I)+92))
	n = *(*int32)(unsafe.Add(a, uint32(dz)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(dz))) = be
	if n == be {
		goto a7
	}
	gI = m.G5
	if n != gI {
		goto a8
	}
a7:
	if n == 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto s
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dB
	if dB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	dE = 0
	o = dE
	p = dE
	bh = be
a9:
	Fn10734(m, I, b+92, b+88, b+84)
	a = m.M
	gJ = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[63])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dG == 0 {
		goto ba
	}
	gL = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	f = gL
bb:
	dH = 77
	aa = 0
	if f == aa {
		ae = aa
		af = dH
		goto f
	}
	gN = m.G31
	if f == gN {
		goto U
	}
	gO = m.G30
	if f == gO {
		goto U
	}
	gP = m.G5
	if f != gP {
		goto bc
	}
U:
	gQ = m.G31
	dK = base.B2i32(f == gQ)
bd:
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if dK == 0 {
		goto g
	}
	dN = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[58])))
	bi = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[64])))
	gS = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bi, gS)
	a = m.M
	if ab == 0 {
		goto be
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dO {
		q = ab
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dO + 1
	q = ab
W:
	gW = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[65])))
	gX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dS == 0 {
		goto bf
	}
	gY = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, q, dR)
	a = m.M
	r = gY
bg:
	dT = 78
	if r == 0 {
		L = q
		N = aa
		O = dT
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dU {
		goto X
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dV
	if dV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g1 = m.G43
	if g0 == g1 {
		goto bh
	}
	ac = r
	J = 0
	d0 = b + 76
	d1 = -2147483647
bi:
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aF = Fn10641(m, ac, d0, d1)
	a = m.M
	if J == 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d4 {
		goto Y
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d5
	if d5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	if aF != 0 {
		goto bj
	}
	ae = 0
	af = dT
f:
	L = 0
	N = ae
	O = af
d:
	bo = 0
	bp = L
	bq = N
	br = O
bk:
	eK = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bh
	if aM == 0 {
		goto u
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eL {
		goto u
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eM
	if eM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eN {
		goto v
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eO
	if eO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto x
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eR {
		goto x
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eS
	if eS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == eT {
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eU {
		goto y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV
	if eV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eW
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == eW {
		goto z
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eX {
		goto z
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY
	if eY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eZ
	if bo == eZ {
		D = bp
		al = c
		am = bq
		an = br
		goto j
	}
	ag = bo
	ah = bp
	ai = c
	aj = bq
	ak = br
	goto N
a4:
	fG = m.Env.PyObject_GetAttr(m, d, bR)
	a = m.M
	c = fG
	goto a5
Z:
	ae = aa
	af = 78
	goto f
aa:
	L = aH
	N = 0
	O = 81
	goto d
ab:
	P = 0
	Q = c
	goto m
a:
	eJ = m.G1
	Fn10638(m, eJ+73760, x, eJ+1175)
	a = m.M
	goto ab
a6:
	bT = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[58])))
	aY = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[62])))
	fI = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fH, aY, fI)
	a = m.M
	if S == 0 {
		goto bl
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		i = S
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bU + 1
	i = S
ac:
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fN = m.G43
	if fM == fN {
		goto bm
	}
	F = 0
	T = i
	b1 = b + 76
	b2 = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	au = Fn10641(m, T, b1, b2)
	a = m.M
	if F == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto ad
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	if au == 0 {
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b7 {
		goto ae
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b8
	if b8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
	if av == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 2
af:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fP, b+72, int32(-2147483647), a1)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	cb = 73
	if U != 0 {
		goto bo
	}
	cc = 0
	z = a1
	A = cc
	B = c
	aD = cb
	C = cc
	goto n
B:
	bd = 72
	goto T
bl:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto bp
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, bV, fK)
	a = m.M
	if fL == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	bW = Fn10640(m, aY)
	a = m.M
	if bW == 0 {
		goto B
	}
	i = bW
	goto ac
bm:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bX + 1
bq:
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto ah
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	F = a0
	T = aZ
	b1 = b + 72
	b2 = 2
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, fR, b+72, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto ai
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		goto aj
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	a2 = 0
	if aw == 0 {
		a3 = 0
		z = a3
		A = a3
		B = a2
		aD = cb
		C = a3
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ch {
		goto ak
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ci
	if ci != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
	if ax == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 2
al:
	cj = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[58])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[68])))
	fT = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fS, a4, fT)
	a = m.M
	if V == 0 {
		goto bs
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		j = V
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ck + 1
	j = V
am:
	fX = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[69])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if co == 0 {
		goto bt
	}
	fZ = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	G = fZ
bu:
	cp = 75
	if G != 0 {
		goto bv
	}
	a9 = c
	ba = j
	bb = a2
	bc = cp
an:
	z = a9
	A = ba
	B = bb
	aD = bc
	C = c
	goto n
ao:
	a9 = c
	ba = 0
	bb = a2
	bc = 75
	goto an
bs:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bw
	}
	fU = m.G11
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cl, fV)
	a = m.M
	if fW == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cm = Fn10640(m, a4)
	a = m.M
	if cm == 0 {
		goto ao
	}
	j = cm
	goto am
bt:
	f0 = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	G = f0
	goto bu
bv:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto ap
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	W = m.Env.PyObject_VectorcallMethod(m, f2, b+72, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto aq
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto ar
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	if W == 0 {
		a5 = 0
		a9 = a5
		ba = a5
		bb = a5
		bc = cp
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ay = m.Env.PyObject_VectorcallMethod(m, f4, b+72, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto as
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto at
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	if ay == 0 {
		bd = 74
		goto T
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto au
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	f5 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[63])))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cD == 0 {
		goto bx
	}
	f7 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, d, cC)
	a = m.M
	e = f7
by:
	if e != 0 {
		goto bz
	}
	x = 77
	goto a
bx:
	f8 = m.Env.PyObject_GetAttr(m, d, cC)
	a = m.M
	e = f8
	goto by
bz:
	f9 = m.G31
	if e == f9 {
		goto av
	}
	ga = m.G30
	if e == ga {
		goto av
	}
	gb = m.G5
	if e != gb {
		goto bA
	}
av:
	gc = m.G31
	cF = base.B2i32(e == gc)
bB:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto aw
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if cF == 0 {
		goto h
	}
	cI = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[58])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[64])))
	ge = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gd, a6, ge)
	a = m.M
	if X == 0 {
		goto bC
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		k = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ + 1
	k = X
ax:
	gi = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[65])))
	gj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cN == 0 {
		goto bD
	}
	gk = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, k, cM)
	a = m.M
	l = gk
bE:
	if l != 0 {
		goto bF
	}
	e0 = k
	e1 = c
	e2 = 78
	goto O
ay:
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		goto az
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dp
	if dp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	dq = m.G1
	Fn10638(m, dq+73760, dn, dq+1175)
	a = m.M
	goto ab
bA:
	cE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cE {
		cF = cE
		goto bB
	}
	dn = 77
	aB = e
	goto ay
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bG:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, gr, b+72, int32(-2147483647), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aA
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if aA != 0 {
		goto bH
	}
	x = 79
	goto a
bC:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto aB
	}
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cK, gg)
	a = m.M
	if gh != 0 {
		goto bI
	}
	x = 78
	goto a
aB:
	cL = Fn10640(m, a6)
	a = m.M
	if cL != 0 {
		k = cL
		goto ax
	}
	x = 78
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bD:
	gl = m.Env.PyObject_GetAttr(m, k, cM)
	a = m.M
	l = gl
	goto bE
bF:
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto aC
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	gm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gn = m.G43
	if gm == gn {
		goto bJ
	}
	H = 0
	Y = l
	cU = b + 76
	cV = -2147483647
bK:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	az = Fn10641(m, Y, cU, cV)
	a = m.M
	if H == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto aD
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	if az != 0 {
		goto bL
	}
	x = 78
	goto a
bJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cQ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cQ + 1
bM:
	cR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cR {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cR + 1
bN:
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto aE
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	H = a8
	Y = a7
	cU = b + 72
	cV = 2
	goto bK
bL:
	c0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c0 {
		goto h
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c1
	if c1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto h
bH:
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto aF
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	gs = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[61])))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if c9 == 0 {
		goto bO
	}
	gu = m.G5
	gv = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, d, c8, gu)
	a = m.M
	da = gv
bP:
	if 0 <= da {
		goto bQ
	}
	x = 80
	goto a
bO:
	gw = m.G5
	gx = m.Env.PyObject_SetAttr(m, d, c8, gw)
	a = m.M
	da = gx
	goto bP
bQ:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[59])))
	u = Fn10632(m, gz)
	a = m.M
	if u == 0 {
		x = 81
		goto a
	}
	gA = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[72])))
	gB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if dc == 0 {
		goto bR
	}
	gC = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, u, db)
	a = m.M
	v = gC
bS:
	if v != 0 {
		goto bT
	}
	dn = 81
	aB = u
	goto ay
bR:
	gD = m.Env.PyObject_GetAttr(m, u, db)
	a = m.M
	v = gD
	goto bS
bT:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto aG
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	gE = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[57])))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gF)+76))
	if dg == 0 {
		goto bU
	}
	gG = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, d, df, v)
	a = m.M
	dh = gG
bV:
	if 0 <= dh {
		goto bW
	}
	aQ = c
	aR = v
	aS = 81
	goto a1
bU:
	gH = m.Env.PyObject_SetAttr(m, d, df, v)
	a = m.M
	dh = gH
	goto bV
bW:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto aH
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aH:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		P = dk
		Q = c
		goto m
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	P = dm
	Q = c
	goto m
a8:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
bX:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if Z != 0 {
		goto bY
	}
	bg = 0
aI:
	o = bg
	p = bf
	bh = n
	goto a9
bY:
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		bg = Z
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dD + 1
	bg = Z
	goto aI
ba:
	gM = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	f = gM
	goto bb
bc:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bd
	}
	L = dI
	N = f
	O = dH
	goto d
g:
	if c != 0 {
		goto bZ
	}
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d8 + 43267
	g3 = m.G27
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, d8+11168, b)
	a = m.M
	ae = aa
	af = 79
	goto f
be:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto b0
	}
	gT = m.G11
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dP, gU)
	a = m.M
	if gV == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	dQ = Fn10640(m, bi)
	a = m.M
	if dQ == 0 {
		goto Z
	}
	q = dQ
	goto W
bf:
	gZ = m.Env.PyObject_GetAttr(m, q, dR)
	a = m.M
	r = gZ
	goto bg
bh:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dW + 1
b1:
	dX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dX + 1
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto aJ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dZ
	if dZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	ac = bj
	J = bk
	d0 = b + 72
	d1 = 2
	goto bi
bj:
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d6 {
		goto g
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d7
	if d7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto g
bZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d9 + 1
b3:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, g7, b+72, int32(-2147483647), bl)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto aK
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if aG == 0 {
		ae = bl
		af = 79
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto aL
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aL:
	g8 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[61])))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if ef == 0 {
		goto b4
	}
	ha = m.G5
	hb = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, d, ee, ha)
	a = m.M
	eg = hb
b5:
	aH = 0
	if aH <= eg {
		goto b6
	}
	L = aH
	N = 0
	O = 80
	goto d
b4:
	hc = m.G5
	hd = m.Env.PyObject_SetAttr(m, d, ee, hc)
	a = m.M
	eg = hd
	goto b5
b6:
	eh = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[58])))
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[59])))
	hf = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, he, bm, hf)
	a = m.M
	if ad == 0 {
		goto b7
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ei {
		s = ad
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ei + 1
	s = ad
aM:
	hj = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[72])))
	hk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if em == 0 {
		goto b8
	}
	hl = m.T0[em].(func(*base.Module, int32, int32) int32)(m, s, el)
	a = m.M
	w = hl
b9:
	en = 81
	if w == 0 {
		L = aH
		N = s
		O = en
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		goto aN
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	hn = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[57])))
	ho = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if er == 0 {
		goto ca
	}
	hp = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, d, eq, w)
	a = m.M
	es = hp
cb:
	et = 0
	if et <= es {
		goto cc
	}
	bo = w
	bp = 0
	bq = et
	br = en
	goto bk
b7:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto cd
	}
	hg = m.G11
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, ej, hh)
	a = m.M
	if hi == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ek = Fn10640(m, bm)
	a = m.M
	if ek == 0 {
		goto aa
	}
	s = ek
	goto aM
b8:
	hm = m.Env.PyObject_GetAttr(m, s, el)
	a = m.M
	w = hm
	goto b9
ca:
	hq = m.Env.PyObject_SetAttr(m, d, eq, w)
	a = m.M
	es = hq
	goto cb
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eu {
		goto aO
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ev
	if ev != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	ew = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bh
	if aI == 0 {
		goto D
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		goto F
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eC
	if eC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK == 0 {
		goto aP
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if hr == K {
		goto aP
	}
	hs = m.Env.PyException_SetTraceback(m, aK, K)
	a = m.M
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aK
	if aL == 0 {
		goto G
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto G
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if aJ == 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eF {
		goto H
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eG
	if eG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
H:
	if K == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	x = aD
	goto a
}
func Fn11099(m *base.Module) int32 {
	a := m.M
	var bK, b, ax, c, ay, au, bL, bM, bN, bO, az, k, bP, bQ, bR, bS int32
	var bT, bU, bV, aA, g, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aB, l int32
	var b5, b6, b7, b8, b9, ca, cb, aC, n, cc, cd, ce, cf, cg, ch, ci int32
	var aD, y, cj, ck, cl, cm, cn, co, aE, T, cp, cq, cr, cs, ct, aF int32
	var U, cu, cv, cw, cx, cy, aG, V, cz, cA, cB, cC, cD, aH, z, cE int32
	var cF, cG, cH, cI, cJ, aI, W, cK, cL, cM, cN, cO, aJ, X, cP, cQ int32
	var cR, cS, cT, aK, Y, cU, cV, cW, cX, cY, aL, o, cZ, c0, c1, c2 int32
	var c3, c4, c5, aM, Z, c6, c7, c8, c9, da, aN, aa, db, dc, dd, de int32
	var df, aO, p, dg, dh, di, dj, dk, dl, dm, aP, ab, dn, do, dp, dq int32
	var dr, aQ, ac, ds, dt, du, dv, dw, aR, ad, dx, dy, dz, dA, dB, aS int32
	var A, dC, dD, dE, dF, dG, dH, aT, B, dI, dJ, dK, dL, dM, dN, aU int32
	var ae, dO, dP, dQ, dR, dS, aV, af, dT, dU, dV, dW, dX, aW, ag, dY int32
	var dZ, d0, d1, d2, aX, C, d3, d4, d5, d6, d7, d8, aY, D, d9, ea int32
	var eb, ec, ed, ee, aZ, d, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, a0, E, et, eu, ev, ew, ex, ey, a1, F, ez, eA int32
	var eB, eC, eD, eE, a2, ah, eF, eG, eH, eI, eJ, a3, ai, eK, eL, eM int32
	var eN, eO, a4, G, eP, eQ, eR, eS, eT, eU, a5, H, eV, eW, eX, eY int32
	var eZ, e0, a6, q, e1, e2, e3, e4, e5, e6, e7, a7, I, e8, e9, fa int32
	var fb, fc, fd, a8, aj, fe, ff, fg, fh, fi, a9, r, fj, fk, fl, fm int32
	var fn, fo, fp, ba, s, fq, fr, fs, ft, fu, fv, fw, bb, ak, fx, fy int32
	var fz, fA, fB, bc, J, fC, fD, fE, fF, fG, fH, bd, K, fI, fJ, fK int32
	var fL, fM, fN, be, e, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var bf, al, fZ, f0, f1, f2, f3, bg, am, f4, f5, f6, f7, f8, bh, an int32
	var f9, ga, gb, gc, gd, bi, L, ge, gf, gg, gh, gi, gj, bj, N, gk int32
	var gl, gm, gn, gp, gq, bk, O, gr, gs, gt, gu, gv, gw, bl, i, gx int32
	var gy, gz, gA, gB, gC, gD, gE, bm, j, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, bn, P, gN, gO, gP, gQ, gR, gS, bo, Q, gT, gU, gV, gW, gX int32
	var gY, bp, h, gZ, g0, g1, g2, g3, g4, g5, g6, g7, bq, f, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, hh, br, t, hi, hj, hk, hl, hm, hn int32
	var ho, bs, u, hp, hq, hr, hs, ht, hu, hv, bt, ao, hw, hx, hy, hz int32
	var hA, bu, v, hB, hC, hD, hE, hF, hG, hH, bv, ap, hI, hJ, hK, hL int32
	var hM, bw, R, hN, bx, hO, hP, hQ, hR, by, S, hS, hT, hU, hV, hW int32
	var hX, bz, w, hY, hZ, h0, h1, h2, h3, h4, bA, aq, h5, h6, h7, h8 int32
	var h9, bB, ar, ia, ib, ic, id, ie, bC, as, ig, ih, ii, ij, ik, bD int32
	var x, il, im, in, io, ip, iq, ir, bE, bF, bG, av, bH, aw, bI, bJ int32
	var at int32
	bK = m.G0
	b = bK - 320
	m.G0 = b
	ax = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		at = ax
		goto b
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ay
	au = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[74])))
	bN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[75])))
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	az = Fn11118(m, b+268, b+272, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[77]))) = az
	if az == ay {
		goto a
	}
	k = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	aA = Fn11118(m, b+264, b+272, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84]))) = aA
	if aA == 0 {
		goto a
	}
	g = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	aB = Fn11118(m, b+260, b+272, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	aC = Fn11118(m, b+256, b+272, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100]))) = aC
	if aC == 0 {
		goto a
	}
	n = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	aD = Fn11118(m, b+252, b+272, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))) = aD
	if aD == 0 {
		goto a
	}
	y = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	co = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	aE = Fn11118(m, b+248, b+272, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111]))) = aE
	if aE == 0 {
		goto a
	}
	T = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[113])))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	aF = Fn11118(m, b+244, b+272, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[115]))) = aF
	if aF == 0 {
		goto a
	}
	U = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	cy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[118])))
	aG = Fn11118(m, b+240, b+272, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119]))) = aG
	if aG == 0 {
		goto a
	}
	V = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	cC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121])))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	aH = Fn11118(m, b+236, b+272, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[123]))) = aH
	if aH == 0 {
		goto a
	}
	z = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
	cI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	aI = Fn11118(m, b+232, b+272, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128]))) = aI
	if aI == 0 {
		goto a
	}
	W = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[74])))
	cN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[130])))
	cO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131])))
	aJ = Fn11118(m, b+228, b+272, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[132]))) = aJ
	if aJ == 0 {
		goto a
	}
	X = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	cT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[135])))
	aK = Fn11118(m, b+224, b+272, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[136]))) = aK
	if aK == 0 {
		goto a
	}
	Y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	cX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[139])))
	aL = Fn11118(m, b+220, b+272, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[140]))) = aL
	if aL == 0 {
		goto a
	}
	o = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	aM = Fn11118(m, b+216, b+272, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144]))) = aM
	if aM == 0 {
		goto a
	}
	Z = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[74])))
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[146])))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[147])))
	aN = Fn11118(m, b+212, b+272, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[148]))) = aN
	if aN == 0 {
		goto a
	}
	aa = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	de = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150])))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[151])))
	aO = Fn11118(m, b+208, b+272, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[152]))) = aO
	if aO == 0 {
		goto a
	}
	p = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	aP = Fn11118(m, b+204, b+272, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156]))) = aP
	if aP == 0 {
		goto a
	}
	ab = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[74])))
	dq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[158])))
	dr = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[147])))
	aQ = Fn11118(m, b+200, b+272, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[159]))) = aQ
	if aQ == 0 {
		goto a
	}
	ac = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	dv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161])))
	dw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[162])))
	aR = Fn11118(m, b+196, b+272, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[163]))) = aR
	if aR == 0 {
		goto a
	}
	ad = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[74])))
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[165])))
	dB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[166])))
	aS = Fn11118(m, b+192, b+272, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[167]))) = aS
	if aS == 0 {
		goto a
	}
	A = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74])))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[170])))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	aT = Fn11118(m, b+188, b+272, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[172]))) = aT
	if aT == 0 {
		goto a
	}
	B = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	aU = Fn11118(m, b+184, b+272, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177]))) = aU
	if aU == 0 {
		goto a
	}
	ae = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[74])))
	dR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[179])))
	dS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[180])))
	aV = Fn11118(m, b+180, b+272, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[181]))) = aV
	if aV == 0 {
		goto a
	}
	af = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	dW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	dX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[184])))
	aW = Fn11118(m, b+176, b+272, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[185]))) = aW
	if aW == 0 {
		goto a
	}
	ag = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[74])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[187])))
	d2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[188])))
	aX = Fn11118(m, b+172, b+272, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189]))) = aX
	if aX == 0 {
		goto a
	}
	C = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	d7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[192])))
	d8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	aY = Fn11118(m, b+168, b+272, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194]))) = aY
	if aY == 0 {
		goto a
	}
	D = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	ed = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196])))
	ee = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[197])))
	aZ = Fn11118(m, b+164, b+272, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[198]))) = aZ
	if aZ == 0 {
		goto a
	}
	d = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = el
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = em
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	a0 = Fn11118(m, b+160, b+272, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206]))) = a0
	if a0 == 0 {
		goto a
	}
	E = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	ex = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	ey = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	a1 = Fn11118(m, b+156, b+272, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210]))) = a1
	if a1 == 0 {
		goto a
	}
	F = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[74])))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	eE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	a2 = Fn11118(m, b+152, b+272, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214]))) = a2
	if a2 == 0 {
		goto a
	}
	ah = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[74])))
	eI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[216])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[217])))
	a3 = Fn11118(m, b+148, b+272, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[218]))) = a3
	if a3 == 0 {
		goto a
	}
	ai = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[74])))
	eN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[220])))
	eO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[221])))
	a4 = Fn11118(m, b+144, b+272, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[222]))) = a4
	if a4 == 0 {
		goto a
	}
	G = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[74])))
	eT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[225])))
	eU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[226])))
	a5 = Fn11118(m, b+140, b+272, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[227]))) = a5
	if a5 == 0 {
		goto a
	}
	H = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[229])))
	e0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[230])))
	a6 = Fn11118(m, b+136, b+272, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[231]))) = a6
	if a6 == 0 {
		goto a
	}
	q = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	a7 = Fn11118(m, b+132, b+272, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[240])))
	fd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[241])))
	a8 = Fn11118(m, b+128, b+272, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[242]))) = a8
	if a8 == 0 {
		goto a
	}
	aj = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[74])))
	fh = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[244])))
	fi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[245])))
	a9 = Fn11118(m, b+124, b+272, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[246]))) = a9
	if a9 == 0 {
		goto a
	}
	r = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	fo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[248])))
	fp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	ba = Fn11118(m, b+120, b+272, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[250]))) = ba
	if ba == 0 {
		goto a
	}
	s = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	fv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[254])))
	fw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	bb = Fn11118(m, b+116, b+272, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[256]))) = bb
	if bb == 0 {
		goto a
	}
	ak = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[74])))
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[258])))
	fB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[259])))
	bc = Fn11118(m, b+112, b+272, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[260]))) = bc
	if bc == 0 {
		goto a
	}
	J = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[74])))
	fG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	fH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[264])))
	bd = Fn11118(m, b+108, b+272, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[265]))) = bd
	if bd == 0 {
		goto a
	}
	K = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	fM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[267])))
	fN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[268])))
	be = Fn11118(m, b+104, b+272, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[269]))) = be
	if be == 0 {
		goto a
	}
	e = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
	fX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fY
	bf = Fn11118(m, b+100, b+272, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277]))) = bf
	if bf == 0 {
		goto a
	}
	al = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[74])))
	f2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[279])))
	f3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[280])))
	bg = Fn11118(m, b+96, b+272, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[281]))) = bg
	if bg == 0 {
		goto a
	}
	am = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[74])))
	f7 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[283])))
	f8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[284])))
	bh = Fn11118(m, b+92, b+272, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[285]))) = bh
	if bh == 0 {
		goto a
	}
	an = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[74])))
	gc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[287])))
	gd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[288])))
	bi = Fn11118(m, b+88, b+272, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[289]))) = bi
	if bi == 0 {
		goto a
	}
	L = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	gi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[291])))
	gj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[292])))
	bj = Fn11118(m, b+84, b+272, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[293]))) = bj
	if bj == 0 {
		goto a
	}
	N = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[74])))
	gp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[296])))
	gq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[297])))
	bk = Fn11118(m, b+80, b+272, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[298]))) = bk
	if bk == 0 {
		goto a
	}
	O = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
	gv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[300])))
	gw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[301])))
	bl = Fn11118(m, b+76, b+272, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[302]))) = bl
	if bl == 0 {
		goto a
	}
	i = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305])))
	gE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	bm = Fn11118(m, b+72, b+272, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307]))) = bm
	if bm == 0 {
		goto a
	}
	j = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[311])))
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[312])))
	bn = Fn11118(m, b+68, b+272, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[313]))) = bn
	if bn == 0 {
		goto a
	}
	P = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[74])))
	gR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[315])))
	gS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[316])))
	bo = Fn11118(m, b+64, b+272, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[317]))) = bo
	if bo == 0 {
		goto a
	}
	Q = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[74])))
	gX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[319])))
	gY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[320])))
	bp = Fn11118(m, b+60, b+272, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[321]))) = bp
	if bp == 0 {
		goto a
	}
	h = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327])))
	bq = Fn11118(m, b+56, b+272, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[328]))) = bq
	if bq == 0 {
		goto a
	}
	f = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[334])))
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[335])))
	br = Fn11118(m, b+52, b+272, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[336]))) = br
	if br == 0 {
		goto a
	}
	t = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	hn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[339])))
	ho = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[340])))
	bs = Fn11118(m, b+48, b+272, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[341]))) = bs
	if bs == 0 {
		goto a
	}
	u = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	hu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[344])))
	hv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[345])))
	bt = Fn11118(m, b+44, b+272, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[346]))) = bt
	if bt == 0 {
		goto a
	}
	ao = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[74])))
	hz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[348])))
	hA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[349])))
	bu = Fn11118(m, b+40, b+272, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[350]))) = bu
	if bu == 0 {
		goto a
	}
	v = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	hG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[352])))
	hH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[353])))
	bv = Fn11118(m, b+36, b+272, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[354]))) = bv
	if bv == 0 {
		goto a
	}
	ap = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[74])))
	hL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[356])))
	hM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[357])))
	bw = Fn11118(m, b+32, b+272, hK, hL, hM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[358]))) = bw
	if bw == 0 {
		goto a
	}
	R = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hN
	bx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bx
	hO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
	hQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[360])))
	hR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[361])))
	by = Fn11118(m, b+28, b+272, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[362]))) = by
	if by == 0 {
		goto a
	}
	S = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[74])))
	hW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[364])))
	hX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[365])))
	bz = Fn11118(m, b+24, b+272, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[366]))) = bz
	if bz == 0 {
		goto a
	}
	w = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[368])))
	h4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[369])))
	bA = Fn11118(m, b+20, b+272, h2, h3, h4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[370]))) = bA
	if bA == 0 {
		goto a
	}
	aq = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[74])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[372])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[373])))
	bB = Fn11118(m, b+16, b+272, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[374]))) = bB
	if bB == 0 {
		goto a
	}
	ar = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[74])))
	id = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[376])))
	ie = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[377])))
	bC = Fn11118(m, b+12, b+272, ic, id, ie, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[378]))) = bC
	if bC == 0 {
		goto a
	}
	as = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
	ij = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[380])))
	ik = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[381])))
	bD = Fn11118(m, b+8, b+272, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[382]))) = bD
	if bD == 0 {
		goto a
	}
	x = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = il
	im = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = im
	in = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = in
	io = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	iq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[385])))
	ir = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[386])))
	bE = Fn11118(m, b+4, b+272, ip, iq, ir, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[387]))) = bE
	if bE == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		at = 0
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	av = 0
	if bG == av {
		bJ = av
		goto c
	}
	at = av
b:
	m.G0 = b + 320
	return at
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	at = bJ
	goto b
a:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		at = ax
		goto b
	}
	aw = -1
	bI = bH + aw
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		at = aw
		goto b
	}
	bJ = aw
	goto c
}
func Fn11271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e0, b, bl, e1, ak, bm, aL, bn, aM, bo, e2, e3, aN, bp, aO, bq int32
	var al, e4, e5, e6, e7, e8, br, aP, aQ, bs, e9, bt, bu, aR, L, N int32
	var fa, fb, fc, fd, bv, v, c, l, fe, bw, ff, bx, fg, fh, j, by int32
	var fi, aS, fj, Y, bz, bA, fk, fl, fm, bB, o, fn, bC, fo, bD, fp int32
	var fq, w, bE, bF, bG, aT, bH, bI, bJ, bK, fr, aU, fs, Z, bL, bM int32
	var ft, fu, fv, bN, aV, x, fw, bO, fx, bP, fy, fz, y, bQ, bR, am int32
	var bS, bT, bU, bV, fA, aW, fB, aa, bW, bX, fC, fD, fE, bY, p, fF int32
	var bZ, fG, b0, fH, fI, z, b1, b2, aX, b3, b4, b5, b6, b7, b8, fJ int32
	var fK, b9, ca, cb, fL, cc, fM, cd, fN, fO, A, ce, fP, aY, fQ, ab int32
	var cf, cg, fR, fS, fT, ch, aZ, ci, cj, an, ck, cl, cm, fU, cn, a0 int32
	var a1, ao, q, r, B, fV, fW, co, fX, a2, cp, a3, cq, a4, cr, a5 int32
	var cs, ct, fY, fZ, f0, cu, cv, ac, f1, a6, C, f2, cw, a7, cx, a8 int32
	var cy, f3, ap, aq, ar, f4, cz, f5, cA, f6, f7, D, ad, cB, f8, a9 int32
	var f9, ae, cC, cD, ga, gb, gc, cE, ba, E, gd, cF, ge, cG, gf, gg int32
	var u, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, bb, gh, gi, af, cR int32
	var cS, cT, cU, F, O, as, gj, gk, gl, gm, gn, cV, k, cW, cX, cY int32
	var gp, gq, at, cZ, c0, c1, c2, c3, c4, gr, c5, c6, c7, gs, c8, c9 int32
	var da, au, db, dc, gt, gu, gv, gw, gx, gy, P, dd, g, de, df, dg int32
	var gz, dh, gA, di, gB, gC, h, bc, gD, gE, dj, av, dk, gF, gG, gH int32
	var gI, aw, dl, dm, dn, do, gJ, dp, gK, dq, gL, gM, s, dr, ds, Q int32
	var G, dt, du, dv, dw, dx, dy, gN, dz, gO, dA, gP, gQ, dB, dC, dD int32
	var dE, gR, dF, H, gS, dG, gT, dH, gU, gV, I, dI, dJ, dK, bd, dL int32
	var dM, dN, dO, dP, dQ, dR, gW, be, gX, ag, dS, dT, gY, gZ, g0, dU int32
	var bf, dV, J, g1, dW, g2, dX, g3, g4, n, dY, dZ, d0, d1, g5, g6 int32
	var ax, ay, d2, d3, d4, d5, d6, R, ah, d7, g7, g8, az, d8, d9, ea int32
	var eb, ec, bg, ed, ee, g9, ef, ha, eg, hb, hc, i, bh, bi, eh, hd int32
	var he, S, bj, ei, ej, ek, hf, hg, hh, hi, hj, hk, hl, hm, el, em int32
	var hn, K, T, en, eo, ho, ep, hp, eq, hq, hr, er, bk, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, d, e, f, aA, eE, eF, aB int32
	var aC, aD, eG, eH, U, V, aE, eI, eJ, aF, eK, eL, eM, W, X, eN int32
	var eO, t, aG, eP, eQ, aH, eR, eS, ai, aI, hs, ht, hu, aJ, eT, eU int32
	var aK, eV, eW, eX, aj int32
	var hv, hw, hx, eY, eZ int64
	var hy float64
	_, _ = e6, hu
	e0 = m.G0
	b = e0 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bl = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e1
	hv = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hv
	if l3 == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto g
	}
	if ak == 0 {
		goto w
	}
	bm = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto x
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 93151
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 30434
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, al+123345, b)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK == 0 {
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW
	if eW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
n:
	eX = m.G1
	Fn11106(m, eX+93122, 686, eX+2272)
	a = m.M
	aj = 0
i:
	m.G0 = b + 112
	return aj
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eT {
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eU
	if eU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 93151
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 30434
	hs = m.G10
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, aI+123345, b+32)
	a = m.M
	goto g
aB:
	ai = L + 2
	goto b
aC:
	ai = L + 3
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	fe = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[390])))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if bx == l {
		goto aD
	}
	fg = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	j = fg
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	if j != 0 {
		goto aF
	}
	U = 0
	V = 688
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eI {
		goto o
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eJ
	if eJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto p
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eK {
		goto p
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eL
	if eL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	eM = m.G1
	Fn11106(m, eM+93122, V, eM+2272)
	a = m.M
	W = 0
	X = U
y:
	if X == 0 {
		t = W
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eN {
		t = W
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eO
	if eO != 0 {
		t = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	t = W
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eP {
		goto q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eQ
	if eQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		aj = t
		goto i
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eR {
		aj = t
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eS
	if eS != 0 {
		aj = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aj = t
	goto i
z:
	br = (2 - l2) & 3
	if br == 0 {
		aR = l2
		goto aG
	}
	aP = l2
	aQ = b + 56 + l2<<2
	bs = br
aH:
	e9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if e9 == 0 {
		ai = aP
		goto b
	}
	bt = aP + 1
	bu = bs + -1
	if bu != 0 {
		aP = bt
		aQ = aQ + 4
		bs = bu
		goto aH
	}
	aR = bt
aG:
	if uint32(l2+1) < 3 {
		goto j
	}
	L = aR
	N = b + 56 + aR<<2
aI:
	fa = *(*int32)(unsafe.Add(a, uint32(N)))
	if fa == 0 {
		ai = L
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if fb != 0 {
		goto aJ
	}
	ai = L + 1
	goto b
ay:
	e7 = m.G1
	e8 = Fn11177(m, l3, bm, b+64, b+56, l2, ak, e7+93151)
	a = m.M
	if e8 < 0 {
		goto g
	}
	goto z
w:
	if l2 != 2 {
		goto aA
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	goto j
x:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	e2 = m.G1
	e3 = Fn11177(m, l3, bm, b+64, b+56, l2, ak, e2+93151)
	a = m.M
	if e3 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto z
az:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto x
aJ:
	fc = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if fc == 0 {
		goto aB
	}
	fd = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if fd == 0 {
		goto aC
	}
	bv = L + 4
	if bv != 2 {
		L = bv
		N = N + 16
		goto aI
	}
	goto j
aD:
	fh = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	j = fh
	goto aE
aF:
	by = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[391])))
	aS = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[392])))
	fj = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aS, fj)
	a = m.M
	if Y == 0 {
		goto aO
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		o = Y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz + 1
	o = Y
A:
	fn = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[393])))
	fo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if bD == 0 {
		goto aP
	}
	fp = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, o, bC)
	a = m.M
	w = fp
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	if w != 0 {
		goto aR
	}
	d = o
	e = 0
	f = 689
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto r
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eE {
		goto r
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eF
	if eF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if d == 0 {
		U = e
		V = f
		goto c
	}
	aB = d
	aC = e
	aD = f
aS:
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eG {
		U = aC
		V = aD
		goto c
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eH
	if eH != 0 {
		U = aC
		V = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	U = aC
	V = aD
	goto c
B:
	eD = 0
	d = eD
	e = eD
	f = 689
	goto a
aO:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aT
	}
	fk = m.G11
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, bA, fl)
	a = m.M
	if fm == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bB = Fn11122(m, aS)
	a = m.M
	if bB == 0 {
		goto B
	}
	o = bB
	goto A
aP:
	fq = m.Env.PyObject_GetAttr(m, o, bC)
	a = m.M
	w = fq
	goto aQ
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto C
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bG = 0
	aT = 688
	bH = Fn11229(m, j, w)
	a = m.M
	if !(bG <= bH) {
		d = bG
		e = 0
		f = aT
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto D
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bH != 0 {
		goto E
	}
	bK = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[391])))
	aU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[392])))
	fs = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fr, aU, fs)
	a = m.M
	if Z == 0 {
		goto aU
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	x = Z
aW:
	fw = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[394])))
	fx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if bP == 0 {
		goto aX
	}
	fy = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, x, bO)
	a = m.M
	y = fy
aY:
	if y == 0 {
		goto F
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	bS = Fn11229(m, j, y)
	a = m.M
	if bS < am {
		d = y
		e = am
		f = aT
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto H
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if bS != 0 {
		goto E
	}
	bV = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[391])))
	aW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[392])))
	fB = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fA, aW, fB)
	a = m.M
	if aa == 0 {
		goto aZ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		p = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW + 1
	p = aa
I:
	fF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[395])))
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if b0 == 0 {
		goto a0
	}
	fH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	z = fH
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	if z != 0 {
		goto a2
	}
	d = p
	e = am
	f = 691
	goto a
J:
	d = eC
	e = 0
	f = 690
	goto a
F:
	eC = 0
	goto J
K:
	eB = 0
	d = eB
	e = eB
	f = 691
	goto a
L:
	eA = 0
	d = eA
	e = eA
	f = ez
	goto a
M:
	d = 0
	e = ex
	f = ey
	goto a
N:
	gS = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[396])))
	gT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dH == 0 {
		goto a3
	}
	gU = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, H, dG)
	a = m.M
	I = gU
a4:
	dI = 694
	if I == 0 {
		ez = dI
		goto L
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	dL = Fn11184(m, A, I)
	a = m.M
	if dL < bd {
		d = I
		e = bd
		f = dI
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto P
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto Q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if dL == 0 {
		goto s
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	dR = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[391])))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[397])))
	gX = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gW, be, gX)
	a = m.M
	if ag == dQ {
		goto a5
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dS + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	J = ag
a7:
	g1 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[398])))
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dX == 0 {
		goto a8
	}
	g3 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, J, dW)
	a = m.M
	n = g3
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	dY = 695
	if n == 0 {
		ez = dY
		goto L
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dZ {
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d0
	if d0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d1
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g6 = m.G43
	if g5 == g6 {
		goto ba
	}
	d6 = b + 68
	R = d1
	ah = n
	d7 = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g8
	az = Fn11117(m, ah, d6, d7)
	a = m.M
	if R == 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d8 {
		goto t
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d9
	if d9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
S:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	if az == bg {
		d = ea
		e = bg
		f = dY
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ed {
		goto s
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ee
	if ee != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	g9 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[400])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if eg == 0 {
		goto bc
	}
	hb = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, c, ef)
	a = m.M
	i = hb
bd:
	bh = 0
	bi = 696
	if i == bh {
		ex = bh
		ey = bi
		goto M
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hd = m.G36
	he = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[401])))
	if eh != hd {
		goto be
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bj&1 == 0 {
		goto bf
	}
	ei = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ei {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ei + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = S
bh:
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		goto T
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	ho = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[400])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hp)+76))
	if eq == 0 {
		goto bi
	}
	hq = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, c, ep, T)
	a = m.M
	er = hq
bj:
	bk = 0
	if er < bk {
		d = bk
		e = bk
		f = bi
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = et
	if et != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	eu = m.G5
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ev {
		t = eu
		goto d
	}
	ew = m.G5
	*(*int32)(unsafe.Add(a, uint32(ew))) = ev + 1
	t = ew
	goto d
u:
	q = 0
	r = a0
	B = a1
bk:
	if ao != 0 {
		goto bl
	}
	fV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fW = m.G20
	co = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fV != fW {
		goto bm
	}
	if co <= B {
		goto k
	}
	fX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(fX+B<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cp < 1073741824 {
		a4 = a2
		cr = cp
		goto V
	}
	a5 = a2
W:
	g = a5
	de = B + 1
bn:
	if q == 0 {
		goto v
	}
	df = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	gz = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[402])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if di == 0 {
		goto bo
	}
	gB = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	h = gB
bp:
	bc = 700
	if h == 0 {
		dF = bc
		goto X
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gE = m.G20
	if gD != gE {
		goto bq
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dj <= av {
		goto Y
	}
	if av <= dj>>1 {
		goto Y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dk + 1
br:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av + 1
	gF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(gF+av<<2))) = g
l:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto Z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	gJ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[403])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dq == 0 {
		goto bs
	}
	gL = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	s = gL
bt:
	dr = 701
	if s == 0 {
		dF = dr
		goto X
	}
	ds = m.Env.PyObject_Size(m, g)
	a = m.M
	if ds != -1 {
		goto bu
	}
	d = s
	e = g
	f = dr
	goto a
bv:
	an = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	ck = 0
	cl = 699
	if an != 0 {
		goto bw
	}
	d = ck
	e = 0
	f = cl
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(v))) = b9 + 1
	cj = 0
	a0 = v
	a1 = cj
	ao = cj
	goto u
m:
	fL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[400])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cd == 0 {
		goto by
	}
	fN = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	A = fN
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A != 0 {
		goto bA
	}
	U = 0
	V = 694
	goto c
E:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto m
aU:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aa
	}
	ft = m.G11
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bM, fu)
	a = m.M
	if fv != 0 {
		goto bB
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	eC = bN
	goto J
aa:
	aV = Fn11122(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	if aV == 0 {
		goto F
	}
	x = aV
	goto aW
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aX:
	fz = m.Env.PyObject_GetAttr(m, x, bO)
	a = m.M
	y = fz
	goto aY
aZ:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto bC
	}
	fC = m.G11
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, bX, fD)
	a = m.M
	if fE == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	bY = Fn11122(m, aW)
	a = m.M
	if bY == 0 {
		goto K
	}
	p = bY
	goto I
a0:
	fI = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	z = fI
	goto a1
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto ab
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	aX = 0
	b3 = Fn11229(m, j, z)
	a = m.M
	if b3 < aX {
		d = aX
		e = aX
		f = aT
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto ac
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto ad
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b7
	if b7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if b3 != 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fJ = m.G20
	if b8 == fJ {
		goto bD
	}
	fK = m.G21
	if b8 != fK {
		goto bv
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b9 <= 1073741823 {
		goto bx
	}
	a0 = v
	a1 = 0
	ao = 0
	goto u
by:
	fO = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	A = fO
	goto bz
bA:
	ce = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[391])))
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[404])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fP, aY, fQ)
	a = m.M
	if ab == 0 {
		goto bE
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	H = ab
	goto N
bE:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto ae
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cg, fS)
	a = m.M
	if fT != 0 {
		goto bG
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = ch
bH:
	d = ci
	e = 0
	f = 694
	goto a
ae:
	aZ = Fn11122(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		H = aZ
		goto N
	}
	ci = 0
	goto bH
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bw:
	cm = 0
	fU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	if cn == cm {
		d = ck
		e = cm
		f = cl
		goto a
	}
	a0 = an
	a1 = -1
	ao = cn
	goto u
bI:
	d = 0
	e = g
	f = dF
	goto a
k:
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto af
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	a6 = f1
bJ:
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	if C == 0 {
		goto bK
	}
	f2 = m.G5
	if C != f2 {
		goto bL
	}
bK:
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if cw != 0 {
		a6 = cw
		goto bJ
	}
	a7 = 0
	ap = a7
	aq = a7
	ar = a7
bM:
	f4 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[390])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cA == 0 {
		goto bN
	}
	f6 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	D = f6
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	ad = 704
	if D != 0 {
		goto bP
	}
	F = ad
	O = 0
e:
	Fn11094(m, O)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	gj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11094(m, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	gk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11094(m, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	gl = m.G11
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = Fn11105(m, ac, gm)
	a = m.M
	if gn == as {
		dd = F
		goto ag
	}
	cV = m.G1
	Fn11106(m, cV+93122, F, cV+2272)
	a = m.M
	Fn11107(m, ac, b+108, b+100, b+104)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cW + 1
bQ:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	cY = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	at = m.Env.PyObject_VectorcallMethod(m, gq, b+64, int32(-2147483645), int32(0))
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto ah
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if at == 0 {
		goto bS
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto ai
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn11094(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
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
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	gs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11094(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	Fn11108(m, ac, aq, ap, ar)
	a = m.M
bT:
	c8 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < c9 {
		W = c8
		X = q
		goto y
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = c9 + 1
	W = da
	X = q
	goto y
bl:
	cs = m.T0[ao].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if cs != 0 {
		g = cs
		de = B
		goto bn
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto k
	}
	fY = m.G22
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = Fn11174(m, ct, fZ)
	a = m.M
	if f0 != 0 {
		goto bU
	}
	d = 0
	e = q
	f = 699
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr + 1
	a5 = a4
	goto W
bm:
	if co <= B {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+B<<2+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cq {
		a5 = a3
		goto W
	}
	a4 = a3
	cr = cq
	goto V
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bL:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cx + 1
bV:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cy {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cy + 1
bW:
	f3 = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	ap = C
	aq = a8
	ar = f3
	goto bM
bN:
	f7 = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	D = f7
	goto bO
ag:
	Fn11108(m, ac, aq, ap, ar)
	a = m.M
	ex = q
	ey = dd
	goto M
bS:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn11259(m, au, b+84, b+80, b+76)
	a = m.M
	Fn11107(m, au, b+96, b+92, b+88)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto al
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11108(m, au, gt, gu, gv)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11175(m, au, gw, gx, gy)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	dd = 708
	goto ag
bP:
	cB = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[391])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[392])))
	f9 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f8, a9, f9)
	a = m.M
	if ae == 0 {
		goto bX
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cC + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	E = ae
bZ:
	gd = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[406])))
	ge = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cG == 0 {
		goto b0
	}
	gf = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, E, cF)
	a = m.M
	u = gf
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		goto b2
	}
	F = ad
	O = 0
	goto e
bX:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto am
	}
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cD, gb)
	a = m.M
	if gc != 0 {
		goto b3
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	F = ad
	O = cE
	goto e
am:
	ba = Fn11122(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	if ba != 0 {
		E = ba
		goto bZ
	}
	F = ad
	O = 0
	goto e
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
b0:
	gg = m.Env.PyObject_GetAttr(m, E, cF)
	a = m.M
	u = gg
	goto b1
b2:
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cH {
		goto an
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cI
	if cI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = Fn11229(m, D, u)
	a = m.M
	if cK < cJ {
		F = ad
		O = u
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto ao
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		goto ap
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cP
	if cK == cP {
		goto aq
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ + 1
b4:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, gi, b+64, int32(-2147483647), bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto ar
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if af != 0 {
		goto b5
	}
	F = 705
	O = bb
	goto e
aq:
	Fn11094(m, aq)
	a = m.M
	Fn11094(m, ap)
	a = m.M
	Fn11094(m, ar)
	a = m.M
	goto bT
b5:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto as
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aq
bo:
	gC = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	h = gC
	goto bp
X:
	goto bI
bq:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aw = m.Env.PyObject_VectorcallMethod(m, gI, b+64, int32(-2147483646), int32(0))
	a = m.M
	if aw != 0 {
		goto b6
	}
	d = h
	e = g
	f = bc
	goto a
Y:
	gG = m.Env.PyList_Append(m, h, g)
	a = m.M
	if 0 <= gG {
		goto l
	}
	d = h
	e = g
	f = bc
	goto a
b6:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto l
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto l
bs:
	gM = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	s = gM
	goto bt
bu:
	Q = m.Env.PyLong_FromSsize_t(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if Q == 0 {
		aB = s
		aC = g
		aD = 701
		goto aS
	}
	G = Fn11217(m, s, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	dt = 701
	if G == 0 {
		d = s
		e = g
		f = dt
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto at
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	dw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dw {
		goto au
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dx
	if dx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dy
	gN = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[403])))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if dA == dy {
		goto b7
	}
	gP = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, G)
	a = m.M
	dB = gP
b8:
	dC = 0
	if dC <= dB {
		goto b9
	}
	d = dC
	e = g
	f = dt
	goto a
b7:
	gQ = m.Env.PyObject_SetAttr(m, c, dz, G)
	a = m.M
	dB = gQ
	goto b8
b9:
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = g
	r = gR
	B = de
	goto bk
a3:
	gV = m.Env.PyObject_GetAttr(m, H, dG)
	a = m.M
	I = gV
	goto a4
a5:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aw
	}
	gY = m.G11
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, dT, gZ)
	a = m.M
	if g0 != 0 {
		goto ca
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	dV = dU
cb:
	d = dV
	e = 0
	f = 695
	goto a
aw:
	bf = Fn11122(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	if bf != 0 {
		J = bf
		goto a7
	}
	dV = 0
	goto cb
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
a8:
	g4 = m.Env.PyObject_GetAttr(m, J, dW)
	a = m.M
	n = g4
	goto a9
ba:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d2 + 1
cc:
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d3 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d4 {
		goto ax
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d5
	if d5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	d6 = b + 64
	R = ax
	ah = ay
	d7 = 2
	goto bb
bc:
	hc = m.Env.PyObject_GetAttr(m, c, ef)
	a = m.M
	i = hc
	goto bd
f:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	if K == 0 {
		d = i
		e = bh
		f = bi
		goto a
	}
	T = K
	goto bh
ce:
	el = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ej != 0 {
		goto cf
	}
	em = el
cg:
	hn = m.Env.PyLong_FromLong(m, em+1)
	a = m.M
	K = hn
	goto f
be:
	hk = m.G35
	if eh != hk {
		goto ch
	}
	hy = *(*float64)(unsafe.Add(a, uint32(i)+8))
	hl = m.Env.PyFloat_FromDouble(m, base.F64_add(hy, float64(1)))
	a = m.M
	K = hl
	goto f
bf:
	ej = bj & 2
	ek = int32(uint32(bj) >> 3)
	if ek == 1 {
		goto ce
	}
	if ek != 2 {
		goto ci
	}
	hw = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	eY = hw<<30 | hx
	if ej != 0 {
		goto cj
	}
	eZ = eY
ck:
	hf = m.Env.PyLong_FromLongLong(m, eZ+1)
	a = m.M
	K = hf
	goto f
ci:
	hg = m.G36
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+48))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, i, S)
	a = m.M
	K = hj
	goto f
cj:
	eZ = 0 - eY
	goto ck
ch:
	hm = m.Env.PyNumber_InPlaceAdd(m, i, S)
	a = m.M
	K = hm
	goto f
cf:
	em = 0 - el
	goto cg
bi:
	hr = m.Env.PyObject_SetAttr(m, c, ep, T)
	a = m.M
	er = hr
	goto bj
}
func Fn13406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eO, b, br, eP, an, bs, aQ, bt, aR, bu, eQ, bv, eR, aS, bw, aT int32
	var bx, ao, eS, eT, eU, eV, by, eW, bz, aU, aV, bA, eX, bB, bC, aW int32
	var N, O, eY, eZ, e0, e1, bD, f, j, aX, e2, bE, e3, bF, e4, e5 int32
	var u, e6, e7, bG, bH, E, e8, bI, bJ, e9, fa, fb, fc, bK, c, fd int32
	var bL, bM, F, bN, bO, bP, ap, fe, G, bQ, ff, aq, aY, bR, bS, bT int32
	var bU, V, P, bV, bW, bX, H, bY, bZ, b0, b1, b2, fg, b3, b4, b5 int32
	var b6, b7, ar, as, W, fh, aZ, I, fi, b8, a0, b9, a1, ca, fj, A int32
	var k, l, fk, cb, fl, cc, fm, fn, d, B, cd, fo, a2, fp, X, ce int32
	var cf, fq, fr, fs, a3, Y, cg, ch, ci, cj, ck, ft, a4, fu, Z, cl int32
	var cm, fv, fw, fx, a5, aa, cn, co, cp, cq, cr, fy, a6, fz, ab, cs int32
	var ct, fA, fB, fC, a7, ac, cu, cv, cw, cx, cy, cz, fD, cA, fE, cB int32
	var fF, fG, e, a8, fH, fI, cC, at, cD, fJ, fK, fL, fM, cE, au, cF int32
	var cG, cH, cI, fN, cJ, fO, cK, av, cL, cM, cN, cO, cP, cQ, fP, cR int32
	var fQ, cS, fR, cT, cU, cV, cW, cX, cY, cZ, c0, fS, c1, fT, c2, fU int32
	var n, h, fV, fW, c3, a9, ba, bb, ad, v, c4, c5, c6, c7, fX, fY int32
	var fZ, f0, f1, bc, c8, c9, f2, bd, f3, f4, f5, da, f6, f7, f8, f9 int32
	var Q, db, dc, ga, dd, de, gb, gc, df, gd, ge, gf, gg, R, dg, dh int32
	var gh, di, gi, dj, gj, gk, gl, gm, gn, be, bf, dk, dl, gp, dm, gq int32
	var aw, ax, ae, gr, bg, J, gs, dn, bh, do, bi, dp, gt, K, g, i int32
	var dq, gu, gv, ay, az, dr, ds, dt, du, S, dv, af, dw, T, dx, dy int32
	var dz, dA, gw, dB, dC, dD, dE, dF, dG, dH, dI, dJ, w, gx, dK, gy int32
	var aA, aB, L, C, gz, dL, gA, gB, gC, gD, gE, bj, gF, dM, bk, dN int32
	var gG, dO, bl, dP, gH, gI, bm, gJ, bn, gK, bo, gL, ag, dQ, dR, gM int32
	var gN, gO, gP, gQ, dS, x, gR, dT, gS, dU, gT, gU, y, gV, dV, dW int32
	var dX, gW, gX, bp, bq, dY, dZ, d0, d1, U, ah, d2, d3, gY, gZ, aC int32
	var d4, d5, d6, d7, g0, d8, d9, aD, ea, eb, aE, ec, ed, aF, ee, ef int32
	var eg, aG, eh, ei, ej, ek, el, em, en, eo, ep, o, p, q, eq, aH int32
	var er, es, et, eu, ev, ew, ai, r, s, t, aI, ex, ey, aj, D, ak int32
	var aJ, ez, eA, aK, eB, eC, eD, eE, g1, z, aL, eF, eG, aM, eH, eI int32
	var al, aN, g2, g3, g4, aO, eJ, eK, aP, eL, eM, eN, am int32
	var g5 int64
	_, _ = eU, g4
	eO = m.G0
	b = eO - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	br = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	g5 = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g5
	if l3 == 0 {
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto T
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto U
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 60306
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 30434
	eS = m.G10
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, ao+123345, b)
	a = m.M
h:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto q
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eL {
		goto q
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eM
	if eM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	eN = m.G1
	Fn13203(m, eN+60274, 403, eN+2568)
	a = m.M
	am = 0
i:
	m.G0 = b + 96
	return am
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO == 0 {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eJ {
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eK
	if eK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 60306
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 30434
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, aN+123345, b+32)
	a = m.M
	goto g
aF:
	al = N + 2
	goto e
aG:
	al = N + 3
	goto e
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	e2 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[410])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bF == aX {
		goto aH
	}
	e4 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, j, bE)
	a = m.M
	u = e4
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	e6 = m.G1
	if u != 0 {
		goto aJ
	}
	aj = 415
	D = 0
	ak = e6 + 2568
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == 0 {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		goto r
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK == 0 {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		goto s
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if D == 0 {
		goto t
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto t
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	g1 = m.G1
	Fn13203(m, g1+60274, aj, ak)
	a = m.M
	z = 0
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eG
	if eG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		am = z
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eH {
		am = z
		goto i
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eI
	if eI != 0 {
		am = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	am = z
	goto i
V:
	bz = (2 - l2) & 3
	if bz == 0 {
		aW = l2
		goto aK
	}
	aU = l2
	aV = b + 64 + l2<<2
	bA = bz
aL:
	eX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eX == 0 {
		al = aU
		goto e
	}
	bB = aU + 1
	bC = bA + -1
	if bC != 0 {
		aU = bB
		aV = aV + 4
		bA = bC
		goto aL
	}
	aW = bB
aK:
	if uint32(l2+1) < 3 {
		goto j
	}
	N = aW
	O = b + 64 + aW<<2
aM:
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if eY == 0 {
		al = N
		goto e
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if eZ != 0 {
		goto aN
	}
	al = N + 1
	goto e
aC:
	eV = m.G1
	by = 0
	eW = Fn13324(m, l3, bs, b+72, b+64, l2, an, eV+60306, by)
	a = m.M
	if eW < by {
		goto g
	}
	goto V
T:
	if l2 != 2 {
		goto aE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bw {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bw + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bx {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bx + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto j
U:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bu {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bu + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	eQ = m.G1
	bv = 0
	eR = Fn13324(m, l3, bs, b+72, b+64, l2, an, eQ+60306, bv)
	a = m.M
	if eR < bv {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto V
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bt {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bt + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	goto U
aN:
	e0 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if e0 == 0 {
		goto aF
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if e1 == 0 {
		goto aG
	}
	bD = N + 4
	if bD != 2 {
		N = bD
		O = O + 16
		goto aM
	}
	goto j
aH:
	e5 = m.Env.PyObject_GetAttr(m, j, bE)
	a = m.M
	u = e5
	goto aI
aJ:
	e7 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[411])))
	E = m.Env.X_PyType_Lookup(m, bG, bH)
	a = m.M
	if E == 0 {
		goto aS
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e8)+136))
	if bI != 0 {
		goto aT
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		c = E
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ + 1
	c = E
W:
	fd = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[412])))
	F = m.Env.X_PyType_Lookup(m, bL, bM)
	a = m.M
	if F == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+136))
	if bO != 0 {
		goto aV
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bP + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = F
	bQ = bN
aX:
	ff = m.G43
	if bQ == ff {
		goto aY
	}
	V = G
	P = 0
	bV = -2147483648
	bW = b + 76
aZ:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	H = Fn13193(m, V, bW, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if P == bX {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	fg = m.G1
	if H == b2 {
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	b7 = b + 76
	if H != 0 {
		goto a0
	}
	ar = 415
a1:
	if H != 0 {
		goto a2
	}
	as = fg + 2568
a3:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aZ = fh
a4:
	I = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if I == 0 {
		goto a5
	}
	fi = m.G5
	if I != fi {
		goto a6
	}
a5:
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if b8 != 0 {
		aZ = b8
		goto a4
	}
	a0 = 0
	A = a0
	k = a0
	l = a0
a7:
	fk = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[413])))
	fl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cc == 0 {
		goto a8
	}
	fm = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, j, cb)
	a = m.M
	d = fm
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	B = 416
	if d != 0 {
		goto ba
	}
	n = 0
	h = B
a:
	Fn13174(m, n)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn13174(m, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn13174(m, fW)
	a = m.M
	c3 = m.G1
	Fn13203(m, c3+60274, h, c3+2568)
	a = m.M
	Fn13334(m, W, b+92, b+88, b+84)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	ad = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if ad == 0 {
		goto x
	}
	v = Fn13200(m, c, ad)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	if v == 0 {
		goto x
	}
	fX = m.G31
	if v == fX {
		goto ac
	}
	fY = m.G30
	if v == fY {
		goto ac
	}
	fZ = m.G5
	if v != fZ {
		goto bb
	}
ac:
	f0 = m.G31
	bc = base.B2i32(v == f0)
bc:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if bc < 0 {
		goto x
	}
	if bc != 0 {
		goto bd
	}
	f2 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, f2, a9, ba, bb)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
x:
	Fn13335(m, W, k, A, l)
	a = m.M
	f3 = m.G1
	ai = f3 + 2568
l:
	r = 415
	s = 0
	t = ai
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI == 0 {
		aj = r
		D = s
		ak = t
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		aj = r
		D = s
		ak = t
		goto k
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		aj = r
		D = s
		ak = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aj = r
	D = s
	ak = t
	goto k
aT:
	fc = m.G1
	bK = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, E, u, bG)
	a = m.M
	if bK != 0 {
		c = bK
		goto W
	}
	ai = fc + 2568
	goto l
aS:
	e9 = m.G4
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	m.Env.PyErr_SetObject(m, fa, bH)
	a = m.M
	fb = m.G1
	ai = fb + 2568
	goto l
b:
	eq = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = K
	if aH == 0 {
		goto y
	}
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < er {
		goto y
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = es
	if es != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		goto z
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eu
	if eu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if i == 0 {
		r = o
		s = p
		t = q
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ev {
		r = o
		s = p
		t = q
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ew
	if ew != 0 {
		r = o
		s = p
		t = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = o
	s = p
	t = q
	goto c
d:
	en = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < eo {
		z = en
		goto f
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = eo + 1
	z = ep
	goto f
A:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
m:
	bn = m.G1
	Fn13203(m, bn+60274, aA, aB)
	a = m.M
	Fn13334(m, ae, b+84, b+92, b+88)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[414])))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[415])))
	gL = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bo, gL)
	a = m.M
	if ag == 0 {
		goto be
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dQ {
		x = ag
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dQ + 1
	x = ag
ae:
	gR = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[416])))
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dU == 0 {
		goto bf
	}
	gT = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, x, dT)
	a = m.M
	y = gT
bg:
	gV = m.G1
	dV = 422
	if y != 0 {
		goto bh
	}
	o = dV
	p = x
	q = gV + 2568
	goto b
bi:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	gJ = m.G1
	r = bf
	s = be
	t = gJ + 2568
	goto c
n:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bg = gr
bj:
	J = *(*int32)(unsafe.Add(a, uint32(bg)))
	if J == 0 {
		goto bk
	}
	gs = m.G5
	if J != gs {
		goto bl
	}
bk:
	dn = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if dn != 0 {
		bg = dn
		goto bj
	}
	bh = 0
	K = bh
	g = bh
	i = bh
bm:
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dq {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dq + 1
bn:
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G43
	if gu == gv {
		goto bo
	}
	S = 0
	dv = -2147483647
	af = f
	dw = b7
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = Fn13193(m, af, dw, dv)
	a = m.M
	if S == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dx {
		goto B
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dy
	if dy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	gw = m.G1
	if T == 0 {
		goto bq
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if g == 0 {
		goto C
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dD {
		goto C
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	if dE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if K == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if i == 0 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto d
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI == 0 {
		goto A
	}
	goto d
bd:
	Fn13174(m, a9)
	a = m.M
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	Fn13174(m, ba)
	a = m.M
	Fn13174(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
	Fn13335(m, W, k, A, l)
	a = m.M
	gq = m.G1
	aw = h
	ax = gq + 2568
	goto n
w:
	gn = m.G1
	be = 0
	bf = 415
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto br
	}
	r = bf
	s = be
	t = gn + 2568
	goto c
aU:
	gl = m.G4
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	m.Env.PyErr_SetObject(m, gm, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto w
aV:
	ap = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, F, u, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	if ap == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = ap
	bQ = fe
	goto aX
aY:
	aq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bR + 1
bs:
	bS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bS {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bS + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto ah
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	V = aq
	P = aY
	bV = 1
	bW = b + 72
	goto aZ
a0:
	ar = 0
	goto a1
a2:
	as = 0
	goto a3
a6:
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b9 + 1
bu:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ca {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ca + 1
bv:
	fj = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	A = I
	k = a1
	l = fj
	goto a7
a8:
	fn = m.Env.PyObject_GetAttr(m, j, cb)
	a = m.M
	d = fn
	goto a9
E:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	gh = m.G1
	if R != 0 {
		goto bw
	}
	ai = gh + 2568
	goto l
bx:
	gb = m.G1
	gc = m.Env.Py_EnterRecursiveCall(m, gb+19374)
	a = m.M
	if gc != 0 {
		goto aj
	}
	df = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, c, cR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if df != 0 {
		R = df
		goto E
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		goto aj
	}
	ge = m.G1
	gf = m.G12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+55649)
	a = m.M
aj:
	R = 0
	goto E
F:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	ga = m.G1
	if Q != 0 {
		goto by
	}
	ai = ga + 2568
	goto l
bz:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+19374)
	a = m.M
	if f5 != 0 {
		goto al
	}
	da = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, c, c1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if da != 0 {
		Q = da
		goto F
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto al
	}
	f7 = m.G1
	f8 = m.G12
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+55649)
	a = m.M
al:
	Q = 0
	goto F
ba:
	cd = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[414])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[417])))
	fp = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a2, fp)
	a = m.M
	if X == 0 {
		goto bA
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ce + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	Y = X
bC:
	cg = Fn13358(m, d, Y)
	a = m.M
	if cg < 0 {
		n = d
		h = B
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		goto am
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci
	if ci != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	if cg == cj {
		goto an
	}
	ck = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[414])))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[418])))
	fu = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a4, fu)
	a = m.M
	if Z == 0 {
		goto bD
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = Z
bF:
	cn = Fn13358(m, d, aa)
	a = m.M
	if cn < 0 {
		n = d
		h = B
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto ao
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	if cn == cq {
		goto an
	}
	cr = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[414])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[419])))
	fz = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a6, fz)
	a = m.M
	if ab == 0 {
		goto bG
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = ab
bI:
	cu = Fn13358(m, d, ac)
	a = m.M
	if cu < 0 {
		n = d
		h = B
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto ap
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto aq
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cz
	if cu == cz {
		goto ar
	}
	fD = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[420])))
	fE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cB == 0 {
		goto bJ
	}
	fF = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, j, cA)
	a = m.M
	e = fF
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	a8 = 417
	if e != 0 {
		goto bL
	}
	n = 0
	h = a8
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	n = d
	h = B
	goto a
bA:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bM
	}
	fq = m.G11
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cf, fr)
	a = m.M
	if fs == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	a3 = Fn13206(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	if a3 == 0 {
		n = d
		h = B
		goto a
	}
	Y = a3
	goto bC
ar:
	if k == 0 {
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto H
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if A == 0 {
		goto I
	}
	cX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	fS = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[421])))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if c2 != 0 {
		goto bz
	}
	fU = m.Env.PyObject_Call(m, c, c1, int32(0))
	a = m.M
	Q = fU
	goto F
an:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto as
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ar
bD:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bN
	}
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cm, fw)
	a = m.M
	if fx == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	a5 = Fn13206(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	if a5 == 0 {
		n = d
		h = B
		goto a
	}
	aa = a5
	goto bF
bG:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bO
	}
	fA = m.G11
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ct, fB)
	a = m.M
	if fC == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	a7 = Fn13206(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	if a7 == 0 {
		n = d
		h = B
		goto a
	}
	ac = a7
	goto bI
bJ:
	fG = m.Env.PyObject_GetAttr(m, j, cA)
	a = m.M
	e = fG
	goto bK
bL:
	fH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = m.G20
	if fH != fI {
		goto bP
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cC <= at {
		goto at
	}
	if at <= cC>>1 {
		goto at
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cD + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fJ+at<<2))) = f
o:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto au
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fN = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < cJ {
		goto bR
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = cJ + 1
bR:
	cK = *(*int32)(unsafe.Add(a, uint32(W)+92))
	av = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = A
	if av == 0 {
		goto K
	}
	cL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	if k == 0 {
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if l == 0 {
		goto M
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto M
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	fP = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[421])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if cS != 0 {
		goto bx
	}
	fR = m.Env.PyObject_Call(m, c, cR, int32(0))
	a = m.M
	R = fR
	goto E
bP:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	cE = 0
	au = m.Env.PyObject_VectorcallMethod(m, fM, b+72, int32(-2147483646), cE)
	a = m.M
	if au == cE {
		n = e
		h = a8
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto o
at:
	fK = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= fK {
		goto o
	}
	n = e
	h = a8
	goto a
bb:
	f1 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bc = f1
	goto bc
by:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(dd <= 1073741823) {
		aw = ar
		ax = as
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		aw = ar
		ax = as
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aw = ar
	ax = as
	goto n
bw:
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	gi = m.G5
	if 1073741823 < di {
		z = gi
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	gj = m.G5
	if dj != 0 {
		z = gj
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	gk = m.G5
	z = gk
	goto f
br:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	gp = m.G1
	if dl == 0 {
		goto bi
	}
	r = bf
	s = be
	t = gp + 2568
	goto c
bl:
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < do {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = do + 1
bS:
	bi = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dp {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dp + 1
bT:
	gt = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	g = bi
	i = gt
	goto bm
bo:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr + 1
bU:
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ds + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		goto av
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	if du != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	S = ay
	dv = 2
	af = az
	dw = b + 72
	goto bp
bq:
	dJ = 420
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	gx = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	gy = m.G11
	if dK == 0 {
		o = dJ
		p = w
		q = gx + 2568
		goto b
	}
	if T != 0 {
		goto bW
	}
	aA = 420
bX:
	if T != 0 {
		goto bY
	}
	aB = gw + 2568
bZ:
	L = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	C = *(*int32)(unsafe.Add(a, uint32(gy)))
	if L == C {
		goto m
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gz)+84))
	if dL&67108864 == 0 {
		goto b0
	}
	gA = Fn13392(m, L, C)
	a = m.M
	bm = gA
aw:
	if bm != 0 {
		goto m
	}
	o = aA
	p = w
	q = aB
	goto b
bW:
	aA = aw
	goto bX
bY:
	aB = ax
	goto bZ
b0:
	gB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+84))
	if -1 < gC {
		goto p
	}
	if -1 < dL {
		goto p
	}
	gD = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gD&1073741824 == 0 {
		goto p
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gE&64 == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bj == 0 {
		goto b1
	}
	gF = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if 1 <= dM {
		goto b2
	}
	o = dJ
	p = w
	q = gF + 2568
	goto b
p:
	gI = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bm = gI
	goto aw
b1:
	bl = L
b3:
	if bl == 0 {
		goto b4
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if dP == C {
		goto m
	}
	bl = dP
	goto b3
b2:
	bk = bj + 16
	dN = dM
b5:
	gG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gG == C {
		goto m
	}
	dO = dN + -1
	if dO != 0 {
		bk = bk + 4
		dN = dO
		goto b5
	}
	o = aA
	p = w
	q = aB
	goto b
b4:
	gH = m.G14
	bm = base.B2i32(C == gH)
	goto aw
be:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto ax
	}
	gM = m.G1
	gN = m.G11
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dR, gO)
	a = m.M
	if gP != 0 {
		goto b6
	}
	o = 422
	p = w
	q = gM + 2568
	goto b
ax:
	gQ = m.G1
	dS = Fn13206(m, bo)
	a = m.M
	if dS != 0 {
		x = dS
		goto ae
	}
	o = 422
	p = w
	q = gQ + 2568
	goto b
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bf:
	gU = m.Env.PyObject_GetAttr(m, x, dT)
	a = m.M
	y = gU
	goto bg
bh:
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dW {
		goto ay
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dX
	if dX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gX = m.G43
	if gW == gX {
		goto b7
	}
	U = 0
	ah = y
	d2 = -2147483646
	d3 = b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gZ
	aC = Fn13193(m, ah, d3, d2)
	a = m.M
	if U == 0 {
		goto N
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d4 {
		goto N
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d5
	if d5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d6 {
		goto az
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7
	if d7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	g0 = m.G1
	if aC != 0 {
		goto b9
	}
	o = dV
	p = 0
	q = g0 + 2568
	goto b
b7:
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dY + 1
ca:
	dZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dZ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dZ + 1
cb:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d0 {
		goto aA
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d1
	if d1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	U = bq
	ah = bp
	d2 = 3
	d3 = b + 72
	goto b8
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d8 {
		goto aB
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d9
	if d9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto O
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ea {
		goto O
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eb
	if eb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == 0 {
		goto P
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == 0 {
		goto Q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto Q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ef
	if ef != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	eg = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = K
	if aG == 0 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eh {
		goto R
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ei
	if ei != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if i == 0 {
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto d
	}
	goto A
	goto A
}
func Fn14100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, f9, b, c, ga, gb, cj, gc, gd, ge, gf, z, ck, gg, gh, gi int32
	var cl, cm, gj, gk, P, cn, co, cp, bB, gl, cq, cr, Q, gm, cs, ct int32
	var cu, A, gn, cv, cw, R, cx, cy, cz, a6, gp, S, cA, gq, a7, bC int32
	var cB, cC, cD, cE, ax, ah, cF, cG, cH, ai, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, bD, gr, a8, cQ, cR, bE, gs, cS, cT, bF, bG, a9, cU, d int32
	var bH, cV, cW, cX, gt, bI, T, gu, cY, bJ, cZ, bK, c0, gv, f, g int32
	var h, c1, c2, gw, bL, gx, ay, c3, c4, gy, gz, gA, c5, bM, az, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, gB, gC, c6, gD, bV, bW, bX, c7, c8 int32
	var c9, gE, gF, U, bY, da, db, gG, gH, dc, dd, gI, B, gJ, gK, de int32
	var gL, gM, gN, gO, p, df, gP, bZ, gQ, dg, gR, gS, dh, gT, gU, gV int32
	var gW, di, aA, dj, dk, gX, gY, ba, bb, dl, dm, dn, do, aB, dp, aj int32
	var dq, u, dr, ds, dt, du, dv, dw, C, gZ, dx, dy, V, g0, dz, dA int32
	var dB, q, g1, dC, dD, W, dE, dF, dG, bc, g2, X, dH, g3, bd, b0 int32
	var dI, dJ, dK, dL, aC, ak, dM, dN, dO, r, dP, dQ, dR, dS, dT, dU int32
	var dV, g4, b1, Y, g5, dW, b2, dX, b3, dY, g6, al, am, an, be, g7 int32
	var g8, dZ, d0, aD, d1, Z, aE, aF, D, aG, aH, aI, aJ, aK, aL, b4 int32
	var g9, d2, ha, b5, d3, b6, d4, d5, b7, b8, hb, d6, hc, hd, d7, d8 int32
	var he, hf, d9, aM, aN, ao, aO, aP, aQ, aR, aS, aT, b9, ca, ea, hg int32
	var hh, hi, aa, E, ap, F, G, H, s, ab, ac, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, hj, ek, hk, el, hl, aU, aV, bf, aW, aX, aY, ad int32
	var aZ, a0, bg, bh, hm, em, hn, ho, hp, a1, v, en, eo, ep, eq, hq int32
	var hr, hs, ht, hu, cb, er, es, hv, hw, hx, hy, cc, hz, hA, et, hB int32
	var hC, hD, hE, aq, eu, ev, ew, ex, hF, cd, hG, hH, I, J, K, L int32
	var ey, ez, eA, eB, eC, eD, i, e, j, k, l, bi, eE, eF, bj, eG int32
	var eH, eI, eJ, bk, eK, eL, eM, hI, hJ, hK, ar, hL, eN, hM, hN, hO int32
	var eO, hP, hQ, hR, hS, ae, eP, eQ, eR, eS, eT, eU, eV, hT, eW, hU int32
	var eX, hV, hW, t, a2, as, N, O, hX, hY, hZ, h0, h1, ce, eY, eZ int32
	var h2, h3, h4, h5, cf, at, w, x, e0, bl, e1, e2, e3, e4, bm, e5 int32
	var e6, bn, e7, e8, e9, bo, fa, fb, fc, bp, fd, fe, ff, bq, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, o, h6, fp, h7, fq, h8, h9, ia, fr int32
	var ib, ic, id, ie, af, fs, ft, fu, fv, fw, fx, fy, ig, br, fz, fA int32
	var cg, ch, fB, au, ag, fC, fD, ih, n, bs, fE, fF, bt, fG, fH, bu int32
	var fI, fJ, ii, fK, a3, bv, a4, ij, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, bw, fX, fY, ci, fZ, ik, a5, bx, f0, f1, il, f2 int32
	var f3, f4, f5, im, in, f6, f7, f8, by, av, aw int32
	var bz, bA int64
	_, _ = gi, gN
	y = 0
	f9 = m.G0
	b = f9 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ga {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	default:
		av = b
		aw = y
	}
e:
	m.G0 = av + 48
	return aw
S:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fW
	if bw == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
n:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fZ {
		a5 = ci
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fZ + 1
	ik = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = ik
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fU
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fN
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fQ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fP
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fO
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fV
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fL
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bx == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	il = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[424])))
	if f2 == 0 {
		goto aO
	}
	f3 = m.G1
	f4 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[424]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(f3+1001828+f4<<2+2924)))
	m.Env.X_Py_NewReference(m, f5)
	a = m.M
	by = f5
aP:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = a5
	m.Env.PyObject_GC_Track(m, by)
	a = m.M
	av = b
	aw = by
	goto e
i:
	ij = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	av = a4
	aw = ij
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(a3)+56)) = -1
	Fn13817(m, a3)
	a = m.M
	a4 = bv
	goto i
a:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bs == 0 {
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fE {
		goto p
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fF
	if fF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
p:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bt == 0 {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fG {
		goto q
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fH
	if fH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bu == 0 {
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fI {
		goto r
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fJ
	if fJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
r:
	ii = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ii == 0 {
		a3 = l0
		bv = b
		goto j
	}
	Fn14073(m, 1)
	a = m.M
	fK = m.G1
	Fn13806(m, fK+38976, n, fK+2798)
	a = m.M
	a3 = l0
	bv = b
	goto j
f:
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < fD {
		a3 = au
		bv = ag
		goto j
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = fD + 1
	a3 = au
	bv = ag
	goto j
T:
	if 1073741823 < ch {
		au = l0
		ag = b
		goto f
	}
	fB = ch + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = fB
	if fB != 0 {
		au = l0
		ag = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	au = l0
	ag = b
	goto f
c:
	if o == 0 {
		au = l0
		ag = b
		goto f
	}
	h6 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[425])))
	h7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(h7)+64))
	if fq != 0 {
		goto aQ
	}
	h8 = m.Env.PyObject_Call(m, o, fp, int32(0))
	a = m.M
	af = h8
U:
	fs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fs {
		goto V
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ft
	if ft != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	fu = 152
	if af == 0 {
		n = fu
		goto a
	}
	fv = Fn14083(m, l0, af, b+44)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	if fv == 1 {
		goto aR
	}
	if fv != 0 {
		n = fu
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(fy)))
	cg = fy
	ch = ig
	goto T
X:
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	o = fn
	goto c
aS:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bn == 0 {
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e7 {
		goto s
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e8
	if e8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e9
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bo == e9 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fa {
		goto t
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fb
	if fb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fc
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bp == fc {
		goto u
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fd {
		goto u
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fe
	if fe != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
u:
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = a2
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fg
	if bq == fg {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fh {
		goto v
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fi
	if fi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fj {
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fk
	if fk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if O == 0 {
		o = as
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fl {
		o = as
		goto c
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fm
	if fm != 0 {
		o = as
		goto c
	}
	fn = as
	fo = O
	goto X
d:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = at
	if bl == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e2
	if e2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if w == 0 {
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e3 {
		goto y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e4
	if e4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bm = 152
	if x == 0 {
		n = bm
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		n = bm
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		n = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = bm
	goto a
z:
	hX = m.G31
	if t == hX {
		goto Y
	}
	hY = m.G30
	if t == hY {
		goto Y
	}
	hZ = m.G5
	if t != hZ {
		goto aT
	}
Y:
	h0 = m.G31
	ce = base.B2i32(t == h0)
aU:
	eY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eY {
		goto Z
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eZ
	if eZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	if ce < 0 {
		at = a2
		w = N
		x = O
		goto d
	}
	if ce != 0 {
		goto aS
	}
	h2 = m.Env.PyThreadState_Get(m)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn13834(m, h2, h3, h4, h5)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf
	at = a2
	w = N
	x = O
	goto d
b:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bi == 0 {
		goto A
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eE {
		goto A
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eF
	if eF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bj == 0 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eG {
		goto B
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eH
	if eH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	if l == 0 {
		goto C
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eI {
		goto C
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eJ
	if eJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bk == 0 {
		goto D
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eK {
		goto D
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eL
	if eL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	eM = m.G1
	Fn13806(m, eM+38887, 153, eM+2798)
	a = m.M
	Fn14074(m, l1, b+32, b+40, b+36)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hK
	ar = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if ar == 0 {
		at = i
		w = j
		x = k
		goto d
	}
	hL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(hL)+64))
	if eN != 0 {
		goto aV
	}
	hM = m.Env.PyObject_Call(m, e, ar, int32(0))
	a = m.M
	ae = hM
aa:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		goto ab
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	if ae == 0 {
		at = i
		w = j
		x = k
		goto d
	}
	eT = Fn14083(m, l0, ae, b+44)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto ad
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	if eT == 1 {
		goto aW
	}
	if eT != 0 {
		at = i
		w = j
		x = k
		goto d
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eW
	t = hT
	a2 = i
	as = eW
	N = j
	O = k
	goto z
g:
	if K == 0 {
		goto E
	}
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto E
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ez
	if ez != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if I == 0 {
		goto F
	}
	eA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eA {
		goto F
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eB
	if eB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if L == 0 {
		o = J
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		o = J
		goto c
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD == 0 {
		fn = J
		fo = L
		goto X
	}
	o = J
	goto c
aX:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn13761(m, hF)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd
	hG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn13761(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	hH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn13761(m, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	Fn14086(m, l1, aZ, aU, a0)
	a = m.M
	I = aV
	J = aW
	K = aX
	L = aY
	goto g
G:
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if aq != 0 {
		goto aY
	}
	i = E
	e = F
	j = G
	k = H
	l = 0
	goto b
aZ:
	hz = m.G1
	hA = m.Env.Py_EnterRecursiveCall(m, hz+19374)
	a = m.M
	if hA != 0 {
		goto af
	}
	et = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, s, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if et != 0 {
		aq = et
		goto G
	}
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		goto af
	}
	hC = m.G1
	hD = m.G12
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetString(m, hE, hC+55649)
	a = m.M
af:
	aq = 0
	goto G
k:
	bh = 0
	Fn13761(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	Fn13761(m, bf)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn13761(m, hm)
	a = m.M
	em = m.G1
	Fn13806(m, em+38887, bg, em+2798)
	a = m.M
	Fn14074(m, l1, b+36, b+40, b+32)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hp
	a1 = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if a1 == bh {
		goto H
	}
	v = Fn13843(m, ad, a1, 0)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < en {
		goto ag
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eo
	if eo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	ep = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ep {
		goto ah
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eq
	if eq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ah:
	if v == 0 {
		goto H
	}
	hq = m.G31
	if v == hq {
		goto ai
	}
	hr = m.G30
	if v == hr {
		goto ai
	}
	hs = m.G5
	if v != hs {
		goto a0
	}
ai:
	ht = m.G31
	cb = base.B2i32(v == ht)
a1:
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto aj
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	if cb < 0 {
		goto H
	}
	if cb != 0 {
		goto aX
	}
	hv = m.Env.PyThreadState_Get(m)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn13834(m, hv, hw, hx, hy)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
H:
	Fn14086(m, l1, aZ, aU, a0)
	a = m.M
	i = aV
	e = aW
	j = aX
	k = aY
	l = bh
	goto b
l:
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eb {
		goto ak
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	if ec != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ak:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed
	if ab == ed {
		goto I
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ee {
		goto I
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ef
	if ef != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	if aa == 0 {
		goto J
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eg {
		goto J
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eh
	if eh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	if ac == 0 {
		goto K
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ei {
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ej
	if ej != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	if s == 0 {
		I = E
		J = F
		K = G
		L = H
		goto g
	}
	hj = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[425])))
	hk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hk)+64))
	if el != 0 {
		goto aZ
	}
	hl = m.Env.PyObject_Call(m, s, ek, int32(0))
	a = m.M
	aq = hl
	goto G
al:
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	if ca != 0 {
		fL = d9
		fM = aM
		fN = aN
		fO = ao
		fP = aO
		fQ = aP
		fR = aQ
		fS = aR
		fT = aS
		fU = aT
		fV = b9
		fW = ca
		goto S
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		aa = aM
		E = aN
		ap = ao
		F = aO
		G = aP
		H = aQ
		s = aR
		ab = aS
		ac = aT
		goto l
	}
	hg = m.G22
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = Fn13840(m, ea, hh)
	a = m.M
	if hi != 0 {
		goto a2
	}
	aU = aM
	aV = aN
	bf = ao
	aW = aO
	aX = aP
	aY = aQ
	ad = aR
	aZ = aS
	a0 = aT
	bg = 154
	goto k
a3:
	he = m.G4
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetObject(m, hf, dy)
	a = m.M
	i = f
	e = d
	j = g
	k = h
	l = C
	goto b
L:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		i = f
		e = d
		j = g
		k = h
		l = C
		goto b
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		i = f
		e = d
		j = g
		k = h
		l = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = f
	e = d
	j = g
	k = h
	l = C
	goto b
a4:
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.PyErr_SetObject(m, hd, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto L
a5:
	hb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hb)+112))
	if d6 != 0 {
		d9 = -1
		aM = al
		aN = f
		ao = aD
		aO = d
		aP = g
		aQ = h
		aR = q
		aS = am
		aT = an
		b9 = d6
		goto al
	}
	aU = al
	aV = f
	bf = aD
	aW = d
	aX = g
	aY = h
	ad = q
	aZ = am
	a0 = an
	bg = d1
	goto k
M:
	g9 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if b4 != g9 {
		goto a6
	}
	if d2 <= Z {
		aa = aE
		E = aF
		ap = D
		F = aG
		G = aH
		H = aI
		s = aJ
		ab = aK
		ac = aL
		goto l
	}
	ha = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(ha+Z<<2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if d3 < 1073741824 {
		d5 = d3
		b7 = b5
		goto am
	}
	b8 = b5
an:
	fL = Z + 1
	fM = aE
	fN = aF
	fO = D
	fP = aG
	fQ = aH
	fR = aI
	fS = aJ
	fT = aK
	fU = aL
	fV = 0
	fW = b8
	goto S
ao:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	if gK != 0 {
		goto a7
	}
	de = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = de + 92251
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, de+76954, b+16)
	a = m.M
	i = f
	e = d
	j = g
	k = h
	l = 0
	goto b
a8:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if dd != 0 {
		d9 = dc
		aM = bU
		aN = bQ
		ao = az
		aO = bO
		aP = bN
		aQ = bP
		aR = bS
		aS = bR
		aT = bT
		b9 = dd
		goto al
	}
	gI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Z = dc
	aE = bU
	aF = bQ
	D = az
	aG = bO
	aH = bN
	aI = bP
	aJ = bS
	aK = bR
	aL = bT
	b4 = gI
	goto M
a9:
	gG = m.G4
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	m.Env.PyErr_SetObject(m, gH, cr)
	a = m.M
	n = bB
	goto a
h:
	bY = 152
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		n = bY
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		n = bY
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = bY
	goto a
ba:
	gE = m.G4
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	m.Env.PyErr_SetObject(m, gF, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	U = A
	goto h
aM:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto bb
	}
	n = 152
	goto a
aL:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bA
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bA
	bV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bA
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gD
	if l2 == 0 {
		at = bV
		w = bW
		x = bX
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c7 {
		t = l2
		a2 = bV
		as = c6
		N = bW
		O = bX
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c7 + 1
	t = l2
	a2 = bV
	as = c6
	N = bW
	O = bX
	goto z
aK:
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bz
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bz
	bR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bz
	bT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if l2 != 0 {
		goto a8
	}
	aU = bU
	aV = bQ
	bf = az
	aW = bO
	aX = bN
	aY = bP
	ad = bS
	aZ = bR
	a0 = bT
	bg = 155
	goto k
m:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	cX = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bI = gt
bc:
	T = *(*int32)(unsafe.Add(a, uint32(bI)))
	if T == 0 {
		goto bd
	}
	gu = m.G5
	if T != gu {
		goto be
	}
bd:
	cY = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if cY != 0 {
		bI = cY
		goto bc
	}
	bJ = 0
	f = bJ
	g = bJ
	h = bJ
bf:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c1
	c2 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[426])))
	bL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[427])))
	gx = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bL, gx)
	a = m.M
	if ay == c1 {
		goto bg
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	B = ay
	goto ao
aq:
	if 1073741823 < bG {
		d = a9
		goto m
	}
	cU = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = cU
	if cU != 0 {
		d = a9
		goto m
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	d = a9
	goto m
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gs
	if l2 == 0 {
		U = bE
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cS {
		d = bE
		goto m
	}
	cT = cS + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cT
	bF = l2
	bG = cT
	a9 = bE
	goto aq
aI:
	gb = m.G5
	if l2 == gb {
		goto bi
	}
	cj = 151
	if l2 == 0 {
		n = cj
		goto a
	}
	gc = m.G1
	gd = m.G10
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	m.Env.PyErr_SetString(m, ge, gc+34428)
	a = m.M
	n = cj
	goto a
bi:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	if z == 0 {
		ck = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ck + 66589
		gg = m.G15
		gh = *(*int32)(unsafe.Add(a, uint32(gg)))
		gi = m.Env.PyErr_Format(m, gh, ck+76954, b)
		a = m.M
		n = 152
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
bj:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	P = m.Env.PyObject_VectorcallMethod(m, gk, b+20, int32(-2147483647), cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto ar
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp
	bB = 152
	if P == cp {
		n = bB
		goto a
	}
	gl = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[429])))
	Q = m.Env.X_PyType_Lookup(m, cq, cr)
	a = m.M
	if Q == 0 {
		goto a9
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gm)+136))
	if cs != 0 {
		goto bk
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		A = Q
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct + 1
	A = Q
as:
	gn = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[430])))
	R = m.Env.X_PyType_Lookup(m, cv, cw)
	a = m.M
	if R == 0 {
		goto ba
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+136))
	if cy != 0 {
		goto bl
	}
	cz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cz {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cz + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	S = R
	cA = cx
bn:
	gq = m.G43
	if cA == gq {
		goto bo
	}
	ax = S
	ah = 0
	cF = b + 24
	cG = -2147483648
bp:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = Fn13804(m, ax, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	if ah == cH {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		goto N
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	cK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cK {
		goto at
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cL
	if cL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	if ai == cM {
		U = A
		goto h
	}
	cN = Fn14083(m, l0, ai, b+44)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto au
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if cN == 1 {
		goto bq
	}
	if cN != 0 {
		U = A
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = bD
	bG = gr
	a9 = A
	goto aq
bk:
	cu = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, Q, P, cq)
	a = m.M
	if cu == 0 {
		n = bB
		goto a
	}
	A = cu
	goto as
bl:
	a6 = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, R, P, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	if a6 == 0 {
		U = A
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	S = a6
	cA = gp
	goto bn
bo:
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cB + 1
br:
	cC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cC + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto av
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	ax = a7
	ah = bC
	cF = b + 20
	cG = 1
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cQ {
		goto O
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cR
	if cR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a4 = b
	goto i
be:
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ + 1
bt:
	bK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c0 + 1
bu:
	gv = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	f = T
	g = bK
	h = gv
	goto bf
bg:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aw
	}
	gy = m.G11
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, c4, gz)
	a = m.M
	if gA != 0 {
		goto bv
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5
	i = f
	e = d
	j = g
	k = h
	l = c5
	goto b
aw:
	bM = Fn13809(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	if bM != 0 {
		B = bM
		goto ao
	}
	i = f
	e = d
	j = g
	k = h
	l = 0
	goto b
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bb:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c8 {
		au = l0
		ag = b
		goto f
	}
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = c9
	cg = l2
	ch = c9
	goto T
a7:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = m.Env.PyDict_Copy(m, gO)
	a = m.M
	if p == 0 {
		i = f
		e = d
		j = g
		k = h
		l = 0
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gQ)+64))
	if dg == 0 {
		goto bw
	}
	gR = m.G1
	gS = m.Env.Py_EnterRecursiveCall(m, gR+19374)
	a = m.M
	if gS != 0 {
		i = f
		e = d
		j = g
		k = h
		l = p
		goto b
	}
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, bZ, df, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dh != 0 {
		aA = dh
		goto ax
	}
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT != 0 {
		i = f
		e = d
		j = g
		k = h
		l = p
		goto b
	}
	gU = m.G1
	gV = m.G12
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	m.Env.PyErr_SetString(m, gW, gU+55649)
	a = m.M
	i = f
	e = d
	j = g
	k = h
	l = p
	goto b
ax:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto ay
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	gX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gY = m.G43
	if gX == gY {
		goto bx
	}
	aB = B
	dp = -2147483647
	aj = 0
	dq = cX
by:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	u = Fn13804(m, aB, dq, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	if aj == 0 {
		goto P
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dr {
		goto P
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ds
	if ds != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dt {
		goto az
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = du
	if du != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	dv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dv {
		goto aA
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dw
	if dw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aA:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	if u == C {
		i = f
		e = d
		j = g
		k = h
		l = C
		goto b
	}
	gZ = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[431])))
	V = m.Env.X_PyType_Lookup(m, dx, dy)
	a = m.M
	if V == 0 {
		goto a3
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if dz != 0 {
		goto bz
	}
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dA {
		q = V
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dA + 1
	q = V
aB:
	g1 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[432])))
	W = m.Env.X_PyType_Lookup(m, dC, dD)
	a = m.M
	if W == 0 {
		goto a4
	}
	dE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+136))
	if dF != 0 {
		goto bA
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dG + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = W
	dH = dE
bC:
	g3 = m.G43
	if dH == g3 {
		goto bD
	}
	aC = X
	ak = 0
	dM = cX
	dN = -2147483648
bE:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	r = Fn13804(m, aC, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if ak == dO {
		goto Q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto Q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dR {
		goto aC
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dS
	if dS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aC:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	if r == dT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dU {
		goto aD
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dV
	if dV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b1 = g4
bF:
	Y = *(*int32)(unsafe.Add(a, uint32(b1)))
	if Y == 0 {
		goto bG
	}
	g5 = m.G5
	if Y != g5 {
		goto bH
	}
bG:
	dW = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if dW != 0 {
		b1 = dW
		goto bF
	}
	b2 = 0
	al = b2
	am = b2
	an = b2
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	be = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g7 = m.G20
	if be == g7 {
		goto bJ
	}
	g8 = m.G21
	if be != g8 {
		goto bK
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		Z = dZ
		aE = al
		aF = f
		D = r
		aG = d
		aH = g
		aI = h
		aJ = q
		aK = am
		aL = an
		b4 = be
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d0 + 1
	Z = dZ
	aE = al
	aF = f
	D = r
	aG = d
	aH = g
	aI = h
	aJ = q
	aK = am
	aL = an
	b4 = be
	goto M
bw:
	di = m.Env.PyObject_Call(m, bZ, df, p)
	a = m.M
	if di == 0 {
		i = f
		e = d
		j = g
		k = h
		l = p
		goto b
	}
	aA = di
	goto ax
bx:
	ba = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dl {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dl + 1
bL:
	dm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dm {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dm + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto aE
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	aB = bb
	dp = 2
	aj = ba
	dq = b + 20
	goto by
bz:
	dB = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, V, u, dx)
	a = m.M
	if dB == 0 {
		i = f
		e = d
		j = g
		k = h
		l = C
		goto b
	}
	q = dB
	goto aB
bA:
	bc = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, W, u, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	if bc == 0 {
		goto L
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	X = bc
	dH = g2
	goto bC
bD:
	bd = *(*int32)(unsafe.Add(a, uint32(X)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dI {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dI + 1
bN:
	dJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dJ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dJ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dK {
		goto aF
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dL
	if dL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	aC = bd
	ak = b0
	dM = b + 20
	dN = 1
	goto bE
bH:
	dX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dX {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dX + 1
bP:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dY {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dY + 1
bQ:
	g6 = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	al = Y
	am = b3
	an = g6
	goto bI
bK:
	aD = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	d1 = 154
	if aD != 0 {
		goto a5
	}
	aU = al
	aV = f
	bf = 0
	aW = d
	aX = g
	aY = h
	ad = q
	aZ = am
	a0 = an
	bg = d1
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(b7))) = d5 + 1
	b8 = b7
	goto an
a6:
	if d2 <= Z {
		aa = aE
		E = aF
		ap = D
		F = aG
		G = aH
		H = aI
		s = aJ
		ab = aK
		ac = aL
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(D+Z<<2+16)))
	d4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < d4 {
		b8 = b6
		goto an
	}
	d5 = d4
	b7 = b6
	goto am
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	aa = aM
	E = aN
	ap = ao
	F = aO
	G = aP
	H = aQ
	s = aR
	ab = aS
	ac = aT
	goto l
a0:
	hu = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cb = hu
	goto a1
aY:
	ew = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ew {
		I = E
		J = F
		K = G
		L = H
		goto g
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex
	if ex != 0 {
		I = E
		J = F
		K = G
		L = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	I = E
	J = F
	K = G
	L = H
	goto g
aV:
	hN = m.G1
	hO = m.Env.Py_EnterRecursiveCall(m, hN+19374)
	a = m.M
	if hO != 0 {
		goto aG
	}
	eO = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, e, ar, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eO != 0 {
		ae = eO
		goto aa
	}
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP != 0 {
		goto aG
	}
	hQ = m.G1
	hR = m.G12
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	m.Env.PyErr_SetString(m, hS, hQ+55649)
	a = m.M
aG:
	ae = 0
	goto aa
aW:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hU
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eX
	hV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hV
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	hW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	a4 = b
	goto i
aT:
	h1 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	ce = h1
	goto aU
aQ:
	h9 = m.G1
	ia = m.Env.Py_EnterRecursiveCall(m, h9+19374)
	a = m.M
	if ia != 0 {
		goto aH
	}
	fr = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, o, fp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fr != 0 {
		af = fr
		goto U
	}
	ib = m.Env.PyErr_Occurred(m)
	a = m.M
	if ib != 0 {
		goto aH
	}
	ic = m.G1
	id = m.G12
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	m.Env.PyErr_SetString(m, ie, ic+55649)
	a = m.M
aH:
	af = 0
	goto U
aR:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if br == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fz {
		goto R
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fA
	if fA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	a4 = b
	goto i
aO:
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[433])))
	f6 = m.Env.X_PyObject_GC_New(m, in)
	a = m.M
	if f6 != 0 {
		by = f6
		goto aP
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f7 {
		av = b
		aw = y
		goto e
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f8
	if f8 != 0 {
		av = b
		aw = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	av = b
	aw = y
	goto e
}
