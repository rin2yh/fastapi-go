//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p51"
	"unsafe"
)

func Fn286(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+655280)
	return b
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 68256
	g9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aN
	}
	c4 = W + 6360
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
	c6 = W + 30796
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c6
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, W+124823, b)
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
	Fn389(m, c9+68237, 2575, c9+2451)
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
	Fn389(m, gy+68237, bS, gy+2451)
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
	hk = Fn400(m, ah, dg, dh)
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
	db = Fn411(m, cd)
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
	gX = Fn526(m, l3, l1+l2<<2, b+64, b9, b+56, l2, b6, gW+68256, b9)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 68256
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 125401
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, aQ+124823, b+32)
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
	c4 = W + 7330
	goto aO
aP:
	c5 = 1
	goto aQ
aR:
	c6 = W + 125401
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
	dZ = Fn411(m, cl)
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
	h4 = Fn400(m, aj, d6, d7)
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
		ii = Fn536(m, p, v)
		a = m.M
		k = ii
		goto at
	}
bU:
	ij = Fn537(m, p, v)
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
	iq = Fn709(m, b+88)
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
	fk = Fn575(m, f, k)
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
		iN = Fn536(m, C, l)
		a = m.M
		g = iN
		goto ax
	}
cl:
	iO = Fn537(m, C, l)
	a = m.M
	g = iO
	goto ax
b3:
	fg = 0
	i2 = m.Env.PyObject_RichCompare(m, g, fa, int32(2))
	a = m.M
	fh = Fn424(m, i2)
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
	q = Fn383(m, je)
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
	an = Fn629(m, D, E, E, E, b+92, E, E, E)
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
	fE = Fn400(m, ao, fD, fC)
	a = m.M
	Fn369(m, cw)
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
func Fn1856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, fQ, b, c, fR, fS, bZ, fT, fU, fV, fW, b0, b1, b2, O, fX int32
	var b3, b4, b5, B, b6, fY, b7, b8, b9, P, ca, cb, cc, aG, fZ, Q int32
	var cd, f0, aH, aI, ce, cf, cg, ch, ci, an, aa, cj, ck, ab, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, f1, aJ, cu, cv, bi, cw, cx, cy, bj int32
	var bk, aK, cz, ac, f2, bl, R, f3, cA, bm, cB, bn, cC, f4, aL, aM int32
	var aN, f5, cD, f6, aO, cE, cF, bo, bp, bq, br, cG, f7, aP, S, k int32
	var n, o, cH, f8, bs, C, f9, cI, ao, cJ, aQ, cK, ga, T, l, h int32
	var p, cL, gb, ad, cM, gc, gd, ge, gf, gg, gh, gi, bt, cN, cO, cP int32
	var cQ, gj, gk, gl, gm, U, gn, gp, ap, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, gq, gr, gs, bu, bv, bw int32
	var gt, c8, c9, da, db, dc, dd, de, gu, gv, V, bx, df, dg, gw, gx int32
	var dh, di, s, by, dj, ae, dk, af, dl, t, d, dm, gy, bz, gz, aq int32
	var dn, do, gA, gB, gC, dp, e, gD, gE, gF, gG, dq, gH, dr, bA, ds int32
	var bB, bC, dt, du, bD, dv, gI, ar, dw, bE, bF, dx, gJ, dy, bG, ag int32
	var gK, gL, gM, aR, bH, dz, bI, dA, gN, dB, bJ, dC, gO, dD, as, bK int32
	var gP, aS, dE, dF, gQ, gR, aT, dG, dH, dI, dJ, dK, dL, aU, aV, dM int32
	var dN, dO, dP, aW, dQ, dR, dS, dT, dU, dV, dW, aX, dX, dY, dZ, d0 int32
	var d1, d2, d3, bL, d4, gS, d5, gT, d6, gU, gV, gW, d7, gX, gY, gZ int32
	var g0, W, d8, d9, ea, eb, ec, ed, ee, g1, aY, ef, eg, bM, bN, aZ int32
	var eh, at, au, av, ei, a0, ej, ek, el, em, en, eo, ep, bO, bP, bQ int32
	var bR, f, bS, aw, eq, g2, bT, er, g3, g4, g5, g6, g7, g8, g9, ha int32
	var ax, hb, hc, bU, ay, es, et, eu, ev, ew, a1, hd, he, hf, ex, az int32
	var aA, ey, ah, ez, ai, eA, aj, a2, hg, hh, aB, hi, eB, eC, a3, a4 int32
	var eD, eE, eF, hj, hk, hl, hm, hn, ho, hp, hq, hr, ak, eG, eH, hs int32
	var ht, hu, hv, hw, hx, hy, al, hz, hA, D, E, F, G, H, I, J int32
	var eI, eJ, u, v, K, w, x, aC, eK, a5, eL, eM, eN, a6, eO, eP int32
	var eQ, eR, hB, hC, hD, aD, hE, eS, eT, eU, eV, aE, eW, eX, eY, hF int32
	var eZ, e0, hG, hH, hI, X, q, y, aF, L, N, hJ, hK, hL, hM, hN int32
	var bV, e1, e2, e3, hO, hP, hQ, hR, bW, r, am, z, A, e4, a7, e5 int32
	var e6, e7, e8, a8, e9, fa, a9, fb, fc, fd, ba, fe, ff, fg, bb, fh int32
	var fi, fj, bc, fk, fl, fm, fn, fo, fp, fq, hS, fr, hT, fs, hU, hV int32
	var hW, ft, hX, hY, hZ, h0, Y, fu, fv, fw, fx, fy, fz, fA, h1, bd int32
	var fB, fC, bX, bY, fD, fE, fF, h2, i, j, be, fG, fH, bf, fI, fJ int32
	var bg, fK, fL, h3, fM, Z, h4, fN, fO int32
	var fP, bh int64
	_, _, _ = ge, gR, g5
	g = 0
	fQ = m.G0
	b = fQ - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fR {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	default:
		fN = b
		fO = g
	}
aV:
	m.G0 = fN + 96
	return fO
b:
	h4 = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	fN = Z
	fO = h4
	goto aV
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1649(m, l0)
	a = m.M
	Z = b
	goto b
a:
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == 0 {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fG {
		goto q
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fH
	if fH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
q:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bf == 0 {
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fI {
		goto r
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fJ
	if fJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
r:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bg == 0 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fK {
		goto s
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fL
	if fL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if h3 == 0 {
		goto d
	}
	Fn1822(m, 0)
	a = m.M
	fM = m.G1
	Fn1638(m, fM+39069, j, fM+1586)
	a = m.M
	goto d
e:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < fF {
		goto d
	}
	h2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h2))) = fF + 1
	goto d
ae:
	if 1073741823 < bY {
		goto e
	}
	fD = bY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fD
	if fD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto e
aW:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == 0 {
		goto t
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fb {
		goto t
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fc
	if fc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ba == fd {
		goto u
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto u
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bb == fg {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fh {
		goto v
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fi
	if fi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
v:
	fj = *(*int32)(unsafe.Add(a, uint32(X)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aF
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fk
	if bc == fk {
		goto w
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fl {
		goto w
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fm
	if fm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto x
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	fp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fp {
		goto y
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fq
	if fq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if y == 0 {
		goto e
	}
	hS = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[19])))
	hT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(hT)+64))
	if fs != 0 {
		goto aX
	}
	hU = m.Env.PyObject_Call(m, y, fr, int32(0))
	a = m.M
	Y = hU
af:
	fu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fu {
		goto ag
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fv
	if fv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	fw = 119
	if Y == 0 {
		i = X
		j = fw
		goto a
	}
	fx = Fn1836(m, l0, Y, b+92)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fy {
		goto ah
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	if fx == 1 {
		goto aY
	}
	if fx != 0 {
		i = X
		j = fw
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	bX = fA
	bY = h1
	goto ae
c:
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = am
	if a7 == 0 {
		goto z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e5 {
		goto z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e6
	if e6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
z:
	if z == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	a8 = 119
	if A == 0 {
		i = r
		j = a8
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e9 {
		i = r
		j = a8
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fa
	if fa != 0 {
		i = r
		j = a8
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = r
	j = a8
	goto a
B:
	hJ = m.G31
	if q == hJ {
		goto ai
	}
	hK = m.G30
	if q == hK {
		goto ai
	}
	hL = m.G5
	if q != hL {
		goto aZ
	}
ai:
	hM = m.G31
	bV = base.B2i32(q == hM)
a0:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto aj
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	if bV < e3 {
		r = X
		am = aF
		z = L
		A = N
		goto c
	}
	if bV != 0 {
		goto aW
	}
	hO = m.Env.PyThreadState_Get(m)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn1667(m, hO, hP, hQ, hR)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	r = X
	am = aF
	z = L
	A = N
	goto c
f:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eK
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 == eK {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eN
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 == eN {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eO {
		goto D
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eP
	if eP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eQ
	eR = m.G1
	Fn1638(m, eR+39025, aC, eR+1586)
	a = m.M
	Fn1823(m, u, b+84, b+88, b+80)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hD
	aD = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if aD == eQ {
		r = u
		am = v
		z = w
		A = x
		goto c
	}
	hE = Fn1676(m, K, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eS {
		goto ak
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eT
	if eT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	eU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eU {
		goto al
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eV
	if eV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		r = u
		am = v
		z = w
		A = x
		goto c
	}
	eW = Fn1836(m, l0, aE, b+92)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto am
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if eW == 1 {
		goto a1
	}
	if eW != 0 {
		r = u
		am = v
		z = w
		A = x
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eZ
	X = u
	q = hF
	y = eZ
	aF = v
	L = w
	N = x
	goto B
g:
	if E == 0 {
		u = D
		v = F
		K = G
		w = H
		x = I
		aC = J
		goto f
	}
	eI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eI {
		u = D
		v = F
		K = G
		w = H
		x = I
		aC = J
		goto f
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eJ
	if eJ != 0 {
		u = D
		v = F
		K = G
		w = H
		x = I
		aC = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = D
	v = F
	K = G
	w = H
	x = I
	aC = J
	goto f
an:
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	Fn1613(m, bS)
	a = m.M
	Fn1613(m, ep)
	a = m.M
	Fn1613(m, bS)
	a = m.M
	Fn1849(m, f, b+64, b+60, b+56)
	a = m.M
	Fn1823(m, f, b+76, b+72, b+68)
	a = m.M
	Fn1841(m, f, b+52, b+48, b+44)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq + 1
a2:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(g2)+36))
	if bT != 0 {
		goto a3
	}
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = er + 29203
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, er+77819, b)
	a = m.M
ao:
	ex = aw
a4:
	az = 0
	Fn1613(m, az)
	a = m.M
	Fn1613(m, az)
	a = m.M
	Fn1613(m, ex)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	if aA != 0 {
		goto a5
	}
	ey = 0
	aj = ey
	a2 = ey
E:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[20])))
	aB = Fn1635(m, hh)
	a = m.M
	if aB != 0 {
		goto a6
	}
	eG = aj
	eH = 125
a7:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1842(m, f, hs, ht, hu)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1842(m, f, hv, hw, hx)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1613(m, hy)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	hz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1613(m, hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1613(m, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	D = f
	E = eG
	F = bO
	G = bP
	H = bQ
	I = bR
	J = eH
	goto g
ap:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = T
	if a0 == 0 {
		goto F
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ej {
		goto F
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ek
	if ek != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	if l == 0 {
		goto G
	}
	el = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < el {
		goto G
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = em
	if em != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if h == 0 {
		D = l1
		E = au
		F = S
		G = k
		H = n
		I = o
		J = av
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		D = l1
		E = au
		F = S
		G = k
		H = n
		I = o
		J = av
		goto g
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		D = l1
		E = au
		F = S
		G = k
		H = n
		I = o
		J = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = l1
	E = au
	F = S
	G = k
	H = n
	I = o
	J = av
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	goto d
aq:
	if 1073741823 < bN {
		at = aZ
		goto h
	}
	eh = bN + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eh
	if eh != 0 {
		at = aZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	at = aZ
	goto h
i:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = S
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	if aX == dX {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dY {
		goto H
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dZ
	if dZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	if o == 0 {
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto J
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	if k == d4 {
		at = bL
		goto h
	}
	gS = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[19])))
	gT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	if d6 != 0 {
		goto a8
	}
	gU = m.Env.PyObject_Call(m, k, d5, int32(0))
	a = m.M
	W = gU
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	ea = 119
	if W == 0 {
		i = l1
		j = ea
		goto a
	}
	eb = Fn1836(m, l0, W, b+92)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	if eb == 1 {
		goto a9
	}
	if eb != 0 {
		i = l1
		j = ea
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(ee)))
	bM = ee
	bN = g1
	aZ = bL
	goto aq
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	if s != 0 {
		goto ba
	}
	dj = 0
	t = dj
	d = dj
K:
	dm = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[21])))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[20])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bz, gz)
	a = m.M
	if aq == 0 {
		goto bb
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		e = aq
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn + 1
	e = aq
au:
	if d == e {
		aS = 1
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+84))
	if -1 < gE {
		goto M
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if gF&64 == 0 {
		goto M
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gG)+84))
	if -1 < dq {
		goto av
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gH&64 == 0 {
		goto av
	}
	dr = 1
	if d == e {
		ar = dr
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bA == 0 {
		goto bc
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if 1 <= ds {
		goto bd
	}
	dw = 0
be:
	aS = dw
L:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto aw
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if s == 0 {
		goto ax
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gQ == t {
		goto ax
	}
	gR = m.Env.PyException_SetTraceback(m, s, t)
	a = m.M
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = s
	if aT == 0 {
		goto N
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dG {
		goto N
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dH
	if dH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto O
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if t == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	if aS != 0 {
		goto bf
	}
	au = aU
	av = 124
	goto ap
Q:
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		goto n
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto n
o:
	i = l1
	j = 119
	goto a
bg:
	gw = m.G4
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetObject(m, gx, b2)
	a = m.M
	goto o
k:
	bx = 119
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		i = l1
		j = bx
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		i = l1
		j = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	i = l1
	j = bx
	goto a
bh:
	gu = m.G4
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetObject(m, gv, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	V = B
	goto k
aU:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dc
	if l2 == dc {
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dd {
		at = db
		goto h
	}
	de = dd + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = de
	bM = l2
	bN = de
	aZ = db
	goto aq
aT:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c9 {
		goto e
	}
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = da
	bX = l2
	bY = da
	goto ae
aS:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bh
	gr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bh
	bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bh
	bw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gt
	if l2 == 0 {
		r = l1
		am = bu
		z = bv
		A = bw
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c8 {
		X = l1
		q = l2
		y = c7
		aF = bu
		L = bv
		N = bw
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c8 + 1
	X = l1
	q = l2
	y = c7
	aF = bu
	L = bv
	N = bw
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = f8
bi:
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	if C == 0 {
		goto bj
	}
	f9 = m.G5
	if C != f9 {
		goto bk
	}
bj:
	cI = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cI != 0 {
		bs = cI
		goto bi
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	T = ao
	l = ao
	h = ao
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cL + 1
bm:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(gb)+36))
	if ad != 0 {
		goto bn
	}
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM + 29203
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, cM+77819, b+16)
	a = m.M
	goto Q
bo:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aP = f7
	S = aL
	k = ac
	n = aM
	o = aN
	goto R
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fP
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fP
	if l2 != 0 {
		goto bp
	}
	ep = 0
	bO = br
	bP = bp
	bQ = bo
	bR = bq
	goto an
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bl = f2
bq:
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	if R == 0 {
		goto br
	}
	f3 = m.G5
	if R != f3 {
		goto bs
	}
br:
	cA = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cA != 0 {
		bl = cA
		goto bq
	}
	bm = 0
	aL = bm
	aM = bm
	aN = bm
bt:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = Fn1836(m, l0, f5, b+92)
	a = m.M
	if cD == 1 {
		goto bu
	}
	if cD == 0 {
		goto bo
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ep = f6
	bO = aL
	bP = ac
	bQ = aM
	bR = aN
	goto an
ay:
	if 1073741823 < bk {
		ac = aK
		goto p
	}
	cz = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cz
	if cz != 0 {
		ac = aK
		goto p
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	ac = aK
	goto p
aQ:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	if l2 == cw {
		V = bi
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cx {
		ac = bi
		goto p
	}
	cy = cx + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cy
	bj = l2
	bk = cy
	aK = bi
	goto ay
aP:
	fS = m.G5
	if l2 == fS {
		goto bv
	}
	bZ = 114
	if l2 == 0 {
		i = l1
		j = bZ
		goto a
	}
	fT = m.G1
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetString(m, fV, fT+79133)
	a = m.M
	i = l1
	j = bZ
	goto a
bv:
	fW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[22])))
	O = m.Env.X_PyType_Lookup(m, b1, b2)
	a = m.M
	if O == 0 {
		goto bg
	}
	fX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fX)+136))
	if b3 != 0 {
		goto bw
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		B = O
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b4 + 1
	B = O
az:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	fY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[23])))
	P = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if P == b6 {
		goto bh
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+136))
	if cb != 0 {
		goto bx
	}
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cc + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	Q = P
	cd = ca
bz:
	f0 = m.G43
	if cd == f0 {
		goto bA
	}
	ci = b + 36
	an = Q
	aa = 0
	cj = -2147483648
bB:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = Fn1636(m, an, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if aa == ck {
		goto S
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		goto aA
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = co
	if co != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aA:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	if ab == cp {
		V = B
		goto k
	}
	cq = Fn1836(m, l0, ab, b+92)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto aB
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if cq == 1 {
		goto bC
	}
	if cq != 0 {
		V = B
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(ct)))
	bj = ct
	bk = f1
	aK = B
	goto ay
bw:
	b5 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, O, b0, b1)
	a = m.M
	if b5 == 0 {
		goto o
	}
	B = b5
	goto az
bx:
	aG = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, P, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	if aG == 0 {
		V = B
		goto k
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Q = aG
	cd = fZ
	goto bz
bA:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ce {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ce + 1
bD:
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cf {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cf + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto aC
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aC:
	ci = b + 32
	an = aI
	aa = aH
	cj = 1
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Z = b
	goto b
bs:
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cB + 1
bF:
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
bG:
	f4 = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	aL = R
	aM = bn
	aN = f4
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aO == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cE {
		goto U
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cF
	if cF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Z = b
	goto b
bp:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cG {
		aP = l2
		S = br
		k = bp
		n = bo
		o = bq
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cG + 1
	aP = l2
	S = br
	k = bp
	n = bo
	o = bq
	goto R
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	cJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cJ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ + 1
bH:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
bI:
	ga = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	T = C
	l = aQ
	h = ga
	goto bl
bn:
	gf = m.G5
	if ad == gf {
		gg = m.G1
		gh = m.G10
		gi = *(*int32)(unsafe.Add(a, uint32(gh)))
		m.Env.PyErr_SetString(m, gi, gg+82006)
		a = m.M
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+56))
	if cP == 0 {
		goto aD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if cQ == 0 {
		goto aD
	}
	gj = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, ad, bt)
	a = m.M
	U = gj
aE:
	if U == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	ap = m.Env.PyObject_VectorcallMethod(m, gp, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto aF
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		goto aG
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	if ap == cV {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		goto aH
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	if l == cY {
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	if T == c1 {
		goto W
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto W
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c4
	if h == c4 {
		goto X
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto i
aD:
	if cO == 0 {
		goto bJ
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if gk != 0 {
		gl = Fn1845(m, ad, bt)
		a = m.M
		U = gl
		goto aE
	}
bJ:
	gm = Fn1846(m, ad, bt)
	a = m.M
	U = gm
	goto aE
ba:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dk {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dk + 1
bK:
	af = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	if af == 0 {
		t = 0
		d = ae
		goto K
	}
	dl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dl {
		t = af
		d = ae
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dl + 1
	t = af
	d = ae
	goto K
bb:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bL
	}
	gA = m.G11
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, do, gB)
	a = m.M
	if gC == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dp = Fn1641(m, bz)
	a = m.M
	if dp != 0 {
		e = dp
		goto au
	}
bM:
	au = s
	av = 125
	goto ap
M:
	gP = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aS = gP
	goto L
av:
	if dq&67108864 == 0 {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bE {
		goto bN
	}
	bK = 0
aI:
	aS = bK
	goto L
j:
	dw = ar
	goto be
bc:
	bD = d
bO:
	if bD == 0 {
		goto bP
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if dv != e {
		bD = dv
		goto bO
	}
	ar = dr
	goto j
bd:
	bB = bA + 16
	bC = ds + -1
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(bB)))
	du = base.B2i32(dt == e)
	if dt == e {
		ar = du
		goto j
	}
	if bC != 0 {
		bB = bB + 4
		bC = bC + -1
		goto bQ
	}
	ar = du
	goto j
bP:
	gI = m.G14
	ar = base.B2i32(e == gI)
	goto j
bN:
	bF = e + 16
	dx = bE
bR:
	gJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if d == gJ {
		goto bS
	}
	dy = dx + -1
	if dy != 0 {
		bF = bF + 4
		dx = dy
		goto bR
	}
	bG = 0
bT:
	ag = *(*int32)(unsafe.Add(a, uint32(e+16+bG<<2)))
	gK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if -1 < gL {
		goto l
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if gM&64 == 0 {
		goto l
	}
	aR = 1
	if d == ag {
		as = aR
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bH == 0 {
		goto bU
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if dz < 1 {
		goto l
	}
	bI = bH + 16
	dA = dz
bV:
	gN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if gN == ag {
		as = aR
		goto m
	}
	dB = dA + -1
	if dB == 0 {
		goto l
	}
	bI = bI + 4
	dA = dB
	goto bV
bS:
	bK = 1
	goto aI
m:
	bK = as
	goto aI
bW:
	as = 0
	goto m
l:
	dD = bG + 1
	if dD != bE {
		bG = dD
		goto bT
	}
	goto bW
bU:
	bJ = d
bX:
	if bJ == 0 {
		goto bY
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if dC != ag {
		bJ = dC
		goto bX
	}
	as = aR
	goto m
bY:
	gO = m.G14
	if ag == gO {
		as = aR
		goto m
	}
	goto l
bf:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = dM
	if aV == dM {
		goto Y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = T
	if aW == 0 {
		goto Z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto Z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dR
	if dR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto aa
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if h == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto i
a8:
	gV = m.G1
	gW = m.Env.Py_EnterRecursiveCall(m, gV+19531)
	a = m.M
	if gW != 0 {
		goto aJ
	}
	d7 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, k, d5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d7 != 0 {
		W = d7
		goto ar
	}
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX != 0 {
		goto aJ
	}
	gY = m.G1
	gZ = m.G12
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetString(m, g0, gY+56327)
	a = m.M
aJ:
	W = 0
	goto ar
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bL
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ef {
		goto ab
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eg
	if eg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	Z = b
	goto b
aK:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1842(m, f, hm, hn, ho)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1667(m, f, hp, hq, hr)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	u = f
	v = bO
	K = bP
	w = bQ
	x = bR
	aC = 121
	goto f
a3:
	g6 = m.G5
	if bT == g6 {
		g7 = m.G1
		g8 = m.G10
		g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
		m.Env.PyErr_SetString(m, g9, g7+82006)
		a = m.M
		goto ao
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = Fn1850(m, bT, ha)
	a = m.M
	if ax == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	bU = 0
	ay = m.Env.PyObject_VectorcallMethod(m, hc, b+32, int32(-2147483646), bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn1613(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto aL
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	if ay == eu {
		ex = bU
		goto a4
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ev {
		goto aM
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew
	if ew != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aM:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	hd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1613(m, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	he = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1613(m, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	hf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1613(m, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	goto aK
a5:
	ah = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	ez = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ez {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ez + 1
bZ:
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	if ai == 0 {
		aj = ah
		a2 = 0
		goto E
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eA {
		aj = ah
		a2 = ai
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eA + 1
	aj = ah
	a2 = ai
	goto E
a6:
	hi = Fn1673(m, aj, aB)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eB {
		goto aN
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eC
	if eC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	Fn1667(m, f, aj, aA, a2)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	if hi == 0 {
		eG = a3
		eH = 124
		goto a7
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = eD
	if a4 == eD {
		goto ac
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eE {
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ac:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1842(m, f, hj, hk, hl)
	a = m.M
	goto aK
a1:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hH
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	hI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Z = b
	goto b
aZ:
	hN = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bV = hN
	goto a0
aX:
	hV = m.G1
	hW = m.Env.Py_EnterRecursiveCall(m, hV+19531)
	a = m.M
	if hW != 0 {
		goto aO
	}
	ft = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, y, fr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ft != 0 {
		Y = ft
		goto af
	}
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto aO
	}
	hY = m.G1
	hZ = m.G12
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+56327)
	a = m.M
aO:
	Y = 0
	goto af
aY:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fB {
		goto ad
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fC
	if fC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	Z = b
	goto b
}
func Fn7410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, dE, b, e, dF, dG, aR, dH, dI, dJ, dK, dL, aS, dM, ag, dN int32
	var z, aT, aU, dO, dP, dQ, aV, g, dR, aW, dS, aX, dT, dU, d, W int32
	var aY, aZ, dV, ah, dW, A, a0, a1, dX, dY, dZ, a2, f, a3, d0, ai int32
	var d1, B, a4, a5, d2, d3, d4, a6, s, d5, d6, aj, ak, a7, a8, a9 int32
	var ba, C, t, bb, bc, d7, D, bd, be, bf, bg, bh, bi, d8, d9, al int32
	var am, bj, bk, bl, bm, u, bn, E, bo, an, bp, bq, br, bs, bt, bu int32
	var ea, eb, bv, ao, ec, ed, n, ee, ef, ap, aq, bw, bx, by, bz, ar int32
	var bA, F, bB, G, bC, bD, bE, bF, bG, as, bH, bI, bJ, bK, eg, eh int32
	var p, ei, q, bL, ej, ek, el, H, at, bM, au, bN, bO, bP, bQ, I int32
	var bR, av, aw, ax, em, en, ay, bS, eo, ep, az, aA, bT, eq, er, J int32
	var bU, X, bV, bW, bX, es, bY, et, aB, eu, K, bZ, b0, ev, ew, ex int32
	var b1, i, ey, ez, aC, aD, b2, b3, b4, b5, L, v, b6, b7, b8, N int32
	var b9, ca, cb, cc, cd, ce, cf, cg, aE, ch, ci, o, cj, eA, eB, ck int32
	var aF, eC, Y, cl, cm, cn, co, eD, eE, eF, eG, eH, eI, eJ, eK, cp int32
	var cq, eL, r, aG, cr, cs, ct, eM, aH, eN, O, cu, cv, eO, eP, eQ int32
	var cw, j, eR, eS, aI, aJ, cx, cy, cz, cA, P, w, cB, cC, cD, Q int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, aK, cM, cN, aL, cO, eT, R, Z int32
	var cP, cQ, eU, cR, cS, cT, cU, aa, cV, cW, eV, eW, cX, cY, cZ, ab int32
	var x, c0, c1, ac, c2, c3, c4, eX, aM, eY, S, c5, c6, eZ, e0, e1 int32
	var c7, k, e2, e3, aN, aO, c8, c9, da, db, T, y, dc, dd, de, U int32
	var df, dg, dh, di, dj, dk, dl, dm, aP, dn, do, aQ, dp, e4, V, ad int32
	var dq, dr, e5, ds, dt, du, dv, ae, dw, dx, e6, e7, dy, dz, dA, c int32
	var e8, dB, e9, af, h int32
	var fa, fb, dC, dD int64
	var fc float64
	l = 0
	dE = m.G0
	b = dE - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dF {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	default:
		h = l
	}
b:
	m.G0 = b + 16
	return h
y:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = V
	m.Env.PyObject_GC_Track(m, af)
	a = m.M
	h = af
	goto b
e:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = e9
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	goto e
a:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e8 == 0 {
		goto c
	}
	Fn7332(m, 1)
	a = m.M
	dB = m.G1
	Fn7068(m, dB+20304, c, dB+1506)
	a = m.M
	goto c
ar:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[25])))
	dy = m.Env.X_PyObject_GC_New(m, e7)
	a = m.M
	if dy != 0 {
		af = dy
		goto y
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dz {
		h = l
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dA
	if dA != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	h = l
	goto b
as:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dp {
		V = aQ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dp + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = e4
at:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	e5 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[26])))
	if ds == 0 {
		goto ar
	}
	dt = m.G1
	du = ds + -1
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[26]))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(dt+966500+du<<2+2488)))
	m.Env.X_Py_NewReference(m, dv)
	a = m.M
	af = dv
	goto y
z:
	c4 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[27])))
	aM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[28])))
	eY = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aM, eY)
	a = m.M
	if S == 0 {
		goto au
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		k = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c5 + 1
	k = S
A:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e3 = m.G43
	if e2 == e3 {
		goto av
	}
	T = k
	y = 0
	dc = b + 4
	dd = -2147483648
aw:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	U = Fn7060(m, T, dc, dd)
	a = m.M
	if y == de {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto m
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	dj = 528
	if U == 0 {
		c = dj
		goto a
	}
	dk = Fn7328(m, l0, U, b+12)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto C
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if dk == 1 {
		goto as
	}
	if dk != 0 {
		c = dj
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dn {
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = do
	if do != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto f
n:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	ac = 531
	if x == 0 {
		c = ac
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c2 {
		c = ac
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c3
	if c3 != 0 {
		c = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = ac
	goto a
o:
	x = 0
	goto n
E:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = R
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	h = ab
	goto b
ax:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[25])))
	cX = m.Env.X_PyObject_GC_New(m, eW)
	a = m.M
	if cX != 0 {
		ab = cX
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cY {
		h = l
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	if cZ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	h = l
	goto b
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto e
g:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cO {
		R = aL
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cO + 1
	eT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = eT
az:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	eU = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[26])))
	if cR == 0 {
		goto ax
	}
	cS = m.G1
	cT = cR + -1
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[26]))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(cS+966500+cT<<2+2488)))
	m.Env.X_Py_NewReference(m, cU)
	a = m.M
	ab = cU
	goto E
d:
	if r != 0 {
		goto aA
	}
	c = 538
	goto a
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cn != 0 {
		goto aC
	}
	cq = cp
aD:
	eL = m.Env.PyLong_FromLong(m, cq+-1)
	a = m.M
	r = eL
	goto d
aE:
	eI = m.G35
	if cj != eI {
		goto aF
	}
	fc = *(*float64)(unsafe.Add(a, uint32(o)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(fc, float64(-1)))
	a = m.M
	r = eJ
	goto d
aG:
	cn = aF & 2
	co = int32(uint32(aF) >> 3)
	if co == 1 {
		goto aB
	}
	if co != 2 {
		goto aH
	}
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	dC = fa<<30 | fb
	if cn != 0 {
		goto aI
	}
	dD = dC
aJ:
	eD = m.Env.PyLong_FromLongLong(m, dD+-1)
	a = m.M
	r = eD
	goto d
aK:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
F:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eA = m.G36
	eB = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[29])))
	if cj != eA {
		goto aE
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aF&1 == 0 {
		goto aG
	}
	eC = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	r = eC
	goto d
aL:
	bY = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[27])))
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[30])))
	eu = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, et, aB, eu)
	a = m.M
	if K == 0 {
		goto aM
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		i = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ + 1
	i = K
G:
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = m.G43
	if ey == ez {
		goto aN
	}
	L = i
	v = 0
	b6 = b + 4
	b7 = -2147483648
aO:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	N = Fn7060(m, L, b6, b7)
	a = m.M
	if v == b8 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		goto H
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	cd = 537
	if N == 0 {
		c = cd
		goto a
	}
	ce = Fn7328(m, l0, N, b+12)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cg
	if cg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	if ce == 1 {
		goto aK
	}
	if ce != 0 {
		c = cd
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto F
h:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		goto c
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = bX + 1
	goto c
K:
	if bV != 0 {
		goto aL
	}
	goto h
i:
	bV = base.B2i32(0 < X)
	goto K
t:
	if J == 0 {
		goto h
	}
	if H&2 != 0 {
		goto aP
	}
	bU = J
aQ:
	X = bU
	goto i
aR:
	eq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	er = *(*int32)(unsafe.Add(a, uint32(p)+12))
	J = eq - er
	goto t
aS:
	aA = 531
	if 1073741823 < W {
		c = aA
		goto a
	}
	bT = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		c = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aA
	goto a
L:
	eh = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[31])))
	ei = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == ei {
		goto M
	}
	if q == p {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ej = m.G35
	if bL != ej {
		goto aT
	}
	ek = Fn7396(m, q, p)
	a = m.M
	az = ek
aU:
	if 0 <= az {
		bV = az
		goto K
	}
	c = 536
	goto a
aV:
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
j:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		goto c
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bK + 1
	goto c
u:
	dR = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[32])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if aX == 0 {
		goto aW
	}
	dT = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	d = dT
aX:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto aS
	}
	if 1073741823 < W {
		goto N
	}
	aY = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aZ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[27])))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[33])))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dV, ah, dW)
	a = m.M
	if A == 0 {
		goto aY
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		f = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
	f = A
O:
	a3 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[27])))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d0, ai, d1)
	a = m.M
	if B == 0 {
		goto aZ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		s = B
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
	s = B
P:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d6 = m.G43
	if d5 == d6 {
		goto a0
	}
	C = f
	t = 0
	bb = b + 4
	bc = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d7
	D = Fn7060(m, C, bb, bc)
	a = m.M
	if t == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto Q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if D == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = m.G43
	if d8 == d9 {
		goto a2
	}
	u = 0
	bn = b + 4
	E = d
	bo = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	an = Fn7060(m, E, bn, bo)
	a = m.M
	if u == 0 {
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto T
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if an != 0 {
		goto a4
	}
	c = 531
	goto a
aq:
	if l2 != 0 {
		goto L
	}
	c = 540
	goto a
ap:
	if l2 != 0 {
		goto g
	}
	c = 539
	goto a
ao:
	if l2 != 0 {
		goto F
	}
	c = 537
	goto a
an:
	if l2 != 0 {
		goto j
	}
	c = 533
	goto a
a5:
	aS = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[27])))
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[35])))
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ag, dN)
	a = m.M
	if z == 0 {
		goto a6
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		g = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	g = z
	goto u
am:
	if l2 != 0 {
		goto z
	}
	c = 529
	goto a
al:
	if l2 != 0 {
		goto f
	}
	c = 528
	goto a
ak:
	dG = m.G5
	if l2 == dG {
		goto a7
	}
	aR = 525
	if l2 == 0 {
		c = aR
		goto a
	}
	dH = m.G1
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+34790)
	a = m.M
	c = aR
	goto a
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dL = m.G5
	if dK != dL {
		goto a5
	}
	goto z
a6:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto U
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, aU, dP)
	a = m.M
	if dQ != 0 {
		goto a8
	}
	c = 531
	goto a
U:
	aV = Fn7071(m, ag)
	a = m.M
	if aV != 0 {
		g = aV
		goto u
	}
	c = 531
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aW:
	dU = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	d = dU
	goto aX
aY:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto a9
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, a1, dY)
	a = m.M
	if dZ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	a2 = Fn7071(m, ah)
	a = m.M
	if a2 == 0 {
		goto o
	}
	f = a2
	goto O
aZ:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ba
	}
	d2 = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, a5, d3)
	a = m.M
	if d4 == 0 {
		x = f
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	a6 = Fn7071(m, ai)
	a = m.M
	if a6 == 0 {
		x = f
		goto n
	}
	s = a6
	goto P
a0:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7 + 1
bb:
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + 1
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto V
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	C = aj
	t = ak
	bb = b
	bc = 3
	goto a1
a2:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bj + 1
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
be:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto W
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	u = am
	bn = b
	E = al
	bo = 2
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[31])))
	bv = Fn7391(m, an, eb)
	a = m.M
	if !(0 <= bv) {
		c = 532
		goto a
	}
	if bv == 0 {
		goto L
	}
	ao = 533
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[28])))
	n = Fn7058(m, ed)
	a = m.M
	if n == 0 {
		c = ao
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ef = m.G43
	if ee == ef {
		goto bf
	}
	ar = 0
	bA = b + 4
	F = n
	bB = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	G = Fn7060(m, F, bA, bB)
	a = m.M
	Fn7023(m, ar)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if G == 0 {
		c = ao
		goto a
	}
	bE = Fn7328(m, l0, G, b+12)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto Y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	if bE == 1 {
		goto aV
	}
	if bE != 0 {
		c = ao
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto j
bf:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bw + 1
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bx + 1
bi:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto Z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ar = aq
	bA = b
	F = ap
	bB = 1
	goto bg
M:
	eo = m.Env.PyObject_RichCompare(m, q, p, int32(4))
	a = m.M
	ep = Fn7059(m, eo)
	a = m.M
	az = ep
	goto aU
aT:
	el = m.G36
	if bL != el {
		goto M
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if H != at {
		goto bj
	}
	I = int32(uint32(H) >> 3)
bk:
	if I == 0 {
		goto h
	}
	if I == 1 {
		goto aR
	}
	bR = I<<2 + 8
	av = I
	aw = q + bR
	ax = p + bR
bl:
	em = *(*int32)(unsafe.Add(a, uint32(aw)))
	en = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = em - en
	if uint32(av) < 2 {
		J = ay
		goto t
	}
	bS = -4
	if ay == 0 {
		av = av + -1
		aw = aw + bS
		ax = ax + bS
		goto bl
	}
	J = ay
	goto t
bj:
	bM = 3
	au = H & bM
	bN = at & bM
	if !(uint32(au) <= uint32(bN)) {
		X = -1
		goto i
	}
	if !(uint32(bN) <= uint32(au)) {
		X = 1
		goto i
	}
	bO = 3
	bP = int32(uint32(H) >> (uint(bO) % 32))
	bQ = (bP - int32(uint32(at)>>(uint(bO)%32))) * (1 - au)
	if bQ != 0 {
		X = bQ
		goto i
	}
	I = bP
	goto bk
aP:
	bU = 0 - J
	goto aQ
aM:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aa
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, b0, ew)
	a = m.M
	if ex != 0 {
		goto bm
	}
	c = 537
	goto a
aa:
	b1 = Fn7071(m, aB)
	a = m.M
	if b1 != 0 {
		i = b1
		goto G
	}
	c = 537
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aN:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
bn:
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b3 + 1
bo:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto ab
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	L = aC
	v = aD
	b6 = b
	b7 = 1
	goto aO
aH:
	eE = m.G36
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, o, ck)
	a = m.M
	r = eH
	goto d
aI:
	dD = 0 - dC
	goto aJ
aF:
	eK = m.Env.PyNumber_InPlaceSubtract(m, o, ck)
	a = m.M
	r = eK
	goto d
aC:
	cq = 0 - cp
	goto aD
aA:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	cr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	ct = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[27])))
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[36])))
	eN = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aH, eN)
	a = m.M
	if O == 0 {
		goto bp
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		j = O
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cu + 1
	j = O
ad:
	eR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eS = m.G43
	if eR == eS {
		goto bq
	}
	P = j
	w = 0
	cB = b + 4
	cC = -2147483648
br:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Q = Fn7060(m, P, cB, cC)
	a = m.M
	if w == cD {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cI = 539
	if Q == 0 {
		c = cI
		goto a
	}
	cJ = Fn7328(m, l0, Q, b+12)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	if cJ == 1 {
		goto ay
	}
	if cJ != 0 {
		c = cI
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cM {
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cN
	if cN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
bp:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto ag
	}
	eO = m.G11
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cv, eP)
	a = m.M
	if eQ != 0 {
		goto bs
	}
	c = 539
	goto a
ag:
	cw = Fn7071(m, aH)
	a = m.M
	if cw != 0 {
		j = cw
		goto ad
	}
	c = 539
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bq:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cx + 1
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cy + 1
bu:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto ah
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	P = aI
	w = aJ
	cB = b
	cC = 1
	goto br
au:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto ai
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, c6, e0)
	a = m.M
	if e1 != 0 {
		goto bv
	}
	c = 528
	goto a
ai:
	c7 = Fn7071(m, aM)
	a = m.M
	if c7 != 0 {
		k = c7
		goto A
	}
	c = 528
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
av:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c8 + 1
bw:
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c9 + 1
bx:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	T = aN
	y = aO
	dc = b
	dd = 1
	goto aw
}
func Fn9606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eK
	gE = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 71660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 30796
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ak+124823, b)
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
	Fn9193(m, eI+71626, 688, eI+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 71660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG + 30796
	gB = m.G10
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, aG+124823, b+32)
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[39])))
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
	Fn9193(m, ex+71626, aC, ex+967)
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
	eR = Fn9492(m, l3, br, b+72, aO, b+64, l2, aj, eQ+71660, aO)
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
	eM = Fn9492(m, l3, br, b+72, aL, b+64, l2, aj, eL+71660, aL)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[40])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[41])))
	aV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[42])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[43])))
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
	aW = Fn9213(m, aV)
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
	fc = Fn9203(m, L, b0, b1, b2)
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
	fh = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[41])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[44])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[45])))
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
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[46])))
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
	a0 = Fn9213(m, aZ)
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
	r = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[47])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[48])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[41])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[49])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[50])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[51])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[41])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[49])))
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
	a3 = Fn9213(m, a2)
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
	Fn9195(m, a5, B, A, x)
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
	Fn9194(m, U, b+88, b+92, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dS + 1
bH:
	dT = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[41])))
	bj = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[49])))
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
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[46])))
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
	Fn9195(m, U, bi, bh, bg)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9238(m, U, gg, gh, gi)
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
	Fn9238(m, f4, f5, f6, f7)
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
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[52])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[53])))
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
	Fn9193(m, df+71626, 711, df+967)
	a = m.M
	Fn9194(m, a5, b+108, b+104, b+100)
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
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[54])))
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
	ba = Fn9213(m, a8)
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
	Fn9195(m, U, bi, bh, bg)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9145(m, gj)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	gk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9145(m, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	gl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9145(m, gl)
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
	bk = Fn9213(m, bj)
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[54])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gw
	gx = m.G6
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	H = Fn9203(m, gy, b+76, -2147483647, bn)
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[56])))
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
	Fn9242(m, H, bo, bo, bo)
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
func Fn11351(m *base.Module) int32 {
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
	bL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[58])))
	bN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[59])))
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[60])))
	az = Fn11370(m, b+268, b+272, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[61]))) = az
	if az == ay {
		goto a
	}
	k = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	aA = Fn11370(m, b+264, b+272, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68]))) = aA
	if aA == 0 {
		goto a
	}
	g = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	aB = Fn11370(m, b+260, b+272, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	aC = Fn11370(m, b+256, b+272, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84]))) = aC
	if aC == 0 {
		goto a
	}
	n = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	aD = Fn11370(m, b+252, b+272, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))) = aD
	if aD == 0 {
		goto a
	}
	y = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	co = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	aE = Fn11370(m, b+248, b+272, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95]))) = aE
	if aE == 0 {
		goto a
	}
	T = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98])))
	aF = Fn11370(m, b+244, b+272, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99]))) = aF
	if aF == 0 {
		goto a
	}
	U = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[101])))
	cy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[102])))
	aG = Fn11370(m, b+240, b+272, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103]))) = aG
	if aG == 0 {
		goto a
	}
	V = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[58])))
	cC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[105])))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[106])))
	aH = Fn11370(m, b+236, b+272, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[107]))) = aH
	if aH == 0 {
		goto a
	}
	z = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	cI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110])))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	aI = Fn11370(m, b+232, b+272, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112]))) = aI
	if aI == 0 {
		goto a
	}
	W = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[58])))
	cN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[114])))
	cO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[115])))
	aJ = Fn11370(m, b+228, b+272, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[116]))) = aJ
	if aJ == 0 {
		goto a
	}
	X = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[58])))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[118])))
	cT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[119])))
	aK = Fn11370(m, b+224, b+272, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[120]))) = aK
	if aK == 0 {
		goto a
	}
	Y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[58])))
	cX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[122])))
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	aL = Fn11370(m, b+220, b+272, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124]))) = aL
	if aL == 0 {
		goto a
	}
	o = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	aM = Fn11370(m, b+216, b+272, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128]))) = aM
	if aM == 0 {
		goto a
	}
	Z = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[130])))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[131])))
	aN = Fn11370(m, b+212, b+272, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[132]))) = aN
	if aN == 0 {
		goto a
	}
	aa = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58])))
	de = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[134])))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[135])))
	aO = Fn11370(m, b+208, b+272, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[136]))) = aO
	if aO == 0 {
		goto a
	}
	p = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	aP = Fn11370(m, b+204, b+272, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140]))) = aP
	if aP == 0 {
		goto a
	}
	ab = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58])))
	dq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[142])))
	dr = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[131])))
	aQ = Fn11370(m, b+200, b+272, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[143]))) = aQ
	if aQ == 0 {
		goto a
	}
	ac = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[58])))
	dv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	dw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[146])))
	aR = Fn11370(m, b+196, b+272, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[147]))) = aR
	if aR == 0 {
		goto a
	}
	ad = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	dB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	aS = Fn11370(m, b+192, b+272, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[151]))) = aS
	if aS == 0 {
		goto a
	}
	A = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	aT = Fn11370(m, b+188, b+272, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156]))) = aT
	if aT == 0 {
		goto a
	}
	B = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	aU = Fn11370(m, b+184, b+272, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161]))) = aU
	if aU == 0 {
		goto a
	}
	ae = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	dR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	dS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[164])))
	aV = Fn11370(m, b+180, b+272, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[165]))) = aV
	if aV == 0 {
		goto a
	}
	af = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[58])))
	dW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[167])))
	dX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[168])))
	aW = Fn11370(m, b+176, b+272, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[169]))) = aW
	if aW == 0 {
		goto a
	}
	ag = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[171])))
	d2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[172])))
	aX = Fn11370(m, b+172, b+272, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173]))) = aX
	if aX == 0 {
		goto a
	}
	C = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[58])))
	d7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[176])))
	d8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	aY = Fn11370(m, b+168, b+272, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178]))) = aY
	if aY == 0 {
		goto a
	}
	D = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	ed = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	ee = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	aZ = Fn11370(m, b+164, b+272, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[182]))) = aZ
	if aZ == 0 {
		goto a
	}
	d = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = el
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = em
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	a0 = Fn11370(m, b+160, b+272, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190]))) = a0
	if a0 == 0 {
		goto a
	}
	E = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58])))
	ex = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	ey = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	a1 = Fn11370(m, b+156, b+272, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194]))) = a1
	if a1 == 0 {
		goto a
	}
	F = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58])))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	eE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[197])))
	a2 = Fn11370(m, b+152, b+272, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[198]))) = a2
	if a2 == 0 {
		goto a
	}
	ah = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[58])))
	eI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[200])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[201])))
	a3 = Fn11370(m, b+148, b+272, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[202]))) = a3
	if a3 == 0 {
		goto a
	}
	ai = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	eN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[204])))
	eO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[205])))
	a4 = Fn11370(m, b+144, b+272, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[206]))) = a4
	if a4 == 0 {
		goto a
	}
	G = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	eT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	eU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[210])))
	a5 = Fn11370(m, b+140, b+272, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[211]))) = a5
	if a5 == 0 {
		goto a
	}
	H = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	e0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	a6 = Fn11370(m, b+136, b+272, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[215]))) = a6
	if a6 == 0 {
		goto a
	}
	q = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220])))
	a7 = Fn11370(m, b+132, b+272, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[224])))
	fd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	a8 = Fn11370(m, b+128, b+272, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[226]))) = a8
	if a8 == 0 {
		goto a
	}
	aj = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[58])))
	fh = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[228])))
	fi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[229])))
	a9 = Fn11370(m, b+124, b+272, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[230]))) = a9
	if a9 == 0 {
		goto a
	}
	r = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	fo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	fp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[233])))
	ba = Fn11370(m, b+120, b+272, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[234]))) = ba
	if ba == 0 {
		goto a
	}
	s = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	fv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[238])))
	fw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[239])))
	bb = Fn11370(m, b+116, b+272, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240]))) = bb
	if bb == 0 {
		goto a
	}
	ak = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[242])))
	fB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[243])))
	bc = Fn11370(m, b+112, b+272, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[244]))) = bc
	if bc == 0 {
		goto a
	}
	J = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	fG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[247])))
	fH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[248])))
	bd = Fn11370(m, b+108, b+272, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[249]))) = bd
	if bd == 0 {
		goto a
	}
	K = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	fM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	fN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	be = Fn11370(m, b+104, b+272, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[253]))) = be
	if be == 0 {
		goto a
	}
	e = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	fX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fY
	bf = Fn11370(m, b+100, b+272, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261]))) = bf
	if bf == 0 {
		goto a
	}
	al = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[58])))
	f2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[263])))
	f3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[264])))
	bg = Fn11370(m, b+96, b+272, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[265]))) = bg
	if bg == 0 {
		goto a
	}
	am = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[58])))
	f7 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[267])))
	f8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[268])))
	bh = Fn11370(m, b+92, b+272, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[269]))) = bh
	if bh == 0 {
		goto a
	}
	an = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[58])))
	gc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[271])))
	gd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[272])))
	bi = Fn11370(m, b+88, b+272, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[273]))) = bi
	if bi == 0 {
		goto a
	}
	L = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	gi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[275])))
	gj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[276])))
	bj = Fn11370(m, b+84, b+272, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[277]))) = bj
	if bj == 0 {
		goto a
	}
	N = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[58])))
	gp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[280])))
	gq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[281])))
	bk = Fn11370(m, b+80, b+272, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[282]))) = bk
	if bk == 0 {
		goto a
	}
	O = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	gv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[284])))
	gw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[285])))
	bl = Fn11370(m, b+76, b+272, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[286]))) = bl
	if bl == 0 {
		goto a
	}
	i = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	gE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	bm = Fn11370(m, b+72, b+272, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291]))) = bm
	if bm == 0 {
		goto a
	}
	j = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	bn = Fn11370(m, b+68, b+272, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297]))) = bn
	if bn == 0 {
		goto a
	}
	P = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[58])))
	gR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[299])))
	gS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[300])))
	bo = Fn11370(m, b+64, b+272, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[301]))) = bo
	if bo == 0 {
		goto a
	}
	Q = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	gX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[303])))
	gY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[304])))
	bp = Fn11370(m, b+60, b+272, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[305]))) = bp
	if bp == 0 {
		goto a
	}
	h = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	bq = Fn11370(m, b+56, b+272, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312]))) = bq
	if bq == 0 {
		goto a
	}
	f = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[318])))
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[319])))
	br = Fn11370(m, b+52, b+272, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320]))) = br
	if br == 0 {
		goto a
	}
	t = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	hn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[323])))
	ho = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[324])))
	bs = Fn11370(m, b+48, b+272, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[325]))) = bs
	if bs == 0 {
		goto a
	}
	u = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	hu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[328])))
	hv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[329])))
	bt = Fn11370(m, b+44, b+272, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[330]))) = bt
	if bt == 0 {
		goto a
	}
	ao = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[58])))
	hz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[332])))
	hA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[333])))
	bu = Fn11370(m, b+40, b+272, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[334]))) = bu
	if bu == 0 {
		goto a
	}
	v = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	hG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[336])))
	hH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[337])))
	bv = Fn11370(m, b+36, b+272, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[338]))) = bv
	if bv == 0 {
		goto a
	}
	ap = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[58])))
	hL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[340])))
	hM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[341])))
	bw = Fn11370(m, b+32, b+272, hK, hL, hM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[342]))) = bw
	if bw == 0 {
		goto a
	}
	R = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hN
	bx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bx
	hO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	hQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[344])))
	hR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[345])))
	by = Fn11370(m, b+28, b+272, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[346]))) = by
	if by == 0 {
		goto a
	}
	S = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[58])))
	hW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[348])))
	hX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[349])))
	bz = Fn11370(m, b+24, b+272, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[350]))) = bz
	if bz == 0 {
		goto a
	}
	w = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[352])))
	h4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[353])))
	bA = Fn11370(m, b+20, b+272, h2, h3, h4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[354]))) = bA
	if bA == 0 {
		goto a
	}
	aq = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[356])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[357])))
	bB = Fn11370(m, b+16, b+272, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[358]))) = bB
	if bB == 0 {
		goto a
	}
	ar = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	id = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[360])))
	ie = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[361])))
	bC = Fn11370(m, b+12, b+272, ic, id, ie, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[362]))) = bC
	if bC == 0 {
		goto a
	}
	as = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	ij = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[364])))
	ik = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[365])))
	bD = Fn11370(m, b+8, b+272, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[366]))) = bD
	if bD == 0 {
		goto a
	}
	x = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = il
	im = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = im
	in = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = in
	io = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	iq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[369])))
	ir = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[370])))
	bE = Fn11370(m, b+4, b+272, ip, iq, ir, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[371]))) = bE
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
func Fn11523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e1
	hv = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[373])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 94266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 30796
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, al+124823, b)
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
	Fn11358(m, eX+94237, 686, eX+2301)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 94266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 30796
	hs = m.G10
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, aI+124823, b+32)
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
	bw = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[374])))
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
	Fn11358(m, eM+94237, V, eM+2301)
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
	e8 = Fn11429(m, l3, bm, b+64, b+56, l2, ak, e7+94266)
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
	e3 = Fn11429(m, l3, bm, b+64, b+56, l2, ak, e2+94266)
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
	fi = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[375])))
	aS = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[376])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[377])))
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
	bB = Fn11374(m, aS)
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
	bH = Fn11481(m, j, w)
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
	fr = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[375])))
	aU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[376])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[378])))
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
	bS = Fn11481(m, j, y)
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
	fA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[375])))
	aW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[376])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[379])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[380])))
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
	dL = Fn11436(m, A, I)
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
	gW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[375])))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[381])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[382])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g8
	az = Fn11369(m, ah, d6, d7)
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
	ef = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[384])))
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
	S = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[385])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[384])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[386])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[387])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[384])))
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
	aV = Fn11374(m, aU)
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
	bY = Fn11374(m, aW)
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
	b3 = Fn11481(m, j, z)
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
	fP = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[375])))
	aY = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[388])))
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
	aZ = Fn11374(m, aY)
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
	cz = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[374])))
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
	Fn11346(m, O)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	gj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11346(m, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	gk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11346(m, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	gl = m.G11
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = Fn11357(m, ac, gm)
	a = m.M
	if gn == as {
		dd = F
		goto ag
	}
	cV = m.G1
	Fn11358(m, cV+94237, F, cV+2301)
	a = m.M
	Fn11359(m, ac, b+108, b+100, b+104)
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
	gp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[369])))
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
	Fn11346(m, gr)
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
	Fn11346(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	Fn11360(m, ac, aq, ap, ar)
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
	f0 = Fn11426(m, ct, fZ)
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
	Fn11360(m, ac, aq, ap, ar)
	a = m.M
	ex = q
	ey = dd
	goto M
bS:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn11511(m, au, b+84, b+80, b+76)
	a = m.M
	Fn11359(m, au, b+96, b+92, b+88)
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
	Fn11360(m, au, gt, gu, gv)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11427(m, au, gw, gx, gy)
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
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[375])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[376])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[390])))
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
	ba = Fn11374(m, a9)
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
	cK = Fn11481(m, D, u)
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[295])))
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
	Fn11346(m, aq)
	a = m.M
	Fn11346(m, ap)
	a = m.M
	Fn11346(m, ar)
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[391])))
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
	G = Fn11469(m, s, Q)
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
	dz = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[387])))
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
	bf = Fn11374(m, be)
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
func Fn13652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, eH, b, eI, aP, aQ, bb, eJ, bc, eK, Q, aq, eL, eM, eN, ar int32
	var bd, c, as, eO, be, eP, bf, eQ, at, eR, eS, eT, bg, bh, eU, k int32
	var aR, eV, bi, bj, R, eW, bk, bl, bm, g, bn, eX, bo, bp, S, bq int32
	var br, bs, au, eY, bt, T, eZ, av, aw, bu, bv, bw, bx, X, ad, by int32
	var bz, bA, ae, bB, bC, bD, bE, bF, bG, bH, bI, bJ, af, e0, aS, U int32
	var e1, bK, aT, bL, aU, bM, e2, ax, i, j, e3, bN, e4, bO, e5, e6 int32
	var x, bP, e7, aV, e8, ag, bQ, bR, e9, fa, fb, aW, fc, fd, bS, bT int32
	var fe, ff, bU, bV, bW, ah, bX, bY, bZ, b0, b1, b2, fg, ay, fh, b3 int32
	var fi, fj, n, fk, fl, fm, fn, b4, fo, b5, fp, fq, y, fr, b6, fs int32
	var b7, ft, fu, z, b8, b9, fv, fw, aX, ca, fx, aY, fy, ai, cb, cc int32
	var fz, fA, fB, cd, o, fC, ce, fD, cf, fE, fF, A, cg, ch, ci, cj int32
	var ck, fG, fH, fI, fJ, aj, cl, cm, cn, co, B, fK, fL, aZ, cp, cq int32
	var cr, cs, ct, cu, fM, az, fN, aA, fO, fP, C, fQ, cv, fR, cw, fS int32
	var fT, l, cx, cy, Y, fU, fV, a0, cz, fW, a1, fX, ak, cA, cB, fY int32
	var fZ, f0, a2, f1, f2, D, cC, f3, cD, f4, cE, f5, f6, aB, cF, cG int32
	var f7, f8, a3, cH, f9, a4, ga, al, cI, cJ, gb, gc, gd, cK, p, ge int32
	var cL, gf, cM, gg, gh, E, cN, cO, cP, cQ, cR, gi, gj, gk, gl, N int32
	var cS, cT, cU, cV, gm, cW, gn, cX, gp, gq, F, aC, a5, gr, cY, gs int32
	var cZ, gt, gu, G, c0, c1, gv, c2, gw, c3, gx, gy, aD, c4, c5, t int32
	var c6, gz, gA, am, a6, c7, c8, O, gB, c9, gC, da, gD, gE, H, db int32
	var dc, dd, de, df, gF, gG, gH, gI, P, dg, dh, di, dj, gJ, dk, gK int32
	var dl, gL, gM, I, a7, gN, dm, gO, dn, gP, gQ, J, do, dp, gR, dq int32
	var gS, dr, gT, gU, aE, ds, dt, u, gV, gW, a8, du, dv, an, V, dw int32
	var dx, aF, dy, dz, dA, dB, dC, dD, gX, dE, gY, dF, gZ, g0, g1, dG int32
	var g2, g3, g4, g5, Z, dH, dI, dJ, dK, dL, dM, dN, dO, d, e, f int32
	var dP, dQ, v, w, dR, dS, h, aG, dT, dU, q, aH, dV, dW, ao, aI int32
	var dX, dY, dZ, K, aa, ab, ac, g6, d0, g7, g8, g9, d1, ha, hb, hc int32
	var hd, r, d2, d3, d4, d5, he, hf, hg, hh, hi, a9, d6, d7, hj, aJ int32
	var W, d8, aK, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var aL, em, en, eo, ep, eq, er, es, et, eu, ev, ew, s, aM, ex, ey int32
	var aN, ez, eA, eB, eC, eD, L, aO, eE, eF, eG, ap int32
	var hk int64
	_, _ = eN, eT
	ba = 0
	eH = m.G0
	b = eH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	eI = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hk
	if l3 == ba {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto f
	}
	if aP == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 125401
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, at+124823, b)
	a = m.M
f:
	eG = m.G1
	Fn13461(m, eG+107858, 339, eG+2597)
	a = m.M
	ap = 0
j:
	m.G0 = b + 80
	return ap
G:
	aR = 0
	if k == aR {
		s = aR
		goto d
	}
	eV = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[393])))
	R = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if R == 0 {
		goto aI
	}
	eW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(eW)+136))
	if bk != 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		g = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bl + 1
	g = R
H:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	eX = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[394])))
	S = m.Env.X_PyType_Lookup(m, bo, bp)
	a = m.M
	if S == bn {
		goto aK
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+136))
	if br != 0 {
		goto aL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bs + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bt = bq
	T = S
aN:
	eZ = m.G43
	if bt == eZ {
		goto aO
	}
	X = 0
	ad = T
	by = b + 60
	bz = -2147483648
aP:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	ae = Fn13451(m, ad, by, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	if X == bA {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	if ae == bF {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aS = e0
aQ:
	U = *(*int32)(unsafe.Add(a, uint32(aS)))
	if U == 0 {
		goto aR
	}
	e1 = m.G5
	if U != e1 {
		goto aS
	}
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bK != 0 {
		aS = bK
		goto aQ
	}
	aT = 0
	ax = aT
	i = aT
	j = aT
aT:
	e3 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[395])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bO == 0 {
		goto aU
	}
	e5 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	x = e5
aV:
	if x != 0 {
		goto aW
	}
	h = 341
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		q = h
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dT {
		q = h
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dU
	if dU != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	q = h
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		ao = q
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		ao = q
		goto k
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW
	if dW != 0 {
		ao = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ao = q
k:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	dZ = m.G1
	Fn13461(m, dZ+107858, ao, dZ+2597)
	a = m.M
	Fn13593(m, af, b+68, b+72, b+76)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if ac == 0 {
		W = K
		goto o
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if d0 != 0 {
		goto aX
	}
	g7 = m.Env.PyObject_Call(m, g, ac, int32(0))
	a = m.M
	r = g7
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d4 {
		goto N
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d5
	if d5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	if r == 0 {
		W = K
		goto o
	}
	he = m.G31
	if r == he {
		goto O
	}
	hf = m.G30
	if r == hf {
		goto O
	}
	hg = m.G5
	if r != hg {
		goto aY
	}
O:
	hh = m.G31
	a9 = base.B2i32(r == hh)
aZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if a9 < 0 {
		W = K
		goto o
	}
	if a9 != 0 {
		goto a0
	}
	hj = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, hj, K, aa, ab)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	W = aJ
o:
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ax
	if aK == 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ea
	if ea != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if i == 0 {
		s = W
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		s = W
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee == 0 {
		ev = i
		ew = W
		goto Q
	}
	s = W
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ey
	if ey != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if s == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	eD = m.G1
	Fn13461(m, eD+107858, 340, eD+2597)
	a = m.M
	L = 0
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO == 0 {
		ap = L
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eE {
		ap = L
		goto j
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eF
	if eF != 0 {
		ap = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = L
	goto j
a1:
	eU = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	k = eU
	goto G
a2:
	if Q == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto f
u:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	eO = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[396])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bf == as {
		goto a1
	}
	eQ = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	k = eQ
	goto G
E:
	if l2 != 1 {
		goto aH
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bd + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	c = ar
	goto u
F:
	eJ = m.G1
	bc = 0
	eK = Fn13583(m, l3, l1+l2<<2, b+56, b+52, l2, aP, eJ+108023, bc)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eK < bc {
		goto a2
	}
	if l2 != 0 {
		c = Q
		goto u
	}
	if Q != 0 {
		c = Q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 125401
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aq+124823, b+32)
	a = m.M
	goto f
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	goto F
Q:
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	s = ew
	goto d
c:
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		h = v
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if dS != 0 {
		h = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = v
	goto b
a:
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dP {
		goto R
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ
	if dQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if f == 0 {
		h = e
		goto b
	}
	v = e
	w = f
	goto c
S:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(dL))) = dO
	d = dM
	e = dN
	f = dO
	goto a
T:
	bX = 0
	bY = Fn13609(m, x, ah)
	a = m.M
	if bX <= bY {
		goto a5
	}
	d = x
	e = 341
	f = bX
	goto a
h:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		s = aR
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	bW = 0
	if bV != 0 {
		s = bW
		goto d
	}
	ev = k
	ew = bW
	goto Q
aI:
	fe = m.G4
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetObject(m, ff, bj)
	a = m.M
	goto h
aJ:
	bm = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, R, k, bi)
	a = m.M
	if bm == 0 {
		goto h
	}
	g = bm
	goto H
m:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
aK:
	fc = m.G4
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetObject(m, fd, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
aL:
	au = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, S, k, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	if au == 0 {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bt = eY
	T = au
	goto aN
aO:
	av = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bu {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bu + 1
a6:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	X = av
	ad = aw
	by = b + 56
	bz = 1
	goto aP
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bL + 1
a8:
	aU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
a9:
	e2 = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	ax = U
	i = e2
	j = aU
	goto aT
aU:
	e6 = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	x = e6
	goto aV
aW:
	bP = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[397])))
	aV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[398])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aV, e8)
	a = m.M
	if ag == 0 {
		goto ba
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = ag
	goto T
ba:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto V
	}
	e9 = m.G11
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, bR, fa)
	a = m.M
	if fb != 0 {
		goto bc
	}
	dL = b + 76
	dM = x
	dN = 341
	goto S
V:
	aW = Fn13464(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	if aW != 0 {
		ah = aW
		goto T
	}
	d = x
	e = 341
	f = 0
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if bY == 0 {
		goto bd
	}
	fh = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[399])))
	if ay == 0 {
		goto be
	}
	fi = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	n = fi
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	if n != 0 {
		goto bg
	}
	q = 342
	goto e
i:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = ax
	if aF == dw {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto x
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	gX = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[400])))
	gY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gY)+64))
	if dF != 0 {
		goto bh
	}
	gZ = m.Env.PyObject_Call(m, g, dE, int32(0))
	a = m.M
	Z = gZ
Y:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto Z
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if Z != 0 {
		goto bi
	}
	s = 0
	goto d
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	fM = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[401])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cr == cu {
		goto bj
	}
	if aA == 0 {
		goto bk
	}
	fO = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	C = fO
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	if C != 0 {
		goto bm
	}
	q = 344
	goto e
bd:
	fo = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[401])))
	if ay == 0 {
		goto bn
	}
	fp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	y = fp
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if y != 0 {
		goto bp
	}
	q = 355
	goto e
be:
	fj = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	n = fj
	goto bf
bg:
	fk = m.G31
	if n == fk {
		goto ac
	}
	fl = m.G30
	if n == fl {
		goto ac
	}
	fm = m.G5
	if n != fm {
		goto bq
	}
ac:
	fn = m.G31
	cr = base.B2i32(n == fn)
	goto aa
bq:
	b4 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= b4 {
		cr = b4
		goto aa
	}
	h = 342
	goto b
bn:
	fq = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	y = fq
	goto bo
bp:
	fr = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[402])))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if b7 == 0 {
		goto br
	}
	ft = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, y, b6)
	a = m.M
	z = ft
bs:
	if z != 0 {
		goto bt
	}
	h = 355
	goto b
br:
	fu = m.Env.PyObject_GetAttr(m, y, b6)
	a = m.M
	z = fu
	goto bs
bt:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[403])))
	aX = Fn13451(m, fw, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	if aX == 0 {
		v = 356
		w = z
		goto c
	}
	ca = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[397])))
	aY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[404])))
	fy = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fx, aY, fy)
	a = m.M
	if ai == 0 {
		goto bu
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cb {
		o = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb + 1
	o = ai
ae:
	fC = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[395])))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cf == 0 {
		goto bv
	}
	fE = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	A = fE
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	cg = 357
	if A == 0 {
		d = o
		e = cg
		f = z
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	if cj == 0 {
		goto af
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto af
	}
	fG = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, o, A)
	a = m.M
	aj = fG
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	if aj == 0 {
		d = o
		e = cg
		f = z
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto ah
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cn {
		goto ai
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	if co != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	B = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if B != 0 {
		goto bx
	}
	v = 355
	w = z
	goto c
bu:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aj
	}
	fz = m.G11
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, cc, fA)
	a = m.M
	if fB != 0 {
		goto by
	}
	v = 357
	w = z
	goto c
aj:
	cd = Fn13464(m, aY)
	a = m.M
	if cd != 0 {
		o = cd
		goto ae
	}
	v = 357
	w = z
	goto c
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bv:
	fF = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	A = fF
	goto bw
af:
	if ci == 0 {
		goto bz
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if fH != 0 {
		fI = Fn13653(m, o, A)
		a = m.M
		aj = fI
		goto ag
	}
bz:
	fJ = Fn13654(m, o, A)
	a = m.M
	aj = fJ
	goto ag
bx:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[405])))
	aZ = m.Env.PyUnicode_Format(m, fL, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	if aZ == 0 {
		q = 354
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto ak
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	an = b + 68
	V = aZ
	goto i
al:
	gB = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[395])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if da == 0 {
		goto bA
	}
	gD = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	H = gD
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	db = 346
	if H == 0 {
		d = l
		e = db
		f = Y
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+52))
	de = *(*int32)(unsafe.Add(a, uint32(dc)+56))
	if de == 0 {
		goto am
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if df == 0 {
		goto am
	}
	gF = m.T0[df].(func(*base.Module, int32, int32) int32)(m, O, H)
	a = m.M
	P = gF
an:
	if P == 0 {
		d = l
		e = db
		f = Y
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dh
	if dh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ap:
	gJ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[399])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dl == 0 {
		goto bC
	}
	gL = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, c, dk)
	a = m.M
	I = gL
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	a7 = 347
	if I != 0 {
		goto bE
	}
	d = l
	e = a7
	f = P
	goto a
bj:
	if aA == 0 {
		goto bF
	}
	f1 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	D = f1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	cC = 350
	if D == 0 {
		h = cC
		goto b
	}
	f3 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[402])))
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cE == 0 {
		goto bH
	}
	f5 = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, D, cD)
	a = m.M
	aB = f5
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	if aB == 0 {
		h = cC
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto aq
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[403])))
	a3 = Fn13451(m, f8, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if a3 != 0 {
		goto bJ
	}
	h = 351
	goto b
bk:
	fP = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	C = fP
	goto bl
bm:
	fQ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[402])))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cw == 0 {
		goto bK
	}
	fS = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, C, cv)
	a = m.M
	l = fS
bL:
	if l != 0 {
		goto bM
	}
	h = 344
	goto b
bK:
	fT = m.Env.PyObject_GetAttr(m, C, cv)
	a = m.M
	l = fT
	goto bL
bM:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto ar
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[403])))
	a0 = Fn13451(m, fV, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	if a0 == 0 {
		d = l
		e = 345
		f = Y
		goto a
	}
	cz = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[397])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[404])))
	fX = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a1, fX)
	a = m.M
	if ak == 0 {
		goto bN
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	O = ak
	goto al
bN:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto as
	}
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cB, fZ)
	a = m.M
	if f0 != 0 {
		goto bP
	}
	dL = b + 68
	dM = l
	dN = 346
	goto S
as:
	a2 = Fn13464(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	if a2 != 0 {
		O = a2
		goto al
	}
	d = l
	e = 346
	f = Y
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bF:
	f2 = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	D = f2
	goto bG
bH:
	f6 = m.Env.PyObject_GetAttr(m, D, cD)
	a = m.M
	aB = f6
	goto bI
bJ:
	cH = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[397])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[404])))
	ga = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, f9, a4, ga)
	a = m.M
	if al == 0 {
		goto bQ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		p = al
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cI + 1
	p = al
at:
	ge = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[395])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cM == 0 {
		goto bR
	}
	gg = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	E = gg
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cN = 352
	if E == 0 {
		v = cN
		w = p
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	if cQ == 0 {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if cR == 0 {
		goto au
	}
	gi = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, p, E)
	a = m.M
	N = gi
av:
	if N == 0 {
		v = cN
		w = p
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto aw
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cU {
		goto ax
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cV
	if cV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	gm = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[406])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cX == 0 {
		goto bT
	}
	gp = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	F = gp
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aC = 0
	a5 = 353
	if F == aC {
		d = N
		e = a5
		f = aC
		goto a
	}
	gr = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[401])))
	gs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cZ == 0 {
		goto bV
	}
	gt = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, F, cY)
	a = m.M
	G = gt
bW:
	if G == 0 {
		d = N
		e = a5
		f = aC
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c0 {
		goto ay
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c1
	if c1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ay:
	gv = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[402])))
	gw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if c3 == 0 {
		goto bX
	}
	gx = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, G, c2)
	a = m.M
	aD = gx
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	if aD != 0 {
		goto bZ
	}
	d = N
	e = a5
	f = G
	goto a
bQ:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto az
	}
	gb = m.G11
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, cJ, gc)
	a = m.M
	if gd != 0 {
		goto b0
	}
	h = 352
	goto b
az:
	cK = Fn13464(m, a4)
	a = m.M
	if cK != 0 {
		p = cK
		goto at
	}
	h = 352
	goto b
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bR:
	gh = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	E = gh
	goto bS
au:
	if cP == 0 {
		goto b1
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if gj != 0 {
		gk = Fn13653(m, p, E)
		a = m.M
		N = gk
		goto av
	}
b1:
	gl = Fn13654(m, p, E)
	a = m.M
	N = gl
	goto av
bT:
	gq = m.Env.PyObject_GetAttr(m, c, cW)
	a = m.M
	F = gq
	goto bU
bV:
	gu = m.Env.PyObject_GetAttr(m, F, cY)
	a = m.M
	G = gu
	goto bW
bX:
	gy = m.Env.PyObject_GetAttr(m, G, c2)
	a = m.M
	aD = gy
	goto bY
bZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c4 {
		goto aA
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c5
	if c5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	t = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if t == 0 {
		d = N
		e = 350
		f = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aB
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c6
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[407])))
	am = m.Env.PyUnicode_Format(m, gA, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	if am == 0 {
		v = 349
		w = t
		goto c
	}
	a6 = b + 76
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		an = a6
		V = am
		goto i
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		an = a6
		V = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	an = a6
	V = am
	goto i
bA:
	gE = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	H = gE
	goto bB
am:
	if dd == 0 {
		goto b2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if gG != 0 {
		gH = Fn13653(m, O, H)
		a = m.M
		P = gH
		goto an
	}
b2:
	gI = Fn13654(m, O, H)
	a = m.M
	P = gI
	goto an
bC:
	gM = m.Env.PyObject_GetAttr(m, c, dk)
	a = m.M
	I = gM
	goto bD
bE:
	gN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[401])))
	gO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dn == 0 {
		goto b3
	}
	gP = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, I, dm)
	a = m.M
	J = gP
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J != 0 {
		goto b5
	}
	d = l
	e = a7
	f = P
	goto a
b3:
	gQ = m.Env.PyObject_GetAttr(m, I, dm)
	a = m.M
	J = gQ
	goto b4
b5:
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	gR = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[402])))
	gS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dr == 0 {
		goto b6
	}
	gT = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, J, dq)
	a = m.M
	aE = gT
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE != 0 {
		goto b8
	}
	d = l
	e = a7
	f = P
	goto a
b6:
	gU = m.Env.PyObject_GetAttr(m, J, dq)
	a = m.M
	aE = gU
	goto b7
b8:
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ds {
		goto aC
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dt
	if dt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	u = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	if u == 0 {
		d = l
		e = 344
		f = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[408])))
	a8 = m.Env.PyUnicode_Format(m, gW, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if a8 == 0 {
		ao = 343
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto aD
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	an = b + 72
	V = a8
	goto i
bh:
	g0 = m.G1
	g1 = m.Env.Py_EnterRecursiveCall(m, g0+19531)
	a = m.M
	if g1 != 0 {
		goto aE
	}
	dG = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, g, dE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dG != 0 {
		Z = dG
		goto Y
	}
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 != 0 {
		goto aE
	}
	g3 = m.G1
	g4 = m.G12
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.Env.PyErr_SetString(m, g5, g3+56327)
	a = m.M
aE:
	Z = 0
	goto Y
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dJ {
		L = V
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dK
	if dK != 0 {
		L = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = V
	goto g
a0:
	if K == 0 {
		goto y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ef {
		goto y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eg
	if eg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if aa == 0 {
		goto z
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eh {
		goto z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ei
	if ei != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if ab == 0 {
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ej {
		goto A
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	el = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ax
	if aL == 0 {
		goto B
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto B
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
B:
	if j == 0 {
		goto C
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto C
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ep
	if ep != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eq {
		goto D
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = er
	if er != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		L = es
		goto g
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	L = eu
	goto g
aX:
	g8 = m.G1
	g9 = m.Env.Py_EnterRecursiveCall(m, g8+19531)
	a = m.M
	if g9 != 0 {
		goto aF
	}
	d1 = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, g, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d1 != 0 {
		r = d1
		goto L
	}
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha != 0 {
		goto aF
	}
	hb = m.G1
	hc = m.G12
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.PyErr_SetString(m, hd, hb+56327)
	a = m.M
aF:
	r = 0
	goto L
aY:
	hi = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a9 = hi
	goto aZ
}
func Fn13665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	g5 = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[410])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 61059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 30796
	eS = m.G10
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, ao+124823, b)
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
	Fn13461(m, eN+61027, 403, eN+2597)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 61059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 30796
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, aN+124823, b+32)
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
	bE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[396])))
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
	ak = e6 + 2597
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
	Fn13461(m, g1+61027, aj, ak)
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
	eW = Fn13583(m, l3, bs, b+72, b+64, l2, an, eV+61059, by)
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
	eR = Fn13583(m, l3, bs, b+72, b+64, l2, an, eQ+61059, bv)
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
	bH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[393])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[394])))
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
	H = Fn13451(m, V, bW, bV)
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
	as = fg + 2597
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
	cb = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[395])))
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
	Fn13432(m, n)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn13432(m, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn13432(m, fW)
	a = m.M
	c3 = m.G1
	Fn13461(m, c3+61027, h, c3+2597)
	a = m.M
	Fn13593(m, W, b+92, b+88, b+84)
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
	v = Fn13458(m, c, ad)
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
	Fn13485(m, f2, a9, ba, bb)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
x:
	Fn13594(m, W, k, A, l)
	a = m.M
	f3 = m.G1
	ai = f3 + 2597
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
	ai = fc + 2597
	goto l
aS:
	e9 = m.G4
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	m.Env.PyErr_SetObject(m, fa, bH)
	a = m.M
	fb = m.G1
	ai = fb + 2597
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
	Fn13461(m, bn+61027, aA, aB)
	a = m.M
	Fn13593(m, ae, b+84, b+92, b+88)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[397])))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[411])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[412])))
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
	q = gV + 2597
	goto b
bi:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	gJ = m.G1
	r = bf
	s = be
	t = gJ + 2597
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
	T = Fn13451(m, af, dw, dv)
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
	Fn13432(m, a9)
	a = m.M
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	Fn13432(m, ba)
	a = m.M
	Fn13432(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
	Fn13594(m, W, k, A, l)
	a = m.M
	gq = m.G1
	aw = h
	ax = gq + 2597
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
	t = gn + 2597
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
	ai = gh + 2597
	goto l
bx:
	gb = m.G1
	gc = m.Env.Py_EnterRecursiveCall(m, gb+19531)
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
	m.Env.PyErr_SetString(m, gg, ge+56327)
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
	ai = ga + 2597
	goto l
bz:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+19531)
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
	m.Env.PyErr_SetString(m, f9, f7+56327)
	a = m.M
al:
	Q = 0
	goto F
ba:
	cd = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[397])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[413])))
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
	cg = Fn13617(m, d, Y)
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
	ft = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[397])))
	a4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[414])))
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
	cn = Fn13617(m, d, aa)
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
	fy = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[397])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[398])))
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
	cu = Fn13617(m, d, ac)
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
	cA = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[415])))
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
	a3 = Fn13464(m, a2)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[400])))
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
	a5 = Fn13464(m, a4)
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
	a7 = Fn13464(m, a6)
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
	cR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[400])))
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[416])))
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
	t = gp + 2597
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
		q = gx + 2597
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
	aB = gw + 2597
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
	gA = Fn13651(m, L, C)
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
	q = gF + 2597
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
	q = gM + 2597
	goto b
ax:
	gQ = m.G1
	dS = Fn13464(m, bo)
	a = m.M
	if dS != 0 {
		x = dS
		goto ae
	}
	o = 422
	p = w
	q = gQ + 2597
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
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gZ
	aC = Fn13451(m, ah, d3, d2)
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
	q = g0 + 2597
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
func Fn14360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f2 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[418])))
	if f2 == 0 {
		goto aO
	}
	f3 = m.G1
	f4 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[418]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(f3+1019348+f4<<2+2924)))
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
	Fn14076(m, a3)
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
	Fn14333(m, 1)
	a = m.M
	fK = m.G1
	Fn14065(m, fK+39452, n, fK+2827)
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
	fp = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[419])))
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
	fv = Fn14343(m, l0, af, b+44)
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
	Fn14093(m, h2, h3, h4, h5)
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
	Fn14065(m, eM+39363, 153, eM+2827)
	a = m.M
	Fn14334(m, l1, b+32, b+40, b+36)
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
	eT = Fn14343(m, l0, ae, b+44)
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
	Fn14020(m, hF)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd
	hG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn14020(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	hH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn14020(m, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	Fn14346(m, l1, aZ, aU, a0)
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
	hA = m.Env.Py_EnterRecursiveCall(m, hz+19531)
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
	m.Env.PyErr_SetString(m, hE, hC+56327)
	a = m.M
af:
	aq = 0
	goto G
k:
	bh = 0
	Fn14020(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	Fn14020(m, bf)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn14020(m, hm)
	a = m.M
	em = m.G1
	Fn14065(m, em+39363, bg, em+2827)
	a = m.M
	Fn14334(m, l1, b+36, b+40, b+32)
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
	v = Fn14102(m, ad, a1, 0)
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
	Fn14093(m, hv, hw, hx, hy)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
H:
	Fn14346(m, l1, aZ, aU, a0)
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
	ek = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[419])))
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
	hi = Fn14099(m, ea, hh)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = de + 93366
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, de+77819, b+16)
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
	gw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[420])))
	bL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[421])))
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
	m.Env.PyErr_SetString(m, ge, gc+34790)
	a = m.M
	n = cj
	goto a
bi:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	if z == 0 {
		ck = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ck + 67342
		gg = m.G15
		gh = *(*int32)(unsafe.Add(a, uint32(gg)))
		gi = m.Env.PyErr_Format(m, gh, ck+77819, b)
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
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[422])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[423])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[424])))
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
	ai = Fn14063(m, ax, cF, cG)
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
	cN = Fn14343(m, l0, ai, b+44)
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
	bM = Fn14068(m, bL)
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
	gS = m.Env.Py_EnterRecursiveCall(m, gR+19531)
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
	m.Env.PyErr_SetString(m, gW, gU+56327)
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
	u = Fn14063(m, aB, dq, dp)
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
	dy = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[425])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[426])))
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
	r = Fn14063(m, aC, dM, dN)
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
	hO = m.Env.Py_EnterRecursiveCall(m, hN+19531)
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
	m.Env.PyErr_SetString(m, hS, hQ+56327)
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
	ia = m.Env.Py_EnterRecursiveCall(m, h9+19531)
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
	m.Env.PyErr_SetString(m, ie, ic+56327)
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
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[427])))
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
