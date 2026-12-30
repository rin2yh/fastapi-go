//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p64"
	"unsafe"
)

func Fn484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fe, b, bN, ff, ay, bO, a4, bP, a5, bQ, a6, fg, fh, a7, bR, a8 int32
	var bS, az, fi, fj, fk, a9, fl, fm, bT, ba, bb, bU, fn, bV, bW, bc int32
	var R, S, fo, fp, fq, fr, bX, e, d, o, bY, bd, fs, ft, bZ, fu int32
	var b0, fv, fw, v, fx, b1, fy, b2, fz, fA, c, b3, b4, b5, fB, b6 int32
	var fC, b7, fD, ad, fE, fF, be, fG, fH, fI, fJ, b8, fK, fL, b9, g int32
	var ca, cb, cc, cd, ce, cf, fM, fN, fO, fP, fQ, cg, fR, fS, bf, bg int32
	var fT, bh, ch, T, fU, ci, fV, cj, fW, fX, ck, fY, fZ, f0, f1, cl int32
	var bi, cm, cn, co, cp, f2, cq, f3, cr, f4, f5, w, f6, cs, f7, ct int32
	var f8, f9, p, cu, cv, ga, gb, gc, gd, cw, cx, cy, cz, cA, cB, ge int32
	var gf, cC, bj, cD, cE, ae, gg, bk, G, gh, cF, bl, cG, bm, cH, gi int32
	var H, I, J, U, gj, aA, cI, cJ, cK, cL, cM, cN, V, bn, cO, gk int32
	var cP, gl, gm, gn, gp, gq, cQ, W, cR, gr, gs, E, gt, gu, af, ag int32
	var cS, cT, bo, bp, cU, cV, K, aB, aC, ah, cW, ai, cX, cY, cZ, c0 int32
	var c1, aD, c2, c3, gv, gw, gx, gy, gz, gA, X, gB, gC, bq, c4, c5 int32
	var c6, c7, aE, aF, aG, c8, c9, br, da, gD, x, gE, gF, gG, gH, gI int32
	var bs, db, dc, dd, gJ, de, gK, aj, gL, gM, bt, gN, gO, gP, gQ, df int32
	var gR, y, gS, gT, gU, gV, gW, bu, dg, dh, di, gX, dj, gY, ak, gZ int32
	var g0, bv, g1, g2, g3, dk, g4, z, g5, g6, g7, g8, g9, bw, dl, dm int32
	var dn, ha, hb, al, do, dp, dq, hc, dr, ds, hd, bx, he, am, dt, du int32
	var hf, hg, hh, by, hi, bz, hj, L, hk, dv, hl, dw, hm, hn, A, ho int32
	var dx, dy, hp, hq, bA, bB, dz, dA, dB, dC, dD, Y, an, dE, hr, hs int32
	var ht, hu, dF, hv, dG, dH, dI, dJ, aH, hw, dK, dL, dM, hx, hy, hz int32
	var hA, dN, dO, hB, dP, hC, hD, dQ, hE, hF, dR, hG, bC, hH, dS, hI int32
	var hJ, hK, dT, dU, dV, hL, f, Z, hM, ao, hN, hO, bD, hP, hQ, hR int32
	var hS, dW, B, hT, hU, hV, hW, hX, bE, dX, dY, dZ, d0, hY, ap, hZ int32
	var h0, bF, h1, h2, h3, h4, d1, C, h5, h6, h7, h8, h9, bG, d2, d3 int32
	var d4, d5, d6, ia, ib, d7, ic, d8, id, d9, ie, ea, eb, ig, ec, ih int32
	var ed, ii, ee, ef, eg, q, eh, ij, ei, ik, ej, il, im, N, in, ek int32
	var io, el, ip, iq, O, ir, F, em, is, it, bH, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, aI, ex, ey, ez, eA, eB, r, s, t, u, eC int32
	var h, i, j, k, l, n, aJ, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, aq, eO, eP, aK, eQ, eR, eS, eT, aL, eU, eV, eW, bI, bJ int32
	var bK, bL, bM, aM, aN, aO, aP, aQ, aR, eX, eY, ar, as, at, au, P int32
	var eZ, e0, aS, aT, aU, aV, e1, e2, aa, ab, ac, aW, aX, aY, e3, e4 int32
	var D, Q, aZ, e5, e6, a0, e7, e8, av, a1, iu, iv, iw, a2, e9, fa int32
	var a3, fb, fc, fd, aw, ax int32
	var ix int64
	_, _ = fk, iw
	fe = m.G0
	b = fe - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bN = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ff
	ix = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto g
	}
	if ay == 0 {
		goto K
	}
	bO = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto L
	case 2:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 21920
	fi = m.G12
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, az+104287, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 == 0 {
		goto t
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fb {
		goto t
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fc
	if fc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	fd = m.G1
	Fn269(m, fd+52632, 705, fd+2151)
	a = m.M
	aw = b
	ax = 0
i:
	m.G0 = aw + 128
	return ax
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a2 == 0 {
		goto h
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fa
	if fa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 21920
	iu = m.G12
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, a1+104287, b+32)
	a = m.M
	goto g
aJ:
	av = R + 2
	goto e
aK:
	av = R + 3
	goto e
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
aL:
	bd = 0
	fs = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	switch fs + 1 {
	case 0:
		h = d
		i = bd
		j = o
		k = bd
		l = bd
		n = 707
		goto a
	case 1:
		goto aM
	default:
	}
	ft = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[2])))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if b0 == 0 {
		goto aN
	}
	fv = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, e, bZ)
	a = m.M
	v = fv
aO:
	if v != 0 {
		goto aP
	}
	r = d
	s = 0
	t = o
	u = 708
b:
	eC = 0
	h = r
	i = s
	j = t
	k = eC
	l = eC
	n = u
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
u:
	eF = h
	eG = j
	eH = k
	eI = l
	eJ = n
	eK = i
aQ:
	eL = eF
	eM = eG
	eN = eH
	aq = eI
	eO = eJ
	eP = eK
aR:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aq == 0 {
		goto w
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eS {
		goto w
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eT
	if eT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eU {
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eV
	if eV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	eW = m.G1
	Fn269(m, eW+52632, eO, eW+2151)
	a = m.M
	bI = eL
	bJ = eM
	bK = eN
	bL = 0
	bM = eP
aS:
	if bJ == 0 {
		ar = bI
		as = b
		at = bK
		au = bL
		P = bM
		goto y
	}
	aM = bI
	aN = bJ
	aO = b
	aP = bK
	aQ = bL
	aR = bM
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eX {
		ar = aM
		as = aO
		at = aP
		au = aQ
		P = aR
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY
	if eY != 0 {
		ar = aM
		as = aO
		at = aP
		au = aQ
		P = aR
		goto y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ar = aM
	as = aO
	at = aP
	au = aQ
	P = aR
y:
	if P == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if at == 0 {
		aa = ar
		ab = as
		ac = au
		goto k
	}
	aS = ar
	aT = as
	aU = at
	aV = au
aU:
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e1 {
		aa = aS
		ab = aT
		ac = aV
		goto k
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e2
	if e2 != 0 {
		aa = aS
		ab = aT
		ac = aV
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aa = aS
	ab = aT
	ac = aV
k:
	if aa == 0 {
		D = ab
		Q = ac
		goto A
	}
	aW = aa
	aX = ab
	aY = ac
aV:
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e3 {
		D = aX
		Q = aY
		goto A
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e4
	if e4 != 0 {
		D = aX
		Q = aY
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	D = aX
	Q = aY
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+56))
	if aZ == 0 {
		goto B
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e5 {
		goto B
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e6
	if e6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if a0 == 0 {
		aw = D
		ax = Q
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e7 {
		aw = D
		ax = Q
		goto i
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e8
	if e8 != 0 {
		aw = D
		ax = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aw = D
	ax = Q
	goto i
M:
	bT = (2 - l2) & 3
	if bT == 0 {
		bc = l2
		goto aW
	}
	ba = l2
	bb = b + 56 + l2<<2
	bU = bT
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fn == 0 {
		av = ba
		goto e
	}
	bV = ba + 1
	bW = bU + -1
	if bW != 0 {
		ba = bV
		bb = bb + 4
		bU = bW
		goto aX
	}
	bc = bV
aW:
	if uint32(l2+1) < 3 {
		goto j
	}
	R = bc
	S = b + 56 + bc<<2
aY:
	fo = *(*int32)(unsafe.Add(a, uint32(S)))
	if fo == 0 {
		av = R
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fp != 0 {
		goto aZ
	}
	av = R + 1
	goto e
aG:
	a9 = 0
	fl = m.G1
	fm = Fn401(m, l3, bO, b+64, a9, b+56, l2, ay, fl+52982, a9)
	a = m.M
	if fm < a9 {
		goto g
	}
	goto M
K:
	if l2 != 2 {
		goto aI
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bR + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bS + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	goto j
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bQ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = 0
	fg = m.G1
	fh = Fn401(m, l3, bO, b+64, a6, b+56, l2, ay, fg+52982, a6)
	a = m.M
	if fh < a6 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto M
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bP + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	goto L
aZ:
	fq = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fq == 0 {
		goto aJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fr == 0 {
		goto aK
	}
	bX = R + 4
	if bX != 2 {
		R = bX
		S = S + 16
		goto aY
	}
	goto j
N:
	eA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eA {
		goto O
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eB
	if eB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
O:
	h = d
	i = ez
	j = c
	k = 0
	l = ex
	n = ey
	goto a
d:
	hM = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[3])))
	hN = m.G5
	if ao != hN {
		goto a4
	}
	hO = m.G5
	if c != hO {
		goto l
	}
C:
	ig = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < ec {
		goto a5
	}
	ih = m.G10
	*(*int32)(unsafe.Add(a, uint32(ih))) = ec + 1
a5:
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	ii = m.G10
	if 1073741823 < ed {
		q = ii
		goto f
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	ef = m.G10
	if ee != 0 {
		q = ef
		goto f
	}
	eg = ef
a6:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = eg
f:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
a7:
	ij = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[4])))
	ik = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if ej == 0 {
		goto a8
	}
	il = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, d, ei)
	a = m.M
	N = il
a9:
	if N != 0 {
		goto ba
	}
	h = d
	i = q
	j = c
	k = 0
	l = d
	n = 729
	goto a
c:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto P
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hL = m.G5
	f = hL
	Z = 1
	goto d
Q:
	if de == 0 {
		goto c
	}
	gK = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[3])))
	gL = m.G5
	if aj != gL {
		goto bb
	}
	gM = m.G5
	if c == gM {
		goto c
	}
D:
	df = 711
	gR = m.G5
	y = m.Env.PyObject_RichCompare(m, c, aj, int32(3))
	a = m.M
	if y == 0 {
		r = d
		s = gR
		t = c
		u = df
		goto b
	}
	gS = m.G9
	if y == gS {
		goto R
	}
	gT = m.G10
	if y == gT {
		goto R
	}
	gU = m.G5
	if y != gU {
		goto bc
	}
R:
	gV = m.G9
	bu = base.B2i32(y == gV)
bd:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	if dh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	di = 0
	gX = m.G5
	if di <= bu {
		dj = bu
		goto T
	}
	h = d
	i = gX
	j = c
	k = di
	l = 0
	n = df
	goto a
m:
	da = 711
	gD = m.G5
	x = m.Env.PyObject_RichCompare(m, c, ad, int32(3))
	a = m.M
	if x == 0 {
		r = d
		s = gD
		t = c
		u = da
		goto b
	}
	gE = m.G9
	if x == gE {
		goto U
	}
	gF = m.G10
	if x == gF {
		goto U
	}
	gG = m.G5
	if x != gG {
		goto be
	}
U:
	gH = m.G9
	bs = base.B2i32(x == gH)
bf:
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < db {
		goto V
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dc
	if dc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	dd = 0
	gJ = m.G5
	if dd <= bs {
		de = bs
		goto Q
	}
	h = d
	i = gJ
	j = c
	k = dd
	l = 0
	n = da
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b9 = 0
	g = m.Env.PyObject_VectorcallMethod(m, fL, b+64, int32(-2147483646), b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if g != 0 {
		goto bh
	}
	r = d
	s = 0
	t = b9
	u = 731
	goto b
aN:
	fw = m.Env.PyObject_GetAttr(m, e, bZ)
	a = m.M
	v = fw
	goto aO
aP:
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[6])))
	fy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if b2 == 0 {
		goto bi
	}
	fz = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, v, b1)
	a = m.M
	c = fz
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto bk
	}
	b3 = 0
	aI = v
	ex = b3
	ey = 708
	ez = b3
	goto N
bi:
	fA = m.Env.PyObject_GetAttr(m, v, b1)
	a = m.M
	c = fA
	goto bj
bk:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto X
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	fB = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < b6 {
		goto bl
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = b6 + 1
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	fD = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[7])))
	fE = m.G5
	if ad != fE {
		goto bn
	}
	fF = m.G5
	if c != fF {
		goto m
	}
	goto c
bn:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = m.G29
	if be == fG {
		goto m
	}
	fH = m.G28
	if be != fH {
		goto bo
	}
	if c == ad {
		goto c
	}
	goto m
bo:
	fI = m.G27
	if be != fI {
		goto m
	}
	if c == ad {
		goto c
	}
	fJ = m.Env.PyUnicode_Equal(m, c, ad)
	a = m.M
	de = base.B2i32(fJ == 0)
	goto Q
bh:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto Y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+87)))
	if fM&32 == ce {
		goto bp
	}
	fN = m.G5
	if g != fN {
		goto bq
	}
	fO = m.G1
	fP = m.G12
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetString(m, fQ, fO+56954)
	a = m.M
	cg = 0
	fR = m.G5
	r = fR
	s = cg
	t = cg
	u = 734
	goto b
Z:
	br = 0
	eL = g
	eM = br
	eN = br
	aq = c8
	eO = c9
	eP = br
	goto aR
n:
	r = g
	s = 0
	t = aF
	u = aG
	goto b
o:
	aF = 0
	aG = aE
	goto n
bp:
	f2 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[2])))
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cr == 0 {
		goto br
	}
	f4 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, e, cq)
	a = m.M
	w = f4
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w != 0 {
		goto bt
	}
	aE = 735
	goto o
bq:
	fS = m.G11
	if cf != fS {
		goto bu
	}
	bf = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	if bf != 0 {
		T = bf
		goto aa
	}
	ch = 0
bv:
	c8 = ch
	c9 = 734
	goto Z
aa:
	fU = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[8])))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fV)+64))
	if cj == 0 {
		goto bw
	}
	fW = m.G1
	fX = m.Env.Py_EnterRecursiveCall(m, fW+11065)
	a = m.M
	if fX != 0 {
		goto ab
	}
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, e, ci, T)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		cm = ck
		goto ac
	}
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY != 0 {
		goto ab
	}
	fZ = m.G1
	f0 = m.G19
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+43629)
	a = m.M
ab:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	aF = cl
	aG = 734
	goto n
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	fT = m.G11
	bh = Fn255(m, fT, b+68, -2147483647, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	if bh != 0 {
		T = bh
		goto aa
	}
	ch = bg
	goto bv
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	aa = g
	ab = b
	ac = cm
	goto k
bw:
	bi = m.Env.PyObject_Call(m, e, ci, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	if bi != 0 {
		cm = bi
		goto ac
	}
	aE = 734
	goto o
br:
	f5 = m.Env.PyObject_GetAttr(m, e, cq)
	a = m.M
	w = f5
	goto bs
bt:
	f6 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[9])))
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if ct == 0 {
		goto bx
	}
	f8 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, w, cs)
	a = m.M
	p = f8
by:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	if p != 0 {
		goto bz
	}
	c8 = 0
	c9 = 735
	goto Z
bx:
	f9 = m.Env.PyObject_GetAttr(m, w, cs)
	a = m.M
	p = f9
	goto by
bz:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ga = m.G9
	if p == ga {
		goto af
	}
	gb = m.G10
	if p == gb {
		goto af
	}
	gc = m.G5
	if p != gc {
		goto bA
	}
af:
	gd = m.G9
	cy = base.B2i32(p == gd)
bB:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto ag
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if cy == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cB + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	cC = 0
	bj = m.Env.PyObject_VectorcallMethod(m, gf, b+64, int32(-2147483646), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto ah
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bj != 0 {
		goto bE
	}
	aF = cC
	aG = 736
	goto n
bA:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cw <= cx {
		cy = cx
		goto bB
	}
	aF = cw
	aG = 735
	goto n
bC:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bk = gg
bF:
	G = *(*int32)(unsafe.Add(a, uint32(bk)))
	if G == 0 {
		goto bG
	}
	gh = m.G5
	if G != gh {
		goto bH
	}
bG:
	cF = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if cF != 0 {
		bk = cF
		goto bF
	}
	bl = 0
	H = bl
	I = bl
	J = bl
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	gj = m.G11
	aA = Fn255(m, gj, b+68, -2147483647, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	if aA == U {
		goto bJ
	}
	if I == 0 {
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if H == 0 {
		goto F
	}
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if J == 0 {
		goto G
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	V = m.Env.PyDict_Copy(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	if V != 0 {
		goto bK
	}
bL:
	c7 = 0
	h = g
	i = c7
	j = 0
	k = aA
	l = c7
	n = 742
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aW = g
	aX = b
	aY = bj
	goto aV
bH:
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cG + 1
bM:
	bm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cH + 1
bN:
	gi = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	I = bm
	J = gi
	goto bI
bK:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[8])))
	bq = Fn305(m, e, gC, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	if bq == 0 {
		goto bL
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c4 {
		goto ai
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c5
	if c5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c6
	aS = g
	aT = b
	aU = aA
	aV = bq
	goto aU
bJ:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if cO == bn {
		cP = U
		goto bO
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = gk
bO:
	gl = m.G22
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.G12
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = Fn306(m, cP, gp, gm)
	a = m.M
	if gq == 0 {
		Fn456(m, ae, I, H, J)
		a = m.M
		aE = 739
		goto o
	}
	cQ = m.G1
	Fn269(m, cQ+52632, 739, cQ+2151)
	a = m.M
	Fn442(m, ae, b+124, b+116, b+120)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cR {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cR + 1
bP:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[11])))
	E = Fn254(m, gs)
	a = m.M
	if E == 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gu = m.G21
	if gt == gu {
		goto bQ
	}
	K = E
	aB = b + 68
	aC = -2147483648
	ah = 0
H:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = Fn255(m, K, aB, aC, cW)
	a = m.M
	Fn235(m, ah)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	if ai == 0 {
		goto p
	}
	cZ = 0
	Fn304(m, ai, cZ, cZ, W)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto p
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn455(m, aD, b+100, b+96, b+92)
	a = m.M
	Fn442(m, aD, b+112, b+108, b+104)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn456(m, aD, gv, gw, gx)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn294(m, aD, gy, gz, gA)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	Fn456(m, ae, I, H, J)
	a = m.M
	aE = 741
	goto o
bQ:
	af = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS + 1
bR:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cT + 1
bS:
	bo = 1
	bp = b + 64
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cU {
		K = af
		aB = bp
		aC = bo
		ah = ag
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cV
	if cV != 0 {
		K = af
		aB = bp
		aC = bo
		ah = ag
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	K = af
	aB = bp
	aC = bo
	ah = ag
	goto H
be:
	gI = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bs = gI
	goto bf
T:
	if dj == 0 {
		goto c
	}
	gY = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[12])))
	gZ = m.G5
	if ak != gZ {
		goto bT
	}
	g0 = m.G5
	if c != g0 {
		goto q
	}
	al = 0
r:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dq
	hc = m.G5
	dr = 1
	if al == dq {
		f = hc
		Z = dr
		goto d
	}
	ds = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[13])))
	bx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[14])))
	he = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hd, bx, he)
	a = m.M
	if am == 0 {
		goto bU
	}
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dt + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	L = am
bW:
	hk = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[15])))
	hl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dw == 0 {
		goto bX
	}
	hm = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, L, dv)
	a = m.M
	A = hm
bY:
	ho = m.G5
	if A == 0 {
		dT = ho
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hq = m.G21
	if hp == hq {
		goto bZ
	}
	dD = b + 68
	Y = 0
	an = A
	dE = -2147483646
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	hr = m.G42
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hs
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	dF = 0
	hv = Fn255(m, an, dD, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hv
	if Y == dF {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	dI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dI {
		goto ao
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dJ
	if dJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hw = m.G5
	if aH != 0 {
		goto b1
	}
	dK = 0
	eF = d
	eG = c
	eH = dK
	eI = dK
	eJ = 713
	eK = hw
	goto aQ
bb:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G29
	if bt == gN {
		goto D
	}
	gO = m.G28
	if bt != gO {
		goto b2
	}
	if c == aj {
		goto c
	}
	goto D
b2:
	gP = m.G27
	if bt != gP {
		goto D
	}
	if c == aj {
		goto c
	}
	gQ = m.Env.PyUnicode_Equal(m, c, aj)
	a = m.M
	dj = base.B2i32(gQ == 0)
	goto T
bc:
	gW = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bu = gW
	goto bd
b3:
	hb = m.Env.PyUnicode_Equal(m, c, ak)
	a = m.M
	al = base.B2i32(hb == 0)
	goto r
q:
	dk = 711
	g4 = m.G5
	z = m.Env.PyObject_RichCompare(m, c, ak, int32(3))
	a = m.M
	if z == 0 {
		r = d
		s = g4
		t = c
		u = dk
		goto b
	}
	g5 = m.G9
	if z == g5 {
		goto ap
	}
	g6 = m.G10
	if z == g6 {
		goto ap
	}
	g7 = m.G5
	if z != g7 {
		goto b4
	}
ap:
	g8 = m.G9
	bw = base.B2i32(z == g8)
b5:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dn = 0
	ha = m.G5
	if dn <= bw {
		al = bw
		goto r
	}
	h = d
	i = ha
	j = c
	k = dn
	l = 0
	n = dk
	goto a
bT:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = m.G29
	if bv == g1 {
		goto q
	}
	g2 = m.G28
	if bv != g2 {
		goto b6
	}
	if c != ak {
		goto q
	}
	al = 0
	goto r
b6:
	g3 = m.G27
	if bv != g3 {
		goto q
	}
	if c != ak {
		goto b3
	}
	al = 0
	goto r
b4:
	g9 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bw = g9
	goto b5
am:
	r = d
	s = dT
	t = c
	u = 713
	goto b
bU:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ar
	}
	hf = m.G16
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, du, hg)
	a = m.M
	if hh != 0 {
		goto b7
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	hi = m.G5
	h = d
	i = hi
	j = c
	k = by
	l = by
	n = 713
	goto a
ar:
	bz = Fn272(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	hj = m.G5
	if bz == 0 {
		dT = hj
		goto am
	}
	L = bz
	goto bW
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bX:
	hn = m.Env.PyObject_GetAttr(m, L, dv)
	a = m.M
	A = hn
	goto bY
bZ:
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dz + 1
b8:
	dA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dA {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dA + 1
b9:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	dD = b + 64
	Y = bB
	an = bA
	dE = 3
	goto b0
b1:
	dL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dL {
		goto at
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dM
	if dM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hx = m.G9
	if c == hx {
		goto au
	}
	hy = m.G10
	if c == hy {
		goto au
	}
	hz = m.G5
	if c != hz {
		goto ca
	}
au:
	hA = m.G9
	dP = base.B2i32(c == hA)
cb:
	hC = m.G5
	if dP == 0 {
		f = hC
		Z = dr
		goto d
	}
	hD = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < dQ {
		goto cc
	}
	hE = m.G10
	*(*int32)(unsafe.Add(a, uint32(hE))) = dQ + 1
cc:
	hF = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = m.G10
	bC = 0
	if 1073741823 < dR {
		f = hG
		Z = bC
		goto d
	}
	hH = m.G5
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = dS
	hI = m.G10
	if dS != 0 {
		f = hI
		Z = bC
		goto d
	}
	hJ = m.G5
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
	hK = m.G10
	f = hK
	Z = bC
	goto d
ca:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	hB = m.G5
	if dN <= dO {
		dP = dO
		goto cb
	}
	h = d
	i = hB
	j = c
	k = dN
	l = 0
	n = 716
	goto a
av:
	if d0 != 0 {
		goto C
	}
	hY = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[7])))
	hZ = m.G5
	if ap != hZ {
		goto cd
	}
	h0 = m.G5
	if c != h0 {
		goto s
	}
J:
	ic = m.G9
	d8 = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < d8 {
		goto ce
	}
	id = m.G9
	*(*int32)(unsafe.Add(a, uint32(id))) = d8 + 1
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ie = m.G9
	if 1073741823 < d9 {
		q = ie
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	eb = m.G9
	if ea != 0 {
		q = eb
		goto f
	}
	eg = eb
	goto a6
l:
	dW = 719
	B = m.Env.PyObject_RichCompare(m, c, ao, int32(2))
	a = m.M
	if B == 0 {
		r = d
		s = f
		t = c
		u = dW
		goto b
	}
	hT = m.G9
	if B == hT {
		goto aw
	}
	hU = m.G10
	if B == hU {
		goto aw
	}
	hV = m.G5
	if B != hV {
		goto cf
	}
aw:
	hW = m.G9
	bE = base.B2i32(B == hW)
cg:
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	dZ = 0
	if dZ <= bE {
		d0 = bE
		goto av
	}
	h = d
	i = f
	j = c
	k = dZ
	l = 0
	n = dW
	goto a
a4:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hP = m.G29
	if bD == hP {
		goto l
	}
	hQ = m.G28
	if bD != hQ {
		goto ch
	}
	if c == ao {
		goto C
	}
	goto l
ch:
	hR = m.G27
	if bD != hR {
		goto l
	}
	if c == ao {
		goto C
	}
	hS = m.Env.PyUnicode_Equal(m, c, ao)
	a = m.M
	d0 = base.B2i32(hS != 0)
	goto av
cf:
	hX = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bE = hX
	goto cg
ay:
	if d5 != 0 {
		goto J
	}
	if Z == 0 {
		q = f
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ia = m.G5
	if 1073741823 < d6 {
		d7 = ia
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d6 + 1
	ib = m.G5
	d7 = ib
ci:
	aM = d
	aN = c
	aO = b
	aP = 0
	aQ = d
	aR = d7
	goto aT
s:
	d1 = 722
	C = m.Env.PyObject_RichCompare(m, c, ap, int32(2))
	a = m.M
	if C == 0 {
		r = d
		s = f
		t = c
		u = d1
		goto b
	}
	h5 = m.G9
	if C == h5 {
		goto az
	}
	h6 = m.G10
	if C == h6 {
		goto az
	}
	h7 = m.G5
	if C != h7 {
		goto cj
	}
az:
	h8 = m.G9
	bG = base.B2i32(C == h8)
ck:
	d2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d2 {
		goto aA
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d3
	if d3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	d4 = 0
	if d4 <= bG {
		d5 = bG
		goto ay
	}
	h = d
	i = f
	j = c
	k = d4
	l = 0
	n = d1
	goto a
cd:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h1 = m.G29
	if bF == h1 {
		goto s
	}
	h2 = m.G28
	if bF != h2 {
		goto cl
	}
	if c == ap {
		goto J
	}
	goto s
cl:
	h3 = m.G27
	if bF != h3 {
		goto s
	}
	if c == ap {
		goto J
	}
	h4 = m.Env.PyUnicode_Equal(m, c, ap)
	a = m.M
	d5 = base.B2i32(h4 != 0)
	goto ay
cj:
	h9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bG = h9
	goto ck
a8:
	im = m.Env.PyObject_GetAttr(m, d, ei)
	a = m.M
	N = im
	goto a9
ba:
	in = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[17])))
	io = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if el == 0 {
		goto cm
	}
	ip = m.T0[el].(func(*base.Module, int32, int32) int32)(m, d, ek)
	a = m.M
	O = ip
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	if O == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ir = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if F == 0 {
		goto aB
	}
	em = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < em {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = em + 1
co:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[19])))
	bH = m.Env.PyObject_VectorcallMethod(m, it, b+64, int32(-2147483645), F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < en {
		goto aC
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eo
	if eo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		goto aD
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	er = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < er {
		goto aE
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = es
	if es != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eu {
		goto aF
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ev
	if ev != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bH != 0 {
		goto cp
	}
	h = d
	i = q
	j = c
	k = et
	l = 0
	n = 729
	goto a
cm:
	iq = m.Env.PyObject_GetAttr(m, d, ek)
	a = m.M
	O = iq
	goto cn
aB:
	aI = N
	ex = d
	ey = 729
	ez = q
	goto N
cp:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ew
	bI = d
	bJ = c
	bK = ew
	bL = bH
	bM = q
	goto aS
}
func Fn5757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, f9, b, c, ga, gb, bh, b5, gc, gd, ge, b6, b7, gf, bi, gg int32
	var ah, b8, b9, gh, gi, gj, ca, bj, bk, bl, cb, gk, gl, cc, gm, bm int32
	var bn, bo, cd, ce, cf, B, gn, cg, gp, ch, gq, gr, k, ci, cj, ck int32
	var gs, bp, gt, ai, cl, cm, gu, gv, gw, bq, cn, gx, gy, aO, br, co int32
	var cp, cq, cr, cs, aj, ct, cu, gz, gA, cv, gB, aP, cw, cx, bs, cy int32
	var cz, cA, cB, aQ, cC, cD, cE, cF, gC, bt, gD, ak, cG, cH, gE, gF int32
	var gG, cI, bu, C, gH, cJ, gI, cK, gJ, gK, l, aR, cL, cM, gL, gM int32
	var aS, bv, cN, cO, cP, cQ, cR, W, al, cS, bw, D, cT, cU, cV, cW int32
	var am, gN, cX, cY, E, gO, cZ, c0, c1, w, gP, c2, c3, F, c4, c5 int32
	var c6, aT, gQ, G, c7, gR, aU, bx, c8, c9, da, db, an, X, dc, dd int32
	var by, Y, de, df, dg, dh, di, dj, dk, dl, gS, gT, aV, dm, dn, bz int32
	var ao, h, do, dp, gU, bA, H, gV, dq, bB, dr, bC, ds, gW, n, o int32
	var p, s, dt, gX, gY, gZ, du, g0, g1, g2, ap, g3, g4, g5, g6, bD int32
	var dv, aq, Z, bE, dw, dx, g7, bF, aW, dy, f, dz, dA, g8, g9, dB int32
	var dC, ar, dD, ha, dE, bG, dF, dG, as, hb, hc, hd, he, bH, dH, dI int32
	var dJ, hf, hg, hh, at, dK, bI, dL, bJ, dM, dN, bK, bL, dO, dP, dQ int32
	var i, aX, dR, dS, bM, hi, bN, aa, au, dT, dU, dV, dW, bO, hj, dX int32
	var hk, hl, dY, dZ, aY, aZ, a0, d0, d1, a1, d2, d3, d4, q, d5, d6 int32
	var hm, bP, hn, av, d7, d8, ho, hp, hq, d9, t, hr, ea, hs, eb, ht int32
	var hu, j, aw, ec, ed, ee, a2, hv, hw, hx, hy, ef, hz, hA, eg, bQ int32
	var hB, eh, ax, hC, hD, bR, bS, ei, ej, ek, el, ab, ay, em, en, hE int32
	var hF, eo, ep, eq, er, es, et, az, hG, hH, hI, aA, eu, ev, ew, ex int32
	var ac, ey, ez, eA, a3, hJ, hK, bT, bU, eB, eC, eD, eE, eF, eG, eH int32
	var eI, hL, hM, I, bV, bW, eJ, eK, hN, hO, eL, eM, hP, hQ, hR, bX int32
	var bY, eN, aB, aC, bZ, J, K, L, N, O, eO, aD, aE, aF, aG, aH int32
	var aI, eP, eQ, P, Q, R, S, T, eR, eS, eT, eU, eV, eW, eX, x int32
	var aJ, a4, eY, eZ, e0, a5, e1, e2, e3, e4, e5, e6, hS, hT, hU, ad int32
	var hV, e7, hW, hX, hY, e8, hZ, h0, h1, h2, U, e9, fa, fb, fc, fd int32
	var fe, ff, h3, fg, h4, h5, fh, h6, r, aK, ae, y, z, h7, h8, h9 int32
	var ia, ib, b0, fi, fj, ic, id, ie, ig, b1, af, u, v, fk, a6, fl int32
	var fm, fn, fo, aL, a7, fp, fq, a8, fr, fs, ft, a9, fu, fv, fw, ba int32
	var fx, fy, fz, bb, fA, fB, fC, fD, fE, fF, fG, fH, fI, g, ih, fJ int32
	var ii, fK, ij, ik, il, fL, im, in, io, ip, V, fM, fN, b2, fO, fP int32
	var fQ, fR, fS, iq, bc, fT, fU, b3, b4, fV, fW, fX, ir, d, e, bd int32
	var fY, fZ, A, aM, be, f0, f1, bf, f2, f3, f4, f5, is, f6, aN, it int32
	var f7, f8 int32
	var bg int64
	_, _, _ = he, hh, hR
	ag = 0
	f9 = m.G0
	b = f9 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ga {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	default:
		f7 = b
		f8 = ag
	}
aV:
	m.G0 = f7 + 80
	return f8
j:
	it = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	f7 = aN
	f8 = it
	goto aV
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5634(m, l0)
	a = m.M
	aN = b
	goto j
e:
	be = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if be == 0 {
		goto m
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f0 {
		goto m
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f1
	if f1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bf == 0 {
		goto n
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f2 {
		goto n
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f3
	if f3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f4 {
		goto o
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f5
	if f5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	is = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if is == 0 {
		goto k
	}
	Fn5763(m, 0)
	a = m.M
	f6 = m.G1
	Fn5623(m, f6+51518, aM, f6+752)
	a = m.M
	goto k
a:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		A = d
		aM = e
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fY {
		A = d
		aM = e
		goto e
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fZ
	if fZ != 0 {
		A = d
		aM = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	A = d
	aM = e
	goto e
S:
	d = 0
	e = 17
	goto a
f:
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < fX {
		goto k
	}
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(ir))) = fX + 1
	goto k
T:
	if 1073741823 < b4 {
		goto f
	}
	fV = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fV
	if fV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto f
b:
	if g == 0 {
		goto f
	}
	ih = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[20])))
	ii = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(ii)+64))
	if fK != 0 {
		goto aW
	}
	ij = m.Env.PyObject_Call(m, g, fJ, int32(0))
	a = m.M
	V = ij
U:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto V
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	b2 = 0
	fO = 22
	if V == b2 {
		d = b2
		e = fO
		goto a
	}
	fP = Fn5759(m, l0, V, b+76)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		goto W
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	if fP == 1 {
		goto aX
	}
	if fP != 0 {
		d = b2
		e = fO
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(fS)))
	b3 = fS
	b4 = iq
	goto T
X:
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	g = fH
	goto b
aY:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 == 0 {
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fr {
		goto p
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fs
	if fs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ft
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a9 == ft {
		goto q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fu {
		goto q
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fv
	if fv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
q:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba == fw {
		goto r
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fx {
		goto r
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy
	if fy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aK
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	if bb == fA {
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fB {
		goto s
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fC
	if fC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	if y == 0 {
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto t
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if z == 0 {
		g = ae
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		g = ae
		goto b
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fG
	if fG != 0 {
		g = ae
		goto b
	}
	fH = ae
	fI = z
	goto X
c:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = af
	if a6 == 0 {
		goto u
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fl {
		goto u
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fm
	if fm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	fn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fn {
		goto v
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fo
	if fo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aL = 0
	a7 = 22
	if v == aL {
		d = aL
		e = a7
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		d = aL
		e = a7
		goto a
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		d = aL
		e = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = aL
	e = a7
	goto a
w:
	h7 = m.G9
	if r == h7 {
		goto Y
	}
	h8 = m.G10
	if r == h8 {
		goto Y
	}
	h9 = m.G5
	if r != h9 {
		goto aZ
	}
Y:
	ia = m.G9
	b0 = base.B2i32(r == ia)
a0:
	fi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fi {
		goto Z
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fj
	if fj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if b0 < 0 {
		af = aK
		u = y
		v = z
		goto c
	}
	if b0 != 0 {
		goto aY
	}
	ic = m.Env.PyThreadState_Get(m)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5651(m, ic, id, ie, ig)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	af = aK
	u = y
	v = z
	goto c
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 == 0 {
		goto x
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eY {
		goto x
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eZ
	if eZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a5 == e0 {
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e1 {
		goto y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e2
	if e2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	if x == e3 {
		goto z
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		goto z
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e5
	if e5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	e6 = m.G1
	Fn5623(m, e6+51496, aJ, e6+752)
	a = m.M
	Fn5762(m, l1, b+72, b+64, b+68)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hU
	ad = m.Env.PyTuple_FromArray(m, b+52, int32(3))
	a = m.M
	if ad == 0 {
		af = n
		u = o
		v = p
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(hV)+64))
	if e7 != 0 {
		goto a1
	}
	hW = m.Env.PyObject_Call(m, h, ad, int32(0))
	a = m.M
	U = hW
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e9 {
		goto ab
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fa
	if fa != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	fb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fb {
		goto ac
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fc
	if fc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	if U == 0 {
		af = n
		u = o
		v = p
		goto c
	}
	fd = Fn5759(m, l0, U, b+76)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fe {
		goto ad
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ff
	if ff != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	if fd == 1 {
		goto a2
	}
	if fd != 0 {
		af = n
		u = o
		v = p
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fg
	r = h3
	aK = n
	ae = fg
	y = o
	z = p
	goto w
l:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eR
	if T == eR {
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto A
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if P == 0 {
		goto B
	}
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto B
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	if R == 0 {
		x = Q
		aJ = S
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eW {
		x = Q
		aJ = S
		goto g
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eX
	if eX != 0 {
		x = Q
		aJ = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	x = Q
	aJ = S
	goto g
C:
	eP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eP {
		P = aD
		Q = aE
		R = aF
		S = aH
		T = aI
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eQ
	if eQ != 0 {
		P = aD
		Q = aE
		R = aF
		S = aH
		T = aI
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	P = aD
	Q = aE
	R = aF
	S = aH
	T = aI
	goto l
d:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eO == 0 {
		P = J
		Q = K
		R = L
		S = N
		T = O
		goto l
	}
	aD = J
	aE = K
	aF = L
	aG = eO
	aH = N
	aI = O
	goto C
h:
	bZ = 0
	aD = bZ
	aE = aB
	aF = bZ
	aG = aW
	aH = aC
	aI = bZ
	goto C
D:
	eN = 0
	J = eN
	K = q
	L = bX
	N = bY
	O = eN
	goto d
ae:
	bX = 0
	bY = 29
	goto D
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	eL = m.G1
	if aa != 0 {
		goto a4
	}
	eM = 21920
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eL + eM
	hP = m.G22
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, eL+45284, b+32)
	a = m.M
	aB = bO
	aC = dW
	goto h
a6:
	hN = m.G4
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetObject(m, hO, cY)
	a = m.M
	d = am
	e = aR
	goto a
i:
	bV = 0
	bW = 22
	eJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eJ {
		d = bV
		e = bW
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eK
	if eK != 0 {
		d = bV
		e = bW
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = bV
	e = bW
	goto a
a7:
	hL = m.G4
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetObject(m, hM, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	I = w
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < do {
		goto af
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dp
	if dp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = gU
a8:
	H = *(*int32)(unsafe.Add(a, uint32(bA)))
	if H == 0 {
		goto a9
	}
	gV = m.G5
	if H != gV {
		goto ba
	}
a9:
	dq = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dq != 0 {
		bA = dq
		goto a8
	}
	bB = 0
	n = bB
	o = bB
	p = bB
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bz
	s = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	if s == 0 {
		goto F
	}
	dt = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[21])))
	gY = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[22])))
	gZ = m.Env.PyDict_SetItem(m, s, gX, gY)
	a = m.M
	if gZ < 0 {
		goto F
	}
	du = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[23])))
	g1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[24])))
	g2 = m.Env.PyDict_SetItem(m, s, g0, g1)
	a = m.M
	if g2 < 0 {
		goto F
	}
	ap = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[27])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[28])))
	bD = Fn5618(m, ap+761932, 8, g3, c, g4, g5, g6)
	a = m.M
	if bD != 0 {
		goto bc
	}
F:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dv
	x = dv
	aJ = 24
	goto g
ag:
	gH = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[29])))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cK == 0 {
		goto bd
	}
	gJ = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, C, cJ)
	a = m.M
	l = gJ
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	aR = 22
	if l != 0 {
		goto bf
	}
	d = 0
	e = aR
	goto a
ah:
	d = 0
	e = 22
	goto a
ai:
	gn = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[30])))
	gp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if ch == 0 {
		goto bg
	}
	gq = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, B, cg)
	a = m.M
	k = gq
bh:
	if k == 0 {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto aj
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	ck = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[27])))
	bp = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[31])))
	gt = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bp, gt)
	a = m.M
	if ai == 0 {
		goto bi
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cl + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	cn = ai
bk:
	gx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gy = m.G21
	if gx == gy {
		goto bl
	}
	cs = 0
	aj = k
	ct = b + 56
	cu = -2147483646
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gA
	cv = 0
	gB = Fn5617(m, aj, ct, cu, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == cv {
		goto G
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cw {
		goto G
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cx
	if cx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cy = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cy {
		goto ak
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz
	if cz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cA {
		goto al
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cB
	if cB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ != 0 {
		goto bn
	}
	A = 0
	aM = 17
	goto e
aU:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 == 0 {
		goto ah
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf
	b3 = l2
	b4 = cf
	goto T
aT:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bg
	cc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bg
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bg
	bo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm
	if l2 == 0 {
		af = bm
		u = bn
		v = bo
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cd {
		r = l2
		aK = bm
		ae = cc
		y = bn
		z = bo
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cd + 1
	r = l2
	aK = bm
	ae = cc
	y = bn
	z = bo
	goto w
aS:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	if l2 == 0 {
		I = bk
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cb {
		bz = l2
		ao = bl
		h = bk
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cb + 1
	bz = l2
	ao = bl
	h = bk
	goto E
aR:
	gb = m.G5
	if l2 == gb {
		goto bo
	}
	bh = 0
	b5 = 16
	if l2 == bh {
		d = bh
		e = b5
		goto a
	}
	gc = m.G1
	gd = m.G12
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	m.Env.PyErr_SetString(m, ge, gc+57674)
	a = m.M
	d = bh
	e = b5
	goto a
bo:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	b7 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	bi = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[33])))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bi, gg)
	a = m.M
	if ah == b6 {
		goto bp
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b8 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	B = ah
	goto ai
bp:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto am
	}
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, b9, gi)
	a = m.M
	if gj != 0 {
		goto br
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	d = ca
	e = 17
	goto a
am:
	bj = Fn5626(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	if bj != 0 {
		B = bj
		goto ai
	}
	goto S
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bg:
	gr = m.Env.PyObject_GetAttr(m, B, cg)
	a = m.M
	k = gr
	goto bh
bi:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto an
	}
	gu = m.G16
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cm, gv)
	a = m.M
	if gw != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = k
	e = 19
	goto a
an:
	bq = Fn5626(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bq != 0 {
		cn = bq
		goto bk
	}
	d = k
	e = 19
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bl:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < co {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = co + 1
bt:
	cp = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cp {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cp + 1
bu:
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto ao
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	cs = aO
	aj = br
	ct = b + 52
	cu = 3
	goto bm
bn:
	cC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cC {
		goto ap
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cD
	if cD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[27])))
	bt = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[34])))
	gD = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bt, gD)
	a = m.M
	if ak == cE {
		goto bv
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	C = ak
	goto ag
bv:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto aq
	}
	gE = m.G16
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cH, gF)
	a = m.M
	if gG != 0 {
		goto bx
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	d = cI
	e = 22
	goto a
aq:
	bu = Fn5626(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	if bu != 0 {
		C = bu
		goto ag
	}
	goto ah
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bd:
	gK = m.Env.PyObject_GetAttr(m, C, cJ)
	a = m.M
	l = gK
	goto be
bf:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gM = m.G21
	if gL == gM {
		goto by
	}
	cR = b + 56
	W = 0
	al = l
	cS = -2147483648
bz:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	D = Fn5617(m, al, cR, cS, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if W == bw {
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cV {
		goto as
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cW
	if cW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
as:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	if D == am {
		d = am
		e = aR
		goto a
	}
	gN = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[35])))
	E = m.Env.X_PyType_Lookup(m, cX, cY)
	a = m.M
	if E == 0 {
		goto a6
	}
	gO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gO)+136))
	if cZ != 0 {
		goto bA
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c0 {
		w = E
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c0 + 1
	w = E
at:
	gP = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[36])))
	F = m.Env.X_PyType_Lookup(m, c2, c3)
	a = m.M
	if F == 0 {
		goto a7
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+136))
	if c5 != 0 {
		goto bB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c6 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c6 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = F
	c7 = c4
bD:
	gR = m.G21
	if c7 == gR {
		goto bE
	}
	an = G
	X = 0
	dc = b + 56
	dd = -2147483648
bF:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = Fn5617(m, an, dc, dd, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if X == by {
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < de {
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = df
	if df != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		goto au
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dh
	if dh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
au:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	if Y == di {
		I = w
		goto i
	}
	dj = Fn5759(m, l0, Y, b+76)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if dj == 1 {
		goto bG
	}
	if dj != 0 {
		I = w
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = gS
	ao = gT
	h = w
	goto E
by:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cN {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cN + 1
bH:
	cO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cO {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cO + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto aw
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	cR = b + 52
	W = bv
	al = aS
	cS = 1
	goto bz
bA:
	c1 = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, E, D, cX)
	a = m.M
	if c1 == 0 {
		d = am
		e = aR
		goto a
	}
	w = c1
	goto at
bB:
	aT = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, F, D, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	if aT == 0 {
		I = w
		goto i
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	G = aT
	c7 = gQ
	goto bD
bE:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < c8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = c8 + 1
bJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c9 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c9 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < da {
		goto ax
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = db
	if db != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	an = aU
	X = bx
	dc = b + 52
	dd = 1
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aN = b
	goto j
ba:
	dr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dr {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dr + 1
bL:
	bC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ds {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ds + 1
bM:
	gW = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	n = H
	o = bC
	p = gW
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = s
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
	if aq == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bE {
		dx = bE
		goto bN
	}
	dw = bE + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw
	dx = dw
bN:
	g7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if g7 < 1 {
		bT = dx
		bU = Z
		goto ay
	}
	bF = 16
	aW = Z
	dy = 0
bO:
	f = *(*int32)(unsafe.Add(a, uint32(aW+bF)))
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dz + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g8 = m.G31
	if dA == g8 {
		goto bQ
	}
	g9 = m.G32
	if dA != g9 {
		goto bR
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dB != 2 {
		as = dB
		goto az
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		dE = dC
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD + 1
	ha = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dE = ha
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	bG = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dF <= 1073741823 {
		bJ = bG
		dM = dF
		dN = ar
		goto aA
	}
	bK = bG
	bL = ar
aB:
	dO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dO {
		goto aC
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dP
	if dP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aY = bK
	aZ = bL
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	if a0 == 0 {
		goto M
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d2
	if a1 == d2 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d3 {
		goto N
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d4
	if d4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
N:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d5 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = d5 + 1
bT:
	d6 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[27])))
	bP = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[37])))
	hn = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bP, hn)
	a = m.M
	if av == 0 {
		goto bU
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d7 {
		t = av
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = d7 + 1
	t = av
aD:
	hr = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[38])))
	hs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if eb == 0 {
		goto bV
	}
	ht = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, t, ea)
	a = m.M
	j = ht
bW:
	aw = 29
	if j != 0 {
		goto bX
	}
	ec = 0
	J = t
	K = q
	L = ec
	N = aw
	O = ec
	goto d
ay:
	if 1073741823 < bT {
		goto aE
	}
	eB = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aE:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	if o == eC {
		goto O
	}
	eD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eD {
		goto O
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eE
	if eE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if p == 0 {
		g = h
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		g = h
		goto b
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eI
	if eI == 0 {
		fH = h
		fI = p
		goto X
	}
	g = h
	goto b
bY:
	hK = *(*int32)(unsafe.Add(a, uint32(a3)))
	bT = hK
	bU = a3
	goto ay
bR:
	dQ = 28
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto bZ
	}
	aX = 0
	J = aX
	K = aX
	L = aX
	N = dQ
	O = aX
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dM + 1
	bK = bJ
	bL = dN
	goto aB
b0:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	dK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dK {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dK + 1
b1:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741824 <= dL {
		bK = bI
		bL = at
		goto aB
	}
	bJ = bI
	dM = dL
	dN = at
	goto aA
az:
	if as < 3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hb = m.G1
	hc = m.G22
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, hb+104371, b)
	a = m.M
	aB = 0
	aC = 28
	goto h
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dG == 2 {
		goto b0
	}
	as = dG
	goto az
b2:
	bH = 0
	dH = 28
	if as < bH {
		aB = bH
		aC = dH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	dI = m.G1
	if as != 0 {
		goto b3
	}
	dJ = 21920
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dI + dJ
	hf = m.G22
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, dI+45284, b+16)
	a = m.M
	aB = bH
	aC = dH
	goto h
b3:
	dJ = 104833
	goto b4
bZ:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	hi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(hi)+112))
	aa = m.T0[bN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == bM {
		dT = bM
		goto b5
	}
	au = m.T0[bN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if au != 0 {
		goto b6
	}
	dT = 1
b5:
	dU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dU {
		goto aG
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dV
	if dV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	dW = 28
	bO = 0
	hj = Fn5760(m)
	a = m.M
	if hj == bO {
		goto a3
	}
	aB = bO
	aC = dW
	goto h
b6:
	dX = 0
	hk = m.T0[bN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hl = Fn5761(m, hk)
	a = m.M
	if !(dX <= hl) {
		J = 0
		K = au
		L = dX
		N = dQ
		O = i
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dY {
		aY = au
		aZ = aa
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dZ
	if dZ != 0 {
		aY = au
		aZ = aa
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aY = au
	aZ = aa
	goto L
bU:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto b7
	}
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, d8, hp)
	a = m.M
	if hq == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	d9 = Fn5626(m, bP)
	a = m.M
	if d9 == 0 {
		goto ae
	}
	t = d9
	goto aD
bV:
	hu = m.Env.PyObject_GetAttr(m, t, ea)
	a = m.M
	j = hu
	goto bW
bX:
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto aH
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hv = m.G5
	if a2 == hv {
		hw = m.G1
		hx = m.G12
		hy = *(*int32)(unsafe.Add(a, uint32(hx)))
		m.Env.PyErr_SetString(m, hy, hw+56954)
		a = m.M
		ef = 0
		aD = ef
		aE = q
		aF = j
		aG = aW
		aH = 29
		aI = ef
		goto C
	}
	hz = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hA = m.G11
	if hz != hA {
		goto b8
	}
	eg = m.Env.PyDict_Copy(m, a2)
	a = m.M
	if eg != 0 {
		ax = eg
		goto aI
	}
	bX = j
	bY = aw
	goto D
aI:
	hC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hD = m.G21
	if hC == hD {
		goto b9
	}
	ab = 0
	ay = j
	em = -2147483647
	en = b + 56
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	hE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	hF = m.Env.PyObject_VectorcallDict(m, ay, en, em, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hF
	if ab == 0 {
		goto Q
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eo {
		goto Q
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	if ep != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	eq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eq {
		goto aJ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = er
	if er != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aJ:
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aK:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az != 0 {
		goto cb
	}
	bX = 0
	bY = aw
	goto D
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	hB = m.G11
	eh = Fn5617(m, hB, b+56, -2147483647, bQ)
	a = m.M
	if eh != 0 {
		ax = eh
		goto aI
	}
	J = bQ
	K = q
	L = j
	N = aw
	O = 0
	goto d
b9:
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ei {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ei + 1
cc:
	ej = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ej {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ej + 1
cd:
	ek = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ek {
		goto aL
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = el
	if el != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	ab = bS
	ay = bR
	em = 2
	en = b + 52
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	hG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	aA = m.Env.PyObject_VectorcallMethod(m, hI, b+52, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto aM
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	ew = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ew {
		goto aN
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ex
	if ex != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aN:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	if aA == ac {
		J = ac
		K = ac
		L = ac
		N = aw
		O = ac
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ey {
		goto aO
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ez
	if ez != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eA = dy + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hJ = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if eA < hJ {
		bF = bF + 4
		aW = a3
		dy = eA
		goto bO
	}
	goto bY
a4:
	eM = 104833
	goto a5
a1:
	hX = m.G1
	hY = m.Env.Py_EnterRecursiveCall(m, hX+11065)
	a = m.M
	if hY != 0 {
		goto aP
	}
	e8 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, h, ad, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e8 != 0 {
		U = e8
		goto aa
	}
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto aP
	}
	h0 = m.G1
	h1 = m.G19
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+43629)
	a = m.M
aP:
	U = 0
	goto aa
a2:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h5
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fh
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h6
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aN = b
	goto j
aZ:
	ib = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	b0 = ib
	goto a0
aW:
	ik = m.G1
	il = m.Env.Py_EnterRecursiveCall(m, ik+11065)
	a = m.M
	if il != 0 {
		goto aQ
	}
	fL = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, g, fJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fL != 0 {
		V = fL
		goto U
	}
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im != 0 {
		goto aQ
	}
	in = m.G1
	io = m.G19
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	m.Env.PyErr_SetString(m, ip, in+43629)
	a = m.M
aQ:
	V = 0
	goto U
aX:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fT {
		goto R
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fU
	if fU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aN = b
	goto j
}
func Fn8970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fJ, b, b1, aG, b2, bd, b3, be, b4, bf, b5, fK, fL, bg, b6 int32
	var bh, b7, bi, b8, aH, fM, fN, fO, fP, fQ, b9, ca, bj, bk, fR, bl int32
	var bm, W, X, fS, fT, fU, fV, cb, x, cc, Y, cd, fW, fX, ce, e int32
	var cf, cg, bn, ch, ci, fY, fZ, f0, f1, cj, ck, f2, bo, cl, cm, cn int32
	var aI, f3, f4, h, co, cp, f5, cq, bp, f6, f7, f8, f9, ai, bq, cr int32
	var cs, ga, ct, gb, gc, gd, ge, gf, cu, gg, cv, gh, aj, cw, gi, cx int32
	var cy, B, gj, br, L, gk, cz, bs, cA, bt, cB, gl, C, i, j, cC int32
	var gm, bu, gn, ak, cD, cE, gp, gq, gr, cF, o, cG, gs, gt, cH, gu int32
	var gv, gw, Z, gx, gy, bv, bw, cI, cJ, cK, cL, aa, cM, al, cN, c int32
	var cO, cP, cQ, cR, cS, cT, ab, cU, gz, bx, gA, am, cV, cW, gB, gC int32
	var gD, cX, cY, cZ, aJ, c0, p, c1, gE, gF, c2, gG, gH, gI, ac, gJ int32
	var gK, by, bz, c3, c4, c5, c6, c7, an, ad, c8, d, c9, da, db, dc int32
	var dd, de, gL, gM, ao, gN, df, gO, gP, bA, gQ, dg, y, gR, gS, gT int32
	var gU, gV, aK, dh, di, gW, dj, gX, ap, bB, dk, bC, dl, dm, dn, do int32
	var aq, dp, bD, bE, bF, gY, gZ, bG, dq, g0, bH, g1, dr, z, g2, g3 int32
	var g4, g5, g6, aL, ds, dt, g7, g8, g9, du, ha, hb, dv, hc, hd, he int32
	var hf, hg, dw, hh, hi, hj, hk, A, hl, hm, hn, ho, hp, aM, dx, dy int32
	var bI, bJ, D, dz, dA, dB, dC, dD, dE, hq, hr, ar, dF, aN, N, hs int32
	var dG, ht, dH, aO, dI, dJ, dK, dL, hu, dM, hv, dN, hw, hx, dO, dP int32
	var dQ, dR, dS, dT, dU, f, g, k, as, hy, O, E, hz, dV, hA, hB int32
	var hC, hD, hE, bK, dW, bL, dX, hF, dY, bM, dZ, hG, hH, bN, hI, aP int32
	var d0, aQ, d1, d2, d3, aR, d4, d5, d6, d7, d8, d9, ea, aS, eb, ec int32
	var ed, ee, ef, eg, eh, ei, F, G, ej, ek, el, at, em, en, eo, ep int32
	var eq, er, hJ, hK, es, hL, hM, hN, P, et, n, eu, ev, ew, hO, hP int32
	var q, ex, ey, bO, ez, hQ, hR, eA, eB, eC, aT, hS, eD, hT, bP, aU int32
	var aV, aW, eE, aX, l, au, H, Q, hU, hV, eF, hW, bQ, eG, bR, eH int32
	var bS, eI, bT, eJ, eK, hX, hY, hZ, eL, eM, eN, eO, eP, eQ, h0, h1 int32
	var av, eR, eS, r, eT, eU, eV, eW, eX, h2, h3, s, eY, eZ, e0, e1 int32
	var h4, h5, R, e2, bU, e3, e4, e5, h6, bV, h7, bW, e6, e7, aY, ae int32
	var af, e8, e9, aw, ax, S, T, U, fa, t, u, v, fb, fc, fd, fe int32
	var bX, ff, aZ, a0, a1, a2, bY, a3, ay, az, fg, fh, fi, fj, fk, fl int32
	var fm, fn, bZ, a4, a5, fo, fp, fq, fr, fs, ft, I, J, K, aA, aB int32
	var aC, fu, fv, w, V, a6, fw, fx, a7, fy, fz, a8, fA, fB, aD, a9 int32
	var h8, h9, ia, ba, fC, fD, bb, fE, fF, bc, fG, fH, fI, aE, aF int32
	var ib, ic int64
	var id, ie, ag, ah float64
	_, _ = fO, ia
	b0 = 0
	fJ = m.G0
	b = fJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b1 = m.G1
	ib = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ic
	if l3 == b0 {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto m
	}
	if aG == 0 {
		goto Z
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 67651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH + 21920
	fM = m.G12
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aH+104287, b)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
x:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
y:
	fI = m.G1
	Fn8828(m, fI+67617, 211, fI+1834)
	a = m.M
	aE = b
	aF = 0
o:
	m.G0 = aE + 96
	return aF
m:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba == 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fC {
		goto n
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fD
	if fD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 67651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 21920
	h8 = m.G12
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, a9+104287, b+32)
	a = m.M
	goto m
aQ:
	aD = X + 2
	goto k
aR:
	aD = X + 3
	goto k
aS:
	aD = l2 + bk
	goto k
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cc + 1
aT:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cd = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	ce = 0
	e = m.Env.PyObject_VectorcallMethod(m, fX, b+64, int32(-2147483646), ce)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	if e != 0 {
		goto aU
	}
	S = ce
	T = 0
	U = 216
f:
	fa = m.G1
	Fn8828(m, fa+67617, U, fa+1834)
	a = m.M
	t = S
	u = 0
	v = T
g:
	if v == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if t == 0 {
		I = e
		J = b
		K = u
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fd {
		I = e
		J = b
		K = u
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fe
	if fe != 0 {
		I = e
		J = b
		K = u
		goto h
	}
	fq = t
	fr = e
	fs = b
	ft = u
aV:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	I = fr
	J = fs
	K = ft
h:
	if I == 0 {
		w = J
		V = K
		goto A
	}
	aA = I
	aB = J
	aC = K
ad:
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fu {
		w = aB
		V = aC
		goto A
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fv
	if fv != 0 {
		w = aB
		V = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = aB
	V = aC
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+80))
	if a6 == 0 {
		goto B
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if a7 == 0 {
		goto C
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fy {
		goto C
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fz
	if fz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if a8 == 0 {
		aE = w
		aF = V
		goto o
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fA {
		aE = w
		aF = V
		goto o
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fB
	if fB != 0 {
		aE = w
		aF = V
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aE = w
	aF = V
	goto o
ae:
	b9 = 3
	ca = l2 & b9
	if ca == b9 {
		bm = l2
		goto aW
	}
	bj = b + 80 + l2<<2
	bk = 0
aX:
	fR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fR == 0 {
		goto aS
	}
	bl = bk + 1
	if ca^bl != 3 {
		bj = bj + 4
		bk = bl
		goto aX
	}
	bm = l2 + bl
aW:
	if uint32(l2) < 3 {
		goto p
	}
	W = b + 80 + bm<<2
	X = bm
aY:
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	if fS == 0 {
		aD = X
		goto k
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if fT != 0 {
		goto aZ
	}
	aD = X + 1
	goto k
aN:
	fP = m.G1
	fQ = Fn8936(m, l3, b2, b+64, b+80, l2, aG, fP+67651)
	a = m.M
	if fQ < 0 {
		goto m
	}
	goto ae
Z:
	if l2 != 3 {
		goto aP
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b6 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	goto p
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b5 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	fK = m.G1
	fL = Fn8936(m, l3, b2, b+64, b+80, l2, aG, fK+67651)
	a = m.M
	if fL < 0 {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto ae
ab:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	goto aa
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b3 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	goto ab
aZ:
	fU = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if fU == 0 {
		goto aQ
	}
	fV = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if fV == 0 {
		goto aR
	}
	cb = X + 4
	if cb != 3 {
		W = W + 16
		X = cb
		goto aY
	}
	goto p
af:
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		I = e
		J = b
		K = a5
		goto h
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		I = e
		J = b
		K = a5
		goto h
	}
	fq = a4
	fr = e
	fs = b
	ft = a5
	goto aV
ag:
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fh {
		goto ah
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fi
	if fi != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ah:
	if ay == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	fl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fl {
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fm
	if fm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	fn = m.G1
	Fn8828(m, fn+67617, fg, fn+1834)
	a = m.M
	bZ = 0
	if bY == bZ {
		I = e
		J = b
		K = bZ
		goto h
	}
	a4 = bY
	a5 = bZ
	goto af
q:
	bY = aZ
	a3 = a0
	ay = a1
	az = 0
	fg = a2
	goto ag
ai:
	aZ = P
	a0 = n
	a1 = ff
	a2 = bO
	goto q
F:
	a4 = P
	a5 = bX
	goto af
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		ci = bn
		goto a6
	}
	ch = bn + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	ci = ch
a6:
	fY = m.G9
	if e == fY {
		goto aj
	}
	fZ = m.G10
	if e == fZ {
		goto aj
	}
	f0 = m.G5
	if e != f0 {
		goto a7
	}
aj:
	f1 = m.G9
	bo = ci
	cl = base.B2i32(e != f1)
a8:
	if 1073741823 < bo {
		goto ak
	}
	cm = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if cl != 0 {
		goto a9
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
ba:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	h = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), aI)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto al
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	if h != 0 {
		goto bb
	}
	S = aI
	T = 0
	U = 217
	goto f
a7:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if !(cj <= ck) {
		aZ = cj
		a0 = e
		a1 = 0
		a2 = 216
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = f2
	cl = base.B2i32(ck == 0)
	goto a8
l:
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		goto am
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = en
	if en != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	if at == 0 {
		goto bc
	}
	eo = m.G9
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ep {
		aA = e
		aB = b
		aC = eo
		goto ad
	}
	eq = m.G9
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	aA = e
	aB = b
	aC = eq
	goto ad
an:
	at = 1
	goto l
a9:
	cy = b + 68
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(B)+92))
	br = gj
bd:
	L = *(*int32)(unsafe.Add(a, uint32(br)))
	if L == 0 {
		goto be
	}
	gk = m.G5
	if L != gk {
		goto bf
	}
be:
	cz = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cz != 0 {
		br = cz
		goto bd
	}
	bs = 0
	C = bs
	i = bs
	j = bs
bg:
	cC = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[45])))
	bu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[46])))
	gn = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bu, gn)
	a = m.M
	if ak == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		o = ak
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cD + 1
	o = ak
ao:
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gs = m.G11
	gt = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[47])))
	if cG == gs {
		goto bi
	}
	gu = m.G33
	if cG != gu {
		goto bj
	}
bi:
	gv = Fn8951(m, x, cH)
	a = m.M
	Z = gv
bk:
	if Z == 0 {
		goto bl
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gy = m.G21
	if gx == gy {
		goto bm
	}
	aa = 0
	cM = cy
	al = o
	cN = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	c = Fn8834(m, al, cM, cN)
	a = m.M
	if aa == 0 {
		goto G
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cO {
		goto G
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cQ {
		goto ap
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	if cR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto aq
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aq:
	ab = 0
	if c == ab {
		dU = ab
		goto ar
	}
	cU = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[45])))
	bx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[46])))
	gA = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bx, gA)
	a = m.M
	if am == 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		p = am
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cV + 1
	p = am
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gE = m.G11
	gF = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[48])))
	if c1 == gE {
		goto bp
	}
	gG = m.G33
	if c1 != gG {
		goto bq
	}
bp:
	gH = Fn8951(m, Y, c2)
	a = m.M
	ac = gH
br:
	if ac == 0 {
		goto bs
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gK = m.G21
	if gJ == gK {
		goto bt
	}
	c7 = -2147483647
	an = p
	ad = 0
	c8 = cy
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	d = Fn8834(m, an, c8, c7)
	a = m.M
	if ad == 0 {
		goto H
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c9 {
		goto H
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = da
	if da != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		goto at
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dc
	if dc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dd {
		goto au
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = de
	if de != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
au:
	if d != 0 {
		goto bv
	}
	f = 0
	g = c
	k = 225
b:
	as = *(*int32)(unsafe.Add(a, uint32(B)+88))
	hy = m.G34
	if as == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hy)))
	if O != E {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = 0
	aQ = as
bx:
	d1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = C
	if aR == 0 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto K
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		F = f
		G = g
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d8 {
		F = f
		G = g
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	if d9 == 0 {
		eh = f
		ei = g
		goto av
	}
	F = f
	G = g
i:
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ek {
		t = F
		u = ej
		v = G
		goto g
	}
	el = m.G10
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	t = F
	u = el
	v = G
	goto g
bb:
	f5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[49])))
	if h == cq {
		goto an
	}
	bp = 0
	f6 = m.G5
	if h == f6 {
		at = bp
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = m.G27
	if f7 != f8 {
		goto by
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if f9 != 1 {
		at = bp
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bq = ai & 32
	cr = int32(uint32(ai)>>2) & 7
	if cr == 1 {
		goto bz
	}
	if cr != 2 {
		goto bA
	}
	if bq == 0 {
		goto bB
	}
	if ai&64 != 0 {
		goto bC
	}
	cs = 28
bD:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(h+cs))))
	aj = ga
s:
	if aj == 42 {
		goto an
	}
	at = bp
	goto l
by:
	cw = 0
	gi = m.Env.PyObject_RichCompare(m, h, cq, int32(2))
	a = m.M
	cx = Fn8957(m, gi)
	a = m.M
	if cw <= cx {
		at = cx
		goto l
	}
	aZ = 0
	a0 = h
	a1 = cw
	a2 = 217
	goto q
bA:
	if bq == 0 {
		goto bE
	}
	if ai&64 != 0 {
		goto bF
	}
	cu = 28
bG:
	cv = h + cu
bH:
	gh = *(*int32)(unsafe.Add(a, uint32(cv)))
	aj = gh
	goto s
bB:
	ge = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	aj = gf
	goto s
bz:
	if bq == 0 {
		goto bI
	}
	if ai&64 != 0 {
		goto bJ
	}
	ct = 28
bK:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(h+ct))))
	aj = gb
	goto s
bC:
	cs = 20
	goto bD
bI:
	gc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	aj = gd
	goto s
bJ:
	ct = 20
	goto bK
bE:
	gg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cv = gg
	goto bH
bF:
	cu = 20
	goto bG
bf:
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cA + 1
bL:
	bt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cB {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cB + 1
bM:
	gl = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	C = L
	i = bt
	j = gl
	goto bg
av:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	F = eh
	G = ei
	goto i
ar:
	f = dU
	g = 0
	k = 224
	goto b
L:
	dU = 0
	goto ar
bh:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bN
	}
	gp = m.G16
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cE, gq)
	a = m.M
	if gr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	cF = Fn8831(m, bu)
	a = m.M
	if cF == 0 {
		goto L
	}
	o = cF
	goto ao
bj:
	gw = m.Env.PyObject_GetItem(m, x, cH)
	a = m.M
	Z = gw
	goto bk
c:
	if i == 0 {
		goto M
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if C == 0 {
		goto N
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if j == 0 {
		F = d
		G = c
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dS {
		F = d
		G = c
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	if dT != 0 {
		F = d
		G = c
		goto i
	}
	eh = d
	ei = c
	goto av
a:
	hs = m.G9
	dG = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < dG {
		goto bO
	}
	ht = m.G9
	*(*int32)(unsafe.Add(a, uint32(ht))) = dG + 1
bO:
	dH = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = C
	if aO == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dI {
		goto O
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dJ
	if dJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	if i == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	hu = m.G9
	if j == 0 {
		t = d
		u = hu
		v = c
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	hv = m.G9
	if 1073741823 < dM {
		t = d
		u = hv
		v = c
		goto g
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	hw = m.G9
	if dN != 0 {
		t = d
		u = hw
		v = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	hx = m.G9
	t = d
	u = hx
	v = c
	goto g
d:
	if N == 0 {
		goto c
	}
	goto a
t:
	N = int32(uint32(aN^-1) >> 31)
	goto d
Q:
	if ar == 0 {
		goto a
	}
	if ap&2 != 0 {
		goto bP
	}
	dF = ar
bQ:
	aN = dF
	goto t
bR:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = hq - hr
	goto Q
aw:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	f = 0
	g = dC
	k = dE
	goto b
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	aJ = 0
	c0 = 224
	if cZ == aJ {
		dC = aJ
		dD = o
		dE = c0
		goto aw
	}
	f = aJ
	g = aJ
	k = c0
	goto b
bm:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cI {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cI + 1
bS:
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cJ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cJ + 1
bT:
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		goto ax
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	aa = bw
	cM = b + 64
	al = bv
	cN = 2
	goto bn
bo:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ay
	}
	gB = m.G16
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, cW, gC)
	a = m.M
	if gD != 0 {
		goto bU
	}
	f = ab
	g = c
	k = 225
	goto b
ay:
	cX = Fn8831(m, bx)
	a = m.M
	if cX != 0 {
		p = cX
		goto as
	}
	f = ab
	g = c
	k = 225
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bq:
	gI = m.Env.PyObject_GetItem(m, Y, c2)
	a = m.M
	ac = gI
	goto br
bs:
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if dz <= 1073741823 {
		goto bV
	}
	f = ab
	g = c
	k = 225
	goto b
bt:
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c3 + 1
bW:
	c4 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < c4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c4 + 1
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto az
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	c7 = 2
	an = by
	ad = bz
	c8 = b + 64
	goto bu
bv:
	gL = m.G5
	if c == gL {
		goto c
	}
	gM = m.G5
	if d == gM {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G29
	if ao != gN {
		goto bY
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gO = m.G29
	if df != gO {
		goto bZ
	}
	id = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ie = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(id, ie) == 0 {
		goto c
	}
	goto a
aA:
	N = int32(uint32(du^-1) >> 31)
	goto d
e:
	if 0 <= D {
		N = D
		goto d
	}
	f = d
	g = c
	k = 226
	goto b
R:
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	D = bJ
	goto e
j:
	A = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if A != 0 {
		goto b0
	}
	f = d
	g = c
	k = 226
	goto b
bY:
	gW = m.G28
	if ao != gW {
		goto b1
	}
	if c == d {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G28
	if dj != gX {
		goto b2
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != bB {
		goto b3
	}
	aq = int32(uint32(ap) >> 3)
b4:
	if aq == 0 {
		goto a
	}
	if aq == 1 {
		goto bR
	}
	dp = aq<<2 + 8
	bD = aq
	bE = c + dp
	bF = d + dp
b5:
	gY = *(*int32)(unsafe.Add(a, uint32(bE)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = gY - gZ
	if uint32(bD) < 2 {
		ar = bG
		goto Q
	}
	dq = -4
	if bG == 0 {
		bD = bD + -1
		bE = bE + dq
		bF = bF + dq
		goto b5
	}
	ar = bG
	goto Q
bZ:
	gP = m.G28
	if df != gP {
		goto j
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bA) {
		goto b6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ge(ag, base.F64_convert_i32_s(gQ*(1-bA&3))) == 0 {
		goto c
	}
	goto a
b6:
	if uint64(base.I64_reinterpret_f64(ag)<<1) < 18437736874454810624 {
		goto b7
	}
	if base.F64_ge(ag, float64(0)) == 0 {
		goto c
	}
	goto a
b7:
	dg = bA & 3
	if base.F64_ge(ag, float64(0)) == 0 {
		goto b8
	}
	if 1 < uint32(dg) {
		goto a
	}
	if base.F64_lt(ag, float64(1.073741824e+09)) != 0 {
		goto c
	}
b9:
	y = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if y != 0 {
		goto ca
	}
	f = d
	g = c
	k = 226
	goto b
b8:
	if dg == 0 {
		goto c
	}
	if base.F64_gt(ag, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto b9
ca:
	gR = m.G9
	if y == gR {
		goto aB
	}
	gS = m.G10
	if y == gS {
		goto aB
	}
	gT = m.G5
	if y != gT {
		goto cb
	}
aB:
	gU = m.G9
	aK = base.B2i32(y == gU)
cc:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		D = aK
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di == 0 {
		bI = y
		bJ = aK
		goto R
	}
	D = aK
	goto e
cb:
	gV = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aK = gV
	goto cc
b1:
	g7 = m.G27
	if ao != g7 {
		goto cd
	}
	if c == d {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g9 = m.G27
	if g8 != g9 {
		goto j
	}
	du = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if du != -1 {
		goto aA
	}
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto aA
	}
	f = d
	g = c
	k = 226
	goto b
b2:
	g0 = m.G29
	if dj != g0 {
		goto j
	}
	ah = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bH) {
		goto ce
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(ah, base.F64_convert_i32_s(g1*(1-bH&3))) != 0 {
		goto a
	}
	goto c
b3:
	dk = 3
	bC = ap & dk
	dl = bB & dk
	if !(uint32(bC) <= uint32(dl)) {
		aN = -1
		goto t
	}
	if !(uint32(dl) <= uint32(bC)) {
		aN = 1
		goto t
	}
	dm = 3
	dn = int32(uint32(ap) >> (uint(dm) % 32))
	do = (dn - int32(uint32(bB)>>(uint(dm)%32))) * (1 - bC)
	if do != 0 {
		aN = do
		goto t
	}
	aq = dn
	goto b4
ce:
	if uint64(base.I64_reinterpret_f64(ah)<<1) < 18437736874454810624 {
		goto cf
	}
	if base.F64_le(ah, float64(0)) == 0 {
		goto c
	}
	goto a
cf:
	dr = bH & 3
	if base.F64_ge(ah, float64(0)) == 0 {
		goto cg
	}
	if 1 < uint32(dr) {
		goto c
	}
	if base.F64_lt(ah, float64(1.073741824e+09)) != 0 {
		goto a
	}
ch:
	z = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if z != 0 {
		goto ci
	}
	f = d
	g = c
	k = 226
	goto b
cg:
	if dr == 0 {
		goto a
	}
	if base.F64_gt(ah, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto ch
ci:
	g2 = m.G9
	if z == g2 {
		goto aC
	}
	g3 = m.G10
	if z == g3 {
		goto aC
	}
	g4 = m.G5
	if z != g4 {
		goto cj
	}
aC:
	g5 = m.G9
	aL = base.B2i32(z == g5)
ck:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		D = aL
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt == 0 {
		bI = z
		bJ = aL
		goto R
	}
	D = aL
	goto e
cj:
	g6 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	aL = g6
	goto ck
cd:
	hb = m.G35
	if ao != hb {
		goto cl
	}
	if c == d {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = m.G35
	if dv != hc {
		goto cm
	}
	hd = Fn8971(m, c, d)
	a = m.M
	N = hd
	goto d
cl:
	hg = m.G36
	if ao != hg {
		goto j
	}
	if c == d {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hh = m.G36
	if dw != hh {
		goto cn
	}
	hi = Fn8973(m, c, d)
	a = m.M
	N = hi
	goto d
cm:
	he = m.G36
	if dv != he {
		goto j
	}
	hf = Fn8972(m, c, d)
	a = m.M
	N = hf
	goto d
cn:
	hj = m.G35
	if dw != hj {
		goto j
	}
	hk = Fn8974(m, c, d)
	a = m.M
	N = hk
	goto d
b0:
	hl = m.G9
	if A == hl {
		goto aD
	}
	hm = m.G10
	if A == hm {
		goto aD
	}
	hn = m.G5
	if A != hn {
		goto co
	}
aD:
	ho = m.G9
	aM = base.B2i32(A == ho)
cp:
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		D = aM
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		D = aM
		goto e
	}
	bI = A
	bJ = aM
	goto R
co:
	hp = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	aM = hp
	goto cp
bV:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	dB = 225
	if dA != 0 {
		f = ab
		g = c
		k = dB
		goto b
	}
	dC = c
	dD = p
	dE = dB
	goto aw
bP:
	dF = 0 - ar
	goto bQ
r:
	ea = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = C
	if aS == 0 {
		goto S
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
S:
	if i == 0 {
		goto T
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	if j == 0 {
		S = f
		T = g
		U = k
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		S = f
		T = g
		U = k
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eg
	if eg != 0 {
		S = f
		T = g
		U = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	S = f
	T = g
	U = k
	goto f
bw:
	hz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hz)+84))
	if dV&67108864 == 0 {
		goto cq
	}
	hA = Fn8961(m, O, E)
	a = m.M
	bN = hA
aE:
	if bN == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(B)+88))
	aP = hI
aF:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = d0
	if aP == d0 {
		goto I
	}
	aQ = aP
	goto bx
cq:
	hB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+84))
	if -1 < hC {
		goto u
	}
	if -1 < dV {
		goto u
	}
	hD = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if hD&1073741824 == 0 {
		goto u
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if hE&64 == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)+172))
	if bK == 0 {
		goto cr
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if dW < 1 {
		goto r
	}
	bL = bK + 16
	dX = dW
cs:
	hF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hF == E {
		aP = as
		goto aF
	}
	dY = dX + -1
	if dY == 0 {
		goto r
	}
	bL = bL + 4
	dX = dY
	goto cs
u:
	hH = m.Env.PyErr_GivenExceptionMatches(m, O, E)
	a = m.M
	bN = hH
	goto aE
cr:
	bM = O
ct:
	if bM == 0 {
		goto cu
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if dZ != E {
		bM = dZ
		goto ct
	}
	aP = as
	goto aF
cu:
	hG = m.G18
	bN = base.B2i32(E == hG)
	goto aE
bc:
	er = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hJ = m.G11
	hK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[50])))
	if er == hJ {
		goto cv
	}
	hL = m.G33
	if er != hL {
		goto cw
	}
cv:
	hM = Fn8951(m, Y, es)
	a = m.M
	P = hM
cx:
	if P != 0 {
		goto cy
	}
	S = aI
	T = 0
	U = 220
	goto f
cw:
	hN = m.Env.PyObject_GetItem(m, Y, es)
	a = m.M
	P = hN
	goto cx
cy:
	et = 0
	n = m.Env.PyList_New(m, et)
	a = m.M
	if n == 0 {
		eu = m.G1
		Fn8828(m, eu+67617, 221, eu+1834)
		a = m.M
		bX = et
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ev + 1
cz:
	ew = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	q = m.Env.PyObject_VectorcallMethod(m, hP, b+64, int32(-2147483646), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto aG
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	bO = 221
	if q == 0 {
		aZ = P
		a0 = n
		a1 = 0
		a2 = bO
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hQ = m.G32
	if ez == hQ {
		goto cA
	}
	hR = m.G31
	if ez != hR {
		goto cB
	}
cA:
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if eA <= 1073741823 {
		goto cC
	}
	aX = 0
	l = q
	au = 0
U:
	H = 0
	Q = aX
cD:
	if au != 0 {
		goto cE
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hV = m.G32
	eF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hU != hV {
		goto cF
	}
	if eF <= Q {
		goto v
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hW+Q<<2)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if eG < 1073741824 {
		bS = bQ
		eI = eG
		goto aH
	}
	bT = bQ
aI:
	r = bT
	eT = Q + 1
cG:
	if H == 0 {
		goto V
	}
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eU {
		goto V
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eV
	if eV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	eW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eW + 1
cH:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eX
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483647), eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eY {
		goto aJ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eZ
	if eZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	if s != 0 {
		goto cI
	}
	ae = r
	af = 0
W:
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e8 {
		aw = af
		ax = l
		goto w
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e9
	if e9 != 0 {
		aw = af
		ax = l
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aw = af
	ax = l
w:
	bY = P
	a3 = n
	ay = aw
	az = ax
	fg = bO
	goto ag
aK:
	if 1073741823 < bP {
		aX = aU
		l = aV
		au = aW
		goto U
	}
	eE = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eE
	if eE != 0 {
		aX = aU
		l = aV
		au = aW
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aX = aU
	l = aV
	au = aW
	goto U
cB:
	aT = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aT == 0 {
		ff = q
		goto ai
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	if eD == 0 {
		aw = q
		ax = aT
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(q)))
	bP = hT
	aU = -1
	aV = aT
	aW = eD
	goto aK
cC:
	eB = eA + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	eC = 0
	bP = eB
	aU = eC
	aV = q
	aW = eC
	goto aK
cJ:
	ae = r
	af = R
	goto W
cK:
	eS = 0
	if H != 0 {
		ae = H
		af = eS
		goto W
	}
	aw = eS
	ax = l
	goto w
v:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto aL
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	Fn8808(m, H)
	a = m.M
	eN = 0
	eO = m.Env.PySequence_Contains(m, n, P)
	a = m.M
	if eO < eN {
		ff = eN
		goto ai
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto aM
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	h0 = m.G10
	h1 = m.G9
	if eO == 1 {
		goto cL
	}
	av = h0
cM:
	eR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eR {
		bX = av
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eR + 1
	bX = av
	goto F
cE:
	eJ = m.T0[au].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if eJ != 0 {
		r = eJ
		eT = Q
		goto cG
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto v
	}
	hX = m.G23
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn8865(m, eK, hY)
	a = m.M
	if hZ == 0 {
		goto cK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
aH:
	*(*int32)(unsafe.Add(a, uint32(bS))) = eI + 1
	bT = bS
	goto aI
cF:
	if eF <= Q {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l+16+Q<<2)))
	eH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eH {
		bT = bR
		goto aI
	}
	bS = bR
	eI = eH
	goto aH
cL:
	av = h1
	goto cM
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e0 + 1
cN:
	e1 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	R = m.Env.PyObject_VectorcallMethod(m, h5, b+64, int32(-2147483646), int32(0))
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto X
	}
	bU = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		e4 = bU
		goto cO
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3
cO:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e5
	if e5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	if R == 0 {
		ae = r
		af = 0
		goto W
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h6 <= bV {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bV + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+bV<<2))) = R
	aY = 0
Y:
	if aY == 0 {
		H = r
		Q = eT
		goto cD
	}
	goto cJ
cP:
	bW = m.Env.PyList_Append(m, n, R)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		aY = bW
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		aY = bW
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aY = bW
	goto Y
}
func Fn10259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bg, b, bh, P, Q, ac, R, bi, bj, n, A, bk, bl, bm, B int32
	var ad, k, bn, ae, bo, af, bp, C, bq, br, bs, ag, ah, bt, f, ai int32
	var bu, aj, bv, ak, bw, bx, h, al, am, an, by, bz, bA, bB, ao, ap int32
	var aq, ar, as, S, at, au, av, aw, T, ax, ay, U, az, aA, aB, aC int32
	var bC, i, bD, aD, bE, aE, bF, bG, c, x, V, bH, aF, aG, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, D, bT, E, W, aH, d, bU int32
	var aI, bV, aJ, bW, bX, e, aK, X, Y, bY, aL, aM, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, F, aN, aO, aP, ca, G, Z, aQ, g int32
	var cb, cc, aa, r, cd, ce, l, aR, aS, cf, cg, ch, j, aT, y, ci int32
	var cj, ck, cl, cm, aU, aV, cn, co, cp, cq, aW, H, I, J, K, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, s, t, u, o, v, w int32
	var a8, L, N, a9, ba, p, q, bb, bc, O, bd, be, bf, z int32
	var cr int64
	_, _ = bm, bs
	ab = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bh = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == ab {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 104833
	bq = m.G12
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, C+104287, b)
	a = m.M
a:
	bf = m.G1
	Fn10080(m, bf+86104, 601, bf+2360)
	a = m.M
	z = 0
c:
	m.G0 = b + 112
	return z
k:
	ai = 0
	if f != 0 {
		goto B
	}
	am = 602
C:
	an = 0
	aq = an
	ar = an
	as = am
D:
	S = 0
	s = aq
	t = S
	u = ar
	o = S
	v = as
	w = S
b:
	Fn10064(m, t)
	a = m.M
	Fn10064(m, s)
	a = m.M
	Fn10064(m, u)
	a = m.M
	Fn10064(m, w)
	a = m.M
	a8 = m.G1
	Fn10080(m, a8+86104, v, a8+2360)
	a = m.M
	if f == 0 {
		p = o
		q = ai
		goto e
	}
	L = o
	N = ai
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		p = L
		q = N
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		p = L
		q = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = L
	q = N
e:
	if p == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		z = q
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		z = q
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		z = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	z = q
	goto c
F:
	bt = m.Env.PyObject_GetAttr(m, k, ae)
	a = m.M
	f = bt
	goto k
G:
	if n == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
g:
	bn = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[56])))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if af == 0 {
		goto F
	}
	bp = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	f = bp
	goto k
i:
	if l2 != 1 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	k = B
	goto g
j:
	R = 0
	bi = m.G1
	bj = Fn10172(m, l3, l1+l2<<2, b+64, R, b+60, l2, P, bi+87816, R)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bj < R {
		goto G
	}
	if l2 != 0 {
		k = n
		goto g
	}
	if n != 0 {
		k = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 104833
	bk = m.G12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, A+104287, b+32)
	a = m.M
	goto a
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto j
l:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if at == 0 {
		goto J
	}
	aw = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[59])))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741824 <= ax {
		i = T
		goto n
	}
	aA = aw + 962880
	aB = ax
	aC = T
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	i = bC
n:
	bD = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[60])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aE == 0 {
		goto L
	}
	bF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, f, aD)
	a = m.M
	c = bF
M:
	x = 604
	if c != 0 {
		goto N
	}
	aK = 0
O:
	X = 0
	s = aK
	t = X
	u = X
	o = i
	v = x
	w = X
	goto b
P:
	by = m.G9
	if h == by {
		goto o
	}
	bz = m.G10
	if h == bz {
		goto o
	}
	bA = m.G5
	if h != bA {
		goto Q
	}
o:
	bB = m.G9
	at = base.B2i32(h == bB)
	goto l
B:
	bu = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[57])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ak == 0 {
		goto R
	}
	bw = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, k, aj)
	a = m.M
	h = bw
S:
	al = 603
	if h != 0 {
		goto P
	}
	am = al
	goto C
R:
	bx = m.Env.PyObject_GetAttr(m, k, aj)
	a = m.M
	h = bx
	goto S
Q:
	ao = 0
	ap = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ao <= ap {
		at = ap
		goto l
	}
	aq = h
	ar = ao
	as = al
	goto D
J:
	ay = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[58])))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		i = U
		goto n
	}
	aA = ay + 963036
	aB = az
	aC = U
	goto K
L:
	bG = m.Env.PyObject_GetAttr(m, f, aD)
	a = m.M
	c = bG
	goto M
d:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	r = Fn10092(m, cc, b+68, -2147483647)
	a = m.M
	if r != 0 {
		goto T
	}
	s = d
	t = 0
	u = g
	o = i
	v = x
	w = aa
	goto b
p:
	if 1073741823 < Z {
		g = G
		goto d
	}
	aQ = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		g = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto d
U:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	G = F
	Z = ca
	goto p
q:
	aP = 0
	s = aN
	t = aO
	u = aP
	o = i
	v = x
	w = aP
	goto b
V:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bY = m.G27
	if Y != bY {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL <= 1073741823 {
		goto X
	}
	g = e
	goto d
N:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G27
	if V != bH {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF <= 1073741823 {
		goto Z
	}
	d = c
h:
	bU = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[62])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aJ == 0 {
		goto aa
	}
	bW = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	e = bW
ab:
	if e != 0 {
		goto V
	}
	aK = d
	goto O
r:
	if 1073741823 < W {
		d = E
		goto h
	}
	aH = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		d = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = E
	goto h
Y:
	bI = m.G28
	if V != bI {
		goto ac
	}
	bJ = m.G28
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = bL
s:
	if D != 0 {
		goto ad
	}
	aN = 0
	aO = c
	goto q
Z:
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	E = c
	W = aG
	goto r
ac:
	bM = m.G29
	if V == bM {
		bN = m.G29
		bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
		bP = m.T0[bO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		D = bP
		goto s
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[63])))
	bS = m.Env.PyObject_Format(m, c, bR)
	a = m.M
	D = bS
	goto s
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	E = D
	W = bT
	goto r
aa:
	bX = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	e = bX
	goto ab
W:
	bZ = m.G28
	if Y != bZ {
		goto ae
	}
	b0 = m.G28
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = b2
t:
	if F != 0 {
		goto U
	}
	aN = d
	aO = e
	goto q
X:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	G = e
	Z = aM
	goto p
ae:
	b3 = m.G29
	if Y == b3 {
		b4 = m.G29
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)+44))
		b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = b6
		goto t
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[63])))
	b9 = m.Env.PyObject_Format(m, e, b8)
	a = m.M
	F = b9
	goto t
T:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[64])))
	l = m.Env.PyObject_Format(m, r, ce)
	a = m.M
	if l == 0 {
		s = d
		t = r
		u = g
		o = i
		v = x
		w = aa
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	cf = m.G5
	if i != cf {
		j = i
		goto af
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[65])))
	j = ch
af:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 1
ag:
	y = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	aV = 9
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = 25
	I = 31
	J = 2
	K = 7
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aZ = Fn10190(m, b+64, aV, cn+co+cp+cq+aV, aW<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aW)>>(uint(J)%32))&K|(aU<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aU)>>(uint(J)%32))&K)|(aX<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aX)>>(uint(J)%32))&K)|(aY<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(aY)>>(uint(J)%32))&K))
	a = m.M
	if aZ == 0 {
		s = d
		t = j
		u = g
		o = i
		v = x
		w = l
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	L = i
	N = aZ
	goto E
}
func Fn10879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, hb, b, hc, bX, bY, cW, bZ, hd, he, J, br, hf, hg, hh, bs int32
	var cX, aJ, hi, cY, hj, cZ, hk, bt, hl, hm, hn, c0, c1, ho, u, hp int32
	var hq, b0, c2, hr, hs, c3, c4, ht, hu, c5, g, c6, c7, c8, c9, hv int32
	var hw, da, db, bu, dc, hx, b1, bv, dd, hy, de, b2, df, dg, aK, hz int32
	var hA, hB, hC, b3, dh, di, dj, dk, hD, hE, hF, dl, bw, dm, bx, dn int32
	var b4, do, b5, dp, dq, dr, aL, aM, aN, ds, dt, o, b6, du, dv, hG int32
	var dw, hH, by, X, hI, Y, hJ, aO, dx, hK, hL, aP, dy, dz, dA, dB int32
	var dC, dD, c, p, K, dE, dF, dG, dH, hM, hN, dI, h, dJ, dK, dL int32
	var dM, dN, dO, b7, dP, hO, hP, dQ, dR, bz, dS, hQ, b8, bA, dT, hR int32
	var dU, b9, dV, dW, aQ, hS, hT, hU, hV, ca, dX, dY, dZ, hW, hX, hY int32
	var bB, d0, bC, d1, cb, d2, d3, d4, cc, d5, aR, aS, aT, d6, d7, q int32
	var d8, d9, hZ, ea, h0, bD, Z, h1, aa, h2, aU, eb, h3, h4, cd, ec int32
	var ed, ee, ef, eg, eh, e, d, k, ei, ej, h5, h6, h7, h8, ek, el int32
	var em, en, eo, ep, h9, ia, eq, i, er, es, et, ib, ic, eu, ev, bE int32
	var ew, id, ce, bF, ex, ie, ey, cf, ez, eA, aV, ig, ih, ii, ij, cg int32
	var eB, eC, eD, ik, il, im, bG, eE, bH, eF, ch, eG, eH, ci, eI, eJ int32
	var aW, aX, aY, eK, eL, r, eM, eN, in, io, bI, ab, eO, ip, ac, iq int32
	var aZ, eP, ir, is, eQ, eR, eS, eT, eU, eV, l, v, w, eW, eX, eY int32
	var eZ, it, iu, j, e0, e1, e2, iv, iw, e3, e4, bJ, e5, ix, cj, bK int32
	var e6, iy, e7, ck, e8, e9, a0, iz, iA, iB, iC, fa, fb, iD, iE, iF int32
	var bL, fc, bM, fd, cl, fe, ff, fg, fh, cm, a1, a2, a3, fi, fj, s int32
	var fk, fl, iG, iH, bN, ad, fm, iI, ae, iJ, a4, iK, iL, fn, fo, fp int32
	var fq, fr, fs, L, N, O, ft, fu, fv, fw, fx, fy, fz, fA, iM, iN int32
	var fB, f, fC, fD, fE, iO, iP, fF, fG, bO, fH, iQ, cn, bP, fI, iR int32
	var fJ, co, fK, fL, a5, iS, iT, iU, iV, cp, fM, fN, fO, iW, iX, iY int32
	var bQ, fP, bR, fQ, cq, fR, fS, fT, fU, cr, a6, a7, a8, fV, fW, t int32
	var fX, fY, iZ, i0, bS, P, fZ, i1, af, i2, a9, f0, i3, i4, f1, f2 int32
	var f3, f4, f5, f6, Q, R, S, f7, f8, f9, ga, gb, gc, T, x, n int32
	var i5, i6, i7, i8, gd, ge, i9, gf, ja, gg, jb, gh, jc, jd, G, bT int32
	var gi, gj, bU, cs, ct, gk, gl, gm, je, jf, jg, jh, ji, cu, cv, cw int32
	var gn, gp, jj, jk, jl, jm, jn, cx, cy, cz, gq, gr, jo, jp, jq, jr int32
	var js, cA, cB, cC, cD, cE, gs, gt, gu, cF, cG, cH, cI, cJ, gv, gw int32
	var jt, ju, jv, jw, jx, bV, ag, ah, ai, aj, ak, gx, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, gy, gz, cK, cL, cM int32
	var gA, gB, jy, jz, jA, jB, jC, cN, cO, cP, cQ, cR, cS, cT, cU, F int32
	var al, am, an, H, ao, ap, aq, ar, as, at, au, gC, gD, U, av, aw int32
	var V, ax, ay, az, aA, aB, W, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, y, z, A, B, C, D, E, gS, gT, bp, aC int32
	var aD, aE, aF, aG, aH, aI, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, I, bW, g8, g9, ha, bq int32
	var jD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hh, hn, hC, hF, hV, hY, ij, im, iC, iF, iV, iY, ji, jn, js, jx
	_ = jC
	cV = 0
	hb = m.G0
	b = hb - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	hc = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jD
	if l3 == cV {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX < 0 {
		goto b
	}
	if bX == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt + 36389
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bt + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bt + 104833
	hl = m.G12
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, bt+104287, b+240)
	a = m.M
b:
	ha = m.G1
	Fn10711(m, ha+36354, 229, ha+2414)
	a = m.M
	bq = 0
g:
	m.G0 = b + 304
	return bq
I:
	if u == 0 {
		goto aO
	}
	hp = m.G5
	if u != hp {
		goto aP
	}
	hq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[78])))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		gT = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[78])))
	gT = hs
aQ:
	bp = 0
	aC = bp
	aD = gT
	aE = 0
	aF = bp
	aG = bp
	aH = bp
	aI = bp
J:
	gU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gU {
		goto K
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gV
	if gV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if aE == 0 {
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto o
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gY {
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gZ
	if gZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto q
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aI == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		I = aD
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		I = aD
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		I = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	I = aD
h:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bW == 0 {
		bq = I
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < g8 {
		bq = I
		goto g
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = g9
	if g9 != 0 {
		bq = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bq = I
	goto g
aR:
	ho = m.Env.PyObject_GetAttr(m, aJ, cY)
	a = m.M
	u = ho
	goto I
aS:
	if J == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
t:
	hi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[72])))
	hj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cZ == 0 {
		goto aR
	}
	hk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aJ, cY)
	a = m.M
	u = hk
	goto I
G:
	if l2 != 1 {
		goto aN
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	aJ = bs
	goto t
H:
	bZ = 0
	hd = m.G1
	he = Fn10842(m, l3, l1+l2<<2, b+296, bZ, b+292, l2, bX, hd+36389, bZ)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if he < bZ {
		goto aS
	}
	if l2 != 0 {
		aJ = J
		goto t
	}
	if J != 0 {
		aJ = J
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br + 36389
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = br + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = br + 104833
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+104287, b+272)
	a = m.M
	goto b
aM:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bY
	goto H
a:
	gS = m.G1
	Fn10711(m, gS+36354, C, gS+2414)
	a = m.M
	aC = y
	aD = 0
	aE = z
	aF = A
	aG = B
	aH = D
	aI = E
	goto J
L:
	y = ay
	z = ax
	A = az
	B = av
	C = aw
	D = aA
	E = aB
	goto a
M:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gK
	z = gM
	A = gN
	B = gO
	C = gP
	D = gQ
	E = gR
	goto a
i:
	if V == 0 {
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gE {
		goto u
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gF
	if gF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto v
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if U == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gJ
	if gJ != 0 {
		y = ay
		z = ax
		A = az
		B = av
		C = aw
		D = aA
		E = aB
		goto a
	}
	gK = ay
	gL = U
	gM = ax
	gN = az
	gO = av
	gP = aw
	gQ = aA
	gR = aB
	goto M
c:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	U = ao
	av = au
	aw = an
	V = ap
	ax = aq
	ay = ar
	az = as
	aA = at
	aB = am
	W = al
	goto i
O:
	F = 0
	if cP == F {
		U = F
		av = F
		aw = cO
		V = cQ
		ax = cR
		ay = cS
		az = cT
		aA = cU
		aB = F
		W = F
		goto i
	}
	al = F
	am = F
	an = cO
	H = cP
	ao = F
	ap = cQ
	aq = cR
	ar = cS
	as = cT
	at = cU
	au = F
	goto c
w:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto P
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	jy = Fn10874(m)
	a = m.M
	if jy != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	jz = m.G1
	jA = m.G22
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, jz+45284, b+224)
	a = m.M
aV:
	cN = 0
	cO = 234
	cP = X
	cQ = cM
	cR = cN
	cS = cN
	cT = cN
	cU = 0
	goto O
x:
	gy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gy {
		y = bh
		z = bj
		A = bk
		B = bl
		C = bm
		D = bn
		E = bo
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gz
	if gz == 0 {
		gK = bh
		gL = bi
		gM = bj
		gN = bk
		gO = bl
		gP = bm
		gQ = bn
		gR = bo
		goto M
	}
	y = bh
	z = bj
	A = bk
	B = bl
	C = bm
	D = bn
	E = bo
	goto a
e:
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	bl = 0
	bm = be
	bn = bf
	bo = bg
	goto x
d:
	gx = 0
	ba = ag
	bb = ah
	bc = ai
	bd = aj
	be = ak
	bf = gx
	bg = gx
	goto e
y:
	gv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	jt = Fn10874(m)
	a = m.M
	if jt != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cH
	ju = m.G1
	jv = m.G22
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+45284, b+176)
	a = m.M
aW:
	bV = 0
	U = 0
	av = bV
	aw = 235
	V = cI
	ax = p
	ay = c
	az = bV
	aA = bV
	aB = bV
	W = Z
	goto i
z:
	y = c
	z = k
	A = e
	B = 0
	C = cF
	D = d
	E = cG
	goto a
R:
	if en == 0 {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
aY:
	ep = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	eq = 0
	i = m.Env.PyObject_VectorcallMethod(m, ia, b+296, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto S
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if i != 0 {
		goto aZ
	}
	cF = 237
	cG = eq
	goto z
aO:
	em = m.G1
	Fn10711(m, em+36354, 231, em+2414)
	a = m.M
	I = 0
	goto h
aP:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c3 + 1
a0:
	c4 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = u
	c5 = 0
	g = m.Env.PyObject_VectorcallMethod(m, hu, b+296, int32(-2147483646), c5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto T
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if g != 0 {
		goto a1
	}
	c8 = 0
	dL = c8
	dM = c5
	dN = c8
	dO = 234
a2:
	b7 = 0
	y = dL
	z = dM
	A = dN
	B = b7
	C = dO
	D = b7
	E = b7
	goto a
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hO = m.G31
	if dP == hO {
		goto a4
	}
	hP = m.G32
	if dP != hP {
		goto a5
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 3 {
		aQ = dQ
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dS {
		b8 = dR
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dS + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = hQ
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dT {
		dU = b8
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dU = hR
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dV <= 1073741823 {
		d3 = bA
		d4 = dV
		cc = b9
		d5 = bz
		goto V
	}
	aR = bA
	aS = b9
	aT = bz
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		e = aR
		d = aS
		k = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 == 0 {
		ee = h
		ef = aR
		eg = aS
		eh = aT
		goto X
	}
	e = aR
	d = aS
	k = aT
j:
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	h5 = m.G9
	if e == h5 {
		goto Z
	}
	h6 = m.G10
	if e == h6 {
		goto Z
	}
	h7 = m.G5
	if e != h7 {
		goto a8
	}
Z:
	h8 = m.G9
	en = base.B2i32(e == h8)
	goto R
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G31
	if c9 == hv {
		goto a9
	}
	hw = m.G32
	if c9 != hw {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if da != 3 {
		aK = da
		goto aa
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		b1 = db
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dc + 1
	hx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = hx
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dd {
		de = b1
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = hy
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b2)))
	if df <= 1073741823 {
		b5 = b2
		dp = bv
		dq = df
		dr = bu
		goto ab
	}
	aL = b2
	aM = bv
	aN = bu
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		c = aL
		p = aM
		K = aN
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt == 0 {
		dA = aL
		dB = g
		dC = aM
		dD = aN
		goto ad
	}
	c = aL
	p = aM
	K = aN
k:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bd:
	dH = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	dI = 0
	h = m.Env.PyObject_VectorcallMethod(m, hN, b+296, int32(-2147483646), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if h != 0 {
		goto a3
	}
	dL = c
	dM = p
	dN = dI
	dO = 235
	goto a2
ad:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	p = dC
	K = dD
	goto k
be:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	hG = m.G1
	dw = 0
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	X = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if X != 0 {
		goto bf
	}
	cK = hG + 21920
	cL = 0
	cM = dw
	goto w
ah:
	b6 = 0
	ag = b6
	ah = g
	ai = b6
	aj = b6
	ak = 234
	goto d
ba:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto be
	}
	goto ah
ab:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dq + 1
	aL = b5
	aM = dp
	aN = dr
	goto ac
bg:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dm {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dm + 1
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dn {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dn + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	do = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= do {
		aL = b4
		aM = bx
		aN = bw
		goto ac
	}
	b5 = b4
	dp = bx
	dq = do
	dr = bw
	goto ab
aa:
	if aK < 4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	hz = m.G1
	hA = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+104371, b+192)
	a = m.M
	goto ah
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dg == 3 {
		goto bg
	}
	aK = dg
	goto aa
bj:
	b3 = 0
	dh = 234
	if !(b3 <= aK) {
		di = 0
		ag = di
		ah = g
		ai = b3
		aj = di
		ak = dh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aK
	dj = m.G1
	if aK == 1 {
		goto bk
	}
	dk = 21920
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj + dk
	hD = m.G22
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dj+45284, b+208)
	a = m.M
	dl = 0
	ag = dl
	ah = g
	ai = b3
	aj = dl
	ak = dh
	goto d
bk:
	dk = 104833
	goto bl
bf:
	hI = m.G1
	Y = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Y == 0 {
		cK = hI + 104833
		cL = 1
		cM = dw
		goto w
	}
	hJ = m.G1
	aO = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aO == 0 {
		cK = hJ + 21920
		cL = 2
		cM = Y
		goto w
	}
	dx = 0
	hK = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hL = Fn10872(m, hK, 3)
	a = m.M
	if !(dx <= hL) {
		aP = 0
		al = aO
		am = aP
		an = 234
		H = X
		ao = o
		ap = Y
		aq = dx
		ar = aP
		as = aP
		at = aP
		au = aP
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		c = aO
		p = Y
		K = X
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		c = aO
		p = Y
		K = X
		goto k
	}
	dA = aO
	dB = o
	dC = Y
	dD = X
	goto ad
X:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	e = ef
	d = eg
	k = eh
	goto j
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	hZ = m.G1
	ea = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	Z = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if Z != 0 {
		goto bn
	}
	cH = hZ + 21920
	cI = ea
	cJ = 0
	goto y
aj:
	ag = c
	ah = h
	ai = p
	aj = 0
	ak = 235
	goto d
a5:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q != 0 {
		goto bm
	}
	goto aj
V:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d4 + 1
	aR = d3
	aS = cc
	aT = d5
	goto W
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d0 + 1
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d1 + 1
bq:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d2 {
		aR = bC
		aS = cb
		aT = bB
		goto W
	}
	d3 = bC
	d4 = d2
	cc = cb
	d5 = bB
	goto V
U:
	if aQ < 4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	hS = m.G1
	hT = m.G22
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+104371, b+144)
	a = m.M
	goto aj
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dW == 3 {
		goto bo
	}
	aQ = dW
	goto U
br:
	ca = 0
	dX = 235
	if aQ < ca {
		ag = c
		ah = h
		ai = p
		aj = ca
		ak = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
	dY = m.G1
	if aQ == 1 {
		goto bs
	}
	dZ = 21920
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY + dZ
	hW = m.G22
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, dY+45284, b+160)
	a = m.M
	ag = c
	ah = h
	ai = p
	aj = ca
	ak = dX
	goto d
bs:
	dZ = 104833
	goto bt
bn:
	h1 = m.G1
	aa = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aa == 0 {
		cH = h1 + 104833
		cI = ea
		cJ = 1
		goto y
	}
	h2 = m.G1
	aU = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aU == 0 {
		cH = h2 + 21920
		cI = aa
		cJ = 2
		goto y
	}
	eb = 0
	h3 = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	h4 = Fn10872(m, h3, 3)
	a = m.M
	if !(eb <= h4) {
		cd = 0
		al = Z
		am = cd
		an = 235
		H = aU
		ao = q
		ap = aa
		aq = p
		ar = c
		as = eb
		at = cd
		au = cd
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ee = q
	ef = aa
	eg = aU
	eh = Z
	goto X
a8:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ek <= el {
		en = el
		goto R
	}
	cF = 236
	cG = ek
	goto z
ak:
	ba = c
	bb = gs
	bc = k
	bd = e
	be = gt
	bf = d
	bg = gu
	goto e
A:
	ba = c
	bb = cD
	bc = k
	bd = e
	be = cE
	bf = d
	bg = 0
	goto e
B:
	cO = cA
	cP = cC
	cQ = cB
	cR = k
	cS = c
	cT = e
	cU = d
	goto O
C:
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		goto al
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gr
	if gr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	jo = Fn10874(m)
	a = m.M
	if jo != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	jp = m.G1
	jq = m.G22
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, jp+45284, b+128)
	a = m.M
bu:
	cA = 237
	cB = cz
	cC = ab
	goto B
D:
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gn {
		goto am
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gp
	if gp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	jj = Fn10874(m)
	a = m.M
	if jj != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	jk = m.G1
	jl = m.G22
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+45284, b+80)
	a = m.M
bv:
	U = 0
	av = l
	aw = 238
	V = cu
	ax = w
	ay = c
	az = e
	aA = d
	aB = v
	W = ad
	goto i
E:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	gm = 240
	je = Fn10874(m)
	a = m.M
	if je == 0 {
		goto bw
	}
	cA = gm
	cB = bU
	cC = P
	goto B
f:
	i5 = m.G9
	if n == i5 {
		goto ao
	}
	i6 = m.G10
	if n == i6 {
		goto ao
	}
	i7 = m.G5
	if n != i7 {
		goto bx
	}
ao:
	i8 = m.G9
	ge = base.B2i32(n == i8)
by:
	if ge == 0 {
		goto bz
	}
	G = n
F:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bT != 0 {
		goto bA
	}
	y = c
	z = T
	A = e
	B = G
	C = 243
	D = d
	E = x
	goto a
ap:
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	T = f9
	x = gb
	n = gc
	goto f
aX:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
bB:
	fA = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	fB = 0
	f = m.Env.PyObject_VectorcallMethod(m, iN, b+296, int32(-2147483646), fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if f != 0 {
		goto bC
	}
	cF = 240
	cG = fB
	goto z
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G31
	if et == ib {
		goto bD
	}
	ic = m.G32
	if et != ic {
		goto bE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 3 {
		aV = eu
		goto ar
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ew {
		ce = ev
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = id
bF:
	bF = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ex {
		ey = ce
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ex + 1
	ie = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = ie
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ez <= 1073741823 {
		eH = ez
		ci = cf
		eI = bE
		eJ = bF
		goto as
	}
	aW = cf
	aX = bE
	aY = bF
at:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		l = aW
		v = aX
		w = aY
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL == 0 {
		eS = i
		eT = aW
		eU = aX
		eV = aY
		goto au
	}
	l = aW
	v = aX
	w = aY
l:
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
bH:
	eZ = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	j = m.Env.PyObject_VectorcallMethod(m, iu, b+296, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if j != 0 {
		goto bI
	}
	y = c
	z = w
	A = e
	B = l
	C = 238
	D = d
	E = v
	goto a
au:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	l = eT
	v = eU
	w = eV
	goto l
bJ:
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(io)+112))
	ab = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ab != 0 {
		goto bK
	}
	eO = 0
	cx = in + 21920
	cy = eO
	cz = eO
	goto C
ay:
	cD = i
	cE = 237
	goto A
bE:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r != 0 {
		goto bJ
	}
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eH + 1
	aW = ci
	aX = eI
	aY = eJ
	goto at
bL:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eE {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eE + 1
bM:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eF + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= eG {
		aW = ch
		aX = bG
		aY = bH
		goto at
	}
	eH = eG
	ci = ch
	eI = bG
	eJ = bH
	goto as
ar:
	if aV < 4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	ig = m.G1
	ih = m.G22
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+104371, b+96)
	a = m.M
	goto ay
bD:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eA == 3 {
		goto bL
	}
	aV = eA
	goto ar
bO:
	cg = 0
	eB = 237
	if aV < cg {
		gs = i
		gt = eB
		gu = cg
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	eC = m.G1
	if aV == 1 {
		goto bP
	}
	eD = 21920
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eC + eD
	ik = m.G22
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, eC+45284, b+112)
	a = m.M
	ba = c
	bb = i
	bc = k
	bd = e
	be = eB
	bf = d
	bg = cg
	goto e
bP:
	eD = 104833
	goto bQ
bK:
	ip = m.G1
	ac = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ac == 0 {
		cx = ip + 104833
		cy = 1
		cz = 0
		goto C
	}
	iq = m.G1
	aZ = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aZ == 0 {
		cx = iq + 21920
		cy = 2
		cz = ac
		goto C
	}
	eP = 0
	ir = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	is = Fn10872(m, ir, 3)
	a = m.M
	if !(eP <= is) {
		al = aZ
		am = eP
		an = 237
		H = ab
		ao = r
		ap = ac
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eS = r
	eT = aZ
	eU = ab
	eV = ac
	goto au
bI:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iv = m.G31
	if e2 == iv {
		goto bR
	}
	iw = m.G32
	if e2 != iw {
		goto bS
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3 != 3 {
		a0 = e3
		goto az
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e5 {
		cj = e4
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e5 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = ix
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e6 {
		e7 = cj
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e6 + 1
	iy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e7 = iy
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if e8 <= 1073741823 {
		ff = bK
		fg = e8
		fh = bJ
		cm = ck
		goto aA
	}
	a1 = bK
	a2 = bJ
	a3 = ck
aB:
	fi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fi {
		L = a1
		N = a2
		O = a3
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fj
	if fj == 0 {
		fp = j
		fq = a1
		fr = a2
		fs = a3
		goto aC
	}
	L = a1
	N = a2
	O = a3
m:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto aE
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		T = L
		x = v
		n = O
		goto f
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fy
	if fy == 0 {
		f9 = L
		ga = l
		gb = v
		gc = O
		goto ap
	}
	T = L
	x = v
	n = O
	goto f
aC:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	L = fq
	N = fr
	O = fs
	goto m
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	ad = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ad != 0 {
		goto bW
	}
	fm = 0
	cu = fm
	cv = iG + 21920
	cw = fm
	goto D
aG:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 238
	bn = d
	bo = v
	goto x
bS:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto bV
	}
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fg + 1
	a1 = ff
	a2 = fh
	a3 = cm
	goto aB
bX:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fc + 1
bY:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fd + 1
bZ:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fe {
		a1 = bM
		a2 = bL
		a3 = cl
		goto aB
	}
	ff = bM
	fg = fe
	fh = bL
	cm = cl
	goto aA
az:
	if a0 < 4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	iz = m.G1
	iA = m.G22
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+104371, b+48)
	a = m.M
	goto aG
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e9 == 3 {
		goto bX
	}
	a0 = e9
	goto az
b0:
	if a0 < 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fa = m.G1
	if a0 == 1 {
		goto b2
	}
	fb = 21920
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa + fb
	iD = m.G22
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fa+45284, b+64)
	a = m.M
b1:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 238
	bn = d
	bo = v
	goto x
b2:
	fb = 104833
	goto b3
bW:
	iI = m.G1
	ae = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ae == 0 {
		cu = 0
		cv = iI + 104833
		cw = 1
		goto D
	}
	iJ = m.G1
	a4 = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if a4 == 0 {
		cu = ae
		cv = iJ + 21920
		cw = 2
		goto D
	}
	iK = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn10872(m, iK, 3)
	a = m.M
	if !(0 <= iL) {
		al = ad
		am = v
		an = 238
		H = a4
		ao = s
		ap = ae
		aq = w
		ar = c
		as = e
		at = d
		au = l
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fp = s
	fq = ae
	fr = ad
	fs = a4
	goto aC
bC:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iO = m.G31
	if fE == iO {
		goto b4
	}
	iP = m.G32
	if fE != iP {
		goto b5
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fF != 3 {
		a5 = fF
		goto aH
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fH {
		cn = fG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fH + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = iQ
b6:
	bP = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fI {
		fJ = cn
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fI + 1
	iR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fJ = iR
b7:
	co = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(co)))
	if fK <= 1073741823 {
		fS = bP
		fT = fK
		fU = bO
		cr = co
		goto aI
	}
	a6 = bP
	a7 = bO
	a8 = co
aJ:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		Q = a6
		R = a7
		S = a8
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW == 0 {
		f3 = f
		f4 = a6
		f5 = a7
		f6 = a8
		goto aK
	}
	Q = a6
	R = a7
	S = a8
n:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		T = Q
		x = R
		n = S
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 != 0 {
		T = Q
		x = R
		n = S
		goto f
	}
	f9 = Q
	ga = k
	gb = R
	gc = S
	goto ap
aK:
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	Q = f4
	R = f5
	S = f6
	goto n
b5:
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto b8
	}
	cD = f
	cE = 240
	goto A
aI:
	*(*int32)(unsafe.Add(a, uint32(cr))) = fT + 1
	a6 = fS
	a7 = fU
	a8 = cr
	goto aJ
b9:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fP + 1
ca:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741824 <= fR {
		a6 = bR
		a7 = bQ
		a8 = cq
		goto aJ
	}
	fS = bR
	fT = fR
	fU = bQ
	cr = cq
	goto aI
aH:
	if a5 < 4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iS = m.G1
	iT = m.G22
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+104371, b)
	a = m.M
	cD = f
	cE = 240
	goto A
b4:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fL == 3 {
		goto b9
	}
	a5 = fL
	goto aH
cc:
	cp = 0
	fM = 240
	if a5 < cp {
		gs = f
		gt = fM
		gu = cp
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	fN = m.G1
	if a5 == 1 {
		goto cd
	}
	fO = 21920
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fN + fO
	iW = m.G22
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fN+45284, b+16)
	a = m.M
	ba = c
	bb = f
	bc = k
	bd = e
	be = fM
	bf = d
	bg = cp
	goto e
cd:
	fO = 104833
	goto ce
b8:
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	P = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if P == 0 {
		fZ = 0
		bU = fZ
		cs = iZ + 21920
		ct = fZ
		goto E
	}
	i1 = m.G1
	af = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if af == 0 {
		bU = 0
		cs = i1 + 104833
		ct = 1
		goto E
	}
	i2 = m.G1
	a9 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if a9 == 0 {
		bU = af
		cs = i2 + 21920
		ct = 2
		goto E
	}
	f0 = 0
	i3 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	i4 = Fn10872(m, i3, 3)
	a = m.M
	if !(f0 <= i4) {
		al = a9
		am = f0
		an = 240
		H = P
		ao = t
		ap = af
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f1 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f2
	if f2 != 0 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f3 = t
	f4 = af
	f5 = P
	f6 = a9
	goto aK
bx:
	gd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= gd {
		ge = gd
		goto by
	}
	y = c
	z = T
	A = e
	B = n
	C = 241
	D = d
	E = x
	goto a
bz:
	i9 = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < gf {
		goto cf
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = gf + 1
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(n)))
	jb = m.G5
	if 1073741823 < gg {
		G = jb
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gh
	jc = m.G5
	if gh != 0 {
		G = jc
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	jd = m.G5
	G = jd
	goto F
bA:
	gi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gi {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gi + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = x
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = G
	aC = c
	aD = bT
	aE = T
	aF = e
	aG = G
	aH = d
	aI = x
	goto J
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	jf = m.G1
	jg = m.G22
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+45284, b+32)
	a = m.M
	cA = gm
	cB = bU
	cC = P
	goto B
}
func Fn10881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, hb, b, hc, bX, bY, cW, bZ, hd, he, J, br, hf, hg, hh, bs int32
	var cX, aJ, hi, cY, hj, cZ, hk, bt, hl, hm, hn, c0, c1, ho, u, hp int32
	var hq, b0, c2, hr, hs, c3, c4, ht, hu, c5, g, c6, c7, c8, c9, hv int32
	var hw, da, db, bu, dc, hx, b1, bv, dd, hy, de, b2, df, dg, aK, hz int32
	var hA, hB, hC, b3, dh, di, dj, dk, hD, hE, hF, dl, bw, dm, bx, dn int32
	var b4, do, b5, dp, dq, dr, aL, aM, aN, ds, dt, o, b6, du, dv, hG int32
	var dw, hH, by, X, hI, Y, hJ, aO, dx, hK, hL, aP, dy, dz, dA, dB int32
	var dC, dD, c, p, K, dE, dF, dG, dH, hM, hN, dI, h, dJ, dK, dL int32
	var dM, dN, dO, b7, dP, hO, hP, dQ, dR, bz, dS, hQ, b8, bA, dT, hR int32
	var dU, b9, dV, dW, aQ, hS, hT, hU, hV, ca, dX, dY, dZ, hW, hX, hY int32
	var bB, d0, bC, d1, cb, d2, d3, d4, cc, d5, aR, aS, aT, d6, d7, q int32
	var d8, d9, hZ, ea, h0, bD, Z, h1, aa, h2, aU, eb, h3, h4, cd, ec int32
	var ed, ee, ef, eg, eh, e, d, k, ei, ej, h5, h6, h7, h8, ek, el int32
	var em, en, eo, ep, h9, ia, eq, i, er, es, et, ib, ic, eu, ev, bE int32
	var ew, id, ce, bF, ex, ie, ey, cf, ez, eA, aV, ig, ih, ii, ij, cg int32
	var eB, eC, eD, ik, il, im, bG, eE, bH, eF, ch, eG, eH, ci, eI, eJ int32
	var aW, aX, aY, eK, eL, r, eM, eN, in, io, bI, ab, eO, ip, ac, iq int32
	var aZ, eP, ir, is, eQ, eR, eS, eT, eU, eV, l, v, w, eW, eX, eY int32
	var eZ, it, iu, j, e0, e1, e2, iv, iw, e3, e4, bJ, e5, ix, cj, bK int32
	var e6, iy, e7, ck, e8, e9, a0, iz, iA, iB, iC, fa, fb, iD, iE, iF int32
	var bL, fc, bM, fd, cl, fe, ff, fg, fh, cm, a1, a2, a3, fi, fj, s int32
	var fk, fl, iG, iH, bN, ad, fm, iI, ae, iJ, a4, iK, iL, fn, fo, fp int32
	var fq, fr, fs, L, N, O, ft, fu, fv, fw, fx, fy, fz, fA, iM, iN int32
	var fB, f, fC, fD, fE, iO, iP, fF, fG, bO, fH, iQ, cn, bP, fI, iR int32
	var fJ, co, fK, fL, a5, iS, iT, iU, iV, cp, fM, fN, fO, iW, iX, iY int32
	var bQ, fP, bR, fQ, cq, fR, fS, fT, fU, cr, a6, a7, a8, fV, fW, t int32
	var fX, fY, iZ, i0, bS, P, fZ, i1, af, i2, a9, f0, i3, i4, f1, f2 int32
	var f3, f4, f5, f6, Q, R, S, f7, f8, f9, ga, gb, gc, T, x, n int32
	var i5, i6, i7, i8, gd, ge, i9, gf, ja, gg, jb, gh, jc, jd, G, bT int32
	var gi, gj, bU, cs, ct, gk, gl, gm, je, jf, jg, jh, ji, cu, cv, cw int32
	var gn, gp, jj, jk, jl, jm, jn, cx, cy, cz, gq, gr, jo, jp, jq, jr int32
	var js, cA, cB, cC, cD, cE, gs, gt, gu, cF, cG, cH, cI, cJ, gv, gw int32
	var jt, ju, jv, jw, jx, bV, ag, ah, ai, aj, ak, gx, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, gy, gz, cK, cL, cM int32
	var gA, gB, jy, jz, jA, jB, jC, cN, cO, cP, cQ, cR, cS, cT, cU, F int32
	var al, am, an, H, ao, ap, aq, ar, as, at, au, gC, gD, U, av, aw int32
	var V, ax, ay, az, aA, aB, W, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, y, z, A, B, C, D, E, gS, gT, bp, aC int32
	var aD, aE, aF, aG, aH, aI, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, I, bW, g8, g9, ha, bq int32
	var jD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hh, hn, hC, hF, hV, hY, ij, im, iC, iF, iV, iY, ji, jn, js, jx
	_ = jC
	cV = 0
	hb = m.G0
	b = hb - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	hc = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jD
	if l3 == cV {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX < 0 {
		goto b
	}
	if bX == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt + 36389
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bt + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bt + 104833
	hl = m.G12
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, bt+104287, b+240)
	a = m.M
b:
	ha = m.G1
	Fn10711(m, ha+36307, 263, ha+2414)
	a = m.M
	bq = 0
g:
	m.G0 = b + 304
	return bq
I:
	if u == 0 {
		goto aO
	}
	hp = m.G5
	if u != hp {
		goto aP
	}
	hq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[78])))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		gT = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[78])))
	gT = hs
aQ:
	bp = 0
	aC = bp
	aD = gT
	aE = 0
	aF = bp
	aG = bp
	aH = bp
	aI = bp
J:
	gU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gU {
		goto K
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gV
	if gV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if aE == 0 {
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto o
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gY {
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gZ
	if gZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto q
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aI == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		I = aD
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		I = aD
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		I = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	I = aD
h:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bW == 0 {
		bq = I
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < g8 {
		bq = I
		goto g
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = g9
	if g9 != 0 {
		bq = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bq = I
	goto g
aR:
	ho = m.Env.PyObject_GetAttr(m, aJ, cY)
	a = m.M
	u = ho
	goto I
aS:
	if J == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
t:
	hi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[72])))
	hj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cZ == 0 {
		goto aR
	}
	hk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aJ, cY)
	a = m.M
	u = hk
	goto I
G:
	if l2 != 1 {
		goto aN
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	aJ = bs
	goto t
H:
	bZ = 0
	hd = m.G1
	he = Fn10842(m, l3, l1+l2<<2, b+296, bZ, b+292, l2, bX, hd+36389, bZ)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if he < bZ {
		goto aS
	}
	if l2 != 0 {
		aJ = J
		goto t
	}
	if J != 0 {
		aJ = J
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br + 36389
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = br + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = br + 104833
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+104287, b+272)
	a = m.M
	goto b
aM:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bY
	goto H
a:
	gS = m.G1
	Fn10711(m, gS+36307, C, gS+2414)
	a = m.M
	aC = y
	aD = 0
	aE = z
	aF = A
	aG = B
	aH = D
	aI = E
	goto J
L:
	y = ay
	z = ax
	A = az
	B = av
	C = aw
	D = aA
	E = aB
	goto a
M:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gK
	z = gM
	A = gN
	B = gO
	C = gP
	D = gQ
	E = gR
	goto a
i:
	if V == 0 {
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gE {
		goto u
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gF
	if gF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto v
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if U == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gJ
	if gJ != 0 {
		y = ay
		z = ax
		A = az
		B = av
		C = aw
		D = aA
		E = aB
		goto a
	}
	gK = ay
	gL = U
	gM = ax
	gN = az
	gO = av
	gP = aw
	gQ = aA
	gR = aB
	goto M
c:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	U = ao
	av = au
	aw = an
	V = ap
	ax = aq
	ay = ar
	az = as
	aA = at
	aB = am
	W = al
	goto i
O:
	F = 0
	if cP == F {
		U = F
		av = F
		aw = cO
		V = cQ
		ax = cR
		ay = cS
		az = cT
		aA = cU
		aB = F
		W = F
		goto i
	}
	al = F
	am = F
	an = cO
	H = cP
	ao = F
	ap = cQ
	aq = cR
	ar = cS
	as = cT
	at = cU
	au = F
	goto c
w:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto P
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	jy = Fn10874(m)
	a = m.M
	if jy != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	jz = m.G1
	jA = m.G22
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, jz+45284, b+224)
	a = m.M
aV:
	cN = 0
	cO = 268
	cP = X
	cQ = cM
	cR = cN
	cS = cN
	cT = cN
	cU = 0
	goto O
x:
	gy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gy {
		y = bh
		z = bj
		A = bk
		B = bl
		C = bm
		D = bn
		E = bo
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gz
	if gz == 0 {
		gK = bh
		gL = bi
		gM = bj
		gN = bk
		gO = bl
		gP = bm
		gQ = bn
		gR = bo
		goto M
	}
	y = bh
	z = bj
	A = bk
	B = bl
	C = bm
	D = bn
	E = bo
	goto a
e:
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	bl = 0
	bm = be
	bn = bf
	bo = bg
	goto x
d:
	gx = 0
	ba = ag
	bb = ah
	bc = ai
	bd = aj
	be = ak
	bf = gx
	bg = gx
	goto e
y:
	gv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	jt = Fn10874(m)
	a = m.M
	if jt != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cH
	ju = m.G1
	jv = m.G22
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+45284, b+176)
	a = m.M
aW:
	bV = 0
	U = 0
	av = bV
	aw = 269
	V = cI
	ax = p
	ay = c
	az = bV
	aA = bV
	aB = bV
	W = Z
	goto i
z:
	y = c
	z = k
	A = e
	B = 0
	C = cF
	D = d
	E = cG
	goto a
R:
	if en == 0 {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
aY:
	ep = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	eq = 0
	i = m.Env.PyObject_VectorcallMethod(m, ia, b+296, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto S
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if i != 0 {
		goto aZ
	}
	cF = 271
	cG = eq
	goto z
aO:
	em = m.G1
	Fn10711(m, em+36307, 265, em+2414)
	a = m.M
	I = 0
	goto h
aP:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c3 + 1
a0:
	c4 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = u
	c5 = 0
	g = m.Env.PyObject_VectorcallMethod(m, hu, b+296, int32(-2147483646), c5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto T
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if g != 0 {
		goto a1
	}
	c8 = 0
	dL = c8
	dM = c5
	dN = c8
	dO = 268
a2:
	b7 = 0
	y = dL
	z = dM
	A = dN
	B = b7
	C = dO
	D = b7
	E = b7
	goto a
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hO = m.G31
	if dP == hO {
		goto a4
	}
	hP = m.G32
	if dP != hP {
		goto a5
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 3 {
		aQ = dQ
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dS {
		b8 = dR
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dS + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = hQ
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dT {
		dU = b8
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dU = hR
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dV <= 1073741823 {
		d3 = bA
		d4 = dV
		cc = b9
		d5 = bz
		goto V
	}
	aR = bA
	aS = b9
	aT = bz
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		e = aR
		d = aS
		k = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 == 0 {
		ee = h
		ef = aR
		eg = aS
		eh = aT
		goto X
	}
	e = aR
	d = aS
	k = aT
j:
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	h5 = m.G9
	if e == h5 {
		goto Z
	}
	h6 = m.G10
	if e == h6 {
		goto Z
	}
	h7 = m.G5
	if e != h7 {
		goto a8
	}
Z:
	h8 = m.G9
	en = base.B2i32(e == h8)
	goto R
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G31
	if c9 == hv {
		goto a9
	}
	hw = m.G32
	if c9 != hw {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if da != 3 {
		aK = da
		goto aa
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		b1 = db
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dc + 1
	hx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = hx
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dd {
		de = b1
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = hy
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b2)))
	if df <= 1073741823 {
		b5 = b2
		dp = bv
		dq = df
		dr = bu
		goto ab
	}
	aL = b2
	aM = bv
	aN = bu
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		c = aL
		p = aM
		K = aN
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt == 0 {
		dA = aL
		dB = g
		dC = aM
		dD = aN
		goto ad
	}
	c = aL
	p = aM
	K = aN
k:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bd:
	dH = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	dI = 0
	h = m.Env.PyObject_VectorcallMethod(m, hN, b+296, int32(-2147483646), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if h != 0 {
		goto a3
	}
	dL = c
	dM = p
	dN = dI
	dO = 269
	goto a2
ad:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	p = dC
	K = dD
	goto k
be:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	hG = m.G1
	dw = 0
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	X = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if X != 0 {
		goto bf
	}
	cK = hG + 21920
	cL = 0
	cM = dw
	goto w
ah:
	b6 = 0
	ag = b6
	ah = g
	ai = b6
	aj = b6
	ak = 268
	goto d
ba:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto be
	}
	goto ah
ab:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dq + 1
	aL = b5
	aM = dp
	aN = dr
	goto ac
bg:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dm {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dm + 1
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dn {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dn + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	do = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= do {
		aL = b4
		aM = bx
		aN = bw
		goto ac
	}
	b5 = b4
	dp = bx
	dq = do
	dr = bw
	goto ab
aa:
	if aK < 4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	hz = m.G1
	hA = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+104371, b+192)
	a = m.M
	goto ah
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dg == 3 {
		goto bg
	}
	aK = dg
	goto aa
bj:
	b3 = 0
	dh = 268
	if !(b3 <= aK) {
		di = 0
		ag = di
		ah = g
		ai = b3
		aj = di
		ak = dh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aK
	dj = m.G1
	if aK == 1 {
		goto bk
	}
	dk = 21920
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj + dk
	hD = m.G22
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dj+45284, b+208)
	a = m.M
	dl = 0
	ag = dl
	ah = g
	ai = b3
	aj = dl
	ak = dh
	goto d
bk:
	dk = 104833
	goto bl
bf:
	hI = m.G1
	Y = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Y == 0 {
		cK = hI + 104833
		cL = 1
		cM = dw
		goto w
	}
	hJ = m.G1
	aO = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aO == 0 {
		cK = hJ + 21920
		cL = 2
		cM = Y
		goto w
	}
	dx = 0
	hK = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hL = Fn10872(m, hK, 3)
	a = m.M
	if !(dx <= hL) {
		aP = 0
		al = aO
		am = aP
		an = 268
		H = X
		ao = o
		ap = Y
		aq = dx
		ar = aP
		as = aP
		at = aP
		au = aP
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		c = aO
		p = Y
		K = X
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		c = aO
		p = Y
		K = X
		goto k
	}
	dA = aO
	dB = o
	dC = Y
	dD = X
	goto ad
X:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	e = ef
	d = eg
	k = eh
	goto j
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	hZ = m.G1
	ea = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	Z = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if Z != 0 {
		goto bn
	}
	cH = hZ + 21920
	cI = ea
	cJ = 0
	goto y
aj:
	ag = c
	ah = h
	ai = p
	aj = 0
	ak = 269
	goto d
a5:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q != 0 {
		goto bm
	}
	goto aj
V:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d4 + 1
	aR = d3
	aS = cc
	aT = d5
	goto W
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d0 + 1
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d1 + 1
bq:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d2 {
		aR = bC
		aS = cb
		aT = bB
		goto W
	}
	d3 = bC
	d4 = d2
	cc = cb
	d5 = bB
	goto V
U:
	if aQ < 4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	hS = m.G1
	hT = m.G22
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+104371, b+144)
	a = m.M
	goto aj
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dW == 3 {
		goto bo
	}
	aQ = dW
	goto U
br:
	ca = 0
	dX = 269
	if aQ < ca {
		ag = c
		ah = h
		ai = p
		aj = ca
		ak = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
	dY = m.G1
	if aQ == 1 {
		goto bs
	}
	dZ = 21920
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY + dZ
	hW = m.G22
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, dY+45284, b+160)
	a = m.M
	ag = c
	ah = h
	ai = p
	aj = ca
	ak = dX
	goto d
bs:
	dZ = 104833
	goto bt
bn:
	h1 = m.G1
	aa = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aa == 0 {
		cH = h1 + 104833
		cI = ea
		cJ = 1
		goto y
	}
	h2 = m.G1
	aU = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aU == 0 {
		cH = h2 + 21920
		cI = aa
		cJ = 2
		goto y
	}
	eb = 0
	h3 = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	h4 = Fn10872(m, h3, 3)
	a = m.M
	if !(eb <= h4) {
		cd = 0
		al = Z
		am = cd
		an = 269
		H = aU
		ao = q
		ap = aa
		aq = p
		ar = c
		as = eb
		at = cd
		au = cd
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ee = q
	ef = aa
	eg = aU
	eh = Z
	goto X
a8:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ek <= el {
		en = el
		goto R
	}
	cF = 270
	cG = ek
	goto z
ak:
	ba = c
	bb = gs
	bc = k
	bd = e
	be = gt
	bf = d
	bg = gu
	goto e
A:
	ba = c
	bb = cD
	bc = k
	bd = e
	be = cE
	bf = d
	bg = 0
	goto e
B:
	cO = cA
	cP = cC
	cQ = cB
	cR = k
	cS = c
	cT = e
	cU = d
	goto O
C:
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		goto al
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gr
	if gr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	jo = Fn10874(m)
	a = m.M
	if jo != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	jp = m.G1
	jq = m.G22
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, jp+45284, b+128)
	a = m.M
bu:
	cA = 271
	cB = cz
	cC = ab
	goto B
D:
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gn {
		goto am
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gp
	if gp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	jj = Fn10874(m)
	a = m.M
	if jj != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	jk = m.G1
	jl = m.G22
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+45284, b+80)
	a = m.M
bv:
	U = 0
	av = l
	aw = 272
	V = cu
	ax = w
	ay = c
	az = e
	aA = d
	aB = v
	W = ad
	goto i
E:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	gm = 274
	je = Fn10874(m)
	a = m.M
	if je == 0 {
		goto bw
	}
	cA = gm
	cB = bU
	cC = P
	goto B
f:
	i5 = m.G9
	if n == i5 {
		goto ao
	}
	i6 = m.G10
	if n == i6 {
		goto ao
	}
	i7 = m.G5
	if n != i7 {
		goto bx
	}
ao:
	i8 = m.G9
	ge = base.B2i32(n == i8)
by:
	if ge == 0 {
		goto bz
	}
	G = n
F:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bT != 0 {
		goto bA
	}
	y = c
	z = T
	A = e
	B = G
	C = 277
	D = d
	E = x
	goto a
ap:
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	T = f9
	x = gb
	n = gc
	goto f
aX:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
bB:
	fA = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	fB = 0
	f = m.Env.PyObject_VectorcallMethod(m, iN, b+296, int32(-2147483646), fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if f != 0 {
		goto bC
	}
	cF = 274
	cG = fB
	goto z
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G31
	if et == ib {
		goto bD
	}
	ic = m.G32
	if et != ic {
		goto bE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 3 {
		aV = eu
		goto ar
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ew {
		ce = ev
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = id
bF:
	bF = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ex {
		ey = ce
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ex + 1
	ie = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = ie
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ez <= 1073741823 {
		eH = ez
		ci = cf
		eI = bE
		eJ = bF
		goto as
	}
	aW = cf
	aX = bE
	aY = bF
at:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		l = aW
		v = aX
		w = aY
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL == 0 {
		eS = i
		eT = aW
		eU = aX
		eV = aY
		goto au
	}
	l = aW
	v = aX
	w = aY
l:
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
bH:
	eZ = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	j = m.Env.PyObject_VectorcallMethod(m, iu, b+296, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if j != 0 {
		goto bI
	}
	y = c
	z = w
	A = e
	B = l
	C = 272
	D = d
	E = v
	goto a
au:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	l = eT
	v = eU
	w = eV
	goto l
bJ:
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(io)+112))
	ab = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ab != 0 {
		goto bK
	}
	eO = 0
	cx = in + 21920
	cy = eO
	cz = eO
	goto C
ay:
	cD = i
	cE = 271
	goto A
bE:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r != 0 {
		goto bJ
	}
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eH + 1
	aW = ci
	aX = eI
	aY = eJ
	goto at
bL:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eE {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eE + 1
bM:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eF + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= eG {
		aW = ch
		aX = bG
		aY = bH
		goto at
	}
	eH = eG
	ci = ch
	eI = bG
	eJ = bH
	goto as
ar:
	if aV < 4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	ig = m.G1
	ih = m.G22
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+104371, b+96)
	a = m.M
	goto ay
bD:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eA == 3 {
		goto bL
	}
	aV = eA
	goto ar
bO:
	cg = 0
	eB = 271
	if aV < cg {
		gs = i
		gt = eB
		gu = cg
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	eC = m.G1
	if aV == 1 {
		goto bP
	}
	eD = 21920
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eC + eD
	ik = m.G22
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, eC+45284, b+112)
	a = m.M
	ba = c
	bb = i
	bc = k
	bd = e
	be = eB
	bf = d
	bg = cg
	goto e
bP:
	eD = 104833
	goto bQ
bK:
	ip = m.G1
	ac = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ac == 0 {
		cx = ip + 104833
		cy = 1
		cz = 0
		goto C
	}
	iq = m.G1
	aZ = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aZ == 0 {
		cx = iq + 21920
		cy = 2
		cz = ac
		goto C
	}
	eP = 0
	ir = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	is = Fn10872(m, ir, 3)
	a = m.M
	if !(eP <= is) {
		al = aZ
		am = eP
		an = 271
		H = ab
		ao = r
		ap = ac
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eS = r
	eT = aZ
	eU = ab
	eV = ac
	goto au
bI:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iv = m.G31
	if e2 == iv {
		goto bR
	}
	iw = m.G32
	if e2 != iw {
		goto bS
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3 != 3 {
		a0 = e3
		goto az
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e5 {
		cj = e4
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e5 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = ix
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e6 {
		e7 = cj
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e6 + 1
	iy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e7 = iy
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if e8 <= 1073741823 {
		ff = bK
		fg = e8
		fh = bJ
		cm = ck
		goto aA
	}
	a1 = bK
	a2 = bJ
	a3 = ck
aB:
	fi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fi {
		L = a1
		N = a2
		O = a3
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fj
	if fj == 0 {
		fp = j
		fq = a1
		fr = a2
		fs = a3
		goto aC
	}
	L = a1
	N = a2
	O = a3
m:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto aE
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		T = L
		x = v
		n = O
		goto f
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fy
	if fy == 0 {
		f9 = L
		ga = l
		gb = v
		gc = O
		goto ap
	}
	T = L
	x = v
	n = O
	goto f
aC:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	L = fq
	N = fr
	O = fs
	goto m
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	ad = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ad != 0 {
		goto bW
	}
	fm = 0
	cu = fm
	cv = iG + 21920
	cw = fm
	goto D
aG:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 272
	bn = d
	bo = v
	goto x
bS:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto bV
	}
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fg + 1
	a1 = ff
	a2 = fh
	a3 = cm
	goto aB
bX:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fc + 1
bY:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fd + 1
bZ:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fe {
		a1 = bM
		a2 = bL
		a3 = cl
		goto aB
	}
	ff = bM
	fg = fe
	fh = bL
	cm = cl
	goto aA
az:
	if a0 < 4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	iz = m.G1
	iA = m.G22
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+104371, b+48)
	a = m.M
	goto aG
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e9 == 3 {
		goto bX
	}
	a0 = e9
	goto az
b0:
	if a0 < 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fa = m.G1
	if a0 == 1 {
		goto b2
	}
	fb = 21920
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa + fb
	iD = m.G22
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fa+45284, b+64)
	a = m.M
b1:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 272
	bn = d
	bo = v
	goto x
b2:
	fb = 104833
	goto b3
bW:
	iI = m.G1
	ae = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ae == 0 {
		cu = 0
		cv = iI + 104833
		cw = 1
		goto D
	}
	iJ = m.G1
	a4 = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if a4 == 0 {
		cu = ae
		cv = iJ + 21920
		cw = 2
		goto D
	}
	iK = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn10872(m, iK, 3)
	a = m.M
	if !(0 <= iL) {
		al = ad
		am = v
		an = 272
		H = a4
		ao = s
		ap = ae
		aq = w
		ar = c
		as = e
		at = d
		au = l
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fp = s
	fq = ae
	fr = ad
	fs = a4
	goto aC
bC:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iO = m.G31
	if fE == iO {
		goto b4
	}
	iP = m.G32
	if fE != iP {
		goto b5
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fF != 3 {
		a5 = fF
		goto aH
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fH {
		cn = fG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fH + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = iQ
b6:
	bP = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fI {
		fJ = cn
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fI + 1
	iR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fJ = iR
b7:
	co = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(co)))
	if fK <= 1073741823 {
		fS = bP
		fT = fK
		fU = bO
		cr = co
		goto aI
	}
	a6 = bP
	a7 = bO
	a8 = co
aJ:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		Q = a6
		R = a7
		S = a8
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW == 0 {
		f3 = f
		f4 = a6
		f5 = a7
		f6 = a8
		goto aK
	}
	Q = a6
	R = a7
	S = a8
n:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		T = Q
		x = R
		n = S
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 != 0 {
		T = Q
		x = R
		n = S
		goto f
	}
	f9 = Q
	ga = k
	gb = R
	gc = S
	goto ap
aK:
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	Q = f4
	R = f5
	S = f6
	goto n
b5:
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto b8
	}
	cD = f
	cE = 274
	goto A
aI:
	*(*int32)(unsafe.Add(a, uint32(cr))) = fT + 1
	a6 = fS
	a7 = fU
	a8 = cr
	goto aJ
b9:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fP + 1
ca:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741824 <= fR {
		a6 = bR
		a7 = bQ
		a8 = cq
		goto aJ
	}
	fS = bR
	fT = fR
	fU = bQ
	cr = cq
	goto aI
aH:
	if a5 < 4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iS = m.G1
	iT = m.G22
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+104371, b)
	a = m.M
	cD = f
	cE = 274
	goto A
b4:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fL == 3 {
		goto b9
	}
	a5 = fL
	goto aH
cc:
	cp = 0
	fM = 274
	if a5 < cp {
		gs = f
		gt = fM
		gu = cp
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	fN = m.G1
	if a5 == 1 {
		goto cd
	}
	fO = 21920
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fN + fO
	iW = m.G22
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fN+45284, b+16)
	a = m.M
	ba = c
	bb = f
	bc = k
	bd = e
	be = fM
	bf = d
	bg = cp
	goto e
cd:
	fO = 104833
	goto ce
b8:
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	P = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if P == 0 {
		fZ = 0
		bU = fZ
		cs = iZ + 21920
		ct = fZ
		goto E
	}
	i1 = m.G1
	af = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if af == 0 {
		bU = 0
		cs = i1 + 104833
		ct = 1
		goto E
	}
	i2 = m.G1
	a9 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if a9 == 0 {
		bU = af
		cs = i2 + 21920
		ct = 2
		goto E
	}
	f0 = 0
	i3 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	i4 = Fn10872(m, i3, 3)
	a = m.M
	if !(f0 <= i4) {
		al = a9
		am = f0
		an = 274
		H = P
		ao = t
		ap = af
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f1 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f2
	if f2 != 0 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f3 = t
	f4 = af
	f5 = P
	f6 = a9
	goto aK
bx:
	gd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= gd {
		ge = gd
		goto by
	}
	y = c
	z = T
	A = e
	B = n
	C = 275
	D = d
	E = x
	goto a
bz:
	i9 = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < gf {
		goto cf
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = gf + 1
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(n)))
	jb = m.G5
	if 1073741823 < gg {
		G = jb
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gh
	jc = m.G5
	if gh != 0 {
		G = jc
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	jd = m.G5
	G = jd
	goto F
bA:
	gi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gi {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gi + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = x
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = G
	aC = c
	aD = bT
	aE = T
	aF = e
	aG = G
	aH = d
	aI = x
	goto J
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	jf = m.G1
	jg = m.G22
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+45284, b+32)
	a = m.M
	cA = gm
	cB = bU
	cC = P
	goto B
}
func Fn10897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hd, b, bR, he, c4, bS, bT, c5, bU, c6, bV, c7, bW, hf, hg, c8 int32
	var hh, c9, hi, da, bX, db, hj, dc, hk, dd, bY, de, a4, df, bZ, hl int32
	var a5, hm, hn, ho, a6, dg, dh, b0, a7, di, dj, a8, dk, b1, b2, b3 int32
	var dl, hp, dm, hq, dn, do, hr, dp, hs, dq, dr, a9, ds, g, l, b4 int32
	var i, dt, du, dv, ht, b5, hu, ao, dw, T, hv, dx, dy, dz, hw, hx int32
	var hy, ba, dA, dB, bb, dC, dD, bc, dE, dF, dG, dH, hz, hA, hB, dI int32
	var n, hC, hD, b6, b7, dJ, dK, dL, dM, U, dN, ap, dO, d, dP, dQ int32
	var dR, dS, dT, hE, hF, dU, dV, bd, dW, hG, b8, be, dX, hH, dY, b9 int32
	var dZ, d0, aq, hI, hJ, hK, hL, ca, d1, d2, d3, hM, hN, hO, bf, d4 int32
	var bg, d5, cb, d6, d7, d8, cc, d9, ar, as, at, ea, eb, h, ec, ed int32
	var hP, hQ, bh, V, ee, hR, W, hS, au, ef, hT, hU, cd, eg, eh, ei int32
	var ej, ek, el, X, e, j, em, en, eo, ep, hV, hW, ce, eq, hX, hY int32
	var bi, hZ, er, h0, es, h1, k, et, h2, cf, h3, av, eu, ev, h4, h5 int32
	var h6, ew, o, h7, h8, cg, ch, ex, ey, ez, eA, eB, eC, Y, aw, c int32
	var eD, eE, eF, eG, bj, eH, h9, ia, eI, eJ, bk, eK, ib, ci, bl, eL int32
	var ic, cj, bm, eM, id, ck, bn, eN, ie, cl, bo, eO, ig, eP, cm, eQ int32
	var eR, ax, ih, ii, ij, ik, eS, eT, eU, il, im, in, bp, eV, bq, eW int32
	var br, eX, bs, eY, bt, eZ, cn, e0, e1, e2, e3, e4, co, e5, e6, ay int32
	var az, aA, aB, aC, aD, e7, e8, f, e9, fa, io, ip, F, Z, aE, iq int32
	var cp, p, ir, x, fb, fc, fd, fe, is, G, it, aa, iu, aF, iv, iw int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, y, z, A, B, H, C, fo int32
	var fp, fq, fr, ix, iy, iz, iA, fs, ft, fu, iB, iC, cq, fv, iD, iE int32
	var bu, iF, fw, iG, fx, iH, I, iI, iJ, cr, fy, iK, iL, bv, iM, fz int32
	var iN, fA, iO, J, iP, iQ, cs, fB, iR, iS, bw, iT, fC, iU, fD, iV int32
	var K, iW, iX, ct, fE, iY, iZ, bx, i0, fF, i1, fG, i2, L, i3, i4 int32
	var cu, fH, i5, i6, by, i7, fI, i8, fJ, i9, q, r, s, t, u, fK int32
	var ja, cv, jb, aG, fL, fM, jc, jd, je, fN, v, jf, jg, cw, cx, fO int32
	var fP, fQ, fR, fS, fT, aH, ab, ac, fU, fV, fW, fX, fY, jh, ji, aI int32
	var aJ, fZ, f0, cy, cz, f1, f2, bz, N, bA, D, w, f3, f4, f5, f6 int32
	var f7, f8, jj, f9, jk, ga, jl, jm, gb, gc, cA, bB, bC, bD, bE, bF int32
	var bG, bH, aK, aL, aM, aN, aO, aP, gd, ge, jn, jo, jp, jq, jr, bI int32
	var gf, bJ, gg, gh, gi, gj, gk, gl, gm, gn, gp, cB, cC, cD, gq, gr int32
	var js, jt, ju, jv, jw, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aQ int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aR, gs, gt, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, ad, ae, af, ag, ah, gG, gH, gI, gJ, gK, gL, gM, O int32
	var P, ai, Q, gN, E, cY, cZ, aj, c0, ak, a2, al, am, an, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, c1, c2, c3, bK, bL, bM int32
	var g0, g1, R, S, g2, g3, bN, g4, g5, bO, g6, g7, bP, g8, g9, bQ int32
	var ha, hb, a3 int32
	var hc, jx, jy int64
	_, _, _, _, _, _, _, _, _ = ho, hv, hy, hL, hO, ik, in, jr, jw
	hd = m.G0
	b = hd - 208
	m.G0 = b
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hc
	bR = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = he
	jx = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jy
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < 0 {
		goto l
	}
	if bS == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 53136
	hv = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	dx = T + 5130
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dx
	if l2 < 1 {
		goto aR
	}
	dy = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	if l2 < 1 {
		goto aT
	}
	dz = T + 21920
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	hw = m.G12
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, T+104287, b)
	a = m.M
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dB
	if dB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bc == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	dG = m.G1
	Fn10711(m, dG+53123, 447, dG+2414)
	a = m.M
	a3 = 0
d:
	m.G0 = b + 208
	return a3
e:
	if S == 0 {
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g2 {
		goto p
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g3
	if g3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bN == 0 {
		goto q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g4 {
		goto q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g5
	if g5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bO == 0 {
		goto r
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g6 {
		goto r
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g7
	if g7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == 0 {
		goto s
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g8 {
		goto s
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g9
	if g9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bQ == 0 {
		a3 = R
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ha {
		a3 = R
		goto d
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hb
	if hb != 0 {
		a3 = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	a3 = R
	goto d
X:
	g0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g0 {
		R = bL
		S = bM
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g1
	if g1 != 0 {
		R = bL
		S = bM
		goto e
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	R = bL
	S = bM
	goto e
Y:
	if c1 == 0 {
		R = c2
		S = c3
		goto e
	}
	bK = c1
	bL = c2
	bM = c3
	goto X
t:
	gO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gO {
		goto Z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gP
	if gP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	if aj == 0 {
		goto u
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gQ {
		goto u
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gR
	if gR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if al == 0 {
		goto v
	}
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		goto v
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gT
	if gT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	gU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gU {
		goto w
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gV
	if gV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if an == 0 {
		goto x
	}
	gW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gW {
		goto x
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gX
	if gX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gY {
		goto y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gZ
	if gZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	c1 = cY
	c2 = cZ
	c3 = c0
	goto Y
a:
	gN = m.G1
	Fn10711(m, gN+53123, ai, gN+2414)
	a = m.M
	E = 0
	if Q == E {
		c1 = O
		c2 = E
		c3 = P
		goto Y
	}
	cY = O
	cZ = E
	aj = E
	c0 = P
	ak = E
	a2 = Q
	al = E
	am = E
	an = E
	goto t
aa:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	O = gI
	P = gK
	ai = gL
	Q = gM
	goto a
f:
	gG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gG {
		O = ad
		P = af
		ai = ag
		Q = ah
		goto a
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gH
	if gH != 0 {
		O = ad
		P = af
		ai = ag
		Q = ah
		goto a
	}
	gI = ad
	gJ = ae
	gK = af
	gL = ag
	gM = ah
	goto aa
ab:
	if a1 == 0 {
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gu {
		goto z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gv
	if gv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
z:
	if aV == 0 {
		goto A
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gw {
		goto A
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gx
	if gx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gy {
		goto B
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gz
	if gz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gA {
		goto C
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gB
	if gB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if aS == 0 {
		goto D
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gC {
		goto D
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gD
	if gD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
D:
	if aU != 0 {
		goto aV
	}
	O = aT
	P = aW
	ai = aX
	Q = aY
	goto a
E:
	gs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gs {
		goto ac
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gt
	if gt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ac:
	aS = cW
	aT = cO
	aU = cP
	aV = cQ
	aW = cR
	aX = cS
	aY = cT
	aZ = cU
	a0 = cV
	a1 = cX
	goto ab
ad:
	aQ = 0
	if cN == aQ {
		aS = aQ
		aT = cF
		aU = aQ
		aV = cG
		aW = cH
		aX = cI
		aY = cJ
		aZ = cK
		a0 = cL
		a1 = cM
		goto ab
	}
	cO = cF
	cP = aQ
	cQ = cG
	cR = cH
	cS = cI
	cT = cJ
	cU = cK
	cV = cL
	cW = aQ
	cX = cM
	aR = cN
	goto E
F:
	gq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gq {
		goto ae
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gr
	if gr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	js = Fn10874(m)
	a = m.M
	if js != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cB
	jt = m.G1
	ju = m.G22
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, jt+45284, b+112)
	a = m.M
aW:
	cE = 0
	cF = i
	cG = 0
	cH = g
	cI = 469
	cJ = cE
	cK = cE
	cL = cE
	cM = V
	cN = cD
	goto ad
af:
	gp = m.G1
	Fn10711(m, gp+53123, gj, gp+2414)
	a = m.M
	cY = gg
	cZ = 0
	aj = gh
	c0 = gi
	ak = gk
	a2 = e
	al = gl
	am = gm
	an = gn
	goto t
ag:
	bJ = 0
	gg = k
	gh = bJ
	gi = j
	gj = 472
	gk = gf
	gl = bJ
	gm = bJ
	gn = bJ
	goto af
ah:
	gf = 0
	goto ag
g:
	ad = k
	ae = c
	af = j
	ag = bI
	ah = e
	goto f
b:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto ai
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	jn = Fn10874(m)
	a = m.M
	if jn != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	jo = m.G1
	jp = m.G22
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, jo+45284, b+64)
	a = m.M
aX:
	cF = k
	cG = aL
	cH = j
	cI = 472
	cJ = e
	cK = aN
	cL = aK
	cM = aP
	cN = Z
	goto ad
h:
	gg = H
	gh = bB
	gi = bH
	gj = bC
	gk = bD
	gl = bE
	gm = bF
	gn = bG
	goto af
aj:
	if fu != 0 {
		q = y
		r = z
		s = A
		t = B
		u = C
		goto i
	}
	iB = m.G5
	if C != iB {
		I = C
		goto G
	}
	iC = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[89])))
	fv = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fv {
		bu = cq
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fv + 1
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[89])))
	bu = iE
aY:
	iF = m.G5
	fw = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < fw {
		I = bu
		goto G
	}
	iG = m.G5
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = fx
	if fx != 0 {
		I = bu
		goto G
	}
	iH = m.G5
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
	I = bu
G:
	iI = m.G5
	if y != iI {
		J = y
		goto H
	}
	iJ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[89])))
	fy = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fy {
		bv = cr
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fy + 1
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[89])))
	bv = iL
aZ:
	iM = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < fz {
		J = bv
		goto H
	}
	iN = m.G5
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = fA
	if fA != 0 {
		J = bv
		goto H
	}
	iO = m.G5
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
	J = bv
H:
	iP = m.G5
	if z != iP {
		K = z
		goto I
	}
	iQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[89])))
	fB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fB {
		bw = cs
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fB + 1
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[89])))
	bw = iS
a0:
	iT = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < fC {
		K = bw
		goto I
	}
	iU = m.G5
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = fD
	if fD != 0 {
		K = bw
		goto I
	}
	iV = m.G5
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	K = bw
I:
	iW = m.G5
	if A != iW {
		L = A
		goto J
	}
	iX = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[89])))
	fE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fE {
		bx = ct
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fE + 1
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[89])))
	bx = iZ
a1:
	i0 = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < fF {
		L = bx
		goto J
	}
	i1 = m.G5
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = fG
	if fG != 0 {
		L = bx
		goto J
	}
	i2 = m.G5
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	L = bx
J:
	i3 = m.G5
	if B != i3 {
		q = J
		r = K
		s = L
		t = B
		u = I
		goto i
	}
	i4 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[89])))
	fH = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fH {
		by = cu
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fH + 1
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[89])))
	by = i6
a2:
	i7 = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < fI {
		q = J
		r = K
		s = L
		t = by
		u = I
		goto i
	}
	i8 = m.G5
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = fJ
	if fJ != 0 {
		q = J
		r = K
		s = L
		t = by
		u = I
		goto i
	}
	i9 = m.G5
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
	q = J
	r = K
	s = L
	t = by
	u = I
i:
	fK = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[87])))
	cv = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[90])))
	jb = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cv, jb)
	a = m.M
	if aG == 0 {
		goto a3
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fL {
		v = aG
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fL + 1
	v = aG
ak:
	jf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jg = m.G21
	if jf == jg {
		goto a4
	}
	fS = -2147483642
	fT = b + 176 | 4
	aH = v
	ab = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = Fn10701(m, aH, fT, fS)
	a = m.M
	if ab == 0 {
		goto K
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fU {
		goto K
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fV
	if fV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
al:
	if ac != 0 {
		goto a6
	}
	cA = 0
am:
	bB = q
	bC = 479
	bD = cA
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
L:
	ft = m.G1
	Fn10711(m, ft+53123, 469, ft+2414)
	a = m.M
	bK = i
	bL = 0
	bM = g
	goto X
M:
	hC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hD = m.G21
	if hC == hD {
		goto a7
	}
	U = 0
	dN = b + 180
	ap = n
	dO = -2147483646
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	d = Fn10701(m, ap, dN, dO)
	a = m.M
	if U == 0 {
		goto N
	}
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto N
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		goto an
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS
	if dS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	if d == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hE = m.G31
	if dT == hE {
		goto a9
	}
	hF = m.G32
	if dT != hF {
		goto ba
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dU != 3 {
		aq = dU
		goto ao
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dW {
		b8 = dV
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dW + 1
	hG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = hG
bb:
	be = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dX {
		dY = b8
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dX + 1
	hH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dY = hH
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dZ <= 1073741823 {
		d7 = bd
		d8 = dZ
		cc = b9
		d9 = be
		goto ap
	}
	ar = bd
	as = b9
	at = be
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		X = ar
		e = as
		j = at
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb == 0 {
		ei = ar
		ej = d
		ek = as
		el = at
		goto ar
	}
	X = ar
	e = as
	j = at
j:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		goto as
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		goto at
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ep
	if ep != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	hV = m.G5
	if X != hV {
		k = X
		goto O
	}
	hW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[89])))
	eq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eq {
		bi = ce
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eq + 1
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[89])))
	bi = hY
bd:
	hZ = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < er {
		k = bi
		goto O
	}
	h0 = m.G5
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = es
	if es != 0 {
		k = bi
		goto O
	}
	h1 = m.G5
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	k = bi
O:
	et = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[87])))
	cf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[91])))
	h3 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, h2, cf, h3)
	a = m.M
	if av == 0 {
		goto be
	}
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		o = av
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eu + 1
	o = av
au:
	h7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h8 = m.G21
	if h7 == h8 {
		goto bf
	}
	eB = -2147483645
	eC = b + 176 | 4
	Y = 0
	aw = o
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Y
	c = Fn10701(m, aw, eC, eB)
	a = m.M
	if Y == 0 {
		goto P
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eD {
		goto P
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eE
	if eE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	bj = 0
	if c == bj {
		gf = bj
		goto ag
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = m.G31
	if eH == h9 {
		goto bh
	}
	ia = m.G32
	if eH != ia {
		goto bi
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eI != 6 {
		ax = eI
		goto aw
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eK {
		ci = eJ
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eK + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = ib
bj:
	bl = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eL {
		cj = ci
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eL + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = ic
bk:
	bm = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eM {
		ck = cj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eM + 1
	id = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = id
bl:
	bn = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eN {
		cl = ck
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eN + 1
	ie = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = ie
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		eP = cl
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eO + 1
	ig = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eP = ig
bn:
	cm = *(*int32)(unsafe.Add(a, uint32(eP)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if eQ <= 1073741823 {
		e1 = bl
		e2 = eQ
		e3 = bn
		e4 = bo
		co = cm
		e5 = bm
		e6 = bk
		goto ax
	}
	ay = bl
	az = bn
	aA = bo
	aB = cm
	aC = bm
	aD = bk
ay:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		y = ay
		z = az
		A = aA
		B = aB
		H = aC
		C = aD
		goto k
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	if e8 == 0 {
		fh = c
		fi = ay
		fj = az
		fk = aA
		fl = aB
		fm = aC
		fn = aD
		goto az
	}
	y = ay
	z = az
	A = aA
	B = aB
	H = aC
	C = aD
k:
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	fq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	ix = m.G9
	if l == ix {
		goto aC
	}
	iy = m.G10
	if l == iy {
		goto aC
	}
	iz = m.G5
	if l != iz {
		goto bo
	}
aC:
	iA = m.G9
	fu = base.B2i32(l == iA)
	goto aj
bp:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bq
	}
	hz = m.G16
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, dH, hA)
	a = m.M
	if hB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dI = Fn10718(m, b5)
	a = m.M
	if dI == 0 {
		goto L
	}
	n = dI
	goto M
Q:
	i = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dt + 1
br:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = du + 1
bs:
	dv = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[87])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[88])))
	hu = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ht, b5, hu)
	a = m.M
	if ao == 0 {
		goto bp
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		n = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw + 1
	n = ao
	goto M
T:
	b0 = 0
	switch l2 + -1 {
	case 0:
		b1 = b0
		b2 = b0
		goto aD
	case 1:
		dj = b0
		goto aE
	case 2:
		goto bt
	default:
		goto aO
	}
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a6 == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dg {
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dh
	if dh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto c
U:
	bW = 0
	hf = m.G1
	hg = Fn10842(m, l3, l1+l2<<2, b+176, bW, b+160, l2, bS, hf+53136, bW)
	a = m.M
	if hg < bW {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c8 != 0 {
		bX = c8
		goto bu
	}
	hh = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < c9 {
		goto bv
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = c9 + 1
bv:
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
	bX = da
bu:
	db = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if db != 0 {
		bY = db
		goto bw
	}
	hj = m.G9
	dc = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < dc {
		goto bx
	}
	hk = m.G9
	*(*int32)(unsafe.Add(a, uint32(hk))) = dc + 1
bx:
	dd = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	bY = dd
bw:
	de = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if de != 0 {
		bZ = de
		goto by
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < df {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = df + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	bZ = a4
by:
	if l2 != 0 {
		g = bX
		l = bZ
		b4 = bY
		goto Q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hl != 0 {
		g = bX
		l = bZ
		b4 = bY
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5 + 53136
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5 + 104833
	hm = m.G12
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, a5+104287, b+128)
	a = m.M
	goto l
V:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	goto U
W:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c6 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c6 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	goto V
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c5 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bT
	goto W
aD:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dl {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dl + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	if b1 != 0 {
		do = b1
		goto bE
	}
	hp = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < dm {
		goto bF
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = dm + 1
bF:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	do = dn
bE:
	if b2 != 0 {
		dr = b2
		goto bG
	}
	hr = m.G9
	dp = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < dp {
		goto bH
	}
	hs = m.G9
	*(*int32)(unsafe.Add(a, uint32(hs))) = dp + 1
bH:
	dq = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = dq
bG:
	a9 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ds {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ds + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	g = do
	l = a9
	b4 = dr
	goto Q
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	b1 = a8
	b2 = dj
	goto aD
bt:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < di {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = di + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	dj = a7
	goto aE
aP:
	dx = T + 5883
	goto aQ
aR:
	dy = 1
	goto aS
aT:
	dz = T + 104833
	goto aU
a7:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dJ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dJ + 1
bL:
	dK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dK + 1
bM:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto aF
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aF:
	U = b7
	dN = b + 176
	ap = b6
	dO = 3
	goto a8
ar:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	X = ei
	e = ek
	j = el
	goto j
bN:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	V = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if V != 0 {
		goto bO
	}
	ee = 0
	cB = hP + 21920
	cC = ee
	cD = ee
	goto F
aH:
	ad = i
	ae = d
	af = g
	ag = 469
	ah = 0
	goto f
ba:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto bN
	}
	goto aH
ap:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d8 + 1
	ar = d7
	as = cc
	at = d9
	goto aq
bP:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d4 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4 + 1
bQ:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d5 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = d5 + 1
bR:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d6 {
		ar = bf
		as = cb
		at = bg
		goto aq
	}
	d7 = bf
	d8 = d6
	cc = cb
	d9 = bg
	goto ap
ao:
	if aq < 4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	hI = m.G1
	hJ = m.G22
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, hI+104371, b+80)
	a = m.M
	goto aH
a9:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 == 3 {
		goto bP
	}
	aq = d0
	goto ao
bS:
	ca = 0
	d1 = 469
	if aq < ca {
		ad = i
		ae = d
		af = g
		ag = d1
		ah = ca
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	d2 = m.G1
	if aq == 1 {
		goto bT
	}
	d3 = 21920
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d2 + d3
	hM = m.G22
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, d2+45284, b+96)
	a = m.M
	ad = i
	ae = d
	af = g
	ag = d1
	ah = ca
	goto f
bT:
	d3 = 104833
	goto bU
bO:
	hR = m.G1
	W = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		cB = hR + 104833
		cC = 1
		cD = 0
		goto F
	}
	hS = m.G1
	au = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if au == 0 {
		cB = hS + 21920
		cC = 2
		cD = W
		goto F
	}
	ef = 0
	hT = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hU = Fn10872(m, hT, 3)
	a = m.M
	if !(ef <= hU) {
		cd = 0
		cO = i
		cP = ef
		cQ = au
		cR = g
		cS = 469
		cT = cd
		cU = h
		cV = cd
		cW = cd
		cX = V
		aR = W
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		X = V
		e = au
		j = W
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		X = V
		e = au
		j = W
		goto j
	}
	ei = V
	ej = h
	ek = au
	el = W
	goto ar
be:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto bV
	}
	h4 = m.G16
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, ev, h5)
	a = m.M
	if h6 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ew = Fn10718(m, cf)
	a = m.M
	if ew == 0 {
		goto ah
	}
	o = ew
	goto au
bf:
	cg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ex {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ex + 1
bW:
	ey = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ey {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ey + 1
bX:
	ez = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ez {
		goto aI
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eA
	if eA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	eB = 4
	eC = b + 176
	Y = ch
	aw = cg
	goto bg
az:
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	y = fi
	z = fj
	A = fk
	B = fl
	H = fm
	C = fn
	goto k
bi:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto bY
	}
	bI = 472
	goto g
ax:
	*(*int32)(unsafe.Add(a, uint32(co))) = e2 + 1
	ay = e1
	az = e3
	aA = e4
	aB = co
	aC = e5
	aD = e6
	goto ay
bZ:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = eV + 1
b0:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eW + 1
b1:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eX + 1
b2:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eY + 1
b3:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eZ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eZ + 1
b4:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741824 <= e0 {
		ay = bq
		az = bs
		aA = bt
		aB = cn
		aC = br
		aD = bp
		goto ay
	}
	e1 = bq
	e2 = e0
	e3 = bs
	e4 = bt
	co = cn
	e5 = br
	e6 = bp
	goto ax
aw:
	if ax < 7 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 6
	ih = m.G1
	ii = m.G22
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, ih+104371, b+32)
	a = m.M
	bI = 472
	goto g
bh:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eR == 6 {
		goto bZ
	}
	ax = eR
	goto aw
b5:
	eS = 472
	if ax < 0 {
		bI = eS
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	eT = m.G1
	if ax == 1 {
		goto b6
	}
	eU = 21920
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT + eU
	il = m.G22
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eT+45284, b+48)
	a = m.M
	bI = eS
	goto g
b6:
	eU = 104833
	goto b7
bY:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if Z == 0 {
		aE = 0
		aK = aE
		aL = aE
		aM = io + 21920
		aN = aE
		aO = aE
		aP = aE
		goto b
	}
	iq = m.G1
	cp = 0
	p = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if p != 0 {
		goto b8
	}
	fb = 0
	fc = iq + 104833
	fd = 1
b9:
	fe = 0
	aK = cp
	aL = fb
	aM = fc
	aN = fe
	aO = fd
	aP = fe
	goto b
ca:
	is = m.G1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if G != 0 {
		goto cb
	}
	aK = cp
	aL = p
	aM = is + 21920
	aN = 0
	aO = 3
	aP = x
	goto b
b8:
	ir = m.G1
	x = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x != 0 {
		goto ca
	}
	fb = p
	fc = ir + 21920
	fd = 2
	goto b9
cb:
	it = m.G1
	aa = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aa == 0 {
		aK = cp
		aL = p
		aM = it + 21920
		aN = G
		aO = 4
		aP = x
		goto b
	}
	iu = m.G1
	aF = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aF == 0 {
		aK = aa
		aL = p
		aM = iu + 21920
		aN = G
		aO = 5
		aP = x
		goto b
	}
	iv = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	iw = Fn10872(m, iv, 6)
	a = m.M
	if !(0 <= iw) {
		cO = k
		cP = f
		cQ = p
		cR = j
		cS = 472
		cT = e
		cU = G
		cV = aa
		cW = aF
		cX = x
		aR = Z
		goto E
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ff {
		y = p
		z = G
		A = aa
		B = aF
		H = x
		C = Z
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fg
	if fg != 0 {
		y = p
		z = G
		A = aa
		B = aF
		H = x
		C = Z
		goto k
	}
	fh = f
	fi = p
	fj = G
	fk = aa
	fl = aF
	fm = x
	fn = Z
	goto az
bo:
	fs = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= fs {
		fu = fs
		goto aj
	}
	bB = y
	bC = 473
	bD = 0
	bE = z
	bF = A
	bG = B
	bH = C
	goto h
a3:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cc
	}
	jc = m.G16
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, fM, jd)
	a = m.M
	if je == 0 {
		cA = bj
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fN = Fn10718(m, cv)
	a = m.M
	if fN == 0 {
		cA = bj
		goto am
	}
	v = fN
	goto ak
a4:
	cw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fO {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fO + 1
cd:
	fP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fP {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fP + 1
ce:
	fQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aK:
	fS = 7
	fT = b + 176
	aH = cw
	ab = cx
	goto a5
a6:
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
cf:
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ji = m.G21
	if jh == ji {
		goto cg
	}
	bz = -2147483647
	N = e
	bA = b + 180
	D = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	w = Fn10701(m, N, bA, bz)
	a = m.M
	if D == 0 {
		goto S
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto S
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f4
	if f4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f5 {
		goto aL
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	if w != 0 {
		goto ch
	}
	bB = q
	bC = 480
	bD = ac
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
cg:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fZ + 1
ci:
	f0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f0 + 1
cj:
	cy = 2
	cz = b + 176
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f1 {
		bz = cy
		N = aI
		bA = cz
		D = aJ
		goto R
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	if f2 != 0 {
		bz = cy
		N = aI
		bA = cz
		D = aJ
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bz = cy
	N = aI
	bA = cz
	D = aJ
	goto R
ch:
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	jj = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[92])))
	jk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(jk)+76))
	if ga == 0 {
		goto ck
	}
	jl = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, w, f9, l)
	a = m.M
	gb = jl
cl:
	if 0 <= gb {
		goto cm
	}
	bB = q
	bC = 481
	bD = w
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
ck:
	jm = m.Env.PyObject_SetAttr(m, w, f9, l)
	a = m.M
	gb = jm
	goto cl
cm:
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gc + 1
cn:
	cY = H
	cZ = w
	aj = q
	c0 = u
	ak = w
	a2 = e
	al = r
	am = s
	an = t
	goto t
aV:
	gE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if !(gE <= 1073741823) {
		O = aT
		P = aW
		ai = aX
		Q = aY
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gF
	if gF != 0 {
		O = aT
		P = aW
		ai = aX
		Q = aY
		goto a
	}
	gI = aT
	gJ = aU
	gK = aW
	gL = aX
	gM = aY
	goto aa
}
func Fn11212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, hp, b, cL, cM, H, hq, b3, b4, cN, cO, cP, hr, hs, I, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, bw, cY, g, cZ, b5, ht, hu, D, c0 int32
	var bx, hv, hw, hx, c1, c2, b6, hy, hz, c, c3, c4, b7, hA, hB, k int32
	var b8, hC, hD, d, F, hE, b9, aa, hF, c5, ca, c6, cb, c7, hG, by int32
	var x, y, hH, c8, hI, c9, hJ, hK, w, da, db, hL, dc, hM, dd, hN int32
	var hO, am, de, hP, hQ, z, df, dg, dh, di, dj, dk, dl, hR, dm, hS int32
	var dn, hT, hU, an, ao, hV, hW, e, do, dp, dq, dr, ds, dt, du, ab int32
	var aE, hX, cc, dv, hY, hZ, dw, dx, h0, cd, dy, h1, h2, h3, dz, dA int32
	var h4, h5, bz, dB, dC, dD, dE, aF, dF, dG, dH, h6, dI, h7, dJ, h8 int32
	var h9, E, dK, ia, ib, dL, ap, dM, ce, dN, dO, dP, dQ, cf, ic, ac int32
	var dR, id, ie, h, dS, dT, dU, dV, dW, dX, dY, dZ, d0, bA, ig, aq int32
	var d1, d2, ih, d3, ii, d4, ij, ik, ar, d5, il, u, d6, d7, cg, ch int32
	var d8, im, in, io, d9, ip, iq, J, ir, is, it, iu, iv, ci, ea, eb int32
	var as, V, ec, iw, ed, ix, bB, ee, ef, eg, eh, aG, ei, ej, ek, el int32
	var j, em, iy, en, iz, eo, iA, iB, W, iC, ep, iD, eq, iE, iF, ad int32
	var er, es, iG, ae, et, iH, iI, f, eu, ev, ew, ex, ey, ez, eA, eB int32
	var cj, eC, eD, eE, iJ, iK, iL, iM, eF, eG, eH, eI, bC, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, ck, iN, iO, l, eU, eV, eW, iP int32
	var iQ, eX, eY, bD, eZ, iR, e0, cl, e1, e2, aH, iS, iT, iU, iV, e3 int32
	var e4, e5, iW, iX, iY, bE, e6, cm, e7, cn, e8, e9, aI, aJ, fa, fb int32
	var A, fc, fd, iZ, co, X, aK, fe, i0, i1, ff, fg, fh, fi, fj, at int32
	var af, fk, i2, i3, fl, fm, fn, fo, fp, fq, i4, fr, fs, i5, i6, i7 int32
	var ft, au, cp, cq, cr, cs, aL, ct, cu, cv, cw, cx, fu, fv, ag, ah int32
	var ai, aj, fw, fx, fy, av, aw, fz, bF, bG, bH, bI, bJ, bK, fA, bL int32
	var fB, fC, fD, fE, fF, fG, bM, bN, bO, bP, bQ, bR, bS, bT, bU, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, fH, fI, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, fJ, fK, ax, ay, az, aA int32
	var aB, aC, ak, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, cy, aD, n, o, B, p, q, r, s, t, Y int32
	var f3, bb, f4, bc, f5, i, G, i8, f6, i9, f7, ja, jb, v, jc, cz int32
	var al, jd, je, jf, bd, cA, cB, f8, f9, cC, cD, ga, cE, jg, cF, gb int32
	var jh, gc, cG, gd, cH, cI, ge, gf, cJ, gg, ji, C, bV, jj, jk, be int32
	var gh, gi, jl, jm, bW, gj, gk, gl, gm, gn, gp, cK, bX, gq, gr, gs int32
	var jn, gt, jo, gu, bY, gv, gw, gx, gy, jp, gz, jq, gA, jr, js, bf int32
	var bg, bh, bi, gB, bZ, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, gV, K, Z, L, N, O, P, Q, R, S, T, U int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, b0, hi, hj, hk, hl, b1, jt, ju, jv, hm int32
	var hn, ho, bv int32
	var jw int64
	_, _, _, _, _, _ = hx, iV, iY, i7, jm, jv
	b2 = 0
	hp = m.G0
	b = hp - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	cL = 1
	if cL < l2 {
		goto aN
	}
	cM = cL
aO:
	H = m.Env.PyTuple_FromArray(m, l1+4, cM+-1)
	a = m.M
	if H == 0 {
		bv = b2
		goto h
	}
	hq = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(hq)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jw
	if l3 == 0 {
		goto T
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto c
	}
	if b3 == 0 {
		goto T
	}
	if l2 == 0 {
		goto aP
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < cN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = cN + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
aP:
	cO = 1
	if l2 < cO {
		goto aR
	}
	cP = cO
aS:
	hr = m.G1
	hs = Fn11118(m, l3, l1+l2<<2, b+112, b+108, cP, b3, hr+5110)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hs < 0 {
		goto aT
	}
	if 0 < l2 {
		g = I
		goto m
	}
	cQ = (1 - l2) & 7
	if cQ == 0 {
		cV = l2
		goto aU
	}
	cR = l2
	cS = cQ
aV:
	if I == 0 {
		goto U
	}
	cT = cR + 1
	cU = cS + -1
	if cU != 0 {
		cR = cT
		cS = cU
		goto aV
	}
	cV = cT
aU:
	if uint32(l2+6) < 7 {
		g = I
		goto m
	}
	cW = cV + -1
aW:
	if I == 0 {
		goto U
	}
	cX = cW + 8
	if cX != 0 {
		cW = cX
		goto aW
	}
	g = I
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ + 1
aX:
	b5 = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[94])))
	D = Fn11003(m, hu, b5, b5)
	a = m.M
	if D != 0 {
		goto aY
	}
	c0 = 0
	c3 = c0
	c4 = c0
aZ:
	gO = c3
	gP = c4
	gQ = 0
a0:
	gR = gO
	gS = 0
	gT = gP
	gU = gQ
a1:
	bj = 0
	bk = bj
	bl = gR
	bm = gS
	bn = 425
	bo = g
	bp = gT
	bq = gU
	br = bj
	bs = bj
	bt = bj
	bu = bj
i:
	gV = m.G1
	Fn11017(m, gV+5105, bn, gV+2551)
	a = m.M
	K = bk
	Z = b5
	L = bl
	N = bm
	O = bo
	P = bp
	Q = bq
	R = br
	S = bs
	T = bt
	U = bu
e:
	if D == 0 {
		goto n
	}
	gW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gW {
		goto n
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gX
	if gX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if L == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g0 {
		goto p
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g1
	if g1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g2 {
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g3
	if g3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if N == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	if T == 0 {
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g6 {
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g7
	if g7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if S == 0 {
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g8 {
		goto t
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g9
	if g9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if R == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b0 == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
y:
	hk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hk {
		bv = Z
		goto h
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hl
	if hl != 0 {
		bv = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bv = Z
h:
	m.G0 = b + 144
	return bv
aN:
	cM = l2
	goto aO
c:
	hm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hm {
		goto V
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hn
	if hn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	ho = m.G1
	Fn11017(m, ho+5105, 424, ho+2551)
	a = m.M
	bv = b2
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1 + 5110
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1 + 104833
	jt = m.G12
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_Format(m, ju, b1+104287, b+80)
	a = m.M
	goto c
a2:
	b7 = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[95])))
	k = Fn11003(m, hB, b7, b7)
	a = m.M
	if k != 0 {
		goto a3
	}
	gO = c
	gP = 0
	gQ = b7
	goto a0
aY:
	b6 = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[96])))
	c = Fn11003(m, hz, b6, b6)
	a = m.M
	if c != 0 {
		goto a2
	}
	c3 = 0
	c4 = b6
	goto aZ
aT:
	if I == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c1 {
		goto c
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c2
	if c2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 5110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx + 104833
	hv = m.G12
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, bx+104287, b)
	a = m.M
	goto c
T:
	if l2 < 1 {
		goto a4
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cY + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	g = bw
	goto m
aR:
	cP = l2
	goto aS
a3:
	b8 = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[97])))
	d = Fn11003(m, hD, b8, b8)
	a = m.M
	if d == 0 {
		gR = c
		gS = b8
		gT = k
		gU = 0
		goto a1
	}
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b9 = hE
a6:
	aa = *(*int32)(unsafe.Add(a, uint32(b9)))
	if aa == 0 {
		goto a7
	}
	hF = m.G5
	if aa != hF {
		goto a8
	}
a7:
	c5 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if c5 != 0 {
		b9 = c5
		goto a6
	}
	ca = 0
	by = ca
	x = ca
	y = ca
a9:
	hH = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[98])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if c9 == 0 {
		goto ba
	}
	hJ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	w = hJ
bb:
	da = 428
	if w == 0 {
		cy = da
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = db + 1
bc:
	hL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[99])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dd == 0 {
		goto bd
	}
	hN = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	am = hN
be:
	if am == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	de = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	z = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483645), int32(0))
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto W
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	dh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto Y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	if z == 0 {
		cy = da
		goto z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dl + 1
bg:
	hR = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[102])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if dn == 0 {
		goto bh
	}
	hT = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	an = hT
bi:
	if an != 0 {
		goto bj
	}
	ao = 0
	cp = ao
	cq = ao
	cr = 428
	cs = g
	aL = z
	ct = z
	cu = ao
	cv = ao
	cw = ao
	cx = ao
Z:
	fu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fu {
		goto aa
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fv
	if fv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	bM = cp
	bN = cs
	bO = cq
	bP = cr
	bQ = ct
	bR = cv
	bS = cw
	bT = cx
	bU = cu
ab:
	if bQ == 0 {
		aV = bM
		aW = bN
		aX = bO
		aY = bP
		aZ = bR
		a0 = bS
		a1 = bT
		a2 = bU
		goto A
	}
	aM = bM
	aN = bN
	aO = bO
	aP = bP
	aQ = bQ
	aR = bR
	aS = bS
	aT = bT
	aU = bU
ac:
	fH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fH {
		aV = aM
		aW = aN
		aX = aO
		aY = aP
		aZ = aR
		a0 = aS
		a1 = aT
		a2 = aU
		goto A
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fI
	if fI != 0 {
		aV = aM
		aW = aN
		aX = aO
		aY = aP
		aZ = aR
		a0 = aS
		a1 = aT
		a2 = aU
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aV = aM
	aW = aN
	aX = aO
	aY = aP
	aZ = aR
	a0 = aS
	a1 = aT
	a2 = aU
A:
	if aV == 0 {
		ax = aW
		ay = aX
		az = aY
		aA = aZ
		aB = a0
		aC = a1
		ak = a2
		goto B
	}
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
ad:
	fJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fJ {
		ax = a4
		ay = a5
		az = a6
		aA = a7
		aB = a8
		aC = a9
		ak = ba
		goto B
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fK
	if fK != 0 {
		ax = a4
		ay = a5
		az = a6
		aA = a7
		aB = a8
		aC = a9
		ak = ba
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = a8
	aC = a9
	ak = ba
B:
	if ak == 0 {
		goto ae
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fL {
		goto ae
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fM
	fN = 0
	if fM != 0 {
		n = fN
		o = ay
		B = az
		p = ax
		q = aA
		r = aB
		s = aC
		t = fN
		goto a
	}
	fO = ay
	fP = az
	fQ = ax
	fR = aA
	fS = aB
	fT = aC
	fU = ak
bk:
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	fV = 0
	fW = fO
	fX = fP
	fY = fQ
	fZ = fR
	f0 = fS
	f1 = fT
bl:
	n = fV
	o = fW
	B = fX
	p = fY
	q = fZ
	r = f0
	s = f1
	t = 0
a:
	Y = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = 0
	if Y != 0 {
		goto bm
	}
	f3 = 0
	i = f3
	G = f3
C:
	i8 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[103])))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if f7 == 0 {
		goto bn
	}
	ja = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, d, f6)
	a = m.M
	v = ja
bo:
	if v != 0 {
		goto bp
	}
	bf = Y
	bg = 451
	bh = i
	bi = G
bq:
	gB = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = by
	if bZ == 0 {
		goto D
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gC {
		goto D
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gD
	if gD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	if x == 0 {
		goto E
	}
	gE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gE {
		goto E
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gF
	if gF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if y == 0 {
		goto F
	}
	gG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gG {
		goto F
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gH
	if gH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bh == 0 {
		goto G
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gI {
		goto G
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gJ
	if gJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
G:
	if bi == 0 {
		goto H
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gK {
		goto H
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gL
	if gL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
H:
	if bf == 0 {
		bk = n
		bl = c
		bm = o
		bn = bg
		bo = p
		bp = k
		bq = d
		br = q
		bs = r
		bt = s
		bu = t
		goto i
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gM {
		bk = n
		bl = c
		bm = o
		bn = bg
		bo = p
		bp = k
		bq = d
		br = q
		bs = r
		bt = s
		bu = t
		goto i
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gN
	if gN != 0 {
		bk = n
		bl = c
		bm = o
		bn = bg
		bo = p
		bp = k
		bq = d
		br = q
		bs = r
		bt = s
		bu = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bk = n
	bl = c
	bm = o
	bn = bg
	bo = p
	bp = k
	bq = d
	br = q
	bs = r
	bt = s
	bu = t
	goto i
a8:
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6 + 1
br:
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < c7 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = c7 + 1
bs:
	hG = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	by = aa
	x = cb
	y = hG
	goto a9
ba:
	hK = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	w = hK
	goto bb
z:
	aD = 0
	n = aD
	o = aD
	B = cy
	p = g
	q = aD
	r = aD
	s = aD
	t = aD
	goto a
bd:
	hO = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	am = hO
	goto be
ae:
	f2 = 0
	n = f2
	o = ay
	B = az
	p = ax
	q = aA
	r = aB
	s = aC
	t = f2
	goto a
j:
	fA = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = by
	if bL == 0 {
		goto I
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fB {
		goto I
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fC
	if fC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if x == 0 {
		goto J
	}
	fD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fD {
		goto J
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fE
	if fE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	if y == 0 {
		goto K
	}
	fF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fF {
		goto K
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fG
	if fG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	K = bF
	Z = bH
	L = c
	N = e
	O = bG
	P = k
	Q = d
	R = bJ
	S = bI
	T = h
	U = bK
	goto e
d:
	fz = 0
	n = av
	o = e
	B = aw
	p = g
	q = fz
	r = u
	s = h
	t = fz
	goto a
f:
	fw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fw {
		fV = as
		fW = e
		fX = ag
		fY = ah
		fZ = ai
		f0 = u
		f1 = h
		goto bl
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fx
	fy = 0
	if fx == fy {
		fO = e
		fP = ag
		fQ = ah
		fR = ai
		fS = u
		fT = h
		fU = aj
		goto bk
	}
	n = as
	o = e
	B = ag
	p = ah
	q = ai
	r = u
	s = h
	t = fy
	goto a
bt:
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eT + 1
bu:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	l = m.Env.PyObject_VectorcallMethod(m, iO, b+112, int32(-2147483647), ck)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eU {
		goto af
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eV
	if eV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	if l != 0 {
		goto bv
	}
	n = 0
	o = e
	B = 449
	p = j
	q = f
	r = u
	s = h
	t = ck
	goto a
ag:
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(eR))) = eO + 1
	eS = 0
	bF = eS
	bG = eN
	bH = eR
	bI = eQ
	bJ = eP
	bK = eS
	goto j
ah:
	if eJ != 0 {
		goto bt
	}
	eK = 0
	eL = m.G5
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741824 <= eM {
		bF = eK
		bG = j
		bH = eL
		bI = u
		bJ = f
		bK = eK
		goto j
	}
	eN = j
	eO = eM
	eP = f
	eQ = u
	goto ag
bf:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto ai
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	bC = 0
	a3 = w
	a4 = g
	a5 = 0
	a6 = 428
	a7 = bC
	a8 = bC
	a9 = bC
	ba = bC
	goto ad
bh:
	hU = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	an = hU
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	e = m.Env.PyObject_VectorcallMethod(m, hW, b+112, int32(-2147483646), int32(0))
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	if e == 0 {
		cy = 428
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = du + 1
bw:
	ab = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ab == 0 {
		aE = 0
		aM = aE
		aN = g
		aO = e
		aP = 429
		aQ = e
		aR = aE
		aS = aE
		aT = aE
		aU = aE
		goto ac
	}
	hX = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[106])))
	dv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dv {
		dw = cc
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dv + 1
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[106])))
	dw = hZ
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw
	h0 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[107])))
	dy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dy {
		dz = cd
		dA = dx
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dy + 1
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[107])))
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dz = h2
	dA = h3
by:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bz = m.Env.PyObject_VectorcallMethod(m, h5, b+112, int32(-2147483646), int32(0))
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	dD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dD {
		goto an
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE
	if dE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if bz == 0 {
		aF = 0
		n = aF
		o = e
		B = 429
		p = g
		q = aF
		r = aF
		s = aF
		t = aF
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dF {
		goto ao
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dG
	if dG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ao:
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dH + 1
bz:
	h6 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[102])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if dJ == 0 {
		goto bA
	}
	h8 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	E = h8
bB:
	if E != 0 {
		goto bC
	}
	dQ = 0
bD:
	cf = 0
	a3 = k
	a4 = g
	a5 = e
	a6 = 430
	a7 = cf
	a8 = cf
	a9 = dQ
	ba = cf
	goto ad
bA:
	h9 = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	E = h9
	goto bB
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ic = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[109])))
	if ac != 0 {
		goto bF
	}
	dZ = k
	d0 = ap
bG:
	bA = 0
	bM = dZ
	bN = g
	bO = e
	bP = 430
	bQ = d0
	bR = bA
	bS = bA
	bT = bA
	bU = bA
	goto ab
bC:
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dK + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	dL = 0
	ap = m.Env.PyObject_VectorcallMethod(m, ib, b+112, int32(-2147483646), dL)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dM {
		goto L
	}
	ce = dM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		dO = ce
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto L
	}
	dO = dN
bI:
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if ap != 0 {
		goto bE
	}
	dQ = dL
	goto bD
bJ:
	ig = m.G5
	if h != ig {
		goto bK
	}
	aq = 0
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 < 1073741824 {
		eN = g
		eO = d2
		eP = aq
		eQ = aq
		goto ag
	}
	bF = aq
	bG = g
	bH = d1
	bI = aq
	bJ = aq
	bK = aq
	goto j
bF:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dR + 1
bL:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[111])))
	h = m.Env.PyObject_VectorcallMethod(m, ie, b+112, int32(-2147483646), ac)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	if h != 0 {
		goto bJ
	}
	dY = 0
	dZ = dY
	d0 = dY
	goto bG
bK:
	ih = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[98])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d4 == 0 {
		goto bM
	}
	ij = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, c, d3)
	a = m.M
	ar = ij
bN:
	d5 = 0
	if ar == d5 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	il = m.G11
	u = Fn11007(m, il, b+116, -2147483647)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	if u != 0 {
		goto bP
	}
bO:
	cg = 0
	n = d5
	o = e
	B = 436
	p = g
	q = cg
	r = cg
	s = h
	t = cg
	goto a
bM:
	ik = m.Env.PyObject_GetAttr(m, c, d3)
	a = m.M
	ar = ik
	goto bN
bP:
	ch = 0
	d8 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[112])))
	in = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[113])))
	io = m.Env.PyDict_SetItem(m, u, im, in)
	a = m.M
	if !(ch <= io) {
		av = ch
		aw = 437
		goto d
	}
	d9 = 439
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[114])))
	J = m.Env.PyObject_RichCompare(m, H, iq, int32(3))
	a = m.M
	if J == 0 {
		av = ch
		aw = d9
		goto d
	}
	ir = m.G9
	if J == ir {
		goto at
	}
	is = m.G10
	if J == is {
		goto at
	}
	it = m.G5
	if J != it {
		goto bQ
	}
at:
	iu = m.G9
	ci = base.B2i32(J == iu)
bR:
	ea = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	as = 0
	if ci < as {
		av = as
		aw = d9
		goto d
	}
	if ci == 0 {
		goto bS
	}
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bT
	}
	av = as
	aw = 440
	goto d
bQ:
	iv = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	ci = iv
	goto bR
g:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
bU:
	iy = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[115])))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eo == 0 {
		goto bV
	}
	iA = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, d, en)
	a = m.M
	W = iA
bW:
	if W != 0 {
		goto bX
	}
	er = 444
	es = 0
bY:
	aM = 0
	aN = j
	aO = e
	aP = er
	aQ = d
	aR = 0
	aS = u
	aT = h
	aU = es
	goto ac
av:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = el
	goto g
bS:
	aG = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aG != 0 {
		goto bZ
	}
	av = as
	aw = 442
	goto d
bT:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ec + 1
b0:
	iw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(iw))) = h
	ed = 0
	ix = m.Env.PyList_Extend(m, V, H)
	a = m.M
	if !(ed <= ix) {
		ag = 440
		ah = g
		ai = ed
		aj = V
		goto f
	}
	bB = m.Env.PyList_AsTuple(m, V)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ee {
		goto aw
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ef
	if ef != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	if bB == 0 {
		av = 0
		aw = 440
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		j = bB
		goto g
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh == 0 {
		el = bB
		goto av
	}
	j = bB
	goto g
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ei {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ei + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = h
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		j = aG
		goto g
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		j = aG
		goto g
	}
	el = aG
	goto av
bV:
	iB = m.Env.PyObject_GetAttr(m, d, en)
	a = m.M
	W = iB
	goto bW
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	iG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[116])))
	if ae != 0 {
		goto b3
	}
	eC = ad
	eD = d
	eE = W
b4:
	bM = eC
	bN = j
	bO = e
	bP = 443
	bQ = eD
	bR = 0
	bS = u
	bT = h
	bU = eE
	goto ab
bX:
	iC = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[117])))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if eq == 0 {
		goto b5
	}
	iE = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, d, ep)
	a = m.M
	ad = iE
b6:
	if ad != 0 {
		goto b2
	}
	er = 445
	es = W
	goto bY
b5:
	iF = m.Env.PyObject_GetAttr(m, d, ep)
	a = m.M
	ad = iF
	goto b6
b7:
	iJ = m.G9
	if f == iJ {
		goto ax
	}
	iK = m.G10
	if f == iK {
		goto ax
	}
	iL = m.G5
	if f != iL {
		goto b8
	}
ax:
	iM = m.G9
	eJ = base.B2i32(f == iM)
	goto ah
b3:
	et = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < et {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = et + 1
b9:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[118])))
	f = m.Env.PyObject_VectorcallMethod(m, iI, b+112, int32(-2147483646), ae)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto ay
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	ew = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ew {
		goto az
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ex
	if ex != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	eA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	if f != 0 {
		goto b7
	}
	cj = 0
	eC = cj
	eD = cj
	eE = cj
	goto b4
b8:
	eF = 0
	eG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if eF <= eG {
		eJ = eG
		goto ah
	}
	n = 0
	o = e
	B = 447
	p = j
	q = f
	r = u
	s = h
	t = eF
	goto a
bv:
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iP = m.G31
	if eW == iP {
		goto ca
	}
	iQ = m.G32
	if eW != iQ {
		goto cb
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eX != 2 {
		aH = eX
		goto aC
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eZ {
		e0 = eY
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eZ + 1
	iR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e0 = iR
cc:
	cl = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if e1 <= 1073741823 {
		cn = cl
		e8 = e1
		e9 = bD
		goto aD
	}
	aI = cl
	aJ = bD
aE:
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		at = aI
		af = aJ
		goto k
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb == 0 {
		fh = aI
		fi = aJ
		fj = l
		goto aF
	}
	at = aI
	af = aJ
k:
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fk {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fk + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	fl = m.Env.PyObject_VectorcallMethod(m, i3, b+112, int32(-2147483646), int32(0))
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fm {
		goto aG
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fn
	if fn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	if fl == 0 {
		goto ce
	}
	bF = at
	bG = j
	bH = fl
	bI = u
	bJ = f
	bK = af
	goto j
aH:
	fp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fp {
		goto aI
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fq
	if fq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	i4 = Fn11127(m)
	a = m.M
	if i4 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fo
	fr = m.G1
	if X != 0 {
		goto cg
	}
	fs = 21920
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fr + fs
	i5 = m.G22
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, fr+45284, b+64)
	a = m.M
cf:
	ft = 449
	au = 0
	if X == au {
		n = au
		o = e
		B = ft
		p = j
		q = f
		r = u
		s = h
		t = au
		goto a
	}
	cp = au
	cq = e
	cr = ft
	cs = j
	aL = X
	ct = au
	cu = au
	cv = f
	cw = u
	cx = h
	goto Z
aF:
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	at = fh
	af = fi
	goto k
cb:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto ci
	}
	ag = 449
	ah = j
	ai = f
	aj = l
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(cn))) = e8 + 1
	aI = cn
	aJ = e9
	goto aE
cj:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < e6 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = e6 + 1
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741824 <= e7 {
		aI = cm
		aJ = bE
		goto aE
	}
	cn = cm
	e8 = e7
	e9 = bE
	goto aD
aC:
	if aH < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iS = m.G1
	iT = m.G22
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+104371, b+32)
	a = m.M
	ag = 449
	ah = j
	ai = f
	aj = l
	goto f
ca:
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e2 == 2 {
		goto cj
	}
	aH = e2
	goto aC
cl:
	e3 = 449
	if aH < 0 {
		ag = e3
		ah = j
		ai = f
		aj = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	e4 = m.G1
	if aH == 1 {
		goto cm
	}
	e5 = 21920
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4 + e5
	iW = m.G22
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, e4+45284, b+48)
	a = m.M
	ag = e3
	ah = j
	ai = f
	aj = l
	goto f
cm:
	e5 = 104833
	goto cn
ci:
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	iZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	co = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	X = m.T0[co].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if X == 0 {
		fo = 0
		goto aH
	}
	aK = m.T0[co].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aK == 0 {
		fo = 1
		goto aH
	}
	fe = 0
	i0 = m.T0[co].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	i1 = Fn11126(m, i0, 2)
	a = m.M
	if !(fe <= i1) {
		cp = aK
		cq = e
		cr = 449
		cs = j
		aL = X
		ct = fe
		cu = A
		cv = f
		cw = u
		cx = h
		goto Z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ff {
		at = aK
		af = X
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fg
	if fg != 0 {
		at = aK
		af = X
		goto k
	}
	fh = aK
	fi = X
	fj = A
	goto aF
ce:
	n = at
	o = e
	B = 450
	p = j
	q = f
	r = u
	s = h
	t = af
	goto a
cg:
	fs = 104833
	goto ch
bm:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f4 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4 + 1
co:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bc == 0 {
		i = bb
		G = 0
		goto C
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f5 {
		i = bb
		G = bc
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = f5 + 1
	i = bb
	G = bc
	goto C
bn:
	jb = m.Env.PyObject_GetAttr(m, d, f6)
	a = m.M
	v = jb
	goto bo
bp:
	jc = m.G55
	cz = 0
	if i == v {
		be = cz
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(jc)))
	if i == al {
		be = cz
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < je {
		goto aK
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jf&64 == 0 {
		goto aK
	}
	if al == 0 {
		goto cp
	}
	bd = 1
	if i == al {
		C = bd
		goto b
	}
	if i == v {
		C = bd
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cA != 0 {
		goto cq
	}
	cB = i
cr:
	if cB == 0 {
		goto cs
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if f8 != al {
		cB = f8
		goto cr
	}
	C = bd
b:
	bV = C
M:
	be = base.B2i32(bV == 0)
l:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		goto aL
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	if gi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	if Y == 0 {
		goto aM
	}
	jl = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if jl == G {
		goto aM
	}
	jm = m.Env.PyException_SetTraceback(m, Y, G)
	a = m.M
aM:
	bW = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = Y
	if bW == 0 {
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	gl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gl {
		goto O
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gm
	if gm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if G == 0 {
		goto P
	}
	gn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gn {
		goto P
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gp
	if gp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	if be == 0 {
		goto ct
	}
	cK = 0
	bf = cK
	bg = B
	bh = cK
	bi = cK
	goto bq
aK:
	jj = m.Env.PyErr_GivenExceptionMatches(m, i, al)
	a = m.M
	if jj != 0 {
		be = cz
		goto l
	}
	jk = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	be = base.B2i32(jk == 0)
	goto l
cp:
	gc = 1
	if i == v {
		C = gc
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cG == 0 {
		goto cu
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if 1 <= gd {
		goto cv
	}
	bV = 0
	goto M
cs:
	jg = m.G18
	if al == jg {
		C = bd
		goto b
	}
	cF = i
cw:
	if cF == 0 {
		goto cx
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cF)+128))
	if gb != v {
		cF = gb
		goto cw
	}
	C = bd
	goto b
cq:
	f9 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if !(1 <= f9) {
		bV = 0
		goto M
	}
	cC = cA + 16
	cD = f9 + -1
cy:
	ga = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = base.B2i32(ga == al) | base.B2i32(ga == v)
	if cE != 0 {
		C = cE
		goto b
	}
	if cD != 0 {
		cC = cC + 4
		cD = cD + -1
		goto cy
	}
	C = cE
	goto b
cx:
	jh = m.G18
	bV = base.B2i32(v == jh)
	goto M
cu:
	cJ = i
cz:
	if cJ == 0 {
		goto cA
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)+128))
	if gg != v {
		cJ = gg
		goto cz
	}
	C = gc
	goto b
cv:
	cH = cG + 16
	cI = gd + -1
cB:
	ge = *(*int32)(unsafe.Add(a, uint32(cH)))
	gf = base.B2i32(ge == v)
	if ge == v {
		C = gf
		goto b
	}
	if cI != 0 {
		cH = cH + 4
		cI = cI + -1
		goto cB
	}
	C = gf
	goto b
cA:
	ji = m.G18
	C = base.B2i32(v == ji)
	goto b
ct:
	bX = *(*int32)(unsafe.Add(a, uint32(F)+88))
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = gq
	if bX == gq {
		goto Q
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gr {
		goto Q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gs
	if gs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Q:
	jn = m.G5
	gt = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < gt {
		goto cC
	}
	jo = m.G5
	*(*int32)(unsafe.Add(a, uint32(jo))) = gt + 1
cC:
	gu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = by
	if bY == 0 {
		goto R
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gv {
		goto R
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gw
	if gw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
R:
	if x == 0 {
		goto S
	}
	gx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gx {
		goto S
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gy
	if gy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	jp = m.G5
	if y == 0 {
		K = n
		Z = jp
		L = c
		N = o
		O = p
		P = k
		Q = d
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	gz = *(*int32)(unsafe.Add(a, uint32(y)))
	jq = m.G5
	if 1073741823 < gz {
		K = n
		Z = jq
		L = c
		N = o
		O = p
		P = k
		Q = d
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gA
	jr = m.G5
	if gA != 0 {
		K = n
		Z = jr
		L = c
		N = o
		O = p
		P = k
		Q = d
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	js = m.G5
	K = n
	Z = js
	L = c
	N = o
	O = p
	P = k
	Q = d
	R = q
	S = r
	T = s
	U = t
	goto e
}
func Fn12151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, hf, b, c, c3, c4, d, c5, c6, c7, bH, bI, c8, bJ, c9, da int32
	var db, hg, hh, dc, hi, a0, dd, a1, de, hj, df, hk, dg, a2, dh, bK int32
	var bL, di, hl, dj, dk, bM, ab, ac, hm, hn, ho, hp, dl, a3, dm, bN int32
	var bO, dn, hq, a4, do, dp, hr, dq, hs, dr, j, a5, ds, g, dt, du int32
	var ao, ht, hu, y, dv, dw, a6, hv, hw, hx, hy, hz, hA, hB, dx, dy int32
	var dz, dA, dB, dC, bP, dD, hC, hD, ap, aq, dE, dF, dG, J, E, hE int32
	var hF, hG, bQ, dH, hH, hI, hJ, bR, dI, dJ, bS, hK, hL, hM, hN, hO int32
	var bT, ar, bU, dK, dL, hP, hQ, hR, hS, bV, as, bW, dM, dN, hT, dO int32
	var dP, dQ, hU, dR, dS, hV, dT, dU, hW, hX, u, dV, dW, e, hY, dX int32
	var hZ, h0, h1, h2, at, bX, dY, dZ, h3, d0, h4, h5, h6, h7, h8, d1 int32
	var h9, d2, ia, au, d3, ib, d4, d5, bY, ic, id, z, d6, d7, ie, ig int32
	var ih, ii, d8, d9, ea, eb, ec, bZ, ed, ij, ik, av, b0, ee, ef, eg int32
	var aw, eh, il, ei, im, ej, in, io, k, ek, ip, el, iq, em, ir, is int32
	var K, a7, it, L, en, iu, iv, f, eo, ep, eq, er, es, et, eu, ev int32
	var b1, ew, ex, ey, b2, b3, iw, ix, ez, iy, iz, iA, iB, eA, eB, eC int32
	var iC, b4, iD, ax, eD, eE, iE, iF, iG, eF, x, iH, iI, eG, eH, A int32
	var iJ, iK, eI, eJ, iL, eK, eL, eM, F, iM, eN, iN, iO, eO, iP, eP int32
	var b5, iQ, iR, eQ, h, eR, eS, eT, eU, eV, eW, eX, iS, iT, eY, eZ int32
	var a8, e0, iU, b6, a9, e1, iV, e2, b7, e3, e4, ay, iW, iX, iY, iZ int32
	var b8, e5, e6, e7, i0, i1, i2, ba, e8, bb, e9, b9, fa, ca, fb, fc int32
	var fd, az, aA, aB, fe, ff, v, fg, fh, i3, i4, bc, ad, fi, i5, ae int32
	var i6, aC, fj, i7, i8, fk, fl, fm, fn, fo, fp, l, i, n, fq, fr int32
	var fs, ft, fu, i9, cb, ja, aD, fv, fw, jb, jc, jd, fx, B, je, fy int32
	var jf, fz, jg, jh, w, fA, fB, fC, fD, C, fE, fF, fG, ji, jj, fH int32
	var fI, fJ, fK, N, D, fL, fM, fN, fO, jk, fP, jl, jm, jn, fQ, fR int32
	var jo, fS, fT, G, jp, fU, cc, jq, jr, fV, js, fW, jt, ju, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, cd, ce, cf, cg, ch, ci, cj, ck, cl, jv int32
	var cm, cn, f5, f6, f7, co, cp, cq, f8, f9, jw, jx, jy, jz, jA, cr int32
	var cs, ga, gb, ct, cu, cv, cw, cx, cy, cz, gc, jB, jC, jD, jE, gd int32
	var ge, gf, cA, jF, jG, gg, jH, jI, aE, cB, gh, gi, gj, cC, gk, gl int32
	var aF, aG, cD, cE, cF, cG, cH, cI, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, aH, O, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, gx, gy, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, gz, gA, af, ag, ah, ai, aj, ak, H, al, am, gB, gC int32
	var aR, aS, aT, aU, aV, aW, aX, aY, gD, gE, P, Q, R, S, T, U int32
	var V, gF, gG, bn, bo, bp, bq, br, bs, bt, cT, cU, cV, cW, gH, o int32
	var p, q, r, s, t, gI, cX, cY, cZ, c0, c1, c2, bu, bv, bw, bx int32
	var by, bz, gJ, gK, W, X, an, Y, Z, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, bA, gT, gU, bB, gV, gW, bC, gX, gY, gZ, g0, g1, g2, g3, aZ int32
	var bD, jJ, jK, jL, bE, g4, g5, bF, g6, g7, bG, g8, g9, ha, hb, hc int32
	var hd, he, aa int32
	var jM, jN int64
	_, _, _, _, _ = hx, iZ, i2, jA, jL
	I = 0
	hf = m.G0
	b = hf - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == I {
		aa = I
		goto c
	}
	c3 = 2
	if c3 < l2 {
		goto aS
	}
	c4 = c3
aT:
	d = m.Env.PyTuple_FromArray(m, l1+8, c4+-2)
	a = m.M
	if d != 0 {
		goto aU
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		aa = I
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 == 0 {
		g3 = I
		goto M
	}
	aa = I
c:
	m.G0 = b + 144
	return aa
d:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bF == 0 {
		goto p
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g6 {
		goto p
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g7
	if g7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
p:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bG == 0 {
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g8 {
		goto q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g9
	if g9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
q:
	ha = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	he = m.G1
	Fn12032(m, he+41307, 337, he+2742)
	a = m.M
	aa = I
	goto c
r:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bE == 0 {
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g4 {
		goto d
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g5
	if g5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD + 41347
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD + 104833
	jJ = m.G12
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_Format(m, jK, bD+104287, b+80)
	a = m.M
	goto r
aV:
	aZ = ab + 2
	goto e
aW:
	aZ = ab + 3
	goto e
M:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = g3
	goto c
aU:
	c7 = m.G1
	jM = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jN
	if l3 == 0 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH < 0 {
		goto r
	}
	if bH == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
aX:
	da = 2
	if l2 < da {
		goto a1
	}
	db = da
a2:
	hg = m.G1
	hh = Fn12116(m, l3, l1+l2<<2, b+128, c, b+112, db, bH, hg+41347, 1)
	a = m.M
	if hh < 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dc != 0 {
		a1 = dc
		goto a3
	}
	hi = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[122])))
	dd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	a1 = a0
a3:
	de = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if de != 0 {
		a2 = de
		goto a5
	}
	hj = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < df {
		goto a6
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = df + 1
a6:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	a2 = dg
a5:
	if 0 < l2 {
		j = a1
		a5 = a2
		goto h
	}
	dh = (1 - l2) & 3
	if dh == 0 {
		bM = l2
		goto a7
	}
	bK = l2
	bL = b + 112 + l2<<2
	di = dh
a8:
	hl = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hl == 0 {
		aZ = bK
		goto e
	}
	dj = bK + 1
	dk = di + -1
	if dk != 0 {
		bK = dj
		bL = bL + 4
		di = dk
		goto a8
	}
	bM = dj
a7:
	if uint32(l2+2) < 3 {
		j = a1
		a5 = a2
		goto h
	}
	ab = bM
	ac = b + 112 + bM<<2
a9:
	hm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hm == 0 {
		aZ = ab
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hn != 0 {
		goto ba
	}
	aZ = ab + 1
	goto e
aS:
	c4 = l2
	goto aT
i:
	if W == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gN {
		goto t
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gO
	if gO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if Y == 0 {
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gP {
		goto u
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gQ
	if gQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gR {
		goto v
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gS
	if gS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bA == 0 {
		goto w
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gT {
		goto w
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gU
	if gU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
w:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bB == 0 {
		goto x
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gV {
		goto x
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gW
	if gW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bC == 0 {
		goto y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gX {
		goto y
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gY
	if gY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= gZ {
		goto Q
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g0
	if g0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g1 {
		aa = an
		goto c
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g2
	if g2 != 0 {
		aa = an
		goto c
	}
	g3 = an
	goto M
R:
	gJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gJ {
		W = bu
		X = bv
		an = bw
		Y = bx
		Z = bz
		goto i
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gK
	if gK != 0 {
		W = bu
		X = bv
		an = bw
		Y = bx
		Z = bz
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	W = bu
	X = bv
	an = bw
	Y = bx
	Z = bz
	goto i
S:
	if c1 == 0 {
		W = cX
		X = cY
		an = cZ
		Y = c0
		Z = c2
		goto i
	}
	bu = cX
	bv = cY
	bw = cZ
	bx = c0
	by = c1
	bz = c2
	goto R
a:
	gI = m.G1
	Fn12032(m, gI+41307, t, gI+2742)
	a = m.M
	cX = o
	cY = p
	cZ = 0
	c0 = q
	c1 = r
	c2 = s
	goto S
z:
	gH = 0
	o = c
	p = gH
	q = cV
	r = d
	s = gH
	t = cW
	goto a
bb:
	hy = m.G9
	if y == hy {
		goto T
	}
	hz = m.G10
	if y == hz {
		goto T
	}
	hA = m.G5
	if y != hA {
		goto bc
	}
T:
	hB = m.G9
	dA = base.B2i32(y == hB)
bd:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if dA == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	dD = 344
	hC = m.G62
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	ap = Fn12026(m, hD, b+132, -2147483647)
	a = m.M
	if ap == bP {
		cV = bP
		cW = dD
		goto z
	}
	aq = 0
	Fn12065(m, ap, aq, aq)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dE {
		o = c
		p = aq
		q = aq
		r = d
		s = aq
		t = dD
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dF
	dG = 344
	J = 0
	if dF == J {
		bn = c
		bo = J
		bp = J
		bq = d
		br = J
		bs = dG
		bt = ap
		goto j
	}
	o = c
	p = J
	q = J
	r = d
	s = J
	t = dG
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 41347
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 104833
	hv = m.G12
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, a6+104287, b+48)
	a = m.M
	goto d
h:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
bg:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bh:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = du + 1
bi:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	y = m.Env.PyObject_VectorcallMethod(m, hu, b+128, int32(-2147483647), ao)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto V
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if y != 0 {
		goto bb
	}
	cV = ao
	cW = 343
	goto z
P:
	switch l2 {
	case 0:
		goto bf
	case 1:
		bN = 0
		goto bj
	default:
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dm + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	bN = a3
bj:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dn + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	if bN != 0 {
		dp = bN
		goto bm
	}
	hq = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[122])))
	do = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < do {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = do + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	dp = a4
bm:
	hr = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < dq {
		goto bo
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = dq + 1
bo:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dr
	j = dp
	a5 = dr
	goto h
a1:
	db = l2
	goto a2
ba:
	ho = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if ho == 0 {
		goto aV
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hp == 0 {
		goto aW
	}
	dl = ab + 4
	if dl != 1 {
		ab = dl
		ac = ac + 16
		goto a9
	}
	j = a1
	a5 = a2
	goto h
A:
	o = c
	p = e
	q = cT
	r = d
	s = 0
	t = cU
	goto a
j:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	o = bn
	p = bo
	q = bp
	r = bq
	s = br
	t = bs
	goto a
k:
	if V == 0 {
		o = P
		p = Q
		q = R
		r = S
		s = T
		t = U
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gF {
		o = P
		p = Q
		q = R
		r = S
		s = T
		t = U
		goto a
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gG
	if gG != 0 {
		o = P
		p = Q
		q = R
		r = S
		s = T
		t = U
		goto a
	}
	bn = P
	bo = Q
	bp = R
	bq = S
	br = T
	bs = U
	bt = V
	goto j
B:
	gD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gD {
		P = aS
		Q = aT
		R = aU
		S = aV
		T = aW
		U = aX
		V = aY
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gE
	if gE != 0 {
		P = aS
		Q = aT
		R = aU
		S = aV
		T = aW
		U = aX
		V = aY
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	P = aS
	Q = aT
	R = aU
	S = aV
	T = aW
	U = aX
	V = aY
	goto k
f:
	if H == 0 {
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gB {
		goto C
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gC
	if gC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	if af == 0 {
		P = ag
		Q = ah
		R = ai
		S = aj
		T = ak
		U = al
		V = am
		goto k
	}
	aR = af
	aS = ag
	aT = ah
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	goto B
W:
	gz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gz {
		af = bd
		ag = be
		ah = bf
		ai = bh
		aj = bi
		ak = bj
		H = bk
		al = bl
		am = bm
		goto f
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gA
	if gA != 0 {
		af = bd
		ag = be
		ah = bf
		ai = bh
		aj = bi
		ak = bj
		H = bk
		al = bl
		am = bm
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	af = bd
	ag = be
	ah = bf
	ai = bh
	aj = bi
	ak = bj
	H = bk
	al = bl
	am = bm
	goto f
X:
	if cM == 0 {
		af = cJ
		ag = cK
		ah = cL
		ai = cN
		aj = cO
		ak = cP
		H = cQ
		al = cR
		am = cS
		goto f
	}
	bd = cJ
	be = cK
	bf = cL
	bg = cM
	bh = cN
	bi = cO
	bj = cP
	bk = cQ
	bl = cR
	bm = cS
	goto W
g:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gx {
		goto Y
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gy
	if gy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	cJ = aH
	cK = aP
	cL = aI
	cM = aJ
	cN = aK
	cO = aL
	cP = aM
	cQ = aN
	cR = aO
	cS = aQ
	goto X
Z:
	aH = gm
	O = gn
	aI = gp
	aJ = 0
	aK = gq
	aL = gr
	aM = gs
	aN = gt
	aO = gu
	aP = gv
	aQ = gw
	goto g
D:
	cI = 0
	gm = cI
	gn = cD
	gp = cE
	gq = cF
	gr = d
	gs = cG
	gt = cI
	gu = cH
	gv = c
	gw = cI
	goto Z
bc:
	dx = 0
	dy = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dx <= dy {
		dA = dy
		goto bd
	}
	dz = 0
	cD = y
	cE = dx
	cF = dz
	cG = dz
	cH = 343
	goto D
be:
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hE = m.G32
	if E != hE {
		goto bp
	}
	hF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hF == 0 {
		goto bq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dH < 1073741824 {
		dJ = dH
		bS = bQ
		goto aa
	}
	e = bQ
E:
	hY = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[122])))
	if e == dX {
		goto F
	}
	hZ = m.G5
	if e == hZ {
		goto l
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h1 = m.G27
	if h0 != h1 {
		goto br
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h2 != 1 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = at & 32
	dY = int32(uint32(at)>>2) & 7
	if dY == 1 {
		goto bs
	}
	if dY != 2 {
		goto bt
	}
	if bX == 0 {
		goto bu
	}
	if at&64 != 0 {
		goto bv
	}
	dZ = 28
bw:
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(e+dZ))))
	au = h3
m:
	if au == 114 {
		goto F
	}
l:
	il = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[124])))
	im = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if ej == 0 {
		goto bx
	}
	in = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, g, ei)
	a = m.M
	k = in
by:
	if k != 0 {
		goto bz
	}
	cT = ao
	cU = 348
	goto A
ab:
	dW = 0
	o = c
	p = dV
	q = dW
	r = d
	s = dW
	t = 345
	goto a
b:
	if u != 0 {
		e = u
		goto E
	}
	cV = ao
	cW = 345
	goto z
bA:
	hL = m.G11
	if E != hL {
		goto bB
	}
	hM = m.G11
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	bT = 0
	ar = m.Env.PyLong_FromSsize_t(m, bT)
	a = m.M
	if ar == bT {
		dV = bT
		goto ab
	}
	bU = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dK {
		u = bU
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	if dL != 0 {
		u = bU
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	u = bU
	goto b
bC:
	hK = Fn12152(m, j, 0)
	a = m.M
	u = hK
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(bS))) = dJ + 1
	e = bS
	goto E
bp:
	hI = m.G31
	if E != hI {
		goto bA
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hJ == 0 {
		goto bC
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741824 <= dI {
		e = bR
		goto E
	}
	dJ = dI
	bS = bR
	goto aa
bq:
	hH = Fn12152(m, j, 0)
	a = m.M
	u = hH
	goto b
bB:
	hP = m.G33
	if E != hP {
		goto bD
	}
	hQ = m.G33
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+56))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	bV = 0
	as = m.Env.PyLong_FromSsize_t(m, bV)
	a = m.M
	if as == bV {
		dV = bV
		goto ab
	}
	bW = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, j, as)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dM {
		u = bW
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dN
	if dN != 0 {
		u = bW
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	u = bW
	goto b
bD:
	hT = *(*int32)(unsafe.Add(a, uint32(E)+84))
	dO = hT & 96
	if dO == 32 {
		goto ac
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if dP == 0 {
		goto ac
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if dQ != 0 {
		hU = Fn12153(m, j, dQ, 0)
		a = m.M
		u = hU
		goto b
	}
ac:
	dR = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if dR == 0 {
		goto bE
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if dS != 0 {
		hV = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, j, 0)
		a = m.M
		u = hV
		goto b
	}
bE:
	if dO != 32 {
		goto ad
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if dT == 0 {
		goto ad
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU != 0 {
		hW = Fn12153(m, j, dU, 0)
		a = m.M
		u = hW
		goto b
	}
ad:
	hX = Fn12152(m, j, 0)
	a = m.M
	u = hX
	goto b
ae:
	o = c
	p = e
	q = 0
	r = d
	s = eh
	t = 346
	goto a
F:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d5 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d5 + 1
bF:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	z = m.Env.PyObject_VectorcallMethod(m, id, b+128, int32(-2147483647), bY)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto af
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	if d7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	if z == 0 {
		eh = bY
		goto ae
	}
	ie = m.G9
	if z == ie {
		goto ag
	}
	ig = m.G10
	if z == ig {
		goto ag
	}
	ih = m.G5
	if z != ih {
		goto bG
	}
ag:
	ii = m.G9
	ea = base.B2i32(z == ii)
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	if ea != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	ed = 347
	ij = m.G63
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	av = Fn12026(m, ik, b+132, -2147483647)
	a = m.M
	if av == bZ {
		cT = bZ
		cU = ed
		goto A
	}
	b0 = 0
	Fn12065(m, av, b0, b0)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ee {
		cT = b0
		cU = ed
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ef
	eg = 347
	aw = 0
	if ef == aw {
		bn = c
		bo = e
		bp = aw
		bq = d
		br = aw
		bs = eg
		bt = av
		goto j
	}
	o = c
	p = e
	q = aw
	r = d
	s = aw
	t = eg
	goto a
br:
	d3 = 0
	ib = m.Env.PyObject_RichCompare(m, e, dX, int32(2))
	a = m.M
	d4 = Fn12154(m, ib)
	a = m.M
	if d4 < d3 {
		eh = d3
		goto ae
	}
	if d4 == 0 {
		goto l
	}
	goto F
bt:
	if bX == 0 {
		goto bI
	}
	if at&64 != 0 {
		goto bJ
	}
	d1 = 28
bK:
	d2 = e + d1
bL:
	ia = *(*int32)(unsafe.Add(a, uint32(d2)))
	au = ia
	goto m
bu:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(h7))))
	au = h8
	goto m
bs:
	if bX == 0 {
		goto bM
	}
	if at&64 != 0 {
		goto bN
	}
	d0 = 28
bO:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+d0))))
	au = h4
	goto m
bv:
	dZ = 20
	goto bw
bM:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	au = h6
	goto m
bN:
	d0 = 20
	goto bO
bI:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d2 = h9
	goto bL
bJ:
	d1 = 20
	goto bK
bG:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bH
	}
	cD = z
	cE = e
	cF = 0
	cG = d8
	cH = 346
	goto D
bx:
	io = m.Env.PyObject_GetAttr(m, g, ei)
	a = m.M
	k = io
	goto by
bz:
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ek + 1
bP:
	ip = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[126])))
	iq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	em = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if em == 0 {
		goto bQ
	}
	ir = m.T0[em].(func(*base.Module, int32, int32) int32)(m, g, el)
	a = m.M
	K = ir
bR:
	if K != 0 {
		goto bS
	}
	a7 = 0
	bd = a7
	be = c
	bf = e
	bg = k
	bh = a7
	bi = d
	bj = a7
	bk = k
	bl = 348
	bm = a7
	goto W
bQ:
	is = m.Env.PyObject_GetAttr(m, g, el)
	a = m.M
	K = is
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	it = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[127])))
	if L != 0 {
		goto bT
	}
	ew = K
	ex = k
	ey = k
bU:
	b2 = 0
	cJ = ew
	cK = c
	cL = e
	cM = ex
	cN = b2
	cO = d
	cP = b2
	cQ = ey
	cR = 348
	cS = b2
	goto X
bV:
	b3 = 0
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[128])))
	ez = m.Env.PySequence_Contains(m, j, ix)
	a = m.M
	if b3 <= ez {
		goto bW
	}
	aF = b3
	aG = 349
n:
	o = c
	p = e
	q = f
	r = d
	s = aF
	t = aG
	goto a
bT:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = en + 1
bX:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[129])))
	f = m.Env.PyObject_VectorcallMethod(m, iv, b+128, int32(-2147483645), L)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto ai
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto aj
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = er
	if er != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto ak
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto al
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if f != 0 {
		goto bV
	}
	b1 = 0
	ew = b1
	ex = b1
	ey = b1
	goto bU
bW:
	if ez != 1 {
		goto bY
	}
	iy = m.G9
	if d == iy {
		goto am
	}
	iz = m.G10
	if d == iz {
		goto am
	}
	iA = m.G5
	if d != iA {
		goto bZ
	}
am:
	iB = m.G9
	gc = base.B2i32(d == iB)
b0:
	if gc != 0 {
		goto b1
	}
	jB = m.G9
	if c == jB {
		goto an
	}
	jC = m.G10
	if c == jC {
		goto an
	}
	jD = m.G5
	if c != jD {
		goto b2
	}
an:
	jE = m.G9
	gf = base.B2i32(c == jE)
b3:
	if gf == 0 {
		goto b4
	}
b1:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cA
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jG
	gg = 351
	jH = m.G22
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	aE = Fn12026(m, jI, b+132, -2147483647)
	a = m.M
	if aE == cA {
		aF = cA
		aG = gg
		goto n
	}
	cB = 0
	Fn12065(m, aE, cB, cB)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gh {
		aF = cB
		aG = gg
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gi
	gj = 351
	cC = 0
	if gi == cC {
		bn = c
		bo = e
		bp = f
		bq = d
		br = cC
		bs = gj
		bt = aE
		goto j
	}
	o = c
	p = e
	q = f
	r = d
	s = cC
	t = gj
	goto a
ao:
	aF = gl
	aG = 350
	goto n
bY:
	eC = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[131])))
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[132])))
	iD = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iC, b4, iD)
	a = m.M
	if ax == 0 {
		goto b5
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eD {
		x = ax
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eD + 1
	x = ax
ap:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iI = m.G31
	if iH != iI {
		goto b6
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		A = d
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
	A = d
aq:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iK = m.G11
	if iJ != iK {
		goto b7
	}
	eI = m.Env.PyDict_Copy(m, c)
	a = m.M
	if eI != 0 {
		F = eI
		goto ar
	}
	eL = 0
	eM = 354
b8:
	ct = x
	cu = d
	cv = eL
	cw = A
	cx = eM
	cy = c
	cz = 0
as:
	gm = 0
	gn = ct
	gp = e
	gq = f
	gr = cu
	gs = cv
	gt = cw
	gu = cx
	gv = cy
	gw = cz
	goto Z
bZ:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if eA <= eB {
		gc = eB
		goto b0
	}
	gl = eA
	goto ao
at:
	aF = b3
	aG = 354
	goto n
b5:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto b9
	}
	iE = m.G16
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eE, iF)
	a = m.M
	if iG == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eF = Fn12039(m, b4)
	a = m.M
	if eF == 0 {
		goto at
	}
	x = eF
	goto ap
b6:
	eH = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if eH != 0 {
		A = eH
		goto aq
	}
	cD = x
	cE = e
	cF = f
	cG = 0
	cH = 354
	goto D
ar:
	iM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(iM)+64))
	if eN == 0 {
		goto ca
	}
	iN = m.G1
	iO = m.Env.Py_EnterRecursiveCall(m, iN+11065)
	a = m.M
	if iO != 0 {
		goto au
	}
	eO = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, x, A, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eO != 0 {
		h = eO
		goto av
	}
	iP = m.G1
	eP = 354
	b5 = 0
	iQ = m.G19
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == b5 {
		goto cb
	}
	ga = b5
	gb = eP
cc:
	ct = x
	cu = d
	cv = ga
	cw = A
	cx = gb
	cy = c
	cz = F
	goto as
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eJ
	iL = m.G11
	eK = Fn12026(m, iL, b+132, -2147483647)
	a = m.M
	if eK != 0 {
		F = eK
		goto ar
	}
	eL = eJ
	eM = 354
	goto b8
au:
	ga = 0
	gb = 354
	goto cc
G:
	aR = h
	aS = c
	aT = e
	aU = f
	aV = d
	aW = 0
	aX = cr
	aY = cs
	goto B
H:
	f8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f8 {
		goto aw
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f9
	if f9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	jw = Fn12126(m)
	a = m.M
	if jw != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co
	jx = m.G1
	jy = m.G22
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, jx+45284, b+32)
	a = m.M
cd:
	af = 0
	ag = c
	ah = e
	ai = f
	aj = d
	ak = 0
	H = cq
	al = 354
	am = ad
	goto f
ax:
	o = l
	p = e
	q = f
	r = i
	s = n
	t = 355
	goto a
ay:
	aH = f5
	O = w
	aI = e
	aJ = 0
	aK = f
	aL = i
	aM = n
	aN = f6
	aO = f7
	aP = l
	aQ = D
	goto g
I:
	f5 = cm
	f6 = G
	f7 = cn
	goto ay
J:
	bu = l
	bv = e
	bw = fY
	bx = f
	by = i
	bz = n
	goto R
K:
	jv = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, jv, cd)
	a = m.M
	ct = ce
	cu = cg
	cv = ch
	cw = ci
	cx = cj
	cy = ck
	cz = cl
	goto as
L:
	D = m.Env.PyNumber_Add(m, C, N)
	a = m.M
	if D != 0 {
		goto ce
	}
	aH = C
	O = w
	aI = e
	aJ = fC
	aK = f
	aL = i
	aM = n
	aN = N
	aO = fD
	aP = l
	aQ = 0
	goto g
cb:
	cd = iP + 43629
	ce = x
	cf = iQ
	cg = d
	ch = b5
	ci = A
	cj = eP
	ck = c
	cl = F
	goto K
av:
	eR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eR {
		goto az
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eS
	if eS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	eT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eT {
		goto aA
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eU
	if eU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eV {
		goto aB
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eW
	if eW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	eX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iS = m.G31
	if eX == iS {
		goto cf
	}
	iT = m.G32
	if eX != iT {
		goto cg
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eY != 3 {
		ay = eY
		goto aC
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e0 {
		b6 = eZ
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e0 + 1
	iU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = iU
ch:
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e1 {
		e2 = b6
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e1 + 1
	iV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e2 = iV
ci:
	b7 = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if e3 <= 1073741823 {
		ca = b7
		fb = e3
		fc = a9
		fd = a8
		goto aD
	}
	az = b7
	aA = a9
	aB = a8
aE:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		l = az
		i = aA
		n = aB
		goto o
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff == 0 {
		fm = h
		fn = az
		fo = aA
		fp = aB
		goto aF
	}
	l = az
	i = aA
	n = aB
o:
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto aG
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fr
	if fr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	fu = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[131])))
	cb = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[133])))
	ja = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cb, ja)
	a = m.M
	if aD == 0 {
		goto cj
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fv {
		B = aD
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fv + 1
	B = aD
aI:
	je = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[134])))
	jf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fz == 0 {
		goto ck
	}
	jg = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, B, fy)
	a = m.M
	w = jg
cl:
	if w != 0 {
		goto cm
	}
	aR = B
	aS = l
	aT = e
	aU = f
	aV = i
	aW = n
	aX = 355
	aY = 0
	goto B
ca:
	eQ = m.Env.PyObject_Call(m, x, A, F)
	a = m.M
	if eQ == 0 {
		goto au
	}
	h = eQ
	goto av
aF:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	l = fn
	i = fo
	n = fp
	goto o
cn:
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fg {
		goto aJ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	if fh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(i4)+112))
	ad = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ad != 0 {
		goto co
	}
	fi = 0
	co = i3 + 21920
	cp = fi
	cq = fi
	goto H
aK:
	cr = 354
	cs = 0
	goto G
cg:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto cn
	}
	goto aK
aD:
	*(*int32)(unsafe.Add(a, uint32(ca))) = fb + 1
	az = ca
	aA = fc
	aB = fd
	goto aE
cp:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e8 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8 + 1
cq:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e9 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = e9 + 1
cr:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fa = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741824 <= fa {
		az = b9
		aA = bb
		aB = ba
		goto aE
	}
	ca = b9
	fb = fa
	fc = bb
	fd = ba
	goto aD
aC:
	if ay < 4 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iW = m.G1
	iX = m.G22
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, iW+104371, b)
	a = m.M
	goto aK
cf:
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e4 == 3 {
		goto cp
	}
	ay = e4
	goto aC
cs:
	b8 = 0
	e5 = 354
	if ay < b8 {
		cr = e5
		cs = b8
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	e6 = m.G1
	if ay == 1 {
		goto ct
	}
	e7 = 21920
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e6 + e7
	i0 = m.G22
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, e6+45284, b+16)
	a = m.M
	cr = e5
	cs = b8
	goto G
ct:
	e7 = 104833
	goto cu
co:
	i5 = m.G1
	ae = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ae == 0 {
		co = i5 + 104833
		cp = 1
		cq = 0
		goto H
	}
	i6 = m.G1
	aC = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aC == 0 {
		co = i6 + 21920
		cp = 2
		cq = ae
		goto H
	}
	fj = 0
	i7 = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	i8 = Fn12125(m, i7, 3)
	a = m.M
	if !(fj <= i8) {
		aH = 0
		O = aC
		aI = e
		aJ = v
		aK = f
		aL = d
		aM = fj
		aN = ae
		aO = 354
		aP = c
		aQ = ad
		goto g
	}
	fk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fk {
		l = aC
		i = ae
		n = ad
		goto o
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fl
	if fl != 0 {
		l = aC
		i = ae
		n = ad
		goto o
	}
	fm = v
	fn = aC
	fo = ae
	fp = ad
	goto aF
cj:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cv
	}
	jb = m.G16
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fw, jc)
	a = m.M
	if jd == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fx = Fn12039(m, cb)
	a = m.M
	if fx == 0 {
		goto ax
	}
	B = fx
	goto aI
ck:
	jh = m.Env.PyObject_GetAttr(m, B, fy)
	a = m.M
	w = jh
	goto cl
cm:
	fA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	fC = 0
	fD = 355
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto cw
	}
	fE = 0
	fJ = fE
	fK = fE
cx:
	aH = fJ
	O = w
	aI = e
	aJ = fC
	aK = f
	aL = i
	aM = n
	aN = 0
	aO = fD
	aP = l
	aQ = fK
	goto g
cw:
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = f
	fG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fG {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fG + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jj = m.G31
	if ji != jj {
		goto cA
	}
	fH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fH {
		N = i
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fH + 1
	N = i
	goto L
cA:
	fI = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if fI != 0 {
		N = fI
		goto L
	}
	fJ = C
	fK = 0
	goto cx
ce:
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		goto aM
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	fN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fN {
		goto aN
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fO
	if fO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	jk = m.G1
	fP = m.G5
	jl = m.G12
	if l == fP {
		cd = jk + 56954
		ce = w
		cf = jl
		cg = i
		ch = n
		ci = 0
		cj = 355
		ck = fP
		cl = D
		goto K
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jn = m.G11
	if jm != jn {
		goto cB
	}
	fQ = m.Env.PyDict_Copy(m, l)
	a = m.M
	if fQ != 0 {
		G = fQ
		goto aO
	}
	fT = 0
cC:
	f5 = fT
	f6 = 0
	f7 = 355
	goto ay
aO:
	jp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jp)+64))
	if fU == 0 {
		goto cD
	}
	cc = 0
	jq = m.G1
	jr = m.Env.Py_EnterRecursiveCall(m, jq+11065)
	a = m.M
	if jr == cc {
		goto cE
	}
	cm = cc
	cn = 355
	goto I
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fR
	jo = m.G11
	fS = Fn12026(m, jo, b+132, -2147483647)
	a = m.M
	if fS != 0 {
		G = fS
		goto aO
	}
	fT = fR
	goto cC
aP:
	fZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fZ {
		goto aQ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	f1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f1 {
		goto aR
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f2
	if f2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aR:
	f3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f3 {
		goto J
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f4
	if f4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto J
cD:
	fX = m.Env.PyObject_Call(m, w, D, G)
	a = m.M
	if fX != 0 {
		fY = fX
		goto aP
	}
	cm = 0
	cn = 355
	goto I
cE:
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, w, D, G)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		fY = fV
		goto aP
	}
	js = m.G1
	fW = 355
	jt = m.G19
	ju = m.Env.PyErr_Occurred(m)
	a = m.M
	if ju != 0 {
		cm = cc
		cn = fW
		goto I
	}
	cd = js + 43629
	ce = w
	cf = jt
	cg = i
	ch = n
	ci = G
	cj = fW
	ck = l
	cl = D
	goto K
b4:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gk + 1
cF:
	cX = c
	cY = e
	cZ = f
	c0 = f
	c1 = d
	c2 = 0
	goto S
b2:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ge < gd {
		gl = gd
		goto ao
	}
	gf = ge
	goto b3
}
